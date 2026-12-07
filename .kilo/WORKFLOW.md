# Kilo Workflow: Execution Loop, Model Selection, and Persistent State

Project-level behavior management for the ALS Axonal Transport & Energy-Starvation Simulator.
This file governs **how** work is done; `AGENTS.md` governs **what** the codebase is and which
commands to run. When they conflict, `AGENTS.md` wins on repository facts (layout, commands,
conventions) and this file wins on process.

This workflow is adapted from the EconData process. The `.NET`/Roslyn checks are replaced with Go
checks. The biological domain model is pinned separately in `.kilo/BIO_CONTEXT.md`, and the UI
anti-slop filter is pinned in `.kilo/work/antislop.md`. All three are injected through
`kilo.jsonc` `instructions`.

## Chat & Visibility Discipline

- Execute silently: do not narrate individual file reads, searches, or routine shell commands in
  chat.
- Surface only: (1) the Step 0 plan when approval is required, (2) blockers or open questions, and
  (3) the final verification ledger and any commit/Draft PR link.

## Tiered Model Orchestration

Match model capability to task complexity. Do not override the user's selected session/global
model unless configured in `kilo.jsonc` or escalating to T3 reasoning.

| Tier | Task types | Model guidance | Cost discipline |
|---|---|---|---|
| T1 — Mechanical | Scaffolding, boilerplate, docs, README/controls text, renaming, formatting, presets, test fixtures, mechanical edits across many files | Active session/global model (or `small_model` if configured) | Fast-path: skip `.kilo/work/` ceremony and execute directly after classifying. |
| T2 — Standard | Feature implementation to an approved plan, tests, engine/bio/dashboard wiring, presets, parameter validation, small refactors, bug fixes with a known cause | Active session/global model (default) | Escalate to T3 on the second failed attempt at the same problem. |
| T3 — Deep | Hard reasoning: determinism, SoA memory layout, spatial/statistical math, race-free streaming, kymograph ring buffers, sweep concurrency, root-causing failures with no reproduction | Active reasoning model, `variant: high` if available | Use deliberately and briefly; hand results back to T2 for execution. |

Rules:

- **Classify before starting.** State the tier at the top of the plan (Step 0). If unsure, start
  T2; the first failed verification escalates one tier.
- **T3 is for decisions, T2/T1 is for typing.** Use T3 to produce a design, a diagnosis, or a diff
  sketch; execute the resulting edits on a cheaper tier. Do not leave long mechanical sequences on
  T3.
- **Never downgrade verification.** A T1 edit is still formatted, vetted, built, and tested.
- **Escalation is one-way within a task.** Go up on evidence (failed builds, failing tests,
  unresolved repro), not on vibes.
- **Record the tier** in the plan and in the commit/PR summary so the model split is auditable.

### Agent routing

Subagents inherit the active session model unless overridden in `kilo.jsonc` under `"agent"`
(`explore`, `code`, `debug`). Do not pass hardcoded third-party model strings on `Task` calls
unless escalating to T3.

| Agent | Suggested tier | Use for |
|---|---|---|
| `code` (default) | T2 | Normal implementation work. |
| `debug` | T3 | Failing tests, determinism/race failures, SSE backpressure, sweep deadlocks. |
| `explore` | T1 | Read-only searches before planning. |

## Prompt Caching

Keep provider prompt caches warm so long sessions stay cheap and consistent.

- Put stable context first: this file, `AGENTS.md`, `BIO_CONTEXT.md`, the plan. Do not paste large
  logs or file dumps ahead of them.
- Reference files and symbols by path instead of re-pasting their contents.
- Keep the working documents (`PLAN.md`, `PROGRESS.md`, `ISSUES.md`, `OPTIMIZATIONS.md`,
  `SIMPLIFICATIONS.md`, `ABSTRACTIONS.md`) short and append to the bottom. Never delete or rewrite
  prior entries.
- Do not rewrite or reorder previously sent sections mid-session. Amendment, not rewrite.
- Start a fresh session per phase when the loop changes tier or when the prior conversation is only
  background; the working documents carry the state instead of the transcript.

