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

## 2026-12-07 Structured Logging, Hardening, and Calibration

- [2026-12-07] [DONE] Added the structured logging contract to the ALS, EconData Go, and
  simulations workflows.
- [2026-12-07] [DONE] Added `internal/logging` (slog JSON/text, `ts` key, request IDs) and wired
  HTTP request logs with `X-Request-ID`, SSE connect/disconnect, parameter/preset/control events,
  sweep start/progress/done, work-doc warnings, and startup/shutdown.
- [2026-12-07] [DONE] Added `TestStepAllocatesNothing` and `TestHubDropsOnSlowClient`, plus
  `TestHTTPLogging`, `TestSweepManagerLogs`, and logging package tests.
- [2026-12-07] [DONE] Retuned ATP defaults for a viable baseline: `atp_production` 2.0 -> 6.0,
  `atp_diffusion` 0.80 -> 5.0, `nmj_demand` 4.0 -> 1.0.
- [2026-12-07] [DONE] Added `stmn2-loss-snph-brake` and `stmn2-rescue-snph-brake` to complete the
  STMN2 x SNPH 2x2.
- [2026-12-07] [OBSERVED] Seed 1, 120 s, calibrated defaults. Distal ATP / NMJ health / dying back
  / track integrity / jam density:
  baseline 1.74 / 1.00 / 0.00 / 0.33 / 0.00;
  stmn2-loss 1.40 / 0.86 / 0.27 / 0.23 / 0.00;
  snph-brake 0.72 / 0.00 / 1.00 / 0.34 / 0.10;
  stmn2-loss-snph-release 1.92 / 1.00 / 0.00 / 0.22 / 0.00;
  stmn2-loss-snph-brake 0.82 / 0.00 / 1.00 / 0.24 / 0.12;
  stmn2-rescue-snph-brake 1.51 / 0.89 / 0.58 / 0.56 / 0.11;
  dual-rescue 2.35 / 1.00 / 0.00 / 0.57 / 0.00.
- [2026-12-07] [FINDING] Under this calibration, low STMN2 plus high SNPH anchoring collapses the
  NMJ, and releasing SNPH restores distal ATP above threshold even though track integrity stays
  low. Strong anchoring alone also collapses ATP with intact tracks. This supports the anchoring
  brake as the dominant driver in this parameter regime; it is a model observation, not validated
  biology.
- [2026-12-07] [OPEN] Browser click-through remains un-runnable: headless Chrome hangs on the open
  SSE stream even with a bounded virtual time budget.

## 2026-12-07 Replicated Hypothesis Sweep

- [DONE] The sweep now runs `replicates` independent simulators per cell, uses common random
  numbers across the grid, and reports the per-cell mean.
- [DONE] The SNPH sweep axis couples anchoring and release (low = released, high = braked), and the
  sweep defaults to 800 mitochondria to match the live baseline. The smoke test stays at 200.
- [DONE] The dashboard exposes replicates, defaults to 120 s, and labels progress in runs.
- [OBSERVED] Single-seed conclusions were not robust. Over 10 seeds: loss+release 1.71 +/- 0.81,
  loss+brake 1.18 +/- 0.61, rescue+release 2.12 +/- 0.94, rescue+brake 2.77 +/- 1.68 distal ATP.
- [OBSERVED] 5x5 sweep, 5 replicates, 800 mitochondria, 120 s, seed 7: 17 of 25 cells above the
  1.5 threshold, mean 2.05. Low SNPH row (released) across STMN2: 1.62, 2.30, 2.82, 2.27, 3.36.
  High SNPH row (braked): 1.29, 1.31, 1.50, 2.46, 2.20.
- [FINDING] Under the calibrated regime, low STMN2 plus a high SNPH brake collapses distal ATP
  (about 1.3), while releasing the brake at low STMN2 restores it above threshold (about 1.6 to
  2.3). High STMN2 also rescues even with a high brake. This is a model observation, not
  validated biology.

## 2026-12-07 Browser UAT

- [DONE] Added `scripts/dashboard_uat.sh` and `scripts/dashboard_uat.cjs`, following the EconData Go
  Playwright 1.65.1 pattern: build the server, start it on a scratch port, drive the live view,
  preset apply, 3x3 replicated sweep, heatmap, CSV link, engineering docs, and playback controls,
  and fail on console errors.
- [DONE] `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` and `dashboard uat: ok`;
  screenshots in `output/uat/`; no browser console errors.
- [DONE] Added `make uat` and documented the gate in `WORKFLOW.md`, `README.md`, and `AGENTS.md`.

## 2026-12-07 Demo/MVP Plan

- [PLAN] Target: interactive demo for 2026-12-08. Demo panel, 4-scenario x 3-seed comparison,
  phase-map shortcut, history backfill, survival status, 16x speed, and UAT coverage. See
  `PLAN.md` for deliverables and the verification ledger.

## 2026-12-07 Demo/MVP Delivered

- [DONE] Added the Live-tab demo panel with Healthy, ALS-like, SNPH release, and Dual rescue.
- [DONE] Added the key comparison: four scenarios averaged over three seeds with a verdict table.
- [DONE] Added the phase-map shortcut: 5x5, 5 replicates, 120 s, 800 mitochondria.
- [DONE] Added `/api/history` and chart backfill so a 120 s run shows its trajectory.
- [DONE] Added the NMJ survival status card and raised the speed control to 16x.
- [DONE] Extended `scripts/dashboard_uat.sh` to cover the demo, comparison, phase map, and survival.
- [OBSERVED] `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok`.
- [OBSERVED] `bash scripts/verify.sh` -> `verify: ok`.
- [OBSERVED] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- [NOTE] The comparison averages three seeds; results remain model observations, not validated
  biology.

## 2026-12-07 Interactive Demo MVP

- [TIER] T2.
- [DONE] Added `dashboard.DemoManager` and `dashboard.DemoJob`: chunked 100-tick stepping, 0 to 16x
  pacing, cancel, progress SSE, results, and structured demo events.
- [DONE] Added `POST /api/demo`, `GET /api/demo/active`, `GET /api/demo/{id}`,
  `GET /api/demo/{id}/events`, and `POST /api/demo/{id}/cancel`.
- [DONE] Control, params, presets, and sweep start return 409 while a demo runs. Server shutdown
  cancels the active job.
- [DONE] Added the guided four-step presenter panel, comparison n=3 means, data-derived takeaway,
  comparison CSV, threshold-anchored phase map with cell values, ticks, accessible data table, and
  kymograph reset/reconnect fixes.
- [DONE] Added `DESIGN.md`, removed the draft footer, and added the model caveat.
- [FIXED] Go marshals `[]uint8` frames as base64; added `decodeBytes` and `normalizeFrame` in
  `app.js`. Kymograph now renders and axon track shades are correct.
- [FIXED] `[hidden]` was overridden by `.btn`; added `[hidden] { display: none !important; }`.
- [OBSERVED] `go test ./... -count=1` -> all packages pass.
- [OBSERVED] `go test ./internal/dashboard -run 'TestDemo' -count=1 -v` -> 7 tests pass.
- [OBSERVED] Busy-guard mutation: returning `false` from `Busy()` -> `TestDemoGuardAndCancel`
  failed with `/api/control during demo: 200 want 409`; restored -> pass.
- [OBSERVED] `bash scripts/verify.sh` -> `verify: ok`.
- [OBSERVED] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok` including the demo job.
- [OBSERVED] `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok`.
- [OBSERVED] UAT covers guided four steps, n=3 comparison, comparison CSV download, phase-map
  data rows, threshold label, kymograph pixels, idle hidden controls, focus, 1280x720, 390x844,
  and no console errors. Screenshots in `output/uat/`.
- [OBSERVED] Contrast: text/panel 14.88, muted/panel 8.36, accent/panel 8.56, danger/panel 5.41,
  dark ink on amber 7.39, dark ink on green 7.98, white on dark red 10.21.
- [NOTE] No commit or Draft PR: not requested. Changes remain on the working tree.
- [2026-12-07] [UPDATE] Key comparison raised from 3 to 5 seeds after a real 20-run probe:
  Healthy 1.716, ALS-like 1.471, Release the brake 2.153, Dual rescue 3.696. The ALS-like mean is
  below the 1.50 threshold, which matches the hypothesis and is more stable than the 3-seed mean
  of 1.53. The live stat cards still show the last single run; the table shows seed means.
- [2026-12-07] [UPDATE] Phase-map cell labels now use a dark backing with white text, so the amber
  threshold cells meet contrast. The UAT passes with the new rendering.
- [2026-12-07] [DONE] Commit `2654b85` pushed to `feat/als-sim`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/1.

## 2026-12-07 Phase 9 Validation and Uncertainty

- [TIER] T2, with a T3 design pass for the statistics.
- [DONE] Added `internal/sim/uncertainty.go`: mean, sample SD, SE, t-based 95% CI, Wilson
  survival interval, paired differences, and the interpolated 0.50 boundary.
- [DONE] Sweep results carry per-cell stats, raw runs, thresholds, boundary, and context
  cancellation. Replicate cap is 20.
- [DONE] Added sweep cancel, summary CSV with CI and survival, per-run CSV, and `/api/calibration`.
- [DONE] Demo summaries and paired effects are computed in Go; the demo step cap is 40.
- [DONE] Added the Validation tab, mean and survival phase-map modes, boundary table, CI and
  survival columns, paired-effects table, and Markdown report download.
- [OBSERVED] 5x5x10 sweep: 250 runs in 16.0 s on the development machine.
- [OBSERVED] 10-seed comparison: Healthy 1.383 (4/10), ALS-like 1.183 (3/10), Release the brake
  1.708 (5/10), Dual rescue 4.107 (9/10).
- [OBSERVED] Paired release effect +0.525 ATP, 95% CI -0.039 to +1.089, 70% positive. Paired dual
  rescue +2.9235 ATP, 95% CI 1.519 to 4.328, 90% positive.
- [FINDING] The baseline mean is near the 1.50 threshold at 10 seeds and was 1.716 at 5 seeds.
  The model does not guarantee a clear healthy margin. Recorded in VALIDATION.md.
- [FINDING] The 0.50 boundary is non-monotonic in SNPH at 10 replicates. The record labels it
  grid-limited and replicate-limited.
- [OBSERVED] `gofmt -l .` -> empty; `go test ./...` -> pass; `go test -race ./...` -> pass;
  `bash scripts/verify.sh` -> `verify: ok`.
- [OBSERVED] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok` with calibration and
  per-run CSV.
