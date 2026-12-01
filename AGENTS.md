# AGENTS.md — gem-agent

Interactive CLI agent runtime backed by Vertex AI Gemini. Independent
runtime, drop-in compatible with a project's AGENTS.md/CLAUDE.md/.mcp.json
(ADR-0061 retired the original Claude Code-backup charter). macOS-only.
Released (Homebrew tap + notarized zip; `git tag` is the current version —
no number is written here, because a number written here goes stale):
agent loop, MCP client, drop-in instruction files, one-shot mode, nonce
isolation, backoff, inline TUI, auto-approve, session resume, context
compaction, agent memory, skills, agentic file search, terminal
diagrams — all verified live. The former monthly drill survives as an
on-demand [health check](docs/en/reference/drill.md).

- **Module:** `github.com/nlink-jp/gem-agent`
- **Series:** cli-series (promoted 2026-09-01, ADR-0061 — the drill-based
  bar in `docs/en/reference/promotion.md` was superseded by operator
  decision; that document is now a closed record). The cli-series
  stability contract applies: breaking changes go through the org's
  breaking-change process.
- **Spec:** `docs/en/gem-agent-rfp.md` / `docs/ja/gem-agent-rfp.ja.md` (canonical)
- **Docs entry point:** `docs/en/INDEX.md` / `docs/ja/INDEX.ja.md` — the
  user manual (`manual.md` / `manual.ja.md`, the one document written for
  operators) and three maintainer tiers (reference / adr / history). Add a doc to the INDEX, not to a
  parallel list in this file or the README.

## The sibling runtime

lagent (`nlink-jp/lagent`, cli-series) is a separate product line
built from this runtime's design. Its ADR-0001 records gem-agent as the
porting source — not an upstream it tracks — and its ADR-0002 lists the
features here that it deliberately does not reproduce.

**A defect or a design change in a mechanism both runtimes have is
fixed in both, in the same piece of work.** That is the default, not a
follow-up: finish the sibling before calling the work done. The file
almost always has the same name there.

The mechanisms that are shared today: `internal/sandbox` (the lanes,
the scratch / persistent-file / credential lists, the file-read
profile and its child), `internal/risk`, `internal/tools` (path
confinement through `os.Root`, the walks, the caged reads),
`internal/bounded`, `internal/inert` and the TUI ingress that calls it
(`internal/tui/inert.go`, `cmd/inertstreams.go` — ADR-0093, lagent
ADR-0024), `internal/hooks`, `internal/mcp`,
`internal/trustpin`, `internal/archtest`, the approval ladder in
`internal/agent` and `internal/approve`, and — added 2026-09-17, after a
verification pass found ADR-0089/ADR-0020 arguing it while both these lists
denied it — the **scrollback accounting in `internal/tui`**: `emit`,
`wrapForScrollback`, `physicalRows` and the bottom-hold pad. `diff` returns
nothing on `wrapForScrollback` and `physicalRows`; `emit` differs only in
ADR-number prefixes, and the pad expression is byte-identical inside a
`View()` that is not (gem-agent's carries a settings-panel frame cap).
A first version of this sentence said "nothing on the first three", which
the next verification pass refuted with one `diff` — the remedy for a false
claim being a false claim is why the citation test in `internal/archtest`
now exists.

The resize sweep is shared too (ADR-0094, lagent ADR-0026): `sweep.go`,
`shortrows.go` and the narrow-while-resizing tick. lagent deliberately does
not carry the writer's measurement surface — the trace, the arm record,
`Inject`, `DrawnCells` — because only `tools/resizeprobe` reads it and lagent
has no probes (`Inject` has since gained a session caller in gem-agent, the
waiting-dialog notice of ADR-0104, which lagent does not adopt); the rest differs only in comments, ADR numbers and the
provenance header (`diff`, 2026-09-29).

**This is not a rule to port features.** A feature this runtime gains
does not propagate to lagent by default; lagent's ADR-0002 decides
that, and lagent does not track this repository's later changes. What
the rule covers is the mechanisms both already have.

**Why it is written down.** Measured, 2026-09-13: the credential-read
redesign landed in both runtimes, and two defects in it — a search walk
with no credential judgment where the sandbox child could not be
installed, and an environment rule that missed four spawn sites — were
identical in both, so every fix had to be made twice anyway. Worse, the
tool descriptions there still promised the model that credential files
were being withheld from listings, a release after that behaviour was
withdrawn: the change went into one runtime
and not the other, and a model was told something false for a whole
release. A shared mechanism that is fixed in one place is not fixed.

If you deliberately change only one runtime, say so in the commit
message and in the ADR, with the reason. A divergence nobody wrote down
reads as an oversight to the next person, and gets "fixed" wrongly.

## Build / test

| Task | Command |
|------|---------|
| Build | `make build` → `dist/gem-agent` (never `go build` directly) |
| Test | `make test` (or `go test ./...`) |
| Lint | `make lint` (golangci-lint with the `gofmt` formatter, config in `.golangci.yml`) |
| Vet + lint + test + docs mirror + release gate + build | `make check` |
| Docs mirror only | `make docs-check` |
| Release gate's own test | `make gate-check` — runs `verify-release` against synthetic bad zips |
| Release binaries | `make build-all` (darwin/arm64 only — signed and notarised by `make package`) |
| Known vulnerabilities this build can reach | `make vuln` (govulncheck; `make package` runs it first, `make check` does not) |
| Release archive | `make package` → `dist/gem-agent-vX.Y.Z-darwin-arm64.zip` |
| Release gate | `make verify-release` — refuses a zip with no notarisation marker, one rebuilt after its marker, one that does not unpack, or one whose binary does not run or reports another tag's version. Run it from the repo, then `gh` from here |
| Operator text, collected | `make labels` → `dist/labels.md` (UI catalog ja/en, cmd notes/errors/help, `--help` pages) |
| Inline-image row accounting | `make rowprobe` — draws payloads with declared heights and reports the rows each costs (ADR-0089). Needs a terminal that draws; one that does not reports INCONCLUSIVE, not a verdict |
| Bottom pin under image lines | `make pinprobe` — runs the experiment under tmux and prints the table it measured (ADR-0089): real model, real emit path, every case against its control, regime arranged from the terminal's height and reported per row |
| Resize: screen and scrollback | `make resizeprobe ARM=erase\|none` — runs the product's shrink (`erase`) or a model given no sweep writer (`none`) in THIS terminal (a spare tab: it clears the scrollback) and asks the operator to narrow, then widen, the window; real model, real emit path, `/show` pictures where the terminal draws. `pbpaste \| go run ./tools/resizeprobe -analyze` counts a copy of the tab's text (stale frames, black space, missing history); pictures are read by eye. `-steps fit,150` resizes the window itself (CSI 8 t; a terminal that ignores it — tmux does, measured — is noted and the run falls back to a drag). `-auto kitty\|iterm2` runs one arm in a NEW window of that terminal with nobody at the keyboard — exact widths (`-shrink fit,106`, `-pace 30ms` for a drag), screenshots at fixed moments, the whole text read back and analyzed, `-drag 1500ms` narrows with a synthesized mouse drag instead (drag.swift; refuses unless the window is topmost at the drag point; needs Accessibility), a trace of every flush and of the kernel's window size goes to `trace.txt`, results under `dist/resizeprobe/`; kitty through its remote control enabled for that instance only, iTerm2 through AppleScript (the first run asks macOS for Automation; screencapture needs Screen Recording). `-app gem-agent\|lagent -bin PATH` runs the BUILT BINARY that way instead — isolated config, `!` lines and `/show` typed through the terminal, the binary stopped before its window closes. `-drive` runs every arm under tmux — text only, a control |
| Escapes in outside text | `make escprobe` — delivers hostile sequences, and character references a renderer decodes into them, on five of the channels text reaches the TUI by (reply live and flushed, thought, tool event, approval dialog) under a private tmux server and reports what the terminal did: title, clipboard buffer, cursor, screen (ADR-0093). tmux parses the image protocols without drawing them |

Version is injected via `-X main.version` from `git describe` — never edit the
`version` var default.

Before a release, three passes run in this order, each by a reader who
did not write the change: (1) `make check`; (2) an independent review of
the release diff, findings triaged by the contributor (CONVENTIONS
§Verify with an independent pass); (3) **the label read-through** —
`make labels`, then `dist/labels.md` read end to end as the operator
reads it: every line is a session fact plus the next command, no design
reference, no reason clause, ja and en say the same thing, sample values
render sensibly. Text scattered over forty files cannot be read that way
in a diff; four releases shipped explanatory banners because nobody had
the whole in one place.

## Structure

```
config.example.toml  shipped config template (pinned by a loader test)
gem-agent.example.project.toml  shipped <project>/.gem-agent.toml template
mcp.example.json     shipped MCP server template (pinned by a loader test)
main.go            entry point (package main, calls cmd.Execute(version))
cmd/               cobra root command, wiring, system prompt; runREPL (root.go) is
                   the prologue, the ten startup phases and the front-end choice (ADR-0124)
cmd/startup.go     the startup phases in order, each taking what earlier phases returned
cmd/live.go        liveSession: the state holders and the post-startup mutators (clear,
                   the reloads, the hooks, turn, slash); its methods run between turns only
cmd/surface.go     where operator-facing output goes: the TUI program while it runs, else stderr
cmd/frontends.go   runOneShot, buildBanner, runTUI, runPlain
cmd/cleanups.go    the teardown stack: pushed as startup sets things up, run last-first once
cmd/modelclient.go modelClient + newModelClient, the seam the characterization tests replace
internal/config/   strict-decode TOML + env/flag precedence
internal/llm/      Backend interface + Vertex AI impl (thought signatures, backoff)
internal/agent/    tool-calling loop, approval dispatch, nonce wrapping, history,
                   compaction (compact.go, ADR-0006)
internal/tools/    built-in tools, path confinement, lane-aware exec injection, Register
internal/inert/    the one predicate that makes outside text inert for a terminal
                   (ADR-0093): control characters out, nothing else; Styled holds a
                   renderer's output to SGR (goldmark decodes &#27; into ESC).
                   Importers are pinned by import path to internal/tui/inert.go
                   (every message string by reflection at the top of Update, every
                   Options callback, the renderer factory) and cmd/inertstreams.go
                   (plain REPL / -p and every subcommand's streams via the root's
                   PersistentPreRun, terminal only)
internal/bounded/  the one place a read, listing or process output is capped —
                   every primitive returns the `more` fact (ADR-0073 §4)
internal/archtest/ AST tests pinning confined opens, bounded reads and the
                   single decision point (ADR-0073 §4)
internal/mcp/      .mcp.json parsing + stdio MCP client over nlink-jp/mcp (both eras; kill-and-respawn)
internal/mcpfilter/ the one predicate behind `[mcp] exclude` (ADR-0077): is this
                   server, or this function of it, part of the session? Pure — the two
                   call sites are the connect loop (cmd/mcp.go) and the executor
internal/ignore/   ignore-aware enumeration (ADR-0052): builtin dir list + full
                   gitignore matcher (in-repo, git check-ignore cross-checked)
internal/risk/     rule tier of the auto-approve ladder (pure, no model); exact
                   for file-tool paths (persistent files OperatorOnly, ADR-0072;
                   credential paths OperatorOnly for the read tools, ADR-0085),
                   a Block floor only for shell text — the lane decides the rest
                   (ADR-0073); the shared lists come from internal/sandbox
internal/policy/   per-tool approval policy (ADR-0008), pure resolver; also the
                   ADR-0045 per-command vocabulary, parsed for file compatibility
                   but not applied since ADR-0049
internal/riskbook/ the risk rulebook (ADR-0050): layered operator guidance the
                   risk reviewer reads — aggregation, storage, compose
internal/skills/   Claude Code skill discovery/loading (ADR-0010)
internal/memory/   agent memory across sessions (ADR-0020): two scopes, budgeted injection
internal/docext/   stdlib-only Office XML text extraction (ADR-0026): docx/xlsx/pptx
internal/mediastore/ GCS media uploads (ADR-0027): content-addressed, quota project pinned
internal/uitext/   ja/en UI string catalogs (ADR-0029): completeness enforced by test —
                   new operator-facing strings go in BOTH catalogs or make check fails
internal/banner/   the lines printed before the operator has typed (ADR-0078): a line
                   earns a place only if nothing else will say it. Facts is the whole
                   of what the banner may know — a feature wanting a line adds a field
                   and answers why nothing else says it — and Sample() is what
                   `make labels` renders, so the first screen is readable in one place
internal/statedir/ shared per-project state convention (ADR-0022): root+env override, escape, .project marker
internal/pathid/   Same/Within/Rel: every path comparison, Unicode-normalised (NFC), case not folded, no disk access (ADR-0101)
internal/workdir/  per-session work directory (ADR-0058): layout under the state root,
                   sweep report, empty-dir removal; GEMAGENT_WORK_DIR is exported at startup.
                   List/Remove back the workdirs cleanup command (ADR-0059) —
                   confirmation-gated, never a live session's directory
cmd/workdirs.go    `workdirs` list + `clean` (ADR-0059): the remedy the startup note points at
cmd/addeddirs.go   --add-dir / --read-dir / [directories] judged by RefuseRoot at startup (ADR-0099)
cmd/addedwatch.go  write roots' persistent files: snapshot at start, reported at /clear and exit (ADR-0099 §10)
cmd/grant.go       the one mid-session grant path: /add-dir, /read-dir, /dirs and request_directory (ADR-0099 §4, §11, §12)
internal/telemetry/ opt-in audit events (ADR-0035): metadata only, Cloud Logging or OTLP, Sub(label) for child agents
cmd/filechild.go   the sandboxed child the covered reads run in (ADR-0086):
                   the hidden `__file-read` subcommand, the spawn, the startup probe;
                   also write_file's copy source (tools.CopySourceOp, ADR-0105 §2):
                   raw bytes up to 32 MiB, refused above, never a marked cut
cmd/mcpresult.go   the MCP intake: every text block saved under its full sha256
                   (ADR-0105 §1), spill previews (ADR-0096 §1); what it saved is
                   reported as tools.Saved, recorded through the context
                   (tools.RecordSaved) and kept as Message.Saved — the note the
                   model reads is the executor's, outside the nonce tag
tools/evidenceprobe/ the probe behind ADR-0105: a bigquery-mcp-shaped stub over
                   sqlite3 × the real binary in -p; pre-registration in main.go;
                   a run's validity comes from how the transcript says the turn
                   ended (turnEnd), never from stderr text
cmd/settings.go    /settings panel content + edits (ADR-0009)
internal/mention/  @-reference parsing, project-confined resolution, completion
internal/instructions/ AGENTS.md / AGENT.md / CLAUDE.md / GEMINI.md discovery
                   (ancestor walk, stops at $HOME)
internal/trustpin/ content pins for the agent-facing files and the persistent-file
                   snapshot (ADR-0074); cmd/pins.go applies them to the grant
internal/sandbox/  SBPL profile generation per lane (read/write/operator), the
                   shared scratch / persistent-file / credential lists,
                   sandbox-exec wrapping (ADR-0001, ADR-0073); roots.go is
                   the added-directory rule (RefuseRoot) and the per-root
                   probes (VerifyAddedRoots, ADR-0099)
internal/approve/  MITL gate (y/n/N/a + session allowlist; N = deny with
                   a typed reason, ADR-0060)
internal/hooks/    operator hooks on Claude Code's measured contracts: the
                   pre-tool floor (ADR-0044) and the session-start /
                   prompt-submit context events (ADR-0069, data lane)
internal/session/  JSONL transcript: logger + resume loader (ADR-0005); GEMAGENT_SESSION_ID
                   is exported at startup beside GEMAGENT_WORK_DIR (ADR-0069 addendum 2)
internal/repl/     paste-safe input reader (plain REPL, non-TTY fallback)
internal/tui/      Bubble Tea inline TUI (ADR-0002): model, approval gate;
                   sweep.go holds SweepWriter, the shrink's erase of the
                   frame's rows, and the narrow-while-resizing tick (ADR-0094);
                   shortrows.go ends every frame row at its last visible
                   cell (a padded row wraps when a repaint lands mid-resize)
internal/diagram/  mermaid fences in a reply (ADR-0063/0092/0095): fence scanner;
                   pictures via mermaid-render where images draw (picture.go),
                   box art via mermaid-render's RenderText elsewhere
internal/termimg/  inline images in a DECLARED box (ADR-0089): capability
                   detection before Bubble Tea owns stdin, iTerm2/kitty
                   payloads carrying the box, Fit clamping the width. The
                   row counter is told the box, never asked to measure —
                   an image payload is zero cells wide to every surface
                   the TUI has. What reaches the screen is authored: the
                   model's show_image, or the operator's /show (ADR-0091,
                   which withdrew the MCP intake as the source)
scripts/           codesign-darwin.sh / notarize-darwin.sh (org templates, verbatim),
                   docs-mirror-check.sh, verify-release-selftest.sh (make check)
docs/en/, docs/ja/ INDEX + manual + reference/ + adr/ (en: no suffix; ja: .ja.md)
```

## Docs routing (change kind → documents)

"Update the docs in the same commit" names no document, so the ones
nearest the feature get updated and the ones describing the whole do
not — architecture.md missed five packages across three ADRs that way,
and configuration.md missed a subcommand. Route by the kind of change;
the rows marked *checked* fail `make check` when missed.

| Change | Update (en and ja) |
|---|---|
| a new or removed `internal/` package | architecture.md package map **and** this file's Structure (*checked*, both) |
| a new `agent.Options` callback or capability | architecture.md "the agent core knows nothing about the UI" (*checked*) |
| a new subcommand | configuration.md command table (*checked*), README usage block |
| a new flag or config key | configuration.md, config.example.toml, README where user-facing |
| approval, trust, sandbox or lane behaviour | approval.md; architecture.md §Approval; the RFP's gating table and §Security design; tools.md `shell_exec` when a lane's reach changes |
| a new transcript record or state-directory file | sessions.md (records and layout); an *Amended by* note under ADR-0022 for a state file |
| `/clear`, reload or startup-order behaviour | integration.md (reloads), sessions.md §Session ids, architecture.md §Configuration |
| `!`, slash commands, keys, dialogs | interface.md |
| anything an earlier ADR states differently | an *Amended by* line under that ADR's table (see ADR-0001/0004/0022/0023) |
| anything an operator sees or does — a flag, key, default, limit, command, key binding, dialog, notice, file location | manual.md: the chapter that explains it **and** the appendix table that lists it (A flags, B slash commands, C tools, D files, E environment variables, F troubleshooting) |
| every behaviour change | CHANGELOG, README.md/README.ja.md, this file's Structure and Gotchas when non-obvious |

A `fix:` that changes structure (a new package, a single decision point,
a new hook) is an architecture change and takes the same rows as a
`feat:` — the ADR-0072 review rounds updated the ADR and this file only.

## Gotchas

- **The session is assembled from parts; keep it so** (ADR-0124). A
  startup step goes into the phase it belongs to in `cmd/startup.go`,
  never back into `runREPL`; a phase that needs another's result takes
  it as an argument. State that `/clear` or a reload replaces lives on
  a holder in `cmd/live.go`, read through it, and what changes it after
  startup is a `liveSession` method. Output to the operator goes
  through `surface`, teardown through `cleanups.push`. **Tool
  registration order is the order of the declarations the model
  receives** — moving a registration changes the request.
- **The characterization tests judge what a session does**
  (`cmd/characterize_test.go`, ADR-0124 §2.6): the whole start run as a
  child process against a scripted model, compared byte for byte with
  `cmd/testdata/characterize/` — stdout, stderr, transcripts, the
  system prompt and tool declarations the model received, the exit
  sequence. A refactor never runs `-update`; a change that is meant to
  alter a session records the new reference in its own commit, from
  code known to be right. Tests that pin wiring by reading source read
  `cmdSources` or `sessionWiringFiles` (`cmd/sources_test.go`), not one
  file — a check of a file the code left passes on nothing.
- **`search_files` is judged by its own references**
  (`internal/tools/searchjudge_test.go`, ADR-0125): its output over
  generated trees equals `internal/tools/testdata/searchjudge/` byte for
  byte, at one worker and at eight. Everything that reaches the output
  is applied by the calling goroutine in walk order
  (`internal/tools/searchwalk.go`): a new count travels in the stream
  as an item, never kept by the walk or a worker, or a capped or
  cancelled result counts what one reader would not. `-update` only
  when the output is meant to change.
- **A project skill is compared when the list is built, not when it is
  used** (ADR-0123 §2, superseding ADR-0119). The list is built at
  startup, `/clear` and `/skills reload`, and that is where a changed
  skill is left out and named, as an instruction file is. A skill
  changed mid-session (a `git pull`) reaches the model until then: its
  author already writes the project's code, and the commands the text
  leads to still go through the lanes and the approval. A compare at
  use, its trust question, a disable state, `tools.NeedsOperator`, a
  dialog heading and walk bounds past the 2,000-file cap were built for
  it and taken out — do not build them again without the four answers
  of ADR-0123 §1. The digest is the v0.103.1 path walk
  (`trustpin.Compute`), with the file cap met only by a file about to be
  added (`TestTheFileCapCountsFilesOnly`): v0.103.1 met it at the next
  entry of any kind and cut a skill of exactly 2,000 files.
- **Opens are the standard library's** (ADR-0123 §4, superseding
  ADR-0120). A FIFO where the runtime opens a name makes it wait until
  the operator interrupts; git carries no FIFO, so it takes an approved
  command or a process outside the lanes. The file tools' own
  non-waiting open (ADR-0072 §4.8) is a different matter and stays.
