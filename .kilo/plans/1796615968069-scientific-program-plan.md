# Program Plan: Validation, Performance, Persistence, and New Biology

**User requirement (verbatim):** "lets continue with next phase of plan" and scope answer "all the above".

**Status:** The interactive demo plan is merged. M0-M8 and the presenter demo are complete. This
program sequences the four requested areas. Phase 9 is the active implementation slice. Phases 10
to 12 are sequenced with acceptance criteria; each gets its own implementation-ready plan at its
start. Do not attempt all four in one milestone.

**Tier:** T3 for the uncertainty and phase-boundary design; T2 for implementation. Escalation
trigger: a statistical method that needs a second design pass, or a 5x5x10 sweep that exceeds the
wall-time budget.

**Branch:** Start from updated `main` after the merged PR, then create
`feat/validation-uncertainty`. `main` stays merge-only. Open a Draft PR.

## Why this order

1. **Validation and uncertainty first.** The 5-seed comparison still moves from 0.817 to 2.434 ATP
   across seeds. The instrument is not defensible until the dashboard shows uncertainty, survival
   probability, and a calibration record. This is the scientific foundation.
2. **Performance second.** Validation raises the workload to 5x5x10 and larger. Profile and remove
   hot-path allocations after the validation workload exists, so the optimization targets real use.
3. **Persistence third.** Store experiments and results only after the statistics and the workload
   shape are stable. Do not persist a format that is about to change.
4. **New biology fourth.** Add mechanisms on top of a trusted, fast, durable core, not before it.

## Phase 9: Validation and uncertainty

### Goal

Turn the phase map and comparison from single means into an uncertainty-aware instrument:
per-cell confidence intervals, survival probability with intervals, a paired effect analysis, a
calibration table, and a reproducible validation record. No new biology and no behavior change to
the simulation itself.

### Decisions

1. Keep common random numbers. Replicate `r` uses the same seed for every grid cell, as today.
   This makes paired comparisons across cells valid.
2. Report the mean, sample standard deviation, standard error, and a 95% confidence interval using
   Student's t for `n < 30` and 1.96 for `n >= 30`.
3. Report survival as a fraction of runs where `distal_atp >= threshold` and
   `nmj_health >= 0.5`, with a Wilson 95% score interval. The threshold is the current
   `nmj_survival_threshold` (default 1.50).
4. Keep the table verdict rule for compatibility: `Survives` when the mean distal ATP is at or
   above the threshold and the mean NMJ health is at or above 0.50. Show survival fraction
   separately. Do not collapse the two into one verdict.
5. Phase boundary: for each SNPH level, linearly interpolate the STMN2 value where the survival
   fraction crosses 0.50 between adjacent cells. Label it `interpolated, grid-limited`. If a row
   never crosses, report `not crossed in grid`; never fabricate a crossing.
6. Validation defaults: 10 replicates, cap 20. The demo keeps 5. The validation comparison uses
   10 seeds per scenario.
7. No duplicate statistics in JavaScript. The Go layer computes all summaries; the browser renders
   them. A client-side report download uses the server summaries and calibration entries, not a
   second implementation of the formulas.

### Deliverables

#### D9.1 Statistical core

Done when known samples produce known mean, SD, SE, t-based 95% CI, Wilson interval, boundary, and
paired differences, with tests.

- New `internal/sim/uncertainty.go`:
  - `type CellStats` with `N`, mean and sample SD for each metric, `DistalATPSE`,
    `DistalATPCI95Low/High`, `SurvivalCount`, `SurvivalFraction`,
    `SurvivalCI95Low/High`.
  - `func Summarize(runs []SweepRun, threshold, nmjThreshold float64) CellStats`.
  - `func PairedDiff(a, b []SweepRun) (mean, ciLow, ciHigh float64, n int)` keyed by replicate and
    seed.
  - `func PhaseBoundary(cells []SweepCell, snphSteps, stmn2Steps int) []BoundaryPoint`.
  - `tCritical95(df int)`: table for 1 to 30, 1.96 above 30.
  - Wilson score interval with `z = 1.96`.
- New `internal/sim/uncertainty_test.go`: known sample, n=1, all-survive, none-survive, boundary
  crossing, no crossing, paired improvement, paired no-effect, deterministic output.
- Mutation proof: break the survival count and the Wilson denominator; each test must fail.

#### D9.2 Sweep result with uncertainty