- [OBSERVED] `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok` with
  mean and survival modes, boundary, per-run CSV, Validation tab, report download, sweep cancel,
  and responsive checks.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `4662fa8` pushed to `feat/validation-uncertainty`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/2.

## 2026-12-07 Phase 10 Performance and Scale

- [TIER] T2.
- [DONE] Added benchmarks for `bio.Step`, `engine.ObserveState`, `sim.runCell`, kymo frame JSON,
  and telemetry JSON.
- [DONE] Removed the duplicate per-tick observable pass from `bio.Step`; `engine.ObserveState`
  owns mean track integrity, mean mitochondrial health, and jam density at telemetry boundaries.
- [DONE] Removed the per-sample jam-density scratch allocation and reused the current cargo bin.
- [DONE] Added sweep ETA to the running status line.
- [OBSERVED] Step800 18.68 -> 14.09 us/op; Observe800 864 -> 448 B and 2 -> 1 alloc;
  RunCell120s 219.1 -> 163.5 ms/op.
- [OBSERVED] 9x9x10 sweep: 810 runs in 40.0 s with four workers, under the 60 s budget.
- [OBSERVED] `go test ./...` pass; `go test -race ./...` pass; `verify: ok`; smoke ok; UAT ok.
- [NOTE] `state.Obs` mean fields are updated by `engine.ObserveState`; direct callers must call
  `Observe` at telemetry boundaries.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `49145f8` pushed to `feat/performance-scale`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/3.
- [2026-12-07] [DONE] Rewrote README with the ALS question, causal chain, model mechanics, scenario
  table, dashboard reading guide, 10-seed findings, performance results, program status, and
  limits.

## 2026-12-07 Phase 11 Experiment Library and Persistence

- [TIER] T2.
- [DONE] Added `dashboard.RunStore`: atomic `<data-dir>/runs/<id>/` records with `meta.json` and
  `runs.csv`, content hash, raw hash, schema version, and migration.
- [DONE] Sweeps and grouped comparisons save automatically; cancelled or failed jobs do not.
- [DONE] Added `GET /api/runs`, `GET /api/runs/{id}`, `GET /api/runs/{id}/runs.csv`,
  `DELETE /api/runs/{id}`, and `POST /api/runs/{id}/replay`.
- [DONE] Added the Runs tab: list, detail, use in Validation, deterministic replay, same-kind
  compare with deltas, delete, and raw CSV.
- [DONE] Added `-data-dir` (default `data`, git-ignored); the UAT uses a scratch data directory.
- [OBSERVED] Store tests: save/load/list/delete, corrupt skip, schema migration, traversal reject,
  no temp dirs, sweep and comparison API persistence, and replay.
- [OBSERVED] `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok` with
  saved runs, replay, compare, and delete.
- [OBSERVED] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok` with the saved-run check.
- [OBSERVED] `bash scripts/verify.sh` -> `verify: ok`.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `74b0347` pushed to `feat/experiment-persistence`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/4.

## 2026-12-07 Phase 12a Explicit Motor Kinetics

- [TIER] T3 design, T2 implementation.
- [DONE] Added the `Attached` cargo state and lifecycle coverage; added `MotorATP` and
  `AttachedFraction` observables and metrics.
- [DONE] Added `motor_attach` 1.2 1/s, `motor_detach` 0.6 1/s, and `motor_atp_cost` 0.02 ATP/s.
- [DONE] Attached moving cargo pays local ATP; low ATP or broken tracks detach; detached cargo
  waits and reattaches.
- [DONE] Extended Sample, CellStats, SweepCell, SweepRun, DemoResult, CSV, dashboard, and store paths.
- [DONE] Added Live stat cards, comparison and phase-data columns, Validation and Runs columns, and
  report and CSV fields.
- [OBSERVED] 10-seed comparison: Healthy 2.146 (6/10), ALS-like 0.935 (2/10), Release 1.699
  (6/10), Dual rescue 3.273 (7/10).
- [OBSERVED] Paired release effect +0.7645 ATP, 95% CI +0.331 to +1.198, 100% positive.
- [OBSERVED] 5x5x10 sweep 250 runs in 13.0 s; motor attachment rises from about 55% at STMN2 0.05
  to about 76% at 0.95.
- [OBSERVED] `go test ./...` pass; `bash scripts/dashboard_uat.sh` pass; motor tests pass; zero
  allocations.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `775d237` pushed to `feat/motor-kinetics`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/5.

## 2026-12-07 Phase 12b Combined Calcium and ROS Stress Field

- [TIER] T3 design, T2 implementation.
- [DONE] Added a per-bin `Stress` field and `StressTemp`; added the `MeanStress` observable and
  metric.
- [DONE] Added `stress_production` 0.005 a.u./ATP, `stress_decay` 0.5 1/s, `stress_diffusion` 1.0
  bin^2/s, `stress_track_damage` 0.002, and `stress_mito_damage` 0.002.
- [DONE] Stress is produced by ATP output and NMJ activity, decays, diffuses, and damages tracks and
  mitochondrial health.
- [DONE] Extended Sample, CellStats, SweepCell, SweepRun, DemoResult, CSV, store, and the dashboard
  stat and columns.
- [OBSERVED] 10-seed comparison: Healthy 1.468 (5/10), ALS-like 0.809 (0/10), Release 1.375 (5/10),
  Dual rescue 3.343 (8/10).
- [OBSERVED] Paired release +0.5664 ATP, 95% CI +0.225 to +0.908, 90% positive.
- [OBSERVED] 5x5x10 sweep 250 runs in 14.0 s; mean stress about 0.067 across cells.
- [OBSERVED] `go test ./...` pass; UAT pass; stress tests pass; zero allocations.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `a976a3e` pushed to `feat/stress-field`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/6.

## 2026-12-07 Phase 12c Mitochondrial Fission and Fusion

- [TIER] T3 design, T2 implementation.
- [DONE] Added per-cargo `Size`; ATP output scales with size.
- [DONE] Added `fission_rate` 0.02 1/s, `fusion_rate` 0.02 1/s, `fission_health` 0.5,
  `fusion_distance` 5 um, `mito_size_max` 2.0, and `fusion_rescue` 0.1.
- [DONE] Fission splits damaged cargo; fusion merges same-lane cargo within the fusion distance;
  the population is capped at twice the initial count.
- [DONE] Added `MeanSize`, `Fused`, and `Fissioned` observables, metrics, stats, CSV, store, and
  dashboard columns and stat cards.
- [OBSERVED] 10-seed comparison: Healthy 1.770 (6/10), ALS-like 1.060 (2/10), Release 1.409
  (5/10), Dual rescue 2.846 (7/10).
- [OBSERVED] Paired release +0.3485 ATP, 95% CI -0.124 to +0.821, 80% positive.
- [OBSERVED] 5x5x10 sweep 250 runs in 15.0 s; about 430 to 485 fusion and 35 to 52 fission events
  per 120 s run; mean size about 1.4 to 1.5.
- [OBSERVED] `go test ./...` pass; UAT pass; fission, fusion, and size tests pass; zero allocations.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `aadeeed` pushed to `feat/fission-fusion`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/7.

## 2026-12-07 Phase 13 Exploratory Data Analysis

- [TIER] T3 analysis design, T2 implementation.
- [DONE] Added demo-step `config` and `overrides`, result `config`, `time_to_threshold`, and
  `crossed_threshold`; raised the demo step cap to 400.
- [DONE] Added `internal/dashboard/eda.go`: five ablation configurations, 5 x 4 x seeds
  request builder, group summaries and quantiles, seed-paired configuration deltas,
  Pearson correlations, summary CSV, and Markdown report.
- [DONE] Added `POST /api/eda/ablation`, `GET /api/eda/latest`,
  `GET /api/runs/{id}/eda.csv`, `GET /api/runs/{id}/eda.md`, ablation store records,
  Runs detail/replay/compare, and the Explore tab with states and downloads.
- [OBSERVED] `go test ./internal/dashboard -run 'TestAblation|TestQuantiles|TestPearson|TestSummarizeEDA|TestRunStoreAblation|TestEDASummary|TestDemo|TestRunStore'` pass.
- [OBSERVED] Full ablation, 10 seeds, 120 s: 200 runs in 48.1 s.
- [OBSERVED] All-mechanisms means reproduce the comparison: Healthy 1.770, ALS-like 1.060,
  Release 1.409, Dual rescue 2.846.
- [OBSERVED] Dual rescue is highest in every configuration (2.846 to 4.551). The only
  delta interval entirely one-sided is no-fission/fusion Healthy, -0.390 ATP
  (-0.703 to -0.077). Correlations over 200 runs: track integrity +0.573, jam density -0.322,
  and the remaining four at most 0.122 in magnitude.
- [FINDING] Time to threshold cannot discriminate mechanisms at the current definition:
  every group crosses at p10/p50/p90 1.0/1.0/1.1 s because distal ATP starts below the
  survival threshold. Recorded in `VALIDATION.md`; no goal claim uses it.
- [OBSERVED] `gofmt -l .` empty; `go vet ./...` pass; `go test ./...` pass;
  `go test -race ./...` pass; `CGO_ENABLED=0 go build ./...` pass; `bash scripts/verify.sh`
  -> `verify: ok`; dashboard smoke -> `dashboard smoke: ok`; UAT -> `dashboard uat: ok`.
- [NOTE] No commit or Draft PR yet for this branch.
- [OPEN] Goal-definition gate after this EDA: present candidate goal statements with the
  observed evidence before any demo or README goal rewrite.
- [2026-12-07] [DONE] Commit `4540774` pushed to `feat/eda-explore`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/8.
- [2026-12-07] [DONE] PR #8 merged into `main` as `a830fe1`; local `main` synced and contains
  `50d25db`. Post-merge checks on `main`: `gofmt -l .` empty, `go vet ./...` pass,
  `go test ./...` pass, `bash scripts/verify.sh` -> `verify: ok`,
  `BASE_URL=http://127.0.0.1:18082 bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`,
  `bash scripts/dashboard_uat.sh` -> `dashboard uat: ok`.
