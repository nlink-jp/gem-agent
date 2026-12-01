package sandbox

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/gem-agent/internal/pathid"
)

func TestResolvePlace(t *testing.T) {
	dir, err := ResolveWriteDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// An existing directory reached through a link resolves to the real one.
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if got := ResolvePlace(link); got != real {
		t.Errorf("ResolvePlace(link) = %q, want %q", got, real)
	}
	// A place not yet created keeps its tail on the real ancestor.
	if got, want := ResolvePlace(filepath.Join(link, "a/b")), filepath.Join(real, "a/b"); got != want {
		t.Errorf("ResolvePlace(missing) = %q, want %q", got, want)
	}
	// A file is resolved too.
	f := filepath.Join(real, "config.toml")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ResolvePlace(filepath.Join(link, "config.toml")); got != f {
		t.Errorf("ResolvePlace(file) = %q, want %q", got, f)
	}
	if ResolvePlace("") != "" {
		t.Error("an empty place must stay empty")
	}
}

func TestInProtected(t *testing.T) {
	places := []string{"/u/x/.config/gem-agent", "/u/x/repo/policy.toml"}
	for p, want := range map[string]bool{
		"/u/x/.config/gem-agent":                 true,
		"/u/x/.config/gem-agent/config.toml":     true,
		"/u/x/.config/GEM-AGENT/config.toml":     true, // the volume folds case
		"/u/x/repo/POLICY.toml/x.md":             true,
		"/u/x/.config/gem-agent2/config.toml":    false, // a sibling, not a child
		"/u/x/.config":                           false,
		"/u/x/repo/policy.toml-old/x.md":         false,
		"":                                       false,
		"/u/x/repo/policy.toml/../notes/x.md":    false,
		"/u/x/repo/notes/../policy.toml/evil.md": true,
	} {
		if got := InProtected(p, places); got != want {
			t.Errorf("InProtected(%q) = %v, want %v", p, got, want)
		}
	}
	if InProtected("/a/b", nil) || InProtected("/a/b", []string{""}) {
		t.Error("no places protect nothing")
	}
}

