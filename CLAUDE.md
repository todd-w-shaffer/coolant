# Coolant

A resource management layer for Claude Code — prevents machines from melting when parallel agents run unthrottled.

## ABSOLUTE RULES

**NEVER delete files or directories without explicit permission.** No exceptions. No "cleanup." No "safe to delete." ASK FIRST. Always. Even if the file looks stale, orphaned, or unnecessary. Even if you created it. Even if it's untracked. The user runs with permissive settings — that trust must not be abused for destructive operations.

## Subtree CLAUDE.md (lazy-loaded)

Subtree CLAUDE.md files load only when files inside them are accessed. **Before answering any domain-scoped question — even a chat-only one with no file edits — Read the relevant subtree CLAUDE.md first.** Don't answer from memory or the root CLAUDE.md alone; the gotchas, conventions, and API surface for each domain live in its subtree file. The breadcrumbs below are the routing table — match the question's domain to the file, then Read it.

- **`thermal/CLAUDE.md`** — Go thermal dashboard: deps, internal package groups, full Go API gotchas (bubbletea/lipgloss/theme/anim/widgets/stats/bubblezone), terminal-rendering gotchas, preview tools.
- **`scripts/CLAUDE.md`** — Bash conventions, common.sh helpers, lock semantics, state files, gate system + terminology mapping.

## Spec access

Specs come in two flavors with different storage rules:

- **Coolant-internal specs** (e.g., aggregator, cc-otel adapter,
  scoreboard widget — anything scoped to thermo / scripts /
  claude-statusline / dev-otel internals). Live in coolant.
- **TUI / enterprise-bound specs** — design and strategy material
  bound for the private companion repo at
  `~/Desktop/apps/thermal-enterprise/docs/backlog/tui/`.

Two gitignored paths in this repo coordinate with the enterprise
repo and host in-flight work for both flavors:

- `docs/.tui-specs` — read-side symlink. Points at enterprise's
  `docs/backlog/tui/`. Use for reading TRACKED enterprise specs
  during `/spec-to-ship` or any coolant-side work that needs to
  consult one.
- `docs/_drafts/` — write-side scratch dir, **first-class
  implementation source**. Gitignored so drafts never stage or
  commit. Read them, edit them, `/spec-to-ship` from them
  directly while iterating — works for both coolant-internal AND
  enterprise-bound specs.

### Rules

- **Reading enterprise material from coolant CWD.** Always OK via
  `docs/.tui-specs/` symlink or absolute path.
- **Drafting from coolant CWD.** Allowed into `docs/_drafts/` for
  both flavors. Gitignored → classifier never sees it → zero
  commit risk. No CWD switch required.
- **Implementing from a draft.** OK from coolant CWD against
  `docs/_drafts/<spec>.md` directly. No promotion required —
  promotion is a separate, opt-in act (see lifecycle below).
- **Promotion is opt-in, not mandatory.** Only when truly
  backlogging (handing off, parking long-term, wanting an
  enterprise audit pass):
  - **Coolant-internal specs** → `git mv` from `_drafts/` into
    a tracked coolant location (e.g., `docs/backlog/`) and
    commit from coolant CWD.
  - **TUI / enterprise-bound specs** → CWD switch to
    thermal-enterprise; sweep reads `_drafts/`
    (`status: ready`) and moves them into `backlog/tui/`.
- **Editing or amending existing enterprise specs.** Requires a
  CWD switch. A tracked enterprise file is one `git add -f` away
  from a real leak — don't edit live enterprise specs from
  coolant CWD.

### Readiness signal

Drafts carry frontmatter `status: draft` while in flight;
`status: ready` when the spec is ready to implement OR ready for
promotion (the two no longer chain — `ready` is a marker, not a
gate that must precede promotion).

### Spec lifecycle

1. **Seed / draft** — coolant CWD, write to `docs/_drafts/`
   (`status: draft`); or thermal-enterprise CWD, write directly
   into `backlog/tui/`. Stays in `_drafts/` as long as you're
   iterating, regardless of flavor.
2. **Implement** — `/spec-to-ship` from `docs/_drafts/<spec>.md`
   directly while drafts are live. No promotion required. For
   already-tracked enterprise specs, read via
   `docs/.tui-specs/<spec>.md`.
3. **Promote (optional, when backlogging)** —
   - Coolant-internal: `git mv _drafts/<spec>.md docs/backlog/`
     in coolant CWD, commit.
   - Enterprise: CWD switch to thermal-enterprise, sweep moves
     `status: ready` drafts into `backlog/tui/`.
