// Package tools implements gem-agent's built-in tools. All file paths are
// confined to the project directory — including through symlinks — and
// shell execution goes through an injected ExecFunc so the sandbox wrapper
// and tests can swap the execution strategy.
package tools

import (
	"github.com/nlink-jp/gem-agent/internal/pathid"
	"github.com/nlink-jp/gem-agent/internal/sandbox"

	"github.com/nlink-jp/gem-agent/internal/bounded"

	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/nlink-jp/gem-agent/internal/ignore"
)

const (
	// OutputCap bounds any tool result fed back into the LLM context.
	// Unbounded tool output is the primary context-explosion failure
	// mode for agent loops.
	OutputCap = 20_000
	// readCap bounds read_file content.
	readCap = 200 * 1024
	// listCap bounds list_files entries.
	listCap = 500
	// newFileMode is the mode of a file a tool creates. It is the
	// creation default only: replaceFile keeps an existing file's own
	// permission bits.
	newFileMode = 0o644
)

// Tool is one built-in tool: metadata for the LLM plus the implementation.
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
	// Mutating tools require MITL approval before each run.
	Mutating bool
	// MutatesWith, when set, decides per call whether it changes state
	// (ADR-0073): shell_exec in a kernel-enforced read lane does not.
	// Nil means Mutating answers for every call.
	MutatesWith func(args map[string]any) bool
	// WaitsOnOperator marks a tool whose Run blocks on the operator's
	// own input (ask_user). The ADR-0065 floor never abandons such a
	// call: a stdin read left behind would be a second reader on the
	// plain REPL's one stdin, eating the operator's next line. The
	// operator, not a filesystem, decides when it returns.
	WaitsOnOperator bool
	Run             func(ctx context.Context, args map[string]any) (string, error)
	// Annotate, when set, returns extra display lines for the approval
	// prompt derived from live filesystem state (ADR-0051) — e.g. what
	// an overwrite replaces. Display-only: it must not mutate anything,
	// and an empty return means nothing to add.
	Annotate func(args map[string]any) string
}

// ExecFunc builds the exec.Cmd for a shell command. Tests inject a
// direct runner; production sets a LaneExecFunc (SetLaneExec), which
// also carries the lane the command runs in.
type ExecFunc func(ctx context.Context, command string) *exec.Cmd

// LaneExecFunc builds the exec.Cmd for a shell command in a lane
// (ADR-0073): the production implementation wraps the command in
// sandbox-exec with that lane's profile.
type LaneExecFunc func(ctx context.Context, command string, lane sandbox.Lane) *exec.Cmd

// MutatesFor reports whether a call with these arguments changes state.
func (t *Tool) MutatesFor(args map[string]any) bool {
	if t.MutatesWith != nil {
		return t.MutatesWith(args)
	}
	return t.Mutating
}

// Registry holds the built-in tools for one project directory.
type Registry struct {
	projectDir string
	// workDir is the session work directory (internal/workdir), empty
	// until one is set. It is a second root the file tools may read and
	// write, because everything the session puts outside the project
	// lands there: MCP results too large to hold in context, binary a
	// server returned, scratch a shell command produced. Without it the
	// model can see those paths and not open them, and it routes around
	// the built-ins with shell redirection — which is less reviewable,
	// not more contained.
	workDir string
	// projectRoot and workRoot are the roots as os.Root handles: the
	// file tools open through them, so the symlink check and the open
	// are one operation (review after v0.68.0: resolvePath checked the
	// resolved path and returned the lexical one, and a link swapped
	// between check and use escaped the roots). workRoot is nil until a
	// work directory is set.
	projectRoot *rootHandle
	workRoot    *rootHandle
	// added are the directories the operator added as roots (ADR-0099),
	// each with its access level and its own os.Root. A read root is
	// read like the project and written by nothing (rootForWrite).
	added []addedHandle
	// rootsMu guards workDir, workRoot and added: /clear rotates them from
	// the UI goroutine while an abandoned call (ADR-0065) may still be
	// resolving or opening on its own goroutine. A reader acquires the
	// handle under the lock and releases it after its open; a rotated-
	// out handle closes when its last holder releases it (review after
	// v0.68.2 — leaving it open leaked a descriptor per /clear).
	rootsMu sync.RWMutex
	// show is the operator's screen, injected by cmd for an interactive
	// session (ADR-0091 §2). Its own mutex: it is set once at startup
	// while a tool call may already be running, and the tools package
	// must not know what a terminal is beyond "bytes went somewhere".
	showMu sync.RWMutex
	show   ShowImageFunc
	// parent is set on a Subset: the child reads the parent's roots,
	// so a work directory rotated after the child was built is the
	// child's too.
	parent *Registry
	// child runs the covered reads in a sandboxed process (ADR-0086).
	child fileChild
	// excluded holds the registry names the MCP filter removed
	// (ADR-0077). They are not registered, so a call naming one is
	// refused by the executor like any name it cannot resolve — this
	// set exists so the transcript can say the operator removed it
	// rather than that it never was.
	excluded map[string]bool
	// excludedPrefixes covers a whole server that was never started:
	// there are no function names to record one by one, and a call
	// naming one still has to read as the operator's doing.
	excludedPrefixes []string
	execFn           ExecFunc
	// laneExec, when set, runs shell commands in the lane they declare;
	// enf is what the runtime established about the sandbox (ADR-0073
	// §5): a read-lane call is non-mutating only when enf.ReadLane.
	laneExec     LaneExecFunc
	enf          sandbox.Enforcement
	shellTimeout time.Duration
	// toolsMu guards tools and order. They change on the turn's
	// goroutine (an MCP reload, mcp_load), and a file write's judge reads
	// them on the tool's own goroutine, which outlives an abandoned call
	// (ADR-0127 §4: a concurrent map read and write ends the process).
	toolsMu sync.RWMutex
	tools   map[string]*Tool
	order   []string
	// abandoned counts tool calls the agent's floor gave up on that
	// have not returned yet (ADR-0065 §2). It lives on the registry,
	// not the agent, so a delegated child (Subset) shares the parent's
	// counter: the goroutine holding the syscall is the child's, and
	// the exit receipt is the parent's.
	abandoned *atomic.Int64
	// protected are gem-agent's own places (ADR-0127 §2): a file tool's
	// write there is the operator's to approve.
	protected []string
}

// New creates the registry. projectDir must exist; it is resolved to a
// real absolute path so containment checks compare like with like.
func New(projectDir string, execFn ExecFunc, shellTimeout time.Duration) (*Registry, error) {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		return nil, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("project directory: %w", err)
	}
	projectRoot, err := os.OpenRoot(real)
	if err != nil {
		return nil, err
	}
	r := &Registry{
		projectDir:   real,
		projectRoot:  &rootHandle{root: projectRoot},
		execFn:       execFn,
		shellTimeout: shellTimeout,
		tools:        map[string]*Tool{},
		abandoned:    new(atomic.Int64),
	}
	for _, t := range []*Tool{r.listFiles(), r.listTree(), r.searchFiles(), r.readFile(), r.fileInfo(), r.viewImage(), r.showImage(), r.readDocument(), r.dateTime(), r.writeFile(), r.editFile(), r.shellExec()} {
		r.tools[t.Name] = t
		r.order = append(r.order, t.Name)
	}
	return r, nil
}

// ProjectDir returns the resolved project directory.
func (r *Registry) ProjectDir() string { return r.projectDir }

// SetProtected names gem-agent's own places (ADR-0127 §2). Set it before the
// session runs.
func (r *Registry) SetProtected(places []string) {
	r.protected = append([]string(nil), places...)
}

// Protected returns gem-agent's own places; a Subset registry reads its
// parent's.
func (r *Registry) Protected() []string {
	if r.protected == nil && r.parent != nil {
		return r.parent.Protected()
	}
	return append([]string(nil), r.protected...)
}

// WorkDir returns the session work directory, or "" when none is set.
func (r *Registry) WorkDir() string { return r.rootState().workDir }

// rootHandle is an os.Root with a holder count: acquire under
// rootsMu, release after the open. retire (under rootsMu, when the
// handle leaves the registry) closes it once no holder remains —
// retire and release cannot both close, since a holder present at
// retire time makes retire defer to that holder's release.
type rootHandle struct {
	root    *os.Root
	refs    atomic.Int64
	retired atomic.Bool
	closed  atomic.Bool
}

func (h *rootHandle) acquire() { h.refs.Add(1) }

func (h *rootHandle) release() {
	if h.refs.Add(-1) == 0 && h.retired.Load() {
		h.close()
	}
}

func (h *rootHandle) retire() {
	h.retired.Store(true)
	if h.refs.Load() == 0 {
		h.close()
	}
}

func (h *rootHandle) close() {
	if h.closed.CompareAndSwap(false, true) {
		_ = h.root.Close()
	}
}

// addedHandle is one added root and its handle.
type addedHandle struct {
	root sandbox.AddedRoot
	h    *rootHandle
}

// rootState is the confinement roots as one consistent snapshot.
type rootState struct {
	projectDir  string
	projectRoot *rootHandle
	workDir     string
	workRoot    *rootHandle
	added       []addedHandle
}

func (r *Registry) rootState() rootState {
	if r.parent != nil {
		return r.parent.rootState()
	}
	r.rootsMu.RLock()
	defer r.rootsMu.RUnlock()
	return rootState{r.projectDir, r.projectRoot, r.workDir, r.workRoot, r.added}
}