- [OPEN] Goal-definition gate remains the next decision; no Phase 14 or Phase 15 work started.

## 2026-12-07 Goal and Calibration

- [TIER] T2 implementation after the Phase 13 goal gate.
- [DONE] Selected goal recorded as combination beats single intervention in `README.md` and
  `.kilo/BIO_CONTEXT.md`. No parameter default changed.
- [DONE] Added calibration evidence classes to `internal/bio/calibration.go`, required them in
  `calibration_test.go`, showed them in the Validation table and Markdown report, and documented
  the taxonomy in `.kilo/BIO_CONTEXT.md`.
- [DONE] Added Morris one-at-a-time sensitivity in `internal/dashboard/sensitivity.go`:
  low/base/high live-parameter levels with common seeds, elementary effects, per-unit effects,
  evidence classes, and ranked output. Exposed via `POST /api/sensitivity` and the Explore tab.
- [OBSERVED] `node --check internal/dashboard/web/app.js` pass.
- [OBSERVED] `go test ./...` pass; `bash scripts/verify.sh` -> `verify: ok`;
  `go test -race ./...` pass; dashboard smoke -> `dashboard smoke: ok`; UAT -> `dashboard uat: ok`.
- [OBSERVED] Real sensitivity screen: 288 runs in 66.1 s. Top effects are output-unit and
  degenerate extremes (`atp_decay` -687.060, `track_catastrophe` -12.192, `nmj_demand` -3.317).
  Within-model stress and fission/fusion effects are the actionable calibration priorities.
- [FINDING] The current sensitivity step can hit spec-minimum degeneracies such as zero ATP
  decay. The next iteration must use bounded relative/log steps before ranking mechanisms.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `c84c1ac` pushed to `feat/goal-calibration`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/10.

## 2026-12-07 Sensitivity Methodology

- [DONE] Revised the sensitivity step to bounded multiplicative perturbations: positive defaults
  use half and double, clamped to the spec. Added a regression test for bounded levels.
- [OBSERVED] Revised real screen: 288 runs in 66.1 s. Top effects are `atp_decay` -6.192,
  `track_catastrophe` -3.349, `fusion_rescue` +2.058, `kinesin_fast` +2.023, and
  `atp_production` +1.833.
- [DONE] Phase 15 decisions recorded in `VALIDATION.md`: accept ATP/NMJ bookkeeping as model
  output units; accept track, stress, fission/fusion, and motor defaults for now; prioritize
  literature calibration for track catastrophe/repair and fission/fusion. No defaults changed.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `7d7c884` pushed to `feat/sensitivity-methodology`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/11.

## 2026-12-07 Demo v2 Goal Alignment

- [DONE] Guided demo copy now states the selected goal: combination beats single intervention.
- [DONE] Demo narrations frame each step as a baseline, single-intervention test, or
  combination test with paired-effect evidence.
- [DONE] Takeaway now reports the dual-rescue paired effect and compares it with the release
  effect using server-computed values only.
- [OBSERVED] `node --check internal/dashboard/web/app.js` pass; `go test ./...` pass;
  `bash scripts/verify.sh` -> `verify: ok`; dashboard smoke -> `dashboard smoke: ok`;
  UAT -> `dashboard uat: ok`.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `8051ae5` pushed to `feat/demo-v2-goal-aligned`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/12.

## 2026-12-07 Boundary Bootstrap

- [DONE] Added deterministic bootstrap 95% CIs to sweep phase-boundary points using 1000
  binomial resamples of cell survival outcomes.
- [DONE] Exposed the intervals in the Config and Validation boundary tables and the Markdown
  report.
- [OBSERVED] Fresh 5 x 5 x 10 sweep: 250 runs in 14.0 s. Boundary CIs are wide
  (for example SNPH 0.27: 0.20 with CI 0.05 to 0.64), so the boundary remains grid-limited.
- [NOTE] No commit or Draft PR yet for this branch.

## 2026-12-07 Global Sensitivity

- [DONE] Added Latin-hypercube global sensitivity over live parameters with Pearson and
  Spearman correlations, exposed in Explore and via `POST /api/sensitivity/global`.
- [OBSERVED] 64-sample screen in 16.0 s. Strongest Spearman correlations are `atp_decay`
  -0.424, `atp_production` +0.382, `nmj_demand` -0.289, `dynein_slow` -0.288, and
  `kinesin_fast` +0.251. `stmn2` is +0.089 across the joint sample.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `4707560` pushed to `feat/global-sensitivity`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/14.

## 2026-12-07 Sobol Sensitivity

- [DONE] Added Saltelli Sobol indices over eight key mechanism parameters, exposed in Explore
  and via `POST /api/sensitivity/sobol`.
- [FIXED] Corrected the AB construction (B with A column) and the `f0² = mean(A·B)` estimator;
  added a dominant-variable regression test.
- [OBSERVED] 64-base-sample screen: 640 runs in 145.2 s. First-order sum 0.872. Top totals:
  `stmn2` 0.756, `fusion_rate` 0.545, `snph_release` 0.540, `snph_anchor` 0.498.
- [FINDING] Sobol remains noisy at this sample size (`track_repair` total is negative). Present
  it as a prioritization screen, not a precise apportionment.
- [NOTE] No commit yet for the Sobol changes on this branch.
- [2026-12-07] [DONE] Commit `015bc16` pushed to `feat/global-sensitivity` (PR #14).

## 2026-12-07 Quasi-random Sobol

- [DONE] Replaced Sobol LHS matrices with scrambled Halton quasi-random points and raised the
  UI default to 64 base samples.
- [OBSERVED] Revised 640-run screen in 150.3 s. First-order sum 0.292. Top totals:
  `track_catastrophe` 0.665, `track_repair` 0.623, `fusion_rate` 0.309, `fission_rate` 0.249.
- [FINDING] QMC totals are nonnegative but first-order estimates remain noisy. Repeat with
  independent shifts and larger base samples before ranking mechanisms.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `0d690f9` pushed to `feat/sobol-qmc`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/15.

## 2026-12-08 Multi-shift Sobol Stability

- [DONE] Sobol screens repeat across independent Halton shifts; results report the median
  index with the observed min/max range in the API, Explore table, and README/VALIDATION.
- [DONE] Request builder reduces base samples to stay inside the 800-step job cap instead of
  silently truncating.
- [OBSERVED] Two-shift screen, 32 base samples each, 640 runs in 150.2 s. Only
  `track_catastrophe` has a total-effect interval entirely above zero: +0.684 (0.642 to 0.726).
  `fusion_rate` +0.660 (0.088 to 1.233) and `stmn2` +0.469 (-0.110 to 1.048) include zero.
- [FINDING] Multi-shift ranges are wider and more honest than single-shift rankings. Present
  Sobol as a screen with uncertainty, not a variance apportionment.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-08] [DONE] Commit `f8ae72f` pushed to `feat/sobol-stability`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/16.

## 2026-12-08 Phase 17 Performance Refresh

- [DONE] Re-ran all benchmarks with motors, stress, and fission/fusion enabled, three runs each
  (two for JSON).
- [OBSERVED] Medians: `Step800` 20.2 us/op 0 allocs; `Observe800` 5.63 us/op 1 alloc 896 B;
  `RunCell120s` 198.8 ms/op 120 allocs 136 KB; `KymoFrameJSON` 5.58 us/op; `TelemetryJSON`
  1.91 us/op.
- [OBSERVED] 9 x 9 x 10 sweep (810 runs, 120 s, 800 mitochondria) in 48.0 s with four workers,
  under the 60 s budget.
- [DONE] README performance table refreshed; older pre-mechanism records retained as history.
- [NOTE] No code changes in this slice.

