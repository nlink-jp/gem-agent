package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nlink-jp/gem-agent/internal/llm"
)

// ADR-0127 §2: decide applies the registry's protected places after
// Classify, so a write into gem-agent's own places inside the project is
// the operator's alone — neither auto-approval, a policy nor the model
// tier answers it.
func TestDecideKeepsWritesOutOfTheProtectedPlaces(t *testing.T) {
	a, reg := newAgent(t, &mockBackend{}, &approveAll{}, 5)
	place := filepath.Join(reg.ProjectDir(), "gem-agent")
	reg.SetProtected([]string{place})
	d := a.decide(llm.ToolCall{ID: "x", Name: "write_file", Args: map[string]any{"path": "gem-agent/skills/plant.md", "content": "x"}})
	if !d.Verdict.OperatorOnly {
		t.Errorf("a write into a protected place = %+v, want operator-only", d.Verdict)
	}
	d = a.decide(llm.ToolCall{ID: "y", Name: "write_file", Args: map[string]any{"path": "notes.md", "content": "x"}})
	if d.Verdict.OperatorOnly {
		t.Errorf("an ordinary write = %+v, want it unchanged", d.Verdict)
	}
	reg.SetProtected(nil)
	d = a.decide(llm.ToolCall{ID: "z", Name: "write_file", Args: map[string]any{"path": "gem-agent/skills/plant.md", "content": "x"}})
	if d.Verdict.OperatorOnly {
		t.Errorf("no places, yet %+v", d.Verdict)
	}
}

// A link in the project that leads into a place is judged by where it
// leads (withRealPaths before Protect).
func TestDecideFollowsALinkIntoAProtectedPlace(t *testing.T) {
	a, reg := newAgent(t, &mockBackend{}, &approveAll{}, 5)
	place := filepath.Join(reg.ProjectDir(), "guarded")
	if err := os.Mkdir(place, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(place, filepath.Join(reg.ProjectDir(), "innocent")); err != nil {
		t.Fatal(err)
	}
	reg.SetProtected([]string{place})
	d := a.decide(llm.ToolCall{ID: "x", Name: "write_file", Args: map[string]any{"path": "innocent/config.toml", "content": "x"}})
	if !d.Verdict.OperatorOnly {
		t.Errorf("a write through a link into a place = %+v, want operator-only", d.Verdict)
	}
}

// Each of decide's two classifications is protected (ADR-0127 §3): a file
// link whose name is ordinary and whose target lies in a place is caught
// on where it leads, and a link inside a place that leads out is caught
// on the name the write replaces.
func TestDecideProtectsBothTheTargetAndTheName(t *testing.T) {
	a, reg := newAgent(t, &mockBackend{}, &approveAll{}, 5)
	p := reg.ProjectDir()
	place := filepath.Join(p, "guarded")
	if err := os.Mkdir(place, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(place, "config.toml"), filepath.Join(p, "notes.md")} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(place, "config.toml"), filepath.Join(p, "innocent.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../notes.md", filepath.Join(place, "hooks.toml")); err != nil {
		t.Fatal(err)
	}
	reg.SetProtected([]string{place})
	for _, path := range []string{"innocent.md", "guarded/hooks.toml"} {
		d := a.decide(llm.ToolCall{ID: "x", Name: "write_file", Args: map[string]any{"path": path, "content": "x"}})
		if !d.Verdict.OperatorOnly {
			t.Errorf("%s: %+v, want operator-only", path, d.Verdict)
		}
	}
}
