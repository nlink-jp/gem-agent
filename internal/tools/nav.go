package tools

// Project navigation tools (ADR-0013, reshaped by ADR-0052): a tree
// listing and a fast grep. Both are read-only, project-confined, and
// dependency-free — an optional ripgrep prerequisite would fork the
// behavior into two variants (ADR-0013). Neither follows symlinks: a
// walk that follows links can leave the project through a link the
// per-path checks never see.
//
// Both walks are ignore-aware (internal/ignore): well-known
// dependency/build directories and .gitignore'd entries are skipped
// during enumeration — measured 99.3% of a real Tauri project — and
// every skip is reported, never silent. Explicit paths are untouched:
// ignoring filters discovery, not access.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/nlink-jp/gem-agent/internal/ignore"
)

const (
	// treeEntryCap bounds one list_tree result. Hitting it is reported,
	// with the way to see more (narrow to a subdirectory).
	treeEntryCap = 800
	// treePerDirCap bounds entries shown per directory, so one huge
	// directory cannot starve every sibling that sorts after it
	// (ADR-0052). The remainder is reported, never silent.
	treePerDirCap = 50
	// treeDepthDefault/Max bound recursion. Depth 0 means "default".
	treeDepthDefault = 12
	treeDepthMax     = 32

	// searchMatchCap bounds shown result lines; hitting it is
	// reported, never silent.
	searchMatchCap = 200
	// searchPerFileCap bounds match lines shown per file; the rest of
	// the file is still counted and the count reported (ADR-0052), so
	// a capped result carries distribution, not the alphabetical head.
	searchPerFileCap = 5
	// searchFileCap skips files larger than this — grep on a huge
	// artifact is noise at context prices.
	searchFileCap = 2 * 1024 * 1024
	// searchLineClip bounds one matched line in the output.
	searchLineClip = 240
	// binarySniff is how many leading bytes decide text vs binary.
	binarySniff = 8192
)

// vcsDirs are skipped entirely by both tools — plumbing, not project
// content. This is stated in the tool descriptions rather than done
// silently.
var vcsDirs = map[string]bool{".git": true, ".hg": true, ".svn": true}

// ignoreTally aggregates what a walk skipped, for the honesty footer
// (ADR-0052: every skip is reported).
type ignoreTally struct {
	dirs, files int
	names       []string
}

func (t *ignoreTally) dir(name string) {
	t.dirs++
	for _, n := range t.names {
		if n == name {
			return
		}
	}
	if len(t.names) < 5 {
		t.names = append(t.names, name)
	}
}

func (t *ignoreTally) summary() string {
	if t.dirs == 0 && t.files == 0 {
		return ""
	}
	var parts []string
	if t.dirs > 0 {
		parts = append(parts, fmt.Sprintf("%d dirs (%s)", t.dirs, strings.Join(t.names, ", ")))
	}
	if t.files > 0 {
		parts = append(parts, fmt.Sprintf("%d files", t.files))
	}
	return fmt.Sprintf("[ignored: %s — pass include_ignored=true to include them]", strings.Join(parts, ", "))
}

