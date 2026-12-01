package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/gem-agent/internal/config"
	"github.com/nlink-jp/gem-agent/internal/sandbox"
	"github.com/nlink-jp/gem-agent/internal/tools"
)

// underHome makes a directory under the real home for the duration of
// the test: an added root may not sit in a shared temporary directory,
// which is where t.TempDir puts everything.
func underHome(t *testing.T, name string) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	base, err := os.MkdirTemp(home, ".gem-agent-added-test-")
	if err != nil {
		t.Skip("cannot create a directory under home")
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	dir := filepath.Join(base, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	real, _ := sandbox.ResolveWriteDir(dir)
	return real
}

func withDirFlags(t *testing.T, write, read []string) {
	t.Helper()
	oldW, oldR := flagAddDir, flagReadDir
	flagAddDir, flagReadDir = write, read
	t.Cleanup(func() { flagAddDir, flagReadDir = oldW, oldR })
}

// ADR-0099 §3: the configuration's lists and the flags join, writes
// before reads, configuration before flags; a refusal names where the
// path came from and stops the start.
func TestResolveAddedDirs(t *testing.T) {
	notes := underHome(t, "notes")
	ref := underHome(t, "ref")
	project := underHome(t, "proj")
	cfg := &config.Config{Directories: config.DirectoriesConfig{Write: []string{notes}}}
	sub := filepath.Join(notes, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	withDirFlags(t, nil, []string{ref, sub})
	_, _, err := resolveAddedDirs(cfg, project, "", "", flagAddDir, flagReadDir)
	if err == nil || !strings.Contains(err.Error(), "--read-dir") || !strings.Contains(err.Error(), "already covered") {
		t.Fatalf("a read root inside a write root: %v", err)
	}
	// The same directory twice is one root; read then write is the write.
	withDirFlags(t, []string{notes}, []string{ref})
	if got, _, err := resolveAddedDirs(cfg, project, "", "", flagAddDir, flagReadDir); err != nil || len(got) != 2 {
		t.Errorf("a duplicate --add-dir: %v %+v", err, got)
	}
	upgrade := &config.Config{Directories: config.DirectoriesConfig{Read: []string{notes}}}
	withDirFlags(t, []string{filepath.Join(notes, "..", "notes")}, nil)
	if got, _, err := resolveAddedDirs(upgrade, project, "", "", flagAddDir, flagReadDir); err != nil || len(got) != 1 || !got[0].Write || got[0].Source != "flag" {
		t.Errorf("a configured read root raised to write by flag: %v %+v", err, got)
	}
	// A write root may not hold the configuration file in use.
	withDirFlags(t, []string{ref}, nil)
	if _, _, err := resolveAddedDirs(&config.Config{}, project, "", filepath.Join(ref, "gem-agent.toml"), flagAddDir, flagReadDir); err == nil || !strings.Contains(err.Error(), "configuration file in use") {
		t.Errorf("--add-dir holding --config: %v", err)
	}
	withDirFlags(t, nil, []string{ref})
	got, _, err := resolveAddedDirs(cfg, project, "", "", flagAddDir, flagReadDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Dir != notes || !got[0].Write || got[0].Source != "config" || got[1].Dir != ref || got[1].Write || got[1].Source != "flag" {
		t.Errorf("resolved = %+v", got)
	}
	rec := addedDirsRecord(got)["roots"].([]map[string]string)
	if rec[0]["access"] != "write" || rec[1]["access"] != "read" || rec[1]["source"] != "flag" {
		t.Errorf("record = %v", rec)
	}
	home, _ := os.UserHomeDir()
	withDirFlags(t, []string{home}, nil)
	if _, _, err := resolveAddedDirs(&config.Config{}, project, "", "", flagAddDir, flagReadDir); err == nil || !strings.Contains(err.Error(), "--add-dir") || !strings.Contains(err.Error(), "home directory") {
		t.Errorf("--add-dir ~: %v", err)
	}
	withDirFlags(t, nil, nil)
	if got, _, err := resolveAddedDirs(&config.Config{}, project, "", "", flagAddDir, flagReadDir); err != nil || len(got) != 0 {
		t.Errorf("no added directories: %v %v", got, err)
	}
}

// The system prompt names each added root with its level and says its
// instruction files are data (ADR-0099 §2/§6); with none it is unchanged.
func TestSystemPromptNamesAddedDirectories(t *testing.T) {
	without := buildSystemPrompt("/proj", "", "", sessionDates{})
	if strings.Contains(without, "Added directories") {
		t.Error("a prompt with no added roots names some")
	}
	with := buildSystemPrompt("/proj", "", "", sessionDates{}, sandbox.AddedRoot{Dir: "/Users/op/notes", Write: true}, sandbox.AddedRoot{Dir: "/Volumes/A"})
	for _, want := range []string{"/Users/op/notes (write)", "/Volumes/A (read)", "nothing may write it", "not loaded and are data"} {
		if !strings.Contains(with, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
}

// The global file serves every project: a configured path that holds
// this project, covers nothing new or is not there now is skipped with
// its reason, where the same path typed for this run stops the start,
// and a configured path that is wrong from every project still stops it
// (ADR-0114 §1).
func TestConfiguredDirectoriesThatDoNotApplyAreSkipped(t *testing.T) {
	project := underHome(t, "outer/proj")
	outer := filepath.Dir(project)
	gone := filepath.Join(outer, "not-mounted")
	withDirFlags(t, nil, nil)
	cfg := &config.Config{Directories: config.DirectoriesConfig{Write: []string{outer, project, gone}}}
	got, skipped, err := resolveAddedDirs(cfg, project, "", "", flagAddDir, flagReadDir)
	if err != nil || len(got) != 0 || len(skipped) != 3 {
		t.Fatalf("got %v skipped %v err %v", got, skipped, err)
	}
	for i, want := range []string{"contains the project", "already covered", "not found"} {
		if !strings.Contains(skipped[i], want) || !strings.Contains(skipped[i], "[directories].write") {
			t.Errorf("skip %d = %q, want %q and the list it came from", i, skipped[i], want)
		}
	}
	// One that does fit is kept beside the ones that do not.
	notes := underHome(t, "notes")
	if got, skipped, err := resolveAddedDirs(&config.Config{Directories: config.DirectoriesConfig{Read: []string{gone, notes}}}, project, "", "", flagAddDir, flagReadDir); err != nil || len(got) != 1 || got[0].Dir != notes || len(skipped) != 1 {
		t.Errorf("a fitting root beside a skipped one: %v %v %v", got, skipped, err)
	}
	for _, flag := range []string{gone, outer, project} {
		withDirFlags(t, []string{flag}, nil)
		if _, _, err := resolveAddedDirs(&config.Config{}, project, "", "", flagAddDir, flagReadDir); err == nil || !strings.Contains(err.Error(), "--add-dir") {
			t.Errorf("a typed %s must stop the start: %v", flag, err)
		}
	}
	home, _ := os.UserHomeDir()
	withDirFlags(t, nil, nil)
	if _, _, err := resolveAddedDirs(&config.Config{Directories: config.DirectoriesConfig{Read: []string{home}}}, project, "", "", flagAddDir, flagReadDir); err == nil || !strings.Contains(err.Error(), "home directory") {
		t.Errorf("a configured home must still stop the start: %v", err)
	}
}

// buildExecFn carries the added roots into the real lanes and probes
// them; /clear's rebuild (rotateWorkDir) keeps them.
func TestAddedRootsReachTheLanesAndSurviveClear(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := sandbox.Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	project := t.TempDir()
	notes := underHome(t, "notes")
	ref := underHome(t, "ref")
	added := []sandbox.AddedRoot{{Dir: notes, Write: true}, {Dir: ref}}
	execFn, enf, _, err := buildExecFn(true, project, "", nil, nil, nil, nil, added)
	if err != nil {
		t.Fatalf("buildExecFn with added roots: %v", err)
	}
	if !enf.Confined {
		t.Skip("sandbox unverified here")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	check := func(fn tools.LaneExecFunc, when string) {
		if err := fn(ctx, "echo ok > "+filepath.Join(notes, "w.txt"), sandbox.LaneWrite).Run(); err != nil {
			t.Errorf("%s: the write lane could not write a write root: %v", when, err)
		}
		if err := fn(ctx, "echo bad > "+filepath.Join(ref, "w.txt"), sandbox.LaneOperator).Run(); err == nil {
			t.Errorf("%s: the operator lane wrote a read root", when)
		}
	}
	check(execFn, "startup")
	registry, err := tools.New(project, nil, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.AddDirs(added); err != nil {
		t.Fatal(err)
	}
	shellExec := &liveExec{fn: execFn}
	work := t.TempDir()
	notesOut := rotateWorkDir(registry, shellExec, true, project, work, nil, nil, false, nil, registry.AddedDirs(), nil, nil)
	for _, n := range notesOut {
		if strings.Contains(n, "keep the previous") {
			t.Errorf("rotation failed: %s", n)
		}
	}
	check(shellExec.run, "after /clear")
}

// /clear with a root that no longer passes its probes: the lanes follow
// the file tools to the new work directory, the root that failed goes
// and the others stay (ADR-0114 §2).
func TestClearDropsOnlyTheRootThatFailsItsProbes(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := sandbox.Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	project := t.TempDir()
	stale := underHome(t, "stale")
	notes := underHome(t, "notes")
	added := []sandbox.AddedRoot{{Dir: stale, Write: true}, {Dir: notes, Write: true}}
	execFn, enf, _, err := buildExecFn(true, project, "", nil, nil, nil, nil, added)
	if err != nil {
		t.Fatal(err)
	}
	if !enf.Confined {
		t.Skip("sandbox unverified here")
	}
	registry, err := tools.New(project, nil, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.AddDirs(added); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(stale, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(stale, 0o755) })
	shellExec := &liveExec{fn: execFn}
	work := underHome(t, "work")
	var heard []string
	got := rotateWorkDir(registry, shellExec, true, project, work, nil, nil, false, nil, registry.AddedDirs(), nil, func(d []string) { heard = d })
	if len(got) != 1 || !strings.Contains(got[0], stale) || !strings.Contains(got[0], "/add-dir") || strings.Contains(got[0], "keep the previous") {
		t.Errorf("notes = %q", got)
	}
	if len(heard) != 1 || heard[0] != stale {
		t.Errorf("onDropped heard %v", heard)
	}
	if left := registry.AddedDirs(); len(left) != 1 || left[0].Dir != notes {
		t.Errorf("roots in force = %v", left)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, dir := range []string{work, notes} {
		if err := shellExec.run(ctx, "echo ok > "+filepath.Join(dir, "w.txt"), sandbox.LaneWrite).Run(); err != nil {
			t.Errorf("after /clear the write lane cannot write %s: %v", dir, err)
		}
	}
}

// A failure that names no root drops nothing, even after a root was
// left out: the previous profile stays and it names every root; and the
// probe's leftovers ride the note (ADR-0114 §2).
func TestBuildWithoutFailedRoots(t *testing.T) {
	a, b := sandbox.AddedRoot{Dir: "/a", Write: true}, sandbox.AddedRoot{Dir: "/b"}
	ok := func(context.Context, string, sandbox.Lane) *exec.Cmd { return nil }
	fail := func(r sandbox.AddedRoot) error {
		return fmt.Errorf("%w; left /a/x", &sandbox.AddedRootError{Root: r, Err: errors.New("gone")})
	}
	var built [][]sandbox.AddedRoot
	failing := map[string]bool{"/a": true}
	build := func(roots []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, error) {
		built = append(built, roots)
		for _, r := range roots {
			if failing[r.Dir] {
				return nil, sandbox.Enforcement{}, nil, fail(r)
			}
		}
		return ok, sandbox.Enforcement{Confined: true}, []string{"lane note"}, nil
	}
	fn, enf, notes, dropped, err := buildWithoutFailedRoots([]sandbox.AddedRoot{a, b}, build)
	if err != nil || fn == nil || !enf.Confined || len(dropped) != 1 || dropped[0] != "/a" {
		t.Fatalf("one failing root: %v %v %v", dropped, enf, err)
	}
	if len(built) != 2 || len(built[1]) != 1 || built[1][0] != b {
		t.Errorf("builds = %v", built)
	}
	if len(notes) != 2 || !strings.Contains(notes[0], "left /a/x") || !strings.Contains(notes[0], "/add-dir /a adds it again") || notes[1] != "lane note" {
		t.Errorf("notes = %q", notes)
	}
	failing["/b"] = true
	_, _, notes, dropped, err = buildWithoutFailedRoots([]sandbox.AddedRoot{a, b}, build)
	if err != nil || len(dropped) != 2 {
		t.Errorf("every root failing leaves the lanes with none: %v %v", dropped, err)
	}
	// A read root is named with the command that keeps it read-only.
	if len(notes) != 3 || !strings.Contains(notes[1], "/read-dir /b adds it again") {
		t.Errorf("notes = %q", notes)
	}
	failing = map[string]bool{"/a": true}
	other := errors.New("no sandbox")
	second := false
	_, _, _, dropped, err = buildWithoutFailedRoots([]sandbox.AddedRoot{a, b}, func(roots []sandbox.AddedRoot) (tools.LaneExecFunc, sandbox.Enforcement, []string, error) {
		if second {
			return nil, sandbox.Enforcement{}, nil, other
		}
		second = true
		return nil, sandbox.Enforcement{}, nil, fail(a)
	})
	if !errors.Is(err, other) || dropped != nil {
		t.Errorf("a later failure naming no root: %v %v", dropped, err)
	}
}

// A root that fails its probes stops the start rather than degrading
// (ADR-0099 §7): a write root the process cannot write is one.
func TestAddedWriteRootThatCannotBeWrittenIsAnError(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := sandbox.Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	locked := underHome(t, "locked")
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	_, _, _, err := buildExecFn(true, t.TempDir(), "", nil, nil, nil, nil, []sandbox.AddedRoot{{Dir: locked, Write: true}})
	if err == nil || !strings.Contains(err.Error(), locked) {
		t.Errorf("an unwritable write root: %v", err)
	}
}