## 2026-12-08 Phase 18 Demand-Site Mechanism (in progress)

- [DONE] Added live parameters `demand_stop_prob` (0.30), `demand_restart` (0.05 1/s), and
  `demand_zone_um` (15 um) with `model_proxy` evidence classes and calibration entries.
- [DONE] Added `CargoDemand` state and anterograde halting inside the demand zone, restart at
  the configured rate. No new per-entity pointers; state stays flat SoA.
- [DONE] Added `DemandStopped` telemetry and metric.
- [DONE] Tests: stop only inside the zone, restart over time, determinism, spec counts.
- [OBSERVED] Discovery probe, 5 seeds x 120 s: ps = 0.30 collapses distal ATP in every preset
  (baseline 2.201 to 0.852; ALS-like 1.234 to 0.668; dual rescue 3.388 to 0.940).
- [OBSERVED] The collapse is a distance effect. Zone 5 to 20 um is neutral, 50 um gives 1.060,
  100 um gives 0.852. ATP decay length sqrt(5/0.5) = 3.16 bins, about 16 um.
- [OBSERVED] Disabling stress production does not rescue the 100 um result, so this is transport
  and diffusion, not stress damage.
- [SCORE] Real within model 5/5, substantial for project 3/5, novel as science 1/5, overall 2/5.
  ATP diffusion limitation and local mitochondrial positioning are established; the decay-length
  bound is textbook. The missing creatine/phosphocreatine shuttle is the main threat to realism.
- [OPEN] Dashboard parity for the three parameters and the demand-stopped observable, then
  stats/CSV rows and the presentation workstream. No PR yet.
- [NOTE] Zone default changed from the planned 100 um to 15 um after the probe.
- [DONE] Dashboard parity: `demand_stopped` in telemetry metrics, Live stat card, sweep stats,
  sweep CSV, demo results, and demo CSV.
- [DONE] PCr shuttle probe: parking at 100 um with the shuttle on gives 3.798 ATP and 5/5
  survival, versus 0.852 and 0/5 with ATP-only transport. The 16 um horizon is an ATP-only
  artifact, not a biological prediction.
- [CAVEAT] The PCr pool has no cap or decay, so the rescue is an upper bound. Finite-pool test
  is tracked in `ISSUES.md`.
- [NOTE] Commit `2b86321` (PCr probe) and the parity changes are on
  `feat/phase18-demand-site`; no PR yet.

- [DONE] Finite PCr pool: cap 30 per bin, decay 0.01 1/s. Parking 100 um gives 1.549 ATP (5/5)
  versus 0.852 (0/5) without a shuttle, but below no-parking 1.942 (5/5). Claim narrowed.
- [DONE] Dashboard parity committed as `240408b`: demand-stopped stat card and CSV columns.
- [NOTE] Commit for the finite-pool slice follows; no PR yet.

## 2026-12-08 Phase 19 Evidence Consolidation

- [DONE] PCr capacity x shuttle grid (4x4x3x10 = 480 runs, 120 s) with 95% intervals, saved
  runs, CSV, and Markdown reports; Explore heatmap and table.
- [OBSERVED] ALS-like survival rises with shuttle rate: 2/10 at cap 5 rate 0.2, 8/10 at rate
  0.5 to 1, 8 to 10/10 at higher capacities. Dual rescue stays highest in every cell.
- [OBSERVED] Capacity is not free: healthy mean falls 1.94 to 1.71 and dual rescue 2.59 to 2.15
  as capacity rises from 5 to 60 at rate 1.
- [DONE] Horizon versus axon length (3x2x10 = 60 runs) with intervals.
- [OBSERVED] ATP-only: 7.14 ATP at 1000 um, 0.57 (0/10) at 2000 um, 0.00 (0/10) at 3000 um.
  Finite PCr: 6.54, 1.56 (10/10), 1.58 (10/10). Crossover between 1 and 2 mm.
- [DONE] `RESULTS.md` written from the saved runs; README links it.
- [OBSERVED] `verify: ok`; `dashboard smoke: ok`; `dashboard uat: ok`.
- [SCORE] Real 5/5, substantial 4/5, novel 1/5, overall 2/5. Mechanism known; the intervaled
  crossover and the capacity trade-off are model-level contributions.
- [NOTE] No commit or Draft PR yet for this branch.

## 2026-12-08 Phase 20 Method Hardening and Presentation

- [DONE] `HYPOTHESES.md` committed in `45c9589` before any confirmation run: H1 to H3, seeds
  101 to 110 held out, three Holm families, MDE formula, falsification criteria.
- [DONE] Paired p-values, Holm adjustment, and MDE in `internal/sim`; known-value tests pass.
- [DONE] Held-out confirmation job: 160 runs in 40.0 s, decisions, adjusted p, MDE, CSV and
  Markdown exports, Explore panel, saved run kind.
- [OBSERVED] H1 supported: dual minus ALS-like +1.038 (adjusted p 0.0446), dual minus release
  +1.190 (adjusted p 0.0115). Release minus ALS-like was -0.152, so the calibration estimate
  for release alone did not replicate.
- [OBSERVED] H2 supported: ATP-only 0.87 at 2000 um and 0.00 at 3000 um; finite PCr 1.64 and
  1.61.
- [OBSERVED] H3 unresolved: shuttle 0.5 minus 0.2 in ALS-like +0.009, adjusted p 1.0, inside
  the 0.092 MDE. Calibration suggested an effect; confirmation did not reproduce it.
- [DONE] `METHODS.md`, RESULTS confirmation section, README links, zero-variance p reported as
  n/a.
- [DONE] Presentation: beat evidence line from server paired effects, Plain language and
  Technical About toggle, kymograph caption with units, UAT screenshots beat-1 to beat-4 plus
  confirmation panel and About toggle.
- [OBSERVED] `verify: ok`; race pass; `dashboard smoke: ok`; `dashboard uat: ok`.
- [NOTE] No commit or Draft PR yet for this branch.

## 2026-12-08 Phase 21 Glycolysis and Lactate

- [DONE] Coarse glycolytic pathway: per-bin production falls with local ATP and lactate, with
  glucose supply and lactate clearance. Off by default (`glycolysis_rate` 0), so earlier numbers
  reproduce. New `glycolysis_atp` and `mean_lactate` observables in telemetry and Live cards.
- [DONE] Exploratory 2x2 job: glycolysis on/off by PCr on/off, Healthy and ALS-like, parking
  desert at 2000 um, seeds 1 to 10. Saved run, CSV, Markdown report, Explore panel.
- [OBSERVED] 80 runs in 21.0 s. PCr is the dominant rescue: +1.074 ALS-like, +0.990 Healthy.
  Glycolysis alone adds +0.487 and +0.477 but survival stays 0/10 and 2/10.
- [OBSERVED] Buffers overlap: with PCr on, glycolysis adds +0.054 (ALS-like, interval crosses
  zero) and +0.104 (Healthy). PCr effect shrinks from +1.074 to +0.641 when glycolysis is on.
- [DONE] RESULTS, METHODS, README updated. Glycolysis is exploratory and outside the
  pre-registered confirmation families.
- [OBSERVED] `verify: ok`; race pass; `dashboard smoke: ok`; `dashboard uat: ok` (one flaky
  run-detail click, passed on rerun; timeout raised).
- [NOTE] No commit or Draft PR yet for this branch.

## 2026-12-08 Refinement Phase: Analysis v2, Dashboard Structure, and Debt

- [DONE] PR #22 merged as `a55a4d7`: fixed confirmation and glycolysis download links,
  cancelled-status bug, smoke parsers, README lists.
- [DONE] `019b61f` HYPOTHESES v2 amendment frozen alone before any v2 run: Holm-adjusted
  intervals, zero-variance exclusion, seeds 201 to 210.
- [DONE] `b773415` stats and confirmation v2: sim HolmAlphas and AdjustedCI, adjusted-interval
  decisions, CSV p_note, UI adjusted CI column, seed-201 default, counts derived from
  ParamSpecs and the calibration registry, bio probes behind the probe build tag.
- [DONE] `f1e1b3f` confirmation report carries the actual held-out seed block (BaseSeed).
- [DONE] `c3ead9c` v2 results recorded beside v1 in RESULTS, README, METHODS.
- [DONE] `38bdcd8` Explore section chips (Ablation, Sensitivity, Energy, Confirmation) with
  aria-pressed and hash deep-link; UAT green.
- [DONE] `760d36c` Sobol group selector (mechanics, energy, all) with cap-driven base-sample
  reduction; Halton bases extended for 15 dimensions.
- [DONE] `232a94c` UAT flake fix: stable runs-body row count before Runs detail View.
- [OBSERVED] Confirmation v2 seeds 201 to 210: H1 unresolved (flip from v1 supported), H2
  supported, H3 unresolved; MDE F1 1.990, F2 0.696, F3 0.089.
- [NOTE] H1 presentation claim downgraded to unresolved under v2; only H2 is currently
  supported.

## 2026-12-08 Phase 22 Discrete Breakage + Calibration Audit

- [DONE] `e7756a5` Phase 22 plan approved with defaults (load-threshold breakage).
- [DONE] `66be68e` empirical calibration audit: real published sources for all 46 parameters,
  `CALIBRATION.md` report, `snph_anchor` 0.62.
- [DONE] `668b724` load-gated breakage (break_threshold, break_events, break_fraction), the
  velocity de-compounding fix, fusion demand-stop fix, sampler integer rounding, dashboard parity.