// AddDirs adds the operator's directories as roots (ADR-0099 §1). Each
// is already a real path that sandbox.RefuseRoot accepted; it is
// opened here, so the file tools reach it through its own os.Root.
func (r *Registry) AddDirs(roots []sandbox.AddedRoot) error {
	if r.parent != nil {
		return r.parent.AddDirs(roots)
	}
	var opened []addedHandle
	for _, a := range roots {
		root, err := os.OpenRoot(a.Dir)
		if err != nil {
			for _, o := range opened {
				o.h.close()
			}
			return fmt.Errorf("added directory: %w", err)
		}
		opened = append(opened, addedHandle{root: a, h: &rootHandle{root: root}})
	}
	r.rootsMu.Lock()
	r.added = append(append([]addedHandle(nil), r.added...), opened...)
	r.rootsMu.Unlock()
	return nil
}

// GrantAddedDir installs one root granted during the session (ADR-0099
// §12), through the os.Root the grant already opened and read back:
// the entries in absorbed (an upgrade of the same directory, or roots a
// new write root contains) are removed and their handles retired, as a
// rotated work directory's is, and the new root is appended.
func (r *Registry) GrantAddedDir(root sandbox.AddedRoot, opened *os.Root, absorbed []string) {
	if r.parent != nil {
		r.parent.GrantAddedDir(root, opened, absorbed)
		return
	}
	drop := map[string]bool{}
	for _, d := range absorbed {
		drop[d] = true
	}
	r.rootsMu.Lock()
	next := make([]addedHandle, 0, len(r.added)+1)
	for _, a := range r.added {
		if drop[a.root.Dir] {
			a.h.retire()
			continue
		}
		next = append(next, a)
	}
	r.added = append(next, addedHandle{root: root, h: &rootHandle{root: opened}})
	r.rootsMu.Unlock()
}

// DropAddedDirs removes the named added roots and retires their
// handles, as a rotated work directory's is (ADR-0114 §2).
func (r *Registry) DropAddedDirs(dirs []string) {
	if r.parent != nil {
		r.parent.DropAddedDirs(dirs)
		return
	}
	drop := map[string]bool{}
	for _, d := range dirs {
		drop[d] = true
	}
	r.rootsMu.Lock()
	defer r.rootsMu.Unlock()
	next := make([]addedHandle, 0, len(r.added))
	for _, a := range r.added {
		if drop[a.root.Dir] {
			a.h.retire()
			continue
		}
		next = append(next, a)
	}
	r.added = next
}

// Enforcement returns what the runtime established about the sandbox.
// A mid-session grant must leave it unchanged (ADR-0099 §12).
func (r *Registry) Enforcement() sandbox.Enforcement {
	_, enf := r.laneState()
	return enf
}

// AddedDirs returns the added roots with their levels, in the order
// they were added.
func (r *Registry) AddedDirs() []sandbox.AddedRoot {
	st := r.rootState()
	out := make([]sandbox.AddedRoot, 0, len(st.added))
	for _, a := range st.added {
		out = append(out, a.root)
	}
	return out
}

// UseWorkDir adds dir as a second root for the file tools. It is
// resolved the same way the project is (absolute, symlinks evaluated),
// so containment compares like with like.
//
// An empty dir removes the second root: /clear (ADR-0071 §2) may end
// up with no work directory where the previous session had one.
func (r *Registry) UseWorkDir(dir string) error {
	if r.parent != nil {
		return r.parent.UseWorkDir(dir)
	}
	if dir == "" {
		r.rootsMu.Lock()
		old := r.workRoot
		r.workDir, r.workRoot = "", nil
		if old != nil {
			old.retire()
		}
		r.rootsMu.Unlock()
		return nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return fmt.Errorf("work directory: %w", err)
	}
	root, err := os.OpenRoot(real)
	if err != nil {
		return fmt.Errorf("work directory: %w", err)
	}
	// The previous handle retires: it closes when its last holder —
	// an abandoned call mid-open — releases it (see rootHandle).
	r.rootsMu.Lock()
	old := r.workRoot
	r.workDir, r.workRoot = real, &rootHandle{root: root}
	if old != nil {
		old.retire()
	}
	r.rootsMu.Unlock()
	return nil
}

// rootFor returns the os.Root that contains abs (a path resolvePath
// accepted), abs relative to it, and the release the caller owes once
// its open is done. The handle is acquired under the same lock that
// rotates it, so a retire cannot slip between the choice and the use.
func (r *Registry) rootFor(abs string) (*os.Root, string, func(), error) {
	root, _, rel, release, _, err := r.rootAndLevel(abs)
	return root, rel, release, err
}

// rootForWrite is rootFor for a write: a path whose innermost root is a
// directory added read-only is refused here, whatever the verdict said
// (ADR-0099 §1 — no write path reaches a read root). dir
// is the root's own path as the registry spells it.
func (r *Registry) rootForWrite(abs string) (root *os.Root, dir, rel string, release func(), err error) {
	root, dir, rel, release, write, err := r.rootAndLevel(abs)
	if err != nil {
		return nil, "", "", nil, err
	}
	if !write {
		release()
		return nil, "", "", nil, fmt.Errorf("path is in a directory added read-only: %s", abs)
	}
	return root, dir, rel, release, nil
}

// rootAndLevel picks the innermost root containing abs — an added write
// root may sit inside an added read root — and reports whether it may
// be written, with the root's own path.
func (r *Registry) rootAndLevel(abs string) (*os.Root, string, string, func(), bool, error) {
	if r.parent != nil {
		return r.parent.rootAndLevel(abs)
	}
	r.rootsMu.RLock()
	defer r.rootsMu.RUnlock()
	type cand struct {
		dir   string
		h     *rootHandle
		write bool
	}
	cands := []cand{{r.projectDir, r.projectRoot, true}, {r.workDir, r.workRoot, true}}
	for _, a := range r.added {
		cands = append(cands, cand{a.root.Dir, a.h, a.root.Write})
	}
	var best *cand
	for i := range cands {
		c := &cands[i]
		if c.dir == "" || c.h == nil || !within(c.dir, abs) {
			continue
		}
		if best == nil || len(c.dir) > len(best.dir) {
			best = c
		}
	}
	if best == nil {
		return nil, "", "", nil, false, fmt.Errorf("path escapes the project directory: %s", abs)
	}
	rel, err := pathid.Rel(best.dir, abs)
	if err != nil {
		return nil, "", "", nil, false, err
	}
	best.h.acquire()
	return best.h.root, best.dir, rel, best.h.release, best.write, nil
}

// openRead opens abs for reading through its root. os.Root resolves
// every path component inside the root and refuses one that leads
// out, at open time — the containment holds however the tree changes
// between resolvePath's check and this call. The returned file has
// its own descriptor: the root may close after it.
func (r *Registry) openRead(abs string) (*os.File, error) {
	root, rel, release, err := r.rootFor(abs)
	if err != nil {
		return nil, err
	}
	defer release()
	return openRegular(func(flag int) (*os.File, error) { return root.OpenFile(rel, flag, 0) })
}

// openRegular opens for reading without blocking and admits only a
// regular file or a directory, checked on the opened descriptor: a
// FIFO with no writer blocks a plain open for ever, past any context,
// and a device would block the read (ADR-0072 §4.8). O_NONBLOCK does
// not change how a regular file reads; it is cleared afterwards so a
// pipe-shaped consumer downstream is not surprised.
func openRegular(open func(flag int) (*os.File, error)) (*os.File, error) {
	f, err := open(os.O_RDONLY | syscall.O_NONBLOCK)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !st.Mode().IsRegular() && !st.IsDir() {
		_ = f.Close()
		return nil, fmt.Errorf("not a regular file (%s)", st.Mode().Type())
	}
	_ = syscall.SetNonblock(int(f.Fd()), false)
	return f, nil
}

