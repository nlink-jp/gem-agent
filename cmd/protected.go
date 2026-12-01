package cmd

import (
	"os"
	"path/filepath"

	"github.com/nlink-jp/gem-agent/internal/config"
	"github.com/nlink-jp/gem-agent/internal/pathid"
	"github.com/nlink-jp/gem-agent/internal/riskbook"
	"github.com/nlink-jp/gem-agent/internal/sandbox"
)

// protectedPlaces lists gem-agent's own places (ADR-0127 §1), as the sandbox
// matches them: the configuration home, the state directory, the
// configuration file in effect and what gem-agent loads or writes beside it
// (the approval policy, its temporary file and lock, the risk rules).
// Each in every spelling the kernel may meet (sandbox.PlaceSpellings): a
// place reached through a link has the link's entry protected too.
// raw holds the names as gem-agent reads them, before any link is resolved —
// built from resolved names, a state directory or a --config file that
// is itself a link had the link left writable (measured in nagent).
// Later sessions trust what is in them, so the model writes none of
// them from any project.
func protectedPlaces(raw sandbox.RootContext, cfgPath string) []string {
	var places []string
	var add func(p string, entries bool)
	add = func(p string, entries bool) {
		if p == "" {
			return
		}
		for _, r := range sandbox.PlaceSpellings(p) {
			dup := false
			for _, q := range places {
				dup = dup || pathid.Same(q, r)
			}
			if !dup {
				places = append(places, r)
			}
			if entries {
				// A place's own entries kept as links elsewhere — the
				// per-file links a dotfiles manager makes, config.toml or
				// skills in ~/.config/gem-agent — lead out of the place's
				// subpath; each is a place of its own (measured in nagent).
				// One level: a link deeper down is not followed.
				for _, e := range linkEntries(r) {
					add(e, false)
				}
			}
		}
	}
	add(raw.ConfigHome, true)
	if raw.ConfigHome != "" {
		// The global skills, one directory per skill: a link per skill
		// into a dotfiles tree is the layout cmd/skills.go invites, and
		// every later session loads a skill's SKILL.md as instructions.
		add(filepath.Join(raw.ConfigHome, "skills"), true)
	}
	add(raw.StateDir, true)
	// The sibling runtimes' configuration homes and state directories
	// (ADR-0127 §1): the three share projects, and a session started in
	// ~/.config could otherwise rewrite their hooks and MCP servers'
	// commands, which run unconfined at their next start.
	for _, p := range siblingPlaces() {
		add(p, true)
	}
	add(raw.ConfigFile, false)
	// What gem-agent loads or writes beside the configuration file in
	// effect, which --config may put outside the configuration home: the
	// approval policy, the temporary file and lock its save writes there
	// (os.WriteFile follows a link planted at the temporary name), and
	// the risk rules.
	if cfgPath != "" {
		// A relative --config is made absolute by PlaceSpellings.
		policy := config.PolicyPath(cfgPath)
		add(policy, false)
		add(policy+".tmp", false)
		add(policy+".lock", false)
		add(riskbook.BasePath(cfgPath), false)
	}
	return places
}

// linkEntries returns the entries of the directory dir that are symbolic
// links, by their path in dir. A dir that is not a directory, or cannot
// be read, has none. Every entry is read: a cap would leave the links
// past it unprotected, and a place that grows (the state directory, one
// entry per project) would pass it in time. One listing at startup costs
// little even then.
func linkEntries(dir string) []string {
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() {
		return nil
	}
	f, err := os.Open(dir)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	ents, _ := f.ReadDir(-1)
	var out []string
	for _, e := range ents {
		if e.Type()&os.ModeSymlink != 0 {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// siblingRuntimes are the other runtimes that share projects with
// gem-agent, with the variable that moves each one's state directory.
var siblingRuntimes = []struct{ name, stateEnv string }{
	{"lagent", "LAGENT_STATE_DIR"},
	{"nagent", "NAGENT_STATE_DIR"},
}

// siblingPlaces returns the sibling runtimes' configuration homes, their
// skills directories (read one level down, as the own one is: a link per
// skill into a dotfiles tree) and their state directories, as each of
// them would find them: ~/.config/<name>, ~/.config/<name>/skills, and
// $<NAME>_STATE_DIR or ~/.local/state/<name>. What a sibling's own
// configuration points at elsewhere — its --config, nagent's runbook
// set — is not known here.
func siblingPlaces() []string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	var out []string
	for _, s := range siblingRuntimes {
		out = append(out, filepath.Join(home, ".config", s.name))
		out = append(out, filepath.Join(home, ".config", s.name, "skills"))
		if d := os.Getenv(s.stateEnv); d != "" {
			out = append(out, d)
		} else {
			out = append(out, filepath.Join(home, ".local", "state", s.name))
		}
	}
	return out
}
