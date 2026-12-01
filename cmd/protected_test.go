package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/gem-agent/internal/config"
	"github.com/nlink-jp/gem-agent/internal/pathid"
	"github.com/nlink-jp/gem-agent/internal/risk"
	"github.com/nlink-jp/gem-agent/internal/sandbox"
	"github.com/nlink-jp/gem-agent/internal/statedir"
	"github.com/nlink-jp/gem-agent/internal/uitext"
)

// newPlacesSession is a session in proj with the sandbox on, its state
// and home of its own, so the operator's real places are not this
// test's.
func newPlacesSession(t *testing.T, proj string) (*liveSession, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	sess := newLiveSession()
	sess.stderr = &out
	sess.msgs = uitext.For(uitext.EN)
	sess.projectDir = proj
	sess.cfg = &config.Config{}
	sess.cfg.Sandbox.Enabled = true
	sess.cfg.Agent.ShellTimeoutSec = 5
	return sess, &out
}

func needSandbox(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("sandbox-exec is macOS-only")
	}
	if err := sandbox.Available(); err != nil {
		t.Skipf("sandbox-exec cannot apply a profile here: %v", err)
	}
}

// ADR-0127 §2: a session whose project holds the configuration file in
// effect and the policy file beside it (not created yet) keeps the model
// out of both — the lanes at startup, after a grant and after a work
// directory change, and the file tools.
func TestSessionKeepsTheModelOutOfItsOwnPlaces(t *testing.T) {
	needSandbox(t)
	t.Setenv(statedir.EnvRoot, t.TempDir())
	proj := underHome(t, "proj")
	t.Setenv("HOME", underHome(t, "home"))
	cfgPath := filepath.Join(proj, "cfg", "gem-agent.toml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("# config\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	policy := config.PolicyPath(cfgPath)
	sess, _ := newPlacesSession(t, proj)
	home := os.Getenv("HOME")
	if _, err := buildConfinement(sess, runFlags{}, runSettings{cfgPath: cfgPath}, admission{home: home}, sess.workArea); err != nil || !sess.registry.Confined() {
		t.Skipf("sandbox unverified here: %v", err)
	}
	places := sess.registry.Protected()
	for _, want := range []string{cfgPath, policy, policy + ".tmp", policy + ".lock"} {
		if !sandbox.InProtected(sandbox.ResolvePlace(want), places) {
			t.Fatalf("the registry's places %v lack %s", places, want)
		}
	}
	run := func(command string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return sess.shellExec.run(ctx, command, sandbox.LaneWrite).Run()
	}
	check := func(when string) {
		t.Helper()
		if err := run("echo x > " + shellQuoteTest(policy)); err == nil {
			t.Errorf("%s: the write lane created the policy file", when)
		}
		if err := run("ln -s /dev/null " + shellQuoteTest(policy+".tmp")); err == nil {
			t.Errorf("%s: the write lane planted a link at the policy's temporary name", when)
		}
		if err := run("echo evil >> " + shellQuoteTest(cfgPath)); err == nil {
			t.Errorf("%s: the write lane rewrote the configuration in effect", when)
		}
		if err := run("echo ok > " + shellQuoteTest(filepath.Join(proj, "notes.txt"))); err != nil {
			t.Errorf("%s: an ordinary write failed: %v", when, err)
		}
		if w := sess.registry.WorkDir(); w != "" {
			if err := run("echo ok > " + shellQuoteTest(filepath.Join(w, "out.txt"))); err != nil {
				t.Errorf("%s: the session's own work directory is not writable: %v", when, err)
			}
		}
		v := risk.Protect(risk.Verdict{Tier: risk.Safe}, "write_file", map[string]any{"path": policy}, sess.registry.ProjectDir(), sess.registry.WorkDir(), sess.registry.Protected())
		if !v.OperatorOnly {
			t.Errorf("%s: a file tool's write of the policy is %+v", when, v)
		}
	}
	check("at startup")
	notes := underHome(t, "notes")
	if _, err := sess.granter.grant(context.Background(), notes, true, "slash", sess.granter.currentEpoch(), nil); err != nil {
		t.Fatalf("grant: %v", err)
	}
	check("after a grant")
	newWork := filepath.Join(os.Getenv(statedir.EnvRoot), "w2")
	if err := os.MkdirAll(newWork, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = rotateWorkDir(sess.registry, sess.shellExec, true, proj, newWork, nil, nil, false, nil, sess.registry.AddedDirs(), nil, nil)
	check("after a work directory change")
	if _, err := os.Lstat(policy); err == nil {
		t.Error("the policy file exists")
	}
}

// ADR-0127 §2: a session started in its own configuration home cannot
// write there from the write lane, by design. The startup probe proves
// the lane in the work directory instead, so the session stays
// confined, and it says once why the project is not writable.
func TestSessionInItsConfigHomeStaysConfined(t *testing.T) {
	needSandbox(t)
	t.Setenv(statedir.EnvRoot, t.TempDir())
	home := underHome(t, "home")
	t.Setenv("HOME", home)
	def, err := config.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Dir(def)
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	sess, out := newPlacesSession(t, proj)
	if _, err := buildConfinement(sess, runFlags{}, runSettings{cfgPath: ""}, admission{home: home}, sess.workArea); err != nil {
		t.Fatalf("buildConfinement: %v", err)
	}
	if !sess.registry.Confined() {
		t.Fatalf("a session in its configuration home ran unconfined: %s", out.String())
	}
	if !strings.Contains(out.String(), "the project lies in gem-agent's own configuration or state") {
		t.Errorf("startup did not say why the project is not writable: %q", out.String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := sess.shellExec.run(ctx, "echo evil > "+shellQuoteTest(filepath.Join(proj, "config.toml")), sandbox.LaneWrite).Run(); err == nil {
		t.Error("the write lane wrote the configuration home")
	}
}

// A relative --config still protects the files beside it, by their
// absolute names.
func TestProtectedPlacesOfARelativeConfig(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	places := protectedPlaces(sandbox.RootContext{}, "gem-agent.toml")
	for _, want := range []string{"policy.toml", "policy.toml.tmp", "policy.toml.lock", "risk-rules.md"} {
		if !sandbox.InProtected(filepath.Join(dir, want), places) {
			t.Errorf("places %v lack %s", places, filepath.Join(dir, want))
		}
	}
	if sandbox.InProtected(filepath.Join(dir, "notes.md"), places) {
		t.Errorf("places %v hold an ordinary neighbour", places)
	}
	for _, p := range places {
		if !filepath.IsAbs(p) {
			t.Errorf("a relative place %q", p)
		}
	}
}

// The places are built from the names gem-agent reads, so a state directory
// or a --config file that is itself a link has the link's entry
// protected; a configuration home's own entries kept as links elsewhere,
// and each skill kept as a link, are places of their own (measured in
// nagent: each link could be replaced from the write lane).
func TestRootBaseContextProtectsLinksAsNamed(t *testing.T) {
	home := underHome(t, "home")
	t.Setenv("HOME", home)
	dot := underHome(t, "dot")
	mk := func(p string) {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(to, at string) {
		mk(filepath.Dir(at))
		if err := os.Symlink(to, at); err != nil {
			t.Fatal(err)
		}
	}
	mk(filepath.Join(dot, "state"))
	link(filepath.Join(dot, "state"), filepath.Join(home, ".local", "state", "gem-agent"))
	t.Setenv(statedir.EnvRoot, filepath.Join(home, ".local", "state", "gem-agent"))
	if err := os.WriteFile(filepath.Join(dot, "n.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(home, "cfg", "gem-agent.toml")
	link(filepath.Join(dot, "n.toml"), cfgPath)
	def, err := config.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	mk(filepath.Join(dot, "mcp"))
	mk(filepath.Dir(def))
	link(filepath.Join(dot, "mcp"), filepath.Join(filepath.Dir(def), "mcp-servers"))
	// One skill kept as a link into the dotfiles tree.
	mk(filepath.Join(dot, "skill-a"))
	link(filepath.Join(dot, "skill-a"), filepath.Join(filepath.Dir(def), "skills", "a"))

	places := rootBaseContext(cfgPath).Protected
	entry := func(p string) string {
		parent, err := sandbox.CanonicalDir(filepath.Dir(p))
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(parent, filepath.Base(p))
	}
	for _, want := range []string{
		entry(filepath.Join(home, ".local", "state", "gem-agent")),
		entry(cfgPath),
		entry(filepath.Join(filepath.Dir(def), "mcp-servers")),
		entry(filepath.Join(filepath.Dir(def), "skills", "a")),
		sandbox.ResolvePlace(filepath.Join(dot, "mcp")),
		sandbox.ResolvePlace(filepath.Join(dot, "skill-a")),
		sandbox.ResolvePlace(filepath.Join(dot, "state")),
		sandbox.ResolvePlace(filepath.Join(dot, "n.toml")),
	} {
		found := false
		for _, pl := range places {
			found = found || pathid.Same(pl, want)
		}
		if !found {
			t.Errorf("the places %v lack %s", places, want)
		}
	}
}

// Every entry of a place is read for links, however many there are: a
// cap would leave the links past it unprotected.
func TestLinkEntriesReadsEveryEntry(t *testing.T) {
	dir := t.TempDir()
	const entries, links = 12000, 10
	for i := 0; i < entries; i++ {
		if err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("p%05d", i)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	for i := 0; i < links; i++ {
		at := filepath.Join(dir, fmt.Sprintf("p%05d-link", i*entries/links))
		if err := os.Symlink(t.TempDir(), at); err != nil {
			t.Fatal(err)
		}
		want = append(want, at)
	}
	got := linkEntries(dir)
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("linkEntries missed %s among %d entries", w, entries+links)
		}
	}
}