// replaceFile writes data to abs by creating a new file beside it and
// renaming it into place, through the root. A write never lands in an
// inode reached through another name: a hard link or a symlink named
// `notes.md` that points at `AGENTS.md` gets a fresh regular file, and
// `AGENTS.md` keeps its bytes (ADR-0073 final review R2 — the
// name-based verdict was Safe, and the in-place write went through the
// link).
//
// The deepest directory on the way that exists is opened once and
// everything after happens inside it: the check below, the directories
// still to make (each made and opened inside the one before), the
// temporary file and the rename. Its path is walked only that once, so a
// link swapped in later cannot move the write. A WriteJudge on ctx (the
// agent installs one) is then asked about the target as that directory
// really is: the decision was taken on the path as it was before the
// call ran, and a directory replaced by a link in between — by a child
// an earlier shell call left running — led a write judged an ordinary
// project file into .git/hooks or .claude (ADR-0127 §4).
//
// An existing regular file keeps its own permission bits. Replacing by
// rename installs a new inode, so the mode has to be carried across
// here rather than by each caller: leaving that to the call site is how
// write_file reset every file it overwrote to a literal 0644, taking
// the execute bit off scripts and widening 0600 files, while edit_file
// two files away passed the stat'd mode and was correct (review
// 2026-09-08, F-03). newFileMode applies only when rel does not exist,
// and a name that is a symlink or a directory is not a mode to inherit.
func (r *Registry) replaceFile(ctx context.Context, abs string, data []byte) error {
	root, rootDir, rel, release, err := r.rootForWrite(abs)
	if err != nil {
		return err
	}
	defer release()
	dirRel, base := filepath.Dir(rel), filepath.Base(rel)
	// The deepest directory on the way that exists is opened and held;
	// what is missing below it is created only after the judge, one
	// directory at a time inside the one held. MkdirAll before the judge
	// walked the path by name and made directories wherever a swapped
	// link led, even for a write it then refused.
	dir, missing, err := openDeepest(root, dirRel)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	if judge := writeJudge(ctx); judge != nil {
		real, err := landingPath(root, dir, rootDir, filepath.Join(append(missing, base)...))
		if err != nil {
			return fmt.Errorf("could not read back where %s lands, so it was not written: %w", abs, err)
		}
		if err := judge(real); err != nil {
			return err
		}
	}
	// A call abandoned while it was judged writes nothing.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w (nothing was written)", err)
	}
	for _, name := range missing {
		next, err := makeDirIn(dir, name)
		if err != nil {
			return err
		}
		_ = dir.Close()
		dir = next
	}
	perm, preserved := os.FileMode(newFileMode), false
	if st, err := dir.Lstat(base); err == nil && st.Mode().IsRegular() {
		perm, preserved = st.Mode().Perm(), true
	}
	tmp := fmt.Sprintf(".%s.gem-agent-%d.tmp", base, os.Getpid())
	f, err := dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	// OpenFile's mode is masked by the process umask, so a preserved
	// 0664 would land as 0644 under the usual 022. Chmod on the open
	// descriptor sets it exactly, and touches no path. A file that did
	// not exist keeps the umask, which is the operator's own default for
	// what they create — forcing newFileMode past it would widen files
	// under a restrictive umask, which is the defect this fixes.
	if preserved {
		if err := f.Chmod(perm); err != nil {
			_ = f.Close()
			_ = dir.Remove(tmp)
			return err
		}
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = dir.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = dir.Remove(tmp)
		return err
	}
	if err := dir.Rename(tmp, base); err != nil {
		_ = dir.Remove(tmp)
		return err
	}
	return nil
}

// openDeepest opens the deepest directory of dirRel (slash-separated,
// inside root) that exists, and returns the components below it that do
// not. Each prefix is opened from root, so a link on the way is followed
// as the root follows it — `packages/app/shared -> ../../shared` reaches
// the project's own shared/, which an open inside the previous
// component's root refused as an escape from it. What is held is the
// directory the write lands in; replaceFile reads its path back from the
// kernel and judges that, so how it was reached does not matter.
func openDeepest(root *os.Root, dirRel string) (*os.Root, []string, error) {
	if dirRel == "." {
		dir, err := openDirRoot(root, ".")
		return dir, nil, err
	}
	parts := strings.Split(filepath.ToSlash(dirRel), "/")
	for i := len(parts); i > 0; i-- {
		dir, err := openDirRoot(root, strings.Join(parts[:i], "/"))
		if err == nil {
			return dir, parts[i:], nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, err
		}
	}
	dir, err := openDirRoot(root, ".")
	if err != nil {
		return nil, nil, err
	}
	return dir, parts, nil
}

// makeDirIn creates name in the held directory dir and opens it, and
// checks that what it opened is the directory just made there: a link
// put in its place between the two would lead the write elsewhere, past
// the judge.
func makeDirIn(dir *os.Root, name string) (*os.Root, error) {
	if err := dir.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	next, err := openDirRoot(dir, name)
	if err != nil {
		return nil, err
	}
	here, err := heldPath(dir)
	if err == nil {
		var got string
		if got, err = heldPath(next); err == nil && !pathid.Same(got, filepath.Join(here, name)) {
			err = fmt.Errorf("%s changed while it was being created, so nothing was written", name)
		}
	}
	if err != nil {
		_ = next.Close()
		return nil, err
	}
	return next, nil
}

// heldPath is the kernel's path of a held directory.
func heldPath(h *os.Root) (string, error) {
	f, err := h.Open(".")
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	return sandbox.DescriptorPath(f)
}

// landingPath is where a write of base into the open directory dir
// lands, spelled as the registry spells root's path (rootDir): both
// open directories are read back from the kernel (DescriptorPath, so
// links are resolved and the case is the volume's) and dir's place
// under root is joined to rootDir. The rule tier compares paths with
// the registry's spelling, so the kernel's own spelling of the project
// (a case typed differently, /tmp for /private/tmp) would put every
// write outside it.
func landingPath(root, dir *os.Root, rootDir, base string) (string, error) {
	top, err := heldPath(root)
	if err != nil {
		return "", err
	}
	here, err := heldPath(dir)
	if err != nil {
		return "", err
	}
	if !pathid.Within(top, here) {
		// os.Root keeps every open inside the root; a directory read
		// back outside it is not a place to judge or to write.
		return "", fmt.Errorf("the directory read back as %s, outside %s", here, top)
	}
	under, err := pathid.Rel(top, here)
	if err != nil {
		return "", err
	}
	return filepath.Join(rootDir, under, base), nil
}

// RealPath resolves p as the file tools will open it — inside the
// roots, symlinks followed on the existing part — so a verdict about
// what the file IS is taken on the real name, not the spelling (final
// review R2: `notes.md` → `AGENTS.md`).
func (r *Registry) RealPath(p string) (string, error) {
	abs, err := r.resolvePath(p)
	if err != nil {
		return "", err
	}
	return resolveExisting(abs)
}

// statIn stats abs through its root.
func (r *Registry) statIn(abs string) (os.FileInfo, error) {
	root, rel, release, err := r.rootFor(abs)
	if err != nil {
		return nil, err
	}
	defer release()
	return root.Stat(rel)
}

// lstatIn lstats abs through its root.
func (r *Registry) lstatIn(abs string) (os.FileInfo, error) {
	root, rel, release, err := r.rootFor(abs)
	if err != nil {
		return nil, err
	}
	defer release()
	return root.Lstat(rel)
}

// readlinkIn reads the link at abs through its root.
func (r *Registry) readlinkIn(abs string) (string, error) {
	root, rel, release, err := r.rootFor(abs)
	if err != nil {
		return "", err
	}
	defer release()
	return root.Readlink(rel)
}