func (r *Registry) listTree() *Tool {
	return &Tool{
		Name: "list_tree",
		Description: "List the project as an indented tree (directories end with /), recursively from " +
			"an optional subdirectory. Dependency and build directories (node_modules, vendor, dist, " +
			"target, …) and .gitignore'd entries are skipped — ignored directories still appear, " +
			"marked [ignored], and every skip is reported; pass include_ignored=true to include them. " +
			"VCS internals (.git and friends) are skipped; symlinks are shown but not followed. Big " +
			"directories are elided at a reported per-directory cap. To orient in a large project, " +
			"start with dirs_only=true, then descend. Prefer this over repeated list_files calls.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":            map[string]any{"type": "string", "description": "subdirectory to start from (default: the project root)"},
				"depth":           map[string]any{"type": "integer", "description": fmt.Sprintf("maximum depth (default %d, max %d)", treeDepthDefault, treeDepthMax)},
				"dirs_only":       map[string]any{"type": "boolean", "description": "directories only, each annotated with its file count — a large project in one screenful; a directory with no subdirectories lists its files instead"},
				"include_ignored": map[string]any{"type": "boolean", "description": "also descend into ignored directories and list .gitignore'd entries"},
			},
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			p, _ := args["path"].(string)
			if p == "" {
				p = "."
			}
			abs, err := r.resolvePath(p)
			if err != nil {
				return "", err
			}
			depth := treeDepthDefault
			if d, ok := args["depth"].(float64); ok && d > 0 {
				depth = min(int(d), treeDepthMax)
			}
			dirsOnly, _ := args["dirs_only"].(bool)
			includeIgnored, _ := args["include_ignored"].(bool)
			rules := ignore.RootWith(r.projectDir, abs, includeIgnored, r.gitignoreReader)
			tally := &ignoreTally{}

			var b strings.Builder
			entries := 0
			truncated := ""
			interrupted := false
			// topFiles keeps the files dirs_only hides at the start
			// directory, so a flat directory lists them (ADR-0084 §3:
			// the false "(empty directory)" cost a list_files round —
			// and so, measured in lagent, did a count naming list_files).
			var topFiles []string
			var walk func(dir string, level int, rules *ignore.Rules)
			walk = func(dir string, level int, rules *ignore.Rules) {
				if truncated != "" || interrupted {
					return
				}
				// Cancellation ends the walk (ADR-0065 §1): consulted
				// before every directory read, so Ctrl+C on a slow
				// filesystem costs one syscall, not the remaining tree.
				if ctx.Err() != nil {
					interrupted = true
					return
				}
				items, more, err := r.readDirIn(dir)
				if err != nil {
					fmt.Fprintf(&b, "%s[unreadable: %s]\n", strings.Repeat("  ", level), filepath.Base(dir))
					return
				}
				if more {
					fmt.Fprintf(&b, "%s[%s has more than %d entries — the rest is not walked]\n", strings.Repeat("  ", level), filepath.Base(dir), DirEntryCap)
				}
				sort.Slice(items, func(i, j int) bool { return items[i].Name() < items[j].Name() })

				// Classify first, so the per-directory elision line can
				// state how many printable entries it hides.
				type row struct {
					e       os.DirEntry
					ignored bool
				}
				var rows []row
				for _, e := range items {
					// A submodule's .git is a file, not a directory —
					// VCS plumbing is skipped by name either way.
					if vcsDirs[e.Name()] {
						continue
					}
					ignored := rules.Ignored(e.Name(), e.IsDir())
					if ignored && !e.IsDir() {
						tally.files++
						continue
					}
					if ignored {
						tally.dir(e.Name())
					}
					if dirsOnly && !e.IsDir() {
						// Kept for the start directory: a directory with
						// files and no subdirectory lists them instead
						// of reading as empty (ADR-0084 §3).
						if level == 0 {
							name := e.Name()
							if e.Type()&os.ModeSymlink != 0 {
								name += "@" // shown, never followed (ADR-0013 §3)
							}
							topFiles = append(topFiles, name)
						}
						continue
					}
					rows = append(rows, row{e, ignored})
				}

				indent := strings.Repeat("  ", level)
				for i, row := range rows {
					if interrupted {
						return // a child walk saw the cancel
					}
					if entries >= treeEntryCap {
						truncated = fmt.Sprintf("[stopped at %d entries — pass a subdirectory path to see more]", treeEntryCap)
						return
					}
					if i >= treePerDirCap {
						fmt.Fprintf(&b, "%s[+%d more entries]\n", indent, len(rows)-i)
						entries++
						break
					}
					entries++
					e := row.e
					switch {
					case row.ignored:
						fmt.Fprintf(&b, "%s%s/ [ignored]\n", indent, e.Name())
					case e.Type()&os.ModeSymlink != 0:
						// Shown, never followed (ADR-0013 §3).
						fmt.Fprintf(&b, "%s%s@\n", indent, e.Name())
					case e.IsDir():
						if dirsOnly {
							n, more := r.countFiles(filepath.Join(dir, e.Name()))
							plus := ""
							if more {
								plus = "+" // the listing stopped at DirEntryCap: a lower bound
							}
							fmt.Fprintf(&b, "%s%s/ (%d%s files)\n", indent, e.Name(), n, plus)
						} else {
							fmt.Fprintf(&b, "%s%s/\n", indent, e.Name())
						}
						if level+1 >= depth {
							fmt.Fprintf(&b, "%s  [depth limit — pass path=%q to descend]\n",
								indent, relOrDot(r.projectDir, filepath.Join(dir, e.Name())))
							continue
						}
						walk(filepath.Join(dir, e.Name()), level+1, rules.Descend(e.Name()))
					default:
						fmt.Fprintf(&b, "%s%s\n", indent, e.Name())
					}
				}
			}
			walk(abs, 0, rules)
			out := b.String()
			// Keyed on printed rows, not on an empty buffer: the
			// "more than N entries" note above the rows is not a row.
			if entries == 0 && !interrupted {
				switch {
				case dirsOnly && len(topFiles) > 0:
					shown := topFiles
					if len(shown) > treePerDirCap {
						shown = shown[:treePerDirCap]
					}
					out += fmt.Sprintf("(no subdirectories; %d files)\n%s\n", len(topFiles), strings.Join(shown, "\n"))
					if len(topFiles) > len(shown) {
						out += fmt.Sprintf("[+%d more files]\n", len(topFiles)-len(shown))
					}
				case out == "":
					out = "(empty directory)"
				}
			}
			// The cut lines and the tally ride after the byte cap: a
			// footer inside the capped text is the part the cap removes,
			// and a capped tree then reads as a whole one (issue #5,
			// lagent e6e8f47).
			var foot strings.Builder
			if truncated != "" {
				foot.WriteString(truncated + "\n")
			}
			if interrupted {
				// A partial tree is a result, never silently a whole
				// one (ADR-0052's rule applied to ADR-0065's cut).
				foot.WriteString("[interrupted — the tree above is partial]\n")
			}
			if s := tally.summary(); s != "" {
				foot.WriteString(s + "\n")
			}
			out = truncate(strings.TrimRight(out, "\n"), OutputCap)
			if f := strings.TrimRight(foot.String(), "\n"); f != "" {
				if out != "" {
					out += "\n"
				}
				out += f
			}
			if n := rules.Note(); n != "" {
				out = n + "\n" + out
			}
			return out, nil
		},
	}
}

