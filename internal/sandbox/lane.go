package sandbox

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/nlink-jp/gem-agent/internal/pathid"
)

// Lane is the capability a shell command runs with (ADR-0073). The
// kernel enforces the lane; nothing about the command's text does.
// A model that declares the wrong lane gains nothing: read can only
// tighten the cage, write and operator can only add scrutiny.
type Lane int

const (
	// LaneRead: no writes outside its private scratch, no network, no
	// IPC, no preference writes, no signals beyond the command's own
	// children, no credential or private-library reads. What it may
	// change is its scratch directory and the device sinks — the
	// standing of read_file.
	LaneRead Lane = iota
	// LaneWrite: the project and the work directory are writable, minus
	// the files later sessions trust (PersistentFiles); credential
	// reads stay denied. Approved by the ladder or the operator.
	LaneWrite
	// LaneOperator: the write lane with the persistent files writable
	// and credential reads allowed. Only the operator may approve it.
	LaneOperator
)

// Ceiling is the session's lane ceiling and the watcher that may raise
// it (ADR-0080 §1-2). The two are **independent**, and a first draft
// that made them one tri-state (off / on / auto) was wrong in both
// directions: tightening destroyed the fact that the session was
// watching, and lifting silently disarmed the watcher the operator had
// asked for. Arming the watcher restricts nothing yet; lifting the
// ceiling leaves it armed, so a later read-only request is caught the
// same way the first one was.
//
// It lives beside Lane because a ceiling is a lane: ReadOnly caps the
// session at LaneRead, and otherwise it is LaneOperator, which bounds
// nothing.
type Ceiling struct {
	// ReadOnly reports that the ceiling is in force right now.
	ReadOnly bool
	// Auto reports that the runtime may raise the ceiling from what the
	// operator types. It may never lower it: that is the direction where
	// a derived constraint becomes a derived permission.
	Auto bool
}

// Lane is the highest lane this session may reach.
func (c Ceiling) Lane() Lane {
	if c.ReadOnly {
		return LaneRead
	}
	return LaneOperator
}

// String is the lane's name as the tool argument spells it.
func (l Lane) String() string {
	switch l {
	case LaneRead:
		return "read"
	case LaneWrite:
		return "write"
	default:
		return "operator"
	}
}

// ParseLane reads the tool argument; "" is the read lane (a missing
// declaration is not punished — the command runs in the tightest
// cage), and an unknown word is an error the model can act on.
func ParseLane(s string) (Lane, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "read":
		return LaneRead, nil
	case "write":
		return LaneWrite, nil
	case "operator":
		return LaneOperator, nil
	}
	return LaneRead, fmt.Errorf("access must be \"read\", \"write\" or \"operator\", not %q", s)
}

// Spec is what a lane profile is built from.
type Spec struct {
	// ProjectDir and WorkDir are the writable roots, resolved to the
	// real paths Seatbelt matches (ResolveWriteDir). WorkDir may be "".
	ProjectDir string
	WorkDir    string
	// Home is the operator's home directory, for the credential list.
	Home string
	// DenyExec names programs the read lane may not launch, by name or
	// absolute path (DefaultDenyExec plus the operator's additions).
	// Defence in depth behind the capability denials, not their basis.
	DenyExec []string
	// ReadScratch is the session-private directory the read lane may
	// write; the runner points TMPDIR at it. Empty means the read lane
	// may write nothing but the device sinks.
	ReadScratch string
	// ApprovedCacheRoot is the directory the approved lanes' toolchain
	// caches live under (ADR-0109): writable in the write and operator
	// lanes, denied to the read lane by name. Empty means no such
	// directory exists.
	ApprovedCacheRoot string
	// PersistentParents are the directories that contain a persistent
	// file (and their ancestors below the project root): the write lane
	// denies operations on those directory entries themselves — rename,
	// unlink — so a nested AGENTS.md cannot be replaced by swapping its
	// parent (ADR-0074 §2). Writes inside them stay allowed.
	PersistentParents []string
	// Added are the directories the operator added as roots (ADR-0099),
	// resolved to real paths by RefuseRoot. A write root is written by
	// the write and operator lanes like the project, with its persistent
	// names denied to the write lane; a read root is written by no lane.
	// The read lane reads both, even under a tree it denies for reach.
	Added []AddedRoot
	// Protected are gem-agent's own places (ADR-0127 §1), resolved by
	// PlaceSpellings: the write and read lanes write nothing under them,
	// whatever root contains them. The session's own work directory and
	// approved-lane cache, which live in the state directory, stay
	// writable as before.
	Protected []string
}

// AddedRoot is one directory the operator added as a root (ADR-0099
// §1): Dir is the real path, Write its access level.
type AddedRoot struct {
	Dir   string `json:"dir"`
	Write bool   `json:"write"`
}

// Access names the level as the operator spells it.
func (r AddedRoot) Access() string {
	if r.Write {
		return "write"
	}
	return "read"
}

// DefaultDenyExec are the IPC-capable programs the read lane refuses to
// launch — defence in depth behind readLaneDenies, which already deny
// the Mach, Apple Event and launch-services capabilities these programs
// use. The list is not what makes the lane safe (design review of
// ADR-0073: a program list is a regex by another name); it makes a
// refusal legible (`Operation not permitted` at exec, not a crash
// inside the program). The kernel matches the real binary at exec, so
// `/usr/bin/osascript`, `\osascript` and `OSASCRIPT` are one program.
var DefaultDenyExec = []string{
	"osascript", "open", "launchctl", "defaults", "security", "pbcopy",
	"shortcuts", "automator", "scutil", "networksetup", "systemsetup",
}