// gitignoreReader is the ignore package's FileReader through the
// roots: a regular file within cap, opened and read through its root,
// so a .gitignore or a directory above it swapped for an escaping
// link is refused at the open (review after v0.68.2).
func (r *Registry) gitignoreReader(path string, cap int64) ([]byte, error) {
	info, err := r.lstatIn(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > cap {
		return nil, fmt.Errorf("%s: not a regular file within %d bytes", path, cap)
	}
	data, more, err := r.readFileCapped(path, int(cap))
	if err != nil {
		return nil, err
	}
	if more {
		return nil, fmt.Errorf("%s: larger than %d bytes", path, cap)
	}
	return data, nil
}

// gitignoreReaderIn is gitignoreReader for a walk that holds the
// directory open (ADR-0125 §1): the same checks — not a link, a
// regular file, within the cap — on the .gitignore in dir, by its one
// name. The path the ignore package passes names that same file.
func gitignoreReaderIn(dir *os.Root) ignore.FileReader {
	return func(path string, cap int64) ([]byte, error) {
		name := filepath.Base(path)
		info, err := dir.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > cap {
			return nil, fmt.Errorf("%s: not a regular file within %d bytes", path, cap)
		}
		f, err := openRegular(func(flag int) (*os.File, error) { return dir.OpenFile(name, flag, 0) })
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		data, more, err := readAllCapped(f, int(cap))
		if err != nil {
			return nil, err
		}
		if more {
			return nil, fmt.Errorf("%s: larger than %d bytes", path, cap)
		}
		return data, nil
	}
}

// readDirOf lists the directory dir holds open, at most DirEntryCap
// entries; more reports that it had more (readDirIn's contract).
func readDirOf(dir *os.Root) (entries []os.DirEntry, more bool, err error) {
	f, err := dir.Open(".")
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	entries, err = f.ReadDir(DirEntryCap + 1)
	if err != nil && err != io.EOF {
		return nil, false, err
	}
	if len(entries) > DirEntryCap {
		return entries[:DirEntryCap], true, nil
	}
	return entries, false, nil
}

// openWalkStart opens the directory a walk starts at as a root of its
// own (ADR-0125 §1). release gives back the session root the start was
// opened through; call it after closing the returned root.
func (r *Registry) openWalkStart(abs string) (dir *os.Root, release func(), err error) {
	root, rel, release, err := r.rootFor(abs)
	if err != nil {
		return nil, nil, err
	}
	dir, err = openDirRoot(root, rel)
	if err != nil {
		release()
		return nil, nil, err
	}
	return dir, release, nil
}

// openDirRoot opens name, inside parent, as a root of its own — only if
// it is a directory, and without waiting. OpenRoot opens its last
// component with neither O_DIRECTORY nor O_NONBLOCK, so a FIFO at the
// name (named by the caller, or put where a directory was listed) would
// hold the walk past any cancel. Through "name/." the name is resolved
// as a directory on the way: anything else is refused at once
// (ENOTDIR), and a link is followed only where the root allows, as
// before (pre-release review of ADR-0125).
func openDirRoot(parent *os.Root, name string) (*os.Root, error) {
	return parent.OpenRoot(name + "/.")
}

// readForSearch reads a file for search_files: whole, within
// searchFileCap, text. A file that outgrew the cap between the
// listing and the read is not searched at all — a match past the cap
// would be missing from a result presented as complete (review after
// v0.68.2).
//
// Credential material is refused here, before the open (ADR-0086 §5,
// amended). The walk takes no path argument, so risk.credentialRead —
// which the degraded path was documented to fall back on — never sees
// it: without this, a machine where the cage could not be installed
// searched .env and printed the matching lines. The error is the
// permission error the caller already reports, so a refused file lands
// in the same footer whether the kernel refused it or this did. Inside
// the child the kernel still refuses what this misses, which is why
// the list stays the fast path and not the boundary (§2).
//
// skip says why a file was not searched, so the walk can count it
// (ADR-0096 §4): a "no match" over files that were never read is not
// the answer it looks like.
//
// The file is opened by its one name through dir, its directory's own
// handle (ADR-0125 §1): one open instead of one per directory above it.
// abs is the same file's full path, for the credential judgement.
func readForSearch(dir *os.Root, name, abs string) ([]byte, searchSkip, error) {
	if sandbox.CredentialPath(abs) {
		return nil, skipUnreadable, fs.ErrPermission
	}
	f, err := openRegular(func(flag int) (*os.File, error) { return dir.OpenFile(name, flag, 0) })
	if err != nil {
		return nil, skipUnreadable, err
	}
	data, more, err := readAllCapped(f, searchFileCap)
	_ = f.Close()
	if err != nil {
		return nil, skipUnreadable, err
	}
	if more {
		return nil, skipSize, nil
	}
	if bytes.IndexByte(data[:min(len(data), binarySniff)], 0) >= 0 {
		return nil, skipBinary, nil
	}
	return data, skipNone, nil
}

// readDirIn lists the directory at abs through its root: a directory
// swapped for a link that leads out between the walk's check and this
// call is refused at the open (review after v0.68.1 — the walks used
// os.ReadDir on the lexical path). At most DirEntryCap entries are
// returned; more reports that the directory had more (ADR-0072 §4.5 —
// ReadDir(-1) allocated every entry before any cap).
func (r *Registry) readDirIn(abs string) (entries []os.DirEntry, more bool, err error) {
	f, err := r.openRead(abs)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	entries, err = f.ReadDir(DirEntryCap + 1)
	if err != nil && err != io.EOF {
		return nil, false, err
	}
	if len(entries) > DirEntryCap {
		return entries[:DirEntryCap], true, nil
	}
	return entries, false, nil
}

// DirEntryCap bounds one directory listing the tools hold in memory.
const DirEntryCap = 10000

// readFileCapped reads at most cap bytes of abs through its root.
func (r *Registry) readFileCapped(abs string, cap int) ([]byte, bool, error) {
	f, err := r.openRead(abs)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	return readAllCapped(f, cap)
}

// readAllCapped reads at most cap bytes from f, reporting whether
// more followed — the file is never held whole (review after v0.68.0:
// os.ReadFile of a huge or sparse file could exhaust memory before the
// output cap applied).
func readAllCapped(f io.Reader, cap int) (data []byte, more bool, err error) {
	return bounded.ReadAll(f, cap)
}

// roots returns the directories the file tools may touch.
func (r *Registry) roots() []string {
	st := r.rootState()
	roots := []string{st.projectDir}
	if st.workDir != "" {
		roots = append(roots, st.workDir)
	}
	for _, a := range st.added {
		roots = append(roots, a.root.Dir)
	}
	return roots
}

// Register adds an external tool (MCP). Name collisions are errors — a
// duplicate would silently shadow one implementation.
func (r *Registry) Register(t *Tool) error {
	r.toolsMu.Lock()
	defer r.toolsMu.Unlock()
	if _, exists := r.tools[t.Name]; exists {
		return fmt.Errorf("tool %q already registered", t.Name)
	}
	r.tools[t.Name] = t
	r.order = append(r.order, t.Name)
	return nil
}

// Subset returns a registry exposing only the named tools, in the given
// order, sharing this registry's project confinement (the tool closures
// keep resolving paths against the same project directory). Unknown
// names are errors: a security-relevant allowlist that silently drops a
// typo would hide exactly the mistake it exists to prevent (ADR-0037).
func (r *Registry) Subset(names ...string) (*Registry, error) {
	sub := &Registry{
		projectDir:   r.projectDir,
		parent:       r, // roots are the parent's, rotation included
		execFn:       r.execFn,
		laneExec:     r.laneExec,
		enf:          r.enf,
		shellTimeout: r.shellTimeout,
		tools:        map[string]*Tool{},
		abandoned:    r.abandoned, // shared: the child's abandoned calls are the session's
	}
	r.toolsMu.RLock()
	defer r.toolsMu.RUnlock()
	for _, n := range names {
		t, ok := r.tools[n]
		if !ok {
			return nil, fmt.Errorf("subset: unknown tool %q", n)
		}
		sub.tools[n] = t
		sub.order = append(sub.order, n)
	}
	return sub, nil
}

// NoteAbandoned adjusts the count of abandoned calls still running
// (+1 when the floor gives up on a call, -1 when it finally returns).
func (r *Registry) NoteAbandoned(delta int64) { r.abandoned.Add(delta) }

// AbandonedRunning reports abandoned calls that have not returned yet,
// across this registry and every Subset sharing it.
func (r *Registry) AbandonedRunning() int { return int(r.abandoned.Load()) }

// RemoveByPrefix deletes every tool whose name starts with prefix and
// returns how many were removed — the MCP half of an integration
// reload (ADR-0039): all mcp__* adapters go before the connect path
// re-registers the fresh set.
func (r *Registry) RemoveByPrefix(prefix string) int {
	r.toolsMu.Lock()
	defer r.toolsMu.Unlock()
	removed := 0
	kept := r.order[:0]
	for _, n := range r.order {
		if strings.HasPrefix(n, prefix) {
			delete(r.tools, n)
			removed++
			continue
		}
		kept = append(kept, n)
	}
	r.order = kept
	// The reload re-derives what the filter removes, so yesterday's
	// answer must not survive it (ADR-0039 + ADR-0077).
	for n := range r.excluded {
		if strings.HasPrefix(n, prefix) {
			delete(r.excluded, n)
		}
	}
	keptPrefixes := r.excludedPrefixes[:0]
	for _, p := range r.excludedPrefixes {
		if !strings.HasPrefix(p, prefix) {
			keptPrefixes = append(keptPrefixes, p)
		}
	}
	r.excludedPrefixes = keptPrefixes
	return removed
}

// Remove drops exactly the named tools, and the exclusion notes filed
// under those names — one server's set, as the connect path recorded it.
// By name, not by prefix: a prefix that only attributes a transcript
// record can afford its two edges (a server named "foo__bar" sharing
// "foo"'s prefix; a name truncated past its prefix), and RemoveByPrefix
// kept them because it ran only before a whole-set reconnect. A prefix
// that removes for ONE server cannot — it took a live neighbour's tools
// with it, or nothing at all, and then every re-registration failed on
// "already registered" (pre-release review of the per-server reconnect).
func (r *Registry) Remove(names ...string) int {
	r.toolsMu.Lock()
	defer r.toolsMu.Unlock()
	removed := 0
	gone := make(map[string]bool, len(names))
	for _, n := range names {
		gone[n] = true
		delete(r.excluded, n)
		if _, ok := r.tools[n]; ok {
			delete(r.tools, n)
			removed++
		}
	}
	kept := r.order[:0]
	for _, n := range r.order {
		if !gone[n] {
			kept = append(kept, n)
		}
	}
	r.order = kept
	return removed
}

// ForgetExcludedPrefix withdraws NoteExcludedPrefix for one server, so a
// server turned back on is not still recorded as never started.
func (r *Registry) ForgetExcludedPrefix(prefix string) {
	kept := r.excludedPrefixes[:0]
	for _, p := range r.excludedPrefixes {
		if p != prefix {
			kept = append(kept, p)
		}
	}
	r.excludedPrefixes = kept
}

// NoteExcluded records that this registry name was removed by the MCP
// filter. The tool is not registered and never will be in this session;
// nothing about the call path changes.
func (r *Registry) NoteExcluded(name string) {
	if r.excluded == nil {
		r.excluded = map[string]bool{}
	}
	r.excluded[name] = true
}

// NoteExcludedPrefix records that every registry name under this prefix
// was removed — a whole server the session never started.
func (r *Registry) NoteExcludedPrefix(prefix string) {
	for _, p := range r.excludedPrefixes {
		if p == prefix {
			return
		}
	}
	r.excludedPrefixes = append(r.excludedPrefixes, prefix)
}

// Excluded reports whether this name was removed by the MCP filter,
// which is how the executor tells "the operator took this away" from
// "no such tool has ever existed" — a distinction the transcript keeps
// and the model is deliberately not given (ADR-0077 §5).
func (r *Registry) Excluded(name string) bool {
	if r.excluded[name] {
		return true
	}
	for _, p := range r.excludedPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	if r.parent != nil {
		return r.parent.Excluded(name)
	}
	return false
}

// Get returns a tool by name.
func (r *Registry) Get(name string) (*Tool, bool) {
	r.toolsMu.RLock()
	defer r.toolsMu.RUnlock()
	t, ok := r.tools[name]
	return t, ok
}

// List returns tools in registration order.
func (r *Registry) List() []*Tool {
	r.toolsMu.RLock()
	defer r.toolsMu.RUnlock()
	out := make([]*Tool, 0, len(r.order))
	for _, n := range r.order {
		out = append(out, r.tools[n])
	}
	return out
}

// ViewImageName is the tool that attaches an in-project image to the
// conversation as visual input (ADR-0012). The agent special-cases it:
// a Gemini function response cannot carry an image part, so the tool
// result is metadata and the agent follows it with a user-role message
// carrying the actual image (loaded via ReadImage).
const ViewImageName = "view_image"

// ShowImageName is the tool that puts an image on the OPERATOR's screen
// (ADR-0091). It is view_image's counterpart and the pair differs in one
// thing, the audience: view_image attaches pixels to the conversation so
// the MODEL can look, this one draws them in the terminal so the operator
// can. Both read the same way, through the same cage and the same path
// judging — which is what lets a model-named path reach the screen at all
// (ADR-0090 §2's withdrawal: a read the VIEW layer performs is invisible
// to every enforcer; a read a TOOL performs is judged like any other).
const ShowImageName = "show_image"

// ShellExecName is the one tool whose effect is a whole command line
// rather than a named argument, which is why several layers treat it
// specially — the approval detail, and the per-command policy and
// learning of ADR-0045.
const ShellExecName = "shell_exec"

// imageExts gates ReadImage and read_file's refusal. The bytes are
// sniffed separately; the extension only routes.
var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true,
	".gif": true, ".heic": true, ".heif": true,
}

