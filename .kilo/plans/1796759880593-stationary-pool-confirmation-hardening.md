# Phase 25-27: Stationary Pool, Fresh Confirmation, and Hardening

## Status

- Program plan. Three sequential phases, each on its own branch and Draft PR.
- Baseline: `main` after PR #27 (`8363a6d`).
- Tier: T3 for the docking mechanism and pre-registration design; T2 for implementation and dashboard parity; T1 for docs and mechanical edits.
- Predecessor evidence: Phase 24 behavioral suite, full-Sobol mechanism ranking, and confirmation v3.

## Why this program

Phase 24 surfaced a recorded deviation: the corrected model reproduces motile velocity but not the
stationary pool. Motile fraction is 99.2% vs published 38 +/- 16%, and the stationary pool is 0.1%
vs about 62% (Kang et al. 2008 Cell 132:762-773). See `CALIBRATION.md` "Behavioral gaps".

The cause is architectural, not a calibration miss. Anchored cargo are created only at
initialization (`internal/bio/module.go:95`), at the NMJ terminus (`internal/bio/step.go:253`), and
by activity docking inside the last 15 um (`internal/bio/step.go:141`). `CargoIdle` and
`CargoJammed` are never entered. There is no mid-axon SNPH docking, so SNPH cannot act as a
persistent roadblock along the shaft.

That gap matters for the selected goal. `snph_anchor` is the dominant term in the full Sobol
screen, while activity and stress are within noise, and H1 has flipped between confirmation blocks.
The model is testing the SNPH brake without modeling the parked pool that makes it a brake.

The program closes the gap with the most identifiable mechanism, re-tests the goal once on a frozen
model, then hardens and packages the result.

## Scientific decisions (fixed)

1. **Mechanism: SNPH-scaled two-state docking (formulation 1).**
   - Motile cargo in either direction dock with hazard `snph_dock_rate * snph_anchor * dt` when
     `0 < x < L - demand_zone_um`.
   - Anchored cargo release with the existing
     `snph_release * (1 - 0.5*snph_anchor) * dt`.
   - The equilibrium stationary fraction is approximately `d / (d + r)`. With default anchor 0.62
     and release 0.15, `r = 0.1035 1/s`. `snph_dock_rate = 0.27 1/s` gives `d = 0.1674` and an
     equilibrium near 0.62. This is the starting value; the probe sets the recorded default.
   - "Most scientific" here means identifiable and falsifiable, not most parameters. The measured
     unit is a population fraction, not a per-organelle rate. A two-state model with population
     rates is identifiable from Kang 2008. Per-cargo heterogeneity is not identifiable without
     single-organelle tracking distributions.
   - Rejected: forcing the pool to equal `snph_anchor` (formulation 3). It fits the observable by
     construction and decouples `snph_release`.
   - Deferred: per-cargo SNPH heterogeneity (formulation 2). It adds a second calibration dimension
     and cannot be constrained by the available population fractions. It stays a later refinement.

2. **Perturbation gate, not only a baseline fit.** With `snph_anchor = 0.05` and the default
   `snph_release = 0.15`, the motile fraction must rise into the published snph-deletion band of
   76 +/- 20% (56-96%) and be strictly above the default motile fraction. This tests the
   mechanism's response, not only the 62% point.

3. **Docking domain.** Axon shaft only: `0 < x < L - demand_zone_um`. The distal demand zone keeps
   its existing activity docking, so the two mechanisms are not double-counted. Both motile
   directions dock. Docking is uniform along the shaft. A probe records the proximal, mid, and
   distal anchored distribution, but no spatial gradient is added in this program.

4. **Anchored cargo do not move.** Fusion may merge an anchored cargo with another cargo, but the
   merged position stays at the anchored position and the merged state stays anchored. Fission of
   an anchored cargo keeps the parent in place and spawns the child at the same position. This
   prevents the stationary pool from leaking through fission and fusion.

5. **Observable.** Add `stationary_fraction` = anchored cargo / total cargo to telemetry, metrics,
   samples, cell stats, demo results, CSVs, saved runs, and the dashboard. `jam_density` remains the
   bin-occupancy readout; the two are different quantities and both stay.