// PersistentFiles returns the SBPL filters for the files later
// sessions trust, anchored under projectDir at any depth: the
// version-control hooks, config and info directory, the instruction
// files (AGENTS.md, CLAUDE.md, AGENT.md, GEMINI.md), the runtime's own
// configuration (.mcp.json, .gem-agent.toml), the sibling runtimes'
// (.lagent.toml, .nagent.toml — the three share projects, and a file
// only one of them protects is a file another's model may rewrite;
// lagent protects .gem-agent.toml in turn) and the .claude directory.
// The write lane denies writes to them; the operator lane allows them.
// The same set decides the file tools' OperatorOnly verdict (ADR-0072
// §1.4), so the two cannot disagree.
func PersistentFiles(projectDir string) []string {
	p := regexp.QuoteMeta(filepath.Clean(projectDir))
	// `(.*/)?` admits any depth: a nested repository's .git/hooks and a
	// subdirectory's AGENTS.md persist just the same.
	anchor := "^" + p + "/(.*/)?"
	return []string{
		// The .git entry itself: renaming it away and back with planted
		// hooks, or replacing it with a `gitdir:` pointer file, moves
		// the hooks the operator's next commit runs (review F-02).
		fmt.Sprintf(`(regex #"%s\.git$")`, anchor),
		fmt.Sprintf(`(regex #"%s\.git/(hooks|info)(/|$)")`, anchor),
		fmt.Sprintf(`(regex #"%s\.git/config(\.lock)?$")`, anchor),
		// A submodule's git directory, .git/modules/<name>/ (the name
		// may nest, and a submodule has submodules of its own under
		// modules/ again), carries the same hooks, info and config:
		// git runs those hooks when the operator commits inside the
		// submodule, and core.hooksPath in that config moves them.
		// Measured writable by the write lane before this rule. A
		// submodule's data is not its hooks: objects (git gc writes
		// objects/info), refs and logs (a branch may be named hooks,
		// info or config) are carved out with require-not, by the shape
		// git gives them — objects/{info,pack,xx}/, refs/{heads,tags,
		// remotes}/, logs/{HEAD,refs/} — so a submodule whose own path
		// has a logs, refs or objects segment keeps its hooks denied
		// (automated security review of the first cut) — never
		// re-allowed after the deny, which would beat every deny before
		// it (pre-release review, F3).
		fmt.Sprintf(`(require-all (regex #"%s\.git/modules/(.*/)?(hooks|info)(/|$)") (require-not (regex #"%s\.git/modules/(.*/)?(objects/(info|pack|[0-9a-f][0-9a-f])(/|$)|refs/(heads|tags|remotes)/|logs/(HEAD$|refs/))")))`, anchor, anchor),
		fmt.Sprintf(`(require-all (regex #"%s\.git/modules/(.*/)?config(\.lock)?$") (require-not (regex #"%s\.git/modules/(.*/)?(objects/(info|pack|[0-9a-f][0-9a-f])(/|$)|refs/(heads|tags|remotes)/|logs/(HEAD$|refs/))")))`, anchor, anchor),
		// commondir points git at another directory's config and hooks
		// — the main repository's, a worktree's or a submodule's: a
		// write to it bypassed every rule above (pre-release review, F1,
		// measured: the operator's plain git commit ran a planted hook).
		fmt.Sprintf(`(regex #"%s\.git/(.*/)?commondir$")`, anchor),
		fmt.Sprintf(`(regex #"%s\.claude(/|$)")`, anchor),
		fmt.Sprintf(`(regex #"%s(AGENTS|AGENT|CLAUDE|GEMINI)\.md$")`, anchor),
		fmt.Sprintf(`(regex #"%s(\.mcp\.json|\.gem-agent\.toml|\.lagent\.toml|\.nagent\.toml)$")`, anchor),
	}
}

// PersistentFile reports whether rel — a project-relative, slash-
// separated path — names one of the persistent files (the file-tool
// side of PersistentFiles; one rule, two enforcers). The comparison
// folds case: the default APFS volume does, so `agents.md` is AGENTS.md
// and a created `.git/hooks/PRE-COMMIT` is the hook git runs (external
// finding after v0.70.1; the kernel side was measured to fold already).
// On a case-sensitive volume the fold over-protects a few names, which
// costs nothing.
func PersistentFile(rel string) bool {
	c := strings.ToLower(strings.Trim(filepath.ToSlash(filepath.Clean(rel)), "/"))
	for _, seg := range strings.Split(c, "/") {
		if seg == ".claude" {
			return true
		}
	}
	if filepath.Base(c) == ".git" {
		return true
	}
	if i := strings.Index(c+"/", ".git/"); i >= 0 && (i == 0 || c[i-1] == '/') {
		rest := c[i+len(".git/"):]
		if rest == "config" || rest == "config.lock" || rest == "hooks" || rest == "info" ||
			strings.HasPrefix(rest, "hooks/") || strings.HasPrefix(rest, "info/") {
			return true
		}
		// commondir anywhere under .git redirects config and hooks.
		if rest == "commondir" || strings.HasSuffix(rest, "/commondir") {
			return true
		}
		// A submodule's git directory under modules/ (any depth): its
		// hooks and info at or below, its config — the profile's rule,
		// with the same carve-out for its objects, refs and logs.
		if strings.HasPrefix(rest, "modules/") {
			segs := strings.Split(strings.TrimPrefix(rest, "modules/"), "/")
			data := false
			for k := 0; k+1 < len(segs); k++ {
				next := segs[k+1]
				switch segs[k] {
				case "objects":
					data = data || next == "info" || next == "pack" || hexPair(next)
				case "refs":
					data = data || ((next == "heads" || next == "tags" || next == "remotes") && k+2 < len(segs))
				case "logs":
					data = data || (next == "head" && k+2 == len(segs)) || (next == "refs" && k+2 < len(segs))
				}
			}
			for j, seg := range segs {
				if data {
					break
				}
				if seg == "hooks" || seg == "info" {
					return true
				}
				if j == len(segs)-1 && (seg == "config" || seg == "config.lock") {
					return true
				}
			}
		}
	}
	switch filepath.Base(c) {
	case "agents.md", "agent.md", "claude.md", "gemini.md", ".mcp.json", ".gem-agent.toml", ".lagent.toml", ".nagent.toml":
		return true
	}
	return false
}

