package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFootersSurviveTheOutputCap: search_files and list_tree truncate
// their body to OutputCap and append the footers after it, so a capped
// result still says what it stopped at, which files the walk refused
// and what it ignored (issue #5; lagent e6e8f47). Before, the footers
// were appended first and the whole was truncated, so the footers were
// the part the cap removed and a capped search read as complete.
func TestFootersSurviveTheOutputCap(t *testing.T) {
	r := newRegistry(t)
	dir := r.ProjectDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".env", "API_TOKEN=needle-in-a-credential-file\n")
	write(".gitignore", "build/\n")
	write("build/out.txt", "x\n")
	line := "needle " + strings.Repeat("x", 230) + "\n"
	for i := 0; i < 60; i++ {
		write(fmt.Sprintf("hay%02d.txt", i), strings.Repeat(line, 6))
	}

	after := func(out string) string {
		t.Helper()
		i := strings.Index(out, "[output truncated:")
		if i < 0 {
			t.Fatalf("the fixture did not pass the byte cap (%d bytes)", len(out))
		}
		return out[i:]
	}

	out, err := run(t, r, "search_files", map[string]any{"pattern": "needle"})
	if err != nil {
		t.Fatal(err)
	}
	tail := after(out)
	for _, want := range []string{"matches in", "stopped at the 200-line cap", "[not read:", ".env", "operator's approval"} {
		if !strings.Contains(tail, want) {
			t.Errorf("search footer lost %q after the cap:\n…%s", want, out[max(0, len(out)-600):])
		}
	}
	if strings.Contains(out, "needle-in-a-credential-file") {
		t.Errorf("the walk read credential material")
	}

	for d := 0; d < 18; d++ {
		for f := 0; f < 50; f++ {
			write(fmt.Sprintf("bulk%02d/%s-%02d.txt", d, strings.Repeat("n", 60), f), "x")
		}
	}
	out, err = run(t, r, "list_tree", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	tail = after(out)
	for _, want := range []string{"[stopped at 800 entries", "[ignored:", "build"} {
		if !strings.Contains(tail, want) {
			t.Errorf("tree footer lost %q after the cap:\n…%s", want, out[max(0, len(out)-600):])
		}
	}
}