6. **One calibration knob.** Only `snph_dock_rate` is tuned, and only from the pre-declared
   behavioral target. Do not tune `stmn2`, `snph_anchor`, or energy parameters to force a scenario
   ordering.

## Phase 25 (A): Mid-axon docking, behavioral gate, calibration gate

Branch: `feat/phase25-stationary-pool`. One Draft PR. This is the only phase that changes the
model, the golden fingerprints, and the run-store schema.

### Deliverables

1. **Parameter.** Add live `snph_dock_rate` (`1/s`, default 0.27, range 0-2, step 0.01,
   `model_proxy`) to `BioParams`, `ParamSpecs`, `SetParams`, the calibration registry, the
   evidence-class map, and the BIO_CONTEXT calibration table. Done when the calibration and
   evidence-lint tests pass.
2. **Mechanism.** Implement docking and release in `Step` with the rules above. No new per-entity
   pointers, no map iteration in `Step`, and no allocation in the hot path. Done when the docking
   unit tests and `TestStepAllocatesNothing` pass.
3. **Non-displacement.** Apply the anchored-cargo rule in `stepFissionFusion`. Done when a test
   proves that fusion and fission do not change an anchored cargo's position or anchored state.
4. **Observable.** Compute `stationary_fraction` in `ObserveState`, add it to `Telemetry` and
   `Metrics`, and carry it through `Sample`, `CellStats`, `SweepCell`, `SweepRun`, `DemoResult`,
   EDA metrics, both sweep CSVs, the comparison CSV, and the run-store CSV.
5. **Run store.** Bump `RunSchemaVersion` to 2. Old v1 records load with `stationary_fraction` as
   absent or `n/a`, never as a fabricated zero. Add a migration test.
6. **Dashboard parity.** Add a Live stat card, Config control (from `ParamSpecs`), sweep and
   comparison columns, Runs detail and CSV, Validation and Explore columns, the smoke check, and
   UAT coverage. Missing values from old runs render `n/a`.
7. **Probe gates.**
   - `TestStationaryPoolGate`: default stationary fraction in `[0.46, 0.78]`, motile in
     `[0.22, 0.54]`, mean motile velocity in `[0.1, 0.9]`.
   - `TestStationaryPoolDeletionGate`: `snph_anchor = 0.05`, default release, motile in
     `[0.56, 0.96]` and strictly above the default motile fraction.
   - `TestDockDomain`: no docking inside the distal demand zone; docking occurs in the shaft.
   - `TestDockDeterminism`: same config and seed produce the same state signature.
   - `TestAnchoredNotDisplaced`: anchored cargo stay in place through fission and fusion.
8. **Mutation proof.** Break the docking hazard (return without docking), watch the stationary-pool
   gate fail, restore, watch it pass. Record the failure text.
9. **Golden rebase.** Regenerate the golden file once with `GOLDEN_UPDATE=1 go test ./internal/golden
   -run TestGoldenUpdate`. Record the old and new signatures and the date in `METHODS.md`.
   `TestGoldenDetectsChange` must still pass.
10. **Calibration gate.** Add a probe-tagged `TestStationaryPoolCalibrationGate` in `internal/sim`.
    Run five scenarios (Healthy, ALS-like, Release the brake, STMN2 rescue with brake, Dual rescue)
    x 10 seeds x 120 s with common seeds. Acceptance:
    - Behavioral gates pass.
    - No NaN or Inf; every scenario is finite.
    - Healthy mean distal ATP is at least 1.5 on at least 7 of 10 seeds.
    - The gate does not require H1 or any particular scenario ordering.
    - If Healthy fails, stop and report. Do not retune energy parameters to force a pass.
11. **Docs and trackers.** Append the mechanism, the gate, and the observed numbers to
    `CALIBRATION.md`, `METHODS.md`, and the six `.kilo/work/*.md` trackers.

Done when: the five-scenario gate is recorded, the model is frozen, and every Phase 25 check is
green.

## Phase 26 (B): Pre-registration v4 and fresh confirmation

Branch: `feat/phase26-confirmation-v4`, off the merged Phase 25 `main`. One Draft PR. No model
changes. If a bug is found, stop and return to Phase 25.

### Deliverables