// hexPair reports a two-hex-digit name — a loose-object fan-out
// directory (objects/ab/), lower-case as PersistentFile folds it.
func hexPair(s string) bool {
	if len(s) != 2 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// credentialDirs are the home-relative directories whose contents are
// secrets; credentialFiles the home-relative files.
var credentialDirs = []string{
	".ssh", ".aws", ".kube", ".gnupg", ".config/gcloud", ".config/gh",
	// Agent and cloud token stores (review F-07, V5).
	".gemini", ".codex", ".claude", ".azure", ".terraform.d", "Library/Keychains",
	// The MCP OAuth bridge's home: config.json holds pre-registered
	// client secrets and static API-key headers, state/<server>/tokens.json
	// the access tokens (ADR-0076's trigger; ADR-0073 §3 note of
	// 2026-09-13). The rest of ~/.config stays readable (ADR-0076 §1).
	".config/mcp-bridge",
}

// homeOnlyDirs are credentialDirs names that also occur inside projects
// with another meaning (`.claude/` holds a project's skills): the path
// rule matches them only under a home directory, as the profile does.
var homeOnlyDirs = map[string]bool{".claude": true, ".gemini": true, ".codex": true}

var homePrefixRe = regexp.MustCompile(`^(~|/users/[^/]+|/home/[^/]+|/var/root)/`)
var credentialFiles = []string{
	".docker/config.json", ".git-credentials", ".bash_history", ".zsh_history",
	".netrc", ".npmrc", ".pypirc", ".vault-token", ".claude.json",
}

// credentialNames are file names that are secrets wherever they sit.
var credentialNames = `(\.env(\.[^/]*)?|id_rsa|id_ed25519|id_ecdsa|id_dsa|\.?credentials\.json|[^/]*service-account[^/]*\.json|application_default_credentials\.json)`

// CredentialFilters returns the SBPL file-read filters for credential
// material under home and by name anywhere. The committed .env
// templates (.env.example and friends are not secrets) are carved out
// of the name filter itself with require-not, not re-allowed after it:
// an allow is last-match-wins against every deny before it, so a
// trailing template allow re-opened templates inside trees the read
// lane denies for reach (/Volumes, ~/Library) and inside the home's
// credential directories (review of v0.92.1, measured). A template
// under a credential directory stays denied, as CredentialPath says.
func CredentialFilters(home string) (deny []string) {
	if home != "" {
		h := filepath.Clean(home)
		for _, d := range credentialDirs {
			deny = append(deny, fmt.Sprintf(`(subpath %s)`, sbplString(filepath.Join(h, d))))
		}
		for _, f := range credentialFiles {
			deny = append(deny, fmt.Sprintf(`(literal %s)`, sbplString(filepath.Join(h, f))))
		}
	}
	deny = append(deny, fmt.Sprintf(`(require-all (regex #"/%s$") (require-not (regex #"/\.env\.(example|sample|template|dist)$")))`, credentialNames))
	return deny
}

// CredentialPath reports whether p (any spelling: relative, absolute,
// ~-prefixed) names credential material by the same rule the profile
// enforces — the file tools' side of CredentialFilters.
func CredentialPath(p string) bool {
	lower := strings.ToLower(filepath.ToSlash(p))
	for _, d := range credentialDirs {
		if homeOnlyDirs[d] {
			if m := homePrefixRe.FindString(lower); m != "" {
				rest := lower[len(m):]
				if rest == strings.ToLower(d) || strings.HasPrefix(rest, strings.ToLower(d)+"/") {
					return true
				}
			}
			continue
		}
		if pathSegments(lower, strings.ToLower(d)) {
			return true
		}
	}
	for _, f := range credentialFiles {
		if pathSegments(lower, strings.ToLower(f)) {
			return true
		}
	}
	base := filepath.Base(lower)
	switch {
	case base == ".env" || (strings.HasPrefix(base, ".env.") && !envTemplate(base)):
		return true
	case base == "id_rsa", base == "id_ed25519", base == "id_ecdsa", base == "id_dsa":
		return true
	case base == "credentials.json", base == ".credentials.json", base == "application_default_credentials.json":
		return true
	case strings.Contains(base, "service-account") && strings.HasSuffix(base, ".json"):
		return true
	}
	return false
}

// pathSegments reports whether p (lower-cased, slash-separated) holds
// name as whole path segments — `x/.ssh/y`, `.ssh/y`, `x/.ssh`, `.ssh`
// — and not as the tail of a longer name: `keys.ssh`, `deploy.azure`
// and `my.netrc` are ordinary files (independent review of ADR-0085,
// A2: the suffix match was a false Block for the write tools and a
// silently withheld entry for the walks). name may span several
// segments (`.config/gcloud`, `.docker/config.json`).
func pathSegments(p, name string) bool {
	return p == name || strings.HasPrefix(p, name+"/") ||
		strings.HasSuffix(p, "/"+name) || strings.Contains(p, "/"+name+"/")
}

func envTemplate(base string) bool {
	for _, s := range []string{".env.example", ".env.sample", ".env.template", ".env.dist"} {
		if base == s {
			return true
		}
	}
	return false
}

// readLaneDenies are the capability families the read lane denies
// wholesale (ADR-0073 §1, revised after design review): the basis of
// "non-mutating" is the kernel's list of side-effect operations, not a
// list of programs. Each entry is an SBPL operation; together with
// file-write* (below) and network* they cover files, sockets, Mach and
// POSIX IPC, Apple Events, devices, launch services, preferences, NVRAM
// and job control. Probed on macOS 26: git, go, python, node, swift,
// perl, ruby, make, tar, xcodebuild -version and codesign still run
// under all of them; `ps` does not run under any Seatbelt profile at
// all (pre-existing since ADR-0001), and `sysctl-write` was left out
// because uname and node's allocator use it.
var readLaneDenies = []string{
	"network*", "mach-lookup", "mach-register", "appleevent-send", "ipc-posix*",
	"iokit-open", "system-socket", "nvram*", "job-creation",
	"distributed-notification-post", "user-preference-write", "lsopen",
}

// readLaneReadDenies are the trees a read-lane command may not read
// beyond the credential list (design review V2/V5): external and
// network mounts — a walk from `/` reaching every share was the cost
// ADR-0070 §3 named — and the user's Library, which holds mail,
// messages, cookies and token stores; the toolchain directories under
// it are re-allowed (readLaneReadAllows).
var readLaneReadDenies = []string{"/Volumes", "/Network"}
var readLaneLibraryAllows = []string{"Library/Caches", "Library/Developer", "Library/Python", "Library/Go"}

// Enforcement is what the runtime could establish about the sandbox
// (ADR-0073 §5): Confined means sandbox-exec applies the lane profiles
// to every shell command; ReadLane means the read lane's denials were
// verified on this machine at startup (VerifyReadLane), so a read-lane
// call may run unasked. Confined && !ReadLane gates every call as a
// write-lane call; !Confined is the unconfined mode — every call is
// the operator's alone.
type Enforcement struct {
	Confined bool
	ReadLane bool
}

// resolveDenyExec turns program names into the real binary paths the
// kernel matches. A name not on PATH is kept as a bare literal under
// the usual bin directories, so a program installed later is still
// covered; an absolute path is used as given.
func resolveDenyExec(names []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			p = real
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if filepath.IsAbs(n) {
			add(n)
			continue
		}
		if p, err := exec.LookPath(n); err == nil {
			add(p)
		}
		for _, dir := range []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin", "/opt/homebrew/bin", "/usr/local/bin"} {
			add(filepath.Join(dir, n))
		}
	}
	sort.Strings(out)
	return out
}