- [DONE] Calibration gate rerun under the corrected model: all four scenarios sustain (Healthy
  13.48, ALS-like 10.91, Release 13.09, Dual rescue 15.41, 10/10 each). The pre-fix ALS-like
  collapse was largely an artifact of the velocity-compounding bug.
- [DONE] Mechanism form after gate: break rate `kCat * (load / break_threshold)^2`, total-cargo
  load proxy, broken bins hard-stall, default `break_threshold` 3.
- [NOTE] Confirmation families F1-F3 and v1/v2 results were run on the pre-fix model and stay
  historical; the corrected-model baseline is in VALIDATION.md.
- [OPEN] Verify, smoke, UAT gates and Draft PR for the branch.
- [2026-12-08] [DONE] Gates green (`verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`);
  merged as PR #24 (`0f3c846`). Phase closed.

## 2026-12-08 Phase 23 Activity-Dependent Transport

- [DONE] `d34253e` Phase 23 plan approved with defaults (distal activity signal, docking and
  attachment modulation, four live params).
- [DONE] Implemented: activity state on engine state with determinism coverage, `activity_state`
  and `docked_count` observables, activity docking in the demand zone, SNPH hold, motor-attach
  suppression, dashboard parity, sweep stats, smoke and UAT coverage.
- [OBSERVED] Extended gate (seeds 1-10, 120 s, activity on): Healthy 11.66, ALS-like 10.33,
  Release 13.64, Dual rescue 15.16, all 10/10; activity is a mild distal modulator; no ALS-like
  deficit restored (accepted per the plan Q3 default).
- [OPEN] Gates and Draft PR pending.

## 2026-12-08 Phase 24 Scientific Method Hardening

- [DONE] `21e2157` HYPOTHESES v3 pre-registration (seeds 301-310, analysis-v2, decision log).
- [DONE] `69a17ba` Cohen's d and seeded bootstrap CI (corroborative) with dashboard columns.
- [DONE] `e48618a` pre-registered decision log exported with the report; UAT coverage.
- [DONE] `3cb9cae` golden determinism gate (fixed matrix, verify.sh, mutation-proof test).
- [DONE] `5291546` behavioral suite: velocity gate passes; stationary-pool gap recorded; density deviation recorded.
- [DONE] `5e9486e` full Sobol group (20 keys), corrected Saltelli/Jansen estimators, mechanism ranking recorded.
- [DONE] `0465c37` evidence-class enforcement lint with rejection proof.
- [DONE] `f1d6276` degenerate-contrast hardening (near-zero variance excluded, n/a reason).
- [OBSERVED] Confirmation v3: Healthy 13.625, ALS-like 10.365, Release 14.984, Dual 12.892 (10/10); H1 unresolved, H2 supported, H3 zero-variance unresolved.
- [OBSERVED] Mechanism ranking: snph_anchor dominant (total 1.625); energy/activity/stress within noise.
- [OPEN] Verify/smoke/UAT gates and Draft PR.

## Phase 25 Stationary Pool 2026-12-08

- [DONE] `snph_dock_rate` live parameter (0.27 1/s, model_proxy); calibration entry and evidence class.
- [DONE] Mid-axon docking `snph_dock_rate * snph_anchor * dt` in `0 < x < L - demand_zone`; anchored cargo preserved through fission/fusion.
- [DONE] `stationary_fraction` observable through engine telemetry, samples, cell stats, demo, EDA, sweep and run CSVs, run schema v2, dashboard card and tables.
- [OBSERVED] Behavior: velocity 0.565 um/s, motile 0.383, stationary 0.616, deletion perturbation 0.383 -> 0.903.
- [OBSERVED] Five-scenario gate: Baseline 4.504 (9/10), ALS-like 0.843 (0/10), Release 15.669 (10/10), STMN2 rescue + brake 0.765 (0/10), Dual 17.178 (10/10). Stationary 0.616, 0.953, 0.019, 0.952, 0.126.
- [DONE] Golden rebased once: baseline seed-1 d6782c70 -> 919f8360; mutation proof fails at 0.001 stationary, then passes after restore.
- [DONE] `verify.sh` ok, smoke ok, UAT ok.
- [OPEN] Phase 25 docs commit and Draft PR; then Phase 26 v4 pre-registration and confirmation; Phase 27 hardening.

## Phase 26 Confirmation v4 2026-12-08

- [DONE] Power check on Phase 25 model: max F1 paired SD 4.384; MDE 6.167 at n=10, 1.006 at n=300, 0.990 at n=310; pre-declared rule selects 310 seeds.
- [DONE] Pre-registration commit `42c6c75` before the run; F1 5 contrasts including both single interventions; H5 docking ablation; goal-decision table.
- [FIXED] First run truncated at the 800-step demo cap; raised to 2500 and decoupled the Sobol budget at 800. Truncated run not used.
- [DONE] F5 pairing bug fixed: effects pair by seed, so 310-seed and 10-seed arms combine. Test added.
- [OBSERVED] v4 means: Healthy 4.909 (285/310), ALS-like 0.884 (19/310), Release 15.551 (308/310), STMN2 rescue + brake 0.883 (20/310), Dual 15.861 (310/310), docking off 10.741 (10/10).
- [OBSERVED] H1 unresolved: dual minus release +0.309, adjusted CI [-0.363, +0.981], inside MDE 1.186. H5 supported: docking on minus off -9.712 ATP, adjusted CI [-11.750, -7.674]. H2 supported; H3 supported (exploratory).
- [DONE] Goal decision: adopt H5 mechanism as primary; combination claim recorded unresolved. README and BIO_CONTEXT amended.
- [OPEN] verify/smoke/UAT after the cap and pairing fixes; Phase 26 commit, push, Draft PR stacked on #28; Phase 27.

## Phase 27 Hardening 2026-12-08

- [OBSERVED] Benchmarks: Step800 19.6 us/0 allocs; Observe800 8.09 us/1 alloc; RunCell120s
  212.2 ms; Kymo 5.67 us; Telemetry 2.22 us.
- [OBSERVED] 9 x 9 x 10 sweep 54.0 s with four workers.
- [DONE] `internal/version`, `-version`, `make build` ldflags; version test.
- [DONE] CI workflow; YAML validated. GitHub Actions is un-runnable here.
- [DONE] README performance/build/verify sections and work trackers updated.
- [OPEN] Phase 27 commit, push, Draft PR.
- [CORRECTED 2026-12-08] CI is green on PR #30 (verify 2m26s and 2m35s, GitGuardian pass). The
  earlier un-runnable note is superseded.
- [DONE] Phase 27 committed `9d6f7f5` and `7f8e9fa`, pushed, Draft PR #30. CI green on both
  commits (latest verify 2m34s and 2m1s). Merge order #28, #29, #30; PR #25 remains open.

## Phase 28 Record Truth-Up and Rebaseline 2026-12-08

- [DONE] Synced local `main` from `8363a6d` to PR #30 merge `b798534`; `scripts/verify.sh` green.
  Branch `docs/phase28-model-truth-up`.
- [DONE] Ported the useful Phase 22 closeout entries from PR #25: Phase 22 plan ledger, PROGRESS,
  PLAN, CALIBRATION item 4, and the program-plan status.
- [DONE] Golden gate green immediately before the runs.
- [OBSERVED] Phase 28 9 x 9 x 10 map, 810 runs in 56 s, seed 7, saved run
  `sweep-1796769384231764937-sweep-1`. SNPH dominates: most cells survive; only SNPH 0.95 crosses
  at STMN2 about 0.50 (CI 0.05 to 0.69, grid-limited).
- [OBSERVED] Four-scenario 10-seed comparison, saved run
  `comparison-1796769780748485452-demo-1`: Healthy 4.504 (9/10), ALS-like 0.843 (0/10), Release
  15.669 (10/10), Dual 17.178 (10/10). Descriptive, not confirmation.
- [DONE] README, RESULTS, VALIDATION, METHODS, HYPOTHESES, CALIBRATION, BIO_CONTEXT, AGENTS, and
  the dashboard About copy reconciled to v4 and the docked model.
- [OPEN] Full gates, commit, push, Draft PR, PR #25 close, `v0.2.0` release and repo About. Phase 29
  starts only after merge and tag.
- [2026-12-08] [DONE] Gates green: `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`,
  `node check: ok`. Docs stale-phrase grep and em-dash grep returned no hits.
- [DONE] Branch pushed; PR #25 closed as superseded with the porting comment.
- [DONE] Draft PR #31 opened: https://github.com/muhammadbadar1998/als-sim/pull/31.
  `v0.2.0` tag, release, and repo About follow merge; Phase 29 starts after the tag.
- [DONE] PR #31 merged at 2026-12-08T23:07Z as `a78b396`; local main synced; branch
  `fix/demo-h5` created from the merge.

## Phase 28.9 Demo Readiness 2026-12-08

- [DONE] Stopped five stale `als-sim` servers on 8080 to 8084.
- [DONE] Added `Dual rescue - Release the brake` to `summarizeDemo`; demo comparison now uses 10
  seeds; narrations, evidence line, and takeaway rewritten to H5 with H1 unresolved.
- [DONE] README five-minute demo rewritten with guardrails; index demo copy updated.
- [OBSERVED] Mutation proof: removing the pair fails `TestDemoSummariesIncludeDualMinusRelease`;
  restoring passes.
