package tools

import (
	"strings"
	"unicode"
)

// OneLine reduces text an MCP server wrote to one line of printable
// runes: every run of whitespace, a newline included, becomes one space,
// and control and format runes are dropped. A server's text that rides a
// line the runtime writes — the mcp_load list, the risk reviewer's
// labelled payload — could otherwise write lines of its own there: a
// forged list entry, or a section the runtime labels, such as the
// operator's instruction (lagent #3). It runs before a first sentence is
// taken, since firstSentence ends a sentence only at ". ".
func OneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