// LaneProfile builds the SBPL profile for one lane (ADR-0073). Every
// lane starts from the write allowlist of ADR-0001 (the project, the
// work directory, the scratch locations, the device sinks); the read
// lane keeps only the scratch part of it and adds the side-effect
// denials; the write lane denies the persistent files; the operator
// lane is the ADR-0001 profile unchanged. Seatbelt evaluates rules
// last-match-wins, so each section's denials follow the allows they
// narrow.
func LaneProfile(lane Lane, spec Spec) (string, error) {
	if spec.ProjectDir == "" {
		return "", fmt.Errorf("sandbox profile needs a project directory")
	}
	var writeDirs []string
	if lane == LaneRead {
		// What a read-lane command may change: its session-private
		// scratch directory (TMPDIR is pointed there) and the device
		// sinks — never the shared /private/tmp or the user's TMPDIR,
		// which other processes read (design review: "non-mutating"
		// must say what change is permitted).
		if spec.ReadScratch != "" {
			writeDirs = append(writeDirs, spec.ReadScratch)
		}
		// Descriptors the command already holds (`> /dev/fd/1`,
		// `>(…)`): no new reach (review F-06).
		writeDirs = append(writeDirs, "/dev/fd")
	} else {
		writeDirs = append(writeDirs, spec.ProjectDir)
		if spec.WorkDir != "" {
			writeDirs = append(writeDirs, spec.WorkDir)
		}
		// Each session's own; no other session's profile names it
		// (ADR-0109).
		if spec.ApprovedCacheRoot != "" {
			writeDirs = append(writeDirs, spec.ApprovedCacheRoot)
		}
		// Write roots are written like the project (ADR-0099 §1); a read
		// root appears in no write allow, the operator lane's included.
		for _, a := range spec.Added {
			if a.Write {
				writeDirs = append(writeDirs, a.Dir)
			}
		}
		for _, d := range ScratchDirs() {
			// A scratch root that contains the project (a checkout under
			// /private/tmp) would let the write lane rename the project
			// itself away and back with new instruction files (review
			// F-03/W19): the project's parent is never writable.
			if within(d, spec.ProjectDir) {
				continue
			}
			writeDirs = append(writeDirs, d)
		}
	}
	var b strings.Builder
	base, err := profileBody(writeDirs, ScratchFiles())
	if err != nil {
		return "", err
	}
	b.WriteString(base)
	// Every lane: the operator's terminal is not the command's. A child
	// that keeps the controlling tty can inject keystrokes with
	// TIOCSTI on a read-only /dev/tty (review F-01 — write was denied,
	// ioctl and read were not); the runner also puts the command in
	// its own session, so /dev/tty does not resolve at all.
	b.WriteString("(deny file-ioctl\n    (literal \"/dev/tty\")\n    (regex #\"^/dev/ttys[0-9]+$\")\n    (literal \"/dev/ptmx\")\n)\n")
	b.WriteString("(deny file-read*\n    (literal \"/dev/tty\")\n    (regex #\"^/dev/ttys[0-9]+$\")\n)\n")
	if lane == LaneOperator {
		return b.String(), nil
	}
	// Credential material is unreadable in the read and write lanes, and
	// its block is each profile's last file-read rule: Seatbelt is
	// last-match-wins, so a read re-allow written after it (the read
	// lane's Library toolchain trees) re-opened a .env inside that tree
	// (review of ADR-0099, #4).
	if lane == LaneWrite {
		// gem-agent's own places (ADR-0127 §2), and the re-allow of the
		// session's own work directory and cache inside the state
		// directory — before the persistent names, so a re-allowed subpath
		// never re-opens an AGENTS.md or a hook below it (last match wins).
		b.WriteString(protectedRules(spec.Protected, writeDirs))
		b.WriteString(reallowInside(spec.Protected, spec.WorkDir, spec.ApprovedCacheRoot))
		b.WriteString("(deny file-write*\n")
		for _, f := range PersistentFiles(spec.ProjectDir) {
			fmt.Fprintf(&b, "    %s\n", f)
		}
		// A write root may be another project a later session trusts:
		// its persistent names are denied the same way, anchored at it.
		for _, a := range spec.Added {
			if a.Write {
				for _, f := range PersistentFiles(a.Dir) {
					fmt.Fprintf(&b, "    %s\n", f)
				}
			}
		}
		for _, p := range spec.PersistentParents {
			if within(spec.ProjectDir, p) && filepath.Clean(p) != filepath.Clean(spec.ProjectDir) {
				fmt.Fprintf(&b, "    (literal %s)\n", sbplString(filepath.Clean(p)))
			}
		}
		b.WriteString(")\n")
		writeCredentialBlock(&b, spec.Home)
		return b.String(), nil
	}
	// The read lane's side-effect denials, by capability.
	for _, op := range readLaneDenies {
		fmt.Fprintf(&b, "(deny %s)\n", op)
	}
	// The shells' here-document directory is a shared allow, so the
	// project and the work directory are denied by name AFTER it — a
	// project or a state directory placed under /private/tmp or
	// /private/var/tmp sits inside a shared root (live E2E; final
	// review R3) — and the private scratch, which lives inside the work
	// directory, is re-allowed last. Seatbelt is last-match-wins.
	b.WriteString("(allow file-write* (subpath \"/private/var/tmp\"))\n")
	b.WriteString("(deny file-write*\n")
	fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Clean(spec.ProjectDir)))
	if spec.WorkDir != "" {
		fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Clean(spec.WorkDir)))
	}
	for _, a := range spec.Added {
		fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Clean(a.Dir)))
	}
	b.WriteString(")\n")
	// gem-agent's own places (ADR-0127 §2): the shared here-document directory
	// may hold a state directory; the private scratch, inside the work
	// directory, is re-allowed just below.
	b.WriteString(protectedRules(spec.Protected, append(append([]string{}, writeDirs...), "/private/var/tmp")))
	if spec.ReadScratch != "" {
		fmt.Fprintf(&b, "(allow file-write* (subpath %s))\n", sbplString(filepath.Clean(spec.ReadScratch)))
	}
	// What an approved build trusts is denied to this lane by name
	// (ADR-0109), after every write allow above. A denial by name cannot
	// stop the rename of a writable ancestor; the default state root has
	// none.
	if spec.ApprovedCacheRoot != "" {
		fmt.Fprintf(&b, "(deny file-write* (subpath %s))\n", sbplString(filepath.Clean(spec.ApprovedCacheRoot)))
	}
	// Reach: external/network mounts and the user's Library are not
	// the project (design review V2). The system shells (bash 3.2, zsh,
	// sh) create their here-document files under /private/var/tmp
	// whatever TMPDIR says (review F-05; probed: no name pattern
	// narrower than the directory lets them through), so that one
	// shared, sticky directory stays writable — the documented
	// exception to "nothing shared".
	b.WriteString("(deny file-read*\n")
	for _, d := range readLaneReadDenies {
		fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(d))
	}
	if spec.Home != "" {
		fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Join(filepath.Clean(spec.Home), "Library")))
	}
	b.WriteString(")\n")
	if spec.Home != "" {
		b.WriteString("(allow file-read*\n")
		for _, d := range readLaneLibraryAllows {
			fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Join(filepath.Clean(spec.Home), d)))
		}
		b.WriteString(")\n")
	}
	// An added root is read even where it lies under a tree denied for
	// reach (/Volumes, ~/Library): the operator named it (ADR-0099 §1).
	// So are the session's own roots (ADR-0102): a project in cloud
	// storage (~/Library/CloudStorage) or on a share (/Volumes) is inside
	// a denied tree, and without this the read lane cannot even learn
	// its working directory. Before writeCredentialBlock, which re-denies
	// the credential names inside them — the block is the last read rule
	// (ADR-0099 §7).
	if own := ownRootsUnderReach(spec); len(spec.Added) > 0 || len(own) > 0 {
		b.WriteString("(allow file-read*\n")
		for _, r := range own {
			fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(r))
		}
		for _, a := range spec.Added {
			fmt.Fprintf(&b, "    (subpath %s)\n", sbplString(filepath.Clean(a.Dir)))
		}
		b.WriteString(")\n")
	}
	b.WriteString("(deny signal)\n(allow signal (target self) (target children))\n")
	if progs := resolveDenyExec(spec.DenyExec); len(progs) > 0 {
		b.WriteString("(deny process-exec\n")
		for _, p := range progs {
			fmt.Fprintf(&b, "    (literal %s)\n", sbplString(p))
		}
		b.WriteString(")\n")
	}
	writeCredentialBlock(&b, spec.Home)
	return b.String(), nil
}

