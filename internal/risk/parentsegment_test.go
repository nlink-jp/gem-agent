package risk

import "testing"

// A ".." segment climbs out of the project; two dots inside a name do
// not (ADR-0127 §5: `notes..md` was always asked).
func TestWriteWithDotsInANameIsOrdinary(t *testing.T) {
	project := t.TempDir()
	for _, c := range []struct {
		path  string
		block bool
	}{
		{"notes..md", false},
		{"v1..2.txt", false},
		{"docs/a..b/c.md", false},
		{"../outside.md", true},
		{"docs/../../outside.md", true},
		{"..", true},
	} {
		v := Classify("write_file", true, map[string]any{"path": c.path, "content": "x"}, project, "")
		if got := v.Tier == Block; got != c.block {
			t.Errorf("%s: %+v, want block=%v", c.path, v, c.block)
		}
	}
}