1. **Power check before pre-registration.** Use the Phase 25 gate's between-seed SDs (seeds 1-10)
   to compute the minimum detectable difference for candidate held-out sizes. Choose the smallest
   block size that brings the F1 MDE to 1.0 ATP or below, with a minimum of 10 seeds. Do not run an
   underpowered confirmation.
2. **Pre-registration commit.** Commit `HYPOTHESES.md` v4 alone, before any v4 run. Freeze:
   - Held-out seeds (start at 401-410, extended only by the power check), 120 s, common seeds,
     analysis-v2 rules.
   - H1': combination beats either single intervention. Family F1 includes dual-minus-ALS-like,
     dual-minus-release, dual-minus-STMN2-rescue-brake, release-minus-ALS-like, and
     STMN2-rescue-brake-minus-ALS-like. Support requires both dual-minus-single contrasts to be
     positive with adjusted intervals excluding zero.
   - H2': finite PCr rescues long axons, replicated on the new model at 1000, 2000, and 3000 um.
   - H5: mid-axon docking mechanism. H5a one-sided: docking on raises jam density versus docking
     off (`snph_dock_rate = 0`) under ALS-like. H5b two-sided: docking on changes distal ATP
     versus docking off.
   - H3' shuttle rate: exploratory, not part of the goal decision.
   - Zero-variance exclusion, Holm within family, MDE, bootstrap CI, decision log.
3. **Confirmation job.** Add the STMN2-rescue-with-brake arm and the docking-off ablation arm to
   `internal/dashboard/confirmation.go`, the CSV, the report, and the dashboard panel.
4. **Frozen-model proof.** Run `bash scripts/golden_check.sh` immediately before the v4 run. The
   run is invalid if the gate is not green.
5. **Run and record.** Run the v4 confirmation. Append the table to `RESULTS.md` and
   `VALIDATION.md`, keeping v1, v2, and v3 as separate historical blocks. Never pool blocks.
6. **Goal decision table.**
   - H1' supported: keep the combination goal.
   - H1' unresolved (inside the MDE or the adjusted interval crosses zero): adopt the strongest
     supported claim as the primary goal (H5 mechanism or H2' PCr) and rewrite the goal in
     `README.md` and `.kilo/BIO_CONTEXT.md`.
   - H1' falsified (a single intervention beats the combination with an adjusted interval
     excluding zero): record the falsification and rewrite the goal.
   - Do not re-test H1' on the same or additional seeds in this phase.
7. **Dashboard and docs.** The confirmation panel shows the new family, the ablation arm, the
   decision log, and the goal decision. UAT covers the panel.

Done when: v4 is pre-registered in its own commit, the run is recorded, the goal decision is
written, and all gates pass.

## Phase 27 (C): Hardening and release packaging

Branch: `feat/phase27-hardening`, off the merged Phase 26 `main`. One Draft PR. No model or claim
changes.

### Deliverables

1. **Performance.** Re-run `Step800`, `Observe800`, `RunCell120s`, `KymoFrameJSON`, and
   `TelemetryJSON` with docking enabled. Confirm `Step800` has zero allocations and record medians.
   Run a 9 x 9 x 10 sweep and confirm it stays under 60 s.
2. **Version and release.** Add `internal/version` with `Version`, `Commit`, and `Date` set by
   ldflags; add a `-version` flag to `cmd/als-sim`; stamp the commit in `make build`; use the same
   value in the API and UI. Document the release build command.
3. **CI.** Add `.github/workflows/ci.yml` running `gofmt -l .`, `go vet`, `go test`,
   `go test -race`, `go build`, `scripts/golden_check.sh`, and the probe behavioral suite on push
   and pull request, using `go-version-file: go.mod`. If the runner cannot install Go 1.25, mark CI
   un-runnable and say so; do not claim green.
4. **Dashboard debt.** Stationary-fraction card and columns in every state (empty, loading, error,
   old run `n/a`), keyboard focus, contrast, and mobile layout. Extend UAT.
5. **Docs.** Update `README.md` (mechanism, behavioral gate, v4 result, goal decision),
   `CALIBRATION.md` (gap closed, new parameter), `METHODS.md` (golden bump, power check, v4 rules),
   `RESULTS.md` (v4 table), `VALIDATION.md`, `.kilo/BIO_CONTEXT.md` (parameter, evidence class), and
   the work trackers. Append; never rewrite v1-v3.