- **The lanes' anchors are the first answer their names gave**
  (ADR-0122 §2; `sandbox.ResolveKept`, `internal/sandbox/kept.go`) — the
  lanes are built again at `/clear` and at each grant, and a command in
  the write lane can replace its work directory, or a project with no
  protected name in it, by a link: resolved again, the name anchored
  the write lane on the link's target (measured). `buildLanes` and
  `ScratchDirs` resolve with `ResolveKept`, not `ResolveWriteDir`. That
  is the whole of it, on purpose: a first form compared the name at
  every rebuild, put every command before the operator when it
  differed and checked again before an MCP result was saved, and was
  cut before release. What it leaves open is listed in ADR-0122 as
  accepted; ADR-0122 §1 says what the sandbox is held against, and a
  finding is weighed by how it can start before anything is built.
- **The sandbox checks are not defended against a process that races
  them** (ADR-0123 §5, superseding ADR-0121). The probes are made under
  random names with `O_EXCL` (ADR-0073 R1), the control is the same
  command outside the sandbox, and they are removed by path. A process
  that replaces a probe while a check runs needs a racing program
  (ADR-0122 §1): a probe directory held open, a control written
  through a kept descriptor, a time bound with process groups and an
  archtest for them were built for it and taken out. Do not build them
  again for a finding of that kind.
- **A pin is compared with the policy file as it is at that moment,
  never with the copy read at startup** (`recordedPolicy`, cmd/pins.go;
  ADR-0074's amendment). The session's copy follows the file only when
  this process writes it, so `/clear`, the reloads, the note after a
  `!` command and the check before an approved write all answered
  "changed" for a file the operator had re-trusted with `gem-agent trust
  --accept` in another terminal — the very thing the notice tells them
  to run. It is the read side of what `MutatePolicyFile` closed for
  writes. The read does not replace the session's copy (other
  goroutines read it). A file that is gone or does not parse leaves
  the session's copy as the record; a file that was read is the record,
  pins or none — the policy file is out of every lane's reach, and the
  session does not keep pins against it (ADR-0123 §6; a fallback that
  did, and `adoptPolicy` that carried it through writes, were taken
  out). A write into a name the session left out is never re-pinned;
  `repinnable` answers false for it so the write says so, even when the
  record matches the file again. `TestNoPinIsComparedWithTheStartupCopy` keeps a new
  reader from going back to `policyFile.PinsFor`. lagent has the same
  fix.
- **A record a server can write is not a record.** ADR-0105's first
  draft put the "saved: path, sha256" line into the result text; an
  independent review pointed out that a server can print the same line,
  and the transcript could not tell the two apart. Provenance goes in a
  field the executor sets (`Message.Saved`, like `Denial` and
  `RuntimeNote`) and reaches the model outside the nonce tag. Any new
  runtime fact about a tool result follows the same route.

- **`credentialRetry` is for the covered reads only.** It re-runs a
  call in process after the operator approves a kernel-refused read.
  A tool that reads AND writes (write_file `from`) must never reach it:
  the approval looks like a read and lands as a credential copied under
  an ordinary name. The gate is `risk.CredentialReadTool(tc.Name)` —
  not the child's tool list, which leaves out `summarize_file` — and the
  copy source maps the kernel's refusal to its own error as well.