Done when a sweep result carries per-cell `n`, SD, CI, survival counts and fractions, the boundary
list, the thresholds used, and raw per-run rows for export.

- `internal/sim/sweep.go`:
  - `SweepConfig.Replicates` cap raised from 5 to 20; default remains 1, validation uses 10.
  - Add `Threshold` and `NMJHealthThreshold` to the config, normalized to 1.50 and 0.50, and set
    the module's `nmj_survival_threshold` from `Threshold` so the model and the stats agree.
  - `SweepCell` keeps the existing mean fields and adds `Stats CellStats`.
  - `SweepResult` adds `Boundary []BoundaryPoint`, `Threshold`, `NMJHealthThreshold`, and
    `Runs []SweepRun` with `json:"-"` so the per-run rows never inflate status responses.
  - `SweepRun` stores `cell`, `rep`, `seed`, `stmn2`, `snph`, and the five raw metrics.
  - `RunSweepContext(ctx, cfg, progress)` checks cancellation between runs. Keep `RunSweep` as a
    background-context wrapper for existing callers.
- `internal/sim/sim_test.go` and `internal/sim/sweep_test.go`:
  - raw runs count equals `cells * replicates`.
  - each cell's `Stats.N` equals the replicate count.
  - replicate seeds are identical across cells.
  - determinism: same config, same result and same boundary.
  - cancel returns promptly and leaves no partial result exposed as done.

#### D9.3 Sweep dashboard and exports

Done when the phase map has a mean/survival mode, cell values show the right statistic, the data
table exposes CI and survival, the sweep can be cancelled, and both CSVs are real.

- `internal/dashboard/sweep.go`:
  - job cancellation with a context; `Status` values include `cancelled`.
  - `WriteCSV` gains summary columns: `n`, `distal_atp_sd`, `distal_atp_ci95_low`,
    `distal_atp_ci95_high`, `survival_count`, `survival_fraction`, `survival_ci95_low`,
    `survival_ci95_high`.
  - `WriteRunsCSV` writes one row per run: `cell,rep,seed,stmn2,snph,distal_atp,track_integrity,
    jam_density,nmj_health,dying_back`.
- `internal/dashboard/api.go` and `server.go`:
  - `POST /api/sweep/{id}/cancel`.
  - `GET /api/sweep/{id}/runs.csv`.
  - `GET /api/calibration` returns the static calibration entries.
  - Log `sweep_cancel`, `sweep_runs_export`, and `calibration_read`.
- `internal/dashboard/web/index.html`, `app.js`, `styles.css`:
  - Mode toggle: `Mean ATP` and `Survival probability` (0 to 1, 0.5 midpoint).
  - Mean mode labels `mean` and `95% CI`; survival mode labels `k/n` and the survival percentage.
  - Legend changes with the mode and names the threshold.
  - Data table columns: STMN2, SNPH, n, mean ATP, 95% CI, survival fraction, 95% CI, verdict.
  - Boundary table under the heatmap: SNPH, interpolated STMN2 boundary, status.
  - Cancel button while a sweep runs; disable the start button.
  - CSV links for summary and per-run rows.
  - Empty, loading, cancelled, and error states for every new view.

#### D9.4 Comparison uncertainty and paired effects

Done when the demo comparison shows n, mean, 95% CI, survival fraction, and paired effects, all
computed in Go.

- `internal/dashboard/demo.go`:
  - `DemoResult` stays one row per run.
  - Add `Summaries []DemoSummary` to `DemoStatus`, grouped by preset with `N`, mean, CI, and
    survival fraction.
  - Raise `demoMaxSteps` to 40 so a 4-scenario by 10-seed validation comparison fits.
  - Add `Paired []PairedEffect` for Release minus ALS-like, Dual minus ALS-like, and Healthy minus
    ALS-like, keyed by seed. Each entry has mean difference, 95% CI, and the fraction of seeds with
    a positive effect.
- `internal/dashboard/web/app.js`:
  - Comparison table columns add `n`, `95% CI`, and `survival`.
  - The takeaway uses the summaries and says when a CI crosses the threshold. It never calls a
    mean decisive when the interval straddles 1.50.
  - Comparison CSV adds `n`, CI, and survival columns.
  - A paired-effects table appears under the comparison when at least two scenarios have the same
    seeds.

#### D9.5 Validation tab