4. **Audit / expand** — for TUI specs only, thermal-enterprise
   CWD (tracked specs).
5. **Archive** — `git mv` shipped spec to its repo's archive
   folder (`docs/backlog/archive/` or `backlog/tui/archive/`).

## Surfaces

Coolant has two distinct surfaces with non-overlapping scopes:

- **`thermal/` (thermo)** — the **system-wide** knowledge surface. Every machine-level signal (battery, GPU, swap, network, overall thermal, agent activity) lives here. Bottom tmux strip; one instance per machine.
- **`claude-statusline/`** — the **per-session** surface. Current model, context window, cumulative session token totals, session cost, git branch. Rendered in every session chrome.

System-wide signals belong only in thermo — do not propose adding them to statusline even when a cell would technically fit. Statusline crowding duplicates information thermo already shows and makes the per-session surface noisy. A rolling multi-day token total is a system-wide signal by this rule, not a statusline cell. The same non-duplication rule applies to Claude Code's own chrome: effort level is not shown, because the terminal already surfaces it outside the status line.

Within the line, right-now values (model, context, branch) are kept apart from session-cumulative ones (tokens, cost). The model in particular must not sit beside the cost figure — cost is priced per message from each message's own model, and any session using subagents mixes models, so adjacency would imply a scope the number does not have.

The statusline payload is provider-dependent, and this shapes what it can show. `rate_limits` (the sesh/week bars) is a Claude.ai Pro/Max subscription signal — absent on Bedrock, Vertex, and API-key auth, where the statusline drops that segment rather than rendering empty bars. `cost.total_cost_usd` is likewise unavailable off the first-party API. The payload has **no** session-cumulative token field at all: `context_window.total_*` describe the current context window from the most recent response, so session totals are summed from the transcript at `.transcript_path`, which is the one provider-agnostic source.

Cost is therefore computed locally from that same transcript, at public list prices, per message using that message's own model. It must be priced from the separate billing buckets, never from the displayed input total — cache reads bill at 0.1x and dominate a long session, so pricing the combined input figure at the fresh-input rate overstates by ~8x. The figure is framed by provider because it means different things: off subscription it estimates real marginal spend, while on Pro/Max the fee is flat and the number is value drawn against it, not a budget.

## Quick reference

```bash
cd thermal && go test ./...              # Go tests
bats tests/                              # bash tests
cd thermal && go build -o ../bin/thermo ./cmd/thermal/  # build
./bin/thermo --demo                      # run with synthetic data
./bin/thermo                             # run with live data
```

## Contributor setup

After cloning, run once:

```bash
./scripts/install-hooks.sh
```

This sets `core.hooksPath=.githooks`, which activates the
commit-classification pre-push hook (blocks private/strategy content from
leaking into this public repo). A companion Claude Code PreToolUse hook at
`.claude/hooks/classify-staged.sh` runs the same checks on `git commit`
calls. Rules live in `.githooks/{blocklist,allowlist}.txt`; see
`.githooks/README.md` for the short version.

A second hook pair (`.claude/hooks/{audit-review-agents,enforce-spec-to-ship-reviews}.sh`) gates `git commit` on whether `/simplify` and `/observations` ran. Substantive commits (>`$COOLANT_GATE_THRESHOLD_LINES` lines, default 200) require ≥3 distinct simplify kinds + ≥2 distinct observations kinds in the per-session audit log. Override with `[skip-review]` trailer in the commit body. Tunables in the hook headers.