- **A tool with no path argument is invisible to the rule layer.**
  `risk.credentialRead` judges a `path` (or `file_info`'s `paths`), so
  `search_files` — which takes a pattern and walks — is `Safe` and never
  gates. ADR-0086 §5 nevertheless promised the matcher as the boundary
  when the file-read cage cannot be installed, and for the walk it was
  not: the degraded walk read `.env` and printed the matching lines. The
  walk now consults `sandbox.CredentialPath` itself in `readForSearch`.
  Before writing "layer X covers this when layer Y is absent", check
  that X can see the call at all.

- **Operator-facing text states the fact and the next command — never a
  design reference or a reason.** `(ADR-0074)` in a banner note, or a
  clause explaining why a rule exists, shipped four times; the reasons
  live in the ADR, the reference docs and comments. `internal/archtest`
  `TestNoDesignReferencesInOperatorText` fails on any string literal in
  the operator- or model-facing packages that cites `ADR-nnnn`; the
  wording rule beyond that is the knowledge base's "status output is
  not documentation" (session facts in output, explanations in docs).

- **macOS-only by design** — isolation is built on sandbox-exec (ADR-0001).
  Do not add linux/windows targets to the Makefile. A Linux version was
  measured and declined (ADR-0115): Landlock and namespaces protect a
  persistent file that exists, and neither refuses the creation of a new
  one by name, so a write-lane `shell_exec` could plant an `AGENTS.md` or
  `.mcp.json`. Do not put `internal/sandbox` behind an interface for a
  second mechanism either; the ADR names what would reopen this.
- **Gemini 3 thought signatures** — a function-call response's Parts
  carry an opaque `ThoughtSignature` that must be echoed back on the
  next request; dropping it fails the second tool-call round with 400
  INVALID_ARGUMENT. Text-only turns carry none on gemini-3.8-flash
  (measured, `internal/llm/textsig_live_test.go`); the parts path
  replays them if a model ever sends them (ADR-0072 §3).
- **`--version` must always answer** (pinned by `cmd/root_test.go`) — a future
  Homebrew formula's `brew test` runs it.
- **Drop-in compatibility is the point** — gem-agent reads the *target*
  project's AGENTS.md / CLAUDE.md / .mcp.json. Changes that require per-project
  setup in target repos defeat the tool's purpose.
- **Ignoring filters enumeration only** (ADR-0052) — `internal/ignore` is
  consulted by the `list_tree`/`search_files` walks (and `list_files`' marker),
  never by explicit-path tools; do not wire it into `resolvePath`. The builtin
  dir list is a layer a `.gitignore` negation cannot re-include; the escape
  hatch is the `include_ignored` argument. Every skip must stay reported.
- Config: `~/.config/gem-agent/config.toml`, org-standard schema
  (`[gcp]` project/location, `[model]` name), precedence
  flags > `GEMAGENT_*` > `GOOGLE_CLOUD_*` > file > defaults. Strict decode —
  unknown keys are errors.
- **The Gemini 3 family is served from `global` and the `us` / `eu`
  multi-regions only** (`eu` per the Vertex model page) — `location =
  "global"` (the default). Single regions such as `us-central1` 404
  them (verified live 2026-09-04 with
  gemini-3.8-flash and gemini-3.7-flash: `global` and `us` answer,
  `us-central1` 404s); Gemini 2.5 works regionally.
- **stdout is model text only** — banner, prompts, tool events, and approval
  prompts go to stderr. Keep it that way; Phase 2's one-shot mode depends on it.
- **`-p` reads a non-terminal stdin to EOF** (ADR-0055). A harness or
  scheduler that hands the child an idle inherited pipe makes it wait;
  after 2 s a stderr line says so (ADR-0067). When scripting `-p` with no
  data intended, launch with `< /dev/null`.
- **Startup must not touch the network before the first model call**
  (ADR-0068). Cloud Logging's `client.Logger` auto-detects the host's
  monitored resource by fetching from the GCE metadata server, and on
  a Mac that link-local fetch intermittently cost 4.5–7.2 s of silent
  startup (dial timeouts retried as transient while the kernel probed
  ARP). The gcp exporter passes `logging.CommonResource` — the
  `global` resource the detection would have fallen back to — and a
  test counts metadata-server hits (zero for our logger, one for the
  library's default path as the control). Keep client construction
  lazy: `logging.NewClient` and `genai.NewClient` dial on first use.
  If startup ever looks slow again, an env-gated per-step trace and a
  dozen runs is what caught this; the slow mode was 3 in 12.
- **REPL and approval gate share ONE bufio.Reader** (bufio.NewReader returns
  an existing *bufio.Reader unchanged). Wrapping os.Stdin twice strands
  buffered input — don't "simplify" this.
- **signal.NotifyContext's stop() cancels the context** — capture ctx.Err()
  before stop() or every backend error reads as a user interrupt (regression
  test in cmd/turn_test.go).
- **The MCP protocol is nlink-jp/mcp's, the process is ours** (ADR-0126,
  organization ADR-030 §6). `internal/mcp` handles neither `initialize` nor
  `server/discover`: it spawns, opens one module `Client` per start, kills on
  a timeout, and reaps an ended start at once (the watcher — the module only
  closes `Done`). The hand-written handshakes in `internal/mcp/*_test.go` are
  stand-ins for misbehaving peers, exempt from ADR-030 §6 by name; they answer
  `server/discover` with -32601, or the probe waits out its 5-second default
  and eats the tests' start budget.
- **MCP's `notifications/cancelled` is not sent** — the spec defines it
  (since 2024-11-05) but the receiver may ignore it and acknowledges
  nothing, so a timed-out or cancelled call is ended by kill-and-respawn
  alone (internal/mcp/client.go). Do not describe this as "MCP has no
  cancel": it has one that may be ignored.
- **Every `Tool.Run` consults its context** (ADR-0065). The agent's floor
  guarantees the RETURN of a cancelled call (abandoned 1 s after the cancel,
  result discarded, effect possibly still landing), never the STOP — a walk
  or read that ignores `ctx` keeps running in a leaked goroutine. Check
  `ctx.Err()` before every syscall-shaped step and return a labelled partial
  result. A tool that blocks on the operator's own input sets
  `WaitsOnOperator` so the floor leaves it alone (an abandoned stdin read is
  a second reader on the shared stdin). Keep `abandonGrace` longer than
  `tools.ShellWaitDelay` (pinned by a test).
- **A new config key means updating `config.example.toml`** — strict
  decode makes a stale template a hard startup error for users, so the
  loader tests parse the shipped templates and compare their values
  against the built-in defaults. Same for `mcp.example.json`.
- **Modifier+Enter is not a key you can rely on** — Shift+Enter always,
  and Option+Enter unless the terminal sends Meta, arrive as a plain CR
  that is byte-identical to submit. Any "insert newline" affordance must
  have a route that is a distinct key (Ctrl+J) or pure text (trailing
  backslash). Bubble Tea v1 does not decode the kitty/CSI-u protocols
  that would disambiguate them.
- **Every interactive answer needs an IME-free route** — with a Japanese
  IME on, letter keys are swallowed by composition; arrows, Tab, Enter,
  and Esc are not. Any new prompt must be answerable without typing
  letters (the approval dialog's selection model), and the selection must
  be marked with a glyph, not color alone.
- **Auto-approve fails closed, and Block is a floor** (ADR-0004) — when
  changing the ladder, keep: Block never consults the model, model errors
  and malformed verdicts escalate, and confidence alone never approves.
  New dangerous patterns go in `internal/risk`, with a corpus test.
- **The rulebook biases, never bypasses** (ADR-0050) — riskbook text
  reaches only the model tier: keep Block, hooks, the memory-write
  exclusion, and the confidence bar out of its reach, and keep the
  learn route's mandatory full-text review (the enumeration carries
  model-authored command lines; the review is the boundary that makes
  adopted text operator-authored). Never read a rulebook from the
  repository — the proposer's channel must not write the judge's
  guidance.
- **/learn is withdrawn — do not rebuild it casually** (ADR-0049).
  Field-tested twice, failed twice in opposite directions; the
  operator judged the result dangerous. Per-item confirmation with
  full disclosure was NOT a durable boundary for loosening. What
  remains on purpose: `Approve` returns `(approved, fromAllowlist,
  denyReason)` (one `a` stands in for many calls and must not count as
  many decisions; denyReason is ADR-0060's typed denial reason), the
  `gate_decision`/`auto_decision` records with key and
  source, and the per-command policy vocabulary — parsed for file
  compatibility, fed as nil into Build, never applied. Any successor
  starts from ADR-0049's open questions, not from re-enabling this.
- **The write_file shrink guard is a safety floor, not a knob**
  (ADR-0051) — overwriting an existing file ≥2KB with content under
  70% of its size fails without `allow_shrink: true`. Tests and
  fixtures that legitimately shrink such files must declare it; the
  thresholds are constants on purpose (revisit needs an ADR, not a
  config key). The companion `Annotate` hook on `tools.Tool` is
  display-only — it feeds the event detail via `Describe` and the
  approval detail via `approvalDetail`, and must
  never mutate anything or gate anything.
- **skillsList/mcpSummary/mcpClients are LIVE variables** (ADR-0039) —
  /skills reload and /mcp reload reassign them mid-session, and every
  consumer reads them through a closure over the variable. Never bake
  the value into a constructor (that bug shipped twice pre-reload:
  slashCompletions and load_skill took the slice by value) — take a
  getter. After a registry change call ag.RefreshTools(); after a
  skills change rebuild the prompt via ag.SetSystem().
- **The agentic_file_search child loop writes no transcript** (ADR-0037) —
  replaying child records into a resumed session would corrupt it; only the
  report enters the main history. The child shares the main backend (so the
  ADR-0033 heartbeat keeps ticking during delegation) and its tool subset
  comes from `Registry.Subset`, which errors loudly on unknown names — the
  allowlist in `cmd/agentsearch.go` must stay read-only, and the tool must
  never appear in its own subset (recursion).
- **nlk/guard tags are per-LLM-call** — history stores raw tool results and
  the agent wraps them at send time; storing wrapped results would freeze
  the tag and break the guard contract.
- **.mcp.json is a foreign format** — unknown keys are tolerated there
  (Claude Code owns it); strict decode applies to our own config.toml only.
- **TUI is inline, never alt-screen** (ADR-0002) — completed content goes
  through tea.Println into native scrollback; only the live region is
  managed. Switching to alt-screen would break scrollback/copy.
- **Two Println commands need tea.Sequence, never tea.Batch** — Batch
  runs commands concurrently, so their output lands in arbitrary order
  (measured: a `⚠` note printed 32 bytes *before* the `📎` line it was
  meant to follow). **Unit tests cannot catch this**: the test printer
  records at command-construction time, so it always sees the intended
  order. Only a pty run reveals it — check byte offsets, not eyeballs.
- **Rendering happens once per segment** — the live region shows raw
  streamed text; glamour renders at flush time (tool-call boundary or
  turn end). Rendering the live region per frame would duplicate work
  and flicker.
- **TUI E2E runs through a pty, and the pty needs an explicit size** —
  `set stty_init "rows 40 columns 120"` before `spawn`. Without it the
  terminal can report 0×0, the input box renders nothing, and every
  typing assertion fails in a way that looks like an app bug. (The app
  now floors the size, but the harness should still be honest.) Piped
  stdin exercises the plain-REPL fallback, not the TUI.
- **No managed view may be taller than the terminal, either** — the same
  failure on the other axis. A view of `height` lines or more scrolls the
  screen, and the inline renderer's line accounting drifts by exactly the
  overflow: closing the settings panel left the input block one row up.
  The bottom-pinning math reserves one line, so the invariant is
  `view lines <= height-1`, and `TestSettingsViewNeverExceedsTheTerminal`
  pins it across sizes and cursor positions. Budget a scrolling list
  against the *real* chrome (headers, "… more" markers, the footer, the
  trailing newline) — a guessed margin was 2-3 lines short — and count a
  window's cost exactly: the first rendered row always prints its section
  heading even when it shares one with the row above.
- **No managed-view line may reach the terminal width** — a soft-wrapped
  line desyncs the inline renderer's height math and stale frames stack
  up (the resize staircase). View() clips every line to width-1; a
  genuine shrink erases only the rows the drawn frame gained, through
  `tui.SweepWriter` (ADR-0094) — never the screen, which lost every picture
  on it. View() also ends every row at its text (`shortRows`: a padded row
  wraps when a repaint lands mid-resize) and draws the frame narrow until
  width-changing reports stop (the terminal runs ahead of what it reports).
  A probe that reads the writer's `Trace()`/`Arms()` must call
  `EnableTrace()` first — a session's writer keeps nothing. Keep all
  of it when touching View(), keep `View()` calling `sweep.note` — K is
  measured on the frame the renderer actually drew — and keep the program
  built with `tea.WithOutput(sweep)`.
- **One width model: go-runewidth is pinned to Ambiguous=narrow in the TUI**
  (v0.37.1) — under a CJK locale it flips box-drawing/arrows/"…" to two
  cells while x/ansi, uniseg, and the terminal say one, and glamour's
  code-block padding (go-runewidth) then varies per line; the pin lives in
  `internal/tui` (`pinWidthModel`, honours an explicit RUNEWIDTH_EASTASIAN).
  Any new dependency that measures width must agree with x/ansi — test it
  with `runewidth.DefaultCondition.EastAsianWidth = true` first.
- **A pipe without `-p` is the operator's own input, by design** (ADR-0055
  §3, ADR-0110): `!` and slash commands in it run. It is not a privilege
  boundary, so do not gate it; data goes through `-p`.
- **`make check` compares identifiers across en/ja pairs, not just filenames**
  — `scripts/docs-mirror-check.sh` fails when a tool name, config key, flag
  or slash command is backticked in one language only, and it covers the root
  READMEs (which is where the drift it was written for actually happened).
  If a check fires on prose rather than an identifier, drop the backticks
  rather than weakening the rule.
- **Pre-tool hooks are a floor, and their contract is measured, not
  documented** (ADR-0044) — `internal/hooks` denies on Claude Code's real
  contracts (stdout `permissionDecision` JSON with exit 0 — what the org
  guard actually emits — and exit 2 + stderr), fails open with a notice on
  everything else — exit 0 with non-JSON stdout included: that was the
  one silent path (risk review R06), and a debug line printed before the
  verdict JSON is exactly it — and runs before the approval ladder in
  every mode. The silent outcomes are the normal pass (exit 0, empty
  stdout), a JSON verdict that does not deny, and stderr-only output. The
  payload carries gem-agent's real tool name; only the matcher speaks both
  vocabularies. Never add an "allow" bypass: hooks tighten, the ladder
  decides.
- **Server text on a line the runtime labels goes through
  `tools.OneLine`** (ADR-0046 amendment, lagent #3) — the risk reviewer's
  payload, the `mcp_load` list, and `find_tools`' list, note and librarian
  catalogue (its parameter names too, #8; with the withheld reasons `/mcp`
  shows) are lines the runtime writes, and an MCP tool description with a
  newline wrote lines of its own there (a forged `operator instruction
  (this turn):` on the baseline round). The librarian reads server text, so its answer is folded too.
  Fold before `firstSentence` or a clip; the nonce wrap does not stop it,
  since the forged line is inside the wrap like the real ones.
  The model's own text is held to the same rule where it rides such a
  line: the activity trace (`turnCalls`, the progress reviewer's evidence)
  and the loop's detail are folded where they are recorded, and the
  reviewer's reason before it joins the operator's question. The operator's
  call reports fold at their own entrance: `surface.toolCall` and
  `autoApproved`, `denyGate`, and `decideAuto` for every auto reason (the
  approval prompt's reason line). Only the approval dialog shows a call as
  written.
- **Context hooks inject DATA, never instructions or typed input**
  (ADR-0069) — `session_start` (startup / resume / `/clear`) and
  `user_prompt_submit` output rides the next turn as a `hook`
  attachment through `Agent.AttachData` / `pendingAtts`, the ADR-0055
  lane: nonce-wrapped, announced as quoted data, capped at 8000 runes.
  Never merge it into the system prompt (the cached prefix, ADR-0018)
  or into `turnInput` (the risk reviewer's trusted channel) —
  `prompthook_test.go` pins the boundary. A prompt hook's block returns
  `ErrPromptBlocked` before anything is recorded; a session start
  cannot block. The stdin field for the typed text is `prompt` — the
  Claude Code docs say `user_input`, the measured payload does not. The
  `PreToolUse` payload also carries `session_id` / `transcript_path`
  (v0.65.1) — keep them: they are part of the hook payload contract
  (ADR-0069 addendum), and a hook that holds per-session state needs them
  to tie a call to its session. Their first consumer, agent-board, is
  archived.
- **Session ids are UUID v4 and `/clear` is a new session** (ADR-0071).
  `session.ValidID` accepts the legacy timestamp form too; never drop it
  (old transcripts must resume). `/clear` goes through `liveSession.clear`
  in `cmd/live.go`: the new transcript is opened FIRST (a failure leaves
  the session it found — cleared in place, told), then `session_end`,
  `Agent.Restart(newLog)` (no clear record), the old logger closed,
  `curLog` / `workDir` / `hookSession` reassigned (the cleanup stack
  reads them through the holders), env re-exported, `rotateWorkDir`, then
  `sink.Restart` (telemetry re-resourced with the new id in place —
  every holder of the `*Sink`, `Sub` sinks included, follows), the MCP
  servers reconnected through `reconnectMCP` (a server started with
  `${GEMAGENT_SESSION_ID}` in its args must come back with the new id;
  measured: the board's child kept the old one), `session.start`, and
  `session_start` with source `clear` (ADR-0071 addendum).
- **The work directory has a list of consumers, and `/clear` walks it**
  (ADR-0072 §2.1) — `rotateWorkDir` in `cmd/root.go`: the registry's
  second root (`UseWorkDir("")` removes it), the sandbox profile
  through `liveExec` (the registry calls the shell strategy through
  it; never hand `tools.New` a bare `buildExecFn` result again), the
  MCP intake (reads `registry.WorkDir` per call), and the system
  prompt. `TestRotateWorkDirMovesEveryConsumer` runs the real sandbox
  against both directories. The side-call tools log through `liveLog`,
  which reads the `sessionLog` variable — a constructor that takes the
  logger by value writes to the closed file after `/clear`.
- **Never `Program.Send` from a slash handler** (ADR-0072 §2.2) — it
  runs inside the TUI's `Update`, Bubble Tea's message channel is
  unbuffered and `Update` is its only consumer, so the call never
  returns. `surface.hookNotice` collects into a list while `onClear` runs
  (`collectHookNotices`) and the notes ride back in the slash output; anything else raised from a
  slash path must do the same. So does anything written to a terminal
  stream: under the TUI the next redraw covers it (ADR-0124 addendum,
  Found 4) — a reporter used at `/clear` and at exit takes its writer per
  call. A goroutine outside the session's own warns through
  `surface.backgroundWarning`, never `os.Stderr` (Found 6): it replays
  what the terminal showed before the TUI and prints what the TUI never
  took. After the TUI ends `runTUI` calls `surface.endTUI`: an ended
  program drops what it is sent, so the exit's notices go to the stream
  and everything else is dropped — a turn left running must not print
  after the exit summary (Found 5). Text an operator or a model reads
  never names a variable: `TestNoStringLiteralNamesAWiringLocal` refuses
  a literal naming a wiring local, which a rename once reached.
- **`Restart` drops the old session's state** (ADR-0072 §2.3) —
  `pendingAtts`, `lateNotices`, the compaction failure count and its
  warning, and `logDead`; `Reset` keeps them (same session). The
  logger is read under `mu` beside `logDead`: an abandoned call's
  late-return goroutine may record while `/clear` swaps it.
- **The attach branches key on `ran`** (ADR-0072 §1.1) — `execCall`
  returns `(result, denied, ran)`; `view_image` / `read_document`
  attach their bytes only when `ran` is true. Neither the gate's
  `denied` flag nor the `error:` prefix is enough: a pre-tool hook
  refuses before the gate with a result that carries neither.
- **The context is re-checked after every layer of the ladder**
  (ADR-0072 §1.2) — after the pre-tool hook and after `decideAuto`, a
  cancelled turn returns `interrupted` instead of reaching the gate.
- **The file tools open through `os.Root`** (ADR-0072 §4) —
  `resolvePath` still answers "is this path inside the roots", but the
  open is `openRead` / `openWrite` / `statIn` on the registry's
  `projectRoot` / `workRoot` handles: a symlink swapped between the
  check and the use is refused at the open. Never add an
  `os.Open(abs)` / `os.ReadFile(abs)` / `os.WriteFile(abs)` /
  `os.ReadDir(abs)` on a resolved path — the walks use `readDirIn`,
  `lstatIn`, `readlinkIn`, `readFileCapped` (ADR-0072 §4.1). The
  roots are `rootHandle`s with a holder count: `rootFor` acquires
  under `rootsMu` and returns a `release` the caller owes after its
  open; `UseWorkDir` retires the old handle, which closes when its
  last holder releases it (ADR-0072 §4.2). A `Subset` reads its
  parent's roots. `.gitignore` is read through the roots too —
  `ignore.RootWith(…, r.gitignoreReader)`, never `ignore.Root` from
  the tools; `search_files` skips a file that outgrew the cap
  (`readForSearch`).
  Reads stream
  (`readWindow`, `readAllCapped`) — nothing holds a file whole before
  a cap, and size gates run before the read.
- **An abandoned call carries its session epoch** (ADR-0072 §4) —
  `Agent.epoch` advances on `Reset` / `Restart`; the late-return
  goroutine drops its note and writes its record to the captured
  logger when the epoch moved, and its audit event carries
  `origin_session_id` (captured from `Sink.SessionID()` at the start;
  after a `/clear` the resource names the new session). `exportWorkDir("")` UNSETS the variable
  — a stale value is inherited by the next MCP reconnect.
- **The rule tier does not read shell text for Safe** (ADR-0073) — a
  `shell_exec` call's tier comes from the lane it declares (`access`:
  read / write / operator), enforced by Seatbelt (`sandbox.LaneProfile`);
  the text rules that remain (`blockPatterns`, `rmRecursiveForce`,
  `gitBranchForceDelete`, credential paths) are the Block floor and may
  only raise a verdict. Do not add a "read-only command" or "mutating
  flag" rule back: if a lane lets something through that it should not,
  fix the profile (and extend `TestLaneEnforcement`), never the regex.
  A read-lane call is non-mutating (`Tool.MutatesWith`) only when the
  registry has a verified read lane (`SetLaneExec(fn, sandbox.Enforcement{Confined: true, ReadLane: true})`).
- **The kernel reads the file** (ADR-0086) — the covered reads
  (`read_file`, `view_image`, `read_document`, `file_info`,
  `search_files`, and `summarize_file` through `read_file`) run in a
  child of this binary under `sandbox.FileReadProfile`, which denies
  `sandbox.CredentialFilters` at the kernel. `Registry.SetFileChild`
  injects it the way `SetLaneExec` injects the lanes, after
  `sandbox.VerifyFileReadLane` proves on this machine that the cage
  refuses `.env` and reads an ordinary file; unproven, the reads stay
  in process and the note says so. A refused open comes back as
  `tools.ErrCredentialRead`, which `Agent.credentialRetry` turns into
  the operator's question and, on a yes, re-runs under
  `tools.WithDirectRead` — the operator lane's authority, and the
  reason an approved credential read must NOT go to the child. So the
  Go matcher raises the prompt and the kernel is the boundary: a miss
  costs a spawn and a blunter prompt, never a leak. **Never add a
  matching rule to close a reported "hole"** — an entry in
  `internal/sandbox` is the mechanism working; a rule about how paths
  compare is the signal the boundary is in the wrong place (the
  matcher changed six times in one release before this).
  Hard links, copies and secrets in unlisted files are the written
  ceiling, not holes.
- **Added directories are one list with levels, read by every root
  consumer** (ADR-0099) — `Registry.AddedDirs()` is the list; the
  profiles (`Spec.Added`), the file-read child (`fileChildRequest.Added`
  — a read in an added root must never fall back to in-process, and the
  child opens only `rootsNamedBy`'s, ADR-0114 §4, which joins a relative
  argument to the project as `resolvePath` does), the
  verdict (`risk.Classify(..., added...)`), the reviewer's payload, `@`
  mentions and the system prompt take it. A new consumer of "the
  project and the work directory" takes it too, or the feature fails
  there. A write goes through `rootForWrite`, which refuses a read root
  whatever the verdict said — never `rootFor`. Whether a path may be a
  root is `sandbox.RefuseRoot` alone (under `~/Library` only
  `SyncedFolder` may be written — strictly inside `CloudStorage`, or
  iCloud Drive; ADR-0107. The rest of `Mobile Documents` is app
  containers that hold what the apps run: do not widen it. The probes'
  leftovers travel apart from their notes — `buildLanes` returns them
  whatever the result, and the grant path routes them to the operator
  because its error is the model's to read: do not fold them into the
  notes or the error there). A path argument typed through a link outside
  every root is rewritten once, in the tool-call loop (`Agent.intoRoots`
  → `sandbox.IntoRoot`, ADR-0108), so the approval, verdict, hooks, run
  and audit share one string (the history keeps the model's own message);
  only the tools in `pathArgTools` are touched: do not resolve it again later, or the verdict
  and the run part (the swap window the design review found); nothing in an added directory is
  loaded (no instructions, `.mcp.json`, policy, skills — the operator's
  decision). `.gem-agent.toml` cannot add one because `LoadProject`
  refuses unknown keys: keep it that way. Startup probes failing on an
  added root are a startup error, not the unconfined fallback.
  `resolveAddedDirs` skips a configured path only for a refusal
  `sandbox.Situational` accepts (ADR-0114 §1); a flag still stops the start.
  `RefuseRoot` keeps the `reachDenied` trees themselves out (ADR-0114 §3):
  a root's re-allow comes after the deny and would reopen them. A write
  root's persistent files are watched by `addedWatch` (cmd/addedwatch.go,
  ADR-0099 §10) with the project's own `trustpin.Snapshot`: the
  ancestor instruction files a later project under the root loads
  ungated are why — report, never block. A mid-session grant goes
  through `dirGranter.grant` (cmd/grant.go, §12) and nothing else: it
  holds the same lock as `/clear`'s swap (`granter.beginClear` /
  `endClear`, from the hooks through `rotateWorkDir`, which leaves out a
  root that no longer passes its probes and tells `dirGranter.forget`,
  ADR-0114 §2, because the file tools have already moved), drops a
  grant whose epoch or context moved on, refuses one that would change
  `Registry.Enforcement()`, replaces an entry in place
  (`Registry.GrantAddedDir`) rather than appending a duplicate, and
  marks the system prompt stale for the next turn boundary — never
  `SetSystem` from inside a tool call, and never `g.notice` with `g.mu`
  held (ADR-0114 §5: `prog.Send` waits on the loop that takes that
  lock). Its link check is
  `ResolveWriteDir(typed) != typed`, byte for byte: resolving keeps each
  non-link component as typed, so the volume's case and Unicode folding
  never read as a link (an `EqualFold` against the kernel's name refused
  a decomposed Japanese name for ever). Kernel names are compared
  exactly, and after the open `typedStillNames` checks the typed path
  again — the first check runs before the open, and a write-lane process
  can swap a link in between. A request's result is the model's
  (English); the operator's lines about it go through `granter.notice`. `sandbox.CanonicalDir` opens `O_NONBLOCK|O_DIRECTORY` — a
  plain open of a FIFO blocks the TUI's event loop. An unconfined
  session's grant builds no profile and keeps its runner. The grant's
  operator words live in `uitext` (`Grant*`, `Dirs*`).
- **A project is its directory, not its spelling** (ADR-0101). The
  project path comes from `cmd.currentProject` (`syscall.Getwd`, then
  `sandbox.CanonicalDir`) — `os.Getwd` returns `$PWD`, and an NFC-typed
  `cd` into an NFD directory made a second project string; an archtest
  refuses `os.Getwd` in the module. Paths are compared through
  `internal/pathid` (NFC-normalised, case not folded, no stat), never
  `==` or a raw `HasPrefix(p, base+separator)` — a second archtest
  refuses the latter: recorded projects (transcripts, the state marker,
  `policy.toml` via `PolicyFile.ProjectKey` — setters resolve the key
  once, deletes included — and `trusted_projects`), and containment
  (`pathid.Within`, with `pathid.Rel` for the path inside). The grant
  link check `ResolveWriteDir(typed) != typed` stays exact on purpose.
  Fixed in lagent the same day (its ADR-0035).
- **The session's roots are read under a reach denial** (ADR-0102,
  `ownRootsUnderReach`, beside ADR-0099 §1's added roots in the same
  allow block): a project or work directory strictly inside `~/Library`
  (cloud storage lives in `~/Library/CloudStorage`), `/Volumes` or
  `/Network` is re-allowed for reading in the read lane — without it the
  lane could not even `getcwd`. Never a root that is or contains a denied
  tree: a project at the home would re-open `~/Library` (last-match-wins),
  and so would one at or above a home under `/Volumes`. `spec.Home` is
  resolved (`ResolveWriteDir`) like the project, so the trees compare
  like with like.
- **Two persistent-state residuals were weighed and kept** (pre-release
  review, 2026-10-29) — after a walk cut at `trustpin.WalkEntries`,
  `reportPersistent` makes the partial snapshot the new baseline, so
  `/clear`'s `PersistentParents` lose the directories past the cut until
  the next start (only a project past 20,000 entries, and the cut is now
  noted); `internal/riskbook/store.go` still saves through a fixed
  temporary name (its writes are operator edits, not concurrent session
  ends). Move either to `replaceStateFile` / a merged baseline if that
  changes, not before.
- **The credential block is a lane profile's last file-read rule** —
  Seatbelt is last-match-wins, so a `(allow file-read* …)` written after
  `writeCredentialBlock` re-opens every credential name inside that tree:
  the read lane's `~/Library` toolchain re-allow once followed it, and
  `~/Library/Caches/.env` was readable unasked (review of ADR-0099, #4).
  Any new read re-allow goes before `writeCredentialBlock`;
  `TestCredentialBlockIsTheLastReadRule` fails the build otherwise.
- **One list, four enforcers** (ADR-0073 §3, ADR-0085) —
  `sandbox.PersistentFiles` / `PersistentFile` and
  `sandbox.CredentialFilters` / `CredentialPath` are read by the profile
  builder, by the write tools' verdict (Block), by the shell Block floor
  and, since ADR-0085, by the read tools: `read_file` / `view_image` /
  `read_document` / `file_info` / `summarize_file` on a credential path
  are `Review` + `OperatorOnly` (must-prompt in every mode, denied in
  `-p`, the model tier never consulted — `credentialRead` in
  `internal/risk`, judged on the real path like the write tools), and
  the walks judge no names at all since ADR-0086 §3: they list every
  entry and `search_files` names what the kernel would not let it read.
  `ScratchDirs` / `ScratchFiles` likewise. Adding a
  persistent file or a credential location means adding it there,
  nowhere else — never a second check in a tool. **Name checks
  fold case**: the default APFS volume does, so a check keyed on exact
  case protects nothing there (`agents.md` is `AGENTS.md`; a created
  `.git/hooks/PRE-COMMIT` runs). Seatbelt was measured to fold already;
  `PersistentFile`, the rule tier's `.git` Block and `trustpin.PinName`
  fold by rule (`TestLanesFoldCase`, `TestPersistentFileFoldsCase`).
- **The architecture tests are the rule** (ADR-0073 §4) —
  `internal/archtest` fails the build on a raw `os.Open`/`Stat`/… in a
  path-taking package, on `io.ReadAll`/`os.ReadFile`/`os.ReadDir`/
  `bufio.NewScanner`/`CombinedOutput`/`Output` outside `internal/bounded`,
  and on any `risk.Classify` call outside `Agent.decide`. An exemption
  goes in the allowlist WITH its reason; a stale exemption fails too.
  `bounded.ReadAll` returns exactly `cap` bytes with `more`; use
  `bounded.TrimIncompleteRune` (or `CutRunes` on a longer buffer) before
  showing a cut
- **Trust is keyed on content** (ADR-0074) — `projectGrant` (cmd/pins.go)
  is what the loaders read: `trusted` from ADR-0023 and `excluded` from
  the pin check. Every loader of project content (`loadInstructions`,
  `discoverSkills`, `connectMCPServers`, the `.gem-agent.toml` policy
  half) takes the grant; never re-add a bare `projectTrusted` parameter
  (an archtest pins the call sites). `checkPins` prompts at an
  interactive startup only; `/clear` and the reloads exclude and note;
  with no pins recorded it pins only interactively (a `-p` run loads as
  before and says so) — `pinned_at` is the "recorded" marker, so an
  empty set is an answer, not "never pinned".
  Re-pin only what the operator saw: an approved OperatorOnly
  `write_file`/`edit_file` re-pins that one name, and only when
  `pinIsCurrent` held as the write began (`BeforeOperatorWrite` /
  `OnOperatorWrite` pair, `writeGuard`); an operator-lane or `!`
  command re-pins nothing and reports the pins that now differ. Pins
  are edited under the policy-file lock (`mutatePins`), never saved
  from a snapshot. **Never run
  an E2E script whose project directory could be empty inside this
  repository**: one did, and committed a two-line `AGENTS.md`
  (review of ADR-0074, F-01) — `make check` now refuses an AGENTS.md
  without its Gotchas.
- **Both lanes are verified claims, and unconfined is a mode**
  (ADR-0073 §5/§7) — `sandbox.Enforcement{Confined, ReadLane}` is what the
  runtime measured: `buildExecFn` runs `VerifyReadLane` (read lane off
  with a note when a probe misbehaves) and `VerifyWriteLane` (the whole
  session unconfined — `Enforcement{}` — when the write lane's denials
  cannot be confirmed: a stubbed sandbox check or a foreign
  `sandbox-exec` degrades to "every command asks the human", never to
  the model tier). Never set `Confined` from configuration. A sandbox
  that is on but cannot apply is a startup error, never a fallback;
  `--no-sandbox` makes every shell call OperatorOnly in `Agent.decide`
  (`registry.Confined()` false). The read lane's denials are capability
  families (`readLaneDenies`), not the program list — the list is
  defence in depth. Do not add `sysctl-write` (uname, node) and do not
  expect `ps` to run under any profile. Read-lane commands get
  `TMPDIR=<work dir>/scratch`; a probe of Apple Events must send a real
  event (`get name` of an application does not)
- **`/dev` is never writable as a whole** (ADR-0072 §4.3) — the
  profiles allow `sandbox.ScratchFiles()` as literals and, in the write
  and operator lanes, `/dev/fd` as a directory; the read lane allows
  `/dev/fd` too (descriptors the command already holds). Adding a device
  means adding it to `ScratchFiles`, not widening a subpath.
- **Skills are copied into `~/.config/gem-agent/skills`, never linked
  from `~/.claude`** (ADR-0076) — `~/.claude` is on the credential list
  and Seatbelt matches the resolved path, so a linked skill's scripts
  fail in the read and write lanes. Discovery still follows symlinks;
  the recommendation is what changed. The configuration home itself is
  not denied to the lanes: the same ADR records why (one deny bred four
  re-allow rules — the kernel sees the syscall, not the intent).
- **A skill is read through its own `os.Root`** (ADR-0072 §4.4) —
  `readSkill` opens the root first and reads SKILL.md through it;
  `Body` / `File` read capped through `readCapped`; `reloadSkills`
  calls `skills.CloseAll` on the list it replaces.
- **Instruction files are read through an `os.Root` at their
  directory** (ADR-0072 §4.4) — `readInstruction`; a link out of the
  directory is refused and noted, a sibling link resolves.
- **OperatorOnly is a floor like Block** (ADR-0072 §4.5, §4.9) — it
  sets `mustPrompt`, so the session allowlist never answers it, and
  `gated()` keeps it under a `never` policy / a one-shot `--allow`
  grant (found live: `--allow write_file --auto` wrote AGENTS.md).
  Any new place that reads `v.Tier == risk.Block` must read
  `|| v.OperatorOnly` beside it — or better, read `Decision.Floor()`.
  Process output is bounded as it arrives (`bounded.HeadTail` for
  `shell_exec`, `bounded.Writer` in hooks) — never `CombinedOutput` on a
  command the model wrote. `shell_exec`'s spool is written by gem-agent,
  which holds the pipe, never by the command — and never for the
  operator lane or an unsandboxed shell, whose output may carry
  credentials that `read_file` would then open without approval; the
  file is `0600` (ADR-0096 §3). `DeniedHint` reads the command's own
  text (`CommandText`), not the runtime's note after it.
  `readDirIn` returns `(entries, more, err)`: every caller renders
  `more`. Project files read before the trust prompt go through
  `readCapped` (1 MiB).
- **The media upload takes the opened file** (ADR-0072 §4.7) —
  `mention.Limits.UploadMedia` and `agent.Options.MediaUpload` receive
  `*os.File` (opened through the root) plus the reference name;
  `mediastore.UploadFile` hashes and streams that descriptor. Never
  reintroduce a path parameter the callee reopens. `workdir.List`
  returns `(infos, more, err)` and `Info.Partial`; every consumer
  renders the cut.
- **Read opens are `O_NONBLOCK` and admit regular files and
  directories only** (ADR-0072 §4.8) — `openRegular` in tools and
  mention; a FIFO or device is refused on the opened descriptor.
  Never add a plain `Open` on a model- or operator-named path. A
  directory the walks open as a root goes through `openDirRoot`
  (`name/.`): `os.Root.OpenRoot` sets neither `O_DIRECTORY` nor
  `O_NONBLOCK`, so a FIFO put where a directory was listed held a walk
  past an interrupt (ADR-0125). `TestFileToolOpensDoNotWait`
  (`internal/tools/opens_test.go`) judges every open in tools and
  `internal/ignore`, and admits a new one only with its reason. HEIC
  is sniffed by `heifMIME` (ftyp box, length-checked) in both
  packages; keep them identical. `osascript` alone is Review by
  policy — only `with administrator privileges` is the Block.
- **Every cut is a rune cut** (ADR-0072 §4.3) — `cutRunes` in tools,
  skills, memory, instructions, `clipText` in docext: never `s[:n]`
  on text the model will see.
- **Persistent files are `OperatorOnly`** (ADR-0072 §1.4) —
  `persistentTarget` makes `.git/` writes Block and writes to
  `AGENTS.md` / `AGENT.md` / `CLAUDE.md` / `GEMINI.md` / `.mcp.json` /
  `.gem-agent.toml` / `.lagent.toml` / `.nagent.toml` / `.claude/` Review with `Verdict.OperatorOnly`,
  which `decideAuto` honours exactly like the memory exclusion: the
  model tier is never consulted. It applies to the file tools and to
  shell redirects; do not "optimise" it back to Safe for the org's own
  AGENTS.md edits — one prompt is the price of the evaluator not being
  the proposer. The sibling runtime's `.lagent.toml` is on the list
  (the two share projects, and lagent protects `.gem-agent.toml` in
  turn) but not in `trustpin.ConfigNames`: gem-agent never reads it,
  so there is nothing for a pin to guard. `.nagent.toml` is on the list for
  the same reason.
- **The model writes none of the protected places, and a file write is
  judged where it lands** (ADR-0127). `cmd/protected.go` builds the places
  once at startup from the names as read (`sandbox.PlaceSpellings` walks
  each link and protects its entry): the configuration home, the state
  directory, the configuration file in effect and its `policy.toml`
  (with `.tmp` / `.lock`) and risk rules, every entry of the configuration
  home, the state directory and `skills/` (the siblings' too) that is a link, and lagent's and nagent's
  configuration and state. One list, three enforcers: the lanes
  (`protectedRules` before the persistent names, then `reallowInside` for
  the work directory and cache), `risk.Protect` on both of `decide`'s
  classifications (the resolved path and the written name) and on the
  landing judge's reading of the read-back path as it is (`writeJudge`, the
  one allowlisted caller of `risk.Classify` besides `decide`), and
  `RefuseRoot`. A lane rebuilt on a grant or `/clear` reads the places from
  the registry — pass `registry.Protected()`, never nil. `replaceFile`
  holds the deepest existing directory, reads its path back
  (`heldPath`/`landingPath`) and asks the `WriteJudge` the agent puts on the
  context before creating anything; make missing directories only after
  that, through `makeDirIn`. Every new file write path goes through
  `replaceFile`, or it skips the judge. A project inside a place is
  written by no write-lane command: `VerifyWriteLane` proves the lane in
  the work directory there, and startup says so once.
- **The file-search child runs no pre-tool hook and no per-tool policy**
  (ADR-0072 §3, ADR-0113) — its subset is read-only and `searchDenyGate`
  refuses mutation; an org guard or an `always` keyed on reads does not see
  the child's. The one place these do not apply; a change needs an ADR.
- **The approval and ask dialogs wrap to the box** (ADR-0072 §2.7) —
  detail, purpose and reason go through `ansi.Hardwrap` at
  `width-6` before the line budget, and the extra rows the purpose and
  reason take come out of the detail budget; the ask dialog budgets
  its option rows and discloses cuts. `clipLines` is the last resort,
  never the wrap.
- **`session_start` on `/clear` has source `clear`** (ADR-0072 §2.5) —
  ADR-0071 §4 wrote `startup` and shipped that way; the template, the
  reference and Claude Code say `clear`.
- **The declared `gem_agent_purpose` is displayed and nothing else** (ADR-0047) —
  `internal/agent/purpose.go` injects the argument into every `Mutating`
  tool's advertised schema and strips it again before `Run`, before the
  risk-evaluation payload, and out of the loop signature. It is written by
  the party being judged, so it must never reach a gate: if a future
  change wants to "use the stated intent" for a decision, that is the
  evaluator-is-the-proposer failure with a friendlier name. Scope stays
  the static `Mutating` flag — keying it to the live policy would change
  the advertised schema mid-session and re-warm the implicit cache.
- **Memory writes never auto-approve, and the prompt says when to save**
  (ADR-0020 §5–6) — `save_memory`/`delete_memory` are excluded from the
  model tier in `decideAuto`: the evaluator is the same party that
  proposed the write, so it cannot be the defence against a poisoned
  tool result talking the agent into remembering an instruction. The
  memory prompt carries an explicit trigger (work finishes → did I learn
  something that would have saved work at the start → save without being
  asked); before it existed the model proposed a memory 0 times in 39
  sessions. When editing that prompt, keep the positive case at least as
  concrete and as long as the prohibitions — a test enforces it.
- **internal/diagram is a view-layer rewrite, and the model is told
  nothing about it** (ADR-0063, superseding ADR-0043's tool). The TUI's
  `renderReply` calls `diagram.Split` on completed segments: a
  mermaid fence the engine draws becomes box art in place, one it
  refuses stays source with a one-line reader-facing note, unsupported
  types pass silently. There is no width or height gate — overflow wraps
  at the terminal and loses nothing (measured). Do not add diagram
  wording to the system prompt or a diagram tool to the registry: both
  the fence prohibition and a format instruction were measured steering
  the model into hand-drawn box art (ADR-0063 context). The transcript
  keeps the model's source verbatim.
- **Where images draw, a fence is a picture, never art** (ADR-0092).
  `diagram.Split(text, pic)` offers every fence to the Picture as written;
  a refusal is source + note — no fallback to art
  (B4). The TUI's `renderReply` returns `[]Segment`; a picture segment
  carries its source, so `pictureSegments` shows source + note when the
  payload cannot be built (a silent `drawImage`-style refusal would lose
  both). The box is `termimg.DiagramBox` (1 em = 1 line, width from the
  aspect of the cell read by `termimg.CellSize`, an ioctl — never a query);
  tall pictures are not shrunk (operator's decision); on kitty only they are
  drawn in bands of at most half the screen (`termimg.Bands`): kitty clips a
  picture taller than the screen, while bands on iTerm2 showed seams and a
  missing corner (both measured). The font is read in
  cmd (`diagramPicture`), only when images draw; a bad `[tui.diagram]`
  is a banner warning, never a refusal to start. Rendering runs in
  `takeLive` on the update path, under `recover` in `drawPicture`.
- **Box art is mermaid-render's, and nothing here second-guesses it**
  (ADR-0095, superseding ADR-0042's table and guards). `render` parses
  the fence as written and calls `raster.RenderText` with the TUI's own
  cell measure (`ansi.StringWidth` per rune), so the art's columns and the
  screen agree; the engine checks every render on its grid and refuses a
  fault. Do not add a rewrite, a guard or a per-construct blacklist here:
  a diagram that draws wrong is an engine defect, fixed in mermaid-render
  with a test there. The engine runs under `recover` in `render`, on the
  update path. The rewrite runs inside the TUI renderer only — never in
  the plain REPL or one-shot, whose stdout is verbatim model text; art
  goes through `inertArt` and past glamour.
- **The live region expands tabs too** (review round 3) — `ansi.Truncate`
  counts `\t` as zero cells while the terminal advances to the next stop,
  so a tab-indented code line passed the width clip and soft-wrapped the
  managed view. `liveView` runs `expandTabs` before `clipLines`; keep it.
- **`toolRunning` is bounded by ToolCall…ToolDone, never by chunks** — during
  a tool the only streams are side-calls (risk/progress review); clearing
  on a chunk mis-attributed their thoughts to the main model.
  The agent emits OnToolDone after every call; the TUI clears it on that.
  Set the flag AFTER `beginTurnStats()`, which resets it — the
  `/riskbook learn` path set it before and silently lost it.
- **The model tier has its own backend and model name** (ADR-0082) —
  `a.tierBackend()` / `a.tierModel()` answer the risk evaluation, the
  progress review and the read-only watcher, and their `usage` records
  and `auto_decision.evaluator_model` carry `tierModel()`. Both resolve
  to the main backend/name while `[model].risk` and
  `[model].risk_thinking` are unset (the stored `riskBackend` /
  `riskModel` are nil/"" then — never read them directly); once either
  is set the slot is `backend.WithModel(...).WithThinking(...)`, in that
  order (`WithModel` resets the level by design), and never inherits
  `[model].thinking`. A new model-tier call site must use the accessors
  and `logUsageAs(source, a.tierModel(), …)`, or it bills and judges on
  the wrong model; a child agent (`cmd/agentsearch.go`) must be handed
  `RiskBackend`/`RiskModel` too. Compaction stays on the main backend.
- **The main backend's thinking level is a live dial** (ADR-0098) —
  `Vertex.thinking` is a `*atomic.Pointer`, read once per `ChatStream`
  (request and 400 hint use that one reading). `WithModel` and
  `WithThinking` MUST give their copy a fresh dial (`newThinking`): the
  struct copy `out := *v` would otherwise share the pointer and move every
  slot with `/thinking`. Read the live level with `backend.Thinking()`,
  never `cfg.Model.Thinking` (that is the startup value, kept for the
  /settings source column). `TestSetThinkingIsSafeForConcurrentUse` only
  proves anything under `go test -race` — `make test` does not pass it,
  so run the llm package with `-race` after touching the dial. Both slash
  surfaces share one `reloads` value; add a closure there, not per site.
- **A thinking level is a word in one list** (ADR-0118) —
  `config.ThinkingLevels()`. The predicate every key, the flag and
  `/thinking` use, the three startup errors, and the /settings cycle all
  read it. Three places still spell the word by hand: `llm.ThinkingLevel`
  (the wire value), the usage and /help lines in `uitext` (en and ja),
  and the `--thinking` flag's help in `cmd/root.go`;
  `TestEveryLevelIsSpelledWhereverItIsRead` fails until they do. No test
  holds the documents that list the words — `config.example.toml`,
  configuration.md and interface.md (en and ja) — or the live test's
  default list; grep for the last word in the list when adding one. `xhigh`
  has no SDK constant: `thinkingLevelXHigh` spells the wire string, and
  `TestXHighReachesTheWire` holds it. Which model takes a level is never
  decided here — no table of models; the API refuses and the 400 hint
  names the way back. `internal/llm/levels_live_test.go` measures what a
  model accepts, `levelswitch_live_test.go` a switch between two levels.
- **Registered is not advertised under `[mcp].advertise = "on-request"`**
  (ADR-0083) — `cmd/mcpadvertise.go` owns the advertised and withheld
  sets; `Options.Advertise` is its predicate and serves BOTH `toolDefs`
  and dispatch (a refused name gets the unknown-tool wording, recorded
  as `tool_not_advertised`). A load is never applied inside a tool's
  `Run` — that goroutine may be abandoned (ADR-0065) — it is staged under
  `tools.CallID(ctx)` and committed by `Options.AfterTool` on the loop's
  goroutine, which then calls `RefreshTools`. `find_tools` (the librarian,
  `cmd/librarian.go`) and `mcp_load` stage; `/mcp load` and a resume replay
  apply directly, between turns. Under `"all"` both options are nil: do not
  route anything through the advertiser unless `cfg.MCP.OnRequest()`.
- **The shell's environment is `laneEnv`, and toolchain caches live in the
  scratch** (ADR-0084) — `toolchainCacheEnv` renders the operator's table
  `[sandbox].scratch_caches` (`config.SandboxConfig.Caches()`; shipped row
  `GOCACHE = "go-build"`) as variables pointed under the read lane's
  scratch. Do not add a toolchain in code: it is a row in the table. The
  read lane's directory (the row's name, in the scratch) and the approved
  lanes' (the same name in `sandbox.Spec.ApprovedCacheRoot`, the session's
  `approved-cache/<id>` beside `work/`) are separate, and neither is the operator's
  `~/Library/Caches`: the read lane runs unasked and a shared
  content-addressed cache is a poisoning route into whatever consumes it
  next. The approved root must stay outside the work directory (the file
  tools write there as Safe) and outside any shared temporary root (every
  session's approved lanes write those) (ADR-0109). `validateScratchCaches` refuses the loader variables and the ones
  `laneEnv` decides; the table is global config only (the project file's
  struct has no `[sandbox]`). **The operator's environment is not
  filtered** (ADR-0087) — no lane, no MCP server, no hook gets a
  scrubbed environment, because which variable a program needs is not
  answerable here; the withdrawn scrub covered one child of six and
  passed `OPENAI_KEY` while catching `NPM_TOKEN`. What every child
  loses is the runtime's own namespace: `sandbox.ChildEnv` removes
  `sandbox.runtimeOwnEnv` and keeps `sandbox.childExportEnv` (the
  three `workdir` / `session` constants). The two halves partition
  `GEMAGENT_`, and `internal/archtest`
  `TestRuntimeEnvNamespaceIsPartitioned` fails on a `GEMAGENT_` literal
  in neither half or a listed name the tree no longer uses — so a later
  `GEMAGENT_API_KEY` cannot reach a child, and nothing has to recognise
  the word `key`. Apply `ChildEnv` at any new spawn site. The
  prompt says compile/vet/test are read-lane work; keep the prompt, the
  `shell_exec` description and this fact in agreement. A one-shot run
  passes `Options.Unattended`, and denial text comes from
  `a.deniedText()` / `a.deniedWithReason()` / `a.ceilingRefused()` — do
  not add a refusal string that tells an unattended model to "ask the
  user", and do not route it to the write tools, which are exactly what
  a plain `-p` run denies (`unattendedRoute` is the one closing line).
- **One model call is one request** (ADR-0117) — every
  `genai.GenerateContentConfig` in `internal/llm` sets
  `AutomaticContinuation: oneRequest()`; a source test fails one that does
  not. The SDK's default (v1.74.0 on) re-sends a request on a continuation
  token and sums the usage, which would break the usage record, the retry
  record and the compaction trigger at once.
- **Updating the SDK: probe both versions, do not read for defaults.** The
  v1.71.0 → v1.77.0 update compiled and passed every test unchanged and
  carried two behaviour changes — one a new default under Features, one
  under Bug Fixes (an error sent as a stream event is now raised). Run the
  same local endpoint against the old and the new tree for every shape of
  response the runtime handles (`internal/llm/onerequest_test.go` holds
  the cases found so far), and pin what the SDK now does with an offline
  test: it is the dependency's behaviour, and nothing else will notice it
  change back. The SDK's stream reader runs inside `ChatStream`'s loop;
  the recover there is what stands between its panics and the terminal.
- **`make package` runs `make vuln` first** (govulncheck). It is not in
  `make check` — it needs the network and its database moves under an
  unchanged tree. `go.mod`'s `go` line is the floor for the standard
  library that carries the Vertex connection (this runtime's own
  transport, ADR-0100, uses the standard library's HTTP/2, not
  `x/net`'s): raise it when an advisory there is fixed in a newer Go.
- **Every model call names its source, and every retry loop reports**
  (ADR-0116) — a `model_retry` record carries `source` from the call
  site's `llm.WithSource(ctx, session.UsageX)`; `archtest` fails a
  `ChatStream` call without it. A new retry loop in `internal/llm` must
  call `retried` before it waits, and a new way of copying a `Vertex`
  must keep `retries` (the copies share one recorder on purpose, unlike
  the observer and the thinking dial). Nothing of the endpoint's message
  goes into the record: status code and status token only. The recorder
  is installed by one line of `cmd/root.go`, pinned by
  `TestRetryRecorderIsWired`.
- **Every model call must leave a `usage` record** (ADR-0057) — the API
  reports tokens and never money, so cost is reconstructed from the
  transcript; a new backend call site that skips `logUsage` (agent side)
  or `logUsage(log, source, model, usage)` (cmd side) silently un-prices
  every session that uses it. Tokens live in the `usage` record and
  NOWHERE else: descriptive records carrying them too is a
  double-counting bug. Thoughts are a separate bucket from output (and
  bill as output), cached is a share of prompt, `tool_prompt` is the
  built-in tool results fed back as input (non-zero only on the web
  side calls; ADR-0066), and `total` is the API's own checksum —
  `prompt + output + thoughts + tool_prompt`. The SDK defines total as
  the sum of FOUR counts; ADR-0057's three-term probe missed the fourth
  because the main loop never enables a provider tool. `tool_prompt` is
  written always, zero included — a missing key is how an aggregator
  tells a pre-0066 record from a measured zero; do not add `omitempty`.
- **A silent stream is not a dead stream** (ADR-0056, ADR-0100) — the wire
  carries nothing while the model composes a function call (one whole
  part: 40s for 21KB) or the server reads a long context (79–205s
  measured on live connections). Nothing in the content tells these from
  a dead connection, but the connection itself does: `llm/transport.go`
  owns an HTTP/2 health check (ping after 31s without a frame, 15s to
  answer) that fails the stream as `ErrConnectionLost`, which the agent
  says in the operator's words. So the TUI never warns about silence —
  do not bring back a seconds threshold, and do not put the supplier's
  reasons on screen (rejected on review; they go in ADRs). Keep the
  client construction in `NewVertex`: left to genai, the health check is
  a dependency's undocumented default. The SDK prints a failed stream
  with `log.Printf`; under the TUI `quietStdLog` sends the standard
  logger to the session log (`library_log` records) so that line cannot
  draw over the screen. The file-search child's lost connection goes to
  the main model as the transport's text, never as the operator's
  advice.
- **The running status line must keep `(Ctrl+C interrupts)` at 80 columns**
  — it is clipped per line, so anything appended to it eats the way out;
  a test pins it in both languages.
- **A model-authored agent input must set `NoMentions`** — the @ grammar's
  out-of-project grants assume operator-typed input; the file-search child
  is the one such input today, and any future delegate must opt out too.
- **Scrollback lines have the SAME width rule** — "a wrapped Println is
  harmless" was wrong: bubbletea prints queued message lines verbatim
  (no truncation, and no EraseLineRight at or beyond the width), so one
  over-wide ⚙ tool line desynced the cursor accounting and leaked the
  frame's thought/status rows into scrollback (v0.34.1). emit()
  hard-wraps everything through wrapForScrollback (wraps, never
  truncates — tool details are evidence); every print must keep going
  through emit.
- **Never query the terminal after Bubble Tea starts** — OSC queries
  (glamour WithAutoStyle, termenv/lipgloss HasDarkBackground) get their
  "rgb:..." reply delivered as phantom keystrokes once raw mode owns
  stdin. Theme is detected once in cmd before the program runs; renderer
  rebuilds go through a factory that never touches the terminal
  (TestResizeNeverQueriesTerminal). Note: expect-based pty E2E cannot
  catch this class — expect answers no OSC queries; only real terminals do.
- **An edit that shifts a cited line: `scripts/remap-adr-citations.py`**, not a
  hand repair. The ADRs cite code as `file.go:NNN` and
  `TestADRFileCitationsResolve` fails when a cited line moves — but only when it
  lands on a line without one of its paragraph's identifiers, so fixing the one
  it names can leave others pointing at the wrong line and passing. The script
  maps every citation into every file changed since a base ref (default `HEAD`)
  by diffing the two texts; run it before committing a change that adds or
  removes lines in a cited file.
- **`/show` takes a path, not a reference** — `mention.Image`, never
  `mention.Expand("@"+path)`. The `@` grammar finds references in running
  text and ends one at the first space; `/show Screenshot 2026-09-21 at
  10.00.00.png` looked for "Screenshot". `UnquotePath` accepts what a
  terminal delivers (quotes, backslash-escaped spaces from a dragged file).
  `showslash_test.go` hands the slash handler a fake `show`, so it could
  only ever prove the layer above the defect; `showpath_test.go` runs the
  real `newShowPath`.
- **A waiting dialog's notice (ADR-0104) lives in `internal/tui/notify.go`**
  — every dialog opening (`ApprovalRequest`, `AskRequest`) bumps
  `noticeGen` and schedules a `noticeCheck` every `NoticeQuiet`; a
  `tea.KeyMsg` while a dialog is open moves `noticeKeyAt`, so the next check
  passes (it does not restart a timer — Claude Code was measured to work
  this way). The bytes come from `tui.Notice([tui].notify)` and are written
  by `noticeWriter` (`cmd/notice.go`, nil for `"off"`) through `SweepWriter.Inject`, between two renderer
  flushes, from a `tea.Cmd` — never from `View()`, which repaints, and never
  through the plain REPL's inert streams, which strip BEL. `"off"` passes
  no notifier, and then nothing is scheduled. The model's `now` is the
  test clock (`notify_test.go`).
- **An image's box is the screen, capped at the picture (ADR-0103)** —
  `termimg.BoxFor` takes the terminal's width less one, `maxImageRows`
  (the screen above the frame as `frameRows` measures it — `viewContent`,
  never `view`, which writes the hold), and the cell `termimg.CellSize`
  read; the box never exceeds the picture at one pixel per reported pixel.
  Changing line counts in `internal/tui/model.go` above a line an ADR cites
  fails `TestADRFileCitationsResolve` — ADR-0089 cites model.go by line.
- **What `show_image` promises is what `termimg` decodes** — `termimg.Formats`
  sits beside the decoder imports, `tools.ShowImageFormats` repeats it
  (tools cannot import the drawing package) and
  `TestShowImagePromisesWhatTheScreenDraws` holds them equal. The description
  once carried `view_image`'s list — what the MODEL can read — so WebP, GIF
  and HEIC were accepted, read and then always refused at the draw.
- **kitty gets PNG, whatever arrived.** `f=100` is the protocol's PNG and it
  has no JPEG format, while `Measure` admits JPEG. A JPEG sent as `f=100`
  drew nothing on kitty (the operator, 2026-09-22; after the fix lagent, whose
  termimg is this file, drew one there — gem-agent itself was not run on kitty), `q=2` hid the rejection,
  and `emitSegments` credited rows the terminal never used — ADR-0089's
  failure. `kittyPNG` passes a PNG through and decodes anything else,
  scales it down to what the box can show (`kittyPxPerCol` /
  `kittyPxPerRow`, generous so the terminal still scales down) and
  re-encodes it as PNG; a picture it cannot decode gets no payload. iTerm2's
  `File=` names no format and draws JPEG itself, so that path sends the
  bytes as they are. Adding a decoder to `measure.go` means a new format
  reaches `kittyPNG` — it converts anything `image.Decode` can read.
- **An MCP time budget is stated once, by the work that owns it** —
  `WithBudget` in `internal/mcp/client.go`. The start (spawn and the module's
  `Open`) runs under `mcp.startup_timeout_sec`, an ordinary call under
  `mcp.call_timeout_sec`; each request takes the budget its context already
  states instead of layering `c.timeout` on top. Layered, a startup budget longer than the
  call budget was silently cut at the call's, and every timeout — the
  handshake's included — was reported as `c.timeout`, sending the operator to
  the wrong setting. Error text names `budgetOf(ctx)`. Listing servers at
  start-up runs in parallel into an index-addressed slice; attaching stays
  serial, in configured order, so the tool list is deterministic.
- **A terminal query leaves no reader behind** — read the reply on the
  calling goroutine, every wait bounded by `select(2)` (`waitReadable` /
  `readReady` in `internal/termimg`; `poll` does not work on macOS's
  `/dev/tty`), and read until the LAST thing the query asked for has
  answered. The image probe first read from a goroutine and returned on the
  verdict: `/dev/tty` is a blocking descriptor on macOS, `Close` does not
  wake a read already in it, and the stale reader took the terminal's next
  input — the OSC 11 reply `theme = "auto"` was waiting for, or the
  operator's first key (measured on Apple Terminal, ADR-0089 §7). It also
  hid that the parser never read the DA1 reply. Only a real terminal or a
  pseudo-terminal test sees this; `askkitty_darwin_test.go` holds the
  property, and fails on the first implementation.
- **The transcript is the resume format** (ADR-0005) — `llm.Message`'s JSON
  tags are a persisted schema, not decoration, and every history append
  goes through `appendMessage` so the conversation and the transcript
  cannot drift. Clipping a `message` record would silently amputate a
  resumed session; clip diagnostic records instead. Bump
  `session.SchemaVersion` on a breaking change.
- **Resume replays thought signatures across processes** — verified live
  (2026-08-19). That is why resume refuses a different model and a
  different project directory rather than warning: the failure would be a
  400 after the operator believed they were back at work.
- **A compaction cut must never land on a tool result** (ADR-0006) —
  Gemini requires every function call to be paired with its response in
  one request. Cutting only at user messages looks safer but cannot
  compact a long agent loop, which contains exactly one user message.
- **Compaction fails safe** — on any summariser error the history is left
  untouched and the turn continues; auto-compaction switches itself off
  after two failures rather than paying for a failing call every round.
  That switch-off is for the conversation only: `/clear` and a new session
  undo it (`compactGaveUp`), while an operator's own panel switch-off is
  kept; turning it back on in the panel starts the count and the one-time
  warning over, and a give-up never overrides a panel switch made while
  the failing call was out
  (`compactRearmed`, read on the agent goroutine — the count is not under
  `mu`).
- **A refusal the runtime makes itself before Run returns `floorRefused`**, never `floorRan` (a gate or pre-tool hook denial keeps `floorRan` and is kept out of `ran` by its own `denied`/`hookDenied` flag):
  `ran` feeds the remote-fault ledger and the attach branches, and a
  refusal reported as a run cleared a remote tool's failure streak. A new
  pre-Run refusal in `execCallInner` (an unknown name, the ceiling) uses it.
- **Auto-compaction needs the context window, and the window resolves
  asynchronously** — `resolveWindow` must run in *every* mode. It
  originally ran only on the interactive paths, so one-shot never knew
  the window and compaction silently never fired (measured, not reasoned).
- **A new docs file needs its mirror in the same commit** — `make check`
  runs `scripts/docs-mirror-check.sh`, because a missing translation is
  invisible in review: it looks exactly like a document nobody has
  written yet.
- **The drill runbook is executable, and its steps were wrong until they
  were run.** Two of them tested nothing (a question the injected
  instruction files already answered; a containment check the model could
  satisfy by politely declining). When editing
  `docs/*/reference/drill*.md`, run the step you changed.
- **Keys during a running turn are not "ignored"** (ADR-0007) — the input
  box stays live, Enter queues one message, and it auto-sends only when
  the turn finished cleanly; on error or interrupt it is handed back
  unsent. Ctrl+C stays the unconditional interrupt while running, and the
  approval dialog still owns every key while it is open.
- **Two renderings of a call, on purpose** (ADR-0112): `Describe` /
  `CallDetail` are clipped one-liners for events and records;
  `approvalDetail` / `FullCallDetail` are the whole call, for the gates.
  Never pass a clipped detail to a question the operator answers.
- **`session.ShellContextPrefix` is shared on purpose** — the `!` shell
  context message is injected as a user-role message (the command as text,
  its output as a data attachment, ADR-0111), and the session
  listing needs to tell it from something the operator typed. Sniffing
  for the sentence in two places would drift.
- **A project file may tighten the gate, never loosen it unless trusted**
  (ADR-0008) — `<project>/.gem-agent.toml` carries `[approval.tools]` and
  nothing else, and a `"never"` entry is dropped (loudly) unless the
  project path is in `[approval].trusted_projects`. A checked-out
  repository must not be able to disarm the approval gate. When touching
  `internal/policy`, keep that direction rule and the bare-`"*"`
  rejection; both have tests that state why.
- **`"never"` never lifts the rule tier's Block floor** — otherwise
  `shell_exec = "never"` would mean "run anything unattended". The model
  tier *is* skipped under both `never` and `always`: the operator has
  already decided, and paying for a model round could answer it
  differently.
- **One-shot approval has exactly two openings** (ADR-0053):
  `effectiveAuto` in `cmd/root.go` is the single derivation of the auto
  state — config never arms `-p`, only `--auto` does, and telemetry
  reads the same value. `--allow` entries compile into the normal
  policy build (global scope, flag precedence) — never add a parallel
  bypass, or the floors (Block, project tighten, hooks, bare-`"*"`)
  stop applying to it. `denyGate` must keep printing the reason it is
  handed. Live-testing a mutating tool in `-p` is now
  `--allow <tool>`, which beats editing a policy file.
- **Piped stdin is data, never instruction** (ADR-0055): one-shot
  stdin arrives via `Agent.AttachData` as a nonce-wrapped attachment.
  Never concatenate it into the `-p` prompt or `turnInput` — that
  channel is trusted by the risk evaluator (ADR-0038/0054) precisely
  because an injection attacker cannot write it, and a pipe is
  attacker-writable by definition (the triggering example piped a
  fetched HTTP response). `attachdata_test.go` pins the boundary.
- **The settings panel never writes `config.toml`** (ADR-0009) — the TOML
  encoder does not preserve comments, and that file is hand-written with
  well over a hundred lines of them (`config.example.toml`; the count is not
  written here because a count written here goes stale). Persisted policy goes to the machine-owned
  `policy.toml`, which wins collisions so a UI change is never silently
  overridden, and every row shows which file decided it.
- **`cmd.settingsStore` owns the merge; `internal/tui` only renders.**
  Apply returns the refreshed data, so the panel shows what was stored
  rather than what the keypress asked for, and `SetPolicy` hands the
  result to the running agent in the same step — panel and agent cannot
  disagree.
- **Anything the agent reads per tool call and the UI writes needs the
  mutex** — policy, auto-approve, auto-compact all crossed that line when
  the panel arrived (`go test -race` covers it).
- **A failed MCP call is a typed `tools.RemoteError`, never a string**
  (ADR-0075) — the adapter maps the server's `isError` result, the
  server's JSON-RPC error (an `*mcp.RPCError` inside `*mcp.CallError`)
  and a transport cause to three kinds, and carries `Sent` — whether
  the call's arguments were written to the server; an `RPCError` from a
  call that was never sent is the server refusing to start, not a
  rejection of the call. The executor reads the kind with `errors.As`,
  renders the provenance, and counts identical texts per tool per turn
  (`remoteFault`); the note has a variant for calls that never left.
  `llm.Message.RuntimeNote` and
  `Denial` are the two provenance fields the wrap trusts — set only in
  `Agent.Run`; `TestProvenanceFieldsAreSetOnce` fails anywhere else.
  The note names the registry tool name, not the server's.
- **`load_skill` is the only tool whose results skip the nonce wrap**
  (ADR-0010) — skill bodies are operator-installed instructions, same
  trust tier as AGENTS.md. The exemption is safe only because
  `Skill.Body`/`Skill.File` confine reads to discovered skill
  directories (symlinks resolved and re-checked). Any change that widens
  where `load_skill` can read, or adds another tool to
  `agent.Options.InstructionTools`, must revisit ADR-0010 first.
- **`SKILL.md` frontmatter is someone else's schema** — parse the keys
  we use, ignore the rest (`allowed-tools` deliberately so: honouring a
  foreign permission grant would bypass ADR-0004/0008). Never write to
  skill directories.
- **A loaded skill names its directory in Claude Code's words**
  (ADR-0070 §1) — `skills.BaseDirLine` renders
  `Base directory for this skill: <dir>` at the top of the
  `load_skill(name)` result and the `/skill` turn. SKILL.md files are
  written against that exact sentence (`SKILL_DIR/scripts/…`); keep the
  wording, and keep it out of the system-prompt line (the location
  belongs with the body). Without it a global skill's scripts are
  reachable by no path the model knows, and it went looking with
  `find /` (session 20260904-225330).
- **The rule tier and the sandbox share one list of writable scratch
  roots** (ADR-0070 §2) — `sandbox.ScratchDirs()` (`TMPDIR`,
  `/private/tmp`, `/dev`). Never add a directory to the profile in
  `buildExecFn` or a root in `internal/risk` separately; the redirect
  rule's reason must be what Seatbelt will do. `/dev/null` and `2>&1`
  redirects do not cost a command its Safe verdict.
- **Read-only is not harmless** (ADR-0070 §3) — reads are
  `(allow default)` under the profile, so a tree walk (`find`, `fd`,
  `du`, `rg`, recursive `grep`) from `/`, `~`, or an absolute path
  outside the roots is Review, never Safe. Not Block: nothing is
  destroyed; Block stays the floor for the irreversible.
- **The session allowlist sits below the Block floor (ADR-0021)** —
  `Approver.Approve` carries `mustPrompt`, set by the agent for
  Block-tier calls and always-policy tools; both gates skip their
  allowlist when it is set. Removing that flag, or consulting the
  allowlist before the risk verdict, reopens the measured hole where
  one 'a' on a benign call waved every later `sudo`/`rm -rf` through.
- **The transcript loader is line-based and tolerant (ADR-0021)** —
  corrupt lines are skipped with a reported count, never treated as
  EOF; a compaction record after skipped lines refuses; `/clear` is a
  recorded event replayed on load. Every history mutation needs a
  matching record kind — Reset was the one that did not, and cleared
  conversations resurrected.
- **Policy resolves scope before specificity (ADR-0021)** — project
  rules beat global rules for the tools they match; sorting one merged
  list by specificity broke "a project may tighten freely".
- **The first-run trust gate covers everything a project provides
  (ADR-0023)** — instruction files, `.mcp.json`, and `.claude/skills`
  load only for trusted projects (persisted in policy.toml `trust`).
  Adding a new project-provided input channel means adding it to
  `probeProject` and gating its load — a channel outside the gate is
  the false-comfort hole the ADR exists to close. Broad roots (/, home,
  ancestors of home) confirm interactively and refuse non-interactively.
- **Sessions are per-project; legacy flat files are read in place
  (ADR-0022)** — Open/Reopen/Find take projectDir, new transcripts go
  under `sessions/projects/<escaped>/`, and flat pre-0.18 files must
  keep listing and resuming where they are. Do not add migration code
  that moves them without revisiting ADR-0022 (the operator explicitly
  chose zero file motion). E2E and drills set `GEMAGENT_STATE_DIR` to a
  scratch tree — never run destructive tests against the real state
  root.
- **Memory writes are the trust boundary (ADR-0020)** — `save_memory` /
  `delete_memory` stay Mutating and `risk.Classify` keeps them at
  Review, never Safe: a persisted memory reappears in every later
  session's prompt, so it is a persistence vector for injected
  instructions. The injected section is framed as agent-recorded
  background, not instructions; do not promote it to the AGENTS.md trust
  tier. Memory lives under `~/.local/state/gem-agent/memory/` — never in
  the project tree, and the lossy path-escape is guarded by the
  `.project` marker (a mismatch skips the directory; misattribution
  would be worse than not loading).
- **A `/settings` MCP toggle reconnects ONE server** (`reconnectMCPServer`,
  cmd/mcp.go): the store's `reloadMCP(server)` removes exactly the
  registry names that server's attach recorded (`inv.registered` — not
  by prefix: `foo__bar` shares `foo`'s prefix, and a long name is
  truncated past it), then re-lists a running client (no respawn),
  closes one that is now excluded, or starts one that is now allowed —
  and re-runs the stale-entry check against the whole inventory.
  `mcpInventory` therefore carries what a single reconnect needs from the
  files (`configs`, `configured`, `complete`, `summary`, `registered`). The whole-set
  path (`reconnectMCP`) is `/mcp reload` and `/clear` only. Reconnecting
  everything on a toggle respawned 25 processes inside the Bubble Tea
  update loop; the keys typed meanwhile queued behind it (field report,
  post-v0.72.0).
- **The footer's `ctx`/`cache` gauge is a mirror.** It follows each
  round's `Usage` message and is reset on the `/clear` command word in
  `internal/tui/model.go` — the shared slash handler empties the
  conversation but cannot see the model (the same shape as the `/auto`
  marker). A new slash command that empties the conversation must reset
  it the same way; a third such case is the signal to make the handler
  declare its effect instead of matching command words.