Done when a fourth tab shows the calibration table, reproducibility summary, phase boundary, paired
effects, and a report download, all from real data and explicit empty states.

- New tab `Validation` with two panels:
  1. **Calibration**: every parameter key, current value, reference-informed target or range,
     source note, and status `in range`, `outside range`, or `unverified`. The reference table is
     static metadata, not a measured claim. Current values come from `/api/params`.
  2. **Reproducibility**: the latest comparison and sweep summaries, the phase boundary, and the
     paired effects. Empty state: `No validation data yet. Run a comparison or a sweep.`
- `internal/bio/calibration.go`:
  - `CalibrationEntry` keyed by `ParamSpec` key, with label, unit, target or range, source note,
    and a `validated` flag that is normally false.
  - Test that every entry key exists in `ParamSpecs` and every entry has a source note.
- `internal/dashboard/api.go`: `GET /api/calibration` plus a test.
- Report download: a Markdown file generated from the current calibration values, the last
  comparison summaries, the last sweep boundary, and the paired effects. It states the model
  caveat and the seed count. No fabricated numbers.
- `VALIDATION.md` at repo root: the method, the observed 10-seed comparison, the observed 5x5x10
  sweep, the boundary table, the paired effects, the wall time, and the limitations. Update it
  only with observed output.

#### D9.6 Tests and UAT

- Go tests: uncertainty, sweep stats, cancellation, per-run CSV, calibration entries, demo
  summaries, paired effects, validation API, logging.
- Mutation checks: survival count, CI bounds, boundary interpolation, paired sign.
- UAT:
  - Existing guided demo and 5-seed comparison still pass.
  - Sweep runs with statistics; survival mode renders; data table shows n, CI, survival; boundary
    rows appear; summary and per-run CSV links work.
  - Cancel a deliberately long sweep and confirm the state becomes `cancelled`.
  - Validation tab shows the calibration table and the populated reproducibility summary after the
    sweep; empty state is visible before any run.
  - Report download produces a Markdown file.
  - 390 px width has no horizontal overflow; no console errors.
- Measure and record a 5x5x10 sweep wall time and memory. If it exceeds 60 s on the dev machine,
  record the result and start Phase 10 before a deeper grid.

### Target Files

| Path | Change |
|---|---|
| `internal/sim/uncertainty.go` | New stats, Wilson interval, t critical table, boundary, paired differences. |
| `internal/sim/uncertainty_test.go` | New known-value and mutation-proof tests. |
| `internal/sim/sweep.go` | Replicates cap, thresholds, stats, raw runs, context cancel. |
| `internal/sim/sim_test.go`, `sweep_test.go` | Stats, seeds, determinism, cancel tests. |
| `internal/bio/calibration.go` | Static calibration metadata keyed by parameter. |
| `internal/dashboard/demo.go` | Summaries, paired effects, 40-step cap. |
| `internal/dashboard/demo_test.go` | Summary and paired-effect tests. |
| `internal/dashboard/sweep.go` | Cancel, stats CSV, per-run CSV. |
| `internal/dashboard/api.go`, `server.go` | Cancel, runs CSV, calibration routes and logs. |
| `internal/dashboard/web/index.html` | Mode toggle, uncertainty columns, boundary table, Validation tab. |
| `internal/dashboard/web/app.js` | Mode rendering, stats display, paired effects, report download. |
| `internal/dashboard/web/styles.css` | Validation tab, mode toggle, new tables, mobile states. |
| `README.md`, `VALIDATION.md` | Validation method, observed results, limitations. |
| `scripts/dashboard_uat.cjs`, `dashboard_smoke.sh` | New sweep stats, cancel, validation tab, CSV checks. |
| `.kilo/work/*.md` | Append-only progress, decisions, issues, and observed output. |

### API additions

- `POST /api/sweep` accepts `replicates` up to 20 and records `threshold` and
  `nmj_health_threshold` in the result.
- `GET /api/sweep/{id}` returns cells with `stats`, `boundary`, and thresholds. Raw runs are not in
  this response.
- `POST /api/sweep/{id}/cancel` returns `202` while running and `409` when finished.
- `GET /api/sweep/{id}/export.csv` returns the summary CSV.
- `GET /api/sweep/{id}/runs.csv` returns one row per run.
- `GET /api/calibration` returns the static calibration entries.
- `POST /api/demo` accepts up to 40 steps. `GET /api/demo/{id}` includes `summaries` and `paired`.