## Plan Requirements (T2 / T3 Tasks)

Every T2 or T3 plan MUST include, before it is considered approved:

- **Deliverables** — numbered list, each with a "done when" criterion.
- **Target files** — table of `path` -> change.
- **Definition of Done** — checklist of verifiable outcomes (build/test/format/UAT).
- **UAT** — executable commands and the UI states to check.
- **Tier** — T1/T2/T3 plus the escalation trigger.
- **Verification ledger** — table of `Deliverable | Command | Expected | Observed`. Rows may start
  as `TODO`; every row must hold observed output before the plan is complete.
- **Out of scope** — what is deliberately not being built.
- **Open questions** — decisions needed, with a recommended default each.

## Persistent Working Documents (Multi-Step T2 / T3 Tasks)

Six append-only files are the compact source of truth for multi-step or multi-session work. All
live in `.kilo/work/` and are committed with the repo, as are phase plans in `.kilo/plans/`. Skip
`.kilo/work/` updates on single-shot T1 mechanical edits.

| File | Purpose | Updated |
|---|---|---|
| `.kilo/work/PLAN.md` | Active plan: requirements, architecture, tests, UAT criteria, tier | Step 0; amended by appending when scope is approved |
| `.kilo/work/PROGRESS.md` | Execution progress: phase, checklist, current step, next action | Phase boundaries and blockers |
| `.kilo/work/ISSUES.md` | Issue tracker: blockers, discovered bugs, follow-ups, broken links | Whenever an issue appears or closes |
| `.kilo/work/OPTIMIZATIONS.md` | Performance, allocations, memory/latency wins and candidates | Phase 3 (Shrink) or whenever a bottleneck is spotted |
| `.kilo/work/SIMPLIFICATIONS.md` | Dead code removed, flattened flows, unnecessary helpers to cut | Phase 3 (Shrink) or during refactoring |
| `.kilo/work/ABSTRACTIONS.md` | Reusable interfaces, shared contracts, boundaries extracted or proposed | Step 0 (Plan) and Phase 3 (Shrink) |

Rules:

- **Strictly append-only.** Never delete, truncate, or overwrite existing entries in any
  `.kilo/work/*.md` file. When closing, resolving, or superseding an item, append a new dated
  bullet referencing it (e.g., `- [YYYY-MM-DD] [DONE] ...`).
- **Enforced by the append-only plugin.** `.kilo/plugin/append-only-work.ts` auto-loads; it blocks
  `write` over an existing `.kilo/work/*.md` and destructive shell edits (`rm`, `mv`, `sed -i`,
  redirection) against that directory. Use `edit` with the existing text kept as `oldString`;
  record corrections as a new dated bullet.
- **Resume from the docs, not the repo.** New session: read `PROGRESS.md`, then `ISSUES.md`, then
  only the files named as the current step's targets.
- **Checkpoint before major edits.** Record the active phase and target files in `PROGRESS.md`.
- **Be terse.** Bullet points, file paths, decisions, commit SHAs. No narration, no diffs.
- **Archive on completion.** When a plan ships, append its completion summary to the bottom of
  `PLAN.md` under `## Done` and append a reset marker to `PROGRESS.md`.
- One active plan per worktree. Parallel work uses separate worktrees, each with its own
  `.kilo/work/`.

## The Six-Phase Loop

T2 and T3 changes run all six phases in order (T1 mechanical edits run Phases 1 -> 2 -> 4 -> 5).

### 0. Plan

- Classify tier (T1/T2/T3) and name the escalation trigger.
- For T1 edits, state a 3-bullet summary and proceed directly to Phase 1.
- For T2/T3 work, write requirements, architecture, test strategy, and UAT criteria into
  `.kilo/work/PLAN.md`.
- Keep scope minimal; state what is explicitly out of scope.
- Check the invariants in `AGENTS.md` and `.kilo/BIO_CONTEXT.md` the change can violate (SoA
  purity, determinism, no per-entity pointers, no map iteration in `Step`, dashboard parity,
  append-only docs).