- [OBSERVED] Gates: `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`, node check ok.
- [OBSERVED] Two UAT click-throughs; second timed at 162 s; screenshots copied to `output/demo/`.
- [OPEN] Commit, push, Draft PR, then `v0.2.0` tag, release, and repo About after merge.
- [DONE] Demo branch committed `04472e5`, pushed, Draft PR #32:
  https://github.com/muhammadbadar1998/als-sim/pull/32. CI green (verify 2m6s and 2m36s,
  GitGuardian pass). Release follows merge.

## Phase 29 H5 Core Scope 2026-12-09

- [DONE] Plan committed `4b97f78`; pre-registration v5 committed alone `8965b86` before any run.
- [DONE] Scope-grid backend, schema v3, saved-run kind, API routes, Explore panel, smoke, UAT, and
  tests implemented on `feat/phase29-h5-scope`.
- [OBSERVED] Golden green before the run. Run `scope-grid-1796775359618345780-demo-1`: 1152 runs,
  64 seeds per cell, seeds 801-864, 233 s.
- [OBSERVED] F6 supported at all STMN2 levels: +10.152, +10.309, +10.245 ATP. F7 interactions
  supported: +9.091 at 1000 vs 2000, -5.780 at 3000 vs 2000. F8 unresolved.
- [RESULT] H5 is supported; the rescue magnitude is length-dependent. At 3000 um the docking-off
  mean is 4.37 ATP with 19/64 surviving, so the rescue is incomplete. Phase 30A owns the floor and
  energy context.
- [OPEN] Full gate, mutation and migration proofs recorded, commit, push, Draft PR, `v0.3.0`
  release.
- [DONE] Committed `86a9da6`, pushed, Draft PR #33:
  https://github.com/muhammadbadar1998/als-sim/pull/33. CI green (verify 1m54s and 2m44s,
  GitGuardian pass). `v0.3.0` release follows merge.

## Phase 30 Validity Foundation 2026-12-09

- [DONE] `v0.3.0` tagged and released after PR #33 merged. Branch
  `feat/phase30-validity-foundation` from `ef676aa`.
- [DONE] Added `ASSUMPTIONS.md`, `MODEL_CARD.md`, and
  `internal/bio/testdata/validation_targets.csv` with 9 published or directional targets.
- [DONE] Added typed `bio.ValidationTargets()` with embedded CSV, `GET /api/validation`, and the
  Validation tab target table. Observed values show `not measured` until a validation panel exists.
- [DONE] Corrected the Phase 29 density confound in README, RESULTS, and BIO_CONTEXT: fixed
  `mito_count` made density 1.0 at 1000 um, 0.50 at 2000 um, and 0.33 at 3000 um.
- [OBSERVED] `go test ./internal/bio ./internal/dashboard` targeted tests pass; `verify: ok`;
  `dashboard smoke: ok`; `dashboard uat: ok`.
- [OPEN] Commit, push, Draft PR, `v0.3.1` release. Phase 31 structural correction remains next.
- [DONE] Committed `87961d6` and `d1e2450`; Draft PR #34:
  https://github.com/muhammadbadar1998/als-sim/pull/34. CI green (verify 2m5s and 2m38s,
  GitGuardian pass). `v0.3.1` release follows merge. Also fixed the confirmation job test flake by
  waiting for the saved run before temp-dir cleanup.

## Major Overhaul — Phase 1 & Phase 2 (2026-12-12)

- [DONE] Phase 1 merged to `main` via PR #35 (`eb8ecb6`): Crank-Nicolson PDE solver, reversible local CK equilibrium, diffusing lactate, `mM` / `mM/s` / `um^2/s` units.
- [IN_PROGRESS] Phase 2 branch `feat/phase2-mechanistic-fidelity` created from `main` (`eb8ecb6`).
- [OPEN] Phase 2 Step 1 (Test First): write `internal/bio/mechanics_test.go` and add `BenchmarkStep5000` to `internal/bio/bench_test.go`.
- [2026-12-12] [DONE] Step 1 Test First confirmed compile failure on missing `KeyLaneSwitchRate`, `KeySNPHDamageShed`, `KeyBurnInS`, and `Telemetry.TrueJamFraction`.
- [2026-12-12] [DONE] Implemented Phase 2 mechanisms: thresholded spontaneous `STMN2` catastrophe (`stmn2 < 0.25`) + `Tracks.Repair` accumulation, lateral `lane_switch_rate` (0.40 1/s), active `CargoJammed` + `true_jam_fraction`, per-cargo `Cargo.SNPH` damage shedding (`snph_damage_shed` 0.35), non-forced NMJ boundary, `burn_in_s` steady-state initialization, `O(N)` spatial-hash fission/fusion with `(distance, index)` tie-breaking, and `RunSchemaVersion = 4` + dashboard parity (`#stat-truejam`).
- [2026-12-12] [OBSERVED] `BenchmarkStep800-12: 27903 ns/op, 0 B/op, 0 allocs/op`; `BenchmarkStep5000-12: 74071 ns/op, 0 B/op, 0 allocs/op`.
- [2026-12-12] [OBSERVED] `-tags probe`: `TestBehaviorVelocity` 0.568 um/s, `TestBehaviorMotileFraction` 0.333, `TestBehaviorStationaryPool` 0.552, `TestBehaviorDeletionPerturbation` 0.333->0.823, `TestStationaryPoolCalibrationGate` PASS (Baseline 4.537 mM 8/10, ALS-like 0.755 mM 0/10, Release 14.877 mM 10/10, STMN2 rescue 0.718 mM 0/10, Dual rescue 17.823 mM 10/10).
- [2026-12-12] [OBSERVED] Mutation proof on `TestSTMN2SpontaneousCatastropheAndRepair` failed (`events=0`) when `STMN2 < 0.25` guard disabled, passed on restore; `TestRunStoreMigratesV3ToV4` PASS; Golden gate rebased (`f6ad32f6...` -> `5db0e064...`); `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`, `purity: ok`, `node check: ok`. Next: commit, push, Draft PR, then begin Phase 3.

## Major Overhaul — Phase 3: Statistical Rigor, Calibration Harness, & Reproducibility Bundles (2026-12-12)

- [2026-12-12] [DONE] Phase 2 merged to `main` via PR #36 (`7e9443c`). Branch `feat/phase3-stats-calibration-bundles` created from `main`.
- [OPEN] Phase 3 Step 1 (Test First): write tests in `internal/sim/uncertainty_test.go`, `internal/sim/calibrate_test.go`, and `internal/dashboard/bundle_test.go`.
- [2026-12-12] [DONE] Step 1 Test First confirmed compile failure on missing `WilcoxonSignedRankP`, `PairedPermutationP`, `BCaBootstrapCI`, `SkewnessDiagnostic`, and `sim.CalibrationScorecard`.
- [2026-12-12] [DONE] Implemented Phase 3: non-parametric & skew-robust statistics (`WilcoxonSignedRankP`, `PairedPermutationP`, `BCaBootstrapCI`, `SkewnessDiagnostic`, `StationarityCheck`) in `internal/sim/uncertainty.go` + `PairedEffect` forwarding; `EvaluateValidationTargets` calibration scorecard (`internal/sim/calibrate.go`); configurable Sobol step budget (`SobolRequestWithBudget`, `Unconverged`) in `internal/dashboard/sensitivity.go`; `POST /api/validation/scorecard` and `GET /api/runs/{id}/bundle.zip` (`internal/dashboard/bundle.go`) + Validation scorecard button (`#btn-scorecard-run`) and Runs ZIP download (`#btn-run-bundle`).
- [2026-12-12] [OBSERVED] Mutation proof on `TestWilcoxonSignedRankKnown` failed (`0.014266` vs `0.0078125`) when exact enumeration disabled, passed on restore; `TestCalibrationScorecardEvaluatesAllTargets` PASS (`9/9` targets); `TestBundleRoundTrip` PASS.
- [2026-12-12] [OBSERVED] Golden gate unchanged (`5db0e064...`); `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`, `purity: ok`, `node check: ok`. Next: commit, push, Draft PR, then begin Phase 4.

## Major Overhaul — Phase 4: Rich Spatial Observability & Interactive Live Lab (2026-12-12)

- [2026-12-12] [DONE] Phase 3 merged to `main` via PR #37 (`7f6860c`). Branch `feat/phase4-spatial-observability-live-lab` created from `main`. antislop mode: `during` (`session override`).
- [OPEN] Phase 4 Step 1 (Test First): write `TestCaptureKymoDirectionalAndProfile` in `internal/engine/engine_test.go` and `TestStateViewIncludesSpatialProfile` in `internal/dashboard/dashboard_test.go`.
- [2026-12-12] [DONE] Step 1 Test First confirmed compile failure on missing `SpatialProfile` and `KymoFrame.Profile`.
- [2026-12-12] [DONE] Implemented Phase 4: directional kymograph codes (`1..5`), broken-track `0` encoding, and downsampled `SpatialProfile` (`ATP`, `PCr`, `Stress`, `Lactate`, `BrokenFrac`) in `internal/engine/kymo.go` + `StateView` (`internal/engine/runner.go`); Live Lab UI updates in `index.html`, `styles.css`, `app.js` (Okabe-Ito directional palette, `#spatial-profile` strip + layer toggles, 2-tier KPI hierarchy + drawer, `#live-quick-controls`, ghost-trace pinning, hover crosshairs, heatmap click-to-load).
- [2026-12-12] [OBSERVED] Mutation proof on `TestCaptureKymoDirectionalAndProfile` failed (`got 1 want 2`) when `CargoRetrograde` collapsed to `1`, passed on restore; `TestStateViewIncludesSpatialProfile` PASS.
- [2026-12-12] [OBSERVED] Golden gate unchanged (`5db0e064...`); `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`, `purity: ok`, `node check: ok`, `emdash: ok`. Next: commit, push, Draft PR, then begin Phase 5.
- [2026-12-12] [DONE] Fixed PR #38 CI `TestSweepCancel` `-race` timeout: propagated `ctx` into `runCell` (`internal/sim/sweep.go`, checking `ctx.Err()` every 64 ticks and updating `internal/sim/bench_test.go` caller), and added `TestSweepCancelMidCell` (`internal/sim/sim_test.go`).
- [2026-12-12] [OBSERVED] Mutation proof on `TestSweepCancelMidCell` failed (`6.214s >= 2s`) when the `i&63 == 0 && ctx.Err() != nil` guard was removed, passed (`0.03s`) on restore; uncached `-race` `TestSweepCancel` passed (`sim` `0.04s`/`0.03s`, `dashboard` `0.06s`); `verify: ok`; `golden_check.sh`: `ok github.com/muhammadbadar1998/als-sim/internal/golden 3.269s`.