// countFiles counts the non-directory entries of one directory, for
// the dirs_only annotation.
func (r *Registry) countFiles(dir string) (int, bool) {
	items, more, err := r.readDirIn(dir)
	if err != nil {
		return 0, false
	}
	n := 0
	for _, e := range items {
		if !e.IsDir() {
			n++
		}
	}
	return n, more
}

func (r *Registry) searchFiles() *Tool {
	return &Tool{
		Name: "search_files",
		Description: "Fast text search across project files (pure grep, no index). pattern is a Go " +
			"regular expression — set literal=true to search for the exact string instead. Results " +
			"are path:line: text, at most 5 shown per file with the remainder counted. Dependency " +
			"and build directories (node_modules, vendor, dist, …) and .gitignore'd files are " +
			"skipped and reported — pass include_ignored=true to search them too. For a broad " +
			"\"where does this live\" question, start with mode=\"files\" (per-file counts only) " +
			"and narrow with include (gitignore-style file pattern, e.g. \"*.go\" or \"src/**\") " +
			"or path. VCS internals and symlinks are not walked; binary, image and unreadable files and " +
			"files over 2MB are not searched and are counted in a closing line (files over 2MB by name, " +
			"for reading another way). Caps are reported, and a file this tool may not read is named rather than hidden. " +
			"Prefer this over reading files wholesale to locate something.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"pattern":         map[string]any{"type": "string", "description": "Go regexp (or exact string with literal=true)"},
				"path":            map[string]any{"type": "string", "description": "subdirectory to search (default: the project root)"},
				"literal":         map[string]any{"type": "boolean", "description": "treat pattern as an exact string, not a regexp"},
				"include":         map[string]any{"type": "string", "description": "only scan files matching this gitignore-style pattern (e.g. \"*.go\", \"src/**\")"},
				"mode":            map[string]any{"type": "string", "description": "\"content\" (default: matching lines) or \"files\" (per-file match counts only)"},
				"include_ignored": map[string]any{"type": "boolean", "description": "also search ignored directories and .gitignore'd files"},
			},
			"required": []string{"pattern"},
		},
		Run: func(ctx context.Context, args map[string]any) (string, error) {
			// The kernel adjudicates this read (ADR-0086 §1): in the
			// child, credential material cannot be opened at all.
			if out, err, ok := r.viaChild(ctx, "search_files", args); ok {
				return out, err
			}
			pattern, _ := args["pattern"].(string)
			if pattern == "" {
				return "", fmt.Errorf("pattern is required")
			}
			if lit, _ := args["literal"].(bool); lit {
				pattern = regexp.QuoteMeta(pattern)
			}
			re, err := regexp.Compile(pattern)
			if err != nil {
				return "", fmt.Errorf("invalid pattern: %w (set literal=true to search for the exact string)", err)
			}
			blocks := blockCheckable(pattern, re) // ADR-0125 §3
			mode, _ := args["mode"].(string)
			if mode != "" && mode != "content" && mode != "files" {
				return "", fmt.Errorf("unknown mode %q — valid: \"content\", \"files\"", mode)
			}
			var inc *ignore.IncludePattern
			if spec, _ := args["include"].(string); spec != "" {
				if inc, err = ignore.CompileInclude(spec); err != nil {
					return "", fmt.Errorf("invalid include: %w", err)
				}
			}
			p, _ := args["path"].(string)
			if p == "" {
				p = "."
			}
			abs, err := r.resolvePath(p)
			if err != nil {
				return "", err
			}
			includeIgnored, _ := args["include_ignored"].(bool)
			rules := ignore.RootWith(r.projectDir, abs, includeIgnored, r.gitignoreReader)
			tally := &ignoreTally{}

			var b strings.Builder
			totalMatches, filesHit, filesScanned, filteredOut, shownLines := 0, 0, 0, 0, 0
			unwalked := 0        // directories cut at DirEntryCap
			var refused []string // files the kernel would not let us read (ADR-0086 §3)
			refusedAll := 0      // all of them; the names stop at searchPerFileCap
			skips := &searchSkips{}
			capped := false
			interrupted := false
			// One goroutine walks, workers read and match the files it
			// finds, and this goroutine takes every step in walk order
			// and does what the sequential loop did (ADR-0125 §2). The
			// walk holds each directory open and reaches what is in it
			// by one name (§1).
			consume := func(items <-chan searchItem) {
				for {
					// Cancellation ends the search (ADR-0065 §1),
					// consulted before every step.
					if ctx.Err() != nil {
						interrupted = true
						return
					}
					it, ok := <-items
					if !ok {
						return
					}
					switch it.kind {
					case itemDirEntered: // counts nothing
					case itemEnd:
						if it.interrupted {
							interrupted = true
						}
						return
					case itemDirUnlisted:
						skips.dirs++
					case itemDirOverCap:
						unwalked++
					case itemIgnoredDir:
						tally.dir(it.name)
					case itemIgnoredFile:
						tally.files++
					case itemFiltered:
						filteredOut++
					case itemSkip:
						skips.add(it.skip, it.name)
					case itemFile:
						res := <-it.res
						if res.cut {
							// Not read or scanned to the end: this
							// file's partial count is dropped — the
							// footer names the cut.
							interrupted = true
							return
						}
						if res.skip != skipNone {
							// A file the cage refused is named, not
							// hidden: the shape `grep -r` has, and the
							// shape every skip takes (ADR-0086 §3).
							if errors.Is(res.err, fs.ErrPermission) {
								refusedAll++
								if len(refused) < searchPerFileCap {
									refused = append(refused, it.name)
								}
							} else {
								skips.add(res.skip, it.name)
							}
							continue
						}
						filesScanned++
						if res.count == 0 {
							continue
						}
						filesHit++
						totalMatches += res.count
						if mode == "files" {
							fmt.Fprintf(&b, "%s (%d matches)\n", it.name, res.count)
							shownLines++
						} else {
							for _, h := range res.hits {
								fmt.Fprintf(&b, "%s:%d: %s\n", it.name, h.n, h.text) // clipped by the worker
							}
							shownLines += len(res.hits)
							if res.count > len(res.hits) {
								fmt.Fprintf(&b, "  … +%d more in this file\n", res.count-len(res.hits))
							}
						}
						if shownLines >= searchMatchCap {
							capped = true
							return
						}
					}
				}
			}
			if ctx.Err() != nil {
				interrupted = true
			} else if start, release, err := r.openWalkStart(abs); err != nil {
				skips.dirs++ // a start that cannot be listed, as before
			} else {
				workers := searchWorkers()
				stop := make(chan struct{})
				items := make(chan searchItem, 2*workers-1)
				jobs := make(chan searchJob)
				w := &searchWalker{ctx: ctx, stop: stop, items: items, jobs: jobs,
					abs: abs, projectDir: r.projectDir, inc: inc}
				var wg sync.WaitGroup
				wg.Go(func() { w.run(newDirRef(start), rules) })
				for range workers {
					wg.Go(func() { searchWorker(ctx, stop, jobs, re, blocks) })
				}
				consume(items)
				// The call ends here, finished, capped or cancelled: the
				// walk and the workers stop, and no goroutine of the
				// call outlives it. Every directory handle is closed by
				// then; the session root is given back last.
				close(stop)
				wg.Wait()
				release()
			}

			extra := ""
			if filteredOut > 0 {
				extra = fmt.Sprintf(", %d filtered by include", filteredOut)
			}
			// The match count, the cut lines, the refused names and the
			// skip lines ride after the byte cap: a footer inside the
			// capped text is the part the cap removes — a capped search
			// then read as complete and lost the files the cage refused
			// (ADR-0086 §3; issue #5, lagent e6e8f47).
			var body string
			var foot strings.Builder
			if totalMatches == 0 {
				body = fmt.Sprintf("no matches (%d files scanned%s)", filesScanned, extra)
			} else {
				body = b.String()
				fmt.Fprintf(&foot, "\n%d matches in %d files (%d scanned%s)", totalMatches, filesHit, filesScanned, extra)
				if capped {
					fmt.Fprintf(&foot, " — stopped at the %d-line cap; narrow with path or include, or use mode=\"files\"", searchMatchCap)
				}
			}
			if interrupted {
				// What was found stays a result (the transcript keeps
				// it for a resume); the cut is named, never silent.
				fmt.Fprintf(&foot, "\n[interrupted after %d files scanned — results above are partial]", filesScanned)
			}
			if unwalked > 0 {
				fmt.Fprintf(&foot, "\n[%d director%s had more than %d entries — the rest of each was not searched]", unwalked, plural(unwalked, "y", "ies"), DirEntryCap)
			}
			if len(refused) > 0 {
				more := ""
				if refusedAll > len(refused) {
					more = fmt.Sprintf(" and %d more", refusedAll-len(refused))
				}
				fmt.Fprintf(&foot, "\n[not read: %s%s — reading one needs the operator's approval]", strings.Join(refused, ", "), more)
			}
			if s := skips.summary(); s != "" {
				foot.WriteString("\n" + s)
			}
			if s := tally.summary(); s != "" {
				foot.WriteString("\n" + s)
			}
			out := truncate(body, OutputCap) + foot.String()
			if n := rules.Note(); n != "" {
				out = n + "\n" + out
			}
			return out, nil
		},
	}
}