- **Pause for explicit approval on T2/T3 plans.** Do not write production code before the user
  approves the plan.

### 1. Test first

- Write unit/integration tests **and** UAT assertions before implementation.
- Tests must be hermetic: use `t.TempDir()`, fixed seeds, and no network. Engine and bio tests must
  not import the dashboard or `net/http`; dashboard tests use `httptest`.
- Confirm the new tests fail for the right reason, and record that in `PROGRESS.md`.

### 2. Implement

- Write the minimum production code needed to make the tests pass.
- Keep `internal/engine` and `internal/bio` free of `net/http` and UI imports.
- All randomness flows through the engine `RNG`; no `math/rand` globals; no map iteration in
  `Step`; tie-break spatial queries by `(metric, index)`.
- Follow `AGENTS.md` style: small files, explicit types, no comments unless they explain a
  non-obvious constant or formula, no global mutable state.
- Every new parameter, solver behavior, observable, or sweep capability must be exposed in the
  dashboard in the same milestone. See the Dashboard Workflow below.

### 3. Shrink

- Re-read the full diff and reduce complexity: delete dead code, collapse helpers, drop
  speculative options, remove duplicated math.
- Append non-trivial simplifications, performance wins, or reusable boundaries to
  `.kilo/work/{SIMPLIFICATIONS,OPTIMIZATIONS,ABSTRACTIONS}.md`.
- Re-run tests after shrinking; behavior must not change.

### 4. Verify

- Run the smallest relevant checks from the `AGENTS.md` quality table.
- Apply the `AGENTS.md` **Verification Protocol** tiers, including a mutation check for new tests
  that assert an absence.
- Fix the root cause of every failure. Never weaken tests, skip checks, or hide warnings.
- Iterate until green; record exact commands and results in the plan ledger and `PROGRESS.md`. If
  a check cannot run here (no browser), say so and mark it un-runnable.

### 5. Commit & Draft PR

- Conventional commit and PR title: `type(scope): summary` (types: `feat`, `fix`, `docs`, `chore`,
  `refactor`, `test`; scopes `engine`, `bio`, `dashboard`, `sweep`, `api`, `docs`, `script`).
- `main` is merge-only. Work on a `type/slug` branch, push origin, and open a **Draft PR** via
  `gh pr create --draft`. Never commit or push directly to `main`; the only exception is an
  explicit user instruction for that specific change or the initial bootstrap commit.
- The PR body must include the verification ledger rows (commands + observed output), the
  test/benchmark result, and any un-runnable checks.
- Append the final summary in `.kilo/work/PROGRESS.md` (and the other docs if applicable): what
  changed, UAT results, tier used, commit SHA, and Draft PR URL.
- Report back.

## Dashboard Workflow & Verification

These three rules apply to every task, including T1 edits:

### 1. Dashboard-First Feature Parity

Every new simulation parameter, solver behavior, biological observable, or batch sweep capability
must be exposed and controllable in the embedded localhost web dashboard
(`http://localhost:8080`) within the same milestone. Never leave features buried in CLI flags
alone. A feature is not done until its dashboard control or view exists and is wired to the
engine.

### 2. Live `.kilo/work/*.md` Sync Contract

The dashboard's Engineering Progress tab parses `.kilo/work/PLAN.md`, `PROGRESS.md`, `ISSUES.md`,
`OPTIMIZATIONS.md`, `SIMPLIFICATIONS.md`, and `ABSTRACTIONS.md` directly from disk via `/api/work`.
Keep Markdown headings, task checkboxes (`- [ ]` / `- [x]`), and append-only entries cleanly
structured and updated after every completed unit of work. Do not rename these files or hide
content inside HTML that the parser cannot render. Append; never rewrite history.

### 3. Dashboard Verification Gate

Before marking any milestone complete in `.kilo/work/PROGRESS.md`, run the Go server and verify
that `/api/work`, simulation playback/kymograph streams, parameter configuration endpoints, and
CSV sweep exports all work end-to-end without server or browser console errors. Record the exact
commands and observed output in `PLAN.md` and `PROGRESS.md`. If no browser is available, mark the
browser-console check un-runnable and say so explicitly; do not claim it passed.

