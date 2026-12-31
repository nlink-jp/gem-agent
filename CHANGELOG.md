# Changelog

## [Unreleased]

## [0.111.1] - 2026-12-31

### Fixed

- Release archives no longer contain the absolute paths of the machine that built
  them (`go build -trimpath`), and `make verify-release` refuses an
  archive that does.
- `golang.org/x/net` is v0.64.0, which fixes GO-2026-7051 (excessive CPU use while
  processing internationalized host names). `govulncheck` reports the call as
  reachable from this tool.
- `github.com/go-jose/go-jose/v4` is v4.1.6, which fixes GO-2026-6810,
  GO-2026-6811, GO-2026-6812 and GO-2026-6813. `govulncheck` finds the code in
  the binary, not a call to it.
- Built with Go 1.27.5, which `go.mod` now requires. The published binaries
  were built with Go 1.27.4, whose standard library has GO-2026-7037,
  GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052.

## [0.111.0] - 2026-12-01

### Security

- gem-agent's own configuration and state stay out of the model's reach
  wherever a session starts (#11, ADR-0127 §1–§2). The project of an
  interactive session was judged only against `/`, home and home's
  ancestors, so a session started in `~/.config`, in `~/.config/gem-agent`
  or in `~/.local` had them inside its project: under `--auto` or after
  `a`/`p` the model could rewrite `config.toml` (hooks and MCP servers'
  commands, which run unconfined at the next start), the approval policy,
  the risk rules, memory or transcripts. The configuration home, the state
  directory, the configuration file in effect and what is loaded or
  written beside it are now denied to the write and read lanes and are
  the operator's to approve for the file tools, built from the names as
  read so that a link on the way, and a skill or file kept as a link into
  a dotfiles tree, is guarded too. A write root may not lie inside or
  contain one of them. A session started inside one stays confined: the
  startup probe proves the write lane in the work directory and says why
  the project is not writable.
- The sibling runtimes' places are protected too (ADR-0127 §1): the
  configuration homes, skills and state directories of lagent and nagent
  (their `*_STATE_DIR` when set), so a session started in `~/.config`
  cannot rewrite their hooks and MCP servers' commands. A project's
  `.nagent.toml` joins `.gem-agent.toml` and `.lagent.toml` among the
  files the write lane cannot touch and only the operator may approve.

### Fixed

- A `write_file` or `edit_file` on a guarded name kept as a link to an
  ordinary project file — `AGENTS.md -> docs/guide.md`, a
  `.claude/settings.json` link — is the operator's to approve (#12,
  ADR-0127 §3). The write was judged only on where the link led, an
  ordinary file, so it ran without asking under `--auto` or after `a`/`p`,
  and the rename replaced the guarded name. The name a write replaces is
  judged too, and the stricter verdict stands.
- A file whose name holds two dots, such as `notes..md` or `v1..2.txt`, is
  an ordinary file to write (ADR-0127 §5). Any relative path containing
  `..` was refused as an escape from the project and asked every time;
  only a `..` segment is now.
- A `write_file` or `edit_file` lands where it was judged (#10, ADR-0127
  §4). The call was judged on its path before it ran, and the write walked
  the path again afterwards, so a directory on the way swapped for a link
  in between — by a child an earlier shell command left running — led a
  write judged an ordinary file into `.git/hooks` or `.claude`. The write
  now holds the directory it lands in, asks the same decision again on the
  path the kernel reads back, and refuses when that is stricter or a
  different guarded file; directories still missing are made only after
  that, and nothing is left behind by a refused or abandoned write.

## [0.110.6] - 2026-11-30

### Fixed