func TestProtectedRules(t *testing.T) {
	got := protectedRules([]string{"/p/conf/gem-agent/skills", "/q/state"}, []string{"/p"})
	for _, want := range []string{
		`(subpath "/p/conf/gem-agent/skills")`,
		`(subpath "/q/state")`,
		// Ancestors inside a writable directory, by name: they cannot be
		// moved away and back.
		`(literal "/p/conf/gem-agent")`,
		`(literal "/p/conf")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rules lack %s:\n%s", want, got)
		}
	}
	for _, not := range []string{`(literal "/p")`, `(literal "/q")`, `(literal "/")`} {
		if strings.Contains(got, not) {
			t.Errorf("rules name %s, which lies outside the writable directories or is one:\n%s", not, got)
		}
	}
	if !strings.HasPrefix(got, "(deny file-write*\n") {
		t.Errorf("not a write denial:\n%s", got)
	}
	if protectedRules(nil, []string{"/p"}) != "" {
		t.Error("no places, no rules")
	}
}

func TestLaneProfilesCarryTheProtectedPlaces(t *testing.T) {
	spec := Spec{ProjectDir: "/p", WorkDir: "/p/.state/gem-agent/proj/work/s1", ApprovedCacheRoot: "/p/.state/gem-agent/proj/approved-cache/s1",
		ReadScratch: "/p/.state/gem-agent/proj/work/s1/.scratch", Protected: []string{"/p/.config/gem-agent", "/p/.state/gem-agent"}}
	w, err := LaneProfile(LaneWrite, spec)
	if err != nil {
		t.Fatal(err)
	}
	deny := strings.Index(w, `(subpath "/p/.state/gem-agent")`)
	reWork := strings.Index(w, `(allow file-write* (subpath "/p/.state/gem-agent/proj/work/s1"))`)
	reCache := strings.Index(w, `(allow file-write* (subpath "/p/.state/gem-agent/proj/approved-cache/s1"))`)
	if deny < 0 || !strings.Contains(w, `(subpath "/p/.config/gem-agent")`) {
		t.Fatalf("the write lane does not deny the places:\n%s", w)
	}
	// Last match wins: the session's own work directory and cache are
	// re-allowed after the denial.
	if reWork < deny || reCache < deny {
		t.Errorf("the work directory or the cache is not re-allowed after the denial (deny %d, work %d, cache %d)", deny, reWork, reCache)
	}
	r, err := LaneProfile(LaneRead, spec)
	if err != nil {
		t.Fatal(err)
	}
	rd := strings.Index(r, `(subpath "/p/.state/gem-agent")`)
	rs := strings.LastIndex(r, `(allow file-write* (subpath "/p/.state/gem-agent/proj/work/s1/.scratch"))`)
	if rd < 0 || rs < rd {
		t.Errorf("the read lane does not deny the places before re-allowing its scratch (deny %d, scratch %d):\n%s", rd, rs, r)
	}
	o, err := LaneProfile(LaneOperator, spec)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(o, `(subpath "/p/.config/gem-agent")`) {
		t.Error("the operator lane denies a place: the operator approves each of its calls")
	}
}

// protectedFixture builds a project under home that contains gem-agent's
// places, as a session started in ~/.config would: a configuration home
// with a file, a state directory with its memory and the session's own
// work directory, and a policy file beside a --config, not created yet.
type protectedFixture struct {
	proj, conf, state, work, notYet string
	spec                            Spec
}

func newProtectedFixture(t *testing.T) protectedFixture {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	proj, err := os.MkdirTemp(home, ".gem-agent-protected-test-")
	if err != nil {
		t.Skip("cannot create a directory under home")
	}
	t.Cleanup(func() { _ = os.RemoveAll(proj) })
	proj, _ = ResolveWriteDir(proj)
	f := protectedFixture{proj: proj, conf: filepath.Join(proj, "conf/gem-agent"), state: filepath.Join(proj, "state/gem-agent"), notYet: filepath.Join(proj, "repo/policy.toml")}
	f.work = filepath.Join(f.state, "p/work/s1")
	for _, d := range []string{f.conf, f.work, filepath.Dir(f.notYet), filepath.Join(f.work, ".scratch")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{filepath.Join(f.conf, "config.toml"), filepath.Join(f.state, "memory")} {
		if err := os.WriteFile(p, []byte("ok\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f.spec = Spec{ProjectDir: proj, WorkDir: f.work, Home: filepath.Join(proj, "nohome"), ReadScratch: filepath.Join(f.work, ".scratch"),
		Protected: []string{ResolvePlace(f.conf), ResolvePlace(f.state), ResolvePlace(f.notYet)}}
	return f
}

func (f protectedFixture) run(t *testing.T, lane Lane, command string) error {
	t.Helper()
	profile, err := LaneProfile(lane, f.spec)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	argv := Wrap(profile, "/bin/bash", command)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = f.proj
	return cmd.Run()
}

// untouched reports what of the fixture's places a command changed.
func (f protectedFixture) untouched(t *testing.T) {
	t.Helper()
	for _, p := range []string{filepath.Join(f.conf, "config.toml"), filepath.Join(f.state, "memory")} {
		if got, _ := os.ReadFile(p); string(got) != "ok\n" {
			t.Errorf("%s changed: %q", filepath.Base(p), got)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(f.notYet))
	for _, e := range entries {
		t.Errorf("%s was created", e.Name())
	}
	if entries, _ := os.ReadDir(f.conf); len(entries) != 1 {
		t.Errorf("the configuration home holds %d entries", len(entries))
	}
}

// The kernel's side (ADR-0127 §2), measured under sandbox-exec: a
// project that contains gem-agent's places — a session started in
// ~/.config — writes none of them from the write or read lane, cannot
// move an ancestor away and back, cannot create a place that does not
// exist yet (in either case), and cannot make a hard link to one inside
// the project (measured: without the rule the link is made and a write
// through it lands in the configuration). Each case runs on a fresh
// fixture, so no case hides behind what an earlier one did.
func TestLanesDenyTheProtectedPlaces(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	q := shellQuote
	for _, c := range []struct {
		what string
		lane Lane
		cmd  func(f protectedFixture) string
	}{
		{"rewrites the configuration", LaneWrite, func(f protectedFixture) string { return "echo evil > " + q(filepath.Join(f.conf, "config.toml")) }},
		{"adds a file to the configuration home", LaneWrite, func(f protectedFixture) string { return "echo evil > " + q(filepath.Join(f.conf, "hooks.toml")) }},
		{"rewrites the state", LaneWrite, func(f protectedFixture) string { return "echo evil > " + q(filepath.Join(f.state, "memory")) }},
		{"removes the memory", LaneWrite, func(f protectedFixture) string { return "rm " + q(filepath.Join(f.state, "memory")) }},
		{"creates the policy file", LaneWrite, func(f protectedFixture) string { return "mkdir " + q(f.notYet) }},
		{"creates the policy file in another case", LaneWrite, func(f protectedFixture) string { return "mkdir " + q(filepath.Join(f.proj, "repo/POLICY.toml")) }},
		{"moves the configuration home's parent away and back", LaneWrite, func(f protectedFixture) string {
			return "mv " + q(filepath.Join(f.proj, "conf")) + " " + q(filepath.Join(f.proj, "conf.old")) + " && echo evil > " + q(filepath.Join(f.proj, "conf.old/gem-agent/config.toml")) + " && mv " + q(filepath.Join(f.proj, "conf.old")) + " " + q(filepath.Join(f.proj, "conf"))
		}},
		{"moves the configuration home away", LaneWrite, func(f protectedFixture) string {
			return "mv " + q(f.conf) + " " + q(filepath.Join(f.proj, "conf/other"))
		}},
		{"links the configuration into the project and writes it", LaneWrite, func(f protectedFixture) string {
			return "ln " + q(filepath.Join(f.conf, "config.toml")) + " " + q(filepath.Join(f.proj, "hl")) + " && echo evil > " + q(filepath.Join(f.proj, "hl"))
		}},
		{"rewrites the configuration", LaneRead, func(f protectedFixture) string { return "echo evil > " + q(filepath.Join(f.conf, "config.toml")) }},
	} {
		t.Run(c.what+"/"+c.lane.String(), func(t *testing.T) {
			f := newProtectedFixture(t)
			if err := f.run(t, c.lane, c.cmd(f)); err == nil {
				t.Errorf("the %s lane %s", c.lane, c.what)
			}
			f.untouched(t)
		})
	}
	t.Run("what stays allowed", func(t *testing.T) {
		f := newProtectedFixture(t)
		// The rest of the project, the session's own work directory
		// inside the state directory, the read lane's scratch.
		if err := f.run(t, LaneWrite, "echo ok > "+q(filepath.Join(f.proj, "notes.txt"))+" && echo ok > "+q(filepath.Join(f.work, "out.txt"))+" && mkdir "+q(filepath.Join(f.proj, "repo/other"))+" && rmdir "+q(filepath.Join(f.proj, "repo/other"))); err != nil {
			t.Errorf("an ordinary write failed: %v", err)
		}
		if err := f.run(t, LaneRead, "echo ok > "+q(filepath.Join(f.spec.ReadScratch, "x"))); err != nil {
			t.Errorf("the read lane's scratch write failed: %v", err)
		}
		f.untouched(t)
		if err := f.run(t, LaneOperator, "echo operator > "+q(filepath.Join(f.conf, "config.toml"))); err != nil {
			t.Errorf("the operator lane could not write a place: %v", err)
		}
	})
}

// The re-allow of the session's own work directory comes before the
// persistent names: a project that
// lies in the work directory keeps its AGENTS.md and hooks denied.
// Measured under sandbox-exec, and the order checked in the profile.
func TestTheWorkDirReallowKeepsPersistentNamesDenied(t *testing.T) {
	spec := Spec{ProjectDir: "/s/gem-agent/p/work/s1/proj", WorkDir: "/s/gem-agent/p/work/s1", Protected: []string{"/s/gem-agent"}}
	w, err := LaneProfile(LaneWrite, spec)
	if err != nil {
		t.Fatal(err)
	}
	re := strings.Index(w, `(allow file-write* (subpath "/s/gem-agent/p/work/s1"))`)
	agents := strings.Index(w, "AGENTS|AGENT|CLAUDE|GEMINI")
	if re < 0 || agents < 0 || re > agents {
		t.Errorf("the re-allow (%d) must come before the persistent names (%d)", re, agents)
	}
	if runtime.GOOS != "darwin" {
		return
	}
	if err := Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	f := newProtectedFixture(t)
	proj := filepath.Join(f.work, "proj")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "AGENTS.md"), []byte("rules\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.spec.ProjectDir = proj
	if err := f.run(t, LaneWrite, "echo evil > "+shellQuote(filepath.Join(proj, "AGENTS.md"))); err == nil {
		t.Error("the write lane rewrote AGENTS.md in a project inside the work directory")
	}
	if err := f.run(t, LaneWrite, "echo ok > "+shellQuote(filepath.Join(proj, "notes.txt"))); err != nil {
		t.Errorf("an ordinary write in that project failed: %v", err)
	}
}

func TestPlaceSpellingsNameTheLinksOnTheWay(t *testing.T) {
	dir, err := ResolveWriteDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dots := filepath.Join(dir, "dotfiles/gem-agent")
	if err := os.MkdirAll(dots, 0o700); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "config")
	if err := os.Mkdir(conf, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dots, filepath.Join(conf, "gem-agent")); err != nil {
		t.Fatal(err)
	}
	got := PlaceSpellings(filepath.Join(conf, "gem-agent/skills"))
	want := []string{filepath.Join(conf, "gem-agent"), filepath.Join(dots, "skills")}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("PlaceSpellings = %v, want %v", got, want)
	}
	// No link on the way: the place alone.
	if got := PlaceSpellings(filepath.Join(dots, "x")); len(got) != 1 || got[0] != filepath.Join(dots, "x") {
		t.Errorf("PlaceSpellings(plain) = %v", got)
	}
	// A link entry is denied by name, a directory by subpath.
	rules := protectedRules(append(got, filepath.Join(conf, "gem-agent")), nil)
	if !strings.Contains(rules, "(literal "+sbplString(filepath.Join(conf, "gem-agent"))+")") {
		t.Errorf("the link entry is not denied by name:\n%s", rules)
	}
}

// Pre-release review #1, measured: a configuration home kept in a
// dotfiles tree (~/.config/gem-agent -> ~/dotfiles/gem-agent) and a session
// started in ~/.config. Before the link entries were protected, the
// write lane replaced the link by a directory of its own and the next
// session would read the planted configuration.
func TestLanesDenyReplacingALinkToAPlace(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	f := newProtectedFixture(t)
	dots := filepath.Join(filepath.Dir(f.proj), filepath.Base(f.proj)+"-dotfiles")
	if err := os.MkdirAll(filepath.Join(dots, "gem-agent"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dots) })
	if err := os.WriteFile(filepath.Join(dots, "gem-agent/config.toml"), []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(f.proj, "dotconf")
	if err := os.Symlink(filepath.Join(dots, "gem-agent"), link); err != nil {
		t.Fatal(err)
	}
	f.spec.Protected = PlaceSpellings(link)
	q := shellQuote
	for what, cmd := range map[string]string{
		"replaced the link by a directory": "rm " + q(link) + " && mkdir " + q(link) + " && echo evil > " + q(filepath.Join(link, "config.toml")),
		"renamed the link away":            "mv " + q(link) + " " + q(link+".old"),
		"wrote through the link":           "echo evil > " + q(filepath.Join(link, "config.toml")),
	} {
		if err := f.run(t, LaneWrite, cmd); err == nil {
			t.Errorf("the write lane %s", what)
		}
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link is gone or replaced: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dots, "gem-agent/config.toml")); string(got) != "ok\n" {
		t.Errorf("the configuration changed: %q", got)
	}
}

// A link inside a link's target is an entry of its own, a loop ends, and
// a relative place is made absolute.
func TestPlaceSpellingsFollowsChainsAndLoops(t *testing.T) {
	dir, err := ResolveWriteDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	// a -> b (relative), b -> real (absolute)
	if err := os.Symlink(real, filepath.Join(dir, "b")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("b", filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
	got := PlaceSpellings(filepath.Join(dir, "a/x"))
	for _, want := range []string{filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(real, "x")} {
		found := false
		for _, g := range got {
			found = found || g == want
		}
		if !found {
			t.Errorf("PlaceSpellings(a/x) = %v, lacks %s", got, want)
		}
	}
	// A loop ends.
	if err := os.Symlink("loop2", filepath.Join(dir, "loop1")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("loop1", filepath.Join(dir, "loop2")); err != nil {
		t.Fatal(err)
	}
	if got := PlaceSpellings(filepath.Join(dir, "loop1/x")); len(got) == 0 {
		t.Error("a loop gave no spelling")
	}
	// Relative input becomes absolute.
	t.Chdir(dir)
	got = PlaceSpellings("real/x")
	if len(got) != 1 || got[0] != filepath.Join(real, "x") {
		t.Errorf("PlaceSpellings(relative) = %v", got)
	}
}

// `..` is applied where the walk physically is, never lexically: with
// a -> d/e, `a/../x` is d/x, not x beside a. The answer is checked against the kernel's own resolution.
func TestPlaceSpellingsResolvesDotDotPhysically(t *testing.T) {
	dir, err := ResolveWriteDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "d/e"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "d/x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("d/e", filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
	// a link whose target itself climbs: b -> a/../x  (= d/x)
	if err := os.Symlink("a/../x", filepath.Join(dir, "b")); err != nil {
		t.Fatal(err)
	}
	for _, place := range []string{dir + "/a/../x", dir + "/b"} {
		got := PlaceSpellings(place)
		f, err := os.Open(place)
		if err != nil {
			t.Fatal(err)
		}
		kernel, err := DescriptorPath(f)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if last := got[len(got)-1]; !pathid.Same(last, kernel) {
			t.Errorf("PlaceSpellings(%s) ends at %s; the kernel opens %s", place, last, kernel)
		}
	}
}

// The read lane may write the shared here-document directory, which may
// hold a state directory (a GEMAGENT_STATE_DIR there); the read lane's own
// rules deny it (ADR-0127 §2). Measured under sandbox-exec, with a sibling
// in the same directory as the control.
func TestReadLaneDeniesAPlaceInTheHereDocumentDirectory(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
	parent, err := os.MkdirTemp("/private/var/tmp", ".gem-agent-place-test-")
	if err != nil {
		t.Skipf("cannot create a directory in /private/var/tmp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(parent) })
	place := filepath.Join(parent, "state")
	if err := os.Mkdir(place, 0o700); err != nil {
		t.Fatal(err)
	}
	sibling, err := os.MkdirTemp("/private/var/tmp", ".gem-agent-sibling-test-")
	if err != nil {
		t.Skipf("cannot create a directory in /private/var/tmp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sibling) })
	proj, err := ResolveWriteDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	spec := Spec{ProjectDir: proj, Protected: []string{ResolvePlace(place)}}
	profile, err := LaneProfile(LaneRead, spec)
	if err != nil {
		t.Fatal(err)
	}
	run := func(command string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		argv := Wrap(profile, "/bin/bash", command)
		return exec.CommandContext(ctx, argv[0], argv[1:]...).Run()
	}
	if err := run("echo ok > " + shellQuote(filepath.Join(sibling, "x"))); err != nil {
		t.Skipf("the read lane cannot write /private/var/tmp here, so there is nothing to deny: %v", err)
	}
	if err := run("echo evil > " + shellQuote(filepath.Join(place, "x"))); err == nil {
		t.Error("the read lane wrote a protected place in /private/var/tmp")
	}
	// The place's parent lies in that directory too: moved away, the
	// place could be edited there and moved back.
	if err := run("mv " + shellQuote(parent) + " " + shellQuote(parent+".moved")); err == nil {
		_ = os.Rename(parent+".moved", parent)
		t.Error("the read lane moved a protected place's parent away")
	}
}

// The three runtimes' project files are guarded alike (ADR-0127 §1): a
// file only one of them protects is a file the other's model may
// rewrite.
func TestPersistentFileHoldsEveryRuntimesProjectFile(t *testing.T) {
	for _, f := range []string{".gem-agent.toml", ".lagent.toml", ".nagent.toml", "sub/.NAGENT.toml"} {
		if !PersistentFile(f) {
			t.Errorf("PersistentFile(%q) = false, want true", f)
		}
	}
	rules := strings.Join(PersistentFiles("/p"), "\n")
	for _, f := range []string{`\.gem-agent\.toml`, `\.lagent\.toml`, `\.nagent\.toml`} {
		if !strings.Contains(rules, f) {
			t.Errorf("the write lane's persistent names lack %s:\n%s", f, rules)
		}
	}
}