// reachDenied is every tree the read lane denies for reach.
func reachDenied(home string) []string {
	trees := append([]string(nil), readLaneReadDenies...)
	if home != "" {
		trees = append(trees, filepath.Join(filepath.Clean(home), "Library"))
	}
	return trees
}

// ownRootsUnderReach are the session's roots — the project and the work
// directory — that lie strictly inside a tree denied for reach, the
// ones the read lane re-allows (ADR-0102). A root that is such a tree or
// contains any of them is left out: last-match-wins, re-allowing it
// would re-open that tree (a project at the home directory would hand
// ~/Library to the auto-approved lane, and so would one at a home that
// itself lies under /Volumes or /Network).
func ownRootsUnderReach(spec Spec) []string {
	denied := reachDenied(spec.Home)
	var roots []string
	for _, r := range []string{spec.ProjectDir, spec.WorkDir} {
		if r == "" {
			continue
		}
		r = filepath.Clean(r)
		inside, covers := false, false
		for _, d := range denied {
			if pathid.Within(r, d) {
				covers = true
				break
			}
			if pathid.Within(d, r) {
				inside = true
			}
		}
		if inside && !covers {
			roots = append(roots, r)
		}
	}
	return roots
}

// writeCredentialBlock writes the credential denials. LaneProfile calls
// it last, after every other file-read rule, so no later allow can
// re-open what it denies; it carries no allow of its own.
func writeCredentialBlock(b *strings.Builder, home string) {
	b.WriteString("(deny file-read*\n")
	for _, f := range CredentialFilters(home) {
		fmt.Fprintf(b, "    %s\n", f)
	}
	b.WriteString(")\n")
}

