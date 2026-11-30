package tools

import "testing"

func TestOneLine(t *testing.T) {
	for in, want := range map[string]string{
		" a\r\n\u2028b\u00a0\u200bc ":      "a b c",
		"x\ty\u202ez\a":                    "x yz",
		"\n\t\u200b":                       "",
		"already one line. Two sentences.": "already one line. Two sentences.",
	} {
		if got := OneLine(in); got != want {
			t.Errorf("OneLine(%q) = %q, want %q", in, got, want)
		}
	}
}