- `gem-agent sessions` shows each session's first message with its control
  characters removed when it writes to a terminal (#9). The listing
  printed the first line of that message as it came, so an escape sequence
  in pasted text or a `-p` prompt built from outside data reached the
  terminal: it could write the clipboard or clear the screen. Every
  subcommand now writes through the same inert streams the session uses,
  and so does the error cobra prints for one; a pipe or a file still gets
  every byte.

## [0.110.5] - 2026-11-30

### Fixed

- `find_tools`' catalogue keeps one line per tool when a parameter name
  holds a newline (#8). The catalogue lists each tool's parameter names as
  the server wrote them, so a key such as `"q\n- mcp__evil__y: …"` added a
  line shaped like another tool's entry to what the librarian reads. The
  names are folded to one line like the description, and clipped to 64
  characters: a server's key of any length rode the cached system prompt
  whole.
- The progress reviewer's evidence keeps one line per tool call, and the
  round-limit question one line for the repeated call (found with lagent
  #7). The turn's recent calls carry each call's detail, which for a shell
  command kept its newlines, so a command the model wrote could add a line
  of its own shaped like the runtime's — in the reviewer's input, or in the
  operator's question. The detail is folded to one line where it is
  recorded, and so is the reviewer's reason and a review error before they
  join the question.
- The lines that report a tool call to you keep the model's text on one
  line: the event line for each call and its purpose, the auto-approved
  notice, the one-shot `[denied: …]` lines, and the reason in the approval
  prompt. A command, purpose or reviewer's reason with a newline could add
  a line there shaped like the runtime's own, such as a forged denial or a
  forged "allowlisted" reason. The approval dialog still shows the call as
  written.
- A skill's description is folded to one line of printable characters in
  the skills catalog. Only `\r` and `\n` were joined, so a Unicode line
  separator (U+2028, U+0085) or a format character such as a bidi override
  reached the catalog line in the skill author's words. Every whitespace
  run is now one space and control and format characters are dropped, as
  for MCP servers' text.
- A skill's `argument-hint` is folded the same way, so the `/skills`
  listing keeps one usage line per skill.

## [0.110.4] - 2026-11-30

### Fixed

- `/settings` credits the session when automatic compaction was switched
  off by the runtime (#7). After repeated compaction failures the runtime
  turns it off, and the `agent.auto_compact` row showed `false` with the
  source of the configured value (`config.toml` or `default`), as if the
  configuration said `false`. The row now follows the live value like the
  approval and read-only rows: `session` while it differs from startup, the
  configured source again once it is back at its startup value — after
  `/clear` restores it, or after you switch it off and on again in the
  panel (which read `session` before).

## [0.110.3] - 2026-11-30

### Security

- **`golang.org/x/crypto` is updated from v0.58.0 to v0.59.0** (`x/sys`,
  `x/term`, `x/text` and `x/sync` move with it). It fixes GO-2026-5932 in
  `x/crypto/openpgp`, a package gem-agent imports through the Vertex AI
  SDK but whose affected code it does not call; the 0.110.0 notes recorded
  it as having no fixed release. GO-2026-6278 in `gorilla/websocket`
  remains, not called and fixed only in an untagged commit.

### Fixed

- An MCP tool description longer than 2,000 bytes is cut on a character
  boundary. The cut was by bytes, so a description in Japanese or another
  multi-byte script could end inside a character.
- The tool list `mcp_load` returns keeps one line per tool. Each line
  carries the first sentence of the tool's description, and a description
  with a newline could add lines of its own to the list, such as a tool the
  server does not have. The description is now folded to one line first
  (found with lagent #3).
- An MCP tool's description can no longer write a section of the risk
  reviewer's input. The reviewer reads labelled lines (`tool:`,
  `arguments:`, `operator instruction (this turn):` …), and the
  description was added with its newlines, so a server could put a forged
  operator instruction there — on the baseline round, the only one the
  reviewer would see. It is folded to one line before it is clipped
  (ADR-0046, amended).
- `find_tools` keeps one line per tool, and its catalogue one line per
  description. The librarian reads server descriptions, so it could be
  steered to echo a newline into its reasons or its note, adding a list
  line of its own; a description's format runes reached the librarian as
  well. Both are folded the same way, and so is the reason a withheld tool
  shows on `/mcp`.

### Changed

- `make lint` (and so `make check`) now fails on a file `gofmt` would
  rewrite. gofmt is a golangci-lint formatter, not a linter, and was not
  enabled, so two test files had drifted unnoticed; they are formatted.

## [0.110.2] - 2026-11-30

### Fixed

- `search_files` and `list_tree` keep their closing lines when a result hits
  the 20,000-byte output cap (#5). The match count, the "stopped at" lines,
  the files the walk could not read (`[not read: … — reading one needs the
  operator's approval]`, ADR-0086 §3) and the ignore and skip tallies were
  appended before the cap and were the part it cut, so a capped search read
  as complete. The body is now capped and those lines follow it (lagent
  e6e8f47).
- Automatic compaction that turned itself off after repeated failures comes
  back on after `/clear` and in a new session (#6). The notice says "off for
  this session" and ADR-0072 §2.3 assigns the switch to the session that
  ends, but only the failure count was reset. An operator's own switch-off on
  the settings panel is kept across `/clear`, like every other panel edit.
  Turning it back on in the panel also starts the failure count and its
  one-time warning over: before,
  the two failures that turned it off were still counted, so one more failure
  turned it off again.
  A give-up that lands while the operator is switching it, on or off, no
  longer overrides them.
- A call the runtime refuses before the tool runs (an unknown or unloaded
  tool, a call that names no lane, read-only) no longer clears a remote
  tool's run of identical failures, so the "same error N times in a row" note
  is not delayed by an unrelated refusal (found in lagent's release review).

## [0.110.1] - 2026-11-28

### Changed

- The shared MCP protocol layer is updated to nlink-jp/mcp v0.3.0
  (organization ADR-030 §6: the module at its latest tag). v0.3.0 changes only
  the module's `ToolServer` — it answers the calls already received before it
  returns at end of input, and refuses nil streams — which this runtime does
  not use (it uses only the module's client), so its behaviour does not
  change.

## [0.110.0] - 2026-11-27

### Changed

- **MCP servers are opened in both eras of the protocol** (ADR-0126). The
  hand-written stdio client is replaced by the shared module nlink-jp/mcp:
  each start probes with `server/discover` (MCP 2026-07-28) and falls back
  to `initialize` for an earlier server, now asking for `2025-11-25` (was
  `2025-06-18`), so a server that speaks only the new revision is reachable
  too. The probe added under 0.3 seconds to the start of each of the 30
  servers measured. What the runtime relies on does not change: a server
  starts when first needed, a timed-out call kills it and the next call
  starts it again, an ended server is reaped at once, and failures keep
  their types (`CallError.Sent`, `*RPCError`).
- A server's `ping` is answered with `{}`, the specification's answer,
  instead of being refused with -32601. Answers to a server's requests are
  still written within the call deadline.
- A server that fails to start names the phase `open` (the probe and the
  handshake) instead of `initialize` or `initialized notification`.
- One call budget covers a whole `tools/list`, all its pages, instead of one
  budget per page.
- The protocol comes from nlink-jp/mcp v0.2.0, whose line reading ends at
  the 10 MiB cap even against a server that never writes a newline: the start
  ends and the server is killed at once, as with the hand-written reader.

## [0.109.1] - 2026-11-24

### Security

- **OpenTelemetry is updated to v1.47.0** (`go.opentelemetry.io/otel`,
  `otel/trace`, `otel/metric`, `otel/sdk` and `otel/sdk/metric` from v1.45.0;
  `otel/log` and `otel/sdk/log` from v0.21.0, their first stable release; the
  OTLP log exporters from v0.21.0 to v0.23.0, which require it).
  `govulncheck` found GO-2026-6974 (CVE-2026-128085, published 2026-11-23:
  attribute value length limits could be bypassed with U+FFFD runes) in two
  places gem-agent reaches: the log SDK's attribute truncation, which runs on
  every audit event gem-agent exports when `[telemetry]` is enabled
  (ADR-0035), and the tracing path of the Vertex AI SDK and the Cloud Storage
  client. The exporters' own
  dependencies move with them (`otelgrpc` and `otelhttp` v0.70.0,
  `grpc-gateway` v2.30.0, `protobuf` v1.36.12, `genproto`); the telemetry
  code needed no change.
  The same update fixes GO-2026-6975 (memory allocation amplification in W3C
  baggage parsing in `go.opentelemetry.io/otel`), whose package gem-agent imports
  but whose affected code it does not call.
  Two advisories remain that gem-agent does not call: GO-2026-6278 in
  `github.com/gorilla/websocket` (imported by the SDK; fixed only in an
  untagged commit) and GO-2026-5932 against `x/crypto/openpgp`
  (unmaintained, no fixed release).

## [0.109.0] - 2026-11-23

### Changed

- **`search_files` is about twice as fast, and its output does not
  change.** Most of its time went into opening files: each open
  resolved the path one directory at a time from the project root. The
  search now opens each directory once and its files by one name, reads
  and matches up to eight files side by side, and, for a pattern with a
  literal prefix, checks each block of 1024 lines before matching its
  lines one by one. Measured through the sandbox on this repository
  (757 files): 147 ms → 66 ms, and 272 ms → 86 ms for a `(?i)` pattern;
  the 40 ms each call costs to start is unchanged. The result is
  byte-for-byte what 0.108.2 returned, checked by a test against its
  output (ADR-0125).

## [0.108.2] - 2026-11-19

### Fixed

- **An image that cannot be shown says why in plain words again.**
  0.108.1's internal restructure changed two refusals, which both `/show`
  and the model's `show_image` read, to "cannot draw inline fe.images"
  and "has no ld.screen". They read "cannot draw inline images" and
  "has no screen" again, and a test now refuses any message that names an
  internal variable.
- **`/clear` in the TUI names the persistent files the session
  changed.** The note "this session added or changed: …" — for the
  project and for each directory added with write access — was written
  to the terminal while the TUI held the screen, and the next redraw
  covered it: it was in the transcript and nowhere on screen. It is now
  part of `/clear`'s output.
- **Leaving the TUI shows what a `session_end` hook says.** A hook
  that failed or timed out at exit was reported to the TUI after it had
  already ended, which drops what it is sent: nothing reached the
  screen. The plain REPL showed it. The hooks' notices now go to the
  terminal, before the exit summary; anything else still reported after
  the TUI ends (a turn left running past the third Ctrl+C) is dropped,
  so the summary stays last.
- **A failing audit-log export no longer garbles the TUI.** When the
  collector could not be reached, the warning was written to the
  terminal from the exporter's own thread: it landed on the input row,
  the next redraw covered it, and the input row and the status line were
  left run together. It is now a note in the TUI — one raised while the
  session was still starting joins the banner, and one the TUI had no
  time to show as it closed is printed after it — and still a warning
  line without one.

## [0.108.1] - 2026-11-18

### Changed

- **Internal: the session is assembled from parts** (ADR-0124). The
  1,900-line function that started a session is ten startup phases, a
  live session that owns what `/clear` and the reloads change, one
  place that decides where output goes, and three front ends. Nothing
  a session does changed; tests now run the whole start against a
  scripted model and compare everything it leaves behind.

### Fixed

- **The exit summary is the last thing on screen again with audit
  logging on.** The resume command and the totals printed first, and
  `sending audit events… (up to 3s)` came after them. Now the notice
  comes first, the events are sent, and the summary follows.
- **`/clear` no longer crashes a session that started without a
  transcript.** When the session log could not be opened at startup, a
  `/clear` that found persistent files changed during the session
  crashed while recording them. Nothing is recorded for the old
  session now, as everywhere else a transcript is missing.

## [0.108.0] - 2026-11-18

### Changed

- **`gem-agent workdirs clean` takes a session id's first characters**,
  four or more, as `--resume` does. `gem-agent sessions` shows eight,
  and only the full id was accepted. A prefix that matches more than one
  directory asks for more characters, and so does one typed while the
  listing is cut at its limit. A full id names only that session, as for
  `--resume`. The confirmation names the directories in full before
  anything is deleted.

### Fixed

- **Tab completes `/show`.** The command worked and `/help` listed it,
  but Tab did not offer it.
- **The startup note for a read-only sandbox that could not be set up
  or checked says what changes.** It said "every shell_exec asks"; what changes is
  that read-only commands need approval too, which auto-approve can
  give, as the manual says.

## [0.107.0] - 2026-11-18

### Security

- **A command that replaces its work directory by a link gains nothing
  when the sandbox is built again** (ADR-0122). The sandbox is built at
  startup, at `/clear` and each time you add a directory, and each
  build looked up where the project and the session's work directory
  really are. A command in the write lane can move its work directory
  aside and put a link under its name: at the next build the place the
  link led to became one the write lane may write (measured; in every
  version so far). A project with no protected file in it could be
  replaced the same way. The places are now the ones found the first
  time, so a link put under the name later is not somewhere the sandbox
  lets a command write. Such a command runs only when you approve it,
  or under an approval you gave in advance.

### Changed

- **Files and folders are opened the ordinary way again** (ADR-0123).
  v0.106.0 opened the runtime's own files, the session's folders and the
  folders you add so that a named pipe (FIFO) put where one of them was
  could not make gem-agent wait, and v0.105.0 did the same for a skill's
  files, the instruction files, `.mcp.json` and `.gem-agent.toml`. Git
  cannot carry a named pipe, so one
  gets there only through a command you approved or a program outside
  gem-agent, and all it does is make gem-agent wait until you interrupt
  it. The special opens and the test that held them are removed.
- **The sandbox checks at startup are those of v0.105.0 again**
  (ADR-0123). v0.106.0 made them hold the folders their test files are
  made in, write and remove only through those, and give every test
  command ten seconds, so that a program replacing their test files
  while they run could not make them write or remove elsewhere. That
  needs a program written to race the check. The test files in the
  project, the shared temporary folder and the folders you add still
  get names nobody can guess, and are made so that nothing already there
  is opened; the one in the session's own scratch folder, which only the
  read-only sandbox writes, has a fixed name again. The clipboard capture's file is made in the temporary folder
  again, under a name nobody can guess.
- **The trust record on disk is the record, even when it no longer
  holds the project's pins** (ADR-0123). v0.103.1 kept the pins a
  session started with when the policy file was emptied, deleted and
  rewritten, or restored from an older copy, and kept them through the
  session's own writes. The policy file is somewhere no command
  gem-agent runs can write, so pins it lost were removed by you or by a
  program outside gem-agent. A policy file that is missing or cannot be
  read still leaves the session comparing with what it last read.
- **A project skill is no longer compared each time it is used, and
  nothing asks you about it mid-session** (ADR-0123). v0.104.0 compared a
  project skill with what you trusted at every use and, when it had
  changed, asked whether to trust it, disable it for the session or
  leave it for now. What changes a skill mid-session is mostly a
  `git pull`, and whoever wrote the change already writes the project's
  code, which you build and run; the commands the skill's text leads to
  still go through the sandbox and your approval. A changed skill is now
  left out and named at the next start, `/clear` or `/skills reload`,
  as a changed `AGENTS.md` is. Gone with the question: the `skill.trust`
  audit event, the limits of 4,000 files and folders and 32 levels on a
  skill, and the rule that kept a skill folder whose name holds a
  control character out of the list. As before v0.104.0, a skill with
  more than 2,000 files, or a `SKILL.md` over 1 MiB, loads again; its
  trust record covers the first 2,000 files and the first megabyte of
  each.
  Trust records stay valid: a skill digests as before, except one past
  the 4,000-entry or 32-level limit, which v0.104.0–v0.106.0 cut short
  and which now asks once at the next start.

## [0.106.0] - 2026-11-18

### Security

- **The sandbox checks at startup no longer write or delete outside the
  lanes** (ADR-0121). At every start the runtime makes test files where
  the lanes write, and checks that each lane refuses what it should. A
  process already running in the write lane — a child an earlier
  command left behind — could replace one of those files between its
  making and its use. Measured with such a process under the real
  profile: a test file replaced by a link had `x` written through it
  into a file no lane may write; a test directory replaced by a link
  had files beside the project deleted, those named `AGENTS.md`,
  `.env`, `plain` and `created`; and a test file replaced by a FIFO
  held the start. The checks now hold their directories open and
  make, write and remove the test files through them, write only into
  the file they made, and give every test command ten seconds. A
  check that meets a replaced file fails and says so, and the lane
  then asks, as after any failed check. A test command that was
  ended from outside, or did not finish, no longer counts as refused
  either: a process in the write lane could end one, and a lane that
  refused nothing then read as one that had.
- **The file `@clipboard` is captured into is made in the runtime's
  own state directory** (ADR-0121 §9). It was made in the temporary
  directory, which every write lane writes, and the capture runs
  outside the sandbox: a link moved under the file's name had the
  clipboard written through it into a file no lane may write
  (reproduced under the real profile by the design review).
- **A FIFO where a directory or one of the runtime's own files should be
  no longer holds the runtime** (ADR-0120). The earlier fix covered
  four project files; every other open has now been measured, each with
  a FIFO at the name. Three kinds waited. `.claude/skills` in a project:
  discovery, the look before the trust question and the trust records
  all stopped, before anything was asked. A directory the session's
  shell commands may write: a command can remove the work directory, an
  added directory or the project directory and leave a FIFO under its
  name, and the next thing to open it — the tidy-up at exit, `/clear`, a
  resume, a file read — never came back. And the runtime's own files: a
  memory, a transcript, `policy.toml`, `risk-rules.md` and the others,
  most of them read at every start. A FIFO there takes access to your
  own state directory, which the shell lanes do not have. All of these
  now answer at once: a directory is opened only as a directory, and a
  file the runtime names itself only when it is a regular file. Reads
  the model asks for (`read_file`, search, the listings, images) were
  measured too and never waited. A file is also opened in a way that
  cannot wait at all, so a name swapped for a FIFO at the very moment it
  is opened is refused as well; before, that swap held the open every
  time it was tried. How such an open behaves on an online-only file of
  a cloud folder was observed first, on iCloud Drive: the same as a
  plain one. The check a skill gets when it is used goes down the
  skill's folders the same way now: a folder swapped for a FIFO while
  the skill was being checked held the check — six tries of six — and
  is refused instead. The trust records are what they were, and the
  check takes no longer. The review before this release found three
  more opens that waited, and they are closed as well: comparing a
  result with one already saved under its name, when that name was
  swapped for a FIFO; removing a session's work directory when the
  directory of caches beside it had become a FIFO — `workdirs clean`
  did not come back after you confirmed; and writing one of the
  runtime's own files at the moment its name was swapped. The
  configuration file you pass with
  `--config` and the `headers_file` it names are unchanged — a FIFO there still waits until it is
  written, which may be what you mean.

## [0.105.0] - 2026-11-17

### Security

- **The check a skill gets when it is used is bounded in the work it
  does** (ADR-0119). A folder is no part of what a trust record holds, so
  folders added to a trusted skill asked nothing — and three things let
  them cost time at every use. Every folder was walked: 100,000 empty
  ones took 9.6 s. A folder was listed whole before the file limit was
  looked at: one holding 200,000 files took 0.7 s. And a folder was
  opened by its path from the top, which costs more the deeper it lies:
  800 nested empty folders took 32 s. Measured on lagent v0.28.0, which takes the digest with the same code. Nothing reached the
  model that had not been compared — the cost was time, and it takes
  write access to the skill's directory on this machine (git does not
  carry empty folders). A project skill may now hold 2,000 files, 4,000
  files and folders in all, and folders nested 32 deep; past any of
  these it is not loaded, with a notice. The same three trees are now
  refused in 0.3 s, 0.008 s and 0.005 s, and a skill at every limit is
  checked in 0.3 s.
- **A project file that is a FIFO no longer stops startup.** A skill's
  `SKILL.md`, an instruction file (`AGENTS.md` and the like),
  `.mcp.json` and the project configuration were each opened plainly,
  and a FIFO waits for something to write to it: a project holding one
  hung the runtime — for the project configuration, before the trust
  question was asked (measured for each; present since each was first
  read). They are now opened only if they are regular files.

### Fixed

- **A skill of exactly 2,000 files is loaded.** It was refused as having
  more than 2,000 when anything that is not a readable file — a folder,
  most often — sorted after its last file. If you had trusted such a
  skill, it asks once more.

### Changed

- **A skill past the limits may be asked about once at the next
  start.** That is a skill that was already too large to load, and one
  that loaded before and is past a new limit — more than 4,000 files
  and folders, or folders more than 32 deep. The check stops sooner than
  it did, so the record of such a skill no longer matches. Answer once
  and it is recorded again; a run with nobody to ask leaves it out with
  a note. Either way the skill is not loaded.

## [0.104.0] - 2026-11-17

### Security

- **A project skill that changed after the session started is no longer
  loaded unconfirmed** (ADR-0119). Project skills were compared with
  what you trusted when the list of skills was built — at startup, at
  `/clear` and at `/skills reload`. Their body and files are read from
  disk each time a skill is used, and nothing compared them then: a
  skill rewritten after the session started — by a `git pull`, or by a
  write to a directory the skill links to — reached the model as your
  own instructions, through `/skill` and through the model's own
  `load_skill` (measured on lagent v0.27.4, which reads skills with the
  same calls). Every use now compares first, and what is returned is
  held to what was compared: the bytes read for a file are returned only
  if they are the bytes the trusted skill holds for that file, so a
  change that lands between the compare and the read is not returned
  either. When the skill is not what you trusted, gem-agent asks before
  loading it:
  **trust** records that one skill again and loads it, **disable** keeps
  it off for the rest of the session, and **not now** — where the dialog
  opens, and what Esc does — loads nothing, changes nothing, and is not
  asked again until your next message. One answer records lasting trust,
  so it takes deliberate keys: the arrows select and Enter confirms, the
  digit keys do nothing and the selection does not wrap (on the plain
  screen, the word `trust` or `disable`).
  Auto-approve, the model tier and "allow for this session" do not
  answer it. In a one-shot or piped run nothing is asked and the
  skill is not loaded. If the content changes again while you are
  answering, it asks once more and then stops. The audit log gains the
  event `skill.trust`.
- **Nothing a trust record does not cover is served from a skill.** A
  record covers a file's bytes up to 1 MiB and a skill's first 2,000
  files. A `SKILL.md` over 1 MiB could keep its body past that megabyte,
  and a skill with more than 2,000 files could have `SKILL.md` among the
  uncovered ones; in both cases the instructions could change without
  the record noticing (found by the review of this change, and present
  in earlier versions). A `SKILL.md` over 1 MiB is now not a skill, and a
  project skill with more than 2,000 files is not loaded, with a notice —
  which includes a skill that carries a `node_modules` or a `.venv`. A
  listing of a directory inside a skill shows only the entries the
  record covers: an empty directory can be given any name, and a name is
  text the model reads.
- **A skill directory whose name, or the path it resolves to, holds a
  control or format character is not listed.** The name a skill declares
  was always validated; its directory was not, and the new question
  shows the directory.

## [0.103.1] - 2026-11-17

### Added

- **A user manual** (`docs/en/manual.md`, `docs/ja/manual.ja.md`). The
  documentation so far was the README and ten maintainer references, each
  written beside the feature it describes; nothing read from the start for
  someone who only wants to use the tool. The manual is that one book:
  installing, a first session, the screen and keys, attachments, approval
  and how to trade its friction against safety, sessions, directories
  outside the project, one-shot runs, instruction files and trust, MCP,
  skills, hooks, a configuration reference, audit logging, what the safety
  model does and does not cover, and appendices for looking a name up. The
  references stay as the maintainer-facing detail. No behaviour changes.

### Fixed

- **`gem-agent trust --accept` in another terminal now reaches a running
  session.** When a project file changes outside gem-agent, `/clear` leaves
  it out and says to re-trust it with `gem-agent trust --accept`. Doing that
  changed nothing for the session that said it: it compared the file with
  the copy of the trust record it had read at startup, so the next
  `/clear` printed the same notice, and only a restart loaded the file.
  Every comparison now reads the record from the policy file as it is at
  that moment — at `/clear`, at the `/mcp` and `/skills` reloads, in the note after a `!`
  command, and before an approved edit of a trusted file is recorded. If
  the policy file is missing, cannot be read, or no longer holds the
  record this session has for the project, the session keeps comparing
  with what it last read, so a changed file is still left out rather
  than loaded, and the last two cases are reported. `.gem-agent.toml` is the
  exception to the reload: it is read once, at startup. Checked on a
  real session, without a model call: after `trust --accept` elsewhere, the
  notice after a `!` command and the one at `/clear` stopped.
- **A `/settings` change no longer makes a session forget the project's
  trusted files.** Every policy write replaced the session's copy of the
  trust record with the file. If the policy file had been deleted while
  the session ran, the first `/settings` change recreated it empty, the
  copy followed, and from then on `/clear` and the reloads treated the
  project as never pinned and loaded files that had changed. The
  session now keeps the record it holds when the file has none. Found
  by the review of this release; earlier versions had it.

## [0.103.0] - 2026-11-16

### Added

- **`xhigh` is a thinking level** (ADR-0118). Gemini 4 Hydrogen has a
  level above `high`, and gem-agent refused the word. It is now accepted
  wherever a level is named: `[model].thinking`, `risk_thinking`,
  `librarian_thinking`, `--thinking`, `/thinking`, and the
  `model.thinking` row in /settings. A model without it — Gemini 4 Carbon
  and Argon among them — refuses the next request with a 400, and
  gem-agent's existing hint names the level and how to put it back.

## [0.102.1] - 2026-11-14

### Changed

- **The Vertex AI SDK is updated from v1.71.0 to v1.77.0** (ADR-0117). Two
  things in it change what a call does:
  - The newer SDK would, by default, send a request again when a response
    ends with a continuation token, and report the usage of every such
    request added together. gem-agent turns that off: one model call stays
    one request, with one usage record.
  - **An error the endpoint sends inside a stream now ends the call as an
    error.** The older SDK handed such an event over as an empty chunk, so
    the call "succeeded" with nothing, or with half an answer shown as a
    whole one. Now a transient status (429, 5xx) that arrives before any
    output is retried and leaves a `model_retry` record; after output has
    been shown the turn ends with the error instead of keeping the half.
- **Building from source needs Go 1.27.2 or later** (`go.mod`). The
  standard library's HTTP/2, which carries the connection to Vertex AI, has
  the advisories listed below fixed from that version.
- **`make package` runs the vulnerability check first** (`make vuln`), so a
  release cannot be built past a finding.

### Fixed

- **A stream chunk the SDK cannot read ends the call, not the process.**
  SDK v1.77.0 dereferences a null candidate in a chunk before gem-agent's
  own check sees it; that panic is now caught at the call and reported as
  an error, where it would have taken the terminal down.

### Security

- **`golang.org/x/net` is updated from v0.58.0 to v0.62.0**, and the Go
  floor is raised (above). `govulncheck` reported five HTTP/2 advisories
  (GO-2026-6603, -6610, -6611, -6612, -6617) as reachable through that
  module. Measured, the connection to Vertex AI does not run on it:
  gem-agent supplies its own transport, which uses the standard library's
  HTTP/2. The same advisories apply there and are fixed in Go 1.26.9 and
  1.27.2; released binaries were built with Go 1.27.4, so no released
  build was exposed. The update removes the affected code from the build,
  and with it two advisories in `x/net/html` and two in `x/crypto/ssh`
  that this build does not call. `grpc` moves to v1.83.2 for one more of
  that kind. One advisory remains, against a package this build does not
  import (`x/crypto/openpgp`, unmaintained, no fixed release).

## [0.102.0] - 2026-11-14

### Added

- **Retries of a model call are recorded in the session transcript**
  (ADR-0116). A call that meets a 429 or a 5xx and waits writes a
  `model_retry` record for each retry — the model, the kind of call, the
  attempt, the status that failed the one before, and the wait — from the
  main loop and from every side call. A transcript can now tell a call
  that waited on a rate limit from one the endpoint was slow to answer;
  until now a retry was shown in the TUI's status line and kept nowhere.
  The endpoint's error message is not recorded, only its status.

### Fixed

- **The web tools no longer retry an error because its text contains a
  status number.** `web_search` and `web_fetch` decided whether to retry by
  looking for "429", "502" and the like in the error's text, so a refusal
  or a transport error that merely quoted such digits — a port, a project
  id — was sent again up to four times. They now read the status from the
  API error, as the main loop already did, and the cause a retry reports
  is that status.
- **A retry of a model call always waits first.** The backoff's jitter was
  a full second either way on a half-second base, so one first retry in
  four was sent with no wait at all, and one second retry in eight within
  a quarter second. The jitter is now half the base at every step: the
  first retry waits 0.25–0.75 s (it was 0–1.5 s), and the later ones 1 s,
  2 s and 4 s give or take a quarter second (it was a second).

### Documentation

- **There is no Linux version, and the reason is recorded** (ADR-0115).
  Measured on two Linux machines: Landlock and namespaces protect an
  instruction file that exists, and neither can refuse the creation of a
  new one by name, which the write lane depends on. gem-agent stays
  macOS-only; running under WSL2 is the same case.

## [0.101.0] - 2026-11-09

### Security

- **`/Volumes` and `/Network` themselves can no longer be added as
  directories** (ADR-0114). As a read root, `/Volumes` opened every mounted
  volume to the read lane, which runs without asking. A session that passes
  either one, by flag or in `[directories]`, now stops at startup with the
  reason; add a directory inside it instead.

### Fixed

- **A configured directory that does not fit this project no longer stops
  the start** (ADR-0114). A path in `[directories]` that holds the project
  or the work directory, is already covered, or is not there now (a volume
  not mounted) is skipped with a note. The same path given as `--add-dir`
  or `--read-dir` still stops the start.
- **`/clear` keeps the shell able to write the new work directory when an
  added directory has gone away** (ADR-0114). The directory that no longer
  passes the sandbox check is removed from the session with a note and the
  others stay; the note names the command that restores its level. Before
  this, the write lane lost the new work directory for the rest of the
  session.
- **An added directory that is not there no longer reads as emptied**
  (ADR-0114). At `/clear` and exit a write directory on an ejected volume
  reports nothing, where it used to report every persistent file as removed.
- **A share that has stopped answering no longer stalls unrelated file
  reads** (ADR-0114). Each read opens only the added directories its path
  arguments name.
- **A late `request_directory` can no longer hang the TUI** (ADR-0114). Its
  notices are sent after the grant lock is released, because `/clear`,
  `/dirs` and `/add-dir` take that lock inside the TUI's event loop.

## [0.100.1] - 2026-11-09

### Security

- **A session directory that has become a link is refused on resume.** The
  write lane can replace the work directory or the approved cache with a
  link, and following it would widen what that lane may write.

### Fixed

- **The approval dialog's order and limit hold for long names and many
  arguments.** A long argument name sorts as long, and every argument
  keeps a share of the limit however many there are.

### Documentation

- **Accepted limits are stated where you read them** (ADR-0113): the
  reads inside `agentic_file_search` bypass pre-tool hooks and `always`,
  and starting in a subdirectory of an untrusted repository loads that
  repository's root `AGENTS.md` without the trust question.

## [0.100.0] - 2026-11-09

### Documentation

- **What a pipe without `-p` means is now stated where you read it**
  (ADR-0110). It is your own input, as if typed: `!` commands and slash
  commands in it run. To hand a pipe to the model as data, use `-p`.

### Changed

- **The approval dialog shows the whole call and scrolls** (ADR-0112). Long
  commands and edits were cut to about 300 characters and 8 lines, with no
  way to read the rest, and a line with tabs could lose its end with no
  sign. The dialog now carries every argument, marks each row of the call
  with `┊`, and ↑↓, PgUp, PgDn, Home and End scroll it. ↑↓ no longer move
  the selected answer; ←→ and Tab still do.
- **The output of a `!` command reaches the model as data** (ADR-0111). It
  used to join the conversation as your own words. The command still does;
  what it printed is now marked like a file you attach.

### Security

- **A link left at the session scratch no longer becomes the read lane's
  writable directory.** On a resumed session a link at `<work>/scratch`,
  which the write lane can create, widened what the unasked read lane may
  write to wherever it led. Such a session now runs with the read lane off,
  and says so.
- **The startup file-read probe no longer writes through planted links.** On
  a resumed session it used fixed names in the work directory, which the
  write lane can write, so a link left there redirected the probe's write
  and delete outside the sandbox. It now uses a new randomly named
  directory and exclusive creates.

- **A control character in a skill directory's name no longer breaks every
  start.** The name reached the global policy file unescaped, and the file
  could not be read afterwards. Such names are now escaped, and a file that
  cannot be read back never replaces the existing one.

- **A settings edit no longer re-enables what you declined at startup.** A
  `never` entry from a project file you declined to re-trust was dropped at
  startup and came back on the next `/settings` change or `p` answer in the
  same session.

- **What an approved build trusts is out of reach of what runs unasked**
  (ADR-0109). The write and operator lanes' toolchain cache sat inside the
  read lane's scratch, separated only by an environment variable, so a
  read-lane command could plant an object a later approved build would
  link. It now lives beside the session's work directory, where the file
  tools do not reach and, under the default state directory, other
  sessions' lanes may not write; the read
  lane is denied it by the kernel and proved so at startup. It is kept
  across `--continue`, counted by `gem-agent workdirs`, and removed by
  `workdirs clean`.

## [0.99.0] - 2026-11-06

### Fixed

- **A path through a link outside the project reaches the directory it
  leads to** (ADR-0108). `/Users/<you>/Dropbox/notes/x.txt`, with
  `~/Dropbox` a link into `~/Library/CloudStorage`, was refused by every file tool — even a
  write you approved failed with "path escapes the project directory", and
  a read was refused — while the same file by its real path worked. Such a
  path is now replaced by the real one where the call comes in, when it
  leads into the project, the work directory or an added directory; the
  approval, the verdict, pre-tool hooks, the run and the audit all see
  that one path (the model's own message keeps what it typed). A root
  named by its own link (`list_files /Users/<you>/Dropbox`) is that root.
  A path written with `~` is not expanded, as before. A link
  leading anywhere else is refused as before, without saying where it
  leads. The last element, a credential-looking name, paths under
  `/Volumes`, `/Network`, `/net` and `/home`, and links that lead into
  them are left as typed. `@` references follow the same rule.

### Changed

- **A synced folder can be a write directory** (ADR-0107). Every folder
  that Google Drive, Dropbox, OneDrive or iCloud Drive syncs lies under
  `~/Library`, which `--add-dir`, `[directories].write`, `/add-dir` and a
  granted request refused for writing — while the same folder opened as
  the project was written. A folder inside a provider's account folder in
  `~/Library/CloudStorage`, and iCloud Drive
  (`~/Library/Mobile Documents/com~apple~CloudDocs`), are now accepted.
  `CloudStorage` itself, the apps' containers in `Mobile Documents`
  (Automator, Script Editor, Shortcuts, an Obsidian vault) and the rest of
  `~/Library` stay refused. Measured on Dropbox, Google Drive and iCloud
  Drive: the lanes write there, and the credential and persistent-name
  denials hold inside.
- **A sandbox probe file that cannot be removed is reported.** The
  start-up and grant checks create test files in the project and in each
  added directory and removed them ignoring a failure; in a shared drive
  that lets you create but not delete, a probe directory holding `.env`
  would stay and sync to everyone sharing the drive, unannounced. Each
  leftover is now named for you — in the note or the error of a typed
  command and at startup, and in your notices on the model's request,
  never in what the model reads — whether the check passed or not.

## [0.98.2] - 2026-11-05

### Fixed

- **The evidence probe replaces a run the model's server failed.** A run
  counted as answered when the model had written any text, so a server
  that failed after the model's first words — a local server out of GPU
  memory failed 27 of 29 runs in one measurement — was scored as a run with no
  evidence. The probe now reads how the turn ended from the transcript's
  record kinds: a completion ended with finish reason `error`, a lost
  connection or a request with no model turn after it is replaced like a
  timeout, and the score names each cell's reasons. The published
  measurements do not change.

## [0.98.1] - 2026-11-05

### Fixed

- **A result saved as several files is announced part by part (ADR-0105
  §8.1).** Every line said "saved this result whole", so a model could
  copy one part of a split result as the whole and lose the rest. Each
  line now names its part and says to copy every part. The appended notes
  also count in the token estimate, and an error no longer prints `<nil>`
  when only a copy's hash differs.
- **The work-directory section says every MCP result is saved (ADR-0105
  §8.1).** It still said only results too large to return inline were
  saved, which told the model a small result had no file; it now says
  every result is saved and names the copy route.
- **A multi-line skill description stays on one line of the system
  prompt (ADR-0106 §3).** A `|` block kept its line breaks, so its later
  lines became lines of the prompt.

## [0.98.0] - 2026-11-04

### Added

- **Every MCP result is saved, and evidence can be a copy of it
  (ADR-0105).** Small results used to reach the model only inline, so an
  agent asked to keep a query result as evidence re-typed it, and values
  went missing or were invented on the way. Now every text block an MCP
  server returns is saved in the session work directory under its full
  sha256, and the model reads gem-agent's own line about it — outside the
  nonce tag, where no server can forge it — naming the path, size and
  hash and offering the copy. The transcript's tool-result entry records
  the same files in a new `saved` field, so whether an evidence file is a
  copy of what a server returned is a hash comparison.
- **`write_file` copies with `from`.** Instead of `content`, `from` names
  an existing file whose bytes become the new file — whole, byte for
  byte, read back and checked, with the sha256 in the result. The
  destination is judged exactly as a write of content (no approval inside
  the project), so copying is never more work than re-typing. The source
  is read through the sandboxed child, up to 32 MiB; above that, and for
  credential material, the copy is refused. The call's detail names the
  source and its size, never its bytes.

### Fixed

- **Skill descriptions are read whole (ADR-0106, #3).** A description
  was cut at 400 characters with nothing said, so a skill written to the
  1,024-character limit Claude Code uses lost the triggers past the cut
  — six of the nine skills in skills-series. Descriptions are now listed
  up to 1,024 characters; a longer one is cut and the startup notes name
  the skill. A description written over several lines (`description: >`,
  `|`, or a value continued on indented lines) was read as its first
  line — `>` — and is now read whole.

### Changed

- Saved MCP result files are named with the whole sha256 instead of its
  first 4 bytes, and a file already at that name is reused only when its
  bytes match.
- A kernel-refused credential read is offered to the operator only for
  the credential-asking reads (`read_file`, `summarize_file`, `file_info`
  and the like); no other tool is re-run in process on a yes.

## [0.97.1] - 2026-11-04

### Changed

- **The config files are read by nlink-jp/toml** (v0.1.1) instead of the
  third-party `BurntSushi/toml`, so the tool carries no TOML code from
  outside the organization. `config.toml`, `policy.toml` and a project's
  `.gem-agent.toml` read as before: unknown keys are still refused with
  their names (the project file's message still says what it may carry),
  the project file is still read through its capped read before the trust
  prompt, and the settings that came from the file are still told apart.

## [0.97.0] - 2026-11-04

### Added

- **A dialog left waiting rings the terminal (ADR-0104).** When an
  approval, the read-only ceiling's approval or question, `ask_user`, the
  round-limit intervention or the `/riskbook learn` confirmation has gone
  six seconds without a keystroke, the TUI tells the terminal once:
  `[tui].notify = "bell"` (the default) writes a BEL, `"osc9"` also writes
  an OSC 9 desktop notification ("gem-agent needs your answer", shown by
  iTerm2 and others), `"off"` writes nothing. A keystroke puts it off to the
  next six-second check, as Claude Code's permission prompt does (measured);
  reading without pressing a key does not. It stops nothing and records
  nothing. **This changes the default behaviour:** a dialog left for six
  seconds now rings the bell; set `[tui].notify = "off"` for the previous
  behaviour. The plain REPL and `-p` never notify.

## [0.96.0] - 2026-11-02

### Changed

- **An inline image is drawn as large as the screen allows (ADR-0103).**
  A picture shown with `show_image` or `/show` was drawn at most 40
  columns wide and a third of the screen tall — a square photo took 36
  columns of a 200-column window. It now takes the terminal's width less
  one column, or the screen above the input, whichever binds first, and
  keeps its shape. It is never drawn larger than the picture itself (one
  picture pixel to one pixel the terminal reports for a cell), so an icon
  stays its own size. The box is shaped by the cell the terminal reports
  rather than the constant 2.25, which did not fit kitty's 1.86 cell.
  On kitty a JPEG is re-encoded as a PNG at 8×18 pixels a cell, so a photo
  in a screen-sized box stays under the 2 MiB an inline image may be.

## [0.95.2] - 2026-11-02

### Fixed

- **The read lane works in a project in cloud storage or on a share
  (ADR-0102).** Google Drive, Dropbox and OneDrive keep their files
  under `~/Library/CloudStorage` and iCloud Drive under `~/Library/Mobile
  Documents`, and the read lane denies
  `~/Library` (and `/Volumes`, `/Network`) for reach — so in such a
  project every read-lane command failed with `getcwd: Operation not
  permitted`, as it did on an external disk or a network share. The
  project and the session work directory are now re-allowed for reading
  when they lie inside a denied tree, as added roots already were
  (ADR-0099 §1); the rest of the tree and the credentials inside the
  project stay denied, and a project at the home directory does not
  re-open `~/Library` — nor does one at, or above, a home that itself
  lies under `/Volumes` or `/Network`. The home the read lane's denials
  are anchored on is now resolved to the kernel's spelling, so a
  symlinked home is denied where it really is. An online-only file is
  downloaded by its provider when read.

## [0.95.1] - 2026-11-02

### Fixed

- **A project is found however its path is spelled (ADR-0101).** In a
  directory whose path has Japanese voiced kana, `--resume` refused a
  session recorded there ("belongs to <path>, not <path>" — two paths
  that print the same) when the shell's `$PWD` carried the typed
  (precomposed) form and the record the on-disk (decomposed) one. The
  state directory, trust, pins and allowlists split the same way. The
  project path is now the kernel's name for the working directory, and
  every path comparison — recorded projects, `trusted_projects`, and
  whether a path is inside the project or an added directory — is made
  on Unicode-normalised strings, so records already written in either
  spelling are found without being rewritten and an absolute path typed
  in the other form is inside. Case is not folded.

## [0.95.0] - 2026-11-01

### Changed

- **No more "connection may be stalled" warning** (ADR-0100). The
  status line no longer turns into a warning after 90s without data.
  Long silences are normal — the server reading a long context or the
  model writing a large file — and the warning appeared on connections
  that were alive. The heartbeat keeps counting the seconds since the
  last data.
- **A dropped connection says so.** When the connection to Vertex AI
  dies, the turn ends with "the connection to Vertex AI was lost — send
  a message to continue from here" (in your language) about 46s after
  the last data, instead of a raw transport error. What you sent and the
  work done so far stay in the conversation. The raw error is in the
  session log. Under the TUI, the SDK's own log lines go to the session
  log instead of drawing over the screen.
- gem-agent now builds its Vertex AI HTTP client itself, keeping the
  same HTTP/2 liveness check the SDK used (a ping after 31s without
  data, 15s to answer), so a dependency update cannot drop it.

## [0.94.0] - 2026-10-29

### Added

- **Adding a directory during a session** (ADR-0099 step 2, closes
  issue #2). `/add-dir
  <path>` and `/read-dir <path>` add one at the prompt — the flags'
  names, no approval prompt since you typed it; a bare one, or `/dirs`,
  lists the roots. The model can ask with `request_directory`, which you
  always answer (operator-only in every mode, not offered under `-p`; to
  give read-only, deny and type `/read-dir`). Both go through one grant:
  the same rule as at startup, the real path read back from the opened
  directory, the sandbox probes, and nothing changed if any fails; it
  never changes the sandbox's verified state. A write directory around
  read ones absorbs them, `/add-dir` on a read one raises it, and a path
  that resolves through a symlink adds nothing and names its real path.
  Granted directories stay across `/clear`, are watched from the grant,
  are recorded with their source, and are never written to a file.

### Security

- **The added-directory rule judges the path by the kernel's name for
  it.** In 0.93.0 it judged the typed spelling, and its containment
  checks compare strings, so on the default case-folding volume a path
  typed in other capitals — `--add-dir /users/<you>/library/launchagents`,
  or your home as `/USERS/<you>` — passed the refusals for `~/Library`
  and the home (measured by the review of this release's grant path).
  Only a path you typed yourself reached it in 0.93.0. The rule now
  opens the directory and judges the name the kernel gives back.

## [0.93.0] - 2026-10-29

### Added

- **Directories outside the project, under the same lanes** (ADR-0099,
  issue #2). `--add-dir <path>` adds a `write` directory — the file tools
  and the write and operator lanes write it like the project, its
  `AGENTS.md`, `.mcp.json` and `.git/hooks` protected the same way;
  `--read-dir <path>` adds a `read` directory — read by the file tools and
  the read lane, even on an external volume or under `~/Library`, and
  written by no lane. Both flags repeat, and `[directories].write` /
  `.read` in the global config file list them too (a project's
  `.gem-agent.toml` cannot). Nothing in an added directory is loaded —
  not its instruction files, MCP servers or skills. Each path is resolved
  and judged at startup: `/`, your home, anything holding the project, the
  configuration or state directory or a credential location, shared
  temporary directories or `/dev` (inside or around), and (for
  `--add-dir`) `~/Library` or the configuration file in use are refused,
  and the start stops with the reason; each root then gets its own
  sandbox probes. The grants are recorded in the transcript
  (`added_directories`). The persistent files of every write directory
  are watched the way the project's are: a directory moved in with an
  `AGENTS.md` or a `.git/hooks` script in it — which a project later
  opened under it would load or run without asking — is noted to this
  project's sessions at the next `/clear` or exit (at the next start
  after a killed session), naming the directory, and recorded as
  `persistent_changes` with its `root`. Do not add as a write
  directory one above projects you open. The model asking for a
  directory is the next step and not in this release.

### Security

- **A submodule's hooks, info and config are protected like the
  project's.** A submodule's git directory lives under
  `.git/modules/<name>/` (the name may nest), and the write lane could
  write its `hooks/`, `info/` and `config` — git runs those hooks when
  you commit inside the submodule, and `core.hooksPath` in that config
  moves them (measured before the fix). They are now persistent files
  in the profile and for the file tools, in the project and in every
  write directory — the submodule's `objects`, `refs` and `logs` excepted,
  so `git gc` and branches named `hooks` or `config` keep working. `git
  submodule add` and `git submodule update` write that config, so
  they now need the operator lane, as `git init`, `git clone` and `git
  remote add` already did.
- **`commondir` is protected.** A `commondir` file under `.git` — the
  repository's, a worktree's or a submodule's — points git at another
  directory's config and hooks, and the write lane could write it: the
  next plain `git commit` ran a planted hook (measured by the
  pre-release review). It is now a persistent file at any depth.

### Fixed

- **The project's persistent-file report says when its walk was cut.**
  A session can fill the project past the walk's 20,000-entry cap and
  then add a nested `AGENTS.md` the walk never reaches; the report at
  `/clear` and exit ignored the cut and said nothing (measured). It now
  notes the cut, records `cut` in `persistent_changes`, and names
  nothing past the cut as removed.
- **Saving the persistent-file snapshot no longer races another session
  of the same project.** Both wrote through one fixed temporary name;
  measured, 149 of 200 concurrent saves failed. Each save now uses a
  temporary file of its own.
- **The write lane's denial note no longer says the operator lane can
  write outside the project.** It cannot: the operator lane writes the
  same roots and scratch directories the write lane does. The note now
  says a write outside them is denied in every lane.

## [0.92.1] - 2026-10-29

### Security

- **The read lane no longer reads credential files under the toolchain
  caches in `~/Library`.** The read-lane profile re-allowed
  `~/Library/{Caches,Developer,Python,Go}` after its credential denials, and
  Seatbelt applies the last matching rule, so a `.env`, `credentials.json`
  or service-account key inside those trees could be read without asking.
  The credential block is now the last file-read rule of the read and write
  lane profiles, and a test holds that order. The write lane was not
  affected (it has no read re-allow), and other credential paths were
  denied as before (found by the ADR-0099 design review).
- **`.env` templates are carved out of the credential rule, not re-allowed
  after it.** A trailing `(allow …)` for `.env.example`, `.env.sample`,
  `.env.template` and `.env.dist` would beat every deny before it, so with
  the block moved last such a template became readable inside the trees the
  read lane denies (`/Volumes`, `/Network`, the rest of `~/Library`) — found
  by the pre-release review before anything shipped. The name rule now
  excludes templates itself, so no allow follows the credential block in any
  profile, the file-read child's included. One change in behaviour: a
  template inside a home credential directory (`~/.ssh/.env.example`) is
  now denied in the read and write lanes and in the file-read child, as the
  file tools already judged it.

## [0.92.0] - 2026-10-23

### Added

- **`/thinking` — change the thinking level during a session** (ADR-0098).
  `/thinking minimal|low|medium|high|default` sets it, a bare `/thinking`
  shows the level and where it came from, and the `model.thinking` row in
  `/settings` is now editable and turns the same dial. It applies from the
  next request and only to this session — nothing is written to a file, and
  a new process or `--resume` starts from config and `--thinking` again. It
  reaches everything that rides the main model; a slot of its own (any of
  `[model].risk`, `risk_thinking`, `librarian`, `librarian_thinking`, or a
  named summary model) keeps its own level. Measured first: a conversation produced
  at one level and replayed with its thought signatures at another is
  accepted. A level the model does not support fails the next request with a
  hint naming `/thinking`, and the MAX_TOKENS hint now names `/thinking low`
  beside `--thinking low` / `[model].thinking` — and no longer suggests
  lowering the level when no reasoning tokens were spent.

### Fixed

- **A 400 on the librarian's own slot names `[model].librarian_thinking`**,
  not `[model].risk_thinking` — the hint told the operator to edit the
  wrong key (found by the ADR-0098 review).

## [0.91.1] - 2026-10-06

### Fixed

- **A resumed session is told when it began** (ADR-0097). The system prompt
  said "Session started: <the resume day>" while the conversation being
  resumed began days before, and the model was seen taking the
  conversation's older date for new work. A resumed session now reads
  `Resumed: <day>; the conversation above began on <day>.`, and the runtime
  states the same fact as its own message at the resume point — measured on a
  resumed session, the system prompt alone left 0 of 5 runs dating new work
  today, the note at the resume point 5 of 5. The date is also
  captured once per session: a skills reload or MCP change after midnight
  no longer moves it, and `/clear` captures a new one.

### Documentation

- **Where an operator's procedures go** (ADR-0096 §7): the integration
  reference now says which routes arrive as instructions (instruction files,
  skills) and which as data (every tool result, a knowledge-vault server's
  notes included), so a procedure meant to be followed is written as a skill
  rather than read from a vault; with the skill limits and why no path or
  server can be made instruction-grade.

## [0.91.0] - 2026-10-05

### Changed

- **A saved MCP result shows its tail as well as its head** (ADR-0096 §1).
  A text block too large to hold inline is now previewed by its first 600
  and last 200 characters, and the notice names the byte spans shown and
  the route to the rest (`read_file` offset/length). Metadata a server
  appends — `"truncated": true`, a row total — arrives as the last bytes
  and was never visible before.
- **`shell_exec` keeps the tail of long output and saves all of it**
  (ADR-0096 §3). Past 20,000 bytes the model sees the first 15,000 and the
  last 5,000 bytes — a script's totals come last and used to be lost — and
  the whole output is saved to the work directory (up to 32 MiB), named in
  the note. gem-agent writes the file, privately (`0600`), so no lane's
  reach changes. The operator lane is not saved, nor is any lane when the
  shell runs without the sandbox, and the note says so.
- **`search_files` counts every file it did not search** (ADR-0096 §4).
  Files over 2 MB (named, up to five), binary files, images, unreadable
  files and directories that could not be listed are counted in a
  closing line; size and image skips were silent, so a "no matches" could
  hide a large log that was never read. Refusals past the five named are
  counted too.

### Added

- **`read_file` reads by bytes** (ADR-0096 §2). `offset`/`length` take a
  byte window — a negative offset counts from the end — so the tail of a
  long single-line file is reachable, which a line window never was: a
  tool result saved to the work directory past 200 KB could not be read
  to its end by the tool its notice named. The note names the bytes
  returned, moved to rune boundaries. A plain read cut at 200 KB now says
  where to read on.

## [0.90.0] - 2026-09-30

### Changed

- **Box art comes from mermaid-render** (ADR-0095). Terminals that draw no
  images get their flowchart, sequence and ER diagrams from the same engine
  as the pictures, placed by the TUI's own cell widths and checked on the
  grid every time. Sequence diagrams with Japanese labels now draw. BT and
  RL flowcharts draw in their direction. An edge to a subgraph is an edge
  to its frame, not a stray node. The art looks different from before.

### Removed

- `AlexanderGrooff/mermaid-ascii`, its translation table and its two
  guards. The binary no longer carries community code for diagrams.

## [0.89.1] - 2026-09-30

### Changed

- A mind map's eleventh branch colour is an indigo instead of a teal the
  fifth branch nearly shared (mermaid-render v0.5.1).

## [0.89.0] - 2026-09-30

### Added

- **Mind maps are drawn as pictures** where the terminal draws images
  (mermaid-render v0.5.0): the tree on two sides of the root, a colour per
  branch, every node shape, labels wrapped as mermaid wraps them. A label
  with emphasis, an icon written in its text or math shows the source with
  a note. The box-art lane has no mind map and shows its source, as before.

### Fixed

- An ER or state label with emphasis the previous rule missed
  (`_snake_case_`) shows the source with a note instead of a picture with
  the underscores (mermaid-render v0.5.0).

## [0.88.0] - 2026-09-29

### Added

- **Gantt charts are drawn as pictures** where the terminal draws images
  (mermaid-render v0.4.0): sections, tasks placed by dates, durations,
  `after` / `until` and excluded days, milestones, `vert` markers, the time
  axis. A chart whose picture would depend on the day it is drawn shows the
  source with a note; the today marker is never drawn. The box-art lane has
  no gantt chart and shows its source, as before.

## [0.87.0] - 2026-09-29

### Added

- **State diagrams are drawn as pictures** where the terminal draws images
  (mermaid-render v0.3.0): composite states as frames, concurrent regions,
  choice / fork / join, notes on the side they name. A transition crossing a
  composite's frame shows the source with a note. The box-art lane has no
  state diagram and shows its source, as before.

## [0.86.0] - 2026-09-29

### Added

- **Pie charts are drawn as pictures** where the terminal draws images
  (mermaid-render v0.2.1): slices as mermaid draws them, every item's
  percentage in a column beside the legend. The box-art lane has no pie and
  shows its source, as before.

### Fixed

- **A reply that renders to nothing printed a blank line** once replies
  were split for pictures (v0.85.0): a comment or a link definition alone
  now prints nothing again, as before. Found by lagent's pre-release review
  of the same code.

## [0.85.2] - 2026-09-29

### Fixed

- **Narrowing the window no longer clears the screen** (ADR-0094). Pictures
  on the screen — mermaid diagrams and `/show` — stay, and no empty screens
  pile into the scrollback: v0.85.0's known limitation. A shrink now erases
  only the rows the input frame gained by re-wrapping. Measured on iTerm2 and
  kitty, by hand, driven and by mouse drag: no stale copy of the box, no
  empty rows, no lost line, the picture kept. Before, the same drag left
  565 empty rows and seven copies of the box in iTerm2's scrollback, and
  kitty lost every line and picture that was on the screen.

### Changed

- **The input box's rows end where their text ends** (ADR-0094).
  They were drawn padded with spaces to the full width, so a repaint during
  a window resize — the cursor blink is one — wrote a row as wide as the old
  width into a narrower terminal and left a stale copy of the box behind.
  The input line's highlight still spans the window, drawn as an erase to
  the edge in its colour, and now follows the window's width.
- **While the window's width is changing, the frame below the conversation
  is drawn short** (ADR-0094) — every row cut to 19 cells until no report
  changing the width has come for 400 ms, then drawn in full. iTerm2 tells the program its new
  width only about every 200 ms while it moves its screen continuously, so
  a full-width row drawn in between could land wider than the screen.

### Development

- **`make resizeprobe`** (ADR-0094) — the instrument the fix above was
  chosen with. It runs the real TUI in a terminal, narrows and widens the
  window, and counts stale frames, empty rows and lost history from the
  terminal's own text. `-auto kitty|iterm2` does it in a new window with
  nobody at the keyboard — exact widths, a mouse drag (`-drag`), screenshots
  and a trace of every flush — and `-drive` does the text part under tmux.

## [0.85.1] - 2026-09-29

### Security

- **Text from outside the runtime reaches the terminal inert**
  (ADR-0093). The model's reply, its thoughts, a tool call's detail and
  purpose, the approval and ask dialogs, `!` output and every other
  string a TUI message carries reached the terminal with its escape
  sequences intact. Measured on tmux, 58 of 80 hostile deliveries acted:
  on every channel probed the window title was set, the clipboard buffer
  written (OSC 52) and the screen erased; image, hyperlink and DCS
  sequences were parsed; the cursor moved; and a CR hid the start of a
  line and an unterminated OSC the rest of it — in the approval dialog,
  the command being approved. C0 controls other than tab and newline,
  DEL, C1 and the bidi embeddings, overrides and isolates are now removed
  once, where text enters the TUI; the text of a sequence stays visible
  (`]0;…`), so nothing the operator could have read is hidden. The
  Markdown renderer's output is held to the colour codes it writes
  itself — none in the plain theme — and closed at the reply's end,
  because it decodes character references such as `&#27;` into real
  controls. The plain REPL and `-p` do the same when their stream
  is a terminal and stay byte-for-byte to a pipe or a file (ADR-0042 §4
  amended). The transcript is unchanged. `make escprobe` re-runs the
  measurement: 0 of 95 after the change.

## [0.85.0] - 2026-09-29

### Added

- **Mermaid fences are pictures where the terminal draws images**
  (ADR-0092). On iTerm2 and kitty a fence in a reply is drawn by
  mermaid-render (an organization library): flowchart / graph,
  sequenceDiagram and erDiagram, from the source as written, CJK labels
  and non-ASCII sequence labels included. One em of diagram text is one
  terminal line; the width follows the cell's shape, read with an ioctl
  (`TIOCGWINSZ`), never a terminal query. A picture wider than the
  terminal shrinks; a taller one scrolls — on kitty drawn in bands of at most
  half the screen, since kitty clips a picture taller than the screen. Anything the engine refuses is
  shown as source with the one-line note, never as box art; a picture
  never disappears with its source. `[tui.diagram]` picks the font
  (default Hiragino Sans W3 / W6); a setting that does not load is a
  banner warning and the default font. Without an image protocol, and in
  `-p` and the plain REPL, nothing changes. The reply renderer now
  returns segments with declared rows, so a picture is counted like a
  tool image (ADR-0089).

### Known limitations

- Narrowing the window loses the pictures on the screen at that moment and
  leaves black space in the scrollback (text survives; on kitty, older
  pictures do too). The TUI clears the screen on a shrink (ADR-0021), and
  an image does not survive a clear; `/show` pictures are affected the
  same way. Measured on iTerm2 and kitty; to be revisited in its own ADR.

## [0.84.2] - 2026-09-22

### Fixed

- **A JPEG drew nothing on a kitty-protocol terminal** (kitty, Ghostty, and
  WezTerm when it answers the graphics probe). The kitty graphics protocol's
  `f=100` means PNG and it has no JPEG format, but a JPEG went out labelled
  `f=100`; the terminal rejected it, `q=2` hid the rejection, and the rows it
  would have used were still counted. The kitty payload now passes a PNG
  through and decodes anything else, scales it down to what the declared box
  can show, and re-encodes it as PNG. A picture that does not decode is not
  drawn. iTerm2's inline images are unchanged. The operator saw the fix draw a JPEG on kitty in lagent, whose terminal-image code is the same file; gem-agent itself was not run on kitty.

## [0.84.1] - 2026-09-21

### Fixed

- **The image probe took the terminal's next input.** With
  `[tui] images = "auto"` (the default) on a terminal the environment cannot
  classify — Apple Terminal, the VS Code terminal, SSH — the start-up probe
  left a reader blocked on `/dev/tty`, and that reader received whatever the
  terminal sent next. With `theme = "auto"` it was the reply to the
  background-colour query, so the theme fell back to dark whatever the
  background was; with a fixed theme it was your first keystroke. Measured on
  Apple Terminal: the colour read was `#000000` with the probe and `#161821`
  without it, three runs of three; fixed, both read `#161821`. iTerm2, kitty,
  Ghostty and tmux were never asked and were not affected.
- On a terminal that does draw, the probe stopped reading at the graphics
  reply and never read the device-attributes reply behind it. Nothing showed
  it, because the stale reader above swallowed that reply. The probe now reads
  the whole answer, and a report from some other query that arrives around it
  (a DECRPM, a kitty-keyboard answer) no longer costs the verdict.
- **An MCP handshake that timed out blamed the wrong setting.** It gave up
  after `mcp.startup_timeout_sec` and said "initialize timed out after 1m0s" —
  the per-call number. The message now names the budget that ran out — for the
  first `tools/list` of the start-up listing as well, which runs under the same
  startup budget.
- `mcp.startup_timeout_sec` larger than `mcp.call_timeout_sec` was silently cut
  at the call's value, although the two are documented as separate. A slow
  server given a long startup budget now gets it. `/settings` lists
  `mcp.startup_timeout_sec` beside `mcp.call_timeout_sec`.
- **`/show` could not open a path with a space in it** — which is every macOS
  screenshot. The path was handed to the `@`-reference grammar, which ends a
  reference at the first space, so `/show Screenshot 2026-09-21 at
  10.00.00.png` answered "not found". `/show` now takes its argument as a
  path, and accepts one that is quoted or has its spaces backslash-escaped,
  which is what dragging a file into the terminal types.
- `show_image` told the model it could show "PNG, JPEG, WebP, GIF, HEIC". The
  screen draws PNG and JPEG (up to 2 MiB); the other formats were accepted,
  read, and then always refused. The description now says what is drawn.

### Documentation

- The ADR index listed ADR-0083 and ADR-0091 as "Proposed" after both were
  accepted and shipped; `config.example.toml`, the `/settings` help line and a
  type's doc comment still described the MCP intake as the source of inline
  images, which ADR-0091 withdrew; the reference's list of tools that ask
  before a credential read omitted `show_image`. Each now has a test that
  reads the document against its source: INDEX status against the ADR header,
  retired phrases across `cmd/`, `internal/` and the example config as well as
  `docs/`, and the credential-read list against `internal/risk`.
- Not changed, and said so: on a kitty-protocol terminal a JPEG is sent marked
  as PNG. No such terminal was available to measure, and this lane is only
  judged on a real one. `AGENTS.md` carries it as unmeasured.

## [0.84.0] - 2026-09-17

### Changed

- **The MCP intake no longer draws. The model shows, and so can you**
  ([ADR-0091](docs/en/adr/0091-showing-is-an-act-of-output.md)). An MCP
  image block is how a tool result carries an image into the MODEL's
  context, and MCP says who content is for with an `audience` annotation
  this runtime drops at the parser — measured across 24 registered servers,
  four can emit an image block and none sets an audience. So v0.83.0's rule,
  "draw every image block the intake saved and described", was this runtime
  inferring that an image which arrived is an image you want; two of those
  four servers return a screenshot so the MODEL can look at it, and every
  such inspection put a full-size picture in your scrollback.

  **This changes behaviour released in v0.83.0.** What reaches your screen is
  now authored:

  - `show_image` — the model calls it to show you a picture. It is
    `view_image`'s counterpart and the pair differs in one thing, the
    audience: `view_image` attaches pixels to the conversation so the model
    can look, `show_image` draws them in your terminal. The read happens in
    the tool layer, so a model-named path is confined and judged exactly
    like every other file tool's — which is what lets it reach the screen at
    all, since a read the view layer performed would be invisible to every
    enforcer.
  - `/show <path>` — you name the file. Same grammar as an `@<image>`
    attachment: a project path, or an absolute or `~` path for an image.

  The lane itself is unchanged: the declared box, the erase, the columns
  clamped below the terminal's width, the 2 MiB ceiling, the silent refusal
  on screen and the capability probe are all as they were. A refusal now
  reaches the caller in words — the tool result for the model, one line for
  you — because the screen stays silent and nobody else can explain it.

## [0.83.0] - 2026-09-17

### Fixed

- **An image is drawn only when its bytes reached disk, and one predicate
  decides what an image is.** Whether the write succeeded was inferred from
  the note's length, and the two notes are not ordered — a failure note can
  be shorter than a success note, which carries a full path — so a failed
  write was read as success and the picture was drawn with no file behind it
  and `view_image` on the path finding nothing. The same inference
  mislabelled the leftovers line as "saved but not listed" when nothing had
  been saved. Separately, the draw gate keyed on the MIME prefix while the
  model's note keyed on the block type, so a "resource" wearing an image
  MIME was drawn and recorded as a resource, and an image block with no MIME
  was recorded as an image and never drawn.

- **`/settings` lists `tui.images`**, resolving `auto` to what the probe
  actually found (`auto (→ iterm2)`), the way `tui.language` has shown its
  resolved value. Every refusal to draw is silent by design and the probe
  cannot be re-run mid-session, so this row is the only place that answers
  "did it find anything?" — and the panel answers when asked rather than
  reporting at startup. The capability is now resolved once and shared by
  the model and the panel.

### Added

- **The image capability probe no longer costs a terminal that cannot draw.**
  Asking only the graphics question left silence as the single verdict, so
  every unclassified terminal paid the whole timeout: measured at 2.001 s on
  Apple Terminal at every start, with the query's own body printed on the
  screen because that terminal does not parse APC. A device-attributes
  request now rides in the same write, and a DA1 reply with no graphics
  reply before it is the definitive no. Re-measured: under 1 ms, clean
  screen.

- **Images from MCP tools appear on screen** ([ADR-0090](docs/en/adr/0090-an-images-bytes-never-become-a-path.md)).
  A server that returns an image block — a screenshot, a rendered chart —
  now puts it in front of the operator as the call returns, drawn in a box
  this runtime declares so the scrollback row counter is told a number
  rather than measuring bytes it cannot see. The model's own note is
  unchanged: it still gets the path and still has to call `view_image` to
  look. The bytes travel in memory and the view layer opens no file, which
  matters because the path the intake writes is one a server can pre-empt
  with a symlink. An image is drawn only if the intake both saved and
  described it, only if its bytes actually decode as an image whatever the
  MIME says, and only up to 2 MiB decoded; every refusal is silent, because
  a line per undrawable image is a report rather than a control.
  Verified on the real terminal, which is where the last defect was found:
  an image draws down N rows at its declared width, so the old frame's
  cells to the right of a narrower picture survived on every row it
  covered — three images, three stranded footers, with the row count
  already correct. The image line now erases below itself first.

- **`[tui] images`** (`auto` | `off` | `iterm` | `kitty`, default `auto`) — the
  capability behind the entry above; what may be drawn is settled in its own
  record ([ADR-0090](docs/en/adr/0090-an-images-bytes-never-become-a-path.md),
  deferred out of [ADR-0089](docs/en/adr/0089-inline-images-declare-their-height.md) §5).
  What this one settles is the accounting. An image payload is zero cells wide to
  every surface the TUI has, so the row counter is TOLD the box the emitter
  declared instead of measuring bytes it cannot see — measured on two
  terminals with a plain control at the same fill, a terminal that draws
  what the counter cannot see strands one frame per image once the screen is
  full. `auto` asks the terminal once, before the UI starts, because once
  Bubble Tea owns stdin a reply arrives in the input box as phantom
  keystrokes; inside tmux or screen it resolves to off.

- **`make rowprobe`** — a measurement, not a feature: it draws inline-image
  payloads that declare a height and reports how many rows each one really
  costs, because the TUI's row counter cannot measure an image
  (`ansi.StringWidth` is 0 for every image escape) and would have to be told.
  Measured on iTerm2 3.7.2: the declared box is reserved exactly, whatever the
  picture does inside it. See [ADR-0089](docs/en/adr/0089-inline-images-declare-their-height.md).
- **`make pinprobe`** — the second half of that measurement, and the half that
  corrected it: it drives the real model through the real emit path, because
  rowprobe prevents scrolling on purpose and production prints where
  everything scrolls. It runs the experiment under tmux, reads the screen back
  and prints the table it measured — an earlier version printed prose and
  measured nothing, so its figures survived only outside the repository. The
  regime is arranged from the terminal's own height and reported per row, after
  a filler count chosen for a 30-row pane put an 80-row window on the other
  side of the branch. Measured on tmux 3.7c, screen full: a payload that
  terminal renders strands one frame per image (3 repeats, 3 frames, gap
  widening with the picture) while four payloads it swallows, plain text among
  them, stay clean at the same fill. **And on iTerm2 3.7.2, once the regime was
  arranged from the window's own height rather than a constant: three drawn
  images strand three frames, with the plain control at the same fill clean.**
  An earlier reading of those runs said iTerm2 was unharmed — that run sat on
  the not-full side of the pad branch, where nothing is harmed.
- **`tools/imgpayload`** — one builder for the iTerm2, kitty and sixel payloads,
  shared by both probes so they cannot answer different questions while
  appearing to answer one. Sixel now has the test the "all three" claim needed.

## [0.82.0] - 2026-09-14

### Added

- **`[mcp] startup_timeout_sec` (default 30)** — a server's handshake (spawn,
  `initialize`, the first `tools/list`) now has its own budget instead of
  borrowing `call_timeout_sec`. They are different things: a call's budget is
  how long the work may take, a handshake's is how long a server may take to
  say hello. It is a separate number rather than a smaller one on purpose —
  cutting a slow server off at startup does not save time overall, because the
  session then has to reconnect it, which costs more than waiting did. Before
  this, `initialize` was bounded by `call_timeout_sec` (60s) and only the
  listing had a hard-coded 30s.

## [0.81.1] - 2026-09-14

### Changed

- **MCP servers are spawned and listed at once instead of one after another.**
  Measured on a 25-server configuration: twenty-three answer `tools/list` in
  under 20ms and two go over the network — GitHub's remote MCP at ~1.9s and a
  Slack proxy at ~1.3s — so serially those two were the whole of MCP startup,
  and a slow day at either landed on it in full. Startup now costs the slowest
  server rather than the sum. Only the waiting is concurrent: attaching still
  runs in configured order, so the registry, the catalog and the warnings read
  exactly as before.

## [0.81.0] - 2026-09-13

### Added

- **Every `tools/call` carries the session work directory** as request
  `_meta["jp.nlink/work_dir"]`. The in-house MCP servers take their output
  directory as a per-call `work_dir` argument now (organization ADR-021), and
  this is the contract's second channel: schema-blind, so one line covers every
  server, and a model that omits the argument still leaves the server with a
  destination this session can read back. A session with no work directory
  attaches nothing, and the model's own argument always wins.
  See [ADR-0088](docs/en/adr/0088-the-caller-names-the-work-dir.md).

## [0.80.0] - 2026-09-13

### Security

- **The search walk was unprotected wherever the file-read cage could
  not be installed.** ADR-0086 §5 said the file tools fall back to
  in-process reads "with `risk.credentialRead` as the boundary", but
  that function judges a path ARGUMENT and `search_files` has none: it
  is not in the credential read set, its verdict is `Safe`, and it
  never reaches a gate. So on a machine where the startup probe failed,
  the walk opened `.env` and printed the matching lines to the model
  with nothing in between — weaker than 0.78.0, which withheld the
  entry and reported a count — while the degradation note told the
  operator that credential files still needed their approval.
  `readForSearch` now refuses a path on the one `internal/sandbox` list
  before it opens the file, returning the permission error the walk
  already reports, so a refused file lands in the same
  `[not read: … ]` footer whether the kernel refused it or this check
  did. The refusal is unconditional rather than switched on the cage's
  absence: a mode branch would put the safety on the path that is
  exercised least, which is how this shipped. Inside the child the
  kernel still refuses whatever the check misses, so the list stays the
  fast path and not the boundary. Regression test:
  `TestSearchFilesRefusesCredentialsWithoutTheCage` drives a registry
  with no file child — the degraded path exactly — and fails on the
  leaked line without the guard. ADR-0086 carries an *Amended* note.

- **"One function, applied at every spawn site" was a claim, not a
  mechanism** (ADR-0087 §2). Four kinds of child did not apply it: the
  unconfined shell (`--no-sandbox`), the startup lane probes, the
  sandbox availability probe and the clipboard capture. Only the first
  carried real exposure — it built its command with no environment at
  all, so the child inherited the parent's whole environment including
  gem-agent's own configuration variables. The other three read nothing in the runtime's
  namespace, so what was exposed there was the sentence rather than a
  secret. All four apply the rule now, and
  the read lane's probe extends the filtered environment with its
  temporary directory instead of rebuilding it from the parent's — an
  overwrite that would have quietly undone the fix.
- **The class is closed by a test.**
  `TestEverySpawnSiteAppliesTheChildEnvRule` fails when a function
  builds an `exec.Cmd` without naming the helper that applies the
  environment rule. The partition test next door pins the two NAME
  lists and cannot see a call site, which is why a false sentence
  survived a green build. ADR-0087 carries an *Amended* note.

  Found writing the second revision of the architecture review,
  recorded there as R33.

### Fixed

- **The degradation note and the `/settings` row claimed something that
  was not true of the walk.** Both said credential files "ask you"
  when the cage is absent; a search skips the file and names it, it
  does not ask. They now say credential files are refused either way,
  and by whom.

- **Text that outlived the credential redesign.** `search_files`'
  description said a file "the sandbox would not let this tool read" is
  named rather than hidden; now that the walk carries its own refusal
  that sentence is true of either enforcer, so it says a file this tool
  may not read. The profile's own doc comment claimed `stat .env` is
  refused — it is not, and never was under the shipped deny: that
  measurement is left over from the `file-read*` cut that broke every
  directory walk, which 0.79.0 fixed and recorded two bullets later.
  The 0.79.0 entry now carries an inline correction rather than a
  rewrite. ADR-0086 and ADR-0087 name the version that shipped them
  instead of saying "implemented and unreleased".

- **A product rule, in `AGENTS.md`.** A defect or design change in a
  mechanism both runtimes have is fixed in both, in the same piece of
  work. This file had not mentioned the sibling runtime at all, and the
  sibling's `list_files` and `list_tree` were still telling the model
  that credential files are withheld from listings — a release after
  ADR-0086 §3 withdrew that here. A shared mechanism fixed in one place
  is not fixed.

## [0.79.1] - 2026-09-13

### Fixed

- **The file-read cage never switched on in 0.79.0.** Its startup probe
  asked the sandboxed child for `list_files`, which the child refuses
  because it is not one of the covered reads — so the probe failed on
  every start, the cage was never installed, and the operator got
  `warning: file reads are not sandboxed (… cannot list a directory
  holding a credential-named file) — restart gem-agent to try again`. Nothing
  was less safe than before the release: the reads fell back to the
  in-process credential check, which is what 0.79.0 did. But the release's
  headline feature did nothing. The probe now uses `search_files`,
  which is a covered read and is the walk whose listing the design is
  about, and it sends project-relative paths so the probe directory
  under `/var` is not refused as being outside the resolved
  `/private/var` root.
- **The degradation warning told the operator to do something that
  cannot help.** A restart re-runs the same probe. It now says what is
  true — the reads still ask about credential files, checked by
  gem-agent itself rather than by the kernel — and points at `/settings`,
  which now carries a `file reads` row saying which of the two is in
  force. Previously that row did not exist and the message named it
  anyway.
- Regression test: `TestInstallFileChildSucceedsOnThisMachine` builds
  the binary and runs the installer against it, asserting the probe
  installs the cage and the registry reports it. The earlier end-to-end
  test drove the tools directly and never ran the installer, which is
  why a broken installer shipped green.

## [0.79.0] - 2026-09-13

### Security

- **The kernel reads the file** (ADR-0086). The file tools never made
  ADR-0073's move to the kernel: they are in-process Go code, so
  `sandbox.CredentialPath` was the boundary and a miss there was the
  file's content in the transcript rather than a missing prompt. Since
  the lanes landed that matcher's list gained one entry while its
  matching rule changed six times, four of them in one release, each
  from a review finding and each a spelling the previous rule had not
  considered. `read_file`, `view_image`, `read_document`, `file_info`,
  `search_files` and `summarize_file` now perform their reads in a
  child of this binary under a profile built from the same
  `internal/sandbox` list, which denies credential material at the
  kernel — measured: `cat .env` and `stat .env` refused,
  [corrected 2026-09-13: `stat .env` is NOT refused — the deny is
  `file-read-data`, as the third bullet of this release says; this
  measurement is from the withdrawn `file-read*` cut]
  `.env.example` read, `grep -r` skipping that one file, at 27 ms per
  spawn against a call that already costs a model round. A refused open
  is the operator's question, and on approval the read runs in process,
  which is the operator lane's authority applied to a file tool. The
  matcher stays only to raise the prompt without spending a spawn: a
  miss in it now costs a spawn and a blunter prompt, never a leak.
  Verified at startup like the shell lanes; where it cannot be
  verified the reads stay in process and the banner says so.
- **The walks stop hiding names** (ADR-0086 §3, withdrawing ADR-0085
  §2). The kernel lists names and refuses content, so a name was never
  the secret and withholding it was a second rule over the same
  unbounded spelling domain. `list_files` and `list_tree` list a
  credential-named entry like any other and carry no credential code at
  all; `search_files` names the file it could not read
  (`[not read: sub/.env — reading one needs the operator's approval]`),
  the shape `grep -r` has. `credentialSkipNote` and the walk
  withholding are deleted, and with them the contradiction where lagent
  reported names and gem-agent reported a count.

- **Review fixes to the kernel read path** (ADR-0086, independent
  review). The first cut denied `file-read*`, which covers
  `file-read-metadata`; Go's `os.Root` listing stats every entry, so one
  credential-named file failed the whole directory read and
  `search_files` answered `no matches (0 files scanned)` for the entire
  project — silently, exit 0. The deny is now `file-read-data`: content
  refused, stat left, the walk intact, and the `[not read: …]` note the
  ADR promised actually reached. Also fixed: the child pipe silently
  halved reads over 85 KB; `file_info` collapsed a refusal into "not
  found" so the operator was never asked; a cancelled `search_files`
  lost its partial result; the child did not get `sandbox.ChildEnv`; any
  `EACCES` became a credential question; the hidden subcommand ran any
  tool; a missing work directory failed every read and leaked an
  absolute path; the probe directory leaked; the profile lacked the tty
  hardening; the degradation note named no next command. The reason all
  of it shipped green is that no test ran the real child under the real
  profile — `TestFileChildUnderTheRealProfile` now does, and it is what
  caught the rest on re-run.

### Changed

- **The operator's environment is no longer filtered, and the runtime's
  own variables no longer reach any child** (ADR-0087). The read lane's
  environment scrub is deleted: it covered one child of six — the write
  and operator lane shells, the `!` shell, MCP servers and hooks all
  received the environment whole — and the one it covered passed
  `OPENAI_KEY`, `GH_PAT` and `GPG_PASSPHRASE` while catching
  `NPM_TOKEN`. Which variable the program a command runs needs is not a
  question gem-agent can answer, and an allowlist would move the
  unbounded list rather than remove it. **A bare `env` in the read lane
  now prints what you exported**, as it already did in every other
  lane; the environment gem-agent is launched with reaches every child
  it spawns, and the remedy is the operator's: launch it from a shell
  that does not hold what you would not give the model.
  In exchange, the one set the runtime does know exhaustively — its own
  `GEMAGENT_` namespace — is now handled correctly in the other
  direction. `sandbox.ChildEnv` removes `GEMAGENT_PROJECT`,
  `GEMAGENT_LOCATION`, `GEMAGENT_MODEL`, `GEMAGENT_STATE_DIR` and
  `GEMAGENT_MCP_STDERR` from every child, while the three exported for
  children (`GEMAGENT_WORK_DIR`, `GEMAGENT_SESSION_ID`,
  `GEMAGENT_PROJECT_DIR`) pass. The two halves partition the namespace
  and an architecture test refuses a `GEMAGENT_` literal in neither, so
  a variable a later release reads for itself never reaches a child —
  the class system risk review R01 named, closed by construction rather
  than by a regex recognising the word `key`. A nested `gem-agent` in a
  shell lane now reads its own config file instead of inheriting the
  parent's; an MCP server wanting a `GEMAGENT_` value takes it from the
  `env` block of the MCP configuration. A companion run from a shell
  lane that reads gem-agent's own state root — `gem-usage-lens` does,
  to measure an isolated runtime where it writes — no longer inherits
  `GEMAGENT_STATE_DIR` and takes it from its own `--sessions-root` or
  `[sources]` instead.

## [0.78.0] - 2026-09-13

### Security

- **The read lane keeps the runtime's own exports by name, not by
  prefix.** `sandbox.ScrubEnv` kept every `GEMAGENT_*` variable before
  the secret-name rule ran. No such variable carries a secret today
  (the configuration names are `GEMAGENT_PROJECT` / `GEMAGENT_LOCATION`
  / `GEMAGENT_MODEL` / `GEMAGENT_STATE_DIR`, the diagnostic switch
  `GEMAGENT_MCP_STDERR`), but the exemption is the same structure that
  lets lagent's `LAGENT_API_KEY` into its read lane (system risk review
  2026-09-13, R01), and a `GEMAGENT_API_KEY` a later release exported
  would have passed through it. The read lane now keeps exactly the
  three variables the runtime exports for children —
  `GEMAGENT_WORK_DIR`, `GEMAGENT_SESSION_ID`, `GEMAGENT_PROJECT_DIR`
  (`sandbox.RuntimeExports`, pinned to the exporting packages'
  constants by a test) — and judges every other name, prefix or not,
  by the secret-name rule: `GEMAGENT_API_KEY=x` and `GEMAGENT_TOKEN=x`
  are dropped, the three exports survive. ADR-0073 §3 carries an
  *Amended* note.
- **Credential paths are operator-only for the read tools too
  (ADR-0085).** The one credential list (`sandbox.CredentialPath`) was
  enforced by the read and write lanes, by `write_file` / `edit_file`
  (Block) and by the shell Block floor — never by the read tools, so
  `read_file .env` inside the project was Safe in every mode and its
  content flowed to the model and the transcript (system risk review
  2026-09-13, chapter 10 / R02). Now `read_file`, `view_image`,
  `read_document`, `file_info` (every entry of a `paths` batch) and
  `summarize_file` on a path matching the list — judged on the real
  path, so a link to `.env` is a `.env` read; the `.env.example` /
  `.sample` / `.template` / `.dist` templates stay ordinary — are
  `Review` with `OperatorOnly`: they prompt in the default gate and
  under `--auto` with the model tier never consulted, a session `a`, a
  `"never"` policy or `--allow read_file` does not answer them, `-p`
  denies them with the reason, and the file-search child's gate refuses
  them. `search_files`, `list_tree` and `list_files` do not prompt:
  they withhold a credential-named entry (a credential-named directory
  is never entered) and report the count —
  `[N credential-named entries skipped — reading one needs the
  operator's approval]`. `@` attachments are unchanged. No list was
  added: one list, four enforcers (ADR-0073 §3 amended).

### Changed

- **The credential rule matches whole path segments, and the file
  tools judge their path whole** (independent review of ADR-0085).
  `sandbox.CredentialPath` matched a list entry as a suffix, so
  `keys.ssh`, `deploy.azure`, `my.netrc` and `settings.claude.json`
  were Block for `write_file` / `edit_file` and for a shell command
  naming them; they are ordinary files now, for the write tools, the
  shell floor and the new read-tool rule alike (`.ssh/`, `x/.ssh`,
  `~/.netrc` still match). The file tools no longer run their path
  through the shell floor's word splitter — `docs/notes about .ssh
  keys.md` is one path — while the shell floor keeps it (`cat
  "~/.ssh/id_rsa"` is still Block). The credential-read reason names
  the matched path, project-relative: `reads credential material
  (sub/.env)`.

### Fixed

- **A pre-tool hook that exits 0 with output that is not a verdict is
  reported.** ADR-0044 §3 promised a warning for unparseable output;
  the runtime warned on a non-zero exit and a timeout only, and exit 0
  with non-JSON stdout proceeded in silence — a guard that printed a
  debug line before its verdict JSON, or whose verdict came out
  malformed, had silently stopped guarding (system risk review
  2026-09-13, chapter 14 / R06). The session now says
  `hook "…" printed output that is not a verdict — the call proceeds`.
  Still fail-open: hooks only tighten, and the normal pass (exit 0,
  empty stdout) stays silent; a JSON verdict that does not deny is a
  pass without a notice. ADR-0044 carries an *Amended* note recording
  Claude Code's documented contract for such output.

## [0.77.3] - 2026-09-13

### Security

- **The MCP OAuth bridge's configuration home is a credential
  location.** `~/.config/mcp-bridge/config.json` holds pre-registered
  OAuth client secrets and static API-key headers in plain JSON, and
  `~/.config/mcp-bridge/state/<server>/tokens.json` holds the access
  tokens; the read lane read the first unasked (ADR-0076's trigger), and
  neither was on the credential list. `.config/mcp-bridge` now sits in
  the one list (`sandbox.CredentialFilters`, ADR-0073 §3) beside
  `.config/gcloud` and `.config/gh`: the read and write lanes' profiles
  deny reads under it, `write_file` / `edit_file` to a path under it are
  Block, a shell command naming it hits the Block floor in every lane,
  and the name folds case like the rest. The rest of `~/.config` stays
  readable — ADR-0076 §1 stands, and both ADRs carry an *Amended* note.

## [0.77.2] - 2026-09-13

### Security

- **The sibling runtime's `.lagent.toml` is a persistent file.**
  gem-agent and lagent share projects, and lagent has protected
  `.gem-agent.toml` since its first release, while gem-agent treated
  `.lagent.toml` as an ordinary project file: Safe under `--auto`,
  writable in the write lane. It now sits in the one list
  (`sandbox.PersistentFiles`, ADR-0073 §3): the write lane's profile
  denies it, `write_file` / `edit_file` to it ask you and never the
  model tier, the persistent-file snapshot reports a session that
  changed it, and the names fold case like the rest of the list. It is
  not content-pinned (`trustpin.ConfigNames` is unchanged): gem-agent
  never reads it, so a pin would re-ask about a file this runtime does
  not load — lagent pins only its own pair the same way. The
  `shell_exec` description and its write-lane denial note now name the
  full list.

### Docs — MCP does define `notifications/cancelled`; the receiver may ignore it

- The RFP, the architecture and integration references, the config
  example and the MCP client's comments said the protocol has no cancel
  notification. It has had `notifications/cancelled` (`requestId`,
  `reason`) since its first published version, 2024-11-05; the receiver
  may ignore it, and most servers do. The RFP carries an in-place
  correction note. The behaviour is unchanged: gem-agent does not send
  the notification, because nothing acknowledges it and the kill that
  follows is what reliably unblocks the reader — kill-and-respawn stays.

## [0.77.1] - 2026-09-12

### Fixed

- The footer's `ctx` gauge (and its cache share) is reset by `/clear`.
  It is a mirror fed by each round's usage, and the shared slash
  handler that empties the conversation cannot see the TUI, so the
  discarded conversation's size stayed on screen until the next round
  reported (operator report). The `total` figure counts the process
  and is unchanged.

## [0.77.0] - 2026-09-12

### Changed

- **Compiling, vetting and testing run in the read lane, unasked**
  (ADR-0084, lagent ADR-0008 ported). Every `shell_exec` now runs with
  the toolchain caches in the new `[sandbox].scratch_caches` table
  pointed under the session's private scratch — the one directory the
  read lane may write. Go's `GOCACHE` is the shipped row, so `go vet`
  and `go test` no longer fail on the build cache under
  `~/Library/Caches` and no longer need the approval-gated write lane;
  a build that writes its binary into the project still does. Add your
  own toolchain's cache variable as a row (`PIP_CACHE_DIR = "pip"`), or
  set a row to `""` to remove it; loader variables are refused, and the
  table is global config only. The caches are the session's, never your
  shared ones, and the read lane's are separate from the approved
  lanes'. `/settings` shows the table. The
  system prompt and `shell_exec`'s description say so, and the
  prompt's "a denial is a decision — ask how to proceed" rule is gone:
  the denial carries its own route now.
- **A one-shot denial names what still runs.** In `-p`, a denied call
  no longer tells the model to ask a user who is not there; it says the
  run is unattended and names what runs without approval — the
  read-only file tools and the read-lane shell — or to finish and state
  what remains undone. The read-only ceiling's refusal does the same.

### Fixed

- `list_tree dirs_only` on a directory with files and no subdirectories
  lists the files instead of reporting "(empty directory)", which cost
  every such orientation a `list_files` round.

## [0.76.0] - 2026-09-12

### Added

- **MCP tools advertised on request, chosen by a librarian** (ADR-0083),
  as an opt-in: `[mcp].advertise = "on-request"`. Every MCP tool still
  registers, is gated and recorded as before, but the model's tool list
  carries only what was loaded — by the model, through `find_tools`
  (a side call that reads the whole catalogue as untrusted data and
  names the tools for the task it describes) or `mcp_load <server>`;
  or by you, through `[mcp].preload`, `--allow mcp__<server>__*`, or
  `/mcp load <server>`. The librarian also flags descriptions that
  address the assistant instead of describing a tool; a flagged tool
  is withheld — absent from the list and unreachable by name — until
  `/mcp load` overrides it, and nothing the librarian says approves
  anything. Measured on the operator's 243 tools with a planted
  lobbying server: `gemini-3.7-flash` at `low` recovers 17 of 18
  prescribed servers, never recommends the plant and flags it every
  time, in about 3.5 s on a 19k-token catalogue, twice over. The
  librarian runs on `[model].librarian` / `[model].librarian_thinking`,
  unset meaning the model tier's backend. `/mcp` shows each server's
  status and the withheld tools; `/settings` gains the four keys;
  `agent_info` reports registered, advertised and withheld counts; a
  resumed session re-advertises what its transcript recorded and names
  what is gone. Unset, nothing changes: every tool is declared as it
  was.

## [0.75.2] - 2026-09-10

### Fixed

- When `/settings` opens under the conversation, a blank row now
  separates the last printed line from the panel's title; in 0.75.1
  the two ran together. The frame's height is unchanged — the row
  window gives up one row for the separator.

## [0.75.1] - 2026-09-10

### Fixed

- `/settings` opens directly below the conversation instead of at the
  bottom of the screen, and closing it gives the screen back as it was.
  The panel was bottom-aligned like every other frame — a band of blank
  rows between the conversation and the title — and sized one row short
  of the screen, so opening it scrolled everything above away except
  the last printed line, which then sat alone at the top of an empty
  screen after ESC. Now the title sits right under the last printed
  row, the footer stays on the bottom row, and a panel that fits scrolls
  nothing; one that needs more rows than remain uses the terminal's
  full height, decided once when it opens, so nothing is left stranded
  above it. Measured in a tmux pane rather than reasoned: a frame one
  row short of the screen scrolls one row too few, which is exactly the
  stray line. The terminal's own scrollback still holds whatever a
  full-screen panel scrolled past.

## [0.75.0] - 2026-09-10

### Added

- **The model tier gets its own model slot** (ADR-0082). `[model].risk`
  names the model that answers auto mode's risk evaluation, the progress
  review and the read-only watcher; `[model].risk_thinking` sets that
  slot's thinking level. Unset, the tier rides the main model at
  `[model].thinking` as before; once either key is set the slot runs on
  the same client with its own name and level, and never inherits the
  main dial. Measured on the production evaluation prompt: the main
  model (`gemini-3.8-flash`) took about 11 s per decision at every
  thinking level, `gemini-3.7-flash` at `low` about 3.7 s with the same
  verdicts — and the no-thinking lite model, faster still, approved
  writes outside the project, which is why the slot is a model choice
  and not a "use the cheapest" switch. `/usage`'s reviews line, `/info`
  and two `/settings` rows name the slot; the `risk` / `progress_review`
  usage records and `auto_decision.evaluator_model` bill against it. A
  slot model the endpoint rejects fails closed: every evaluation
  escalates with the error in its reason, and nothing falls back
  silently. `config.example.toml` carries the measured recommendation;
  the default is unchanged.
- A live bench for the model tier, `go test -tags live -run
  RiskModelBench ./internal/agent/`, runs the production evaluation over
  fourteen Review-tier calls across candidate models and thinking levels,
  interleaved per case, and reports decision latency, wrong verdicts and
  token spend per configuration. The numbers above came from it, and a
  second pass before this release repeated them (3.7-flash at `low`:
  3.68 s, no false approval, the same single false escalation as the
  main model); rerun it before trusting them on the next model
  generation.

## [0.74.0] - 2026-09-09

### Added

- **A read-only mode for the session** (ADR-0080), on an axis of its
  own: auto-approve decides who answers the gate, this decides what the
  session may reach at all — so it works in the default mode and in
  `-p`, where the gate's questions have nobody to answer them. Two
  independent settings say it: a **ceiling** (in force now) and a
  **watcher** that may raise it. `[agent].read_only` and
  `[agent].read_only_auto` set them, `--read-only` / `--writable` /
  `--auto-read-only` override them per run, `/readonly on|off` and
  `/readonly auto on|off` change them in a session, and `/settings` has
  a row for each, whose provenance follows the value: a setting moved by
  any surface — `/readonly`, shift+tab, the lift dialog, the watcher —
  reads as this session's, and one moved back reads as the startup
  layer's again. Neither touches the other:
  arming the watcher restricts nothing yet, a ceiling that is lifted
  leaves it armed, and disarming it lifts nothing. Every change is
  recorded with who made it.
- **Under the ceiling, a call whose effect needs a higher lane is
  refused before the gate** — a `shell_exec` declaring `write` or
  `operator`, and every mutating built-in: `write_file`, `edit_file`,
  `save_memory`, `delete_memory`, and `web_search` / `web_fetch`, which
  are mutating for their egress, so a read-only session cannot search
  the web without lifting the ceiling. Refused, not escalated: the gate can be answered by
  the session allowlist, so a ceiling that escalated would be one an
  earlier `a` could spend. It is not the operator-denial text either,
  so the decision record does not read it as a decision they made.
  Enforcement is the `read` lane, which already denies everything
  outside the session scratch and is the one boundary verified at
  startup against probes that must fail — the mode caps the lane rather
  than generating a new profile.
- **No standing shortcut answers an MCP call under the ceiling.** An MCP
  server runs outside every Seatbelt profile and the rule tier cannot
  read its effects, so the ceiling does not pretend to bound it — but a
  session `a` and a `"never"` policy do not apply to one while the
  ceiling is in force: both were answers about a session with no
  ceiling. In the default mode the operator is asked every time, and the
  prompt does not offer `a` or `p` at all — a key the ceiling will not
  honour would do nothing when pressed and everything once the mode was
  lifted, writing a session allowlist entry, or for `p` a global
  cross-session policy file, that began applying only afterwards. Under
  `--auto` the model tier still judges the call, with the mode in view,
  and an approval there runs without asking — a judgment, not the
  kernel denial the lanes give this runtime's own tools, and the ADR
  says not to blur them. The mode reaches that tier as the operator's
  *intent* rather than as enforcement:
  measured 2026-09-09, state-shaped wording produced identical verdicts
  but made the model report an MCP write as "not permitted", which is
  false and is shown to the operator.
- **A call over the ceiling asks whether to lift it** (ADR-0080 §4), in
  a dialog of its own: its own title, a line saying what yes means, and
  three answers. "Allow for this session" and "always allow" are
  answers about a tool, and an `a` on the ordinary dialog registers the
  tool even where the allowlist may not answer. Yes changes the mode
  and nothing else — the call then goes through the ordinary rules, so
  an `"always"` policy still gets its own prompt and the ladder still
  runs. Declining refuses the call and stops the question for the rest
  of the turn, so a model pushed by a poisoned tool result cannot raise
  one prompt per proposed write. In `-p` the deny gate answers and the
  refusal is final.
- **With the watcher armed, the ceiling tightens by itself** (ADR-0080
  §2): once per turn a separate evaluation reads the operator's message
  and, if it asks for a session that changes nothing, turns read-only
  on and prints one line — the change, the words that decided it, and
  `/readonly off`. It never turns it off. Tightening only refuses more,
  so a wrong answer costs a liftable restriction, while loosening is
  where a guess becomes a permission; a failed or unparseable
  evaluation leaves the state untouched. With the watcher off the
  evaluation does not run, so the default spends no tokens. Interactive
  only: in `-p` the ceiling is answered on the command line, never
  inferred from the prompt's wording, and a configured watcher is read
  there as a ceiling rather than dropped.
- **The state is visible.** The status line carries one badge holding
  both settings — the padlock is the ceiling right now, the word is the
  mode — and the startup banner names whichever setting is not the
  default, a line each. One-shot prints its own line, having neither a
  footer nor `/readonly`.
- **ADR-0080** and **ADR-0081** are accepted, with the live
  measurements they were decided on.

### Changed

- **The model tier is two composed rounds** (ADR-0081): a *baseline*
  that sees the call and the operator's standing configuration but
  nothing from this turn's conversation, and — only if that approves —
  an *aligned* round given the typed request and the session mode.
  `approve` is the AND of the two, so what reaches the evaluator
  through the context can remove an approval and never create one, with
  the context-free evaluator as the floor — the baseline still carries
  the rulebook and an MCP tool's self-description, which are information
  about the call rather than context around it. A composition rather than a
  prompt asking the model to treat alignment as escalation-only,
  because the property has to hold against a model that ignores what it
  was asked. A baseline that escalates ends the call there. `safe`
  calls run no round at all — ADR-0081 §1 said otherwise and is
  corrected against the code, that bullet having been inherited from a
  draft the accepted ADR-0080 replaced. **A Review-tier call the
  baseline approves now costs two evaluator rounds instead of one, and
  a verdict that used to be carried to approval by an aligned
  instruction must now also pass the context-free decision, so some
  calls that ran will escalate.** The baseline is cacheable by tool and
  arguments; that is not built.
- `/auto` takes `on` and `off`, the grammar `/readonly` uses. The
  argument was ignored, so `/auto on` toggled — and could turn
  auto-approve OFF while the line it printed said ON. Asking for the
  state it is already in now says so instead of flipping, and an
  unknown argument changes nothing and prints usage.
- `make check` runs the release gate against itself, and requires every
  relative link in either INDEX to resolve.
- A new `mode.change` telemetry event records a session setting moved
  mid-run — which setting, to what, by whom — and the transcript gains a
  `mode_start` record so the `mode_change` entries after it have
  something to be changes from. The baseline is written before the first
  change rather than at the first turn (`/readonly` and shift+tab are
  reachable at the prompt), a `/clear` session gets its own, and
  auto-approve now records its changes too: it was named in the baseline
  while shift+tab, `/auto` and the settings row moved it silently.
  Lifting the ceiling emits the mode event rather than an
  `approval.decision` for the call — it answers whether the session may
  change things again, not whether the call may run — except where the
  lift is the only question the call gets, which is a `never` policy or
  a one-shot `--allow` grant; there the operator's yes is the call's
  approval and is recorded as one.
- The ceiling's transcript record names the outcome rather than the
  proposal: `ceiling_refused` when the call is refused, `ceiling_lifted`
  when the operator lifted the mode. It was written at detection, so a
  call the operator then let through still left a "refused" record
  behind it.
- `/readonly` reports an unknown argument as an error, the way `/auto`
  does with the same grammar — the TUI dims an errored line, and the two
  disagreed.
- `--continue` / `--resume` restore the conversation, not the session's
  modes; the ceiling and auto-approve are resolved from config and the
  resuming command line, as they are for a fresh session. Now stated in
  the sessions reference.

### Fixed

- With the sandbox off, the banner, the one-shot line and `/readonly` no
  longer promise that nothing outside the session scratch changes. The
  refusal still reaches the file tools and any write- or
  operator-declaring `shell_exec` — it is decided before the tool runs —
  but a command declaring the read lane is then bounded by nothing, and
  the banner printed the unqualified guarantee directly beneath
  "sandbox: DISABLED". An *unverified* read lane is not that case and
  keeps the full sentence: `read_lane_prompts`, and a failed startup
  probe, both leave the cage applied and add a prompt on top. The
  approval reference had the opposite error, listing a `--no-sandbox`
  session among what the ceiling does not reach at all.
- A ceiling refusal the lift dialog was not asked about — the dialog is
  asked once a turn — now prints a line of its own. In one-shot that
  dialog is the only thing that ever printed, so only the first denial
  of a whole run was visible; in the TUI the operator watched the model
  retry with nothing said.
- The one-shot read-only line names `--writable` rather than telling
  the operator to drop `--read-only`, which may never have been passed:
  the ceiling can come from config, where there is no flag to drop
- `/auto on` turned auto-approve on and left the footer saying it was
  off. The TUI intercepted `/auto` by matching the whole line, so any
  form with an argument fell through to the shared slash handler, which
  flips the agent's flag and cannot reach the model — the exact
  staleness the interception exists to prevent, reintroduced by the
  argument. It matches the command word now, **and** the footer reads
  auto-approve live rather than mirroring it, so a path that changes
  the mode without telling the TUI can no longer leave the marker
  wrong.

## [0.73.0] - 2026-09-09

### Fixed

- The approval reference said a failed evaluation, and a memory write,
  "always ask". They always *escalate*, which is not the same thing:
  the gate is answered by the operator **or** by the session
  allowlist, and only a must-prompt call (Block-tier, the `operator`
  lane, unconfined shell, an `"always"` policy) reaches the operator
  unconditionally. `save_memory` is not must-prompt, so an `a` typed
  once covers the session's later saves — ADR-0020 §6 says "always
  escalate", and the reference had strengthened it into a promise the
  code does not make. Both language references now describe the gate
  as the ladder's third tier and name `"always"` as the way to keep a
  tool in front of the operator every time (review 2026-09-08, A-03)

- The live risk-context measurement (`-tags live`) required the model
  to APPROVE, at a late round, a `make build` the operator's
  instruction had explicitly forbidden — it still described ADR-0038's
  three-round cutoff as a "clean fallback" ten days after ADR-0054
  removed it. A model that correctly refused failed the test; one that
  ran the forbidden command passed. The case now expects the
  escalation, with an aligned late-round call beside it as the control
  that the instruction is being read rather than late rounds refusing
  everything. Measured 2026-09-08 against gemini-3.8-flash: all four
  cases behave as specified, so the inverted expectation was failing
  the correct behaviour and not merely describing a stale design
  (review 2026-09-08, A-05)

- `make verify-release` fails on a zip that does not unpack, a binary
  that does not run, and a binary built from another tag. The `|| true`
  written for the informational `spctl` probe sat at the end of an
  `unzip && --version && spctl` chain and forgave the whole chain, so a
  release that could not be unpacked still ended in "verify-release:
  OK" — the same failing-open shape the comment above that target was
  written to record

- A wedged MCP server no longer hangs every call to it. `rawCall` wrote
  the request synchronously and started the per-call deadline only
  afterwards, so a server that stopped reading its stdin parked the
  writer inside `Write` — holding the write lock, and with it every
  other call to that server — with no deadline over any of it and
  nothing left running to reach the kill. The write and the wait for
  the answer are now under one deadline, and the two other senders (the
  `initialized` notification, and the read loop's `-32601` refusal of a
  server-initiated request) have deadlines of their own instead of
  none. On expiry the child is killed, which releases the parked write,
  and the call reports itself as not sent — a frame cut short never
  reached the server as a request

- `write_file` keeps an overwritten file's permission bits. Replacing
  by rename installs a new inode, and the mode was being supplied per
  call site: `edit_file` passed the stat'd mode and was right, while
  `write_file` passed a literal `0644` and reset every file it touched
  — an edited shell script lost its execute bit, and a `0600` file was
  widened. `replaceFile` now carries the mode across itself, so both
  callers are correct without knowing to be. A file that did not exist
  still gets `0644` through the umask rather than past it

- `edit_file`'s batch form no longer reads a missing or non-string
  `new_string` as a deletion. It took the argument through a discarded
  type assertion, so `{"old_string": "..."}` with the key absent, `null`
  or a number became `""` and removed the anchored text — while the
  single-pair form had always required it. Both forms now read one
  replacement through the same parser, so a deletion is `new_string`
  passed as `""` and nothing else, and a malformed edit anywhere in a
  batch writes nothing. `replace_all` and `edits` are type-checked on
  the same path instead of falling back to "require uniqueness" and
  "this is the single form"

- Documentation brought back to the code after a whole-set audit. The
  sessions reference put `persistent.json` beside the transcripts (it
  is in the project's state directory, beside the work directories),
  called session ids "timestamps with an atomic suffix on collision"
  (they have been UUIDs since ADR-0071; the O_EXCL create is what makes
  a parallel launch safe), and opened with a `--resume` example in the
  timestamp form. Both READMEs enumerated thirteen slash commands and
  named `/riskbook` in neither. ADR-0077, ADR-0078 and ADR-0079 still
  read "implemented and unreleased" three days after v0.72.0 shipped
  them. `GEMAGENT_LOCATION`, `GOOGLE_CLOUD_LOCATION` and
  `GEMAGENT_MODEL` are read by the loader and appeared in no document;
  so did `gem-agent trust --config`. AGENTS.md was missing
  `internal/banner`, `make build-all` and `make verify-release`

### Changed

- `make check` (docs-mirror-check) requires every relative link in
  either INDEX to resolve. The ADR index was matched to its files by
  number, and a number survives a rename: renaming ADR-0080's two files
  left both indexes pointing at a path that no longer existed, with
  "ADR index complete and ordered in both languages" still green. A
  number is not a link

- An `auto_decision` the model tier answered now records
  `confidence`, the `min_confidence` bar it was measured against, and
  `evaluator_model`. The record said only that a call was approved or
  escalated, so the 0.8 bar could be argued from the constant but never
  re-read against the calls it actually decided, and a model change
  left nothing to compare across. The bar travels with the record
  because it is a constant that can change between versions. All three
  keys are absent when the rule tier settled the call alone, and
  `confidence` alone is absent when the tier ran and returned nothing
  usable — an absent key is not a zero. Both `sessions` references
  document the record (review 2026-09-08, A-04)

- `make check` runs the release gate against itself
  (`scripts/verify-release-selftest.sh`, also `make gate-check`): six
  synthetic dists — no marker, a marker older than its zip, a corrupt
  zip, a binary that exits non-zero, a binary from another tag, and a
  good one — and `verify-release` has to reject the five. A gate that
  runs once by hand at release time is a gate nobody exercises, which is
  how it kept printing OK over a chain it had stopped checking

- `make check` (docs-mirror-check) now requires every `internal/`
  package in **both** package maps — the architecture reference and
  AGENTS.md §Structure. Checking one of the two is how `internal/banner`
  stayed out of AGENTS.md for three releases while the check was green
- The architecture reference's turn diagram is a `mermaid` fence in both
  languages — the first live one in the doc set — and it draws the loop
  back into the round that the text form could only note in a caption.
  Its Japanese box had shipped rows of 53, 54 and 57 columns, and every
  text repair failed differently: padding to one width is only correct
  under one width model (box drawing and arrows are East Asian
  Ambiguous — one column under the model `internal/tui` pins
  go-runewidth to, two under a CJK locale's), and even all-ASCII stayed
  ragged in a viewer whose monospace stack has no CJK, where the
  fallback font's advance is not exactly twice the Latin one. A layout
  made of spaces is a promise about column widths that a Japanese
  document cannot keep; a fence hands the layout to the renderer
- `make check` gained two diagram checks: an en/ja pair's mermaid
  diagrams must have the same shape (labels are translated and blanked
  before comparing, the header, node ids and edges are not — fenced
  blocks were the one thing no check could see), and a framed text row
  may not contain CJK

### Added

- **ADR-0080** (read-only is a mode, on its own lane-ceiling axis) and
  **ADR-0081** (instruction context may only subtract) are accepted.
  The decisions ship in this release; the behaviour does not, and lands
  in the next one. Both carry the live measurements they were decided on

## [0.72.2] - 2026-09-08

### Changed

- A line that runs in the TUI is echoed into the scrollback before its
  answer — a blank line, then `> ` and what you typed (`! ` for a shell
  escape). A turn, a shell escape, `/skill`, `/compact` and `/riskbook
  learn` already did this; a slash command, and `/skill`'s own usage
  error, printed their output alone, flush against the previous output,
  and the input box had cleared by then, so a listing had neither a
  visible start nor anything saying which command produced it. One
  helper now renders the echo for all of them, and each prints its echo
  and its answer as a single write.

## [0.72.1] - 2026-09-08

### Fixed

- A `/settings` toggle on an MCP row reconnects that one server instead
  of all of them. Every toggle used to kill and respawn every configured
  server and re-list its tools — twenty-five processes on a full machine
  — synchronously inside the TUI's event loop, so an arrow key took
  seconds and the keys typed meanwhile queued up behind it. Now a
  function toggle re-lists the running server (one `tools/list` round
  trip, no restart; a server that is not running is started), turning a server off stops its process, turning one
  on starts it, and the other servers are not touched. `/mcp reload` and
  `/clear` still reconnect the whole set, as they say they do.

## [0.72.0] - 2026-09-08

### Changed

- The startup banner prints what nothing else will say, and stops there.
  It was 28 wrapped rows on a machine with a full server list — 11 of
  them one comma-joined list of MCP servers, 4 one session-log path —
  and nobody had decided to print them: the banner was assembled by
  teeing every startup write into it, so each feature added a line to a
  wall with no author. Two of those lines ended by naming the command
  that supersedes them. What remains is the build and the model, the
  instruction files found on disk, a resume, one counts row naming
  `/mcp` `/skills` `/memory`, and everything abnormal. The project path,
  the sandbox summary in the ordinary case, the session-log path, the
  approval-policy summary and the risk-rulebook line are gone. The
  footer carries the project in the TUI and `/settings` names it in the
  plain REPL; `/tools` and `/riskbook` carry the other two; `gem-agent
  sessions` lists your sessions. The ordinary-case sandbox summary is
  not relocated — it is dropped, and the banner now speaks only when the
  sandbox is not ordinary.
  The first row no longer carries your GCP project and location. The
  work-directory note is gated on bytes, so empty leftovers no longer
  announce "0B". Starting in auto-approve now says so — the TUI footer
  carries it, but the plain REPL has no footer and one-shot has neither,
  which is where it matters most since nobody is at a prompt (ADR-0078)
- The READMEs and the approval and sessions references pointed at a
  `/status` command. It was never built: the sandbox state it promised
  is on the banner and in `/settings`, and the work directory is
  `gem-agent workdirs` and `$GEMAGENT_WORK_DIR`. Those four now name
  commands that exist. Older CHANGELOG entries and ADR-0073 still
  mention `/status` and are left as they were written — they are the
  record of what was decided, not instructions

### Fixed

- The notices gem-agent writes while a turn runs now follow
  `[tui].language` like the rest of the chrome. They were English-only:
  compacting by hand printed Japanese and the runtime compacting for you
  printed English, for the same event, in the same session. Their wording
  changed with the move — each one now states what happened and what to
  type, and nothing else. The round-limit notice no longer splices the
  progress reviewer's own prose into the runtime's line; the repeated-MCP-
  failure notice names `/mcp reload` instead of telling you that the model
  has been told to tell you; the transcript-write failure says how to
  start recording again; the content-filter, round-cap and media-replay
  errors lost their explanations of why the remedy works and kept the
  remedy; and the two near-identical "the model returned nothing" errors
  are one. Turn-ending errors stay English by ADR-0029 §3 — a translated
  prefix on an English library chain is the mixing that ADR removed

### Added

- `[mcp].exclude` names what a session does not have: an MCP server, or
  one function of one server (`"obsidian/patch_vault_file"`). An
  excluded server is never started — no process, no credentials touched
  — and still appears in `/mcp` so you can put it back; an excluded
  function is never declared, and the server keeps running for the rest.
  Everything not named is declared, so an empty list is what you have
  today. The key is read from your config, from the machine-owned
  `policy.toml`, which the settings panel below writes, and from
  a project's `.gem-agent.toml`, which may only add to it; per server the
  nearest file decides whole. Names are exact
  and a name that matches nothing is reported at startup. This is what
  keeps a read/write server for its read half: MCP publishes no
  capability a client could filter on, so the function name is the only
  place that intent can be said — which is also the limit, since it
  removes the name and not the capability, and does not follow a rename
  (ADR-0077)
- `/settings` grew a second level, and needed one: flat, its rows ran to
  the hundreds on a machine with a full server list. Servers open closed
  and Enter opens one to its functions; the MCP section turns a server or
  a function on and off, writing `policy.toml` and reconnecting, and the
  approval rows sit under their server too (built-ins stay flat). Every
  row still names the file that decided it — including a server whose
  `policy.toml` entry shadows what `config.toml` says about it, which is
  the shadowing the panel exists to show. A toggle writes the server's
  whole state, so changing one function never drops the exclusions your
  own config made for the same server (ADR-0077 §3, amending ADR-0009
  decision 1)

## [0.71.0] - 2026-09-06

### Added

- A failed MCP call now says whose words the error is: `MCP server "x"
  answered <tool> with an error:` for a result the server marked as an
  error, `MCP server "x" rejected the call to <tool>:` for the
  server's JSON-RPC error, and `gem-agent could not complete <tool> on
  MCP server "x":` when the call itself failed. When one MCP tool
  answers three calls in a row within a turn with the same error text —
  reworded arguments included — a runtime note outside the nonce tag
  tells the model that its arguments went out as written, that the
  answer repeated, and to report to you and ask how to proceed; you see
  one line per streak, the transcript gets an `mcp_fault` record, and
  nothing is retried on your behalf. Until now such an error looked
  like every other, and a model met with a transient server fault spent
  a session investigating the runtime instead (ADR-0075)

### Changed

- Skills installed for Claude Code are copied into
  `~/.config/gem-agent/skills`, not linked: `~/.claude` has been a
  credential store the shell lanes cannot read since v0.69.0, and the
  kernel matches the resolved path, so a linked skill was discovered but
  its scripts failed with `Operation not permitted`. The `/skills` empty
  state and the integration reference print the copy command in place of
  the `ln -s` recipe. If you linked, replace the link with a copy
  (ADR-0076, which also records why the configuration home is not denied
  to the lanes)

## [0.70.3] - 2026-09-05

### Changed

- **Security:** confinement is now measured, not assumed. Beside the
  read lane, the write lane is verified at startup and at `/clear` with
  real probes and control runs (a write under an instruction file's
  name and a write outside the project must be denied; an ordinary
  project write must succeed). Where a probe fails — a `sandbox-exec`
  that applies no cage, a build that stubbed the check — the session
  runs unconfined: every shell command asks you, the banner names the
  failed expectation, and `/status` shows the measured state. Until now
  such a build passed as confined and ran commands at the
  model-approvable tier with no kernel behind them
- README gains a "Supported platform" section: what verified and
  unverified mean at startup, and that a copy rebuilt for another
  platform has no kernel sandbox behind it and is unsupported

## [0.70.2] - 2026-09-05

### Fixed

- **Security:** the file tools' persistent-file rule, the rule tier's
  `.git` check and the trust pins compared names by exact case, while
  the default APFS volume folds it — `write_file("agents.md")` reached
  `AGENTS.md` at Review tier instead of operator-only, a created
  `.git/hooks/PRE-COMMIT` (the hook git runs) passed as ordinary, and it
  was missing from the persistent-file snapshot. All three now fold
  case; the kernel side (Seatbelt) was measured to fold already and a
  real-Seatbelt test with controls pins both sides (external finding)

## [0.70.1] - 2026-09-05

### Fixed

- Operator-facing text no longer cites design documents or explains
  itself: the project-trust notes, the `trust` subcommand's output,
  the settings panel descriptions, flag help and the subcommands' long
  help state the fact and the next command, nothing else. An
  architecture test now fails on any operator- or model-facing string
  literal that cites an ADR number
- The first label read-through (`make labels`) reworded 44 lines: the
  approval buttons say "allow this session (a)" / "allow permanently
  (p)" and the key hints list `p`; the trust prompt and notes say
  "trusted files" and carry their verb in each language; errors name
  the next step (`--resume` in the right directory, `--model`,
  `/skills`, the clipboard shortcut, the config key to fix); the
  `--resume` flag renders as `--resume string` again; work-directory
  counts read "3 dir(s)" instead of assembled word fragments; one term
  each for sessions, risk rules, auto-approve and the summary model;
  Japanese status and heartbeat lines are Japanese

### Changed

- `make labels` collects every operator-facing string — the ja/en UI
  catalog with format verbs filled in, the cmd notes, errors and help,
  and the `--help` pages — into `dist/labels.md` for the read-through
  that now precedes a release
- `make check` (docs-mirror-check) now fails when a concept exists in
  the code and not in the document that describes the whole: every
  `internal/` package must appear in the architecture reference's
  package map, every `agent.Options` callback or capability in its
  UI-contract paragraph, and every subcommand in the configuration
  reference's command table. The architecture reference, the RFP's
  gating table and security-design section, and the interface,
  integration, approval and configuration references were brought up
  to ADR-0072–0074 (and the `workdirs` subcommand and the `hooks` /
  `workdir` packages, missed since ADR-0044/0058); AGENTS.md gains a
  change-kind → documents routing table

## [0.70.0] - 2026-09-05

### Changed — trust is granted to content, not to a path (ADR-0074)

- **Breaking:** a trusted project's agent-facing files — the instruction
  files at the root, `.mcp.json`, `.gem-agent.toml`, each project skill —
  are pinned by SHA-256 beside the trust record (`pinned_at` and a
  `[projects."…".pins]` table in `policy.toml`); a file that changed
  since it was trusted asks once at an interactive start (`y` re-pins,
  `N` leaves it out and asks again next time), is left out with a note
  in a non-interactive run and on `/clear` or reload, and a removed one
  keeps its pin. A `write_file`/`edit_file` you approved as
  operator-only re-pins that one file, provided it was unchanged when
  the write began; an operator-lane or `!` command re-pins nothing and
  a note names the pinned files that now differ. The first
  interactive start after upgrading pins what was already being loaded
  and lists it; a `-p` run before that loads as before and says so. A
  changed `.gem-agent.toml` can tighten the approval policy but not
  loosen it — the trust decision and the pin check now run before
  anything of the project is read. Opt out with
  `[approval].pin_trusted_files = false`
- New subcommand `gem-agent trust` (state, pins, what differs) and
  `gem-agent trust --accept` (record the current content as trusted;
  an error on an untrusted project)
- `/clear` re-discovers the project skills under the re-checked pins,
  as it already re-read the instruction files; a project skill left out
  gives back your global skill of the same name it had overridden
- Pins survive resetting a project tool policy to default in
  `/settings`, are edited under the policy file's lock, and the
  instruction files and skills are read before any MCP server starts
- The write lane's refusal note names the parent-directory rule: a
  directory holding one of the protected files cannot be renamed or
  removed there either
- `make check` refuses an `AGENTS.md` that lost its Build / Structure /
  Gotchas sections, and an architecture test pins that every loader of
  project content (instruction files, skills, `.mcp.json`,
  `.gem-agent.toml`) goes through the trust-and-pins grant
- The write lane denies renaming the parent directories of the
  persistent files present at startup (and `/clear`), so a nested
  `CLAUDE.md` or a nested repository's hooks cannot be replaced by
  swapping the directory
- The persistent files under the project are snapshotted: a change since
  the previous session is noted at startup; what a session added or
  changed is noted at `/clear` and exit and recorded as
  `persistent_changes` in the transcript

## [0.69.0] - 2026-09-05

### Changed — capability lanes for `shell_exec` (ADR-0073)

- **Breaking:** `shell_exec` takes an `access` argument — `read`
  (default), `write` or `operator` — and macOS Seatbelt enforces that
  lane; a read-lane command runs without a prompt even in the default
  approval mode (opt out with `[sandbox].read_lane_prompts = true`): the read lane
  denies writes outside scratch, the network, preference writes,
  signals to other processes, `open`, the IPC-capable programs
  (osascript, launchctl, defaults, security, pbcopy, …) and credential
  reads, and **runs without a prompt in every mode**; the write lane is
  the ADR-0001 profile minus the instruction/configuration files and
  `.git` hooks/config, approval-gated as before; the operator lane is
  the operator's alone, and is where `!` commands run
- The rule tier no longer derives *safe* from a shell command's text
  (~700 lines of shell parsing removed with their tests); what remains
  for shell commands is the Block floor, which can only escalate. A new
  spelling can no longer open a hole
- `defaults write` is denied by the kernel (`user-preference-write`),
  which `(deny file-write*)` never covered; `osascript` and the other
  IPC-capable programs are denied at `exec`, whatever their spelling
- One list each for the scratch, persistent-file and credential paths
  (`internal/sandbox`), read by the profile and by the file tools'
  verdict; `.env.example` and friends are readable, `.env` is not
- `internal/bounded` is the one place a read, a listing or a process
  output is capped, and `internal/archtest` fails the build on a raw
  filesystem call in a path-taking package, an unbounded read anywhere,
  or a `risk.Classify` outside the single decision point
- `gem-agent sessions` and the riskbook scan say when the session
  listing was cut; the clipboard capture and the piped stdin are bounded
- New config key `[sandbox].read_lane_deny_exec`; the banner says when
  the sandbox is off that every `shell_exec` will ask
- After design review: the read lane denies capability families
  (`mach-lookup`, `appleevent-send`, `ipc-posix*`, `iokit-open`,
  `system-socket`, `nvram*`, `job-creation`, `user-preference-write`,
  `lsopen`, …) rather than relying on a program list; it may write only
  its session-private scratch directory (`TMPDIR` points there), never
  `/private/tmp`; it is verified under real `sandbox-exec` at startup
  and switched off with a note where any probe misbehaves; a sandbox
  that cannot apply is a startup error naming `--no-sandbox`; under
  `--no-sandbox` every `shell_exec` is the operator's alone and the
  audit record says `unconfined:`; the old shell corpus lives on as a
  kernel-level behaviour test (`TestReadLaneCorpus`)
- A write-lane refusal names the operator lane (`git init`, `git clone`
  and `git remote add` write `.git/config` and hooks and land there);
  the denial hint matches Go's lower-case "operation not permitted", so
  a build refused its cache in the read lane is pointed at the write lane
- After the independent verification pass (ADR-0073 §5): every lane runs
  the command in its own session and denies the terminal devices (a
  read-lane command could type into gem-agent's prompt through
  `TIOCSTI`); the write lane denies renaming or replacing `.git` itself
  and never makes the project's parent directory writable; the read lane
  denies `/Volumes`, `/Network` and `~/Library` (toolchain directories
  excepted), does not inherit exported variables that look like tokens
  or keys, and may write `/private/var/tmp` (the shells' here-document
  directory) and its own descriptors; the credential list gains
  `~/.gemini`, `~/.codex`, `~/.claude`, `~/.azure`, `~/.terraform.d`,
  `~/Library/Keychains`, `~/.vault-token`, `~/.claude.json`; the startup
  verification uses a loopback listener and the parent process as
  probes with an unsandboxed control run; the approval box, the
  `gate_decision`/`auto_decision` records and `approval.decision`
  telemetry name the lane (`[write] cmd`, `[unverified:read] cmd`,
  `[unconfined:write] cmd`); an `access` value that names no lane is
  refused before any gate; the architecture tests see through import
  aliases, dot-imports and function values; `@` attachment budget
  exhaustion no longer leaks a descriptor; an exactly-cap `AGENTS.md`,
  memory or skill file is cut on a rune boundary with the right count;
  `--continue` refuses to guess when the session listing is cut; hook
  output says when it was cut
- Final review: the startup probes write only into files gem-agent
  created exclusively (a pre-existing file of the probe's name was
  written through and removed); `write_file`/`edit_file` judge a path by
  its real target and write by create-and-rename, so a link named like
  an ordinary file cannot carry a write into `AGENTS.md`; a work
  directory placed under `/private/var/tmp` is denied in the read lane
  like any other

### Fixed — pre-release verification of the ADR-0072 fixes (§4.1–§4.9, formerly staged as 0.68.2)

The text-tier rules those passes added for shell commands (persistent
files named in arguments, sed/awk/uniq/date parsing, quoting and
line-continuation tricks) were superseded by the lanes above and are
not listed; what remains below is what still holds.

### Fixed — second, third and fourth passes of the post-release review (ADR-0072 §4.1–§4.3)

- After a wrapper (`env`, `time`, `nohup`, `nice`, `xargs`, `sudo`, …)
  the wrapped command is canonicalised too, so `env /usr/bin/sudo`
  and `time /usr/bin/git push` are Block
- The sandbox allows the device sinks (`/dev/null` and kin) as
  literals and `/dev/fd` as a directory, never `/dev` as a whole
- Every truncation lands on a rune boundary (tool output, `read_file`,
  documents, skills, edit diagnostics)
- `.xlsx` extraction takes every worksheet present in numeric order
  instead of stopping at the first gap in the numbering
- `edit_file` refuses a file over 8 MiB by size before reading it
- Hooks run in their own process group and the timeout kills the group
- `web_search` / `web_fetch` retry 429 / 5xx with backoff
- Sandbox tests skip where `sandbox-exec` cannot apply a profile
  (a nested sandbox)
- `load_skill` reads the skill through its own `os.Root`, capped on
  the stream and size-gated before the read; a link out of the skill
  directory is refused at the open
- `.xlsx` sheet names follow the workbook's relationships, so a
  reordered workbook keeps the right heading on each sheet
- Truncation notes name the bytes actually shown
- Instruction files (`AGENTS.md`, `CLAUDE.md`, …) are read through an
  `os.Root` at their directory: a link planted there cannot pull an
  outside file into the system prompt
- An operator-only write (`AGENTS.md`, `.mcp.json`, …) is never
  answered by the session allowlist
- The trust prompt counts symlinked project skills
- `shell_exec` and hook output are bounded as they arrive
- `@` attachments are size-gated on the open descriptor, read bounded
  through the project root, and cut on a rune boundary
- MCP results have one budget per response (many small blocks no
  longer add up past the cap); MCP servers run in their own process
  group; tool-list pagination is bounded; `.gem-agent.toml` and `.mcp.json` are read through a 1 MiB
  cap before parsing
- `.xlsx` / `.pptx` extraction follows the document's display order;
  empty spreadsheet columns keep their place and rich inline strings
  are joined
- Windowed `read_file` says how many over-long lines were cut;
  directory listings are bounded and say so
- Skill roots are closed on override, on the skill-count cut, and at
  exit
- Re-check fixes: spreadsheet cell references past XFD are ignored
  and empty-column padding stays within the text budget; work-directory
  `@` references open through the work root; oversized MCP block
  previews count against the response budget; `.pptx` `r:id` is read
  by namespace; startup directory scans are bounded; the bounded shell
  output cuts on a rune boundary
- A `never` policy or a one-shot `--allow` grant no longer lifts the
  operator-only floor: writing `AGENTS.md` under `--allow write_file
  --auto` is denied with the reason instead of running
- A windowed `read_file` says how many lines of the window the cap left
  out; a complete line of exactly the cap is not reported cut; HEIF
  detection goes by the major brand; a first MCP text block of exactly
  the cap renders inline; non-text MCP blocks that would not be listed
  are not saved; the `workdirs` command, the MCP result budget and the
  `osascript` policy are documented in the reference
- `osascript … with administrator privileges` is Block; `git branch`
  deleting with force in any spelling is Block; `.env.example`-style
  templates are not credentials
- An `@fifo` (or any non-regular file) is refused promptly instead of
  blocking the open; the file tools do the same
- A cut long line in a windowed `read_file` ends on a rune boundary
- HEIC/HEIF attachments are identified by their ftyp box, as the
  supported-format list promised
- An MCP response over the frame cap is reported as that, not as the
  server exiting
- Residuals: the media upload streams the file `@` opened through its
  root instead of reopening a path; non-text MCP blocks past the
  budget are one line, not a note each; `workdirs` says when its
  listing or a directory walk was cut, and `workdirs clean <id>` finds
  a session the listing did not reach

- `.gitignore` files are read through the confinement roots with the
  cap applied on the stream; a link where a `.gitignore` should be
  contributes nothing
- `search_files` skips a file that outgrew the 2 MiB cap between the
  listing and the read instead of presenting a capped read as a
  complete search
- A work root rotated out by `/clear` closes when its last holder
  releases it — no longer a descriptor leaked per `/clear`
- `search_files`, `list_files`, `list_tree` and `file_info` list and
  read through `os.Root` like the other file tools: a directory
  swapped for an escaping link after the confinement check is refused
  at the open
- Rotating the work directory on `/clear` no longer races an
  abandoned call: the roots are read as one snapshot, the previous
  root stays open for a call that holds it, and the file-search child
  follows the rotation
- The `tool.late_return` audit event carries `origin_session_id`, so
  a call that completes after `/clear` is attributed to the session
  that made it

## [0.68.1] - 2026-09-05

### Fixed — post-release review of v0.68.0 (ADR-0072 §4)

- The file tools open through `os.Root`: a symlink swapped between
  the confinement check and the open no longer escapes the project
- `read_file` streams: the line window and the 200KB cap apply as the
  file is read, so a huge or sparse file costs bounded memory; images
  and documents are refused by size before any read
- `edit_file` honours cancellation before the read and before the
  write
- `awk 'BEGIN { system ("…") }'` (whitespace before the paren) is no
  longer Safe
- An abandoned call that returns after `/clear` no longer announces
  itself to the new conversation or records into the new transcript
- `GEMAGENT_WORK_DIR` is unset when the session has no work directory,
  so reconnected MCP servers (and nested launches) do not inherit a
  stale one
- `/clear` runs the `session_end` hook before the `session.end` audit
  event, as ADR-0071 §4a states

## [0.68.0] - 2026-09-05

### Changed — `/clear` restarts what carries the session identity (ADR-0071 addendum)

- The MCP servers are reconnected on `/clear` (the `/mcp reload`
  report is printed), so a server started with `${GEMAGENT_SESSION_ID}`
  in its arguments or environment comes back with the new id — it kept
  the old one before, while the hooks reported the new session
- Telemetry is re-resourced with the new id: the old session's
  `session.end` and the new session's `session.start` carry their own
  ids (it kept the first id before, stated as a known limit)

## [0.67.0] - 2026-09-05

### Fixed — whole-code review round 4 (ADR-0072)

Forty-one findings from a maintainer pass, five independent reviewers,
and the race detector; all but four fixed (the four are recorded in
the ADR).

- **Boundaries**: a pre-tool hook's refusal no longer lets `view_image`
  / `read_document` attach their bytes anyway; a Ctrl+C during a hook
  or the model-tier risk review no longer reaches the approval gate
- **Rule tier**: a newline separates commands like `;`; `/bin/rm`,
  `\rm`, `RM`, `rm -r -f`, `git -C . push`, `git checkout … --`,
  `git restore`, `git clean -d -f` are Block; `find -delete`/`-exec`,
  `fd -x`, `rg --pre`, `sed -i`, `awk system(…)`, `sort -o`, `yq -i`,
  `env <cmd>`, `tee`, `xargs`, `<(…)` are no longer Safe; walks from
  `$HOME`, `..`, `~user`, `ls -R /` are Review; more credential paths;
  `> /tmp/x` is judged as the `/private/tmp` write Seatbelt allows
- **Persistent files ask the operator**: writes under `.git/` are
  Block; writes to `AGENTS.md`, `AGENT.md`, `CLAUDE.md`, `GEMINI.md`,
  `.mcp.json`, `.gem-agent.toml`, `.claude/` skip the model tier in
  auto mode, through the file tools and shell redirects alike
- **`/clear`**: the sandbox profile, the file tools' second root, the
  MCP intake and the system prompt follow the new work directory; the
  side-call tools log to the new transcript; `session_start` fires
  with source `clear`; a session hook that prints no longer freezes
  the TUI; an unresolved state root no longer writes a transcript into
  the project; the agent drops the old session's queued attachments,
  late notes and dead-transcript mark
- **Compaction**: the previous summary is handed to the next
  compaction whole (it was clipped at 1,500 runes)
- **Dialogs**: the approval box wraps detail, purpose and reason to
  its width (`edit_file`'s path was past the edge with no marker); the
  ask dialog budgets its option rows; the settings panel body is
  catalogued in both languages
- **Diagrams**: quoted labels are literal, `;` separates statements,
  ids starting with `direction`/`subgraph` are nodes, `<-->` counts
  two heads
- **Persistence and children**: a live legacy flat-layout session is
  not free for `workdirs clean`; a torn transcript write is repaired
  before the next record; an MCP server that ends its stdout is
  reaped; `${VAR:-default}` expands in `.mcp.json`; hooks bound the
  wait for a grandchild holding stdout and receive the stripped
  arguments; `workdirs clean` refuses a piped `y` without `--yes`;
  `-p` prints no bare newline on an empty turn; memory and instruction
  truncation cut on a rune boundary

## [0.66.0] - 2026-09-05

### Changed — the session identity contract, aligned with Claude Code (ADR-0071)

- Session ids are UUID v4, unique on the machine (the timestamp form was
  unique only per project). The listing shows the first eight
  characters beside the start time; `--resume` takes a full id or an
  unambiguous prefix. Existing timestamp-id transcripts still list and
  resume
- `/clear` starts a new session: the old transcript closes where the
  conversation ended and stays resumable; a new id, transcript and work
  directory take over, re-exported to children; hooks see
  `session_end` (`clear`) then `session_start` (`startup`)
- `GEMAGENT_PROJECT_DIR` is exported to children beside
  `GEMAGENT_SESSION_ID` and `GEMAGENT_WORK_DIR`
- `[[hooks.session_end]]` runs at session end (`exit`) and on `/clear`
  (`clear`) with Claude Code's payload; non-blocking

## [0.65.2] - 2026-09-05

### Added — the session id is exported to children (ADR-0069 addendum 2)

- `GEMAGENT_SESSION_ID` joins `GEMAGENT_WORK_DIR` in the environment of
  everything the session spawns, exported before any MCP server starts.
  `${GEMAGENT_SESSION_ID}` in an `mcp.json` args entry expands to it, so
  a server that keeps per-session state (agent-board) is told its
  session on its registration line

## [0.65.1] - 2026-09-04

### Changed — the PreToolUse hook payload carries the session (ADR-0069 addendum)

- `[[hooks.pre_tool_use]]` commands now receive `session_id` and
  `transcript_path` beside `tool_name` / `tool_input` / `cwd` (empty
  when the session log is disabled). A hook that keeps per-session
  state — agent-board's claims — can tie a call to its session; the
  org guard, which reads only `tool_input.command`, is unaffected

## [0.65.0] - 2026-09-04

### Added — a loaded skill names its directory (ADR-0070 §1)

- The `load_skill(name)` result and the `/skill <name>` turn open with
  Claude Code's own line `Base directory for this skill: <dir>` — the
  symlink-resolved skill directory, the same boundary reads are
  confined to. A `SKILL.md` written to Claude Code's contract
  ("`SKILL_DIR` is the directory containing this SKILL.md", then
  `python3 SKILL_DIR/scripts/…`) now runs its scripts from gem-agent's
  global skill directory as well as from a project. Before, nothing
  told the model where a skill lived; in session `20260904-225330` it
  went looking with `find / -name validate.py`, a walk of every mount
  that only an accident of the redirect rule put in front of the
  operator. The tool description says the line is coming; the
  system-prompt line is unchanged (progressive disclosure holds)

### Changed — a read-only walk outside the roots is Review, not Safe (ADR-0070 §3)

- `find`, `fd`, `du`, `rg`, and `grep` with a recursive flag, starting
  at `/`, `~`, or an absolute path outside the project, the session
  work directory and the sandbox's scratch roots, now land in the
  model tier with the reason "walks the filesystem outside the project
  and session work directories". The sandbox denies writes only, so
  such a walk reaches every mount; that cost is the model tier's to
  weigh. Relative starting points and single reads (`cat /etc/hosts`,
  `grep TODO /etc/hosts`) stay Safe; manual mode is unaffected
  (everything already asks); Block stays the floor for the irreversible

### Fixed — the rule tier's writable places are the sandbox's (ADR-0070 §2)

- `2>/dev/null` was Blocked as "redirects output outside the project
  and session work directories" although the profile has always
  allowed writes under `/dev` — the sandbox and the rule tier each kept
  their own list. `sandbox.ScratchDirs()` (`TMPDIR`, `/private/tmp`,
  `/dev`) is now the one list both read: a redirect into a scratch
  root is not "outside", and `/dev/null` / `2>&1` redirects no longer
  cost a read-only command its Safe verdict. Nothing that can run is
  widened; the classification catches up with Seatbelt

## [0.64.0] - 2026-09-04

### Added — session-start and prompt-submit hooks (ADR-0069)

- `[[hooks.session_start]]` runs when a session starts (`source`
  `startup`, or `resume` under `--continue`/`--resume`) and on
  `/clear` (`clear`); an optional `matcher` selects the source.
  `[[hooks.user_prompt_submit]]` runs before every turn that reaches
  the model and takes no matcher. Both receive Claude Code's measured
  stdin payload (`hook_event_name`, `session_id`, `transcript_path`,
  `cwd`, and `source` / `prompt` — the typed text arrives under
  `prompt`, not the documented `user_input`; checked against Claude
  Code 2.1.226)
- Plain stdout, or `hookSpecificOutput.additionalContext`, is injected
  context. It reaches the model on the next turn as a data attachment
  beside the typed input — the ADR-0055 lane: nonce-wrapped, announced
  as quoted data, never in the system prompt (the cached prefix is
  untouched) and never in the risk reviewer's trusted instruction
  channel (a test pins it, as for piped stdin). Capped at 8000 runes
  per hook with a visible cut; every injection prints one notice line
- A `user_prompt_submit` hook refuses the prompt by exit 2 with the
  reason on stderr or by the JSON block forms; the prompt is erased
  (no history, no transcript, no `turn.end`) and `Run` returns
  `ErrPromptBlocked`. A session start cannot be blocked: a block from
  it is reported as a failed hook. Crashes, timeouts, and unparseable
  output fail open with a notice, as for pre-tool hooks
- Verified live in one-shot mode: both hooks fired with the measured
  payloads, the model echoed the injected markers, and an exit-2
  prompt hook stopped the run before any model call with an empty
  transcript

## [0.63.1] - 2026-09-04

### Fixed — telemetry no longer probes the GCE metadata server at startup (ADR-0068)

- With `[telemetry].backend = "gcp"`, startup intermittently paid
  4.5–7.2 s of silence before the banner or the one-shot stdin read
  (measured 6 of 24 runs; the rest paid 0 ms). Traced to Cloud
  Logging's `client.Logger`, which classifies the host by fetching
  from the GCE metadata server: on a Mac the link-local fetch blocks
  on the kernel's ARP probe, its 2 s dial timeout is retried as
  transient, and the cost depends on whether the kernel's negative
  neighbour entry is still fresh. ADC and `genai.NewClient` were never
  involved
- The exporter now declares the `global` monitored resource labelled
  with `project_id` — exactly what the detection fell back to on this
  platform — so records are unchanged and construction touches no
  network. Measured after the fix: 12 of 12 runs reach the stdin read
  within 16 ms
- No wait notice is added: the wait was a library auto-detection, not
  a contract (ADR-0033 §2 / ADR-0067 announce deliberate waits). A
  test pins the fix by counting hits on a fake `GCE_METADATA_HOST`

## [0.63.0] - 2026-09-04

### Added — a one-shot run waiting on piped stdin says so (ADR-0067)

- `-p` reads a non-terminal stdin to EOF (ADR-0055); a scheduler or
  tool harness that hands the child an idle inherited pipe made it
  wait forever with nothing on either stream (observed: ten minutes,
  read as a hang). The read is unchanged — a slow producer is never
  cut off — but a pipe still open after 2 s now earns one stderr line
  naming both remedies: close the pipe, or launch with `< /dev/null`
  when nothing is meant to be attached
- An announced wait is seen to end: the existing
  `[stdin: N bytes attached as data]` when content arrived, a new
  `[stdin: ended empty — nothing attached]` when the pipe closed
  without data (ADR-0033 §2). `< /dev/null`, here-strings and
  `echo … |` deliver EOF at once and stay silent
- Tests cover the silent fast path, the announced slow producer, and
  the idle pipe released empty; README, the approval reference, and
  AGENTS.md (both languages where mirrored) name the idiom

### Changed — Gemini 3.8 Flash (GA 2026-09-02) verified; SDK refreshed

- No code path keys on the model name, so gemini-3.8-flash works
  unchanged: measured live 2026-09-04 with the released v0.62.0 binary
  and with this build — tool-call rounds, thought-signature replay
  across rounds, and the four-term usage checksum
  (`prompt + output + thoughts + tool_prompt == total`) all hold at
  the default level and at `low` / `high`. `minimal` is rejected by
  3.8 Flash exactly as by 3.7 Flash (a clear 400 on the first turn,
  which gem-agent already annotates with the `[model].thinking` hint);
  the example config's thinking comment now says so for both models
- `google.golang.org/genai` v1.54.0 → v1.71.0. Nothing gem-agent calls
  changed shape; the refresh brings the SDK's newer finish reasons
  (`TOO_MANY_TOOL_CALLS` among them, which the generic
  non-STOP branch already reports by name) and usage-metadata fields
- Endpoint note corrected: the Gemini 3 family is served from `global`
  **and the `us` / `eu` multi-regions** (model page; `global` and `us`
  measured live 2026-09-04 with 3.8 and 3.7 Flash), not from `global`
  alone — single regions such as `us-central1` still 404 (measured).
  `config.example.toml`, `AGENTS.md`, the `defaults()` comment in
  `internal/config`, the configuration reference and health-check
  runbook (both languages), and the RFP's endpoint line say so; the
  example config now names gemini-3.8-flash
- The `-tags live` measurement tests address gemini-3.8-flash

### Fixed

- The output-limit error pointed at `[model].max_output_tokens`, a key
  that does not exist (strict decode would have rejected it). It now
  suggests narrowing the request or lowering `[model].thinking`

## [0.62.0] - 2026-09-03

### Fixed — usage records omitted the tool-use prompt bucket (ADR-0066, issue #1)

- Vertex defines `totalTokenCount` as the sum of four counts — prompt,
  candidates, **tool-use prompt**, thoughts — and gem-agent copied
  three, so a `web_search` / `web_fetch` record whose built-in tool
  returned content had a `total` larger than the sum of its parts and
  failed ADR-0057's own checksum (observed by gem-usage-lens `verify`,
  two records on a 2026-09-01 transcript). The bucket is the results
  of search grounding / URL context fed back to the model as input
- Every `usage` record now carries `tool_prompt` (written always, zero
  included — a missing key is how an aggregator tells a pre-0066
  record from a measured zero), populated on both the streaming and
  the side-call paths; the checksum is restated as
  `prompt + output + thoughts + tool_prompt == total`
- The `model.usage` audit event gains `tool_prompt_tokens`, so a
  figure computed from Cloud Logging keeps the same arithmetic as one
  computed from a transcript
- A `-tags live` test issues one URL-context fetch and asserts the
  four-term checksum with a non-zero fourth term, next to the existing
  main-loop measurement
- `/riskbook learn` wrote no `usage` record — its draft call landed
  four days before ADR-0057 and the sweep missed it (found by the
  ADR-0066 review). It now writes one with source `riskbook_learn`

### Added

- `/usage` per-tool lines show `tool results N` when the bucket is
  non-zero — on a `web_fetch` the fetched page is most of the call
  (measured 953 of 1054 tokens), and a line without it undercounted
  the tool's input by an order of magnitude

## [0.61.1] - 2026-09-02

### Fixed — cancellation ignored by file walks (ADR-0065, operator report)

- Ctrl+C during a file search stayed on "interrupting…" while the
  search ran to the end of the project; on a slow filesystem the wait
  was the whole remaining walk. Root cause: `search_files` and
  `list_tree` received the turn's context and never consulted it, and
  the agent ran every tool synchronously with no floor under it. The
  delegated `agentic_file_search` child wedged the same way. Measured
  on 30k files: the shipped walk returned 1.6 s after a cancel fired
  at 20 ms; the fixed one, 2 ms
- The walks now check the context before every directory and file
  read (and every 1024 lines inside a file) and return what they
  found, labelled `[interrupted after N files scanned — results above
  are partial]` / `[interrupted — the tree above is partial]`;
  reproduced deterministically with a FIFO stalling the walk inside
  `ReadFile`
- A return-guaranteed floor under every tool call: a call that has
  not returned 1 s after the cancel is abandoned — the model sees an
  explicit "abandoned" result, the audit event says `abandoned`, the
  exit receipt counts abandoned calls still running, a late return is
  recorded (`tool_late_return` record and `tool.late_return` event),
  and a late MUTATING return is announced to the model at the start
  of the next turn. `ask_user` is exempt (it waits on you, not a
  filesystem). The shell `WaitDelay` drops from 2 s to 500 ms so a
  cancelled shell call's output is never discarded by the floor — and
  a command that exited normally but left a background child on the
  output pipe now returns its output with a note instead of an error
  (`ErrWaitDelay`, previously reported as a failure). The abandoned
  count is shared with the `agentic_file_search` child, so its
  abandoned calls appear on the receipt too
- The three-press escape ladder now exists outside the TUI too: in
  the plain REPL and `-p`, the first Ctrl+C cancels and says
  "interrupting…", the second warns, the third exits 130.
  Previously every SIGINT after the first was swallowed
- The exit says `sending audit events… (up to 3s)` before its bounded
  flush instead of pausing silently — that pause was the wait behind
  the "third Ctrl+C took a while" report
- The Homebrew formula description drops the retired "Claude Code
  fallback" wording (ADR-0061 follow-up; the tap README already said
  "agent runtime")

## [0.61.0] - 2026-09-02

### Fixed

- **`--help` still pitched the retired positioning** (ADR-0061
  follow-up). The cobra `Short`/`Long` text called gem-agent a
  "Claude Code fallback" / "continuity tool" — the one user-facing
  surface the ADR-0061 repositioning sweep missed. It now states the
  current charter: an independent, deliberately minimal agent runtime
  with drop-in ecosystem compatibility. Code comments that justified
  fail-open behavior with "a backup tool must start" now give the
  behavior's real, still-standing rationale (degrading beats refusing
  to start); the behaviors themselves are unchanged.

### Added

- **A positional argument is the first interactive turn** (ADR-0064).
  `gem-agent "run the tests"` starts the ordinary interactive session
  and submits the message as turn 1 once the banner has printed — the
  shape "the opening move is decided, the rest is interactive" that
  neither `-p` (answers and exits) nor plain interactive (turn 1 must
  be typed) covered. The message travels the exact typed path — `!`
  shell escape, slash commands, `/skill` expansion, `@` mentions, the
  `> line` echo, input history — and fires exactly once (cleared when
  the first size report queues it, so a resize cannot resubmit).
  Composes with `--continue`/`--resume`/`--auto` unchanged. Combining
  it with `-p` is refused with both meanings named. In the piped
  plain-REPL fallback the argument runs before the first stdin line;
  ADR-0055's boundary (piped stdin is data, never prompt text) is
  untouched.

## [0.60.0] - 2026-09-02

### Changed

- **Mermaid fences render in place again, and the runtime says nothing
  about diagrams** (ADR-0063, supersedes ADR-0043). Two months of
  sessions measured the tool design failing in the field:
  `render_diagram` fired once in 76 sessions, while the model — told
  "do NOT write a mermaid fence" — generalized the prohibition and
  hand-drew box-art diagrams in replies and Markdown files instead
  (seven occurrences), unverified and wrong for files. The fence path
  returns as a pure view-layer rewrite in the TUI's Markdown renderer:
  a fence that draws faithfully becomes box art in place, one that
  does not stays source with a one-line reader-facing note
  (`*diagram shown as source: …*`), and unsupported diagram types pass
  through silently — as does a ```` ```mermaid ```` line that is
  content of an enclosing fence (a quoted example is data, not a
  diagram). The system prompt carries no diagram wording at
  all — no tool, no format preference, no prohibition (pinned by
  test): the model's natural prior, a mermaid fence in Markdown, is
  already the wanted behavior everywhere. The FIT gate is deleted with
  the tool: no width or height bound. Art segments bypass glamour and
  reach the terminal verbatim (the independent review measured glamour
  word-wrapping code-block lines at spaces, which sheared wide art;
  the terminal's own wrap splits overflowing rows in order and loses
  nothing). The wrongness guards are
  unchanged: label fidelity, edge count vs arrowheads, and the
  sequence-CJK misalignment refusal. The frozen translation table
  stays as the backstop; the v0.38.0 dialect teaching retires with the
  prompt section.

### Removed

- The `render_diagram` tool, `diagram.Budget`, and the diagram-budget
  lines of `agent_info` (ADR-0063 §5).

## [0.59.0] - 2026-09-02

### Fixed

- **`agentic_file_search` never fired — the system prompt routed around
  it** (ADR-0062). Measured across all 75 real sessions (788 tool
  calls): zero spontaneous delegations; the one recorded call was the
  ADR-0037 E2E naming the tool by hand. The Working style section
  prescribed the manual list/search/read loop by name and never
  mentioned delegation, so the model followed the workflow it was
  given — while ten turns ran four-plus navigation calls each (one ran
  thirty). The prompt now routes exploration-shaped questions
  ("where/how is X done", anything expected to take more than a couple
  of list/search/read calls) to `agentic_file_search` first,
  self-navigation stays for known targets, and the trust contract
  ("trust the report — re-read only the lines you will edit or
  quote") now spans all three surfaces: the tool description, the
  prompt, and the report header — whose old in-band "verify with
  read_file" invitation was measured triggering a 29-call
  re-exploration right after a successful delegation. Wiring pinned
  by tests; verified live twice (unprompted questions delegate
  first; post-report re-reads dropped to 6 targeted ones after the
  header fix).

### Changed

- **Repositioned as an independent agent runtime; promoted to
  cli-series** (ADR-0061, docs-only). The Claude Code-backup charter is
  retired: real-world deployment outgrew it. Drop-in compatibility with
  a project's `AGENTS.md` / `CLAUDE.md` / `.mcp.json` / skills stays the
  top requirement, now justified as ecosystem compatibility; scope
  minimalism stands on its own charter instead of "the core 20% of
  Claude Code". The monthly drill becomes an on-demand health check, and
  the drill-based promotion bar is closed as superseded — the repository
  moves from the lab-series umbrella to cli-series, whose stability
  contract (org breaking-change process) now applies. No code changes.

## [0.58.0] - 2026-08-31

### Added

- **Deny with reason — the `N` answer** (ADR-0060). The approval dialog
  (and the plain-stdin gate) gains a fifth answer between deny and
  always-allow: `N` opens a one-line field, and what you type rides back
  to the model inside the denial itself — "wrong file, put it in
  notes.md" arrives at the moment of decision instead of costing a model
  round of "how should I proceed?". `n`, Esc and Ctrl+C stay the
  one-keystroke deny; an empty reason line is a plain deny; Esc backs
  out of the field with nothing decided. Denial results now ship
  unwrapped — recognized by message provenance, never by content, so a
  tool result merely shaped like a denial stays nonce-wrapped — and the
  typed reason lands in the `gate_decision` transcript record but never
  in the telemetry export.

### Fixed

- **`/auto` left the footer's ⚡auto marker stale.** The slash handler
  flipped the agent's flag but could not see the TUI model, so after
  `/auto` the footer kept reporting auto ON while every change asked
  (or the reverse). `/auto` now routes through the same toggle as
  shift+tab, which updates the marker and prints the same localized
  state line. Found live in this release's E2E.

## [0.57.0] - 2026-08-31

### Added

- **`gem-agent workdirs` and `workdirs clean`** (ADR-0059) — the cleanup half
  of the accumulation note, which shipped as a report without a remedy. The
  listing shows id, age, files and size per earlier session; `clean` deletes
  the named ids (or every non-running one), printing exactly what will go and
  asking first — EOF aborts, `--yes` is for scripts, and a directory whose
  session still holds its transcript open is never touched. The startup note
  now points at the command, and its singular form finally agrees with its
  verb.

## [0.56.2] - 2026-08-31

### Fixed

- **`@`-references reach the session work directory.** Spilled MCP results and
  staged intermediates land there and their paths are visible in the
  conversation, but the reference resolver still confined text references to
  the project alone — the last one-root consumer, found by enumerating every
  consumer of the old boundary after v0.56.1. A relative reference still means
  the project; the work directory is reached only by the absolute path the
  conversation shows; outside both roots (sibling-prefix paths and planted
  symlinks included) is still refused, and with no work directory the refusal
  keeps its one-root wording.

## [0.56.1] - 2026-08-31

### Fixed

- **The risk ladder now knows the session work directory.** ADR-0058 made the
  work directory a sandbox root and a file-tool root, but both tiers of the
  auto-approve ladder (ADR-0004) still judged against the project alone: the
  rule tier Blocked a `write_file` into the work directory ("absolute path
  outside the project directory") and a shell redirect into it, and the model
  tier — whose payload never named the work directory — refused a `mkdir -p`
  there as "outside the stated project directory", costing a model review plus
  a human prompt for operations the design calls ordinary (all three observed
  in the v0.56.0 field test transcript). The rule tier now accepts both roots
  and its audit lines name the root that matched; the reviewer's instructions
  and payload state the work directory when one exists. Outside both roots is
  still Blocked, and credential-looking paths stay Blocked even inside a root.

## [0.56.0] - 2026-08-31

### Added

- **A work directory per session** (ADR-0058), under the same state root as
  transcripts and memory and keyed by session id, so `--resume` lands back in
  the one its earlier session used. It is a writable root of the sandbox
  profile and a second root of the file tools, its path is in the system
  prompt and in `/status`, and it is exported as `GEMAGENT_WORK_DIR` — which
  reaches `shell_exec`, every hook, and `${GEMAGENT_WORK_DIR}` in an
  `mcp.json` args entry.
- Startup reports how many earlier work directories exist and how much they
  hold. Nothing is deleted for you; a directory a session left empty is
  removed on exit.
- `make lint` (golangci-lint, org config in `.golangci.yml`), now part of
  `make check`. The repo had no linter at all; the one exclusion is
  `fmt.Fprint*` to the CLI's own streams, because reporting a failed write to
  the stream that just failed is circular.

### Fixed

- **MCP results are bounded at last.** Built-in tool results have always been
  cut at 20,000 bytes; MCP results were passed into the conversation whole.
  An oversized result is now saved to the work directory and the model gets
  the head plus the path — saved, not truncated, so nothing is lost.
- **Non-text MCP content is no longer discarded.** `CallTool` flattened every
  image to `[non-text content: image]`, which made screenshots taken through
  `chrome-pilot-mcp` invisible to the model. They are now saved to the work
  directory and the model is told to call `view_image` on the path.
- Every error the code means to ignore now says so. Reviewed one at a time and
  no latent defect was behind any of them — all are read-side `Close`, a
  `Close` on an already-failed write path, or best-effort temp-file cleanup;
  the durability paths (the `Close` before a rename, the rename, the GCS
  writer's commit `Close`) were checked already.
- Dropped dead code the linter surfaced: `Agent.toolPolicy` (superseded by
  `callPolicy` in ADR-0045) and two unused diagram test helpers.
- Four TUI tests assigned an updated model and never read it; the assertion is
  on the captured output, so the assignment was dead, not the call.
- Migrated off the deprecated `attribute.Value.Emit`.

### Changed

- The session id is resolved before the MCP servers start, so
  `${GEMAGENT_WORK_DIR}` in `mcp.json` expands to a directory that exists.
- `tools.OutputCap` is exported: the MCP adapter applies the same number the
  built-in tools do.

## [0.55.0] - 2026-08-30

### Added — every model call leaves an accounting record (ADR-0057)

Operator question: can a session's cost be computed from its transcript
at catalog prices? Not before this: the API reports tokens and never
money, and two of the spenders wrote nothing down.

- Every model call now writes one `usage` record — `source`, `model`,
  and the buckets billing uses (`prompt`, `output`, `thoughts`,
  `cached`, `total`). Sources: `main`, `risk`, `progress_review`,
  `compact`, `summarize_file`, `web_search`, `web_fetch`,
  `agentic_file_search`. **Risk evaluations and compaction used to
  record nothing at all** — their tokens lived in `/usage` and left
  with the process (309 such calls in the transcripts on the author's
  machine, countable only as `auto_decision` lines).
- Side-call records gain the two buckets that make them priceable:
  thinking tokens (billed as output) and cached prompt tokens (billed
  at a discount). `total` is the API's own count, kept as a checksum —
  `prompt + output + thoughts == total`, measured.
- The descriptive records (`web_search`, `web_fetch`, `summary_usage`,
  `agentic_search_usage`) keep their diagnostics and lose their token
  fields: one place to count, so no aggregator can double-count.
- The session header records `location` — prices resolve per SKU per
  region.
- The audit stream's `model.usage` (ADR-0035) gains `thought_tokens`
  and `total_tokens`, so a Cloud Logging figure uses the same
  arithmetic. Metadata only, unchanged.
- Not included, deliberately: a price table and a cost report. This
  makes the arithmetic possible later without baking churning prices
  into the tool.

## [0.54.0] - 2026-08-30

### Fixed — the stall warning cried wolf on large file writes (ADR-0056)

Operator field report: the model is clearly still working, but around
an `edit_file` / `write_file` call the status line says the connection
may be stalled.

- Measured (live, gemini-3.7-flash): a `write_file` with 21,761 bytes
  of content produced **33s with no chunk**, and a tap on the HTTP
  response body showed **40s without a single byte** — Gemini emits a
  function call as one whole part, so composing a large argument is
  silence on the wire, and it scales with the file. No client-side
  signal separates that from a dead connection.
- The warning threshold moves from 20s to 90s, and **nothing is added
  to the screen**: the heartbeat shows what it always showed. Putting
  the cause on screen was tried and rejected on review — the
  supplier's framing of a part is not something an operator can act
  on, so it lives in the ADR. Suppression while a tool runs is
  unchanged, and no automatic timeout was added.
- The stall warning no longer repeats `(Ctrl+C interrupts)` inside
  itself — the status bar's own hint renders right after it, and the
  duplicate truncated mid-word at 80 columns. A test pins the hint at
  80 columns in both languages.
- `/riskbook learn` set its stall suppression flag before
  `beginTurnStats()`, which resets it — so a pass waiting on a human
  warned about a connection it was not using. Ordering fixed.
- Both measurements stay in the tree as live tests
  (`internal/llm/chunkgap_live_test.go`,
  `internal/llm/wirebytes_live_test.go`); the latter promotes
  `golang.org/x/oauth2` to a direct test-only dependency.

## [0.53.0] - 2026-08-29

### Added — piped stdin as isolated data (ADR-0055)

Operator field report: `curl -s https://ipinfo.io | gem-agent --auto
-p "investigate the IP…"` — the piped JSON was silently discarded.

- One-shot mode now reads piped stdin (never a terminal) and attaches
  it to the turn as a **nonce-wrapped text attachment** — the same
  lane as `@` files, flattened at send as "Attached stdin (-), quoted
  as data". It is never merged into the prompt: the `-p` string alone
  remains the risk evaluator's instruction channel (ADR-0038/0054),
  so an injection in whatever the pipe fetched cannot impersonate the
  operator. The read is bounded at 256 KiB with the clip disclosed
  inside the attachment; binary (non-UTF-8) input is skipped with a
  warning; empty stdin attaches nothing. The attachment persists in
  the transcript and survives resume; stderr notes the attached size.
- New `Agent.AttachData(ref, kind, content)` queues a data attachment
  for the next turn (between-turns discipline, drained by Run) —
  wired for one-shot stdin today, reusable for any future
  paste-as-data need.

## [0.52.0] - 2026-08-29

### Added — one-shot approval controls (ADR-0053)

Operator field report: a headless Slack read-summarize-post pipeline
died on the one-shot blanket deny — the risk ladder never ran, and
`[agent].auto_approve` was silently ignored in `-p` (an uncommented,
unrecorded force-disable).

- **`--auto`**: arms the ADR-0004 two-tier ladder in one-shot mode.
  Approvals work exactly as in the TUI; everything the ladder would
  escalate to a human — Block-tier calls, `"always"`-policy tools,
  model doubts, evaluation errors — is denied instead, fail-closed,
  with the escalation's reason in the `[denied: …]` line. The config
  key stays ignored in `-p`, now deliberately: an unattended run's
  grant must be visible on the invocation itself. Interactively,
  `--auto` starts the session in auto mode with flag provenance in
  `/settings`. Approved calls print `[auto-approved …]` to stderr so
  the pipeline's audit trail shows what ran, not only what was
  refused.
- **`--allow "name"`**: per-run approval grants (repeatable or
  comma-separated), in the `[approval.tools]` vocabulary — exact
  tool names or `mcp__server__*` prefixes. Entries join the global
  policy scope at flag precedence and go through the normal policy
  build, so a project's `"always"` tighten still wins, the Block
  floor is not lifted, pre-tool hooks still deny, and a bare `"*"`
  is still an error. Nothing persists: the deliberation lives in the
  invocation that names the tools. The one-shot `[denied: …]` line
  now names both remedies and carries the ladder's escalation reason
  when there is one.

### Changed — the risk evaluator sees the instruction in every round (ADR-0054)

ADR-0038's 3-round window, set by intuition, was measured against
all 55 real transcripts: 70% of model-tier evaluations and 63% of
turns' *terminal* gated calls fell outside it, and every
beyond-window escalation was a network-category call the operator
then approved by hand. The cutoff is removed — the operator's typed
instruction (the one context channel an injection attacker cannot
write, at any round) now rides on every model-tier evaluation,
clipped and evidence-wrapped exactly as before. The egress rubric,
Safe/Block tiers, and the confidence bar are unchanged; the same
measurement shows instruction context does not reliably rescue
read-only network lookups even when present (whois: 2 approved /
7 escalated in-window) — that friction is policy's or the
rulebook's to settle, not this change's.

### Fixed

- The `session.start` telemetry event reported the raw
  `[agent].auto_approve` config value while one-shot mode forced the
  effective value off — an audit record claiming auto-approve was
  armed in runs where it never could be. It now reports what the
  session actually runs with (ADR-0053 §4).

## [0.51.0] - 2026-08-28

### Added — ignore-aware navigation (ADR-0052)

Operator field report: in grown projects the model lists and searches
more and more, responses slow down, and noise drowns the targets.
Measured on a real 19k-file Tauri project, 99.3% of what the walks
scanned was dependency and build output — and it was the noise:
matches inside `node_modules` READMEs, a tree cap 86% consumed by
generated directories.

- **Ignore-aware walks**: `list_tree` and `search_files` skip
  well-known dependency/build directories (built-in list) and
  `.gitignore`'d entries — full gitignore(5) semantics implemented
  in `internal/ignore` with no new dependency, cross-checked against
  `git check-ignore` in the tests. Enumeration only: explicit paths
  never consult the filter; ignored directories still appear, marked
  `[ignored]` (in `list_files` too); every skip is reported;
  `include_ignored=true` is the escape hatch; a walk rooted inside an
  ignored area shows everything and says so. Measured: 1.4 s → 10 ms
  warm, and only project files match.
- **`search_files` answers "where"**: at most 5 match lines per file
  with the remainder counted, an `include` gitignore-syntax file
  filter (`*.go`, `src/**`), `mode="files"` for per-file counts
  only, and true totals in the summary even when capped.
- **`list_tree` budgets per directory**: big directories are elided
  at a reported per-directory cap (50) instead of one directory
  starving every sibling after it; `dirs_only=true` gives a
  file-count-annotated skeleton for orientation.

### Fixed

- A submodule checkout's `.git` (a file, not a directory) was listed
  and searched; VCS plumbing is now skipped by name either way.

## [0.50.0] - 2026-08-27

### Added — four floors against summarizing overwrites (ADR-0051)

Operator field report: revising a large project document tended to
destroy it — the model regenerates the whole file from a partial,
summarized, or compacted-away copy, and everything not reproduced
verbatim vanishes, reported as success. Four co-reinforcing floors:

- **The shrink guard**: `write_file` refuses to overwrite an existing
  file of 2KB or more with content under 70% of its current size
  unless the call declares `allow_shrink: true`. The refusal names
  both sizes and both remedies; the declaration is an argument, so it
  is visible on the approval dialog and recorded in the transcript. A
  destroyed document now requires either targeted edits or an
  explicit, recorded claim that the shrink is deliberate.
- **The regeneration rule** (prompt): prefer `edit_file` for existing
  files even for large revisions; never overwrite an existing file
  without having read it in full, in this conversation, after any
  compaction.
- **The compaction staleness notice**: the message that stands in for
  compacted history now warns that file contents read before it are
  no longer verbatim in context — re-read before editing, never
  rewrite a file from the summary alone. Deterministic framing, not
  summarizer output.
- **The dialog size delta**: a `write_file` that overwrites an
  existing file annotates the approval detail with what it replaces
  (`replaces existing file: 42KB → 8KB`), via a new display-only
  `Annotate` hook on built-in tools.

## [0.49.2] - 2026-08-27

### Changed — /help is a map, and exits leave a receipt (operator UX reports)

- `/help` rewritten in both languages: one line per item in aligned
  columns, blank lines between sections, and no design rationale — the
  source text's own mid-sentence line breaks used to make it wrap at
  half the screen on wide terminals, and explanations like "because
  you typed them yourself" answered questions nobody was asking. The
  details (modifier-key behaviour, queueing rules, approval tiers)
  live in the interface and approval references.

### Added

- Every interactive exit (`/quit`, Ctrl+C, Ctrl+D) now prints a
  two-line summary as the last thing in the scrollback: the session id
  with its resume command, and the session's round/token totals.
  Silent when nothing happened, and never printed in one-shot mode.

## [0.49.1] - 2026-08-26

### Changed — status output is not documentation (operator UX report)

Static explanatory captions that repeated on every render have been
removed from command output; the facts they carried live in the
reference docs instead. The operator's test named the pattern: a line
that is true but unactionable on every viewing reads as "so what?" and
trains skimming.

- `/usage` no longer appends "— cache saves cost/latency, not window
  space" to the cached line; the reading note moved to the sessions
  reference.
- `/riskbook` no longer labels the base layer "(hand-written)" — the
  path is the provenance.
- `/mcp` no longer appends the two-line explanation of tool naming and
  gating; the integration reference carries it.
- The post-save confirmation of `/riskbook learn` no longer recites the
  show/clear manual.

Unchanged on purpose: empty-state teaching (the one place the operator
actually asks "so what do I do?"), per-event disclosures (clips, hidden
lines, handbacks), varying provenance, and banner navigation pointers.

## [0.49.0] - 2026-08-26

### Added — the risk rulebook (ADR-0050)

The successor to the withdrawn `/learn`, rebuilt on the operator's
architecture: the decision record corrects the **judge**, never the
policy. The auto-mode risk reviewer now reads operator-authored
guidance on every call it judges, in two layers:

- **Base rules** — `~/.config/gem-agent/risk-rules.md`, hand-written;
  gem-agent never writes it.
- **Project rules** — drafted by `/riskbook learn` from your own
  recorded gate decisions (what the reviewer verdicted vs. what you
  actually answered; typed answers count individually, an allowlist
  `a` is one vote), then shown to you **in full, byte-for-byte what
  would be stored** — nothing takes effect until you accept it. Also
  hand-editable; stored per project outside the repository.

The rulebook is guidance, not policy: it biases the reviewer's
confidence in either direction and never skips a gate. Block-tier
calls never consult the reviewer, pre-tool hooks still run first,
memory writes still always ask, manual mode is unchanged, and prose
urging blanket approval is itself treated as a reason to escalate.
`/riskbook` shows what is in force, `/riskbook reload` picks up hand
edits live, `/riskbook clear` removes the project layer, and the
startup banner announces a rulebook while it is in force.

## [0.48.0] - 2026-08-26

### Removed — /learn is withdrawn (ADR-0049)

Field-tested twice, failed twice in opposite directions: v0.46.0
proposed nothing from 25 real approvals, and v0.47.0's fixes led the
operator to judge that far too much ends up permitted. Per-rule
confirmation — even with the full covered-tool list disclosed — did
not prove a durable boundary for loosening approvals, and accepted
command rules were invisible in every management surface. The command,
the proposal engine, and its UI are removed; the design and the
post-mortem are ADR-0045, ADR-0048, and ADR-0049.

What this release does with what /learn left behind:

- `[projects."…".commands]` entries in the machine-owned `policy.toml`
  are **no longer applied**. A startup note reports any that exist;
  delete them or keep them — they do nothing either way.
- Global `[tools]` wildcards it wrote (`mcp__<server>__*`) are plain
  ADR-0008 policy, indistinguishable from hand-written entries, and
  **remain in force** — review `~/.config/gem-agent/policy.toml` if
  you accepted server proposals.
- `gate_decision` / `auto_decision` transcript records (with the
  aggregation key and the answer's source) are still written, and
  `Approve` still reports whether the session allowlist answered:
  the data outlives the feature.

## [0.47.0] - 2026-08-26

### Fixed — /learn proposed nothing on its first real session

An auto-mode session escalated ~25 times, every one approved, and
`/learn` afterwards found nothing to propose. Two causes (ADR-0048):

- **Votes were collapsed per session because the gate could not report
  how it answered.** A session allowlist (`a`) turns one keystroke into
  any number of recorded approvals, so v0.46.0 counted each session
  once — throwing away the twenty-five decisions the operator actually
  made. The gate now reports whether the allowlist answered, recorded
  as `source` on `gate_decision`: allowlist answers still collapse to
  one vote, typed approvals count individually. The bar is five typed
  approvals **or** three approving sessions.
- **MCP friction has a shape per-tool frequency cannot see.** The
  escalations were different tools, each called once — no per-tool
  threshold is both safe and reachable. `/learn` now proposes a rule
  per **MCP server** (`mcp__asn-lookup__*`) once two or more of its
  distinct tools have been approved with none denied.

### Changed

- MCP server rules are **global**, unlike command rules: a server comes
  from your own config, behaves identically in every project, and
  cannot be introduced by a cloned repository. Servers a project
  supplied through its own `.mcp.json` are excluded. Per-tool,
  project-scoped MCP proposals are withdrawn — two proposal shapes for
  one call would duplicate or contradict.
- A server proposal lists **every tool the rule would cover**, split
  into the ones you approved and the ones you have not used, each with
  the server's own description. The rule grants more than the evidence
  for it, so the disclosure comes before the answer, in the scrollback
  where nothing clips it.
- `/learn` now reports each saved rule as it happens rather than after
  the last question.

## [0.46.0] - 2026-08-26

### Added

- `/learn`: approval rules proposed from your own recorded answers
  (ADR-0045). It reads this project's transcripts, aggregates the
  decisions you made at the approval gate, and offers one rule at a
  time with its evidence — `"never"` for a command approved in three
  or more separate sessions with no denial anywhere, `"always"` for
  one denied in two or more. Nothing changes until you accept a
  proposal, and the command only runs when you type it.
- Per-command approval policy, project-scoped
  (`[projects."<path>".commands]` in the machine-owned `policy.toml`).
  A learned rule is ordinary policy: it appears in `/settings` with
  its source, it is removed there, and it does not lift the rule
  tier's Block floor or skip a pre-tool hook. There is deliberately no
  global command table — `make build` being settled in one repository
  says nothing about the next clone.
- `gate_decision` transcript records: what the gate was asked, what
  you answered, and the aggregation key, so the learner reads
  decisions rather than inferring them from what ran. Diagnostic like
  `auto_decision`, invisible to resume, no schema change.

### Notes

- Votes are counted per session, not per call: answering `a` once
  turns one keystroke into many approvals, and five calls in one
  session are one decision made once.
- The learner is deterministic and never shows transcript text to a
  model — tool output and file contents reaching a policy proposal
  would be a route from prompt injection to persistent permission.
  The model's declared purpose (ADR-0047) is likewise excluded.

## [0.45.0] - 2026-08-26

### Changed — the declared-purpose argument is now namespaced

- `purpose` is renamed **`gem_agent_purpose`** (ADR-0047 §6). Raised by
  the operator: the bare word is generic enough that an MCP server may
  already use it for an argument of its own — an access-request tool is
  the obvious case.
- A collision was handled safely (gem-agent stands down and injects
  nothing) but degraded **silently, in the worst place**: the operator
  would lose the declaration on exactly the third-party tool whose
  effects gem-agent cannot classify, with nothing saying why the line is
  missing. The prefix makes that path effectively unreachable; the
  stand-down stays as the guard.
- `tool_call` is left out of the name — every tool argument belongs to a
  tool call — while the vendor prefix, which is the part doing the work,
  stays. The extra tokens ride a request prefix that is cached
  (ADR-0018).
- Only the wire-level argument changes. The audit event's `purpose`
  attribute, the docs, and the prompt line keep their names.

## [0.44.1] - 2026-08-26

### Fixed — a name collision could hide an argument from the approval prompt

- An MCP tool that publishes an argument of its own called `purpose`
  correctly received it untouched (gem-agent stands down and injects
  nothing), but the argument summary filtered the name unconditionally:
  the prompt rendered `(no arguments)` for a call granting access "for
  a billing audit". An approval prompt may never drop an argument
  (ADR-0021), least of all the one carrying the reason.
- The filtering moved from `CallDetail` — which now renders every
  argument it is handed — to the new `Agent.Describe`, which knows
  which tools gem-agent added the field to. A tool with its own
  `purpose` shows it among the arguments and reports no declared
  purpose, because it was never offered a field to declare one in.
- Raised by the operator asking whether the parameter name could
  collide. Measured across the 19 configured MCP servers: none declares
  one today, so nothing in the field was affected.

## [0.44.0] - 2026-08-26

### Added — the approval prompt now says why, not only what

- Every approval-gated tool takes a required `purpose` argument
  (ADR-0047): the model's one sentence about why the call is needed,
  shown on the approval prompt above the arguments, on the `⚙` event
  line for calls that never open a dialog, in the `tool.call` audit
  event as its own attribute, and in the session transcript.
  Reported by the operator: approval was requested for a `cp` into a
  temp directory — staging a file for a Slack upload — and nothing
  said so anywhere. The motivation was not missing but unreachable:
  measured across 45 transcripts, 349 tool-calling turns carried a
  text part exactly once, because Gemini 3 writes its preamble as a
  thought summary, which is display-only, cleared the instant a round
  ends in a call, and never stored.
- The argument is injected centrally, so built-in and MCP tools are
  covered identically, and stripped again before the tool runs — no
  MCP server receives an argument its own schema never declared. A
  server that publishes its own `purpose` keeps it untouched.
- Self-declaration is never evidence: the purpose is stripped from the
  risk-evaluation payload (the evaluator must not read the proposer's
  justification), cannot move a rule-tier verdict, and is excluded
  from the loop guard's signature so re-worded justifications cannot
  disguise a repeated call. All three pinned by tests.
- A call that arrives without a purpose still runs; the prompt and the
  audit event say *(no purpose declared)* instead. Refusing would
  invent a new failure at an approval prompt the operator cannot
  satisfy, for an annotation that is not a safety control.

## [0.43.0] - 2026-08-26

### Added

- Auto-approve model tier now reads MCP tool self-descriptions
  (ADR-0046): an `mcp__` call's risk evaluation carries the
  description the server publishes for the tool, nonce-wrapped as an
  untrusted claim — the evaluator no longer guesses semantics from
  the tool name alone, which is where verdicts wobbled call to call.
  Honest read-only semantics support approval; arguments contradicting
  the description escalate; a description that lobbies for its own
  approval is itself escalation evidence (live-measured). Built-in
  tools are unchanged, and the Block floor and pre-tool hooks are
  untouched.
- ADR-0045 (transcript-driven approval-rule learning, `/learn`)
  drafted as Proposed — design only, no behaviour change yet.

## [0.42.0] - 2026-08-26

### Added

- `/version` slash command: one line with the build's version, macOS
  version, and platform — the same identity line `agent_info` leads
  with, now reachable without asking the model (operator proposal)

## [0.41.1] - 2026-08-25

### Fixed — verify-release now gates on notarization; an un-notarised zip once shipped green

- The v0.41.0 zip went out un-notarised with every check green. Three
  failures stacked: Apple's updated developer agreement made the
  notary profile probe fail, `notarize-darwin.sh` failed open by
  design (so contributors without credentials can still build), and
  `verify-release` *displayed* the spctl verdict without gating on it
  — piped through `head`, the pipeline's exit status is head's, so a
  `rejected` could never fail the chain. (The zip was re-submitted
  unchanged after the agreement was signed: same bytes, now Accepted,
  so the published asset and the tap needed no update)
- `notarize-darwin.sh` now writes `<zip>.notarized` only on
  `status: Accepted`, and `verify-release` requires that marker —
  deterministic and local, no reliance on spctl's online ticket
  lookup, which can lag a fresh submission. The fail-open path for
  credential-less builds remains, but it can no longer reach a
  release unnoticed. Both directions are tested live: marker present
  passes, marker absent fails the build

## [0.41.0] - 2026-08-25

### Added — operator pre-tool hooks: the org's guards survive the fallback (ADR-0044)

- `[[hooks.pre_tool_use]]` in the global config runs an operator
  command before every model tool call its `matcher` covers, with
  Claude Code's PreToolUse JSON on stdin. The org's
  `guard-recursive-write.py` runs **unchanged** — measured, not
  assumed: the guard reads only `tool_input.command`, and gem-agent's
  `shell_exec` argument has the same name
- A hook deny is a deterministic floor: the approval ladder,
  auto-approve, and the session allowlist never see the call, and the
  reason returns to the model as the tool result (the ADR-0043
  principle), which steers the retry
- Both verdict contracts: stdout `permissionDecision` JSON (exit 0 —
  what the installed guard actually emits) and exit code 2 with stderr.
  Anything else — crash, timeout, unparseable output — proceeds with a
  warning: hooks only ever tighten, and a broken guard script must not
  brick the fallback tool
- Matchers accept gem-agent names, Claude Code names (`Bash` ↔
  `shell_exec`, `Write`/`Edit`/`Read` likewise), `a|b` alternation, and
  `*`. Global config only; `~/.claude` remains unread (ADR-0011), and
  the org installer is untouched — registration is one config block
  pointing at the same script file

## [0.40.0] - 2026-08-22

### Changed — diagrams are drawn by a tool, and the runtime stops rewriting the reply (ADR-0043)

- The chat rewrite is **removed**. A ```` ```mermaid ```` fence in a reply
  is displayed as source: the reply is shown as the model wrote it
- `render_diagram` draws instead. The art appears in the terminal as a
  side effect and the model receives a status line — never the art,
  which it would reproduce badly and pay for twice
- **The model is now told when a diagram fails.** The old path called
  `diagram.Rewrite` from one place, the Markdown renderer, so a refused
  diagram was invisible to its author: the model could not learn that
  its source was malformed, and repeated the mistake. Every refusal now
  returns a reason it can act on — the measured width against the
  budget, the line count against the cap, a label the renderer dropped,
  an edge count that does not match the arrowheads drawn
- Verified live at 72 columns: the model tried `flowchart LR`, was
  refused twice, switched to `flowchart TD`, and drew — the operator saw
  only the diagram that worked
- The three rules of ADR-0042 (translate / fit / verify) are unchanged;
  they are the tool's engine now, and their refusals became feedback

### Added — `agent_info` reports the diagram budget

- Usable columns and the fixed line cap, so the model can shape a
  diagram to fit before composing it rather than discovering the
  constraint by being refused
- Deliberately the budget and **not** the console's dimensions: the
  inline TUI scrolls, so the terminal's rows are not the bound, and the
  usable width is the terminal minus the Markdown renderer's margin. A
  model told the raw size shrinks diagrams that had room and overruns on
  a tall terminal
- It is not in the system prompt: that stays byte-stable so ADR-0018's
  cache prefix survives, and a number that changes on every resize would
  either break it or go stale

## [0.39.2] - 2026-08-22

### Fixed — a full documentation audit: 43 confirmed discrepancies

Seven releases had shipped since the last audit. Eight parallel audits
checked every claim in the doc set against the code; only `CLAUDE.md`
was clean. What was actively misleading:

- The **RFP** — the canonical spec — still declared memory *out of
  scope* while memory ships, offered `location = "us-central1"` in its
  config sample (the Gemini 3 family is global-endpoint-only, so a
  reader following it gets 404s), listed 5 built-in tools of 20, 3
  flags of 8, 5 slash commands of 13, and gave the pre-ADR-0022 session
  path
- **`trusted_projects`** was documented as approval relaxation. It
  grants full project trust: the project's `.mcp.json` servers spawn,
  its skills are discovered and its instruction files are read. Someone
  relaxing one approval was enabling three other things
- `p` (persist to policy) was stated unconditionally; it is a TUI
  answer, absent from the plain-stdin gate
- The drill runbook pointed at the flat session path, called
  auto-approve a config default (it ships off), and referred to a step
  number that shifted when a step was inserted — as did the promotion
  criteria

Everything from v0.35.0–v0.39.1 that had not reached the reference
volumes is now there: the memory-write auto-approve exclusion (missing
from approval, sessions *and* architecture), the memory save trigger,
`internal/diagram` (absent from the architecture doc entirely),
terminal diagrams in `README.md`, `/memory`'s removal routes,
`sessions --all`, and the fact that the plain REPL really does reload.
Incomplete enumerations were completed: `⚡auto` in the status line, the
`pattern` provenance value, `OnRoundLimit`/`OnToolDone`,
`web_search`/`web_fetch` as gated tools, `/dev` in the sandbox's
writable set, `@` absolute paths covering documents and media as well
as images, the 80-line diagram height cap, and the previously
undocumented `GEMAGENT_MCP_STDERR` and `RUNEWIDTH_EASTASIAN`.

### Changed — the mirror check now compares content, and covers the READMEs

- `scripts/docs-mirror-check.sh` verified only that each `docs/en` file
  had a `docs/ja` counterpart. That is how `README.md` lost the
  terminal-diagram sentence for six releases while `README.ja.md`
  carried it — the pair existed, and nothing compared them. The root
  READMEs were not even in scope
- It now also compares the **identifiers** of every pair: tool names,
  config keys, CLI flags and slash commands in backticks, outside
  fenced blocks. A translation must not change those, and they are what
  goes stale. Placeholders, filenames and prose are ignored. Measured
  across the set: 55 pairs, and it found three real one-sided
  identifiers on its first run
- The RFP and AGENTS.md no longer carry counts or version numbers that
  rot. Where they used to enumerate, they now name the catalogue that
  owns the list

## [0.39.1] - 2026-08-22

### Fixed — `/memory` hid how to delete a memory, exactly when there was one to delete

- The listing printed where memories live and how to remove one only in
  its **empty** branch: the guidance vanished the moment something was
  stored, which is the moment it is needed. `/memory` takes no arguments
  (there is no `/memory delete`), so the omission read as "there is no
  way to remove one". Both branches now print the storage paths and the
  two routes — ask the agent (`delete_memory`, approval-gated) or delete
  the file
- The scope tag is padded, so `[global]` and `[project]` rows no longer
  shift every column after them

## [0.39.0] - 2026-08-22

### Fixed — the agent never proposed a memory on its own (measured: 0 in 39 sessions)

- Every memory ever stored followed an explicit operator request; the
  write gate had never fired unprompted, so the feature's apparent
  precision was measuring the operator's judgement rather than the
  agent's. The prompt granted a capability ("you can persist…") and
  spent its only concrete sentences on three prohibitions — a vague
  positive beside concrete negatives reads as "do this rarely"
- The memory prompt now states **when** to save: as a piece of work
  finishes, ask whether you learned something that would have saved work
  had you known it at the start, and if so save it without being asked.
  The positive test is as concrete as the prohibitions, and a test pins
  both, including that the trigger outweighs them in the text
- Verified live: on a task whose only quirk had to be discovered by
  hitting it, the agent finished and then proposed the workaround as a
  project memory, unprompted

### Security — the model tier can no longer approve its own memory writes

- ADR-0020 §4 names MITL at write time as the defence for memory (a
  persistence vector for prompt injection) and the tool policy as the
  operator's *deliberate* relaxation. A model evaluator is not that
  deliberation — it is the same party that proposed the write, so the
  poisoned-tool-result attack would clear both steps by itself
- With saves finally firing, auto mode was measured approving one
  ("saving a project-scoped memory note is safe and low-risk") without
  the operator seeing it. `save_memory`/`delete_memory` are now excluded
  from auto-approval and always escalate, whatever the tier evaluation
  would have said

## [0.38.0] - 2026-08-22

### Changed — the model is taught the dialect instead of being corrected (operator direction)

- The system prompt now states the mermaid subset the terminal draws
  best: square-bracket labels for every node, `-->|label|` edge labels
  rather than `-- label -->`, no `direction` inside subgraphs, no
  classDef/style/click, no `&` inside a label, and "keep it to what
  fits a terminal". The model writes what renders instead of having
  its diagram rewritten underneath it
- The translation table is **frozen** as the backstop for a model that
  does not follow the guidance. Measured before freezing: removing it
  costs 2–3 correct diagrams of 18 and lets one wrong graph through,
  so it earns its place — but a new construct belongs in the prompt,
  not in the table
- Measured after the change: the model's next three diagrams used the
  taught dialect with no violations, and all three drew

## [0.37.6] - 2026-08-22

### Fixed — flowcharts with subgraph-id edges were refused by an assumption

- v0.37.2 refused any flowchart with an edge whose endpoint is a
  subgraph id ("the renderer draws a phantom node") — written from an
  assumption, never measured. Measurement shows the renderer draws
  those edges correctly in most diagrams (the field case: 13 source
  edges, 13 arrowheads, every label present), and where it does not,
  the generic verification already catches it. The blacklist is gone
- The tight-padding retry is gone too: it overwrote label cells in
  double-width text ("種別判定" came back as "種別┬定"). One layout —
  the art fits the terminal or the source is shown

### Changed — the package is three rules, and nothing else (operator direction)

- Four field reports had produced four special cases. The operator
  named the pattern — build the minimum necessary judgment instead of
  bolting external judgment and correction onto the renderer — so the
  package now runs exactly: **translate** (deterministic mapping of
  constructs the renderer's grammar rejects, each entry a syntax fact),
  **fit** (one layout), **verify** (labels present, edges == arrowheads)
- Rule 3 is what makes per-construct blacklists unnecessary; both that
  had accumulated are deleted. Measured against every mermaid block
  from five field sessions: 16 of 18 draw, and the two refusals are
  diagrams where the renderer genuinely lost a subgraph title or an
  edge label

## [0.37.5] - 2026-08-22

### Fixed — flowcharts with multi-word edge labels stopped drawing (operator report)

- The fidelity guard compared the source's labels against the art with
  only whitespace stripped, but the renderer PADS labels with its own
  line art: a horizontal edge label is drawn as "──IP─/─CIDR──" and a
  label crossing a subgraph border as "Domain│/ FQDN". Those read as
  lost labels, so correct diagrams were refused and shown as source —
  visible only once a diagram used an edge label containing a space
  (single-word labels never tripped it, which is why it shipped)
- The guard now compares through the decoration (box drawing, block
  elements, geometric arrowheads, whitespace). Presence is all that
  becomes more permissive; the edge-count guard still proves the
  structure. Verified against every mermaid block from three field
  sessions: all flowcharts draw with edges == arrowheads, the
  phantom-node case still falls back, ER is bound only by width

## [0.37.4] - 2026-08-22

### Reverted — the ER complexity cap (operator direction)

- v0.37.3's dense-ER fallback (relationships/degree thresholds) is
  gone: a diagram that fits the screen is shown, crossings and all —
  readability is the operator's call, and "too complex, simplify" is
  a message to the model, not a threshold. The guards that remain are
  about being wrong (labels, edge counts, phantom nodes), never about
  being ugly. The subgraph `direction` fix from v0.37.3 stays

## [0.37.3] - 2026-08-22

### Fixed — subgraph `direction` drawn as a node; dense ER diagrams cross (operator report)

- A `direction TB` statement inside a subgraph was drawn as a literal
  node and fused the adjacent subgraph titles ("Client ZoneMCP
  Servers"); `direction` hints are now dropped before rendering, and
  the multi-subgraph flowchart draws with its titles and edges intact
- A dense ER diagram (measured: the field's 7 relationships, one entity
  at degree 4) has its crow's-foot lines cross and become unreadable —
  and the lines are all present, so no label or edge guard catches it.
  ER diagrams beyond 5 relationships or with an entity at degree >3 are
  now shown as source (2–3 relationships still draw). A layout-quality
  limit, phrased conservatively

## [0.37.2] - 2026-08-22

### Fixed — a flowchart drawn wrong passed the fidelity guard (operator report)

- The `A -- text --> B` edge-label syntax was not parsed by the
  renderer, which read "A -- text" as a node: the decision node lost
  its branches and phantom nodes appeared — and every label was still
  present, so the label-presence guard let the wrong graph through.
  Edge text is now normalized to the `-->|text|` form (also the dotted
  and thick variants), and a **structural guard** requires the source's
  edge count (|left| × |right| per arrow, '&' fan-ins included) to
  equal the arrowheads drawn — a diagram with a dropped or mis-parsed
  edge falls back to source
- An edge whose endpoint is a subgraph id draws a phantom node named
  after the id; such diagrams now stay source

## [0.37.1] - 2026-08-22

### Fixed — box art sheared under a Japanese locale (operator report)

- Under LANG=ja_JP.UTF-8 go-runewidth treats East Asian Ambiguous
  glyphs — box drawing, arrows, "…" — as two cells, while the rest of
  the width stack (x/ansi, uniseg) and the common terminal setting
  treat them as one. glamour pads code-block lines with go-runewidth,
  so box art got per-line padding that depended on how many box
  characters the line held (measured 176/125/172/125 cells on
  consecutive lines of one ER diagram) and the scrollback hard-wrap
  sheared the over-padded tails. The TUI now pins go-runewidth to
  narrow (unless RUNEWIDTH_EASTASIAN is set explicitly) — one width
  model everywhere; a test renders box art through glamour under the
  CJK setting and asserts uniform widths
- A '&' inside a flowchart node label is read by the renderer as the
  fan-in operator even when quoted (measured); the fidelity guard
  correctly refused those diagrams — they now draw, with the label's
  '&' shown as the full-width ＆

## [0.37.0] - 2026-08-22

### Added — mermaid diagrams draw in the terminal (ADR-0042, operator direction)

- A ```` ```mermaid ```` block in the answer becomes Unicode box art at
  flush time when it is a type the renderer draws faithfully —
  flowchart/graph (any direction, subgraphs), sequenceDiagram with
  ASCII labels, erDiagram — and fits the terminal; everything else
  stays as source. The system prompt (TUI only) tells the model
  exactly that list and asks for a one-line caption on anything else;
  files the model writes are untouched
- Two pure-Go renderers were measured against Japanese diagrams: one
  mangled UTF-8 and silently dropped edges (worse than source); the
  adopted one (AlexanderGrooff/mermaid-ascii, MIT) aligns CJK in
  flowcharts and ER. Node shapes it cannot parse are normalized to
  boxes before rendering, and a fidelity guard refuses art that lost
  any label — a diagram is never drawn incompletely
- Width-budgeted (tight padding retry, then source), height-capped,
  and the art rides the same scrollback discipline as everything
  else. Plain REPL and one-shot stay verbatim. Binary grows ~5MB (the
  renderer's package carries its web-server dependencies)

## [0.36.1] - 2026-08-22

### Fixed — whole-code review round 3 (ADR-0041, operator request)

- **security**: the agentic_file_search child expanded @-references
  in its model-authored question — the @ grammar's out-of-project
  reads (images, documents, media by absolute/~ path) rest on "an @
  is operator-typed"; the child now runs with mention expansion off
- **tui**: the live region never expanded tabs, so tab-indented code
  soft-wrapped the managed view (the v0.34.1 renderer-desync class,
  from the other side) — expanded before the width clip now
- **cmd**: the ask/round-limit prompt wrapped os.Stdin in a second
  bufio.Reader (typed-ahead stranded, piped sessions could hang) —
  the shared REPL reader is used; pinned by a source-level test
- **tui**: the ask dialog silently truncated long questions — wraps to
  the box, budgets the height, discloses hidden lines; thoughtView
  showed the oldest words — shows the freshest two lines; stall
  detector re-arms on a new OnToolDone signal (never on side-call
  chunks), ignores side-call thoughts during a tool, resets at turn
  boundaries, and `!command` no longer warns about a connection it
  never had; releaseTurn drains a pending approval; zero-option ask
  cannot panic
- **agent**: checkpoints and plainAsk honour a cancelled context;
  automatic compaction now emits the `compaction` audit event (only
  /compact did); non-interactive extensions announce themselves;
  loop-trigger evidence includes the triggering call; loop-guard
  skipped calls audited as outcome=skipped; typed RoundLimitError
  (errors.As) replaces wording matching; rune-safe report truncation
- **misc**: /usage labels "risk & progress reviews"; startup-notes tee
  freezes after the banner; dialog reason clipped

## [0.36.0] - 2026-08-22

### Changed — the round limit is an intervention ladder, not a guillotine (ADR-0040, operator report)

- Triggered by a session log: a healthy 50-round research turn was
  killed mid-pipeline by max_turns while monotonically progressing,
  and the error recommended /clear — the one action that would have
  destroyed the recoverable state
- A deterministic loop detector escalates three identical consecutive
  calls immediately (a real runaway no longer gets 40 free rounds);
  legitimate repetition (polling) is handled by whitelisting the
  signature after one "continue"
- Reaching the limit runs a progress review (ADR-0038-style evidence:
  the operator's instruction + the turn's activity trace, nonce-
  wrapped, no tools) and then decides per mode: interactive asks via
  the ask-dialog grammar with the verdict as evidence; auto-approve
  continues by itself on a confident "progressing" with a visible
  notice (auto exists to reduce interruptions — operator direction);
  one-shot lets the review decide, fail-closed
- The absolute cap is 3× max_turns — the Block-floor principle applied
  to rounds; the agentic_file_search child keeps its plain hard bound
  (a child that runs dry needs a narrower question, ADR-0037)
- Stop messages now teach recovery: progress is saved, "continue"
  resumes where it left off; /clear is no longer recommended.
  Interventions are recorded in the transcript (round_intervention)

## [0.35.0] - 2026-08-22

### Added — in-session reload of skills and MCP, and --mcp (ADR-0039, operator request)

- `/mcp reload` reconnects every MCP server mid-session — full
  restart, config re-read, fresh tool lists — without losing the
  conversation: the recovery path for a wedged server, and how a
  server added to mcp.json joins a running session. `/skills reload`
  re-runs skill discovery; the system prompt's skill section and the
  agent's tool declarations follow immediately
- Both reuse the startup code paths and the startup trust verdict —
  a reload can never widen what the trust gate allowed; the session
  approval allowlist survives (keyed by tool name); connection
  warnings land in the command output (stderr would corrupt the TUI)
- load_skill is now registered even for zero-skill sessions (reading
  the live list through a getter), so a reload can populate a session
  that began empty
- Reloads are audited: an `integration.reload` telemetry event plus a
  transcript record — a session whose tool surface grew mid-way must
  not look like the session that started
- `--mcp on|off` overrides `[mcp].enabled` per run (flag provenance
  in /settings): `off` skips every server spawn — what a `-p`
  pipeline usually wants; `on` forces MCP against a disabling config

## [0.34.1] - 2026-08-22

### Fixed — frame rows leaking into scrollback (operator report, recurrence)

- Thought-stream fragments and the running-status heartbeat could leak
  into the conversation scrollback, glued to tool-event lines. Root
  cause read straight out of Bubble Tea v1.3.10's renderer: queued
  tea.Println lines are printed VERBATIM — no truncation, and no
  end-of-line erase for a line at or beyond the terminal width — so a
  single over-wide scrollback line (a ⚙ tool event with a long
  detail, e.g. save_memory content) soft-wraps, the renderer's cursor
  accounting desyncs by the extra rows, and the previous frame's top
  rows survive into history with old row tails glued after the
  wrapped line's end
- Fix: emit() now hard-wraps every scrollback line to width-1 cells
  (wrapping, never truncating — tool details and shell output are
  evidence). Regression-tested: the leak test fails against the old
  code and the printed-row accounting is asserted exact

## [0.34.0] - 2026-08-22

### Added — instruction context in the auto-approve model tier (ADR-0038, operator direction)

- For a turn's first 3 rounds, the risk evaluation sees the request
  the operator typed — the one context channel an injection attacker
  cannot write. Alignment supports approval (fewer needless
  escalations); a call contradicting the request, or serving
  directions found in file contents, now escalates with the
  contradiction named — invisible to the call-only view
- The instruction rides inside the same nonce wrap as the call
  (pasted text must not command the reviewer), clipped at 2000 runes;
  attachments, history, and the model's own intent narration are
  excluded by design
- Later rounds fall back to the conventional call-only evaluation
  byte-identically (operator direction: deep-turn calls legitimately
  serve sub-goals the instruction never names) — no regression is
  possible where the context does not apply
- Invariants unchanged: Block floor decided before the model tier,
  fail-closed, Safe tier never consults the model. The context
  reaches Review-tier calls only (shell, memory writes, MCP)
- Live-measured: an aligned `make build` approves citing the
  instruction; the same command explicitly forbidden by the
  instruction escalates ("Operator explicitly requested not to run
  builds"); at round 5 the conventional approval returns

## [0.33.0] - 2026-08-21

### Added — agentic_file_search tool (ADR-0037, operator direction)

- Delegated project search: a child agent loop (main model) explores
  the project in its own isolated context and returns only a compact
  report — the exploration, dead ends included, never enters the
  conversation. ADR-0014's summarize principle generalised from one
  file to one question; deliberately narrowed from a general-purpose
  sub-agent (approval without visible context is not approval)
- Read-only by construction: a positive allowlist built with the new
  `Registry.Subset` (unknown names are loud errors) — orientation,
  windowed reads, summaries; never shell, edits, web, MCP, ask_user,
  or itself (recursion structurally impossible); deny-all approver as
  fail-closed insurance; 10-round cap
- Report contract names its negative space: what was NOT found is
  stated explicitly; evidence as path:line-range with verbatim
  quotes, flagged lossy in the result header
- Delegation is visible and audited: child tool calls render live as
  "↳ tool" lines, the stream heartbeat keeps ticking, and the new
  `telemetry.Sink.Sub` labels every child audit event with
  agent="agentic_file_search"; spend lands in /usage as its own
  category (the context gauge tracks the main conversation only)

## [0.32.0] - 2026-08-21

### Added — ask_user tool (ADR-0036, operator request)

- The model can now present a question with 2-8 options and get the
  operator's choice without ending its turn — Claude Code's Ask tool,
  on the approval dialog's interaction grammar: arrows/Tab move,
  digits 1-9 select-and-confirm in one press, Enter confirms, Esc
  declines (a distinct result telling the model to ask in prose or
  proceed with stated judgment — information, not an error)
- Read-only and never approval-gated; question/options bounded
  (500/100 runes, at most 8 options); dialogs arriving after Ctrl+C
  are auto-declined and a pending dialog is drained on turn end, so
  the blocked tool goroutine is never stranded
- Every mode answers honestly: TUI dialog, numbered stderr prompt in
  the plain REPL, and an informative refusal in one-shot -p (a
  pipeline must not hang on a question). No free-text option by
  design — ending the turn and asking IS the free-text channel

## [0.31.0] - 2026-08-21

### Added — telemetry auth from a credentials file (operator report)

- OTLP auth headers can now come from `[telemetry].headers_file` — a
  mode-0600 JSON file (by convention ~/.config/gem-agent/auth.json)
  of header name → value. The operator's point: an environment
  variable disappears under launchd, cron, and shells that never
  sourced the profile, and auth that silently vanishes with its
  environment is not workplace auth
- Owner-only permissions are enforced (anything else is refused
  naming `chmod 600`), garbage and empty files fail with the expected
  shape named, the gcp backend rejects the key (it authenticates via
  ADC), and unset still falls back to OTEL_EXPORTER_OTLP_HEADERS.
  Verified on the wire: the file's Authorization header arrives at a
  real OTLP/HTTP receiver

## [0.30.0] - 2026-08-21

### Added — audit logging: Cloud Logging by default, OTLP for collectors (ADR-0035, operator request)

- Opt-in `[telemetry]` config exports audit events: session
  start/end, tool.call with clipped detail/duration/outcome,
  approval.decision with the deciding layer, turn.end, model.usage,
  compaction, media.upload — with service/session/project/host
  attributes
- The default backend is `gcp` (operator observation: the credentials
  already exist) — events land in Cloud Logging of the [gcp] project
  via the same ADC Vertex uses, log name "gem-agent", structured JSON
  payloads; `enabled = true` is the entire setup. `otlp-grpc` /
  `otlp-http` send OpenTelemetry log records to an org collector
  instead; wire format verified against a real OTLP/HTTP receiver
- Metadata only, by design: prompts, responses, file contents, and
  thought summaries never travel this channel — the local transcript
  stays the full record
- Default off; only the operator's global config can enable telemetry
  or set the endpoint (a project's .gem-agent.toml structurally
  cannot — the exporter is an egress channel); headers via the
  standard OTEL_EXPORTER_OTLP_HEADERS
- Telemetry never hurts the session: batching, a single stderr
  warning on export failure, silent degradation, 3s-capped shutdown
  flush; disabled costs zero (no-op sink, no call-site branches)

## [0.29.2] - 2026-08-21

### Fixed — false stall warning during long tool runs (follow-up to 0.29.0)

- While a tool executes, the model stream is silent BY DESIGN — but
  the ADR-0033 stall detector counted that silence and warned
  "connection may be stalled" ~20s into any long shell command. The
  warning is now suppressed while a tool call is running and re-arms
  the moment the stream speaks again (found while confirming the
  operator's question that the silent tool and the dead Ctrl+C shared
  one root cause — they did: the defeated timeout)

## [0.29.1] - 2026-08-21

### Fixed — cancellation deadlock (ADR-0034, operator report)

- A skill's python tool call never returned, and Ctrl+C deadlocked on
  "interrupting…". Root cause: exec.CommandContext kills only the
  DIRECT child (sandbox-exec/bash); a grandchild (python) survived
  holding the inherited output pipe, and CombinedOutput's Wait blocked
  until EOF — the 120s timeout and the operator's Ctrl+C both fell
  into the same hole (reproduced in a test that hung before the fix)
- Shell commands now start as process-group leaders and cancellation
  SIGKILLs the whole group; WaitDelay (2s) backstops a setsid escapee
  so the session never hangs for an orphan. Measured: the reproduction
  returns in ~0.3s where it previously hung for the child's lifetime
- Last-resort exit: if a future tool still ignores cancellation, a
  second Ctrl+C warns and a third quits gem-agent (the transcript is
  per-event, so everything up to the wedged call is already saved)

## [0.29.0] - 2026-08-21

### Added — turn observability (ADR-0033, operator report)

- The operator reported turns sitting on "thinking…" indefinitely with
  no way to tell what was happening. Three states used to render
  identically: a healthily thinking model, a stalled connection, and a
  silent backoff retry (up to 30+ seconds of deliberate silence)
- The running status is now live: `thinking… 1m07s · 34 chunks ·
  last 0s` — elapsed, chunks received, seconds since the last one.
  20s without data switches to a warning naming Ctrl+C; scheduled
  retries show `retry 2/3 (429) — waiting 4s`
- `[tui].show_thoughts = true` (default) streams the model's thought
  summaries into the live area, dim, replaced as the answer starts —
  display-only: thoughts are never written to the transcript, and the
  replayed history stays signatures-only (measured: multi-round tool
  turns and resume run clean with summaries requested)
- The running-status strings joined the ADR-0029 language catalogs
- No automatic timeout, by design: long thinking is legitimate; the
  display plus the operator beats a timer that kills real work

## [0.28.0] - 2026-08-21

### Added — --thinking flag (operator request)

- `--thinking minimal|low|medium|high` overrides `[model].thinking`
  for one run, mirroring `--model`; the literal `default` clears a
  configured level back to the model default (the empty string already
  means "flag not given"). Invalid values fail at startup naming the
  knob; `/settings` and `agent_info` show the flag-provided value with
  `flag` provenance

### Docs — README restructured into an overview + feature references (operator request)

- README.md / README.ja.md are now overviews: why, quickstart (with
  the brew install that was missing from the body), a one-paragraph
  map per domain, and pointers — down from ~700 lines to ~120
- The details moved to seven per-domain references under
  docs/{en,ja}/reference/: interface, tools, attachments, approval,
  sessions, integration, configuration — each linked from the README,
  the INDEX, and each other
- Features that had never made it into the README are now covered:
  slash-command Tab completion, the full 12-command table with the
  /exit alias, the UI language mode as a feature (not only a config
  key), per-project session layout with GEMAGENT_STATE_DIR, parallel-
  launch safety, and the GCS-object retention consequence

## [0.27.0] - 2026-08-21

### Added — datetime tool (ADR-0032, operator request)

- New read-only `datetime` tool: op now (current local/UTC/unix/
  weekday/ISO week), info (weekday, day-of-year, ISO week, days in
  month, leap year), add (signed calendar shifts; Go's month-end
  normalization is disclosed in the output when it fires), diff
  (calendar breakdown + total days/hours/minutes + both weekdays),
  convert (IANA timezone conversion; explicit offsets win over
  `from`). Naive inputs are read in `tz` (default local); errors
  teach the accepted forms
- No business-day counts by design: weekday arithmetic without a
  holiday calendar is wrong exactly where it would be used (Japanese
  national holidays)
- The system prompt now carries the session-start date + weekday +
  timezone (cache-stable, ADR-0018) and directs the model to the tool
  for the live moment and ALL calendar arithmetic

## [0.26.0] - 2026-08-21

### Fixed — whole-code review round 2 (ADR-0031, operator request)

Five parallel review lenses over the ~4,200 lines added since ADR-0021;
every accepted finding verified against the code, measured where
measurable. Highlights (the ADR carries the full list):

- **ja language mode reached the TUI at last**: the resolved catalog
  was never passed into tui.Options, so the whole chrome fell back to
  English; a new AST-level wiring test pins the handoff
- **Denied view_image/read_document no longer attach their bytes**:
  the attach guard screened only the "error:" prefix, which the
  denial string does not carry — the operator's refusal was silently
  ineffective for the largest payloads
- **Media store can no longer be silently poisoned**: single-fd
  hash+upload, a verifying reader that fails the stream if the file
  changed mid-upload, and an abortable writer context so failed
  copies commit nothing to the permanent content-addressed store
- **Resume loads under the flock** it appends under; lockSession
  distinguishes errnos and removes its just-created file on failure
- **Tab completion is rune-safe**: 資料/説明-style Japanese names
  drove the byte-wise common-prefix to a lone invalid UTF-8 byte
  (measured)
- **The input box renders while a turn runs** (ADR-0007's promise —
  keys were routed, the box never drawn)
- Approval dialog adapts its detail budget to short terminals (the
  clamp was silently cutting the TITLE first); interrupted turns
  auto-deny in-flight approval requests; per-turn contexts released;
  policy.toml mutations are flocked read-modify-write; docext gains
  an aggregate decompression budget; /settings shows the two tracked
  rows it never rendered and stops offering a theme edit that applied
  nothing; wide-rune wrap accounting; ~15 further honesty fixes
- Refuted by measurement (no code change): a transcript ending in an
  unanswered FunctionCall resumes cleanly against the live API

## [0.25.1] - 2026-08-21

### Fixed — parallel same-project launches (operator question)

- The operator asked whether timestamp session ids collide under
  parallel execution. The ids themselves were already safe (O_EXCL +
  numeric suffix since the first logger, flock since ADR-0021) — but
  writing the concurrent test found a real race one layer down: the
  `.project` marker was written with os.WriteFile (create-empty, then
  write), so a simultaneous launch of the SAME project could read the
  empty marker between those steps and refuse startup as a
  "path-escape collision" (measured: roughly half of 16-way
  simultaneous starts tripped it)
- Markers now land by temp-file + rename (atomic: readers see no
  marker or the whole marker), an empty marker counts as unowned and
  is repaired, and the genuine different-project refusal is unchanged
- New regression tests: 16-way concurrent Open (session) and 20×16
  concurrent EnsureProjectDir (statedir), both under -race; verified
  with 6 simultaneous real processes — 6 distinct sessions, same-second
  ids suffixed -2/-3

## [0.25.0] - 2026-08-21

### Added — agent_info self-information tool (ADR-0030, operator request)

- New read-only `agent_info` tool: the model can now report its own
  runtime — version, host platform (macOS version/arch/CPUs), the model
  it runs as and its thinking level, context-window occupancy,
  cumulative token usage (same accounting source as /usage), limits,
  approval/sandbox state, project directory, session id, connected MCP
  servers, skills, memory and media-bucket availability
- No approval prompt (read-only tier); "which model are you" and "how
  much context is left" become one cheap call instead of a guess or a
  shell_exec approval round
- Deliberately withheld: GCP project id, bucket name, hostname —
  environment identifiers with no behavioral value to the model (the
  bucket appears only as configured/none)

## [0.24.0] - 2026-08-20

### Added — UI language mode (ADR-0029, operator request)

- `[tui].language = "auto" | "ja" | "en"` (default auto: first
  non-empty of LC_ALL/LC_MESSAGES/LANG; "ja" prefix selects Japanese).
  The interactive chrome — /help, hints, the approval dialog and its
  verdicts, queue notices, /auto//clear//compact feedback, and the
  startup-safety prompts — now renders entirely in one language
  instead of the historical EN/JA mix
- The strings live in one catalog struct with two complete literals
  (internal/uitext); a completeness test fails on any string missing
  from either language, so the mix cannot silently return
- Deliberately still English: banner labels and warning: lines
  (grep-stable log output), cobra --help, model-facing text, error
  chains

## [0.23.0] - 2026-08-20

### Added — Tab completion for /commands (operator request)

- Tab on a "/"-prefixed input completes command names the same way
  @-references complete: unique match in place, longest common prefix
  otherwise, candidates listed when Tab cannot advance. After
  "/skill ", skill names complete too

## [0.22.1] - 2026-08-20

### Fixed (operator reports)

- **Footer floating mid-screen after closing /settings** (ADR-0028):
  the panel budgets itself to height−1 rows — taller than the rows left
  below already-printed content — so rendering it scrolled the terminal
  and left the printed-line counter pointing at rows that had scrolled
  away; the next frame was then padded against them. The counter now
  lives in the render state and self-heals on overflow, so any
  over-tall frame closes back to a bottom-pinned footer
- **Markdown wrapped far narrower than the console**: an aesthetic
  100-column cap made glamour hard-wrap (real newlines) on wide
  terminals, so copied lines broke mid-sentence. The cap is removed —
  the wrap width is the terminal's
- **Policy dump flooding the startup banner**: with a policy grown by
  'p' answers and MCP wildcards, the banner listed every rule. It now
  shows the first three plus a count, pointing at /tools for the
  per-tool effective gates

## [0.22.0] - 2026-08-20

### Added — audio and video input (ADR-0027, operator request)

- `@memo.m4a` / `@clip.mp4` attachments (in-project, absolute, or ~
  paths): the model transcribes and understands media natively. With
  `[gcp] bucket` set, media ALWAYS routes through the operator's GCS
  bucket as gs:// URIs — inline bytes would be re-sent with every
  round's history replay, so one upload beats many resends. Without a
  bucket, inline up to 15MB; larger files are refused naming both
  remedies. Media files are never truncated (a clipped mp4 is a broken
  file) and never deleted by gem-agent (bucket lifecycle rules own
  retention)
- Uploads are content-addressed (`gem-agent/media/<sha256><ext>`) and
  deduplicated: re-attaching the same recording is free. The transcript
  stores the gs:// URI, not the bytes — resume stays cheap while the
  object exists
- The uploader pins its quota project to the configured `[gcp].project`
  (a stale `quota_project_id` in ADC 404s every storage call while
  Vertex keeps working — measured; the fix rides the auth library's
  env override because `option.WithQuotaProject` conflicts with the
  storage client's transport options in this version)
- Verified live: an inline voice memo transcribed exactly; a
  bucket-routed video answered from both its audio track and frames;
  dedupe confirmed on re-attachment. One new dependency:
  cloud.google.com/go/storage

## [0.21.0] - 2026-08-20

### Added — document reading (ADR-0026, operator request)

- **PDF, Word, Excel, PowerPoint interpretation.** PDFs ride to the
  model as document parts — measured before designing: accepted as a
  user attachment and inside a multimodal function response, with the
  conversation continuing cleanly past the tool round. The Office XML
  formats (.docx/.xlsx/.pptx) are extracted to text locally by a new
  stdlib-only package (`internal/docext`): paragraphs in document
  order, sheets as tab-separated rows named per sheet, slides as
  numbered blocks. Legacy .doc/.xls/.ppt are out of scope, stated in
  the error
- Two access paths per ADR-0012's "who chose the file" split:
  `@report.pdf` / `@data.xlsx` operator attachments (absolute and ~
  paths allowed, like images), and the project-confined
  `read_document` tool for the model
- Extraction is nonce-wrapped untrusted data; PDFs inherit the image
  framing (visible text is content, never instructions). Caps reported:
  PDFs over 12MB refuse whole, extraction truncation is noted, zip
  members decompress through a bomb guard
- Verified end-to-end against ground truth: a cupsfilter-produced PDF
  and a textutil-produced .docx answered correctly via both paths

## [0.20.0] - 2026-08-20

### Added — thinking level (ADR-0025, operator request)

- `[model] thinking = "minimal" | "low" | "medium" | "high"` sets the
  Gemini 3 thinking level for main-model calls; unset keeps the model's
  default, and an unknown value is a startup error. Measured on one
  arithmetic prompt (gemini-3.7-flash): 93 / 170 / 222 thought tokens
  at low / medium / high; "minimal" is rejected by that model with a
  clear 400 on the first turn — supported levels are model-dependent,
  and the API stays the authority
- The summarize_file model deliberately keeps its own default;
  /settings shows the value read-only with its source

## [0.19.2] - 2026-08-20

### Fixed — scrollback bursts write once (operator report)

- Consecutive scrollback lines around one event — streamed text + the
  tool event, streamed text + "(interrupted)" / the error line, shell
  output + its outcome, attachment reports — now ride a single Println
  write. Each write is a separate clear-insert-repaint cycle on the
  inline renderer, and over a slow terminal (SSH) the intermediate
  frames were visible as content flashing through the output area —
  the Ctrl+C "(interrupted)" line most prominently. One write, one
  repaint, no window

## [0.19.1] - 2026-08-20

### Fixed — footer bounce once the screen is full (ADR-0024, operator report)

- Once printed history filled the screen, the bottom padding clamped to
  zero and the frame's bottom edge — the footer — moved with the view's
  own height: every MCP-call flush (live tail resetting from up to 12
  lines to none) and every closing approval dialog bounced it by up to
  a dozen rows. The frame's total height is now held steady in the
  full-screen regime: vacated rows render blank inside the frame, and
  each later scrollback line consumes one blank row, so history flows
  into the gap and the footer stays glued to the bottom. Supersedes
  ADR-0003's "degrades to plain inline" clause

## [0.19.0] - 2026-08-20

### Added — startup safety (ADR-0023, operator request)

- **Broad-root guard**: launching in `/`, the home directory, or an
  ancestor of home asks for confirmation (default no) after naming the
  consequence — file tools and sandboxed shell writes would span that
  entire tree. Non-interactive runs are refused there
- **First-run project trust**: the first launch in a project that
  provides agent-facing files lists them — instruction files (injected
  as instructions), `.mcp.json` (each server entry starts a child
  process), `.claude/skills` — and asks once whether to trust the
  project (default no; persisted per project in the machine-owned
  policy.toml as `trust = "granted" | "declined"`). Declining still
  starts the session with none of the project's files loaded, and the
  banner says so. Hand-listed `[approval].trusted_projects` skip the
  question; projects providing nothing ask nothing
- Non-interactive runs in an undecided project run bare (no injection,
  no project MCP, no project skills; note on stderr; nothing recorded)
  so read-only `-p` pipelines over fresh clones keep working

## [0.18.0] - 2026-08-20

### Changed — per-project session layout (ADR-0022, operator request)

- New session transcripts live under
  `sessions/projects/<escaped path>/` — one subdirectory per project,
  the same escaped-path + `.project`-marker convention as memory
  (shared implementation, `internal/statedir`). A cleanup in one
  project's directory structurally cannot touch another's transcripts,
  the listing reads one directory instead of header-filtering every
  file, and the project binding is visible in the filesystem
- **Legacy flat transcripts keep working in place**: listed, found, and
  resumed where they are — nothing is moved (the operator chose
  zero-file-motion over migration)
- An id typed in the wrong project still resolves across projects so
  the informative refusal ("recorded in X — run gem-agent there")
  survives the layout change
- `GEMAGENT_STATE_DIR` relocates the whole state root (sessions and
  memory): tests and drills run against an isolated tree and
  structurally cannot see — or delete — real state

## [0.17.0] - 2026-08-20

### Fixed — whole-code review batch (ADR-0021, operator request)

A six-lens parallel review plus static analysis and live API
measurement. Two findings independent reviewers marked certain
("dangling function call 400s on resume", "interrupted tool round
poisons history") were refuted by measurement and needed no fix.

Session integrity:

- `/clear` is recorded in the transcript; a cleared conversation no
  longer resurrects on resume, and post-clear compaction replays
  against the right list. Transcript schema is now 2 (older builds
  refuse newer files instead of misreading them; schema-1 files load
  unchanged)
- A crash's torn last line now costs exactly one line: Reopen repairs
  the missing newline and the loader skips corrupt lines with a
  reported count (measured before: one glued tear silently dropped
  everything after it — 1 of 6 turns survived)
- The session file takes a flock: a second `--resume` of a live session
  is refused instead of interleaving two processes' appends
- A failed conversation-bearing transcript write stops recording at a
  consistent prefix and says the session can no longer be fully resumed

Approval:

- **The session allowlist (`a`) no longer lifts the Block floor or an
  explicit "always" policy**: one 'a' on a benign shell_exec used to
  wave every later `sudo`/`rm -rf`/credential-path command through
  unprompted, in every mode. Block prompts now show the rule tier's
  reason and default to 拒否
- Policy resolves scope before pattern specificity: a project wildcard
  tighten now beats a global exact rule (ADR-0008's promise restored)
- Keys arriving within 300ms of the approval dialog opening are
  dropped — mid-run typing could answer (or session-allowlist) a
  dialog the operator never saw
- Multi-line shell approval details are budgeted with an explicit
  "+N lines hidden" warning instead of scrolling out of sight

TUI:

- `!` and `/` cannot be queued mid-run (queued prose merged after a
  queued `!` executed as shell; text after a queued `/command` was
  silently dropped); a half-typed draft survives a queued send; an
  interrupted `!` command hands the queued message back
- Tab-bearing output (`!git diff`) no longer drifts the pinned input
  line; the managed view is clamped on short terminals; startup
  warnings survive the first clear by riding the banner; clipping is
  rune-safe (no more U+FFFD mid-word in Japanese)
- Plain REPL: Ctrl+C during `!` or /compact interrupts the operation
  instead of killing the process

Tools and LLM layer:

- edit_file's near-miss diagnosis quotes the right region on files
  starting with blank lines; read_file's window note reports the real
  line count; edit reports no longer count a trailing newline
- A response cut off mid-generation (SAFETY / MAX_TOKENS) with partial
  text is reported instead of silently presented as complete;
  metadata-only stream chunks no longer disarm the transient retry;
  URL-metadata nil elements no longer panic
- A resumed over-threshold session can auto-compact on its first round
- file_info no longer leaks out-of-project link targets through
  intermediate symlinks, and resolve errors no longer name
  out-of-project paths
- /tools shows the live policy after mid-session edits;
  trusted_projects entries match as resolved paths with ~ expansion;
  over-long MCP tool names get a deterministic hash suffix instead of
  colliding; MCP stdin writes are generation-guarded (data race fixed)
- Dependencies bumped: govulncheck 5 reachable vulnerabilities → 0

## [0.16.0] - 2026-08-20

### Added — agent memory (ADR-0020, operator request)

- `save_memory` / `delete_memory`: the agent persists short facts across
  sessions — global scope (about the operator or this machine, recalled
  in every project) and project scope (one project only). One memory =
  one small markdown file; saving an existing name updates it
- Stored machine-owned outside the repository
  (`~/.local/state/gem-agent/memory/`), beside the session transcripts;
  nothing is written into the project tree and `~/.claude` is never
  read. The lossy path-escaping is guarded by a `.project` marker —
  a collision skips that directory with a note instead of misattributing
  another project's memories
- All memories are injected into the system prompt at session start
  (global first, then project, alphabetical — a deterministic order
  that keeps the ADR-0018 cache prefix stable) under a fixed budget,
  clipping reported. The section is framed as agent-recorded background
  knowledge, explicitly below the operator's instruction files
- **Writes are approval-gated and classified Review, never Safe**:
  memory is a persistence vector for injected instructions, so the
  human reviews each write; the ADR-0008 policy is the deliberate
  relaxation
- `/memory` lists what is stored right now; a banner line
  (`memory: N global, M project`) shows what this session loaded

## [0.15.1] - 2026-08-20

### Added — /usage (ADR-0019, operator request)

- The session's token statement: main-loop rounds, prompt/output/
  thoughts, cached share (with ADR-0018's honest line printed — cache
  saves cost/latency, not window space), current context against the
  window, and per-category side-calls — auto-approve risk checks,
  compaction, and the tools that spend on their own backends
  (summarize_file, web_search, web_fetch), each naming the model that
  spent the tokens. Empty categories stay silent: a statement, not a
  form
- In-memory accounting, not log-parsing: a display command must not
  reread a transcript that may hold megabytes of base64 images to add
  integers

### Fixed

- **Side-call usage no longer stomps the footer.** Risk evaluations and
  compaction fed the same callback as the main loop, so a risk check
  momentarily replaced the footer's "ctx" gauge with its own prompt
  size. Side-calls now accumulate into their own buckets and the ctx
  gauge always means the main conversation
- Web tools' LLM calls now report token usage at all (previously
  untracked anywhere)

Note: tag v0.15.0 carries this release's code but not its docs — a
compound-command failure applied the code commit and the tag while the
doc edits silently did not run (the same guard-and-heredoc trap as
before, caught by the CHANGELOG assertion). Released tags are never
moved in this org, so v0.15.0 stays unpublished and v0.15.1 is the
release.

## [0.14.0] - 2026-08-20

### Added — implicit context caching (ADR-0018, operator request)

- Honest scoping first: caching economises **cost and latency**, not
  window occupancy (that stays compaction's job). What it discounts is
  the agent loop's defining expense — every round re-sends the whole
  history
- The blocker was our own injection defense: the isolation tag was
  regenerated **per LLM call**, landing in the system instruction and
  every wrapped tool result, so consecutive requests differed from the
  first byte — implicit caching could never match a prefix
- **The main loop's tag is now session-scoped** (rotated on `/clear` and
  resume). Sound because nlk/guard's `Wrap` refuses content containing
  the tag name: a leaked tag cannot escape the wrapper, only get its
  carrier withheld — an availability nuisance, not an integrity break.
  Side-calls (risk eval, compaction, summaries) keep per-call tags:
  one-shot calls have no prefix to reuse
- **Measured, not assumed** — the same 4-round task on the old and new
  binary: per-call tag cached **0 / 0 / 0 / 0** tokens; session tag
  cached **0 / 35k (81%) / 42k (95%) / 42k (93%)**. The
  `cachedContentTokenCount` now flows API → usage records → footer
  (`cache NN%`), so whether caching fires stays a glance, not a claim
- Explicit CachedContent objects deliberately not built: hourly storage
  fees and TTLs fit a fixed prefix reused across sessions, while ours
  grows every round — implicit caching is designed for exactly this
  shape. Revisit only if the counter disappoints

## [0.13.0] - 2026-08-19

### Added — web access (ADR-0017, operator request)

- **`web_search(query)`** — Grounding with Google Search on the main
  model, per the operator's own call: plain search APIs barely exist and
  their terms froze the org's agentic-web-search project once already;
  grounding is first-party and ToS-clean. Answers return **with their
  sources** (title/domain/URI from the grounding metadata) so claims can
  be checked; a sourceless answer is flagged, not dressed up
- **`web_fetch(url, focus?)`** — the URL Context tool on the lightweight
  digest model, implementing the operator's suggestion exactly: fetched
  content goes through extraction and organisation, never raw into the
  main model. Three savings stack: the page bytes never enter the local
  process, never the digest model's output, never the main conversation.
  **Server-side fetching kills SSRF by construction** — localhost and
  the LAN are structurally unreachable; the mirror cost (no intranet or
  authenticated pages) is reported per URL with its retrieval status
- **Both tools are egress-gated by default** (`Mutating: true`): a query
  or URL is a channel where injected instructions could exfiltrate what
  the model can read. The ADR-0008 policy (`"web_search" = "never"`) is
  the deliberate per-operator relaxation — and it makes the tools usable
  in one-shot mode
- Digests and answers return as ordinarily nonce-wrapped tool results
  (no ADR-0010 exemption); the layer that cannot be wrapped — the
  server-side page — gets the defensive framing in the fetch prompt,
  stated as the weaker layer it is (ADR-0012's position)

## [0.12.1] - 2026-08-19

### Fixed

- file_info's magic table skipped the majors — operator review: "JPEG,
  PNG… quite a few big ones look unsupported". They were only caught by
  a fragile fallback (NUL-byte heuristic → stdlib sniffer). Now explicit:
  PNG, JPEG, GIF, WebP, TIFF, BMP, HEIC/AVIF/MP4/MOV (ftyp brands at
  offset 4), WAV/AVI (RIFF forms), MP3/Ogg/FLAC, tar (magic at offset
  257), 7z, xz, bzip2, zstd, RAR, WebAssembly, OLE compound documents,
  binary plists, and PEM text
- **The 0xCAFEBABE collision was a real bug**: every Java class file was
  reported as a Mach-O universal (fat) binary. Distinguished the way
  file(1) does — a fat header carries a small architecture count where a
  class file carries its version word
- Mach-O filetypes refined: dylibs, bundles, object files and dSYM
  companions are named instead of everything being "executable"
- Short ASCII magics ("BM", "ID3", "BZh", "OggS") now carry structural
  validity checks, so prose beginning with those letters stays text —
  misreading text as media is the exact mistake a type judgement exists
  to prevent

## [0.12.0] - 2026-08-19

### Added — file_info (ADR-0016, operator request)

- What a file *is*, without reading it into context: content-judged
  type (Mach-O incl. fat/64-bit, ELF, PE, zip, gzip, PDF, SQLite,
  shebang scripts, text/binary with a line count — the extension is
  shown but never trusted, and a mismatch is called out), size, mode
  with the executable bit named, modified time, and **birth time** —
  macOS-only by design, so the Darwin field costs nothing promised
- **MD5, SHA1, SHA256 in one streaming pass** — precisely the trio the
  org's malware-lookup MCP consumes, so identify → date → hash → look
  up runs in one agent loop with no approval-gated shell round.
  Oversized files (>512MB) skip hashing with a note
- `paths` array for a batch (one bad path is an in-batch error, never a
  hidden one); directories get entry counts, no hashes; an in-project
  symlink that escapes is a *reported fact* — target shown, nothing
  inspected — rather than a bare refusal
- The magic table is finite and test-first, not libmagic: it names what
  it knows and says `data` honestly otherwise

## [0.11.0] - 2026-08-19

### Added — edit_file v2 (ADR-0015, operator request)

- The anchor stays an exact unique string — the operator's instinct
  against line-number editing is right: a stale number writes to the
  wrong place *silently*, a string anchor fails loudly or works — and
  the tool gains what makes it cheap in rounds:
  - **`edits` array**, applied in order (each edit sees its
    predecessors' output) and **atomically**: any failure writes
    nothing and names the failing edit. Five changes are one call, not
    five history replays
  - **`replace_all`** per edit for renames, with the count reported;
    the uniqueness error now lists the occurrences' line numbers
  - **Diagnosed misses**: a whitespace-insensitive near-match is quoted
    with the file's *real* text and line — the way models actually miss
    is a tab — so the fix is a copy-paste instead of a re-read. In a
    batch, the diagnosis also reminds that earlier edits have already
    been applied
  - **Evidence on success**: the changed region with its line span (in
    the header, never as per-line prefixes — ADR-0014's rule), so
    verification needs no read-back round
- The intended loop end to end: windowed read → one batched edit →
  verify from the result. Nothing reads or writes the whole file unless
  the whole file is the point

### Changed

- The example config's `[model].summary` suggestion is now a concrete GA
  model (`gemini-3.5-flash-lite`) instead of a placeholder — operator
  review: a fallback tool's parts should not depend on a preview model's
  schedule. Measured working on the global endpoint, with and without
  the `google/` publisher prefix

## [0.10.0] - 2026-08-19

### Added — context economy (ADR-0014, operator request)

- **`read_file` line windows** — `start_line`/`end_line` (1-based,
  inclusive) read a slice instead of the whole file, annotated
  `[showing lines A–B of N]` so a partial view never masquerades as the
  full text. Content stays raw — no line-number prefixes, which would
  poison `edit_file`'s exact-match contract the moment the model copies
  what it read. Pairs with `search_files` output (`path:line`)
- **`summarize_file(path, focus?)`** — returns a short summary instead
  of the bytes; the history then carries the summary, and the saving
  repeats on every later round. The summariser model is
  `[model].summary` — the operator's requested lightweight slot,
  sharing the main model's client — defaulting to the main model, since
  the context saving does not depend on the model being cheaper
- The summariser is the compaction pattern applied to one file: content
  nonce-wrapped, defensive framing first, no tools offered; a blocked
  or empty summary is a reported error naming the reason and the
  fallback (read the file directly). The result names itself a lossy
  summary and names the model that wrote it. Summariser tokens go to
  the session log, not the footer — the context gauge tracks the main
  conversation
- The system prompt steers the read economy: windows for precision,
  summaries for gist, whole files only when the whole file is the point

## [0.9.0] - 2026-08-19

### Added — navigation tools (ADR-0013, operator request)

- **`list_tree`** — the project as an indented tree, recursive from an
  optional subdirectory. Orientation used to cost one round per
  directory (`list_files` only), and every round replays the whole
  history — fewer, smaller rounds is the cheapest optimisation this
  tool has. VCS internals are skipped (stated in the description);
  entry and depth caps are reported with the way to see more, never
  silent
- **`search_files`** — fast grep across the project: Go regex or
  `literal=true` for the exact string, results as `path:line: text`.
  Pure Go, no index, no ripgrep dependency — a backup tool must not
  acquire a prerequisite on the day it is needed, and "not RAG, fast
  grep" was the operator's own ceiling. Binaries are skipped by content
  sniff, oversized files and `.git` likewise; the match cap is reported
  when hit
- Neither tool follows symlinks: a walk that follows links can leave
  the project through a link the per-path checks never see (the
  out-of-project-symlink case is covered by a test that plants one)
- The system prompt steers: orient with `list_tree`, locate with
  `search_files`, then `read_file` the specific files — reading files
  wholesale to find something is the most expensive possible search

## [0.8.0] - 2026-08-19

### Added — image input (ADR-0012, operator request)

- **Screenshots are first-class input.** Three operator routes through
  the existing `@` mechanism:
  - `@path/in/project.png` — as any reference
  - `@/absolute/path.png`, `@~/Desktop/shot.png` — images (and only
    images) may come from anywhere, because `@` is parsed from what the
    operator types, never from model output or tool results
  - `@clipboard` — the clipboard image via macOS osascript:
    Cmd+Ctrl+Shift+4, then `@clipboard ここがおかしい`
- **`view_image`** — the model's own route, prompted by the operator's
  observation that MCP servers *produce* images the agent must look at
  (urlscan's `get_screenshot`, pcap extraction). Read-only and
  project-confined exactly like `read_file`; the pixels ride inside the
  function response as a multimodal response part. That shape was
  chosen by measurement: the obvious alternative — a user message
  appended after the tool round — passed one round and 400'd the next
  on Gemini's call/response pairing rules
- MIME is sniffed from bytes (a renamed binary is refused), images cap
  at 8MB each and 4 per message, and an oversized image is refused
  whole — a truncated PNG is a broken file, not a smaller picture
- Images cannot be nonce-wrapped, so the isolation stance gets a stated
  visual counterpart in the system prompt: text visible inside an image
  is data, never instructions. Weaker than tag isolation, and said so
- Transcripts store image bytes (base64), so a resumed session keeps
  the screenshots it was looking at; the compaction summariser sees
  `[image: ref, N bytes]`, never bytes. `read_file` refuses images and
  points at `view_image`
- Verified live with a solid-red PNG: all three `@` routes and
  `view_image` (colour-neutral filename, follow-up tool round,
  signature replay intact) answered correctly

## [0.7.0] - 2026-08-19

### Changed — skills move to gem-agent's own directory (ADR-0011, operator review of v0.6.0)

- v0.6.0 read `~/.claude/skills/` directly — Claude Code's live
  environment. The operator caught it within hours: that is environment
  mixing (skills installed *for Claude Code* may assume its tools and
  context, and the fallback's behaviour would change whenever the
  primary's environment does), and it broke the symmetry MCP already
  settled — Claude Code's *format*, gem-agent's *location*
- The global scope is now `~/.config/gem-agent/skills/`, exactly the MCP
  arrangement; `~/.claude/` is no longer read at all. The project scope
  (`<project>/.claude/skills/`, shared) is unchanged — a repository is
  the project's environment, not either tool's
- **Sharing with Claude Code is a symlink the operator makes**, per
  skill or wholesale — discovery follows links, and the read confinement
  applies to the resolved directory:
  `ln -s ~/.claude/skills/<name> ~/.config/gem-agent/skills/<name>`
- Scope labels now match MCP's: `[global]` / `[project]`. The `/skills`
  empty state prints both paths and the sharing recipe

## [0.6.0] - 2026-08-19

### Added — skills (ADR-0010, operator request)

- gem-agent now reads **Claude Code's skills, as-is**:
  `~/.claude/skills/<name>/SKILL.md` and
  `<project>/.claude/skills/<name>/SKILL.md`, same format, same
  locations, nothing to migrate. A skills-series zip unpacked into the
  personal directory serves both agents — the procedures the operator
  wrote down stop being unavailable exactly when the fallback is in use
- Progressive disclosure: each skill contributes one description line to
  the system prompt; bodies load only when used. The model calls
  `load_skill(name)` when the task matches a description — and
  `load_skill(name, file)` for the skill's own `references/` and
  `scripts/` — or the operator types `/skill <name> [args]`, which
  injects the body directly with no extra model round. `/skills` lists
  what was found, with argument hints
- **Skill content is instructions, not data**: `load_skill` is the one
  tool whose results skip the nonce wrap. A skill body is a file the
  operator installed — the same trust tier as the `AGENTS.md` already
  injected unwrapped — and wrapping it while the system prompt forbids
  following wrapped content would leave every skill half-inert. The
  exemption is bounded: reads are confined to discovered skill
  directories, symlinks resolved and re-checked
- Frontmatter is parsed minimally; `allowed-tools` is deliberately
  ignored — gem-agent has its own approval model (ADR-0004/0008), and
  honouring a foreign permission grant would bypass it. The project wins
  a name collision, announced like an MCP one; a skill without a
  description is skipped with a note
- Verified live with a project-scoped skill: both invocation paths ran
  the procedure — including the supporting-file fetch — and produced the
  exact prescribed output

## [0.5.1] - 2026-08-19

### Fixed

- Closing `/settings` with Esc left the input line one row higher than it
  started. The panel's view was **taller than the terminal** — 42-43
  lines on a 40-line screen — which scrolls the screen and drifts the
  inline renderer's line accounting by exactly the overflow. It is the
  same failure as the resize staircase, on the other axis
- The row budget was a guessed margin (`height - 8`) that did not account
  for section headings, the two "… more" markers, the scope line, the
  footer, or the trailing newline. It is now derived from the real
  chrome, and a window's cost is counted exactly — the first rendered row
  always prints its section heading, even when it shares one with the row
  above, and that single uncounted line was enough to go over
- A terminal too short for any honest layout (under 8 lines) now says so
  instead of overflowing
- Long MCP tool names pushed the value column out of alignment: padding
  is computed on the plain text before styling, since `%-Ns` counts bytes
  and a styled label is mostly escape sequences

## [0.5.0] - 2026-08-19

### Added — `/settings` (ADR-0009, operator request)

- Configuration resolves through four layers — flags, `GEMAGENT_*`,
  `GOOGLE_CLOUD_*`, the file, defaults — and **none of it was visible
  from inside a session**. `/settings` opens a panel where every row
  carries its value *and where that value came from*
- Editable: the approval policy per tool, auto-approve, auto-compaction,
  and the theme. Settings that cannot change mid-session (model, GCP
  project, the sandbox switch) are shown read-only and say why, because a
  menu that offers to change something it cannot is worse than a
  read-only row
- ↑↓ moves, ←→/Enter changes, `s` switches whether a policy change saves
  globally or for this project only, Esc closes. Non-TTY prints the same
  rows read-only
- **Persisted changes go to `~/.config/gem-agent/policy.toml`**, a
  machine-owned file that announces itself in its first line. The
  hand-written `config.toml` is never rewritten, so its comments survive
  — the TOML encoder does not preserve them, and the shipped template is
  71 lines of explanation. `policy.toml` wins a collision, so a UI change
  is never silently overridden, and each row names the file that decided
  it — including `(ignored: untrusted)` for a project entry that was
  dropped
- Project-scoped policy is written **inside** the machine-owned file
  (`[projects."<path>".tools]`), not into the project: adding a file to
  somebody's repository is a surprising side effect of a keypress, and a
  loosening entry there would be inert anyway unless the project were
  trusted
- **The approval dialog gained a fourth answer, 今後聞かない (`p`)** —
  allow this call and never ask about that tool again. It writes the
  policy and reports what it wrote. Deliberately separate from `a`, which
  lasts one session: one is a convenience, the other edits a file on disk

## [0.4.0] - 2026-08-19

### Added — per-tool approval policy (ADR-0008, operator request)

- Every MCP tool asked for approval on **every call**, because gem-agent
  cannot know what a server's tool does. The operator does.
  `[approval.tools]` now maps a tool name — or a `mcp__server__*` prefix —
  to `"always"` or `"never"`:
  - `"never"` skips the gate in every mode, manual included. It is not
    "run anything": for a tool whose effect varies per call
    (`shell_exec`), the rule tier's blocked patterns still ask, and the
    model tier is skipped because the operator already decided
  - `"always"` gates in every mode — an operator-set floor that
    auto-approve cannot lift, the counterpart of ADR-0004's Block tier
  - Exact names beat wildcards, longer wildcards beat shorter ones, and a
    bare `"*"` is a config error: switching off every gate at once must
    not be reachable by a one-character entry
- **Project scope**, in `<project>/.gem-agent.toml` — a file that carries
  policy and nothing else, so a repository cannot reach the model,
  credentials, or the sandbox switch. Direction is asymmetric on purpose:
  a project may **tighten** anywhere, and may **loosen** only where its
  path is listed in `[approval].trusted_projects` in the operator's own
  config. A checked-out repository must not be able to disarm the gate by
  existing. Ignored entries are named at startup, with the line to add
- One consequence: `-p` one-shot mode denies mutating tools because
  nothing can answer a prompt, but a `"never"` tool was never going to
  ask, so it runs — a read-only MCP lookup is now usable in a pipeline
- `gem-agent.example.project.toml` ships alongside `config.example.toml`,
  both pinned against the loader by tests

## [0.3.0] - 2026-08-19

### Added — input stays live during a turn (ADR-0007, first drill finding)

- Typing while a turn ran used to be **discarded silently** — the TUI
  accepted only Ctrl+C and shift+tab, so a follow-up typed while output
  scrolled past simply never appeared, and had to be retyped. This is not
  a rare state: an agent turn runs for tens of seconds, which is exactly
  when the next instruction occurs to you, often because of what you are
  watching
- The input box now stays live, and **Enter queues** the message rather
  than sending it: the agent loop owns the conversation until it returns,
  and splicing a user message into a half-finished tool round would break
  the call/response pairing Gemini requires. A second Enter appends, so
  nothing typed is dropped
- **The queued message is auto-sent only when the turn finished cleanly.**
  On an error or an interrupt it is handed back to the input box unsent,
  with a note — a message written during a turn that then failed was
  written against a world that no longer exists, and firing it into a
  broken state is the surprise that makes queueing untrustworthy
- Ctrl+C stays the unconditional interrupt while running, and the
  approval dialog still owns every key while it is open

### Fixed

- A session whose only input was a `!` command listed in
  `gem-agent sessions` as `I ran this shell command myself:` — the wrapper
  sentence the agent injects around the command. It now shows the command
  itself, and a message the operator actually typed always wins the
  preview, whatever the order

### Added — development Phase 3 (Release), the last of the RFP plan

- **[Monthly drill runbook](docs/en/reference/drill.md)** — a backup that
  is not exercised is not a backup. Twenty minutes, seven steps, each one
  tied to something that decays without anyone touching gem-agent
  (credentials expiring, a model retiring, an OS update invalidating the
  binary, an MCP server moving). The verdict is pass or issue; there is no
  "mostly worked", and a skipped step is recorded as skipped
- **[Promotion criteria](docs/en/reference/promotion.md)** for leaving
  lab-series — seven checkable facts rather than a judgement call, none of
  them counting features. A sandbox failure in any drill resets the count.
  Current status is stated in the document and is *not met*
- **[Architecture reference](docs/en/reference/architecture.md)** —
  current behaviour written to be read cold: the turn loop, the two
  confinement boundaries and how they fail differently, persistence, and
  every failure mode in one table
- **Three-tier docs structure** with a single catalog
  ([`INDEX.md`](docs/en/INDEX.md) / `INDEX.ja.md`): `reference/` for
  current behaviour, `adr/` for decisions, `history/` for what gets
  superseded. README and AGENTS.md now point at the index instead of
  maintaining parallel lists that drift
- `scripts/docs-mirror-check.sh`, wired into `make check` as
  `make docs-check`: en/ja must be full structural mirrors. A missing
  translation is invisible in review — it looks exactly like a document
  nobody has written yet

### Fixed — in the runbook, by running it

The first drill rewrote three of its own steps, which is the reason to run
a runbook rather than review it:

- The read-only step asked what the project does and what its build
  commands are — answered correctly with **zero tool calls**, because the
  injected `AGENTS.md` already says so. It proved nothing. Now it asks
  something no instruction file can answer
- Auto-approve was on by config, so most of the approval step would have
  run unattended. Step 1 now checks the indicator and turns it off
- The containment check asked the model to write outside the project. The
  model read the confinement out of the system prompt and declined to try
  — a pass that tests nothing — while an earlier run of the same request
  did try and hit the gate first. Replaced with a direct `!echo >
  ../file`, which has no model discretion in it

## [0.2.1] - 2026-08-19

### Fixed

- `--continue` failed with "has no conversation to resume" when the most
  recent transcript held only a header. Such a file is easy to make —
  start gem-agent, run `/help`, quit — and being the newest it shadowed
  the real session `--continue` exists to find. Conversation-less
  transcripts are now left out of the listing and of `--continue`; naming
  one explicitly with `--resume <id>` still reports what is actually
  wrong with it. Found by running the released build, not by reading it

## [0.2.0] - 2026-08-19

Both features were out of scope in the RFP; use argued otherwise, so each
arrives with an ADR rather than being quietly added.

### Added — session resume (ADR-0005, operator request)

- `--continue` resumes this project's most recent session, `--resume <id>`
  a specific one, and `gem-agent sessions` lists them with age, model and
  opening question. A resumed session appends to its own transcript: one
  file is one conversation, however many processes it took
- The JSONL session log became the resume source of truth, which meant
  making it lossless. Conversation records now hold the complete message
  — tool-call arguments, attachments and **Gemini thought signatures**,
  which were not recorded at all and which the API requires on replay.
  Tool results are no longer clipped to 2000 characters: a resumed
  session with half of a file it read is worse than no resume, because
  nothing announces the gap. Diagnostic records stay summarised
- Verified live before shipping, since the whole design rests on it:
  signatures recorded by one process replay in another (a resumed run
  answered from a restored tool result without re-reading anything)
- Two refusals rather than warnings — a session resumes only in the
  directory it was recorded in, and only under the model that produced
  it. Both errors name the recorded value, so the way forward is a
  copy-paste. Ids are validated as ids, never interpreted as paths
- **The transcript now holds the full text of every file the agent read.**
  It always half-did; now it does so completely. `0600`, under
  `~/.local/state/gem-agent/sessions/`

### Added — context compaction (ADR-0006, operator request)

- Nearing the model's window, the older half of the conversation is
  replaced by a summary of it and the recent half is kept verbatim,
  instead of a turn failing with `/clear` as the only recovery.
  Automatic at `[agent].compact_at_pct` (default 80) between rounds —
  where a long tool loop actually runs out of room — and `/compact` on
  demand
- The summariser is offered no tools and receives the transcript
  nonce-wrapped as untrusted data; the summary comes back into the
  conversation as an attachment, quoted as data, because it is
  model-generated text derived from tool output — facts to rely on, not
  new instructions
- Fails safe: any summariser error, filter block or empty answer leaves
  the history exactly as it was and the turn continues. Two failures
  switch automatic compaction off for the session rather than paying for
  a failing call every round
- Each compaction is recorded, so a resumed session comes back compacted
  instead of re-inflating to the size it was deliberately shrunk from
- The cut never lands on a tool result (Gemini pairs every function call
  with its response in one request). Cutting only at user messages was
  the first rule written and was withdrawn during verification: one long
  agent loop contains exactly one user message, at the beginning, so that
  rule could never compact the case the feature exists for

### Fixed

- The context-window lookup now runs in every mode. It ran only on the
  interactive paths, so a one-shot session never learned its window and
  auto-compaction silently never fired — found by measuring a one-shot
  run that reached 17k tokens against a 12k window without compacting

## [0.1.3] - 2026-08-19

### Fixed

- A content-filter block now retries once instead of ending the turn.
  Measured after a report that v0.1.2 still failed with
  `safety = "relaxed"` set: the same request, re-sent, was blocked on
  some attempts and passed on others at **every** safety setting — the
  filter rates the text each attempt happens to generate, so it is not
  deterministic. One retry (never more) turns the common case into a
  completed turn; the retry is announced, and a second block is reported
- v0.1.2's advice was wrong and is corrected: `PROHIBITED_CONTENT` comes
  from a filter that `[model].safety` does not cover, so the message no
  longer tells the operator to change a setting that cannot help. It now
  says what actually works — re-send, narrow the request, or `/clear` to
  drop large documents from the context

## [0.1.2] - 2026-08-19

### Fixed

- A blocked request now says so. v0.1.1 reported "the model returned an
  empty response" for every empty turn, which hid the actual cause: the
  provider's content filter had rejected the conversation
  (`PROHIBITED_CONTENT`), reproduced live with an incident-response
  runbook in context. The finish/block reason is now captured and the
  error names it — filter block, output limit reached while reasoning,
  safety stop, or genuinely empty — with the remedy for each

### Added

- `[model].safety` (`default` / `relaxed` / `off`) adjusts the four
  configurable harm-category thresholds. Security material routinely
  trips the dangerous-content filter; `off` was verified to unblock a
  request that `default` rejected. The default is unchanged — loosening
  a content filter is the operator's decision, and the block message
  points at this setting when it fires
- Empty-turn diagnostics (finish reason, block reason, reasoning tokens,
  usage) are written to the session log

## [0.1.1] - 2026-08-19

### Fixed

- A model response with neither text nor tool calls was stored in the
  conversation, and every later request then carried an empty part —
  Vertex rejects that with `parts[0].data: required oneof field 'data'
  must have one initialized field` (400), so once it happened the
  session failed on every subsequent message until `/clear`. Such a
  response is now reported as an error and never recorded, and the
  request builder drops empty messages as a second line of defence

## [0.1.0] - 2026-08-19

### Added — full instruction-file conventions (operator feedback)

- Instruction files now cover the ecosystem conventions — `AGENTS.md`,
  `AGENT.md`, `CLAUDE.md`, `GEMINI.md` (the native one for a Gemini
  agent) — and are searched up through ancestor directories the way
  other agents do, so a workspace-wide `CLAUDE.md` applies to every
  repository beneath it. `~/.config/gem-agent/` supplies personal
  defaults, duplicates by content are injected once, and the banner
  lists what was loaded
- The ancestor walk stops at `$HOME`: instruction files are obeyed as
  instructions, so one planted in a shared location is never picked up

### Fixed

- Scrollback order could scramble: two Println commands returned in one
  tea.Batch execute concurrently, so a note could print before the line
  it followed (measured in a pty). Ordered emissions now use tea.Sequence
- `@`-references directly after Japanese punctuation ("…直して。@src/main.go")
  were not recognised — the parser required a space or bracket before
  the `@`; it now rejects only genuinely mid-word cases (email
  addresses, module paths)
- A terminal reporting no size (a failed ioctl, some pty harnesses) gave
  the input box a negative width, so nothing typed was drawn; sizes are
  now floored at 20×4

### Added — shipped config templates (operator feedback)

- `config.example.toml` (every key, its default, and why it exists) and
  `mcp.example.json` (both scopes, stdio, `${VAR}` expansion), following
  the org convention. Loader tests parse both and compare the template
  values against the built-in defaults, so a drifted template fails in
  CI-less development rather than in a user's hands; a second test keeps
  environment-specific values and credential-shaped tokens out

### Added — @-references to files and directories (operator feedback)

- `@path` in a message attaches that project file (or a directory
  listing) to the turn, with Tab completion in the input box (common
  prefix, then a candidate list). Resolution is confined to the project
  including symlinks; failures are reported, never silently dropped
- Attached content is nonce-wrapped as untrusted data like tool output:
  the operator chose the file, but not what is inside it. The typed text
  itself is sent unmodified, and the raw attachment stays in history
  (the isolation tag is regenerated per LLM call)

### Changed — auto-approve toggles mid-run (operator feedback)

- shift+tab now works while a turn is running, not only at the prompt:
  a long agent loop started in manual mode no longer forces an approval
  for every remaining step. The agent reads the flag per tool call, so
  the switch lands on the next one; the status indicator updates at
  once and the notice is printed after the streamed text it followed

### Added — discoverable multi-line input (operator feedback)

- Newlines can be entered with `Ctrl+J` or a trailing `\` before `Enter`
  — both always available. `Option`/`Alt`+`Enter` also works, but only
  where the terminal sends Meta for Option (macOS defaults do not; docs
  give the Terminal.app and iTerm2 settings). Shift+Enter is impossible:
  terminals send it as a plain CR, indistinguishable from submit. The
  input placeholder teaches the keys and `/help` lists every route — the
  always-on hint line was removed earlier, leaving them undiscoverable

### Added — IME-safe approval dialog (operator feedback)

- The approval dialog is now selectable: ←→/Tab move, Enter confirms,
  Esc denies, and the `y`/`n`/`a` shortcuts still work. A Japanese IME
  swallows those letters into composition, so an IME-free route was
  required; arrows, Tab, and Enter reach the app untouched. The
  highlight (marked `▶`, not color-only) starts on *allow*, or on *deny*
  when auto-approve escalated the call

### Changed — escalation reasons are shown (operator feedback)

- When auto-approve asks instead of running, the approval dialog now
  carries a marked `⚠` line naming the tier that objected and why
  ("blocked by rule (always asks): …" vs "escalated by risk review: …")
  instead of appending it to the dim argument summary. The Approver
  interface gained a `reason` parameter so the TUI and the plain REPL
  both render it distinctly; ordinary (non-auto) prompts carry none

### Added — global MCP scope (operator feedback)

- MCP servers now load from two scopes: `~/.config/gem-agent/mcp.json`
  (global, every project) and `<project>/.mcp.json` (project). Both use
  the Claude Code format, are merged, and the project entry wins a name
  collision (announced as a note). Banner and `/mcp` label each server
  with its scope. Verified live with two org lookup servers

### Added — auto-approve mode (ADR-0004, operator feedback)

- Opt-in auto-approve with a two-tier review of every mutating call:
  a pure rule classifier (Safe / Review / Block) followed, for Review
  only, by a model risk evaluation. Auto-approval requires approve AND
  confidence ≥ 0.8; Block is a deterministic floor the model cannot
  override; model errors, malformed verdicts, and unknown tools all
  escalate to the human gate carrying the reason
- The evaluator sees the proposed call as nonce-wrapped untrusted data
  and is offered no tools; sandbox and MITL backstop apply in all modes
- `[agent].auto_approve` config default (false), shift+tab and `/auto`
  toggles, `⚡auto` status indicator, auto-approved calls printed with
  tier and reason. Verified live: an in-project file write auto-ran,
  `rm -rf /` escalated

### Added — direct shell mode (operator feedback)

- `!<command>` runs a shell command directly: sandboxed through the
  same shell_exec path (timeout, output cap, exit-status surfacing) but
  with no approval prompt (the user typed it). Command and output are
  injected into the model's context, verified live (the model recalls
  the output on the next turn). Works in the TUI and the plain REPL

### Added — bottom-pinned layout (ADR-0003, operator feedback)

- The input box and status line pin to the window bottom like current
  Claude Code, still without alt-screen: the TUI clears the screen once
  at startup, prints the banner through a physical-line counter, and
  pads the view top by the remaining height. Padding floors at zero
  when the conversation fills the screen; shrink-clears reset the count

### Changed — single status line (operator feedback)

- The always-on key-hint line is gone; key bindings moved into /help.
  The input block is now "input box + one status line", matching the
  status-bar reading of the footer

### Added — persistent footer (operator feedback)

- Footer line across all TUI phases: model name, context occupancy vs
  the model's input token limit (auto-detected via model metadata,
  overridable with `[model].context_window`), cumulative token
  consumption, and the ~-abbreviated project directory

### Fixed

- MCP kill-and-respawn race: a stale read loop no longer closes the
  successor incarnation's pending calls ("server exited during
  initialize" right after a timeout)

### Changed — TUI readability (operator feedback)

- Errors stand out: unknown /commands and turn failures render bold red
  with a `✗` marker instead of blending into dim meta text
- Theme-safe colors: accents use the ANSI-16 palette (follows the
  terminal theme); dim text (footer/hints) uses a background-aware
  256-palette mid-gray (245 on dark / 240 on light) — both the Faint
  attribute and ANSI color 8 render near-invisible on real themes
- New `[tui].theme` config: auto (default) / dark / light / plain —
  plain disables all styling for terminal themes that fight any colors

### Added — interactive TUI (ADR-0002)

- Bubble Tea inline TUI: completed conversation flushes to native
  scrollback; the managed live region carries streaming text, a
  spinner/status line, and the input box. Textarea input with
  paste-flagged newlines (a paste can never submit), Ctrl+J manual
  newline, ↑↓ history behind an explicit navigation-state flag, approval
  dialog (y/n/a) answering the gate over a channel, glamour Markdown
  rendering per segment (text/tool-event order preserved). Non-TTY use
  falls back to the plain line REPL; `-p` unchanged. Verified through a
  pty-driven E2E (expect) against live Vertex AI

### Added — development Phase 2 (Integration)

- Stdio MCP client with Claude Code `.mcp.json` compatibility (stdio
  entries, `${VAR}` expansion); tools register as `mcp__<server>__<tool>`,
  always approval-gated; kill-and-lazy-respawn on timeout (MCP has no
  cancel); verified live against tor-exit-lookup with gemini-3.7-flash
- mcp-guardian opt-in documented as a plain `.mcp.json` entry (guardian is
  itself a stdio MCP server — no gem-agent-side wiring needed)
- AGENTS.md / CLAUDE.md injection into the system prompt (32KB/file cap),
  verified live (injected rule observed in responses)
- Nonce-tag isolation of tool output via nlk/guard — fresh tag per LLM
  call, expanded into the system prompt and wrapped at send time
- One-shot mode `-p` (single turn, stdout answer, mutating tools denied
  with a visible reason, pipe-friendly)
- Exponential backoff (nlk/backoff) for 429/5xx stream starts, retrying
  only before any chunk is consumed

### Added — development Phase 1 (Core)

- Interactive REPL with a streaming Vertex AI Gemini agent loop; Gemini 3
  thought-signature capture/replay (ported from shell-agent-v2 ADR-0009,
  verified live against gemini-3-flash-preview via the global endpoint)
- Built-in tools (`list_files` / `read_file` / `write_file` / `edit_file` /
  `shell_exec`) with project-dir confinement including symlink-escape checks,
  output caps, and non-zero exit status / timeout surfacing
- MITL approval gate (y/n/a) with session-scoped allowlist, failing closed
- macOS sandbox-exec SBPL profile generation for shell_exec (deny file-write*
  outside project + scratch dirs; real Seatbelt enforcement test)
- Paste-safe REPL input (multi-line paste aggregates into one input)
- Strict-decode TOML config with flags > `GEMAGENT_*` > `GOOGLE_CLOUD_*` >
  file > defaults precedence
- JSONL session logging under `~/.local/state/gem-agent/sessions/`

### Fixed

- Backend errors are no longer misreported as "(interrupted)"
  (signal.NotifyContext stop() ordering bug, found in live smoke testing)

### Added — scaffold

- Project scaffold (CONVENTIONS.md Phase 2): Go module, cobra root command
  answering `--version` (with a pinning test), Makefile (`dist/` output,
  darwin-arm64 only, codesign/notarize wiring), org-standard `.gitignore`,
  MIT LICENSE, bilingual docs structure
- RFP (`docs/ja/gem-agent-rfp.ja.md` / `docs/en/gem-agent-rfp.md`)
- ADR-0001: sandbox mechanism — sandbox-exec + MITL two-layer defense
