package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nlink-jp/gem-agent/internal/pathid"
)

// Protected places (ADR-0127) are gem-agent's own directories and files —
// the configuration home, the state directory, the configuration file
// in effect and what it loads or writes beside it — and the sibling
// runtimes' configuration homes and state directories. A later session
// trusts what is in them: hooks, MCP servers' commands, the approval
// policy, the risk rules, skills, memory. So the model may not write
// them, whatever directory the session was started in. The project of
// an interactive session is judged only against `/`, home and home's
// ancestors, so a session started in ~/.config, in ~/.config/gem-agent or in
// ~/.local had them inside its project; RefuseRoot never saw them (it
// judges added roots).
//
// One rule, three enforcers, as with PersistentFiles: the write and
// read lanes deny writes under them (protectedRules), the file tools'
// verdict is OperatorOnly for a target in them (InProtected), and
// RefuseRoot keeps write roots off them. The operator lane writes them:
// the operator approves each of its calls.

// ResolvePlace returns the path Seatbelt matches for place: the
// kernel's name of its nearest existing ancestor, with the rest of the
// path as written. A place that does not exist yet is protected too —
// creating it is the write that plants it.
func ResolvePlace(place string) string {
	if place == "" {
		return ""
	}
	p := filepath.Clean(place)
	var rest []string
	for {
		if st, err := os.Lstat(p); err == nil {
			real := p
			if st.IsDir() {
				if c, err := CanonicalDir(p); err == nil {
					real = c
				}
			} else if r, err := filepath.EvalSymlinks(p); err == nil {
				real = r
			}
			for i := len(rest) - 1; i >= 0; i-- {
				real = filepath.Join(real, rest[i])
			}
			return real
		}
		parent := filepath.Dir(p)
		if parent == p {
			return filepath.Clean(place)
		}
		rest = append(rest, filepath.Base(p))
		p = parent
	}
}

// PlaceSpellings returns every path the kernel may meet for place: the
// place resolved (ResolvePlace), and the entry of each symbolic link on
// the way to it, spelled with its parent resolved — a configuration home
// kept in a dotfiles tree (~/.config/gem-agent -> ~/dotfiles/gem-agent) is
// reached through the link, and a session started in ~/.config could
// replace the link by a directory of its own (ADR-0127 §1, measured in
// nagent). The link entries become literal denials (protectedRules).
func PlaceSpellings(place string) []string {
	if place == "" {
		return nil
	}
	// Never cleaned lexically: `a/../b` where a is a link is not b's
	// sibling of a but the parent of a's target, as the kernel walks it.
	// The walk applies each `..` to the physical path it has reached.
	p := place
	if !filepath.IsAbs(p) {
		// A relative --config: the place is where this process finds it.
		wd, err := filepath.Abs(".")
		if err != nil {
			return []string{filepath.Clean(p)}
		}
		p = wd + string(filepath.Separator) + p
	}
	split := func(s string) []string { return strings.Split(s, string(filepath.Separator)) }
	var out []string
	cur := string(filepath.Separator)
	rest := split(p)
	// One link at a time, the walk restarting on its target: a link
	// inside another link's target is an entry of its own. The hop limit
	// stops a loop, as the kernel's own does.
	for hops := 0; len(rest) > 0; {
		c := rest[0]
		rest = rest[1:]
		switch c {
		case "", ".":
			continue
		case "..":
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, c)
		st, err := os.Lstat(next)
		if err != nil {
			cur = filepath.Join(append([]string{next}, rest...)...)
			break
		}
		if st.Mode()&os.ModeSymlink == 0 {
			cur = next
			continue
		}
		parent := cur
		if real, err := CanonicalDir(cur); err == nil {
			parent = real
		}
		out = append(out, filepath.Join(parent, c))
		target, err := os.Readlink(next)
		if hops++; err != nil || hops > maxLinkHops {
			// A link that cannot be followed: its entry is the way in.
			cur = filepath.Join(append([]string{next}, rest...)...)
			break
		}
		// A relative target continues from the link's directory, cur; an
		// absolute one from the root.
		if filepath.IsAbs(target) {
			cur = string(filepath.Separator)
		}
		rest = append(split(target), rest...)
	}
	out = append(out, ResolvePlace(cur))
	var uniq []string
	for _, s := range out {
		dup := false
		for _, u := range uniq {
			dup = dup || pathid.Same(u, s)
		}
		if !dup {
			uniq = append(uniq, s)
		}
	}
	return uniq
}

// maxLinkHops bounds PlaceSpellings' walk, as MAXSYMLINKS bounds the
// kernel's.
const maxLinkHops = 32

// InProtected reports whether path lies in one of places. Case is
// folded, as PersistentFile folds it: the default volume does, so a
// state directory not yet created as `gem-agent` is the same directory when
// the model creates it as `GEM-AGENT`. On a case-sensitive volume the fold
// over-protects, which costs nothing.
func InProtected(path string, places []string) bool {
	if path == "" {
		return false
	}
	p := strings.ToLower(path)
	for _, pl := range places {
		if pl != "" && pathid.Within(strings.ToLower(pl), p) {
			return true
		}
	}
	return false
}

// protectedRules writes the denials for places, for a lane that may
// write writable: each place and everything under it, and each of its
// ancestors that lies in a writable directory — the directory entry
// itself, so the place cannot be moved away, edited and moved back
// (the reason PersistentParents exists). The ancestors are denied by
// name only; writes inside them stay allowed.
func protectedRules(places, writable []string) string {
	var b strings.Builder
	seen := map[string]bool{}
	for _, pl := range places {
		if pl == "" {
			continue
		}
		pl = filepath.Clean(pl)
		// A link entry on the way to a place (PlaceSpellings) is denied
		// by name: it cannot be removed, renamed or replaced; what it
		// points at is the place's own spelling.
		kind := "subpath"
		if st, err := os.Lstat(pl); err == nil && st.Mode()&os.ModeSymlink != 0 {
			kind = "literal"
		}
		if !seen[kind+pl] {
			seen[kind+pl] = true
			fmt.Fprintf(&b, "    (%s %s)\n", kind, sbplString(pl))
		}
		for a := filepath.Dir(pl); a != filepath.Dir(a); a = filepath.Dir(a) {
			in := false
			for _, w := range writable {
				if w != "" && within(w, a) && !pathid.Same(w, a) {
					in = true
				}
			}
			if in && !seen["l"+a] {
				seen["l"+a] = true
				fmt.Fprintf(&b, "    (literal %s)\n", sbplString(a))
			}
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "(deny file-write*\n" + b.String() + ")\n"
}

// reallowInside re-allows dirs that lie in a protected place — the
// session's own work directory and approved-lane cache live in the
// state directory — unless the directory itself holds a place.
func reallowInside(places []string, dirs ...string) string {
	var b strings.Builder
	for _, d := range dirs {
		if d == "" || !InProtected(d, places) {
			continue
		}
		holds := false
		for _, pl := range places {
			if pl != "" && !pathid.Same(pl, d) && within(d, pl) {
				holds = true
			}
		}
		if !holds {
			fmt.Fprintf(&b, "(allow file-write* (subpath %s))\n", sbplString(filepath.Clean(d)))
		}
	}
	return b.String()
}
