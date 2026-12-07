# Progress

## Bootstrap: 2026-12-07

Plan: `.kilo/work/PLAN.md` -> source of record
`/home/muadba/.local/share/kilo/plans/1796606886316-als-bootstrap-plan.md`.
Branch: `main` for the initial bootstrap commit, then `feat/als-sim`. Tier: T2/T3.

Done:
- [2026-12-07] [DONE] Verified source mapping: primer is `/home/muadba/Documents/Code/simulations`;
  ECONDATA is `/home/muadba/Documents/Code/EconData`; the Go dashboard convention reference is
  `/home/muadba/Documents/Code/EconData migration`.
- [2026-12-07] [DONE] Fetched `.kilo/work/antislop.md` from the user-provided raw GitHub URL
  (62,982 bytes).
- [2026-12-07] [DONE] Copied `.kilo/plugin/append-only-work.ts` from primer.
- [2026-12-07] [DONE] Wrote `kilo.jsonc` with `WORKFLOW.md`, `BIO_CONTEXT.md`, and `antislop.md`
  in `instructions`.
- [2026-12-07] [DONE] Wrote `.kilo/WORKFLOW.md`, `.kilo/BIO_CONTEXT.md`, and the six work docs.
- [2026-12-07] [IN PROGRESS] Repo scaffolding and Go implementation.

Next:
- Scaffold `go.mod`, `AGENTS.md`, `README.md`, `Makefile`, scripts, then implement the engine,
  biology, dashboard, and sweep milestones.
- Run the dashboard verification gate before marking each milestone complete.

## Append Log

- [2026-12-07] [NOTE] The requested sibling paths `../primer` and `../ECONDATA` do not exist under
  those exact names; the plan's verified mapping is used instead.
- [2026-12-07] [NOTE] The premise that `kilo.jsonc` already referenced `antislop.md` was not true:
  ALS had no `.git`, `.kilo/work`, or `kilo.jsonc`, and no local `kilo.jsonc` referenced it. The
  file and reference are created in this bootstrap.

## 2026-12-07 Implementation Slice

Tier: T2 execution on the existing T3 design.

- [2026-12-07] [DONE] Added `cmd/als-sim/main.go`: flags, module lookup, runner, dashboard server,
  graceful SIGINT/SIGTERM shutdown.
- [2026-12-07] [DONE] Added embedded dashboard UI at `internal/dashboard/web/` (index.html,
  styles.css, app.js): live axon viewport, kymograph, charts, playback and scrubber, parameter
  controls with preset import/export, STMN2 x SNPH sweep with heatmap and CSV, work-doc view.
- [2026-12-07] [DONE] Populated `Runner.StateView.Tracks` for the axon viewport.
- [2026-12-07] [DONE] Added tests for engine, bio, sim, and dashboard packages.
- [2026-12-07] [DONE] `bash scripts/verify.sh` -> `verify: ok`.
- [2026-12-07] [DONE] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- [2026-12-07] [OPEN] Browser click-through: headless Chrome hung on the open SSE stream, so the
  console and click-through gate is un-runnable until a bounded CDP or Playwright run exists.
- [2026-12-07] [OPEN] Calibration (M7) not started.

## 2026-12-07 Hypothesis Presets

- [2026-12-07] [DONE] Added `internal/sim/presets.go`: baseline, STMN2 loss, SNPH brake,
  STMN2 loss plus SNPH release, and dual rescue, each defined as defaults plus overrides.
- [2026-12-07] [DONE] Added `GET /api/presets` and `POST /api/presets/{name}`; the Config tab now
  has a preset selector and Apply preset button.
- [2026-12-07] [DONE] Added preset validity, independence, application, and 404 tests.
- [2026-12-07] [DONE] `bash scripts/verify.sh` -> `verify: ok`; dashboard smoke -> `ok`.
- [2026-12-07] [OPEN] Browser click-through still un-runnable: headless Chrome hangs even with a
  virtual time budget, so it needs a CDP or Playwright harness with an explicit close.