Any existing hooks in `.git/hooks/` (e.g., graphify's `post-commit`)
are automatically copied into `.githooks/` so they keep running under
the new `core.hooksPath`. Copied hooks are gitignored — they stay
local-only.

**Running tests cold:** `tests/test_helper.bash::setup_git_tmprepo`
chmods the hook scripts executable on demand, so `bats tests/` works in
a fresh clone even before `install-hooks.sh` has been run.

## Commit style

Subject line in imperative mood. Body includes a `Recipe:` block (a distilled prompt that would reproduce the change in one shot) and a `Changes:` block (per-file narrative). No Co-Authored-By lines.

## TDD

Strict red-green-refactor for **any** code that can break — bash, Go, or otherwise. No exceptions. One feature per cycle.

1. **Red** — write a failing test first, do NOT write implementation yet
2. **Green** — implement the minimum code to pass, nothing more
3. **Refactor** — improve quality while keeping tests green, do not skip

Bug fixes follow the same cycle: write a test that reproduces the bug (red), fix it (green), clean up (refactor).

## Project structure

Two layers: **bash** for hooks, plumbing, and data collection; **Go** for visualization, plus the work queue (`thermo run|queue`), which needs flock and libproc that bash lacks. The hooks↔dashboard seam is a JSONL event log (see "JSONL event bus" below); the one direct bash→Go call is the work-queue door, `scripts/coolant` exec'ing `thermo run|queue` (see "Work queue").

**Repo-level layout:**

- `VERSION` — root-level semver stamp, updated by auto-release workflow.
- `hooks/`, `scripts/` — bash plumbing, including the work-queue door `scripts/coolant` (see `scripts/CLAUDE.md`).
- `thermal/` — Go thermal dashboard (see `thermal/CLAUDE.md`).
- `.claude-plugin/`, `install.sh`, `claude-statusline/` — plugin manifest, installer, and the braille statusline.
- `docs/` — design docs, theming plans, backlog specs.
- `tests/` — bats tests for the bash layer.
- `skills/coolant/SKILL.md` — the `/coolant` skill entry.
- `assets/` — VHS tapes + demo GIFs.
- `.githooks/` — pre-push commit-classification hook + blocklist/allowlist data files (activated by `scripts/install-hooks.sh`).
- `.claude/hooks/classify-staged.sh` — companion Claude PreToolUse hook.

For the full package inventory, call graph, and community structure, read `graphify-out/GRAPH_REPORT.md` — regenerated by a post-commit hook, always current.

### Archive folders (gitignored — do not read, reference, or treat as current)

Historical artifacts kept for nostalgia. May be stale or broken.

- `docs/archive/` — superseded specs and explorations.
- `scripts/archive/` — old bash TUI (monitor.sh, sparkline.sh, agents.sh), replaced by Go thermal.
- `tests/archive/` — tests for archived scripts.
- `thermal/cmd/archive/` — one-off Go experiments (breathe, comets, sparkdebug).
- `bin/archive/` — compiled binaries from archived experiments.

## JSONL event bus (the bash↔Go seam)

Bash hooks write to `$TMPDIR/coolant-$USER.events.jsonl`. Go's event tailer (`collector/events.go`) polls this file at 500ms. It is the only path from the hooks to the dashboard (the work-queue door execs thermo, but as its own process, not the running dashboard). The JSONL schema is defined by `coolant_event` in `common.sh` and parsed by `TailEvents` in `events.go`.

Every line carries `"schema":1` (envelope shape contract — bumps on rename or removal, additive optional fields stay at 1). Writes are serialized via the non-reentrant `coolant_lock` mkdir-mutex so parallel hooks emitting >PIPE_BUF payloads can't splice. Lock-acquisition timeout falls through to an unsynchronized write and bumps `$COOLANT_DEGRADED_COUNT` (out-of-band counter, truncated on cold-start SessionStart — resume/clear skip it so a continued session's bus isn't reset). The Go schema gate at `internal/stats` filters pre-versioning events at parse time — old and new envelopes coexist in the same JSONL ("virtual chop").

A second JSONL bus carries Claude Code's beta OTEL emissions: thermo embeds an OTLP/HTTP receiver on `127.0.0.1:4318`, writes parsed metric data points to `$TMPDIR/coolant-$USER.cc-otel.jsonl`, and an in-process tailer feeds the cc-otel reconcile loop in `internal/otel/cc/`. The raw sink rotates to a single `.1` sibling at 10 MB (checked per request inside the write mutex, mirroring the findings writer) — without it the file is unbounded, and `$TMPDIR` is not a safety net: macOS only sweeps entries untouched for ~3 days and this one is written every 10 seconds. Rotation is signalled in-process (`Receiver.OnRotate` → `MetricsTailer.NoteRotation`, wired in `startCcOtel`) and fires **before** the rename, because the tailer polls on its own clock: an inode change it can't attribute is an external recreation and resets the aggregate, whereas a rotation it was told about carries the day window forward and restarts only the read offset. Without that signal the window zeroes mid-day while coolant's own `TokensInTotal` keeps climbing, and `compareTokens` files a `value_mismatch` every reconcile tick until UTC midnight. Note the receiver never reads OTLP `AggregationTemporality`, so a `cumulative` emitter re-sends the whole accumulated metric set every interval and every copy is appended; `delta` reduces the volume but bounds nothing. The reconciliation surface is read-only against CC OTEL — drift surfaces as filing-grade findings written to the durable `~/.coolant/cc-otel-findings.jsonl`. Review via `thermo cc-findings`; enable via `scripts/enable-cc-otel.sh`. The findings file persists `session.id`, `user.account_uuid`, and `organization.id` for triage; `user.email` is stripped at the receiver before reaching disk.

## Work queue

One machine-wide queue for CPU- and memory-heavy jobs, every repo and session. The door is `scripts/coolant` (`coolant run --class <c> -- <cmd>`, `coolant queue [--json]`), a bash shim over `thermo run|queue` (Go, `thermal/internal/workq`). Ships in **observe** mode (record every job to `~/.coolant/runs.jsonl`, hold none); **enforce** admits against a core budget and memory ceiling in `[queue]` of `~/.config/coolant/config.toml`. Shipped class weights are a starting point; `coolant queue weights` (read-only) suggests per-machine weights from that machine's records. Weights and the switch to enforce stay each user's own config edits — never shipped as defaults. The grant (`COOLANT_GRANTED_CORES`) is an admission budget a caller may ignore, so a class's weight must cover what its job really uses; `check` and `suite` are weighted by policy (more than half the budget, so two never overlap), not by measured cores. Interactive callers jump the waiting line, lanes (`COOLANT_LANE`) wait FIFO, nothing has a clock, nested runs pass through on a live ancestor's `COOLANT_TICKET`, and every failure to use the queue degrades to running the command with one warning. Caller contract (flags, env, exit codes, records): `docs/work-queue.md`.

## Distribution

Plugin and dashboard ship separately. The plugin installs via Claude Code's marketplace system; the dashboard is a prebuilt binary on GitHub Releases.

- **Marketplace:** `todd-w-shaffer/marketplace` repo hosts the plugin manifest. Coolant is referenced via a `git-subdir` source pointing at this repo's main HEAD — no automation needed; pushing to main publishes new versions immediately.
- **Binaries:** `thermo-darwin-arm64` and `thermo-darwin-amd64` attached to GitHub Releases. Cut automatically by `.github/workflows/auto-release.yml` on every push to `main` that touches `thermal/**`, `scripts/**`, or `hooks/**` — bumps minor semver (seeded at v0.4.0), cross-compiles both arches with `CGO_ENABLED=1` on macos-latest, and runs `gh release create --target $SHA`. Bash-only commits cut releases with binaries identical to the previous release; that's a noisy version bump but architecturally honest, since coolant's runtime spans both layers. The stamp commit pushes to `main` with the default token, and only that `paths:` filter keeps it from starting the workflow again, so every stamped file stays outside it (`tests/release_stamp.bats` fails when one matches). Manual major bumps: push a `vX.Y.Z` tag to trigger `release.yml`. Local build: `CGO_ENABLED=1 GOARCH=arm64 go build -o bin/thermo-darwin-arm64 ./cmd/thermal/ && CGO_ENABLED=1 GOARCH=amd64 go build -o bin/thermo-darwin-amd64 ./cmd/thermal/` (from `thermal/`).
- **Install script:** `install.sh` downloads the binary for the user's arch, asks where to put it, and optionally installs the braille statusline to `~/.claude/` with settings.json patching. `install.sh --upgrade` delegates to `scripts/upgrade.sh` for silent re-fetch of both artifacts. The binary refresh inside `scripts/upgrade.sh` prefers `thermo upgrade` (atomic sibling-temp + `os.Rename` via `internal/upgrader/`) and falls back to `curl` only when the existing binary can't run the subcommand; that fallback also downloads to a sibling temp file and renames it over the binary only when the download completed and is non-empty — so both user-facing entry points (`thermo upgrade` directly, or `install.sh --upgrade`) converge on the atomic Go upgrader for the binary. Statusline refresh stays in bash since it's a bash artifact.
- **Staleness detection:** Daily TTL check against `VERSION` on main, cached at `$TMPDIR/coolant-$USER.latest-version`. Thermo's notification banner is the sole staleness surface and shows "update available". (The per-session statusline previously appended a dim yellow ⬆ glyph; that was removed because system-wide signals don't belong on a per-session surface.) `[updates]` TOML section controls TTL and opt-out.

## Testing

Tests are a dev dependency — they don't ship with coolant. New scripts must have tests before merge; new behavior on existing scripts must have a failing test first (red-green-refactor).

- Bash (bats-core): see `scripts/CLAUDE.md`.
- Go: see `thermal/CLAUDE.md`.

## graphify

Knowledge graph at `graphify-out/`. Post-commit hook keeps it current automatically. Read `graphify-out/GRAPH_REPORT.md` for god nodes and community structure before deep codebase questions.