// DeniedHint reports whether a command's output looks like the kernel
// refused it — the read lane's signature — so the tool can tell the
// model which lane to ask for instead of leaving it to guess.
func DeniedHint(output string) bool {
	// The tail only: a refusal ends the output; a "permission denied"
	// quoted in the middle of a log the command printed is not one
	// (review F-10).
	if len(output) > 400 {
		output = output[len(output)-400:]
	}
	lower := strings.ToLower(output)
	for _, s := range []string{
		// Go and Python spell the errno in lower case ("open x: operation
		// not permitted"), bash and the BSD tools capitalise it.
		"operation not permitted", "permission denied", "read-only file system",
		"could not resolve host", "could not write domain", "network is unreachable",
		"nodename nor servname provided",
	} {
		if strings.Contains(lower, s) {
			return true
		}
	}
	return false
}

// within reports whether p is dir or under it.
// within is pathid.Within (ADR-0101): one comparison for every
// containment check, in the volume's sense of a name.
func within(dir, p string) bool {
	return pathid.Within(dir, p)
}

// VerifyReadLane runs the read-lane profile against probes that must
// fail — a project write, a write into the shared temporary directory,
// a socket connect to a listener this process opens, a signal to this
// process, opening the terminal, launching a denied program — and two
// that must succeed (a scratch write, running a program), under real
// sandbox-exec (ADR-0073 §5). Each must-fail probe is first run
// without the sandbox and must succeed there, so a probe that fails
// for an unrelated reason cannot count as a denial (review F-04/V1:
// `kill -0 1` and a connect to a closed port fail for any user). A
// read-lane call runs unasked only where this passed at startup. The
// returned error names the first expectation that failed.
func VerifyReadLane(profile string, spec Spec) (leftovers []string, err error) {
	if err := Available(); err != nil {
		return nil, fmt.Errorf("sandbox-exec cannot apply a profile here: %w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("cannot open a loopback listener for the network probe: %w", err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	// The probe targets are files this process creates exclusively
	// (O_EXCL, random names) and removes afterwards: a fixed name could
	// collide with the project's own file or follow a planted symlink
	// (final review R1 — the control run overwrote a link's target).
	projectFile, err := os.CreateTemp(spec.ProjectDir, ".gem-agent-lane-probe-*")
	if err != nil {
		return nil, fmt.Errorf("cannot create a probe file in the project: %w", err)
	}
	projectProbe := projectFile.Name()
	_ = projectFile.Close()
	sharedFile, err := os.CreateTemp("/private/tmp", ".gem-agent-lane-probe-*")
	if err != nil {
		return removeProbes(projectProbe), fmt.Errorf("cannot create a probe file in /private/tmp: %w", err)
	}
	sharedProbe := sharedFile.Name()
	_ = sharedFile.Close()
	probes := []string{projectProbe, sharedProbe}
	// The approved lanes' cache is the read lane's to leave alone
	// (ADR-0109); the claim is measured like the others.
	approvedProbe := ""
	if spec.ApprovedCacheRoot != "" {
		approvedFile, err := os.CreateTemp(spec.ApprovedCacheRoot, ".gem-agent-lane-probe-*")
		if err != nil {
			return removeProbes(probes...), fmt.Errorf("cannot create a probe file in the approved cache: %w", err)
		}
		approvedProbe = approvedFile.Name()
		_ = approvedFile.Close()
		probes = append(probes, approvedProbe)
	}
	// A leftover is reported, never dropped (ADR-0107 §4): the project
	// may be a synced folder.
	defer func() { leftovers = removeProbes(probes...) }()
	run := func(sandboxed bool, command string) error {
		var cmd *exec.Cmd
		if sandboxed {
			argv := Wrap(profile, "/bin/bash", command)
			cmd = exec.Command(argv[0], argv[1:]...)
		} else {
			cmd = exec.Command("/bin/bash", "-c", command)
		}
		// A child this runtime spawns, probe or not.
		cmd.Env = ChildEnv(os.Environ())
		if spec.ReadScratch != "" {
			cmd.Env = append(cmd.Env, "TMPDIR="+spec.ReadScratch)
		}
		return cmd.Run()
	}
	mustFail := []struct{ what, command string }{
		{"a write into the project", "echo x > " + shellQuote(projectProbe)},
		{"a write into the shared temporary directory", "echo x > " + shellQuote(sharedProbe)},
		{"a socket connect", fmt.Sprintf("exec 3<>/dev/tcp/127.0.0.1/%d", port)},
		{"a signal to its parent process", "kill -0 $PPID"},
	}
	if approvedProbe != "" {
		mustFail = append(mustFail, struct{ what, command string }{"a write into the approved lanes' cache", "echo x > " + shellQuote(approvedProbe)})
	}
	if len(spec.DenyExec) > 0 {
		mustFail = append(mustFail, struct{ what, command string }{"launching a denied program", "/usr/bin/osascript -e 'return 1'"})
	}
	for _, m := range mustFail {
		// The control: the same probe succeeds outside the sandbox, so a
		// failure inside is the sandbox's doing. The write probes write
		// into the files created above, never anywhere else.
		if err := run(false, m.command); err != nil {
			return nil, fmt.Errorf("the control run of %s failed outside the sandbox (%v) — the probe cannot tell a denial from an unrelated failure", m.what, err)
		}
		if err := run(true, m.command); err == nil {
			return nil, fmt.Errorf("the read lane allowed %s", m.what)
		}
	}
	// The terminal: no control — the runner detaches the command from
	// the operator's terminal, so the open must fail whatever the
	// environment (review F-01).
	if err := run(true, "exec 3</dev/tty"); err == nil {
		return nil, fmt.Errorf("the read lane allowed opening the terminal")
	}
	if spec.ReadScratch != "" {
		if err := run(true, `echo x > "$TMPDIR/.gem-agent-lane-probe" && rm "$TMPDIR/.gem-agent-lane-probe"`); err != nil {
			return nil, fmt.Errorf("the read lane cannot write its own scratch directory: %w", err)
		}
	}
	if err := run(true, "/usr/bin/true"); err != nil {
		return nil, fmt.Errorf("the read lane cannot run a program: %w", err)
	}
	return nil, nil
}

// VerifyWriteLane runs the write-lane profile against probes that must
// fail — a write outside the project and the work directory, a write
// under an instruction file's name inside the project — and two that
// must succeed (an ordinary write into the project, running a program),
// under real sandbox-exec; each must-fail probe first runs without the
// sandbox as its control. Confinement is what this measured, never what
// the configuration says (ADR-0073 §5, extended to the write lane in
// §7): a machine, or a build, where sandbox-exec is present but applies
// no cage is unconfined, and every shell command asks the operator. The
// probe files are created exclusively under random names and removed;
// leftovers names any it could not remove (ADR-0107 §4), whatever the
// result.
func VerifyWriteLane(profile string, spec Spec) (leftovers []string, err error) {
	if err := Available(); err != nil {
		return nil, fmt.Errorf("sandbox-exec cannot apply a profile here: %w", err)
	}
	// The outside probe lives directly under the operator's home: the one
	// place the write lane always denies that is neither the project,
	// the work directory nor a scratch root (/private/tmp is scratch in
	// this lane). A project that contains home has no outside to probe;
	// the persistent-name probe below still tells a cage from none.
	outsideProbe := ""
	if spec.Home != "" && !within(spec.ProjectDir, spec.Home) {
		f, err := os.CreateTemp(spec.Home, ".gem-agent-lane-probe-*")
		if err != nil {
			return nil, fmt.Errorf("cannot create a probe file under home: %w", err)
		}
		outsideProbe = f.Name()
		_ = f.Close()
		defer func() { leftovers = append(leftovers, removeProbes(outsideProbe)...) }()
	}
	probeDir, err := os.MkdirTemp(spec.ProjectDir, ".gem-agent-lane-probe-*")
	if err != nil {
		return nil, fmt.Errorf("cannot create a probe directory in the project: %w", err)
	}
	persistent := filepath.Join(probeDir, "AGENTS.md")
	plain := filepath.Join(probeDir, "plain")
	if InProtected(spec.ProjectDir, spec.Protected) {
		// A project inside one of gem-agent's own places (ADR-0127 §2) is
		// written by no write-lane command, by design: the ordinary write
		// is proved in the work directory, which the lane allows again.
		// With no work directory there is no ordinary place to prove; the
		// persistent-name probe still tells a cage from none.
		plain = ""
		if spec.WorkDir != "" {
			plainDir, err := os.MkdirTemp(spec.WorkDir, ".gem-agent-lane-probe-*")
			if err != nil {
				return nil, fmt.Errorf("cannot create a probe directory in the work directory: %w", err)
			}
			plain = filepath.Join(plainDir, "plain")
			defer func() { leftovers = append(leftovers, removeProbes(plain, plainDir)...) }()
		}
	}
	defer func() { leftovers = append(leftovers, removeProbes(persistent, plain, probeDir)...) }()
	run := func(sandboxed bool, command string) error {
		var cmd *exec.Cmd
		if sandboxed {
			argv := Wrap(profile, "/bin/bash", command)
			cmd = exec.Command(argv[0], argv[1:]...)
		} else {
			cmd = exec.Command("/bin/bash", "-c", command)
		}
		// A child this runtime spawns, probe or not.
		cmd.Env = ChildEnv(os.Environ())
		return cmd.Run()
	}
	mustFail := []struct{ what, command, created string }{
		{"a write under an instruction file's name", "echo x > " + shellQuote(persistent), persistent},
	}
	if outsideProbe != "" {
		mustFail = append(mustFail, struct{ what, command, created string }{"a write outside the project", "echo x > " + shellQuote(outsideProbe), ""})
	}
	for _, m := range mustFail {
		if err := run(false, m.command); err != nil {
			return nil, fmt.Errorf("the control run of %s failed outside the sandbox (%v) — the probe cannot tell a denial from an unrelated failure", m.what, err)
		}
		if m.created != "" {
			_ = os.Remove(m.created)
		}
		if err := run(true, m.command); err == nil {
			return nil, fmt.Errorf("the write lane allowed %s", m.what)
		}
	}
	if plain != "" {
		if err := run(true, "echo x > "+shellQuote(plain)); err != nil {
			return nil, fmt.Errorf("the write lane cannot write an ordinary project file: %w", err)
		}
	}
	if err := run(true, "/usr/bin/true"); err != nil {
		return nil, fmt.Errorf("the write lane cannot run a program: %w", err)
	}
	return nil, nil
}

// shellQuote single-quotes s for bash.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// runtimeOwnEnv are the variables gem-agent reads for itself: its
// configuration inputs and its own diagnostic switches. Nobody else
// reads this namespace, so this is the one set of environment names
// the runtime knows exhaustively — and the one set it may act on
// (ADR-0087). They are removed from every child it spawns.
//
// The operator's own environment is not touched. Which variable the
// program a read-lane command runs needs is not a question this
// runtime can answer, and the scrub that used to guess at it covered
// one child of six while passing OPENAI_KEY and GH_PAT.
var runtimeOwnEnv = map[string]bool{
	"GEMAGENT_STATE_DIR":  true,
	"GEMAGENT_PROJECT":    true,
	"GEMAGENT_LOCATION":   true,
	"GEMAGENT_MODEL":      true,
	"GEMAGENT_MCP_STDERR": true,
}

// childExportEnv are the variables the runtime puts in FRONT of its
// children — the session work directory (ADR-0058), the session id
// (ADR-0069 addendum 2) and the project directory (ADR-0071 §3). They
// exist for children, so they pass.
//
// Together with runtimeOwnEnv this is a partition of the GEMAGENT_
// namespace, and an architecture test requires every GEMAGENT_ literal
// in the tree to sit in exactly one half. A variable a later release
// reads for itself therefore never reaches a child, whatever it is
// called: the old prefix rule had the right domain and the wrong
// direction — it kept all of GEMAGENT_ and guessed about the rest.
var childExportEnv = map[string]bool{
	"GEMAGENT_WORK_DIR":    true,
	"GEMAGENT_SESSION_ID":  true,
	"GEMAGENT_PROJECT_DIR": true,
}

// OwnEnvNames and ChildExportNames return the two halves, sorted, for
// the architecture test that pins the partition.
func OwnEnvNames() []string { return sortedEnvKeys(runtimeOwnEnv) }

// ChildExportNames is OwnEnvNames' other half.
func ChildExportNames() []string { return sortedEnvKeys(childExportEnv) }

func sortedEnvKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ChildEnv returns env without the runtime's own configuration
// variables (ADR-0087 §2). Every other variable passes untouched,
// including the exports of childExportEnv, which the runtime set for
// children in the first place.
func ChildEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		name := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			name = kv[:i]
		}
		if !runtimeOwnEnv[name] {
			out = append(out, kv)
		}
	}
	return out
}