// relOrDot renders a path relative to the project for display. A path
// outside the project — the session work directory, listed by its
// absolute path — is shown absolute rather than as a climb through
// "../..", which reads as an escape and is not one.
func relOrDot(projectDir, p string) string {
	rel, err := filepath.Rel(projectDir, p)
	if err != nil || strings.HasPrefix(rel, "..") {
		return p
	}
	return rel
}

func clipRunes(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// searchSkip is why search_files did not search a file (ADR-0096 §4).
type searchSkip int

const (
	skipNone searchSkip = iota
	skipSize
	skipBinary
	skipImage
	skipUnreadable
)

// searchSkips counts the files a walk did not search, by reason, and
// names the oversized ones — the ones worth reading another way (a byte
// window, a shell command) — up to searchPerFileCap.
type searchSkips struct {
	n         [skipUnreadable + 1]int
	sizeNames []string
	dirs      int // directories that could not be listed
}

func (s *searchSkips) add(k searchSkip, name string) {
	s.n[k]++
	if k == skipSize && name != "" && len(s.sizeNames) < searchPerFileCap {
		s.sizeNames = append(s.sizeNames, name)
	}
}

// summary is the closing line, or "" when every file was searched.
func (s *searchSkips) summary() string {
	var parts []string
	if n := s.n[skipSize]; n > 0 {
		names := strings.Join(s.sizeNames, ", ")
		if n > len(s.sizeNames) {
			names += fmt.Sprintf(" and %d more", n-len(s.sizeNames))
		}
		parts = append(parts, fmt.Sprintf("%d over %d MB (%s)", n, searchFileCap>>20, names))
	}
	for _, k := range []struct {
		kind       searchSkip
		one, other string
	}{{skipBinary, "binary", "binary"}, {skipImage, "image", "images"}, {skipUnreadable, "unreadable", "unreadable"}} {
		if n := s.n[k.kind]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, plural(n, k.one, k.other)))
		}
	}
	line := ""
	if len(parts) > 0 {
		line = "not searched: " + strings.Join(parts, ", ")
	}
	if s.dirs > 0 {
		d := fmt.Sprintf("%d director%s could not be listed", s.dirs, plural(s.dirs, "y", "ies"))
		if line == "" {
			line = d
		} else {
			line += "; " + d
		}
	}
	if line == "" {
		return ""
	}
	return "[" + line + "]"
}