func isImageExt(p string) bool { return imageExts[strings.ToLower(filepath.Ext(p))] }

// sniffImage returns the image MIME the bytes prove, or "" — the
// magics http.DetectContentType knows plus HEIC/HEIF, which it does
// not (ADR-0072 §4.8: the advertised format was refused). A HEIF file
// is an ISO BMFF whose first box is `ftyp` with a HEIF brand; the box
// length and the brand list are checked, not just the four letters.
func sniffImage(data []byte) string {
	if mime := http.DetectContentType(data); strings.HasPrefix(mime, "image/") {
		return mime
	}
	return heifMIME(data)
}

// heifMIME identifies a HEIF/HEIC file by its ftyp box, or "".
func heifMIME(data []byte) string {
	if len(data) < 16 || string(data[4:8]) != "ftyp" {
		return ""
	}
	size := int(uint32(data[0])<<24 | uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3]))
	if size < 16 || size > len(data) || size%4 != 0 {
		return "" // a box that does not fit its file is not a file
	}
	// The major brand decides (pre-release review: an AVIF or an MP4
	// carrying mif1 in its compatible list read as HEIF). Only a
	// generic major brand (mif1) defers to the compatible list, and
	// then only to the HEIC brands.
	major := string(data[8:12])
	switch major {
	case "heic", "heix", "hevc", "hevx", "heim", "heis":
		return "image/heic"
	case "heif", "mif1":
		for i := 16; i+4 <= size; i += 4 {
			switch string(data[i : i+4]) {
			case "heic", "heix", "hevc", "hevx", "heim", "heis":
				return "image/heic"
			}
		}
		if major == "heif" {
			return "image/heif"
		}
		return "image/heif"
	}
	return ""
}

// maxImageBytes bounds one attached image. An oversized image is
// refused whole — a truncated PNG is not a smaller picture, it is a
// broken file.
const maxImageBytes = 8 * 1024 * 1024

// ReadImage loads an in-project image for attachment: same confinement
// as every other file tool, plus a content sniff so a renamed binary
// cannot masquerade as a picture.
func (r *Registry) ReadImage(p string) (data []byte, mime string, err error) {
	abs, err := r.resolvePath(p)
	if err != nil {
		return nil, "", err
	}
	if !isImageExt(abs) {
		return nil, "", fmt.Errorf("%s does not look like an image file", p)
	}
	f, err := r.openRead(abs)
	if err != nil {
		return nil, "", fmt.Errorf("unreadable: %w", err)
	}
	defer func() { _ = f.Close() }()
	// The size gate runs before the read, so an oversized (or sparse)
	// file is refused without being held in memory.
	if st, err := f.Stat(); err == nil && st.Size() > maxImageBytes {
		return nil, "", fmt.Errorf("image is %d bytes; the limit is %d", st.Size(), maxImageBytes)
	}
	data, more, err := readAllCapped(f, maxImageBytes)
	if err != nil {
		return nil, "", fmt.Errorf("unreadable: %w", err)
	}
	if more {
		return nil, "", fmt.Errorf("image exceeds the %d byte limit", maxImageBytes)
	}
	mime = sniffImage(data)
	if mime == "" {
		return nil, "", fmt.Errorf("not an image (detected %s)", http.DetectContentType(data))
	}
	return data, mime, nil
}

func (r *Registry) viewImage() *Tool {
	return &Tool{
		Name: ViewImageName,
		Description: "Attach an image file from the project to the conversation as visual input " +
			"(screenshots fetched by tools, extracted images, diagrams). The image itself arrives " +
			"in the next message; this call returns confirmation. Read-only. " +
			"PNG, JPEG, WebP, GIF, HEIC.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "image path relative to the project root"},
			},
			"required": []string{"path"},
		},
		Mutating: false,
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			// The kernel adjudicates this read (ADR-0086 §1): in the
			// child, credential material cannot be opened at all.
			if out, err, ok := r.viaChild(ctx, "view_image", args); ok {
				return out, err
			}
			p, _ := args["path"].(string)
			data, mime, err := r.ReadImage(p)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("image attached: %s (%s, %d bytes) — it follows in the next message as visual input", p, mime, len(data)), nil
		},
	}
}

// intArg reads an integer tool argument (JSON numbers arrive as
// float64). 0 means absent — line numbers here are 1-based.
// ShowImageFunc draws an image on the operator's screen. It returns the
// reason it could not, so the tool result can say so: the operator sees
// nothing on a refusal by design (ADR-0089), and a model that is told
// nothing either would report a picture that is not there.
type ShowImageFunc func(data []byte, mime string) error

// SetShowImage injects the screen. Unset — every entrance that is not an
// interactive TUI, and every test — the tool reads and judges exactly as
// it would, then says it had nowhere to draw.
func (r *Registry) SetShowImage(fn ShowImageFunc) {
	r.showMu.Lock()
	r.show = fn
	r.showMu.Unlock()
}

func (r *Registry) showImageFn() ShowImageFunc {
	r.showMu.RLock()
	defer r.showMu.RUnlock()
	return r.show
}

// ShowImageFormats is what show_image tells the model it can draw. This
// package cannot import the drawing package (the screen is injected), so the
// words are repeated here and cmd's TestShowImagePromisesWhatTheScreenDraws
// holds them equal to termimg.Formats.
const ShowImageFormats = "PNG or JPEG"

func (r *Registry) showImage() *Tool {
	return &Tool{
		Name: ShowImageName,
		Description: "Show an image file to the OPERATOR, drawn in their terminal " +
			"(a chart you generated, a screenshot you were asked about). The operator " +
			"sees it; you do not — use view_image to look at an image yourself. " +
			"Read-only. " + ShowImageFormats + ", up to 2 MiB; anything else is refused with the reason.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string", "description": "image path relative to the project root"},
			},
			"required": []string{"path"},
		},
		Mutating: false,
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			// The kernel adjudicates the read in the child, exactly as
			// for view_image (ADR-0086 §1): credential material cannot
			// be opened there at all. The child has no screen, so it
			// proves the open is allowed and the parent then reads the
			// bytes it will draw — the same two-step view_image's
			// attachment already uses.
			if out, err, ok := r.viaChild(ctx, ShowImageName, args); ok && err != nil {
				return out, err
			}
			p, _ := args["path"].(string)
			data, mime, err := r.ReadImage(p)
			if err != nil {
				return "", err
			}
			show := r.showImageFn()
			if show == nil {
				return fmt.Sprintf("not shown: this session has no screen to draw on (%s, %s, %d bytes) — tell the operator the path", p, mime, len(data)), nil
			}
			if err := show(data, mime); err != nil {
				return fmt.Sprintf("not shown: %v (%s, %s, %d bytes) — tell the operator the path", err, p, mime, len(data)), nil
			}
			return fmt.Sprintf("shown to the operator: %s (%s, %d bytes)", p, mime, len(data)), nil
		},
	}
}

func intArg(args map[string]any, key string) int {
	if f, ok := args[key].(float64); ok && f > 0 {
		return int(f)
	}
	return 0
}

// sliceLines applies an optional 1-based inclusive line window (ADR-0014).
// A partial view must never masquerade as the whole file, so any window
// gets a trailing note in the established truncation style.
func sliceLines(content string, start, end int) (string, string, error) {
	if start == 0 && end == 0 {
		return content, "", nil
	}
	lines := strings.Split(content, "\n")
	// A newline-terminated file splits into a phantom empty final
	// element; counting it reported N one high and accepted a window on
	// a line that does not exist (ADR-0021).
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	total := len(lines)
	if start == 0 {
		start = 1
	}
	if start > total {
		return "", "", fmt.Errorf("start_line %d is beyond the end of the file (%d lines)", start, total)
	}
	if end == 0 || end > total {
		end = total
	}
	if end < start {
		return "", "", fmt.Errorf("end_line %d is before start_line %d", end, start)
	}
	note := fmt.Sprintf("\n[showing lines %d–%d of %d]", start, end, total)
	return strings.Join(lines[start-1:end], "\n"), note, nil
}