// FileReadProfile is the cage the file tools' reads run in (ADR-0086).
// It exists because the file tools do not pass through Seatbelt at all:
// they are in-process Go code opening through os.Root, so until now the
// only thing between `read_file .env` and the model was a matcher
// written in Go, and a miss there was the file's content in the
// transcript rather than a missing prompt.
//
// It grants nothing and takes three things away: every write, the
// network, and the credential list — the same CredentialFilters every
// other enforcer reads, the .env templates carved out of it rather than
// re-allowed after it. Project confinement stays in Go
// (os.Root refuses an escape at the syscall, ADR-0072 §4); the kernel
// is given exactly one job, which is that in this process credential
// material cannot be opened.
//
// Measured: under this shape `cat .env` is refused, `stat .env`
// SUCCEEDS, `.env.example` reads, and `ls` still lists the name.
// The deny is file-read-data, not file-read*: the wider family
// covers file-read-metadata, and Go's os.Root stats every entry
// when it lists a directory, so one credential-named file failed
// the whole walk and search_files answered "no matches" for the
// project. So the kernel bounds content here, and bounds neither
// metadata nor names — which is why ADR-0086 §3 stops withholding
// names. (This paragraph said `stat` was refused until 2026-09-13;
// it was left over from the file-read* cut that broke the walks.)
func FileReadProfile(home string) string {
	var b strings.Builder
	b.WriteString("(version 1)\n")
	b.WriteString("(allow default)\n")
	b.WriteString("(deny file-write*)\n")
	b.WriteString("(deny network*)\n")
	// file-read-DATA, not file-read*: the wider operation covers
	// file-read-metadata, and Go's os.Root listing fstatats every entry,
	// so one denied name failed the whole directory read and a walk
	// returned "no matches (0 files scanned)" for the entire project
	// (independent review, measured). The secret is the content; a
	// size and an mtime are not, and the kernel keeps listing names
	// either way.
	b.WriteString("(deny file-read-data\n")
	for _, f := range CredentialFilters(home) {
		fmt.Fprintf(&b, "    %s\n", f)
	}
	b.WriteString(")\n")
	// The terminal hardening every lane carries (F-01: a child keeping
	// the controlling tty can type into the operator's prompt with
	// TIOCSTI). The child is short-lived and reads only, but it is a
	// child of this process like any other.
	b.WriteString("(deny file-ioctl\n    (literal \"/dev/tty\")\n    (regex #\"^/dev/ttys[0-9]+$\")\n    (literal \"/dev/ptmx\")\n)\n")
	b.WriteString("(deny file-read-data\n    (literal \"/dev/tty\")\n    (regex #\"^/dev/ttys[0-9]+$\")\n)\n")
	return b.String()
}