Run `bash scripts/dashboard_uat.sh` for the browser click-through. It builds a scratch server,
runs Playwright 1.65.1 against the live view, preset apply, replicated sweep, heatmap, CSV link,
engineering docs, and playback controls, captures console errors, and writes screenshots to
`output/uat/`. A clean run prints `dashboard uat: ok`.

## Anti-Slop Rules

The full UI, copy, and code-comment filter is `.kilo/work/antislop.md`. It is injected through
`kilo.jsonc` and self-scopes to UI/copy work. In addition to the project rules:

- No mock, synthetic, or fabricated data in the dashboard. Every chart and table comes from the
  engine or the work-doc files.
- No unwired controls. A button either performs its action or is removed.
- No placeholder charts with hardcoded arrays. Empty, loading, and error states are required.
- No stubs, `TODO` placeholders, or "coming soon" without a visible label and a tracked issue.
- No generic game mechanics; every visual maps to a named biological observable.
- No claiming green without observed command output.
- No hidden CLI-only features; dashboard-first parity applies.
- No per-entity heap pointers in the engine; no map iteration in `Step`.
- Dashboard copy follows antislop R-02 and R-16: no em dashes and no AI marketing buzzwords.
- Dashboard UI follows antislop R-25 (contrast), R-26 (functional controls), R-27 (empty/loading/
  error states), R-32 (keyboard access and focus), and R-35 (run and click-through evidence).

## Structured Logging

Every boundary, state change, and handled error emits one structured log event. Debugging must not
depend on reading source or replaying a session. "Everything" means every boundary and every
failure, not every entity or fixed tick.

**Format**
- Go: `log/slog` with `slog.NewJSONHandler` for the server and long-running runs. A text handler is
  allowed for local tests. One JSON object per line, RFC3339 UTC timestamps.
- Stable keys, never string-concatenated fields. Levels: DEBUG, INFO, WARN, ERROR.
- The logger is built once in `cmd/als-sim`, passed explicitly, and never mutated after startup.
  No logger call or package-global logger read inside `Step`.

**Required fields**
- `ts`, `level`, `msg`.
- `component`: `main`, `http`, `runner`, `sweep`, `work`.
- `event`: stable snake_case name (`http_request`, `sweep_done`, `param_apply`).
- Correlation: `request_id` per HTTP request, also returned as `X-Request-ID`; `sweep_id` per
  sweep; `run_id` and `seed` per simulation run.
- Context: `method`, `path`, `status`, `duration_ms`; `module`, `seed`, `step`; `done`, `total`.
- `err` on WARN and ERROR. Never put the error text inside `msg`.

**Coverage**
- Startup and shutdown: version, addr, work dir, module, seed.
- Every HTTP request: one `http_request` completion with method, path, status, duration, request id.
- SSE: connect and disconnect with the current subscriber count; dropped events are counted and
  reported at WARN on a sample interval.
- Controls and parameters: play, pause, step, reset, speed, seed, parameter apply, preset apply.
- Sweeps: start, sampled progress, done, and error with `sweep_id`, `done`, `total`, grid shape.
- Work docs: a WARN for each missing or unreadable tracker with its path.
- Every handled error: log once at the handling site at ERROR or WARN, then return it.

**Constraints**
- Never log secrets, tokens, cookies, credentials, or request bodies that may contain them. Log
  query keys, not secret values.
- No logger calls inside `Step` or any per-entity loop. Log at sampling boundaries (telemetry and
  kymograph cadence). Logging must not change results or the zero-allocation hot path.
- Sample or aggregate high-frequency events instead of flooding the stream.
- Loggers are injected, not global. Tests use a buffer-backed handler and never write to stderr.

**Verification**
- Tests assert `event` plus required fields for HTTP, sweep, control, and error paths.
- `scripts/dashboard_smoke.sh` confirms at least one structured startup line and one
  `http_request` line.
- A new endpoint or background job is not done until it emits its events and a test asserts them.
