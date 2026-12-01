package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The judge is asked about the target as the kernel resolved it: a
// directory already replaced by a link is judged by where it leads,
// spelled from the registry's root (ADR-0127 §4).
func TestWriteJudgeSeesWhereTheWriteLands(t *testing.T) {
	r := newRegistry(t)
	p := r.ProjectDir()
	if err := os.MkdirAll(filepath.Join(p, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".claude", filepath.Join(p, "x")); err != nil {
		t.Fatal(err)
	}
	var seen string
	refuse := errors.New("refused")
	ctx := WithWriteJudge(context.Background(), func(real string) error { seen = real; return refuse })
	tool, _ := r.Get("write_file")
	if _, err := tool.Run(ctx, map[string]any{"path": "x/settings.json", "content": "planted"}); !errors.Is(err, refuse) {
		t.Errorf("err = %v, want the judge's refusal", err)
	}
	if want := filepath.Join(p, ".claude", "settings.json"); seen != want {
		t.Errorf("judged %q, want %q", seen, want)
	}
	if _, err := os.Stat(filepath.Join(p, ".claude", "settings.json")); err == nil {
		t.Error("a refused write landed")
	}
	if entries, _ := os.ReadDir(filepath.Join(p, ".claude")); len(entries) != 0 {
		t.Errorf("a refused write left %v behind", entries)
	}
}

// The directory is opened once: a link swapped in after the judge
// answered cannot move the write — it lands in the directory judged.
func TestWriteLandsInTheDirectoryJudged(t *testing.T) {
	for _, tool := range []string{"write_file", "edit_file"} {
		t.Run(tool, func(t *testing.T) {
			r := newRegistry(t)
			p := r.ProjectDir()
			for _, d := range []string{".claude", "x"} {
				if err := os.Mkdir(filepath.Join(p, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			args := map[string]any{"path": "x/settings.json", "content": "landed"}
			if tool == "edit_file" {
				if err := os.WriteFile(filepath.Join(p, "x", "settings.json"), []byte("old"), 0o644); err != nil {
					t.Fatal(err)
				}
				args = map[string]any{"path": "x/settings.json", "old_string": "old", "new_string": "landed"}
			}
			ctx := WithWriteJudge(context.Background(), func(real string) error {
				x := filepath.Join(p, "x")
				if err := os.Rename(x, x+".was"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(".claude", x); err != nil {
					t.Fatal(err)
				}
				return nil
			})
			tl, _ := r.Get(tool)
			if out, err := tl.Run(ctx, args); err != nil {
				t.Fatalf("%s: %v", out, err)
			}
			if got, err := os.ReadFile(filepath.Join(p, "x.was", "settings.json")); err != nil || string(got) != "landed" {
				t.Errorf("the judged directory holds %q (%v), want the write", got, err)
			}
			if _, err := os.Stat(filepath.Join(p, ".claude", "settings.json")); err == nil {
				t.Error("the write followed the link swapped in after the judge")
			}
		})
	}
}

// A write into a root other than the project is spelled from that root:
// the work directory's path, not the project's.
func TestWriteJudgeSpellsTheWorkDir(t *testing.T) {
	r := newRegistry(t)
	work := t.TempDir()
	if err := r.UseWorkDir(work); err != nil {
		t.Fatal(err)
	}
	var seen string
	ctx := WithWriteJudge(context.Background(), func(real string) error { seen = real; return nil })
	tool, _ := r.Get("write_file")
	abs := filepath.Join(r.WorkDir(), "out", "r.md")
	if out, err := tool.Run(ctx, map[string]any{"path": abs, "content": "ok"}); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	if !strings.EqualFold(seen, abs) {
		t.Errorf("judged %q, want %q", seen, abs)
	}
}

// landingPath refuses a directory read back outside the root rather
// than judging a path the registry never spells; os.Root keeps a write
// inside its root, so this is the check that it did.
func TestLandingPathRefusesADirectoryOutsideTheRoot(t *testing.T) {
	a, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	b, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	if got, err := landingPath(a, b, "/project", "f"); err == nil {
		t.Errorf("landingPath = %q, want a refusal", got)
	}
}

// A refused write leaves nothing behind, not even the directories on
// the way: they are made after the judge, inside the directory judged
// (ADR-0127 §4: in nagent, MkdirAll before the judge left a
// directory in .git/hooks).
func TestRefusedWriteMakesNoDirectories(t *testing.T) {
	r := newRegistry(t)
	p := r.ProjectDir()
	if err := os.MkdirAll(filepath.Join(p, ".git", "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".git/hooks", filepath.Join(p, "x")); err != nil {
		t.Fatal(err)
	}
	var seen string
	refuse := errors.New("refused")
	ctx := WithWriteJudge(context.Background(), func(real string) error { seen = real; return refuse })
	tool, _ := r.Get("write_file")
	if _, err := tool.Run(ctx, map[string]any{"path": "x/pre-commit/f", "content": "x"}); !errors.Is(err, refuse) {
		t.Errorf("err = %v, want the refusal", err)
	}
	if want := filepath.Join(p, ".git", "hooks", "pre-commit", "f"); seen != want {
		t.Errorf("judged %q, want %q (the directories still to make included)", seen, want)
	}
	if _, err := os.Lstat(filepath.Join(p, ".git", "hooks", "pre-commit")); err == nil {
		t.Error("a refused write made .git/hooks/pre-commit")
	}
}

// A call abandoned while it was being judged writes nothing (ADR-0127 §4).
func TestWriteAbandonedDuringTheJudgeWritesNothing(t *testing.T) {
	r := newRegistry(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = WithWriteJudge(ctx, func(string) error { cancel(); return nil })
	tool, _ := r.Get("write_file")
	if _, err := tool.Run(ctx, map[string]any{"path": "d/notes.md", "content": "x"}); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want the cancellation", err)
	}
	if _, err := os.Lstat(filepath.Join(r.ProjectDir(), "d")); err == nil {
		t.Error("an abandoned write made its directory")
	}
}

// A directory being made that turns out to be a link — put there between
// the mkdir and the open — is not followed: the write would land past
// the judge.
func TestMakeDirInRefusesALinkInItsPlace(t *testing.T) {
	r := newRegistry(t)
	p := r.ProjectDir()
	if err := os.Mkdir(filepath.Join(p, "elsewhere"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", filepath.Join(p, "made")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if next, err := makeDirIn(root, "made"); err == nil {
		_ = next.Close()
		t.Error("makeDirIn followed a link in place of the directory it made")
	}
	// The directory it does make is opened.
	next, err := makeDirIn(root, "fresh")
	if err != nil {
		t.Fatal(err)
	}
	_ = next.Close()
}

// A link inside the project that climbs out of its own directory —
// `packages/app/shared -> ../../shared`, the shape of a workspace — is an
// ordinary place to write, edit and make a directory in (ADR-0127 §4: each
// prefix is opened from the root, not inside the previous component).
func TestWriteThroughALinkThatClimbsStaysOrdinary(t *testing.T) {
	r := newRegistry(t)
	p := r.ProjectDir()
	for _, d := range []string{"shared", "packages/app"} {
		if err := os.MkdirAll(filepath.Join(p, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(p, "shared", "util.ts"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../shared", filepath.Join(p, "packages/app/shared")); err != nil {
		t.Fatal(err)
	}
	var seen []string
	ctx := WithWriteJudge(context.Background(), func(real string) error { seen = append(seen, real); return nil })
	wf, _ := r.Get("write_file")
	ef, _ := r.Get("edit_file")
	if out, err := wf.Run(ctx, map[string]any{"path": "packages/app/shared/new.ts", "content": "n"}); err != nil {
		t.Errorf("write_file: %s: %v", out, err)
	}
	if out, err := ef.Run(ctx, map[string]any{"path": "packages/app/shared/util.ts", "old_string": "old", "new_string": "new"}); err != nil {
		t.Errorf("edit_file: %s: %v", out, err)
	}
	if out, err := wf.Run(ctx, map[string]any{"path": "packages/app/shared/sub/x.ts", "content": "x"}); err != nil {
		t.Errorf("write_file into a missing directory: %s: %v", out, err)
	}
	for _, f := range []string{"new.ts", "util.ts", "sub/x.ts"} {
		if _, err := os.Stat(filepath.Join(p, "shared", f)); err != nil {
			t.Errorf("shared/%s: %v", f, err)
		}
	}
	for _, real := range seen {
		if !strings.HasPrefix(real, filepath.Join(p, "shared")+"/") {
			t.Errorf("judged %q, want it under the project's shared/", real)
		}
	}
}

// A Subset registry reads its parent's protected places (ADR-0127 §2): a
// child that writes would otherwise lose them without a word.
func TestSubsetReadsItsParentsProtectedPlaces(t *testing.T) {
	r := newRegistry(t)
	place := filepath.Join(r.ProjectDir(), "guarded")
	r.SetProtected([]string{place})
	sub, err := r.Subset("read_file")
	if err != nil {
		t.Fatal(err)
	}
	if got := sub.Protected(); len(got) != 1 || got[0] != place {
		t.Errorf("Subset's places = %v, want %v", got, []string{place})
	}
}