### Data flow

1. `POST /api/sweep` validates the config, fills the current threshold from the live params, and
   starts `RunSweepContext`.
2. Each worker runs one cell-replicate pair and stores a `SweepRun`. Replicate seeds are shared
   across cells.
3. After all runs, `Summarize` builds each `SweepCell.Stats`; `PhaseBoundary` builds the crossing
   table; the result is stored in the job.
4. The job snapshot returns summary stats only. The per-run CSV reads the raw runs.
5. The demo job groups its per-run results by preset, computes `DemoSummary` and `PairedEffect`,
   and returns them in the status.
6. The Validation tab reads `/api/params`, `/api/calibration`, the latest sweep snapshot, and the
   latest demo summaries. It never recomputes a CI in JavaScript.

### Failure modes

- `n = 1`: no CI. Display the single value and `n=1`; do not show a zero-width interval.
- All runs survive or none survive: Wilson bounds clamp to 0 or 1; label the small-sample
  limitation.
- No boundary crossing: show `not crossed in grid`; do not interpolate outside the sampled range.
- Coarse grid: boundary is labelled `interpolated, grid-limited`.
- Sweep cancel: partial runs are discarded; status `cancelled`; no CSV claims.
- Long validation run: cancel is available; wall time is recorded; if over budget, Phase 10 is
  prioritized.
- Missing calibration key: the API test fails; the UI shows an error state, not an empty claim.
- JSON size: raw runs are excluded from status responses; per-run data is CSV only.

## Phase 10: Performance and scale (outline)

Goal: use the Phase 9 workload as the benchmark and make larger validation practical.

- Add `go test -bench` benchmarks and `-benchmem` for `bio.Step`, ATP diffusion, track update,
  cargo step, `RunSweep`, and SSE serialization.
- Remove hot-path allocations: reuse ATP scratch buffers, preallocate cargo capacity, avoid
  per-tick slices.
- Record CPU and allocation profiles; keep a written baseline.
- Raise practical limits only with evidence: 9x9 grids, 20 replicates, larger mitochondria counts,
  longer axons.
- Dashboard: progress/ETA and cancel are already required in Phase 9; add a memory and wall-time
  line if useful.
- Acceptance: a documented benchmark improvement, no determinism or race regression, and a
  9x9x10 sweep under a recorded wall-time budget.
- Detailed plan at phase start.

## Phase 11: Experiment library and persistence (outline)

Goal: keep experiments, presets, sweeps, and validation reports across restarts.

- Dependency-free local store. Prefer append-only JSONL plus atomic file replacement over a
  database dependency, consistent with the pure-Go and no-external-runtime rules.
- Store config, seed, thresholds, summary stats, raw runs, and a content hash. Never store a
  result without its config and seed.
- API: list, load, delete, export. Dashboard: a `Runs` view, reload a run, compare two runs.
- Deterministic replay from a stored config and seed.
- Tests: atomic writes, missing and corrupt files, migration of the Phase 9 result shape.
- Acceptance: restart preserves runs, no fabricated data, and the existing demo and validation
  tabs read stored runs.
- Detailed plan at phase start.

## Phase 12: New biology module (outline)

Goal: expand the model after the core is trusted, fast, and durable.

- Choose one mechanism with a clear hypothesis and reference ranges. Candidates: calcium or ROS
  stress, explicit motor kinetics, or mitochondrial fission and fusion. Do not add all three.
- Add parameters, observables, dashboard controls and views, math tests, and calibration notes.
- Use the `SimModule` boundary; do not fork the runner.
- Update `.kilo/BIO_CONTEXT.md` and `VALIDATION.md` with the new mechanism and its limits.
- Acceptance: math and invariant tests, dashboard parity, validation with uncertainty, no clinical
  claims.
- Mechanism choice is an open decision for Phase 12.

## Cross-phase invariants

- `internal/engine` and `internal/bio` never import `net/http` or `internal/dashboard`.
- SoA storage only; no per-entity heap pointers; no map iteration in `Step`.
- One seeded ChaCha8 RNG owned by the runner; fixed `dt`.
- The Go layer is the only source of statistics; the browser only renders server numbers.
- Every new statistic, control, or view is in the dashboard in the same milestone.
- No fabricated data, no clinical claims, no unlabelled units.
- Append-only work docs; one active plan per worktree.

## Definition of Done for Phase 9