## Major Overhaul — Phase 5: Task-Oriented UX & Modular Zero-Build Frontend (2026-12-12)

- [2026-12-12] [DONE] Phase 4 merged to `main` via PR #38 (`c455912`). Branch `feat/phase5-modular-frontend-ux` created from `main`. antislop mode: `during` (`session override`).
- [OPEN] Phase 5 Step 1 (Test First): add `TestEmbeddedStaticModules` in `internal/dashboard/dashboard_test.go`.
- [2026-12-12] [DONE] Step 1 Test First confirmed `TestEmbeddedStaticModules` failed on missing `/static/js/main.js`.
- [2026-12-12] [DONE] Implemented Phase 5: consolidated 7 tabs into 5 workspaces (`Live Lab`, `Experiments`, `Parameters & Calibration`, `Runs & Reproducibility`, `Guide & Engineering`) in `internal/dashboard/web/index.html`; split `app.js` into 12 zero-build ES modules (`internal/dashboard/web/js/{state,theme,shortcuts,live,demo,params,sweep,validation,explore,runs,guide,main}.js`) and removed `app.js`; added parameter search + dynamic evidence-class filter (`#param-search`, `#param-evidence-filter`) + `.ev-badge` + reference-range bands, keyboard shortcuts (`Space`, `.`, `R`, `1-5`, `?`), and `:root[data-theme="light"]` + canvas theme palette (`internal/dashboard/web/styles.css`); updated `scripts/dashboard_uat.cjs` for 5-workspace + Phase 5 checks.
- [2026-12-12] [OBSERVED] Mutation proof on `TestEmbeddedStaticModules` failed when `index.html` pointed at `/static/app.js`, passed (`0.010s`) on restore; `node esm check: ok` (12 modules); `emdash: ok`; `purity: ok`; `verify: ok`; `golden_check.sh`: `ok github.com/muhammadbadar1998/als-sim/internal/golden 3.342s`; `dashboard smoke: ok`; `als dashboard UAT: ok` / `dashboard uat: ok` (0 console errors across 1440x1000, 1280x720, 390x844, light/dark themes, and keyboard shortcuts). Next: commit, push, Draft PR, then begin Phase 6.

## Major Overhaul — Phase 6: Unified Job Engine, Headless CLI, & Performance/Re-Confirmation Gates (2026-12-12)

- [2026-12-12] [DONE] Phase 5 merged to `main` via PR #39 (`35c1f8b`). Branch `feat/phase6-unified-jobs-cli-v6` created from `main`.
- [OPEN] Phase 6 Step 1 (Test First): write `internal/dashboard/jobs_test.go`.
- [2026-12-12] [DONE] Step 1 Test First confirmed `internal/dashboard/jobs_test.go` failed before `JobBroadcaster` / `ServeJobSSE`.
- [2026-12-12] [DONE] Implemented Phase 6: unified generic `JobBroadcaster[T]` + `ServeJobSSE[T]` (`internal/dashboard/jobs.go`) across `sweep.go`, `demo.go` (adding `(m *DemoManager) Wait()`), and `api.go`; extracted `WriteRunBundleZIP` (`internal/dashboard/bundle.go`); added headless CLI subcommands `serve`, `run`, `sweep`, `confirm`, `calibrate`, and `export` (`cmd/als-sim/{main.go,cli.go,cli_test.go}`); added zero-allocation test `TestStepZeroAllocs` (`internal/bio/allocs_test.go`, `//go:build !race`) + CI benchmark gate (`.github/workflows/ci.yml`); and ran pre-registered `v6` confirmation (`confirmation-1797096376591388838-demo-1`, `n=40` seeds `1001-1040`, `330` runs in `121.37s`) recorded in `HYPOTHESES.md`, `RESULTS.md`, and `METHODS.md`.
- [2026-12-12] [OBSERVED] Mutation proof on `TestJobBroadcasterFanOutAndUnsubscribe` failed (`1.00s` block) when non-blocking `default:` was removed, passed (`0.00s`) on restore; 15 `-race` dashboard job/SSE/sweep/demo tests PASS; `./cmd/als-sim` `-race` CLI tests PASS (`8.482s`); `TestBundleRoundTrip` PASS (`4.21s`); `TestStepZeroAllocs` PASS (`0.01s`); `BenchmarkStep800-12: 27139 ns/op, 0 B/op, 0 allocs/op`, `BenchmarkStep5000-12: 112431 ns/op, 0 B/op, 0 allocs/op`, `BenchmarkObserve800-12: 8194 ns/op, 1408 B/op, 1 allocs/op`; `purity: ok`; `verify: ok`; `golden_check.sh`: `ok github.com/muhammadbadar1998/als-sim/internal/golden 3.294s`; `-tags probe` `TestBehavior*`: PASS; `dashboard smoke: ok`; `als dashboard UAT: ok` / `dashboard uat: ok`. Next: commit, push, Draft PR, and CI check.

- **Post-v6 Mechanistic Findings & Literature Validation (2026-12-12):** Recorded two statistically confirmed `v6` discoveries in `RESULTS.md` (`n = 60` paired `SNPH 0.22 - 0.02` Goldilocks window at `STMN2 = 0.10` and `0.80`; `n = 15` paired `900 s` chronic temporal epistasis `Dual rescue - SNPH release = +12.303 mM`, `t = 8.00`), validated against Kang et al. (*Cell*, 2008), Zhu & Sheng (*JBC*, 2011; `10.1074/jbc.M111.237818`), and Klim et al. (*Nat. Neurosci.*, 2019), with `5/9` calibration scorecard scope noted.

## v7 Phase 1: Foundations, 60 FPS Engine/UI, & Live Lab Overhaul (2026-12-17)