// readWindow is sliceLines over a stream: lines are read one at a
// time, only the requested window is kept, and no single line is held
// beyond cap bytes (a sparse file is one enormous line). The total
// line count in the note still needs the whole stream walked, which
// is bounded in memory, not in time — ctx is consulted as it goes.
func readWindow(ctx context.Context, f io.Reader, start, end, cap int) (string, string, error) {
	content, note, cutLines, dropped, err := readWindowLines(ctx, f, start, end, cap)
	if err != nil {
		return "", "", err
	}
	if cutLines > 0 {
		// A line longer than the cap is shown cut; the reader is told
		// (ADR-0072 §4.5 — the cut was silent).
		note += fmt.Sprintf("\n[%d line(s) longer than %d bytes were cut]", cutLines, cap)
	}
	if dropped > 0 {
		// Lines of the window past the cap are not shown; said here,
		// whatever the caller's byte marker does (pre-release review:
		// a window landing exactly on the cap dropped lines silently).
		note += fmt.Sprintf("\n[%d more line(s) of the window not shown — the %d-byte cap was reached]", dropped, cap)
	}
	return content, note, nil
}

func readWindowLines(ctx context.Context, f io.Reader, start, end, cap int) (content, note string, cutLines, dropped int, err error) {
	if start == 0 && end == 0 {
		// One byte past the cap, so the caller's truncate sees the
		// overflow and marks it.
		data, _, err := bounded.ReadAll(f, cap+1)
		if err != nil {
			return "", "", 0, 0, err
		}
		return string(data), "", 0, 0, nil
	}
	if start == 0 {
		start = 1
	}
	if end != 0 && end < start {
		return "", "", 0, 0, fmt.Errorf("end_line %d is before start_line %d", end, start)
	}
	br := bufio.NewReaderSize(f, 64*1024)
	var kept []string
	keptBytes := 0
	total := 0
	for {
		if total%1024 == 0 {
			if err := ctx.Err(); err != nil {
				return "", "", 0, 0, err
			}
		}
		line, cut, err := readLineCapped(br, cap)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", "", 0, 0, err
		}
		total++
		if total >= start && (end == 0 || total <= end) {
			if keptBytes > cap {
				dropped++ // in the window, past the cap: counted, not shown
				continue
			}
			kept = append(kept, line)
			keptBytes += len(line) + 1
			if cut {
				cutLines++
			}
		}
	}
	if start > total {
		return "", "", 0, 0, fmt.Errorf("start_line %d is beyond the end of the file (%d lines)", start, total)
	}
	if end == 0 || end > total {
		end = total
	}
	note = fmt.Sprintf("\n[showing lines %d–%d of %d]", start, end, total)
	return strings.Join(kept, "\n"), note, cutLines, dropped, nil
}

// readLineCapped returns the next line without its newline, keeping
// at most cap bytes of it and discarding the rest — cut reports that a
// cut happened; io.EOF when no line remains (a file's trailing newline
// does not start a phantom line — the sliceLines rule).
func readLineCapped(br *bufio.Reader, cap int) (line string, cut bool, err error) {
	var buf []byte
	finish := func() string {
		if cut {
			// The cut landed on a byte; drop an incomplete trailing rune
			// (ADR-0072 §4.8 — a Japanese line ended in a broken byte).
			buf = bounded.TrimIncompleteRune(buf)
		}
		return strings.TrimSuffix(string(buf), "\n")
	}
	for {
		chunk, err := br.ReadSlice('\n')
		// The newline is not payload: a complete line of exactly cap
		// bytes is whole (pre-release review — it was reported cut).
		payload := strings.TrimSuffix(string(chunk), "\n")
		if len(buf) < cap {
			take := payload
			if len(buf)+len(take) > cap {
				take = take[:cap-len(buf)]
				cut = true
			}
			buf = append(buf, take...)
		} else if len(payload) > 0 {
			cut = true
		}
		switch err {
		case nil:
			return finish(), cut, nil
		case bufio.ErrBufferFull:
			continue
		case io.EOF:
			if len(chunk) == 0 && len(buf) == 0 && !cut {
				return "", false, io.EOF
			}
			return finish(), cut, nil
		default:
			return "", false, err
		}
	}
}

// --- path confinement ---

// within is pathid.Within (ADR-0101): one comparison for every
// containment check, in the volume's sense of a name.
func within(base, p string) bool {
	return pathid.Within(base, p)
}

// withinAny reports whether p sits under any of the roots.
func withinAny(roots []string, p string) bool {
	for _, base := range roots {
		if within(base, p) {
			return true
		}
	}
	return false
}

// resolveExisting resolves symlinks on the deepest existing ancestor of
// path and rejoins the non-existing remainder, so a not-yet-created file
// under a symlinked directory still gets containment-checked against the
// real location.
func resolveExisting(path string) (string, error) {
	var suffix []string
	cur := path
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		suffix = append([]string{filepath.Base(cur)}, suffix...)
		cur = parent
	}
	real, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{real}, suffix...)...), nil
}

// resolvePath confines p to the registry's roots: the project directory
// and, when set, the session work directory. A relative path is always
// relative to the PROJECT — the work directory is reached by the
// absolute path the session prompt names, so an unqualified "report.md"
// keeps meaning the project file it has always meant.
//
// String-level checks alone are insufficient — a symlink inside a root
// pointing outside would pass them — so the real path is checked too.
// OS-level containment for child processes is the sandbox's job
// (ADR-0001); this guards the built-in file tools.
func (r *Registry) resolvePath(p string) (string, error) {
	if p == "" {
		return "", errors.New("path is required")
	}
	abs := p
	if !filepath.IsAbs(p) {
		abs = filepath.Join(r.projectDir, p)
	}
	abs = filepath.Clean(abs)
	if !withinAny(r.roots(), abs) {
		return "", fmt.Errorf("path escapes the project directory: %s", p)
	}
	real, err := resolveExisting(abs)
	if err != nil {
		// Deliberately not %w: the OS error names the path where
		// resolution stumbled, which for an escaping link chain lies
		// OUTSIDE the roots — an error message must not leak
		// out-of-project path fragments to the model (ADR-0021).
		return "", fmt.Errorf("resolve %s: a link in the path is broken or its target is not accessible", p)
	}
	if !withinAny(r.roots(), real) {
		return "", fmt.Errorf("path escapes the project directory via symlink: %s", p)
	}
	return abs, nil
}

func strArg(args map[string]any, key string) (string, bool) {
	v, ok := args[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := cutRunes(s, limit)
	return cut + fmt.Sprintf("\n[output truncated: %d of %d bytes shown]", len(cut), len(s))
}

// cutRunes truncates s to at most n bytes without splitting a UTF-8
// sequence (review after v0.68.2: a byte cut through a Japanese
// character left a broken tail in what the model was sent).
func cutRunes(s string, n int) string {
	return string(bounded.CutRunes([]byte(s), n))
}

// --- tools ---

func (r *Registry) listFiles() *Tool {
	return &Tool{
		Name: "list_files",
		Description: "List directory entries inside the project. Directories are " +
			"suffixed with '/'; dependency/build directories and .gitignore'd entries are " +
			"marked [ignored] — prefer not to descend into those. Use this to explore the " +
			"project structure before reading or editing.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Directory path relative to the project root. Omit or '.' for the project root.",
				},
			},
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			p, _ := strArg(args, "path")
			if p == "" {
				p = "."
			}
			dir, err := r.resolvePath(p)
			if err != nil {
				return "", err
			}
			entries, more, err := r.readDirIn(dir)
			if err != nil {
				return "", err
			}
			rules := ignore.RootWith(r.projectDir, dir, false, r.gitignoreReader)
			var names []string
			for _, e := range entries {
				n := e.Name()
				if e.IsDir() {
					n += "/"
				}
				// Annotation only — the entry is still listed. A
				// non-recursive listing is not the enumeration cost
				// ADR-0052 removes; the marker just teaches the model
				// not to descend before it tries.
				if rules.Ignored(e.Name(), e.IsDir()) {
					n += " [ignored]"
				}
				names = append(names, n)
			}
			sort.Strings(names)
			total := len(names)
			if total > listCap {
				names = names[:listCap]
				names = append(names, fmt.Sprintf("[%d more entries not shown]", total-listCap))
			}
			if more {
				names = append(names, fmt.Sprintf("[the directory has more than %d entries — the listing stopped there]", DirEntryCap))
			}
			if len(names) == 0 {
				return "(empty directory)", nil
			}
			return strings.Join(names, "\n"), nil
		},
	}
}