- [ ] `gofmt -l .` is empty.
- [ ] `go vet ./...` passes.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] `CGO_ENABLED=0 go build ./...` passes.
- [ ] `bash scripts/verify.sh` prints `verify: ok`.
- [ ] `bash scripts/dashboard_smoke.sh` prints `dashboard smoke: ok`.
- [ ] `bash scripts/dashboard_uat.sh` prints `dashboard uat: ok`.
- [ ] Sweep results carry n, SD, 95% CI, survival fraction, Wilson CI, and boundary.
- [ ] Phase map has mean and survival modes with correct labels and legend.
- [ ] Comparison table and CSV carry CI and survival.
- [ ] Validation tab shows calibration, reproducibility, boundary, and paired effects, with empty
      states.
- [ ] Sweep cancel and per-run CSV work.
- [ ] A 5x5x10 sweep result and its wall time are recorded in `VALIDATION.md` and `PROGRESS.md`.
- [ ] No console errors; 390 px layout has no horizontal overflow.
- [ ] Projector/desktop screenshots are recorded in `output/uat/`.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Stats core | `go test ./internal/sim -run TestUncertainty` | known mean, SD, CI, Wilson | TODO |
| Sweep stats | `go test ./internal/sim -run TestSweepStats` | n, CI, survival, boundary | TODO |
| Sweep cancel | `go test ./internal/dashboard -run TestSweepCancel` | cancelled, no done result | TODO |
| Runs CSV | `go test ./internal/dashboard -run TestSweepRunsCSV` | rows = cells x reps | TODO |
| Calibration API | `go test ./internal/dashboard -run TestCalibrationAPI` | every key has a source | TODO |
| Demo summaries | `go test ./internal/dashboard -run TestDemoSummaries` | n, CI, paired effects | TODO |
| 5x5x10 sweep | manual `POST /api/sweep` with 10 replicates | completes; wall time recorded | TODO |
| Browser UAT | `bash scripts/dashboard_uat.sh` | modes, CI, validation tab, CSV, no errors | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| Mutation: survival | break survival count; `go test` | test must fail | TODO |
| Mutation: boundary | break interpolation; `go test` | test must fail | TODO |

Manual check:

1. Start `go run ./cmd/als-sim -log-level warn`.
2. Run a 5x5 sweep with 10 replicates; watch progress and cancel a second run.
3. Toggle Mean ATP and Survival probability; confirm labels, legend, and boundary.
4. Download summary and per-run CSV; confirm row counts.
5. Run a 10-seed comparison; confirm CI and paired effects.
6. Open Validation; confirm calibration, reproducibility, boundary, paired effects, and report
   download.
7. Repeat at 1280x720 and 390 px wide; confirm no overflow and no console errors.

## Out of scope for Phase 9

- New biology or new observables.
- Persistence across restarts.
- Deployment, auth, remote access.
- Bayesian inference, Sobol sensitivity, or formal external validation against patient data.
- Changing the 120 s calibration window or the parameter ranges.
- A full visual redesign.

## Open questions with recommended defaults

1. Validation replicates: default 10, cap 20. Recommended: yes.
2. Verdict: mean rule for the table verdict, survival fraction shown separately. Recommended: yes.
3. Boundary: linear interpolation of survival fraction 0.5, labelled grid-limited. Recommended:
   yes.
4. Validation comparison: 10 seeds per scenario, raise demo max steps to 40. Recommended: yes.
5. Program order: Validation, Performance, Persistence, New Biology. Recommended: yes.
6. New biology mechanism: defer to Phase 12 and choose with the user then. Recommended: yes.

## Ordered tasks for Phase 9

1. Sync `main` and create `feat/validation-uncertainty`.
2. Implement `internal/sim/uncertainty.go` and its tests; run the mutation checks.
3. Extend the sweep config, raw runs, stats, boundary, and context cancellation; update tests.
4. Add sweep cancel, summary CSV, per-run CSV, and logging; add handler tests.
5. Add calibration metadata and `/api/calibration`; test every key and source note.
6. Add demo summaries and paired effects; raise the demo step cap; update tests.
7. Add the phase-map mode toggle, CI and survival columns, boundary table, and cancel UI.
8. Add the Validation tab, report download, and empty states.
9. Record a 5x5x10 sweep and a 10-seed comparison in `VALIDATION.md` and the work docs.
10. Extend smoke and UAT; run the full gate; open the Draft PR.