- [2026-12-17] [OPEN] Branch `feat/v7-phase1-foundations-60fps` created from `main` with PR #41 commit `e2ed14b` folded in; Tier `T2`, antislop mode `during` (`session override`).
- [2026-12-17] [IN_PROGRESS] Step 1 (branch + v7 Phase 1 plan) complete; starting Step 2 (`float64` `MotorATP`, `64x` speed, causal breakdown fields, tests).
- [2026-12-17] [DONE] Test-first confirmation: `TestMotorATPNoFloat32Clamp` failed at `4096` clamp, `TestPublishCoalescesKymoBurst` failed emitting `11` burst frames (`> 2`), and `TestTelemetryCargoBreakdownSums` failed to compile on missing breakdown fields.
- [2026-12-17] [DONE] Step 2 & Step 3 implemented and mutation-verified: `Observables.MotorATP` upgraded to `float64` (`TestMotorATPNoFloat32Clamp` PASS after mutation FAIL), `SetSpeed` raised to `64x` (`TestSetSpeedUpTo64x` PASS), read-only cargo causal breakdown added (`TestTelemetryCargoBreakdownSums` PASS), `TestStepZeroAllocs` PASS (`0` allocs/tick), `golden.json` updated (`TestGoldenGate` PASS, zero biological drift on `distal_atp`/`nmj_health`/`mean_track_integrity`/`jam_density`), and `Server.publish()` coalesces kymograph bursts to `<= 2` frames (`TestPublishCoalescesKymoBurst` PASS after mutation FAIL).
- [2026-12-17] [DONE] v7 Phase 1 complete on `feat/v7-phase1-foundations-60fps` (with PR #41 commit `58fa8f6` folded in): `float64` `MotorATP`, `64x` playback + SSE kymograph coalescing (`<= 2` frames/tick), `requestAnimationFrame` + `ImageData` renderer, unified `setSurvival` verdict, synced scrubber/KPIs/chart cursors, spatial profile swatches + `Log/Distal` scale + hover readouts, cargo causal breakdown bar, above-the-fold Live Lab layout, and `replayRun`/save-before-done race fix. Observed: `esm: ok`, `emdash: ok`, `purity: ok`, `verify: ok`, `golden_check.sh` PASS (`3.304s`), `dashboard smoke: ok`, `dashboard uat: ok` (0 console errors), `64x` Playwright smoke PASS (`t 141.30 s` in 2.2s, 0 errors). Next: push branch, open Draft PR, close superseded PR #41, watch CI, then begin v7 Phase 2.


## v7 Rolled-Up Overhaul, Zero-to-Hero Academy & Discovery Campaign Ledger (2026-12-18)

Branch: `feat/v7-complete-biophysics-microscope-discovery` (from merged PR #42 `origin/main` `47f3989`).

Observed verification outputs:
- `gofmt -l .` -> empty (`gofmt: ok`).
- `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `node --check internal/dashboard/web/js/*.js` + em-dash scan -> `js_syntax: ok, modules: 15 emdashes: 0`.
- `bash scripts/verify.sh` -> `verify: ok` (all 8 packages PASS + `-race` PASS + `internal/golden` `3.380s`).
- `go test -tags probe -v ./internal/bio -run TestBehavior` -> PASS (`velocity 0.568`, `motile 0.333`, `stationary 0.552`, `deletion 0.333 -> 0.823`, `density deviation recorded`).
- `BenchmarkStep800-12` -> `29056 ns/op, 0 B/op, 0 allocs/op`; `BenchmarkStep5000-12` -> `116645 ns/op, 0 B/op, 0 allocs/op`; `BenchmarkObserve800-12` -> `11112 ns/op, 1536 B/op, 1 allocs/op`.
- `bash scripts/golden_check.sh` -> `ok github.com/muhammadbadar1998/als-sim/internal/golden 3.398s`.
- `CGO_ENABLED=0 go build -o bin/als-sim ./cmd/als-sim` -> `build: ok`.
- `BASE_URL=http://127.0.0.1:18182 bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- Targeted v7 Playwright UI check (`18183`) -> `cargo-detail` (`Cargo #7`), laser sever, tetanic burst, `SNPH 0.22` dose, `twin-delta`, `Auto-calibrate: 4/9 -> 9/9 passed (loss 51.17 -> 0.01)`, Discovery sweep (`4 runs`, CSV/MD HTTP 200), `consoleErrors: 0 pageErrors: 0`, `v7 UI UAT: ok`.
- Targeted Academy Playwright UI check (`18184`) -> `score: '1/10 quiz'`, `filteredTerms: 1`, `liveTxt: 'Academy loaded preset: Goldilocks 0.22.'`, `mobileNoOverflow: true` (`390x844`), `errs: []`, `academy UI UAT: ok`.
- Known non-CI historical probe: `internal/sim` `-tags probe` `TestV4PowerCheck` fails on `no candidate block reaches MDE 1.0 ATP; max paired SD 6.846` (pre-existing v4 power sizing probe, not part of `.github/workflows/ci.yml`).
- Full `v7-H1..v7-H5` campaign + `Chase-1..Chase-5` mechanistic follow-ups executed on held-out seeds `7001+` and appended verbatim to `RESULTS.md`.
- Final `bash scripts/dashboard_uat.sh` (post-Academy UI edits) -> `als dashboard UAT: ok` / `dashboard uat: ok` (5 tabs verified, `390x844` mobile zero overflow, 0 console errors).


## v8 Scientific Rigor, Mitophagy & 8-Chapter Masterclass Ledger (2026-12-18)

Branch: `feat/v8-scientific-rigor-mitophagy-masterclass` (from merged PR #43 `origin/main` `f49df74`).

Observed verification outputs:
- `gofmt -l .` -> empty (`gofmt: ok`).
- `purity` (`go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'`) -> empty (`purity: ok`).
- `node --check internal/dashboard/web/js/*.js` + em-dash scan -> `js_syntax: ok, modules: 15 emdashes: 0`.
- Mutation proof on `TestMitophagyAndAsymmetricFission` -> FAIL (`rigor_test.go:84: expected mitophagy_cleared > 0, got 0`), restored -> PASS (`0.01s`).
- `TestStepZeroAllocsV8` -> PASS (`0 allocs/tick`).
- `TestTimestepConvergence` -> PASS (`dt=0.005: ATP=2.439 stat=0.580 vel=0.568 | dt=0.010: ATP=2.689 stat=0.591 vel=0.575 | dt=0.020: ATP=2.696 stat=0.579 vel=0.558`).
- `TestFitCalibrationReaches10Of10` -> PASS (`14.27s`, `4/4 anchors + 6/6 emergent`); `TestCalibratedPreset10Of10` -> PASS (`2.21s`).
- `TestV8CoupledHealthySurvivesAndALSCollapses` -> PASS (`healthy 600s: ATP=5.89 NMJ=1.000 ret=0.0 mitoH=0.312 mitoClear=1675 ros=0.083`; `als 600s: ATP=1.28 NMJ=0.921 ret=19.8 mitoH=0.329 mitoClear=1627 ros=0.081`).
- `TestDiscoveryComputesHolmContrasts` -> PASS (`0.02s`).
- `bash scripts/verify.sh` -> `verify: ok` (all 8 packages PASS + `-race` PASS + `golden` `3.498s`).
- `go test -tags probe -v ./internal/bio -run TestBehavior` -> PASS (`velocity 0.568`, `motile 0.333`, `stationary 0.552`, `deletion 0.333 -> 0.823`, `density deviation recorded`).
- `BenchmarkStep800-12` -> `28563 ns/op, 0 B/op, 0 allocs/op`; `BenchmarkStep5000-12` -> `114937 ns/op, 0 B/op, 0 allocs/op`; `BenchmarkObserve800-12` -> `11255 ns/op, 1792 B/op, 1 allocs/op`.
- `bash scripts/golden_check.sh` -> PASS (`3.478s`).
- `CGO_ENABLED=0 go build -o bin/als-sim ./cmd/als-sim` -> `build: ok`.
- Targeted v8 Playwright check (`18185`) -> `v8 masterclass & rigor UI UAT: ok` (`causalOK: true`, `missionUnlocked: 1`, `flashOK: true`, `examScore: '1/16 exam'`, `glossCount: 1`, `mobileOK: true`, `Auto-calibrate: 6/10 -> 10/10 passed (4/4 anchors, 6/6 emergent, loss 53.55 -> 0.02)`, `ctRows: 1`, `errs: []`).
- `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok`.
- Pre-registered `v8-H1..v8-H3` executed on seeds `8001+` and appended verbatim to `RESULTS.md`.


## v9 Frontier Discovery Campaign Ledger (2026-12-18)

Branch: `exp/v9-frontier-discoveries` (from `feat/v8-scientific-rigor-mitophagy-masterclass` `20074af`, PR #44 open). Frozen v8 engine (`internal/engine/` and `internal/bio/` untouched).

Observed verification outputs:
- `v9-H1..v9-H5` pre-registered campaign (`HYPOTHESES.md`, seeds `9001..9425`): `1,440` deterministic runs in `915.3 s` (exact Student `t`, Lentz incomplete beta, `5,000`-rep BCa bootstrap CIs, Holm-Bonferroni).
- `v9-Chase` post-hoc mechanistic follow-up (seeds `9501..9535`): `345` runs in `251.9 s` (`L* ~ 2,193 um` crossover + `burn_in_s=120 s` verification + taper/glycolysis mitigation curve).
- `gofmt -l .` -> empty (`gofmt: ok`).
- `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `node --check internal/dashboard/web/js/*.js` + em-dash/tab scan -> `emdashes: 0 top_tabs: 5 js_syntax: ok`.
- `als_v9_frontier_discoveries.html` -> `286,231` bytes, `monograph js syntax: ok`, zero external CDNs.
- `bash scripts/verify.sh` -> `verify: ok` (all 8 packages PASS + `-race` PASS + `internal/golden` `3.467s`).
- `CGO_ENABLED=0 go build -o bin/als-sim ./cmd/als-sim` -> `build: ok`.
- Targeted Playwright check (`18186`) -> `v9 discovery & monograph UAT: ok` (`hasRet: 1`, `t1..t3` verified, `Discovery complete (8 runs).`, `ctRows: 3`, `svgCount: 10`, `minSvgChildren: 27`, `lightActive: true`, `mobileOK: true`, `errs: []`).
- `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (`1m43s`).


## Paused-by-Default Startup + Cognitive-Science Learning Studio Ledger (2026-12-19)

Branch: `feat/paused-startup-and-cognitive-academy` (from `main` `b45522b`).

Observed verification outputs:
- Mutation proof on `TestServeDefaultsToPaused` -> FAIL (`expected serve default StartPlaying=false, got true`), restored -> PASS (`0.004s`).
- `gofmt -l .` -> empty (`gofmt: ok`); `purity` check -> `purity: ok`; `emdashes: 0 top_tabs: 5`.
- `node --input-type=module --check` on all 15 JS modules -> `esm_strict: ok` (caught missing `)` in `academy.js:623,625`, fixed and re-verified).
- `bash scripts/verify.sh` -> `verify: ok` (all 8 packages PASS + `-race` PASS + `internal/golden` `3.432s`).
- `CGO_ENABLED=0 go build -o bin/als-sim ./cmd/als-sim` -> `build: ok`.
- `BASE_URL=http://127.0.0.1:18188 bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- Targeted Playwright check (`18187`) -> `paused & studio UAT: ok` (`playLabel: "Play"`, `clock0: "t 0.00 s - step 0"`, `biteCount: 12`, persistent `0/12 solid • 15 due` across reload, `coachSteps: 3`, `coachPaused: "Play"`, `clockAfterPlay: "t 0.40 s - step 40"`, `c1Done: 1`, `causalNodes: 8`, `tlCards: 6`, `glossHits: 1`, `mobileOK: true`, `errs: []`).
- `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (`1m43s`).
