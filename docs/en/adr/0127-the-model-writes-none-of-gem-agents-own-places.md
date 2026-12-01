# ADR-0127: The model writes none of gem-agent's own places, and a file write is judged where it lands

| Field | Value |
|-------|-------|
| Status | **Accepted** (2026-12-01) |
| Date | 2026-12-01 |
| Binds | gem-agent |
| Decision makers | nlink-jp maintainers |
| Triggered by | gem-agent#10, #11 and #12, drafted from nagent's design §12.7 (G1), where the same code had the same gaps and the fixes were measured |
| Amends | ADR-0072 §1.4 (what a write target is judged on), ADR-0073 §3 and §7 (what the write lane denies, and what its startup probe writes), ADR-0099 §1 (what a write root may hold) |

## Context

Three gaps share one shape: a file write that the gates judged an ordinary edit inside the project lands on
something every later session trusts. They matter wherever a Safe write runs without asking: under
auto-approval (`--auto`), after a tool was allowed with `a` or `p`, and under a `never` policy or `--allow`. In the
ordinary interactive mode each write is still asked, but the prompt misleads: for the first and third gap it calls
the write an ordinary edit, and for the second it names a file that is not the one written. In every case the
model is the one choosing the write, and the model can be steered by a page or a file it read.

1. **A guarded name kept as a link (#12).** `decide` judges `write_file` and `edit_file` on the path with links
   resolved (`withRealPaths`). That catches `notes.md -> AGENTS.md`, but not the reverse: `AGENTS.md ->
   docs/guide.md` is judged as `docs/guide.md` (Safe). `replaceFile` renames a new file over the name, so it
   replaces the link, and `AGENTS.md` now holds what the model wrote.
2. **A directory swapped after the judgment (#10).** The judgment is taken before the call runs (the pre-tool
   hooks run before it). The approval prompt, the re-decision after a ceiling is lifted and the model tier run
   after it. `replaceFile` then walks the path again, once for each of `root.MkdirAll`, `root.Lstat`,
   `root.OpenFile` and `root.Rename`. `os.Root` keeps the write
   inside the project, but not inside the directory that was judged. A shell command's child that left its
   process group (`nohup … &`, `setsid`) outlives the call, and the group is killed only on a cancel
   (`hardenExec`). Such a child can replace `x` with a link to `.git/hooks` while the next write waits. A write
   judged as `x/pre-commit` (Safe) then lands in `.git/hooks/pre-commit`, which runs outside the sandbox at the
   operator's next commit. The file tools run in gem-agent's own process, so the write lane's profile does not
   stop this.
3. **gem-agent's own places inside the project (#11).** The project of an interactive session is judged only by
   `broadRoot` (`cmd/trust.go`), which refuses `/`, home and home's ancestors. A session started in `~/.config`
   (a dotfiles repository), in `~/.config/gem-agent` or in `~/.local` has its own configuration or state inside
   the project. `RefuseRoot` knows both places, but it judges added roots only. The write lane allows the whole
   project, and `persistentTarget` checks project-relative names only. A write-lane command or a file tool can
   then rewrite `config.toml` (hooks and MCP servers' commands, which run unconfined at the next start), the
   approval policy, the risk rules, memory or session transcripts. A project's `AGENTS.md` and `.mcp.json` are
   OperatorOnly for exactly this reason (ADR-0072 §1.4). The global places were left out of that rule.

nagent shares this code. There, each gap was reproduced against the real kernel and the fixes below were
measured: the swapped directory landed writes in `.git/hooks`, `.claude` and nagent's own configuration; a
write-lane command in `~/.config` rewrote the configuration and could hard-link it into the project and write
through the link; `AGENTS.md`, `.claude/settings.json` and a runbook kept as links to `docs/guide.md` were each
judged Safe. This ADR takes nagent's final form (design §12.7, the fixes up to nagent 43fc82b), not its first
attempt; the later commits there each closed a hole that the first one left.

While reading the same code, nagent's audit found that `classifyPath` refuses any relative path that *contains*
`..` (`strings.Contains`), so `notes..md` or `v1..2.txt` is a Block that always asks. That is a defect in the
same judgment, and it is fixed here too (§5).

## Decision

### 1. gem-agent's own places are protected, whatever the project contains

The protected places are:

- the configuration home (`~/.config/gem-agent`),
- the state directory (`$GEMAGENT_STATE_DIR` or `~/.local/state/gem-agent`),
- the configuration file in effect (`--config`), and what gem-agent loads or writes beside it: the approval
  policy (`config.PolicyPath`), its temporary file and lock (`policy.toml.tmp`, `policy.toml.lock`) and the base
  risk rules (`riskbook.BasePath`). With `--config` outside the configuration home these are files, not a
  directory, so the names gem-agent itself writes are listed too: `SavePolicyFile` writes `policy.toml.tmp` with
  `os.WriteFile`, which follows a link, and renames it over `policy.toml`. A link planted there would make the
  operator's next `p` write into any file and leave `policy.toml` a link to it.
- the sibling runtimes' configuration homes and state directories: `~/.config/lagent`, `~/.config/nagent`,
  `~/.local/state/lagent` and `~/.local/state/nagent`, or `$LAGENT_STATE_DIR` and `$NAGENT_STATE_DIR` when
  gem-agent's environment sets them. A session started in `~/.config` could otherwise rewrite their hooks and
  MCP servers' commands, which run unconfined at their next start. The three runtimes share projects, and
  gem-agent already guards the sibling's project file for the same reason (ADR-0072 §1.4). The project file of
  the third runtime, `.nagent.toml`, joins `.gem-agent.toml` and `.lagent.toml` in `sandbox.PersistentFile`.

They are built once at startup (`cmd/protected.go`) **from the names as gem-agent reads them, before links are
resolved**. Each place is walked one link at a time (`sandbox.PlaceSpellings`), and every link entry met on the
way is a place of its own. In a dotfiles layout `~/.config/gem-agent -> ~/dotfiles/gem-agent`, a `subpath` deny on
the target does not stop a write-lane command in `~/.config` from replacing the link with a directory of its own,
which the next start then reads. A `..` is applied where the walk physically is, never lexically, and the walk
stops after 32 hops, as the kernel's does.

Each entry directly inside the configuration home or the state directory that is a link elsewhere (the per-file
links a dotfiles manager makes, `config.toml` or `skills`) leads out of the place's `subpath`. Each such link,
and what it leads to, is a place of its own. The global skills directory (`<configuration home>/skills`) is read
the same way, one level down: `cmd/skills.go` documents one directory per skill there, which invites a link per
skill into a dotfiles tree, and every later session loads a skill's `SKILL.md` as instructions. Every entry is
read, with no cap: a cap would leave the links past it unprotected, and the state directory grows by one entry per
project. The siblings' skills directories (`~/.config/<sibling>/skills`) are read the same way. Deeper
links are not read, and lead out unprotected (§6).

### 2. One rule, three enforcers

As with `PersistentFiles` (ADR-0073 §3), one list is enforced in each place a write can come from:

- **The lanes.** The write and read lanes deny `file-write*` under each place (`subpath`, or `literal` for a link
  entry). They also deny by name (`literal`) each ancestor of a place that lies in a writable root, so a parent
  cannot be moved away, edited and moved back. The session's own work directory and approved-lane cache live in
  the state directory and are allowed again after the denial, unless they themselves hold a place. These rules come
  before the persistent names, so a re-allowed subpath never re-opens an `AGENTS.md` or a hook below it. The read
  lane adds `/private/var/tmp` to the roots whose ancestors are denied, since the shared here-document directory
  may hold a state directory. The operator lane writes them, because the operator approves each of its calls.
  On macOS the kernel then also refuses creating a place that does not exist yet in another case, and a hard link
  to a file in one (measured in nagent).
- **The file tools.** `risk.Protect` raises a `write_file` or `edit_file` verdict to Review that only the operator
  may answer (OperatorOnly) when the target, as written or resolved, lies in a place. The session's work
  directory keeps the verdict `Classify` gave. A Block stays a Block.
- **The startup probe.** `VerifyWriteLane` proves the write lane by writing an ordinary file in the project
  (ADR-0073 §7). When the project lies inside a place, the lane writes nothing there by design, the probe failed,
  and the session reported itself unconfined. The probe writes its ordinary file in the work directory instead,
  which the lane allows again, and the session says once at startup that the project lies in one of gem-agent's
  own places, so write-lane commands cannot write it and file writes there are the operator's to approve.
- **Added roots.** `RefuseRoot` refuses a write root that lies inside a place or contains one, folding case as
  `InProtected` does. This refusal is situational (ADR-0114 §1): a configured root is told and passed over, and a
  root typed for this session stops it. A read root may hold the configuration file or the rules beside it; the
  configuration home and the state directory are already refused to read roots.

### 3. A write is judged on the name it replaces, as well as where a link there leads (#12)

`decide` classifies the path a second time as the *name the write replaces*: its directory resolved as the file
tools resolve it, its last component as written. The stricter of the two verdicts stands. `risk.Protect` (§2)
is applied to both classifications. The name is kept on the decision as `Decision.Target`. A link at the name
is replaced, not followed, so two names leading to one file are two targets.

### 4. A write is judged again where it lands, and lands where it was judged (#10)

`replaceFile` opens the deepest existing directory on the way, trying each prefix from the root (deepest first),
and holds it. Everything after happens inside that held directory: the check, the directories still missing,
the temporary file, the mode and the rename. Once held, it is not walked by name again, so a link swapped in
later cannot move the write. Opening each prefix from the root, not inside the previous component, keeps a link
that climbs out of its own directory (`packages/app/shared -> ../../shared`) an ordinary place to write.

Before anything is created, it reads that directory's real path back from the kernel (`sandbox.DescriptorPath`,
re-spelled from the registry's own spelling of the root, so a project typed in another case stays the project) and
asks the agent's `WriteJudge`. The judge is `decide` run on the call with that path, plus a reading of the path
as it is (below). It refuses the write
when either:

- the landing is judged more strictly than the call was, by who may let it happen (`guardRank`: anyone the gates
  allow, the operator alone, no one), not by tier — a file write inside the roots is only ever Safe, OperatorOnly
  or Block, apart from the Review for a missing path, or
- the landing is a file only the operator may write (or none may) and is not `Decision.Target`. An operator's yes
  to one guarded file is not a yes to another.

A write that strays from one ordinary file to another lands, since the gates would have passed it anyway. Every
write is judged again, whether or not its directory resolved at the decision: a link broken then and mended
before the write would otherwise skip the check.

The judge runs `decide` on the read-back path, which resolves it again by name (`withRealPaths`, the written
name), and also classifies the read-back path as it is; the stricter of the two stands. Resolving again alone
was not enough: the write lane may not move a guarded entry, but it may move an ancestor of a nested one (an
`a/b/.claude` that is not pinned), so an ancestor swapped between the read-back and the second walk led that
walk to an ordinary file while the write landed in the guarded directory held (found by the pre-release
review). The written name is cleaned before it is judged, so `.claude/settings.json/` is that file.
That reading calls `risk.Classify` outside `decide`, so `Agent.writeJudge` is the one exception the
architecture test's single-decision-point rule (ADR-0072 §1.1) allows: it only adds a refusal, never a looser
verdict.

The directories still missing are made only after the judge, one at a time inside the one held. Each is checked to
be the directory just made, by its path read back. `root.MkdirAll` before the judge walked the path by name: in
nagent it made a directory inside `.git/hooks` for a write it then refused. A call abandoned while it was judged
writes nothing.

The judge reads the registry's tool map from the tool's own goroutine, which outlives an abandoned call, while an
MCP reload changes the map on the turn's goroutine. The map and its order are therefore guarded by a lock
(`Registry.toolsMu`). Without it nagent measured a concurrent map read and write, which ends the process.

### 5. `..` is judged by segment

`classifyPath` blocks a relative path with a `..` *segment* (`hasParentSegment`), not one containing the two
characters anywhere. `notes..md` is an ordinary file.

### 6. What stays open

- **MCP servers run outside the sandbox** and can write a place. They are chosen and configured by the operator
  (ADR-0072 §4). This ADR does not change that, and the README says so.
- **A link deeper than one level inside a place** (two inside the skills directory) still leads out unprotected
  (§1).
- **The work directory's own entry.** The re-allow of the work directory includes its entry, so a write-lane
  command can replace it with a link (ADR-0122 already records this). `readScratchDir` guards its own use, but
  the MCP result intake (`cmd/mcpresult.go`) creates and renames by name, so a result could land inside a place.
  The names are hashes and nothing loads them, so this buys no trust.
- **What a sibling's configuration names elsewhere** — nagent's runbook set at a configured path, a sibling's
  `--config` — is not known to gem-agent, and is not protected.
- **Programs the configuration names** — hook commands and global MCP servers' executables — run unconfined but
  are not places. A project that contains one lets the model rewrite it. Which files those are is open-ended, and
  the operator chose where they live.
- **Case folding.** Targets are compared with case folded. On a case-sensitive volume (not the default), a write
  the operator allowed to one guarded file could land on a name that differs only in case. The guarded-name rule
  treats that name as the same file.
- **Starting in a place and approving the write is the operator's choice.** Nothing here stops the operator from
  editing the configuration with gem-agent's help: in the ordinary mode they are asked, and under `--auto` they are
  asked too (OperatorOnly).

## Detailed design

| Piece | Where | What |
|-------|-------|------|
| Places | `internal/sandbox/protected.go` (new) | `ResolvePlace`, `PlaceSpellings`, `InProtected`, `protectedRules`, `reallowInside` |
| Lanes | `internal/sandbox/lane.go` | `Spec.Protected`; the write lane writes the rules and re-allows before the persistent names; the read lane writes them after its writable roots |
| Roots | `internal/sandbox/roots.go` | `RootContext.Protected`; `RefuseRoot` refuses a write root inside or containing a place (situational) |
| List | `cmd/protected.go` (new) | `protectedPlaces(ctx, cfgPath)`, `linkEntries`; set on the root context, the lane spec and the registry; a lane rebuilt on a work-directory change or an added directory reads them from the registry |
| Verdict | `internal/risk/risk.go` | `Protect`; `hasParentSegment` |
| Decision | `internal/agent/decision.go` | the second classification on the written name; `Decision.Target`; `writeJudge`; `writtenName`; `guardRank`; `sameFolded` |
| Wiring | `internal/agent/agent.go` | `execCallInner` puts the judge on the context of every `write_file` and `edit_file` |
| Write | `internal/tools/tools.go`, `writejudge.go` (new) | `replaceFile(ctx, …)` with `openDeepest`, `makeDirIn`, `heldPath`, `landingPath`; `WithWriteJudge`; `Registry.SetProtected` / `Protected` (a `Subset` registry reads its parent's); `toolsMu`; `rootForWrite` returns the root's own path |
| Probe | `internal/sandbox/lane.go` | `VerifyWriteLane` writes its ordinary file in the work directory when the project lies in a place; `cmd/root.go` says so once |

## Test design

- **Places.** `PlaceSpellings` names each link entry on the way (absolute and relative targets, a link inside a
  link's target, a loop, `..` after a link). `protectedRules` writes `literal` for link entries and for ancestors
  inside a writable root only. `reallowInside` re-allows the work directory but not one that holds a place.
  `protectedPlaces` lists the entry links of the configuration home, the state directory and the skills
  directory, every one of them, and the policy's temporary file and lock beside a `--config` elsewhere.
- **Kernel.** With the real Seatbelt: a write-lane command in a project that contains the configuration home cannot
  write `config.toml`, create a case variant of a missing place, hard-link a file of a place, or replace a link on
  the way. The work directory stays writable. A session whose project lies in the configuration home still
  verifies its write lane (the probe writes in the work directory) and stays confined.
- **Verdicts.** `write_file` and `edit_file` into each place are OperatorOnly, also under `--auto`. A file in the
  work directory is not. `notes..md` is Safe, and `a/../../b` is still Block.
- **The name (#12).** `AGENTS.md` and `.claude/settings.json` kept as links to an ordinary file are judged
  OperatorOnly.
- **The landing (#10).** With the judge installed, a directory swapped for a link to `.git/hooks` or `.claude`
  between the decision and the write is refused (and one to a place, once step 4 adds them), and nothing is
  created there, not even a directory. A write that strays between ordinary files lands. An abandoned call
  writes nothing. A guarded file the operator approved is written when it is the judged one. The tool map
  survives a concurrent reload under `-race`.
- **Roots.** `RefuseRoot` refuses a write root inside and around a place, situationally. A read root holding the
  configuration file is accepted.
- Each new guard gets a mutation check: removing it must fail a test.

## Development plan

One commit per gap, smallest first, each with its tests and documents:

1. `fix:` the name a write replaces (#12).
2. `fix:` `..` judged by segment.
3. `fix:` the write is judged again where it lands (#10), with the lock on the tool map.
4. `security:` gem-agent's own places (#11), with the startup probe.
5. `security:` the sibling runtimes' places, and `.nagent.toml` among the persistent names.

lagent gets the same change through its own ADR (lagent ADR-0057). Before release, an independent pass reviews the
whole diff, and a second one reviews the fixes from it.

## Consequences

- Under `--auto`, a session started in `~/.config/gem-agent` asks before writing the configuration. This is the
  same as `AGENTS.md` today.
- A file write that something moved after it was judged fails with a message saying so, and writes nothing.
- The lanes' profiles grow by a few rules per place. One directory listing per place runs at startup.

## Alternatives considered

- **Refuse to start in a directory containing the places.** Rejected. Starting there and approving each write is
  a legitimate use, and the gap is only in what runs without asking.
- **Re-check the path by name just before the write.** Rejected. Any walk by name can be raced again; only a held
  directory fixes where the write lands.
- **Judge only the resolved path, as today, and resolve the name's link too.** Rejected. The rename replaces the
  name, so the name is what is written.