func (r *Registry) readFile() *Tool {
	return &Tool{
		Name: "read_file",
		Description: "Read a file inside the project and return its content. " +
			"Pass start_line/end_line (1-based, inclusive) to read a window instead of the whole " +
			"file — pair with search_files results (path:line) and prefer windows for large files: " +
			"everything read here is replayed on every later round. Large reads are truncated. " +
			"Pass offset/length (bytes) instead to read by position — a negative offset counts " +
			"from the end; this reaches every byte of a long single-line file, such as a saved tool result. " +
			"A credential file (.env, keys, credential stores) is read only with the operator's approval.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "File path relative to the project root.",
				},
				"start_line": map[string]any{
					"type":        "integer",
					"description": "First line to read (1-based). Omit to read from the top.",
				},
				"end_line": map[string]any{
					"type":        "integer",
					"description": "Last line to read (inclusive). Omit to read to the end.",
				},
				"offset": map[string]any{
					"type":        "integer",
					"description": "First byte to read (0-based); negative counts from the end (-500 = the last 500 bytes). Not with start_line/end_line.",
				},
				"length": map[string]any{
					"type":        "integer",
					"description": fmt.Sprintf("Bytes to read from offset (default %d, at most %d). Not with start_line/end_line.", OutputCap, readCap),
				},
			},
			"required": []string{"path"},
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			// The kernel adjudicates this read (ADR-0086 §1): in the
			// child, credential material cannot be opened at all.
			if out, err, ok := r.viaChild(ctx, "read_file", args); ok {
				return out, err
			}
			p, ok := strArg(args, "path")
			if !ok {
				return "", errors.New("path is required")
			}
			abs, err := r.resolvePath(p)
			if err != nil {
				return "", err
			}
			if isImageExt(p) {
				return "", fmt.Errorf("%s is an image — use the view_image tool to look at it (read_file would return unusable binary)", p)
			}
			f, err := r.openRead(abs)
			if err != nil {
				return "", err
			}
			defer func() { _ = f.Close() }()
			bw, err := byteWindowArgs(args)
			if err != nil {
				return "", err
			}
			if bw.set {
				return readBytes(f, bw)
			}
			// Streamed, never held whole (review after v0.68.0): the
			// window and the cap apply as the file is read, so a huge or
			// sparse file costs bounded memory whatever its size.
			content, note, err := readWindow(ctx, f, intArg(args, "start_line"), intArg(args, "end_line"), readCap)
			if err != nil {
				return "", err
			}
			out := content
			if len(content) > readCap {
				// offset=N names a byte of the FILE, which the cut content
				// is only on the whole-file path: a line window starts
				// elsewhere and re-joins its lines.
				windowed := intArg(args, "start_line") > 0 || intArg(args, "end_line") > 0
				// The marker names the file's real size, which the
				// streamed read never held.
				total := int64(len(content))
				if st, err := f.Stat(); err == nil && st.Size() > total {
					total = st.Size()
				}
				cut := cutRunes(content, readCap)
				// The route to the rest rides with the cut (ADR-0096 §2):
				// offset reaches what a line window cannot — the tail of
				// one long line.
				if windowed {
					out = cut + fmt.Sprintf("\n[output truncated: %d of %d bytes shown]", len(cut), total)
				} else {
					out = cut + fmt.Sprintf("\n[output truncated: %d of %d bytes shown — offset=%d reads on]", len(cut), total, len(cut))
				}
			}
			// The window note goes AFTER any truncation note, and the
			// content itself stays raw (no line-number prefixes): numbered
			// output would poison edit_file's exact-match contract the
			// moment the model copies what it read.
			return out + note, nil
		},
	}
}

const (
	// shrinkGuardMinBytes: existing files smaller than this may be
	// overwritten freely — a small diff is cheap to review, and tiny
	// files hit high shrink ratios with legitimate edits (ADR-0051).
	shrinkGuardMinBytes = 2048
	// shrinkGuardPct: overwriting an existing file with content below
	// this percentage of its current size is refused without an
	// explicit allow_shrink — a whole-file rewrite that shrinks is the
	// signature of a regeneration that summarized away content.
	shrinkGuardPct = 70
)

func (r *Registry) writeFile() *Tool {
	return &Tool{
		Name: "write_file",
		Description: "Create a new file inside the project with the given content, or deliberately replace " +
			"an existing one whole. Parent directories are created as needed. For changes to an existing " +
			"file — even large revisions — prefer edit_file: write_file replaces the WHOLE file, and " +
			"everything not reproduced verbatim in content is destroyed. An overwrite that shrinks an " +
			"existing file substantially is refused unless allow_shrink is true. " +
			"To keep a saved tool result — an MCP result gem-agent saved in the work directory — or any " +
			"other existing file, give from instead of content: the file is copied byte for byte and its " +
			"sha256 reported, so the copy is the result itself, not a rewrite of it.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "File path relative to the project root.",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "The complete new file content (NOT a diff, NOT the user's request text). Omit when from is given.",
				},
				"from": map[string]any{
					"type": "string",
					"description": "Path of an existing file to copy byte for byte instead of content — a saved " +
						"tool result in the work directory, or a file in the project. The whole file is copied.",
				},
				"allow_shrink": map[string]any{
					"type": "boolean",
					"description": "Set true only when replacing an existing file with much smaller content " +
						"is intentional. Without it a substantial shrink is refused, so a partial rewrite " +
						"cannot silently destroy the rest of the file.",
				},
			},
			"required": []string{"path"},
		},
		Mutating: true,
		Annotate: func(args map[string]any) string {
			p, ok := strArg(args, "path")
			if !ok {
				return ""
			}
			var lines []string
			var size int
			if from, ok := strArg(args, "from"); ok && from != "" {
				// The operator approving a copy sees what is copied
				// (ADR-0105 §2): a copy carries no content argument, and
				// an empty detail would be an approval given blind.
				line, n := r.describeCopySource(from)
				if line == "" {
					return ""
				}
				lines, size = append(lines, line), n
			} else if content, ok := strArg(args, "content"); ok {
				size = len(content)
			} else {
				return ""
			}
			if abs, err := r.resolvePath(p); err == nil {
				if info, err := r.statIn(abs); err == nil && !info.IsDir() {
					lines = append(lines, fmt.Sprintf("replaces existing file: %s → %s", sizeLabel(info.Size()), sizeLabel(int64(size))))
				}
			}
			return strings.Join(lines, "\n")
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			p, ok := strArg(args, "path")
			if !ok {
				return "", errors.New("path is required")
			}
			content, hasContent := strArg(args, "content")
			from, hasFrom := strArg(args, "from")
			hasFrom = hasFrom && from != ""
			if hasFrom && content == "" {
				// An empty content beside from is a model filling every
				// field, not a request for an empty file.
				hasContent = false
			}
			switch {
			case hasContent && hasFrom:
				return "", errors.New("give content or from, not both: from copies an existing file, content writes new text")
			case !hasContent && !hasFrom:
				return "", errors.New("content is required (or from, to copy an existing file)")
			}
			abs, err := r.resolvePath(p)
			if err != nil {
				return "", err
			}
			var sum string
			if hasFrom {
				data, err := r.readCopySource(ctx, from)
				if err != nil {
					return "", err
				}
				content = string(data)
				h := sha256.Sum256(data)
				sum = hex.EncodeToString(h[:])
			}
			allowShrink, _ := args["allow_shrink"].(bool)
			// With from, content is the source's bytes, so the guard
			// compares the source's size (ADR-0105 §2).
			if info, err := r.statIn(abs); err == nil && !info.IsDir() &&
				info.Size() >= shrinkGuardMinBytes && !allowShrink &&
				int64(len(content))*100 < info.Size()*shrinkGuardPct {
				return "", fmt.Errorf("refusing to replace %s (%s) with much smaller content (%s): "+
					"a whole-file rewrite destroys everything not reproduced verbatim. Use edit_file "+
					"for targeted changes, or re-read the file and pass allow_shrink=true if this "+
					"shrink is intentional (file unchanged)",
					p, sizeLabel(info.Size()), sizeLabel(int64(len(content))))
			}
			if err := ctx.Err(); err != nil {
				return "", err
			}
			if err := r.replaceFile(ctx, abs, []byte(content)); err != nil {
				return "", err
			}
			if !hasFrom {
				return fmt.Sprintf("wrote %d bytes to %s", len(content), p), nil
			}
			// The copy is checked, not assumed: what landed is read back
			// and must hash to what was read.
			if got, err := r.hashFile(abs); err != nil {
				return "", fmt.Errorf("the copy to %s could not be read back to check it (%v); treat %s as unreliable", p, err, p)
			} else if got != sum {
				return "", fmt.Errorf("the copy to %s does not match its source (sha256 %s, wrote %s); treat %s as unreliable", p, sum, got, p)
			}
			return fmt.Sprintf("copied %d bytes from %s to %s (sha256 %s)", len(content), from, p, sum), nil
		},
	}
}

// describeCopySource is the detail line for a copy: which file, and how
// large, so a copy is never an approval given blind. It stats and reads
// nothing: Describe calls Annotate for every call, its text reaches the
// activity trace and the audit telemetry, and a source's bytes — a DWH
// row — must not travel there, nor a 32 MiB read run outside the floor
// (independent review). It returns "" when the source is not one regular
// file — the call will fail with the reason — and for credential
// material, which the rule tier blocks.
func (r *Registry) describeCopySource(from string) (string, int) {
	if sandbox.CredentialPath(from) {
		return "", 0
	}
	abs, err := r.resolvePath(from)
	if err != nil {
		return "", 0
	}
	info, err := r.statIn(abs)
	if err != nil || !info.Mode().IsRegular() {
		return "", 0
	}
	return fmt.Sprintf("copies %s (%s)", from, sizeLabel(info.Size())), int(info.Size())
}