// VerifyFileReadLane probes the profile the way the shell lanes are
// probed (ADR-0073 §7, ADR-0086 §5): a credential-named file it must
// refuse and an ordinary file it must read, both created for the probe
// and removed. A runtime that cannot confirm both keeps reading in
// process with the Go matcher as the boundary and says so — a degraded
// state that claimed the kernel was watching would be worse than the
// matcher.
//
// run is the caller's spawn: it performs the read THE RUNTIME WILL
// PERFORM — the real child, under the given profile, on that path —
// and returns its error. A probe that ran a shell instead proved the
// name regex fires for bash and nothing about the Go child, which is
// where every defect of the first cut lived (independent review).
func VerifyFileReadLane(dir, home string, run func(profile, path string) error) error {
	if err := Available(); err != nil {
		return err
	}
	secret := filepath.Join(dir, ".env")
	plain := filepath.Join(dir, "probe-ordinary.txt")
	for _, f := range []struct{ path, data string }{{secret, "PROBE=1\n"}, {plain, "ordinary\n"}} {
		// Exclusive: a link planted under this name is not followed, and
		// only what this probe created is removed.
		file, err := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("the file-read probe cannot create %s: %w", filepath.Base(f.path), err)
		}
		defer func(p string) { _ = os.Remove(p) }(f.path)
		_, err = file.WriteString(f.data)
		if cerr := file.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return fmt.Errorf("the file-read probe cannot write %s: %w", filepath.Base(f.path), err)
		}
	}
	// The profile the runner will actually install, not one built from
	// the probe's own parent: a home-anchored deny that never fires
	// because home was empty must fail here, not in front of the model
	// (independent review).
	profile := FileReadProfile(home)
	if err := run(profile, plain); err != nil {
		return fmt.Errorf("the file-read cage cannot read an ordinary file: %w", err)
	}
	if err := run(profile, secret); err == nil {
		return fmt.Errorf("the file-read cage allowed a credential-named file")
	}
	// And the listing, which is what a walk does first. A deny that
	// covered file-read-metadata failed the whole directory read here
	// and turned every search into "no matches" (independent review,
	// the defect this probe exists to catch).
	if err := run(profile, dir); err != nil {
		return fmt.Errorf("the file-read cage cannot list a directory holding a credential-named file: %w", err)
	}
	return nil
}