6. **Program ledger.** Run `verify.sh`, smoke, UAT, golden, race, the probe suite, and CI. Record
   exact commands and output in the PR ledger.

Done when: all gates pass, the release build reports its version and commit, CI is green or
explicitly un-runnable, and the docs match the observed results.

## Target files

| Path | Change |
|---|---|
| `internal/bio/params.go` | `snph_dock_rate` key, field, spec, mapping |
| `internal/bio/step.go` | docking hazard and domain; anchored non-displacement |
| `internal/bio/calibration.go` | calibration entry and evidence class |
| `internal/bio/behavior_test.go` | stationary, motile, velocity, deletion perturbation gates |
| `internal/bio/bio_test.go` | dock domain, non-displacement, determinism |
| `internal/engine/types.go` | `Telemetry.StationaryFraction` |
| `internal/engine/telemetry.go` | compute and metric |
| `internal/sim/uncertainty.go` | `Sample`, `CellStats` |
| `internal/sim/sweep.go` | `SweepCell`, `SweepRun` |
| `internal/sim/calibration_gate_test.go` | new probe-tagged five-scenario gate |
| `internal/dashboard/demo.go` | `DemoResult` |
| `internal/dashboard/eda.go` | metric row |
| `internal/dashboard/sweep.go` | CSV headers and rows |
| `internal/dashboard/runstore.go` | schema v2, CSV/meta, migration |
| `internal/dashboard/confirmation.go` | v4 family, STMN2-rescue arm, docking-off arm, goal decision |
| `internal/dashboard/web/index.html` | stationary-fraction stat card |
| `internal/dashboard/web/app.js` | card, CSV, tables, `n/a` handling |
| `internal/golden/testdata/golden.json` | rebase once in Phase 25 |
| `scripts/dashboard_smoke.sh` | stationary-fraction check |
| `scripts/dashboard_uat.cjs`, `scripts/dashboard_uat.sh` | card, columns, states |
| `cmd/als-sim/main.go` | `-version` |
| `internal/version/version.go` | new version package |
| `.github/workflows/ci.yml` | new CI gate |
| `README.md`, `CALIBRATION.md`, `METHODS.md`, `RESULTS.md`, `VALIDATION.md`, `HYPOTHESES.md` | docs |
| `.kilo/BIO_CONTEXT.md`, `.kilo/work/*.md` | parameter, goal decision, ledger |

## Data flow

1. `bio.Step` evaluates the docking hazard for each motile cargo in the shaft and sets
   `Cargo.State = CargoAnchored` with no motor, zero velocity, and no timer.
2. The existing anchored branch releases cargo with the SNPH release hazard and routes damaged
   cargo retrograde.
3. `engine.ObserveState` counts `CargoAnchored` over the live population and emits
   `stationary_fraction` in telemetry and metrics.
4. SSE and `/api/state` feed the Live card. Sweeps aggregate the value into `CellStats` and CSVs.
   Saved runs carry it in schema v2. The confirmation job evaluates the v4 families.

## Failure modes and stop conditions

- **Healthy baseline collapses under docking.** Stop Phase 25 and report the incompatibility. Do
  not tune energy parameters to force a pass.
- **Behavioral gates miss the published bands after calibration.** Stop and revisit the mechanism
  form. Do not proceed to Phase 26 with a model that fails its own behavioral test.
- **Golden drift is unexplained.** Fix the cause. Do not rebase the golden file until the model is
  final.
- **V4 is underpowered.** Increase the held-out block by the pre-declared rule before running, or
  declare the test inconclusive. Never run an underpowered test and then re-run it.
- **H1' unresolved.** Apply the goal decision table. Do not re-test on the same or additional
  seeds in this phase.
- **CI cannot install Go 1.25.** Mark CI un-runnable and say so. Do not claim green.
- **Any model change in Phase 26 or 27.** Stop and return to Phase 25. The golden and the
  pre-registration are invalidated.

## Rollout and migration

- Three sequential branches and Draft PRs: `feat/phase25-stationary-pool`,
  `feat/phase26-confirmation-v4`, `feat/phase27-hardening`. Each branches from the merged previous
  phase.
- The golden file is rebased only in Phase 25, in a dedicated commit, with the old and new
  signatures recorded.