// hashFile returns the hex sha256 of abs, read through its root.
func (r *Registry) hashFile(abs string) (string, error) {
	f, err := r.openRead(abs)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// sizeLabel renders a byte count for guard errors and annotations.
func sizeLabel(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%dKB", n/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// SetLaneExec installs the lane-aware runner (ADR-0073) and what the
// runtime verified about the sandbox: enf.ReadLane lets a read-lane
// call run without approval; enf.Confined false is the unconfined mode
// the agent treats as the operator's alone.
func (r *Registry) SetLaneExec(fn LaneExecFunc, enf sandbox.Enforcement) {
	// Under rootsMu like the roots: /clear rotates from the UI goroutine
	// while an abandoned call may still be reading (review F6).
	r.rootsMu.Lock()
	r.laneExec = fn
	r.enf = enf
	r.rootsMu.Unlock()
}

// laneState reads the runner and the enforcement under the lock.
func (r *Registry) laneState() (LaneExecFunc, sandbox.Enforcement) {
	if r.parent != nil {
		return r.parent.laneState()
	}
	r.rootsMu.RLock()
	defer r.rootsMu.RUnlock()
	return r.laneExec, r.enf
}

// ReadLane reports whether shell_exec has a verified, kernel-enforced
// read lane.
func (r *Registry) ReadLane() bool {
	_, enf := r.laneState()
	return enf.ReadLane
}

// Confined reports whether shell commands run under sandbox-exec at
// all. A registry with no lane runner (tests) reports confined: the
// unconfined floor is for the operator's explicit --no-sandbox.
func (r *Registry) Confined() bool {
	fn, enf := r.laneState()
	return fn == nil || enf.Confined
}

// ShellLane reads the lane a shell_exec call declares; a missing or
// unparseable declaration is the read lane (the tightest cage).
func ShellLane(args map[string]any) sandbox.Lane {
	access, _ := args["access"].(string)
	lane, err := sandbox.ParseLane(access)
	if err != nil {
		return sandbox.LaneRead
	}
	return lane
}

// readLaneDeniedNote tells the model which lane to ask for when the
// kernel refused something in the read lane.
const readLaneDeniedNote = "\n[the read lane denied an operation — the sandbox allows no writes outside scratch, no network, no preference writes and no IPC-capable programs there; if the command must do one of those, call shell_exec again with access: \"write\" (or \"operator\" for the instruction/configuration files and credentials, which asks the user)]"

// writeLaneDeniedNote names the one thing the write lane denies inside
// the project: the files later sessions trust — so `git init`, `git
// clone`, `git remote add` (they write .git/config and hooks) and an
// edit of AGENTS.md need the operator lane, and the model is told
// rather than left to retry (agent-board review of ADR-0073).
const writeLaneDeniedNote = "\n[the write lane denied a write — inside the project it denies only the instruction/configuration files (AGENTS.md, CLAUDE.md, .mcp.json, .gem-agent.toml, .lagent.toml, .claude/) and .git/hooks, .git/info, .git/config, their copies under .git/modules/ and any .git/.../commondir (so git init, clone, remote add and git submodule add/update land here), renaming or removing a directory that contains one of those files, plus credential reads; if the command must do that, call shell_exec again with access: \"operator\", which asks the user. A write outside the project, the work directory, the scratch directories and any directory the user added for write is denied in every lane, the operator lane included]"

func (r *Registry) shellExec() *Tool {
	return &Tool{
		Name: ShellExecName,
		Description: "Run a shell command (bash) with the project root as the working directory. " +
			"The OS sandbox enforces the lane you declare with `access`. " +
			"Declare \"read\" (default) for inspection — ls, cat, grep, git status/diff/log, jq — and for compiling, vetting and testing (the toolchain cache lives in the lane's scratch): it runs without approval and can write only its own temporary directory ($TMPDIR): no project or work-directory writes, no network, no IPC or system settings. " +
			"Declare \"write\" up front for anything that changes files, installs, commits, uses the network, or writes a binary into the project; it may write the project, $GEMAGENT_WORK_DIR and any directory the user added for write, and is approval-gated. " +
			"Declare \"operator\" only when the command must change the instruction/configuration files (AGENTS.md, CLAUDE.md, AGENT.md, GEMINI.md, .mcp.json, .gem-agent.toml, .lagent.toml, .claude/) or .git hooks/info/config, a submodule's included (git init, clone, remote add, git submodule add or update), or read credential files; the user always decides. " +
			"A command refused in a lane with 'Operation not permitted' needs the wider lane it names, not a retry. " +
			"Long output keeps its head and tail and is saved whole in the work directory (not in the operator lane); the note names the bytes shown and the file. The exit status is reported when non-zero.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "The shell command to run.",
				},
				"access": map[string]any{
					"type":        "string",
					"enum":        []string{"read", "write", "operator"},
					"description": "The capability lane: read (default) for inspection and read-only tooling, write for commands that change files or use the network, operator for commands that must touch instruction/configuration files or credentials.",
				},
			},
			"required": []string{"command"},
		},
		Mutating: true,
		MutatesWith: func(args map[string]any) bool {
			// A read-lane call changes nothing the kernel lets it change —
			// when the kernel is there to enforce that. An access value
			// that names no lane is not a read-lane call (review F7).
			access, _ := args["access"].(string)
			if lane, err := sandbox.ParseLane(access); err != nil || lane != sandbox.LaneRead {
				return true
			}
			return !r.ReadLane()
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			command, ok := strArg(args, "command")
			if !ok || command == "" {
				return "", errors.New("command is required")
			}
			access, _ := args["access"].(string)
			lane, err := sandbox.ParseLane(access)
			if err != nil {
				return "", err
			}
			cctx, cancel := context.WithTimeout(ctx, r.shellTimeout)
			defer cancel()
			var cmd *exec.Cmd
			if laneExec, _ := r.laneState(); laneExec != nil {
				cmd = laneExec(cctx, command, lane)
			} else {
				cmd = r.execFn(cctx, command)
			}
			cmd.Dir = r.projectDir
			hardenExec(cmd)
			// The output is bounded as it arrives (ADR-0072 §4.5):
			// CombinedOutput held everything until exit, so a command
			// printing without end exhausted memory before the cap ran.
			// Past the cap it keeps head and tail and saves the whole
			// (ADR-0096 §3).
			open, noSave, release := r.shellSpoolOpener(lane == sandbox.LaneOperator, r.Confined())
			defer release()
			out := newShellOutput(OutputCap, shellSpoolCap, open, noSave)
			cmd.Stdout, cmd.Stderr = out, out
			err = cmd.Run()
			out.Close()
			result := out.String()
			if cctx.Err() == context.DeadlineExceeded {
				return result + fmt.Sprintf("\n[command timed out after %s]", r.shellTimeout), nil
			}
			// The command exited but a child it left behind still held
			// the output pipe past WaitDelay (a `… &` in a start
			// script). Go reports that as an error; the output before
			// the cut is the result, and the model is told where it
			// was cut (ADR-0065 §2 review: the shorter WaitDelay must
			// not turn such commands into failures).
			if errors.Is(err, exec.ErrWaitDelay) {
				return result + fmt.Sprintf("\n[a background child still held the output pipe %s after the command exited — later output is not captured]", ShellWaitDelay), nil
			}
			if err != nil {
				var exitErr *exec.ExitError
				if errors.As(err, &exitErr) {
					// Non-zero exit is a result the LLM must see, not a
					// tool failure: silently dropping the status turns
					// failed commands into false positives.
					result += fmt.Sprintf("\n[exit status %d]", exitErr.ExitCode())
					// The hint reads the command's own words, not the
					// runtime's note after them: a save that failed with
					// "permission denied" is not the lane's refusal.
					if r.Confined() && sandbox.DeniedHint(out.CommandText()) {
						// The read profile applies whether or not the lane
						// was verified for unasked runs (review A-11).
						switch lane {
						case sandbox.LaneRead:
							result += readLaneDeniedNote
						case sandbox.LaneWrite:
							result += writeLaneDeniedNote
						}
					}
					return result, nil
				}
				return "", err
			}
			return result, nil
		},
	}
}

// hardenExec makes cancellation actually END a shell call (ADR-0034).
// exec.CommandContext kills only the DIRECT child; a grandchild (a
// skill's python under sandbox-exec/bash) survived holding the
// inherited output pipe, and CombinedOutput's Wait blocked until EOF —
// so both the timeout and the operator's Ctrl+C hung forever.
//   - Setpgid: the child leads a fresh process group;
//   - Cancel: SIGKILL the GROUP, so the whole tree dies and the pipes
//     close immediately;
//   - WaitDelay: the backstop for a setsid/double-fork escapee — Wait
//     stops waiting for inherited pipes instead of hanging the session
//     for an orphan. The kill is best-effort; the return is guaranteed.
//     It is shorter than the agent's abandon grace (ADR-0065 §2) on
//     purpose: the output produced before the cut must reach the
//     model, not be discarded by the floor a moment before Wait
//     returns it.
func hardenExec(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	// Setsid, not Setpgid: a new session drops the controlling
	// terminal, so /dev/tty does not resolve for the command and no
	// keystroke can be injected into the operator's terminal (ADR-0073
	// review F-01). The child still leads its own process group (pgid
	// = pid), so the group kill below is unchanged.
	cmd.SysProcAttr.Setsid = true
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	cmd.WaitDelay = ShellWaitDelay
}

// ShellWaitDelay bounds how long a cancelled shell call waits for an
// escapee's inherited pipes (ADR-0034 §2). The agent's abandon grace
// must stay longer than this (pinned by a test in internal/agent).
const ShellWaitDelay = 500 * time.Millisecond
