package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nlink-jp/gem-agent/internal/llm"
)

// A write replaces the name, so the name is judged as well as where a
// link there leads: AGENTS.md and .claude/settings.json kept as links to
// an ordinary project file were each judged Safe, and the write replaced
// them (ADR-0127 §3).
func TestDecideJudgesTheNameAWriteReplaces(t *testing.T) {
	a, reg := newAgent(t, &mockBackend{}, &approveAll{}, 5)
	p := reg.ProjectDir()
	for _, d := range []string{"docs", ".claude"} {
		if err := os.MkdirAll(filepath.Join(p, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(p, "docs", "guide.md"), []byte("g"), 0o644); err != nil {
		t.Fatal(err)
	}
	for link, to := range map[string]string{
		"AGENTS.md":             "docs/guide.md",
		".claude/settings.json": "../docs/guide.md",
	} {
		if err := os.Symlink(to, filepath.Join(p, link)); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"AGENTS.md", ".claude/settings.json"} {
		for _, tool := range []string{"write_file", "edit_file"} {
			d := a.decide(llm.ToolCall{ID: "x", Name: tool, Args: map[string]any{"path": path, "content": "x", "old_string": "g", "new_string": "x"}})
			if guardRank(d.Verdict) == 0 {
				t.Errorf("%s %s: %+v, want it guarded", tool, path, d.Verdict)
			}
			if want := filepath.Join(p, path); d.Target != want {
				t.Errorf("%s %s: Target = %q, want %q", tool, path, d.Target, want)
			}
		}
	}
	// The link's own target is still an ordinary file to write.
	if d := a.decide(llm.ToolCall{ID: "y", Name: "write_file", Args: map[string]any{"path": "docs/guide.md", "content": "x"}}); guardRank(d.Verdict) != 0 {
		t.Errorf("docs/guide.md: %+v, want ordinary", d.Verdict)
	}
	// Only file writes carry a target.
	if d := a.decide(llm.ToolCall{ID: "z", Name: "read_file", Args: map[string]any{"path": "docs/guide.md"}}); d.Target != "" {
		t.Errorf("read_file: Target = %q, want none", d.Target)
	}
}