- `RunSchemaVersion` moves to 2 in Phase 25. Old v1 records load with `stationary_fraction = n/a`;
  no value is invented.
- v1, v2, and v3 confirmation blocks remain separate historical records. v4 is appended.
- Each Draft PR stays draft until its verification ledger holds observed output.

## Definition of Done

- [ ] `gofmt -l .` is empty.
- [ ] `go vet ./...` passes.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] `CGO_ENABLED=0 go build ./...` passes.
- [ ] `bash scripts/verify.sh` prints `verify: ok` (includes the golden gate).
- [ ] `bash scripts/dashboard_smoke.sh` prints `dashboard smoke: ok` with `stationary_fraction`.
- [ ] `bash scripts/dashboard_uat.sh` prints `dashboard uat: ok` with the new card and columns.
- [ ] The probe behavioral gates and the five-scenario calibration gate are recorded.
- [ ] The v4 pre-registration commit precedes the v4 run.
- [ ] The goal decision is recorded in `README.md` and `.kilo/BIO_CONTEXT.md`.
- [ ] CI is green or explicitly un-runnable.
- [ ] Every verification ledger row holds observed output.

## UAT

```bash
bash scripts/dashboard_uat.sh
```

States to check:

- Live tab: `Stationary fraction` card is present, shows a fraction in `[0, 1]`, and updates while
  playing.
- Config tab: `snph_dock_rate` control is present with its label, unit, and live apply.
- Sweep and comparison CSV: headers include `stationary_fraction` and rows carry values.
- Runs tab: a new run shows the value; an old v1 run shows `n/a`, not `0`.
- Mobile 390 x 844: the extra card does not overflow or clip.
- Keyboard: the new control is reachable by Tab with a visible focus ring.
- No browser console errors.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Docking unit tests | `go test ./internal/bio -run 'TestDock|TestAnchoredNotDisplaced' -count=1` | pass | TODO |
| Behavioral gates | `go test -tags probe ./internal/bio -run TestBehavior -count=1 -v` | velocity, stationary, deletion pass | TODO |
| Calibration gate | `go test -tags probe ./internal/sim -run TestStationaryPoolCalibrationGate -v` | five-scenario table, acceptance | TODO |
| Determinism and allocs | `go test ./internal/engine -run 'TestStepAllocatesNothing|TestDeterminism'` | pass | TODO |
| Golden rebase and mutation proof | `bash scripts/golden_check.sh` and `go test ./internal/golden -run TestGoldenDetectsChange` | ok, drift detected | TODO |
| Schema migration | `go test ./internal/dashboard -run TestRunStoreMigration` | v1 records load with `n/a` | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | TODO |
| Power check | pilot SDs to MDE for candidate n | F1 MDE at most 1.0 ATP | TODO |
| V4 pre-registration | `git log --oneline -1 -- HYPOTHESES.md` | v4 commit before the run | TODO |
| Frozen model before v4 | `bash scripts/golden_check.sh` | ok | TODO |
| V4 confirmation | confirmation job, 5 scenarios plus docking-off | table recorded | TODO |
| Goal decision | `grep -n 'Goal decision' README.md .kilo/BIO_CONTEXT.md` | present | TODO |
| Benchmarks | benchmark commands from README | medians recorded | TODO |
| Sweep scale | 9 x 9 x 10 sweep | under 60 s | TODO |
| Version | `make build && ./bin/als-sim -version` | version and commit | TODO |
| CI | GitHub Actions run | green or un-runnable | TODO |

## Out of scope

- Per-cargo SNPH heterogeneity (formulation 2) and forced stationary-fraction targeting
  (formulation 3).
- A spatial SNPH gradient or distal enrichment. The probe records the distribution only.
- New energy mechanisms, clinical claims, or patient data.
- Tuning any parameter to make H1 pass.
- Rewriting or pooling v1-v3 confirmation results.
- Cloud deployment, non-GitHub CI, GPU, WASM, or external service dependencies.
- Changing the external scientific references or importing their code.

## Open questions

None blocking. The `snph_dock_rate` default is an output of the Phase 25 behavioral calibration,
not an open design choice. If the Healthy baseline collapses under docking, the phase stops and the
mechanism form is revisited; that is a stop condition, not a silent retune.
