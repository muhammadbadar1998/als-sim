# Plan: ALS Axonal Transport & Energy-Starvation Simulator

**Source of record:** `/home/muadba/.local/share/kilo/plans/1796606886316-als-bootstrap-plan.md`
**Branch:** `feat/als-sim` after the initial bootstrap commit on `main`.
**Tier:** T3 for engine/bio/dashboard architecture and determinism; T2 for implementation; T1 for
docs and mechanical edits.

## Status

- [x] M0 harness bootstrap started.
- [ ] M1-M8 not started.

## Architecture

- Pure Go, no CGo, no external runtime dependencies.
- `internal/engine`: flat SoA state, ChaCha8 RNG, param specs, runner, telemetry, kymograph ring,
  snapshots.
- `internal/bio`: ALS module (tracks and `STMN2`, mitochondria, implicit kinesin/dynein motors,
  `SNPH` anchoring/release, soma recycling, per-bin ATP, NMJ demand and dying-back).
- `internal/sim`: module registry, presets, deterministic sweep runner.
- `internal/dashboard`: stdlib `net/http` server, SSE streams, REST API, work-doc parser, embedded
  zero-build-step UI.
- `cmd/als-sim`: single binary serving `http://127.0.0.1:8080` and driving the simulation.

## Dashboard Contract

1. **Live Simulation and Kymograph:** multi-lane axon viewport, kymograph, distal NMJ ATP, track
   integrity, jam density, playback/scrubber.
2. **Experiment Configurator and Sweep:** every parameter wired, JSON preset import/export,
   `STMN2 x SNPH` sweep, progress, heatmap, CSV export.
3. **Engineering and Agent Progress:** `/api/work` reads the six trackers from disk.

## Milestones

- [ ] **M0: Harness bootstrap.** `kilo.jsonc`, append-only plugin, `WORKFLOW.md`,
  `BIO_CONTEXT.md`, `antislop.md`, six work docs, `go.mod`, `AGENTS.md`, `README.md`,
  `Makefile`, scripts.
- [ ] **M1: Dashboard scaffold and `/api/work`.** HTTP server, embedded UI shell, health/version,
  work-doc parser with tests, Engineering tab.
- [ ] **M2: Engine core.** SoA state, ChaCha8 RNG, fixed clock, `SimModule` interface,
  swap-and-pop, params, telemetry, kymograph ring, snapshots, determinism tests.
- [ ] **M3: ALS biology v1.** Track catastrophe/repair with `STMN2`, mitochondrial health,
  kinesin/dynein regimes and pauses, `SNPH` anchoring/release, soma recycling, ATP diffusion,
  NMJ demand, survival and dying-back, observable tests.
- [ ] **M4: Live simulation and kymograph tab.** SSE `/api/stream`, `/api/state`, `/api/control`,
  axon viewport, kymograph, live charts, playback/scrubber, end-to-end smoke.
- [ ] **M5: Experiment configurator.** Parameter controls, JSON preset import/export, live and
  restart apply semantics, dashboard parity.
- [ ] **M6: Sweep runner.** `STMN2 x SNPH` grid, deterministic per-cell seeds, bounded concurrency,
  progress SSE, phase heatmap, CSV export, tests.
- [ ] **M7: Calibration and hypothesis experiments.** Reference-informed presets, conservation and
  invariant tests, sweep scenarios for the primary question, documented observations.
- [ ] **M8: Hardening.** Zero-allocation hot path audit, race tests, SSE backpressure, missing-file
  handling, full dashboard smoke, README, final tracker append.

## Definition of Done

- [ ] `gofmt -l .` is empty.
- [ ] `go vet ./...` passes.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] `go build ./...` passes.
- [ ] `bash scripts/verify.sh` prints `verify: ok`.
- [ ] `bash scripts/dashboard_smoke.sh` passes against a running server.
- [ ] `/api/work` returns all six trackers.
- [ ] Live SSE receives status, telemetry, and kymograph events.
- [ ] A sweep completes, the heatmap renders, and CSV export has rows.
- [ ] Browser console check is recorded or marked un-runnable.

## Out of Scope

- Full state rewind from arbitrary history (the scrubber replays recorded frames).
- Multi-neuron networks, 3D geometry, fluid dynamics, explicit motor particles, molecular
  reaction kinetics.
- Cloud, multiplayer, auth, database persistence, npm or CDN assets.
- Importing or executing the external scientific repositories.
- Cross-architecture bit-identical guarantees.
- Installers, WASM, and GPU rendering.

## Verification Ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| M0 bootstrap | `ls .kilo/work/*.md` | six files plus antislop | TODO |
| M1 work API | `curl -sf http://127.0.0.1:8080/api/work` | six docs parsed | TODO |
| M2 determinism | `go test ./internal/engine` | same seed, same signature | TODO |
| M3 biology | `go test ./internal/bio` | track, ATP, cargo invariants | TODO |
| M4 stream | `curl -N --max-time 3 http://127.0.0.1:8080/api/stream` | status, telemetry, kymo events | TODO |
| M5 params | `curl -X POST http://127.0.0.1:8080/api/params` | validated apply | TODO |
| M6 sweep | `curl http://127.0.0.1:8080/api/sweep/<id>/export.csv` | header plus rows | TODO |
| M7 calibration | `go test -race ./...` | green, no races | TODO |
| M8 hardening | `bash scripts/verify.sh` | `verify: ok` | TODO |

## Verified 2026-12-07

Observed output from the implementation slice:

- `gofmt -l .` -> empty.
- `go vet ./...` -> clean.
- `go test -count=1 ./...` -> all four internal packages ok.
- `go test -race ./...` -> all four internal packages ok.
- `CGO_ENABLED=0 go build ./...` -> ok.
- `bash scripts/verify.sh` -> `verify: ok`.
- `BASE_URL=http://127.0.0.1:18080 bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- `node --check internal/dashboard/web/app.js` -> ok.
- `GET /` -> 200 with CSP header and title `ALS Axon Lab`.
- `/static/app.js` and `/static/styles.css` -> 200 with correct content types.
- Browser console and click-through -> un-runnable: headless Chrome hung on the open SSE stream.

## Presets 2026-12-07

- [2026-12-07] [DONE] `GET /api/presets` returns five named scenarios; `POST /api/presets/{name}`
  applies defaults plus overrides.
- [2026-12-07] [DONE] `go test ./internal/sim ./internal/dashboard` covers preset validity,
  independence, application, and the unknown-name 404.
- [2026-12-07] [OPEN] Browser click-through remains un-runnable: headless Chrome hangs on the open
  SSE stream even with `--virtual-time-budget` and a bounded timeout.

## Logging and Calibration 2026-12-07

- [2026-12-07] [DONE] Structured logging contract added to the ALS, EconData Go, and simulations
  workflows.
- [2026-12-07] [DONE] `internal/logging` and dashboard event wiring added; `scripts/verify.sh` ok.
- [2026-12-07] [DONE] ATP calibration retuned for a viable baseline; `internal/bio/params.go` and
  `.kilo/BIO_CONTEXT.md` updated.
- [2026-12-07] [OBSERVED] 120 s, seed 1: baseline 1.74 distal ATP; STMN2 loss plus SNPH brake 0.82
  with NMJ health 0 and dying back 1.00; STMN2 loss plus SNPH release 1.92 with NMJ health 1.00
  and jam 0.
- [2026-12-07] [OPEN] Browser click-through un-runnable.

## Replicated Hypothesis Sweep 2026-12-07

- [2026-12-07] [DONE] Sweep replicates, common random numbers, coupled SNPH axis, and 800-mito
  default.
- [2026-12-07] [OBSERVED] 5x5, 5 replicates, 800 mitochondria, 120 s, seed 7: 17 of 25 cells above
  1.5, mean 2.05.
- [2026-12-07] [OBSERVED] Low STMN2 with a released brake: 1.62 to 2.30 distal ATP. Low STMN2 with
  a braked SNPH: about 1.29 to 1.31. High STMN2 rescues even with a braked SNPH.
- [2026-12-07] [OPEN] Browser click-through un-runnable.

## Browser UAT 2026-12-07

- [2026-12-07] [DONE] Playwright 1.65.1 UAT harness added and run; `dashboard uat: ok`.
- [2026-12-07] [OBSERVED] No browser console errors; live, preset, sweep, heatmap, CSV,
  engineering, and controls passed.
- [2026-12-07] [DONE] The earlier un-runnable browser gate is closed.

## Status Update 2026-12-07

- [DONE] M0-M6 implemented and verified.
- [DONE] M7 calibrated; the replicated 5x5 phase sweep is recorded.
- [DONE] M8 hardening and the Playwright browser gate completed.
- [OPEN] Demo/MVP polish for the 2026-12-08 presentation.

## Demo/MVP 2026-12-08

Goal: a 5-minute interactive demo for non-specialists, using only real engine data.

Deliverables:
- [ ] Demo panel on the Live tab with Healthy, ALS-like, SNPH release, and Dual rescue; each runs
  120 s and adds a comparison row with a survives/collapse verdict.
- [ ] Run key comparison: four scenarios x three seeds, mean readouts.
- [ ] Run phase map: jumps to Config and starts a 5x5, 5-replicate, 120 s, 800-mito sweep.
- [ ] `/api/history` and chart backfill so a 120 s run shows its trajectory.
- [ ] Live survival status and a 16x speed control.
- [ ] Playwright UAT covers the demo panel, comparison, phase map, and survival status.

Definition of done:
- [ ] `bash scripts/verify.sh` -> `verify: ok`.
- [ ] `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
- [ ] `bash scripts/dashboard_uat.sh` -> `dashboard uat: ok`.
- [ ] Demo phase map completes and renders.
- [ ] No browser console errors.

Out of scope: new biological mechanisms, persistence, auth, deployment.

Tier: T2.

Verification ledger:
| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| History API | `go test ./internal/dashboard -run TestHistoryAPI` | bounded samples | TODO |
| Demo panel | `bash scripts/dashboard_uat.sh` | comparison rows and verdicts | TODO |
| Phase map | `bash scripts/dashboard_uat.sh` | heatmap renders | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |

## Demo/MVP Done 2026-12-07

- [DONE] Demo panel with Healthy, ALS-like, SNPH release, and Dual rescue.
- [DONE] Key comparison: 4 scenarios x 3 seeds with mean readouts and verdicts.
- [DONE] Phase map shortcut: 5x5, 5 replicates, 120 s, 800 mitochondria.
- [DONE] `/api/history` and chart backfill.
- [DONE] Live survival status and 16x speed control.
- [DONE] Playwright UAT covers the demo, comparison, phase map, and survival status.
- Observed:
  - `go test ./internal/dashboard -run TestHistoryAPI` -> ok.
  - `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok`.
  - `bash scripts/verify.sh` -> `verify: ok`.
  - `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.

## Interactive Demo MVP Done 2026-12-07

- [DONE] Demo job backend and routes with progress, cancel, 409 guards, and shutdown.
- [DONE] Guided presenter flow, comparison n=3 and CSV, threshold phase map and data table.
- [DONE] Kymograph base64 decode and hidden-control fixes.
- [DONE] `DESIGN.md`, README talk track, smoke demo check, extended UAT.
- Observed:
  - `go test ./... -count=1` -> pass.
  - `bash scripts/verify.sh` -> `verify: ok`.
  - `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.
  - `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok`; `dashboard uat: ok`.
- [2026-12-07] [UPDATE] Comparison raised to 5 seeds after a real probe. Seeds 1-5:
  Healthy 1.716, ALS-like 1.471, Release the brake 2.153, Dual rescue 3.696. The UAT now checks
  `(n=5)`.
- [2026-12-07] [DONE] Commit `2654b85`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/1.

## Validation and Uncertainty Done 2026-12-07

- [DONE] Stats core, sweep stats/raw runs/cancel, calibration API, demo summaries, paired effects.
- [DONE] Phase-map mean/survival modes, CI and survival tables, boundary, Validation tab, report.
- [OBSERVED] 5x5x10 sweep 250 runs in 16.0 s; 10-seed comparison: Healthy 1.383, ALS-like 1.183,
  Release 1.708, Dual rescue 4.107.
- [OBSERVED] `verify: ok`; `dashboard smoke: ok`; `dashboard uat: ok`.
- [NOTE] Baseline near threshold and release interval crosses zero at 10 seeds; record in
  VALIDATION.md.
- [2026-12-07] [DONE] Commit `4662fa8`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/2.

## Performance and Scale Done 2026-12-07

- [DONE] Benchmarks for Step, Observe, runCell, kymo frame JSON, and telemetry JSON.
- [DONE] Removed the duplicate observable pass and the jam-density scratch allocation.
- [OBSERVED] Step800 18.68 -> 14.09 us/op; Observe800 864 -> 448 B and 2 -> 1 alloc;
  RunCell120s 219.1 -> 163.5 ms/op.
- [OBSERVED] 9x9x10 sweep 810 runs in 40.0 s with four workers.
- [OBSERVED] `verify: ok`; `dashboard smoke: ok`; `dashboard uat: ok`.
- [2026-12-07] [DONE] Commit `49145f8`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/3.

## Experiment Library and Persistence Done 2026-12-07

- [DONE] Atomic local run store with content and raw hashes, schema migration, and automatic save.
- [DONE] Runs API, Runs tab, use-in-validation, replay, same-kind compare, delete, and raw CSV.
- [OBSERVED] Store and runs API tests pass; smoke and UAT pass with the Runs tab.
- [2026-12-07] [DONE] Commit `74b0347`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/4.

## Explicit Motor Kinetics Done 2026-12-07

- [DONE] Attached cargo state, motor ATP cost, detachment and reattachment, observables, and
  dashboard.
- [OBSERVED] 10-seed comparison: Healthy 2.146, ALS-like 0.935, Release 1.699, Dual rescue 3.273.
- [OBSERVED] Paired release effect +0.7645 ATP (95% CI +0.331 to +1.198, 100% positive).
- [OBSERVED] 5x5x10 sweep 250 runs in 13.0 s; UAT pass.
- [2026-12-07] [DONE] Commit `775d237`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/5.

## Combined Stress Field Done 2026-12-07

- [DONE] Per-bin stress field, production, decay, diffusion, track and mitochondrial damage,
  observables, and dashboard.
- [OBSERVED] 10-seed: Healthy 1.468, ALS-like 0.809, Release 1.375, Dual rescue 3.343.
- [OBSERVED] Paired release +0.5664 ATP (95% CI +0.225 to +0.908, 90% positive).
- [OBSERVED] 5x5x10 sweep 250 runs in 14.0 s; UAT pass.
- [2026-12-07] [DONE] Commit `a976a3e`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/6.

## Fission and Fusion Done 2026-12-07

- [DONE] Size-dependent ATP output, fission, fusion, population cap, observables, and dashboard.
- [OBSERVED] 10-seed: Healthy 1.770, ALS-like 1.060, Release 1.409, Dual rescue 2.846.
- [OBSERVED] Paired release +0.3485 ATP (95% CI -0.124 to +0.821, 80% positive).
- [OBSERVED] 5x5x10 sweep 250 runs in 15.0 s; UAT pass. The main program plan is complete.
- [2026-12-07] [DONE] Commit `aadeeed`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/7.

## Phase 13 EDA Done 2026-12-07

- [DONE] Demo-step config/overrides, 400-step jobs, ablation endpoint, latest lookup,
  EDA summary CSV, EDA Markdown report, ablation run store kind, Runs replay/detail/compare.
- [DONE] Explore tab: ablation controls, group/delta/time/correlation tables, scenario
  distribution chart, downloads, empty/running/cancelled/error states, saved-run loading.
- [OBSERVED] Full ablation 5 x 4 x 10, 200 runs in 48.1 s. All-mechanisms group means
  reproduce the 10-seed comparison: 1.770, 1.060, 1.409, 2.846.
- [OBSERVED] Dual rescue is highest in every configuration; no-fission/fusion Healthy
  delta is -0.390 ATP (-0.703 to -0.077); strongest correlation is track integrity +0.573.
- [OBSERVED] Time to threshold is non-discriminating at the current definition: every
  group is 100% crossed at 1.0/1.0/1.1 s because distal ATP starts below threshold.
- [OBSERVED] `verify: ok`; race pass; `dashboard smoke: ok`; `dashboard uat: ok`.
- [OPEN] Goal-definition gate: present the candidate goal statements with this evidence
  before any demo or README goal rewrite.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `4540774` pushed to `feat/eda-explore`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/8.
- [2026-12-07] [DONE] PR #8 merged into `main` as `a830fe1`. Local `main` synced and contains
  `50d25db`. Post-merge `bash scripts/verify.sh` -> `verify: ok`; dashboard smoke ->
  `dashboard smoke: ok`; UAT -> `dashboard uat: ok`.
- [OPEN] Goal-definition gate remains the next decision before Phase 14 or Phase 15.

## Goal and Calibration Done 2026-12-07

- [DONE] Selected goal recorded as combination beats single intervention in `README.md` and
  `.kilo/BIO_CONTEXT.md`. This is a model goal, not a clinical claim.
- [DONE] Calibration evidence audit: every parameter now carries `literature_range`,
  `reference_informed`, `model_proxy`, `output_unit`, or `configuration_range` in
  `internal/bio/calibration.go` and the dashboard Validation tab.
- [DONE] Morris one-at-a-time sensitivity job over live parameters, exposed in Explore with
  ranked effects and evidence classes. Real screen completed: 288 runs in 66.1 s.
- [OBSERVED] Sensitivity is dominated by output-unit bookkeeping and degenerate spec-minimum
  extremes. The most useful within-model signals are the stress field and fission/fusion
  parameters; see `VALIDATION.md` before any retune.
- [OBSERVED] `verify: ok`; race pass; `dashboard smoke: ok`; `dashboard uat: ok`.
- [NOTE] No commit or Draft PR yet for this branch.
- [OPEN] Next methodology iteration: bounded relative/log sensitivity steps, bootstrap phase
  boundary intervals, then Phase 15 accept-or-retune decisions per mechanism.
- [2026-12-07] [DONE] Commit `c84c1ac` pushed to `feat/goal-calibration`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/10.

## Sensitivity Methodology Done 2026-12-07

- [DONE] Bounded multiplicative sensitivity steps and regression test.
- [OBSERVED] Revised screen: 288 runs in 66.1 s; `track_catastrophe`, `fusion_rescue`, and
  `kinesin_fast` are the leading non-bookkeeping effects.
- [DONE] Phase 15 accept-or-retune decisions recorded; no parameter defaults changed.
- [OPEN] Next: bootstrap phase-boundary intervals, stronger global sensitivity, and the
  Phase 17 benchmark refresh.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `7d7c884` pushed to `feat/sensitivity-methodology`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/11.

## Demo v2 Goal Alignment Done 2026-12-07

- [DONE] Demo copy, narration, and takeaway now state the selected goal and use server-computed
  paired effects as evidence.
- [OBSERVED] `verify: ok`; `dashboard smoke: ok`; `dashboard uat: ok`.
- [OPEN] Next methodology work: bootstrap phase-boundary intervals, stronger global sensitivity,
  and the Phase 17 benchmark refresh.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `8051ae5` pushed to `feat/demo-v2-goal-aligned`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/12.

## Boundary Bootstrap Done 2026-12-07

- [DONE] Bootstrap 95% CIs for sweep phase-boundary points, dashboard tables, and report.
- [OBSERVED] Fresh 5 x 5 x 10 sweep in 14.0 s; intervals are wide and grid-limited.
- [OPEN] Next: stronger global sensitivity and the Phase 17 benchmark refresh.
- [NOTE] No commit or Draft PR yet for this branch.

## Global Sensitivity Done 2026-12-07

- [DONE] Latin-hypercube global sensitivity with Pearson/Spearman ranking in Explore.
- [OBSERVED] 64-sample screen in 16.0 s; output-unit parameters dominate and `stmn2` is weak
  across the joint sample (+0.089 Spearman).
- [OPEN] Next: Phase 17 benchmark refresh with all mechanisms enabled.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `4707560` pushed to `feat/global-sensitivity`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/14.

## Sobol Sensitivity Done 2026-12-07

- [DONE] Saltelli Sobol indices over key mechanism parameters with corrected estimator and
  dominant-variable regression test.
- [OBSERVED] 640 runs in 145.2 s; first-order sum 0.872. Ranking is a calibration screen,
  not a precise apportionment.
- [OPEN] Next rigor iteration: quasi-random Sobol sequences and larger base samples, then the
  Phase 17 benchmark refresh.
- [NOTE] No commit yet for the Sobol changes on this branch.
- [2026-12-07] [DONE] Commit `015bc16` pushed to `feat/global-sensitivity` (PR #14).

## Quasi-random Sobol Done 2026-12-07

- [DONE] Scrambled Halton QMC sampling, 64-base-sample default, estimator test retained.
- [OBSERVED] 640 runs in 150.3 s; first-order sum 0.292. Track and fission/fusion total
  effects lead, but the ranking is still a screen.
- [OPEN] Next: independent-shift repeats and Phase 17 benchmark refresh.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-07] [DONE] Commit `0d690f9` pushed to `feat/sobol-qmc`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/15.

## Multi-shift Sobol Stability Done 2026-12-08

- [DONE] Repeats across independent Halton shifts with median and range reporting.
- [OBSERVED] Two-shift 640-run screen in 150.2 s. Only `track_catastrophe` total effect is
  entirely above zero (+0.684, 0.642 to 0.726); `stmn2` and `fusion_rate` intervals include zero.
- [OPEN] Next: batched job execution for larger designs, then the Phase 17 benchmark refresh.
- [NOTE] No commit or Draft PR yet for this branch.
- [2026-12-08] [DONE] Commit `f8ae72f` pushed to `feat/sobol-stability`. Draft PR:
  https://github.com/muhammadbadar1998/als-sim/pull/16.

## Phase 17 Benchmark Refresh Done 2026-12-08

- [DONE] All benchmarks re-run with every mechanism enabled; 810-run 9x9x10 sweep in 48.0 s.
- [OBSERVED] `Step800` 20.2 us/op, `RunCell120s` 198.8 ms/op, both within the scale budget.
- [OPEN] Next: Phase 18, one new literature-grounded biology hypothesis, needs a plan.
- [NOTE] README refreshed; no code changes in this slice.

## Phase 19 Evidence Consolidation Done 2026-12-08

- [DONE] PCr grid job and horizon job, saved runs, CSV and Markdown exports, Explore heatmap.
- [OBSERVED] Grid: 480 runs. ALS-like survival improves with shuttle rate; capacity helps weak
  scenarios and taxes strong ones. Dual rescue remains highest in every cell.
- [OBSERVED] Horizon: ATP-only collapses at 2 and 3 mm; finite PCr survives. Crossover between
  1 and 2 mm.
- [DONE] `RESULTS.md` records both tables with intervals and limitations.
- [OPEN] Next: Phase 20 presentation workstream per the roadmap plan.
- [NOTE] No commit or Draft PR yet for this branch.

## Phase 20 Method Hardening Done 2026-12-08

- [DONE] Pre-registration, held-out confirmation, Holm correction, MDE, METHODS.md.
- [OBSERVED] H1 and H2 supported on held-out seeds; H3 unresolved and inside the MDE.
- [DONE] Presentation: evidence lines, lay and expert About, beat screenshots, UAT gate.
- [OPEN] Next per roadmap: Phase 21 glycolysis and lactate, or pause for review.
- [NOTE] No commit or Draft PR yet for this branch.

## Phase 21 Glycolysis Done 2026-12-08

- [DONE] Glycolysis with lactate, off by default, plus 2x2 experiment and dashboard parity.
- [OBSERVED] Glycolysis alone raises ATP about 0.48 but does not rescue; PCr rescues about 1.07.
  Buffers overlap; not additive.
- [OPEN] Next: Phase 22 discrete microtubule breakage.
- [NOTE] No commit or Draft PR yet for this branch.

## Refinement Phase Done 2026-12-08

- [DONE] Analysis v2: Holm-adjusted intervals, zero-variance exclusion, held-out seeds 201 to 210.
- [DONE] Confirmation v2 run: H1 unresolved (flip from v1), H2 supported, H3 unresolved.
- [DONE] Count brittleness removed: tests, smoke, and UAT derive spec counts from ParamSpecs and
  the calibration registry.
- [DONE] Log-only bio probes behind the `probe` build tag, documented in METHODS.
- [DONE] Explore section chips with aria-pressed and hash deep-link; UAT green.
- [DONE] Sobol group selector (mechanics, energy, all) with cap-driven reduction; UAT green.
- [DONE] UAT flake fixed: stable runs row count before Runs detail View.
- [DONE] Docs debt: merge records appended here and in PROGRESS and ISSUES.
- [OPEN] Next: Phase 22 discrete microtubule breakage, or review of the v2 H1 flip.

## Phase 22 Discrete Breakage Planned 2026-12-08 (awaiting approval)

- [DONE] Plan written at `.kilo/plans/1796800000000-phase22-breakage-plan.md`: discrete
  load-threshold breakage grounded in `cytosim_MT_breaking`; occupancy is the load proxy,
  `break_threshold` gates the existing STMN2-scaled catastrophe rate; `break_events` and
  `break_fraction` observables; dashboard parity; calibration gate on the four-scenario
  10-seed comparison.
- [OPEN] Awaiting user approval before any engine change.

## Phase 22 Done 2026-12-08

- [DONE] Plan approved and implemented on `feat/phase22-breakage`: load-gated discrete breakage
  with the total-cargo load proxy, quadratic load scaling, broken-bin hard stall, and
  `break_events`/`break_fraction` observables, with dashboard parity.
- [DONE] Velocity de-compounding fix: `Cargo.Vel` stores the base run speed so the track factor
  no longer compounds multiplicatively.
- [DONE] Calibration gate: four scenarios x 10 seeds at 120 s under the corrected model all
  sustain (Healthy 13.48, ALS-like 10.91, Release 13.09, Dual rescue 15.41); recorded in
  VALIDATION.md. The old ALS-like collapse was largely an artifact of the compounding bug.
- [DONE] Empirical calibration audit committed (`66be68e`), report in CALIBRATION.md.
- [OPEN] Gates and Draft PR pending.
- [2026-12-08] [DONE] Gates green (`verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`);
  merged as PR #24 (`0f3c846`). Phase 22 and the calibration audit are closed; next roadmap item
  is a fresh phase plan (for example activity-dependent transport or a boundary-resolution
  sweep), to be written before any engine change.

## Phase 23 Activity-Dependent Transport Planned 2026-12-08 (awaiting approval)

- [DONE] Plan written at `.kilo/plans/1796820000000-phase23-activity-transport-plan.md`:
  stochastic distal activity signal that modulates SNPH docking and motor attachment, closing the
  loop with Phase 22 load-gated breakage; four new live params; observables and dashboard parity;
  extended calibration gate.
- [OPEN] Awaiting user approval before any engine change.

## Phase 23 Done 2026-12-08

- [DONE] Plan approved (`d34253e`) and implemented: distal activity signal (`activity_rate`,
  `activity_decay`) modulating docking (`activity_stop_prob`), SNPH hold (`activity_anchor_bonus`),
  and motor-attach suppression; `activity_state` and `docked_count` observables with dashboard
  parity and sweep stats.
- [OBSERVED] Extended gate (seeds 1-10, 120 s): Healthy 11.66, ALS-like 10.33, Release 13.64,
  Dual rescue 15.16, all 10/10. Activity is a mild distal modulator; accepted per the plan Q3
  default, recorded in VALIDATION.md.
- [OPEN] Gates and Draft PR pending.

## Phase 24 Scientific Method Hardening Done 2026-12-08

- [DONE] Confirmation v3 pre-registered and run on the corrected engine (seeds 301-310): H1
  unresolved, H2 supported, H3 zero-variance unresolved. v3 is the only current-claims block.
- [DONE] Inference hardening: Cohen's d + seeded bootstrap CI (corroborative), decision log.
- [DONE] Golden determinism gate wired into verify.sh with a mutation proof.
- [DONE] Behavioral suite surfaced the stationary-pool gap (recorded, not hidden).
- [DONE] Full Sobol group + corrected variance estimator + recorded mechanism ranking.
- [DONE] Evidence-class enforcement lint.
- [OPEN] Gates and Draft PR pending.

## Phase 25 Stationary Pool Done 2026-12-08

- [DONE] Mid-axon SNPH docking closes the Phase 24 stationary-pool gap: 61.6% anchored, 38.3%
  motile, velocity 0.565 um/s, deletion perturbation 90.3% motile.
- [DONE] `snph_dock_rate` 0.27 1/s live model proxy; `stationary_fraction` observable with full
  dashboard, CSV, and run-store parity; schema v2 with legacy `n/a`.
- [DONE] Five-scenario gate recorded (Baseline 4.504/9/10, ALS-like 0.843/0/10, Release
  15.669/10/10, STMN2 rescue + brake 0.765/0/10, Dual 17.178/10/10).
- [DONE] Golden rebase and mutation proof; verify, smoke, and UAT pass.
- [OPEN] Phase 26 v4 pre-registration and held-out confirmation; Phase 27 benchmarks, version, CI.

## Phase 26 Confirmation v4 Done 2026-12-08

- [DONE] Power check selects a 310-seed F1 block (pre-registered MDE target 1.0; realized 1.186).
- [DONE] HYPOTHESES v4 committed before the run (`42c6c75`); F1 now includes both single
  interventions; F5 docking ablation added.
- [OBSERVED] H1 unresolved (dual minus release +0.309, CI [-0.363, +0.981]); H5 supported
  (docking off raises ALS-like ATP by 9.712 and lowers jam density 0.787 -> 0.094); H2 supported;
  H3 supported as exploratory.
- [DONE] Goal decision applied: primary goal is the H5 stationary-pool mechanism; the combination
  claim is kept on record as unresolved. README and BIO_CONTEXT amended.
- [FIXED] Demo cap raised to 2500 and Sobol budget decoupled; seed-paired effects fixed.
- [OPEN] Phase 26 gates and Draft PR; Phase 27 benchmarks, version, CI.

## Phase 27 Hardening Done 2026-12-08

- [DONE] Benchmark refresh with docking enabled: Step800 19.6 us and zero allocations;
  RunCell120s 212.2 ms; 9 x 9 x 10 sweep in 54.0 s, under the 60 s budget.
- [DONE] `internal/version`, `-version`, and ldflags stamping in `make build`.
- [DONE] GitHub Actions CI workflow (verify plus probe); un-runnable here, local gates green.
- [DONE] README, OPTIMIZATIONS, and work trackers updated.
- [OPEN] Phase 27 commit, push, and Draft PR; merge order #28, #29, #30.
- [CORRECTED 2026-12-08] CI is green on PR #30; the earlier un-runnable note is superseded.
- [DONE] Phase 27 committed `9d6f7f5` and `7f8e9fa`, pushed, Draft PR #30; CI green on both
  commits. Merge order #28, #29, #30; PR #25 remains open.

## Phase 28 Record Truth-Up and Rebaseline 2026-12-08

- [DONE] Plan at `.kilo/plans/1796768770850-phase28-29-truth-up-rebaseline-h5-scope.md`.
- [DONE] Main synced to PR #30 merge `b798534`; PR #25 useful entries ported; branch
  `docs/phase28-model-truth-up`.
- [DONE] Current-model map: 810 runs in 56 s, only SNPH 0.95 crosses; current 10-seed comparison:
  Healthy 4.504, ALS-like 0.843, Release 15.669, Dual 17.178.
- [DONE] Docs and About reconciled to v4; historical blocks labeled by era.
- [OPEN] Gates, Draft PR, PR #25 close, `v0.2.0` tag and release, repo About. Phase 29 follows the
  merge and tag.
- [2026-12-08] [DONE] Gates green: `verify: ok`, `dashboard smoke: ok`, `dashboard uat: ok`,
  `node check: ok`.
- [DONE] Draft PR #31: https://github.com/muhammadbadar1998/als-sim/pull/31. Release `v0.2.0`
  and Phase 29 follow merge.
- [DONE] PR #31 merged as `a78b396`; branch `fix/demo-h5` from synced main.

## Phase 28.9 Demo Readiness 2026-12-08

- [DONE] Direct dual-minus-release pair; 10-seed demo; H5 narration and takeaway; README guardrails.
- [DONE] Mutation proof, verify, smoke, UAT, node check all observed green.
- [DONE] Rehearsal: two click-throughs, second 162 s, screenshots in `output/demo/`.
- [OPEN] Commit, Draft PR, `v0.2.0` release, repo About. Phase 29 remains queued.
- [DONE] Committed `04472e5`, Draft PR #32: https://github.com/muhammadbadar1998/als-sim/pull/32.
  CI green. Release follows merge.

## Phase 29 H5 Core Scope 2026-12-09

- [DONE] Pre-registration v5 alone `8965b86`; scope-grid implementation on
  `feat/phase29-h5-scope`.
- [OBSERVED] 1152 runs in 233 s, seeds 801-864. F6 supported; F7 supported both directions; F8
  unresolved. H5 supported with a length-dependent magnitude; incomplete at 3000 um.
- [DONE] RESULTS, VALIDATION, METHODS, HYPOTHESES decision log, README, BIO_CONTEXT updated.
- [OPEN] Final gate, commit, Draft PR, `v0.3.0` tag and release.
- [DONE] Committed `86a9da6`, Draft PR #33: https://github.com/muhammadbadar1998/als-sim/pull/33.
  CI green. `v0.3.0` release follows merge.

## Phase 30 Validity Foundation 2026-12-09

- [DONE] Assumption register, model card, embedded target table, API, and Validation tab target
  table.
- [DONE] Phase 29 density confound corrected in README, RESULTS, and BIO_CONTEXT.
- [OBSERVED] Target tests, API tests, verify, smoke, and UAT green.
- [OPEN] Commit, Draft PR, `v0.3.1` release. Phase 31 is next.
- [DONE] Committed `87961d6` and `d1e2450`, Draft PR #34:
  https://github.com/muhammadbadar1998/als-sim/pull/34. CI green. `v0.3.1` release follows merge.

## Major Overhaul — Phase 1: Physical Units, Conservation, & Implicit PDE Solvers (2026-12-12)

- [DONE] Merged to `main` via PR #35 (`eb8ecb6`): Crank-Nicolson tridiagonal PDE solver, reversible local CK equilibrium (`pcr_setpoint`), diffusing lactate (`lactate_diffusion`), and `mM` / `mM/s` / `um^2/s` units.

## Major Overhaul — Phase 2: Mechanistic Biophysical Fidelity (2026-12-12)

- **Tier:** `T3 — Deep` (spontaneous `STMN2` catastrophe + `Tracks.Repair`, lateral lane switching, active `CargoJammed` + `true_jam_fraction`, per-cargo `Cargo.SNPH` shedding, NMJ boundary fix, steady-state `burn_in_s`, `O(N)` spatial-hash fission/fusion, RunSchemaVersion 4).
- **Branch:** `feat/phase2-mechanistic-fidelity`.
- **Deliverables:**
  1. `2.1` Spontaneous `STMN2`-dependent catastrophe + `Tracks.Repair` accumulation and lateral `lane_switch_rate`.
  2. `2.2` Active `CargoJammed` + `true_jam_fraction` observable, per-cargo `Cargo.SNPH` damage shedding (`snph_damage_shed`), NMJ boundary fix, `burn_in_s` steady-state initialization, RunSchemaVersion 4 + dashboard parity.
  3. `2.3` `O(N)` flat SoA spatial-hash fission/fusion with deterministic `(distance, index)` tie-breaking (`0 allocs/op` at 800 and 5,000 cargo).
- **Verification Ledger:**
  - `2.1` `go test -v ./internal/bio -run 'TestSTMN2Spontaneous|TestLateralLaneSwitching'` + mutation proof -> `TODO`
  - `2.2` `go test -v ./internal/bio -run 'TestPerCargoSNPH|TestNMJBoundary|TestBurnIn'` -> `TODO`
  - `2.3` `go test -v ./internal/bio -run TestFissionFusionSpatialHash && go test -bench=BenchmarkStep -benchmem ./internal/bio` -> `TODO`
  - `Schema` `go test -v ./internal/dashboard -run TestRunStore` -> `TODO`
  - `Probes` `go test -tags probe -v ./internal/bio -run TestBehavior && go test -tags probe -v ./internal/sim -run TestStationaryPoolCalibrationGate` -> `TODO`
  - `Gates` `bash scripts/verify.sh && bash scripts/dashboard_smoke.sh && bash scripts/dashboard_uat.sh` -> `TODO`

### Done (2026-12-12)
- `2.1` `go test -v ./internal/bio -run 'TestSTMN2Spontaneous|TestLateralLaneSwitching'` -> PASS; mutation proof (disabled `STMN2 < 0.25` spontaneous catastrophe) -> FAIL (`events=0`), restored -> PASS.
- `2.2` `go test -v ./internal/bio -run 'TestPerCargoSNPH|TestNMJBoundary|TestBurnIn'` -> PASS.
- `2.3` `go test -v ./internal/bio -run TestFissionFusionSpatialHash` -> PASS; `go test -bench=BenchmarkStep -benchmem ./internal/bio -run=^$` -> `BenchmarkStep800-12: 27903 ns/op, 0 B/op, 0 allocs/op`, `BenchmarkStep5000-12: 74071 ns/op, 0 B/op, 0 allocs/op`.
- `Schema` `go test -v ./internal/dashboard -run TestRunStore` -> PASS (`TestRunStoreMigratesV3ToV4` PASS, 0.006s).
- `Probes` `TestBehaviorVelocity` 0.568 um/s, `TestBehaviorMotileFraction` 0.333, `TestBehaviorStationaryPool` 0.552, `TestBehaviorDeletionPerturbation` 0.333->0.823, `TestStationaryPoolCalibrationGate` PASS (Baseline 4.537 mM, 8/10; ALS-like 0.755 mM, 0/10; Release 14.877 mM, 10/10; STMN2 rescue 0.718 mM, 0/10; Dual rescue 17.823 mM, 10/10).
- `Golden` Rebased (`f6ad32f6...` -> `5db0e064...`); `bash scripts/golden_check.sh` -> PASS.
- `Purity` `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `Gates` `bash scripts/verify.sh` -> `verify: ok` (1m04s); `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`; `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (2m55s); `node --check internal/dashboard/web/app.js` -> `ok`.

## Major Overhaul — Phase 3: Statistical Rigor, Calibration Harness, & Reproducibility Bundles (2026-12-12)

- **Tier:** `T3 — Deep` (exact/asymptotic Wilcoxon signed-rank, seeded permutation p-values, BCa bootstrap 95% CIs, skewness & stationarity diagnostics, automated Calibration Scorecard, configurable Sobol budget + unconverged warning, and ZIP reproducibility bundles).
- **Branch:** `feat/phase3-stats-calibration-bundles`.
- **Deliverables:**
  1. `3.1` Non-parametric & skew-robust inference (`WilcoxonSignedRankP`, `PairedPermutationP`, `BCaBootstrapCI`, `SkewnessDiagnostic`, `StationarityCheck`) in `internal/sim/uncertainty.go` + `PairedEffect` forwarding.
  2. `3.2` Automated `EvaluateValidationTargets` Calibration Scorecard (`internal/sim/calibrate.go`), configurable Sobol step budget + `Unconverged` flagging (`internal/dashboard/sensitivity.go`), and live scorecard button in Validation tab.
  3. `3.3` Reproducibility bundle ZIP export (`GET /api/runs/{id}/bundle.zip`, `internal/dashboard/bundle.go`) + Runs tab download button.
- **Verification Ledger:**
  - `3.1` `go test -v ./internal/sim -run 'TestWilcoxon|TestPairedPermutation|TestBCa|TestSkewnessAndStationarity'` + mutation proof -> `TODO`
  - `3.2` `go test -v ./internal/sim -run TestCalibrationScorecard` -> `TODO`
  - `3.3` `go test -v ./internal/dashboard -run TestBundleRoundTrip` -> `TODO`
  - `Golden` `bash scripts/golden_check.sh` (unchanged) -> `TODO`
  - `Gates` `bash scripts/verify.sh && bash scripts/dashboard_smoke.sh && bash scripts/dashboard_uat.sh` -> `TODO`

### Done (2026-12-12)
- `3.1` `go test -v ./internal/sim -run 'TestWilcoxon|TestPairedPermutation|TestBCa|TestSkewnessAndStationarity'` -> PASS; mutation proof on `TestWilcoxonSignedRankKnown` (disabled `m <= 14` exact sign-flip path) -> FAIL (`0.014266...` vs `0.0078125`), restored -> PASS.
- `3.2` `go test -v ./internal/sim -run TestCalibrationScorecard` -> PASS (`9/9` targets evaluated, `stmn2_recovery` directional pass, 0.416s).
- `3.3` `go test -v ./internal/dashboard -run TestBundleRoundTrip` -> PASS (ZIP round-trip + manifest hash match + 404 check + scorecard endpoint, 0.343s).
- `Golden` `bash scripts/golden_check.sh` -> PASS (unchanged `5db0e064...`).
- `Purity` `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `Gates` `bash scripts/verify.sh` -> `verify: ok` (1m07s); `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`; `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (2m43s); `node --check internal/dashboard/web/app.js` -> `ok`.

## Major Overhaul — Phase 4: Rich Spatial Observability & Interactive Live Lab (2026-12-12)

- **Tier:** `T3 — Deep` (directional kymograph codes, downsampled `SpatialProfile` in `KymoFrame` & `StateView`, Okabe-Ito colorblind-safe spatial canvases, 2-tier KPI hierarchy, live quick-sliders, ghost-trace pinning, hover inspection, interactive heatmap click-to-load).
- **Branch:** `feat/phase4-spatial-observability-live-lab`.
- **Deliverables:**
  1. `4.1` Directional kymograph codes (`1..5`), broken-track encoding, and `SpatialProfile` (`ATP`, `PCr`, `Stress`, `Lactate`, `BrokenFrac`) in `internal/engine/kymo.go` + `StateView`.
  2. `4.2` Interactive Live Lab (`#spatial-profile` strip + layer toggles, 2-tier KPI hierarchy + drawer, `#live-quick-controls`, ghost-trace overlay, hover crosshairs, heatmap click-to-load).
- **Verification Ledger:**
  - `4.1` `go test -v ./internal/engine -run TestCaptureKymo && go test -v ./internal/dashboard -run TestStateViewIncludesSpatialProfile` + mutation proof -> `TODO`
  - `4.2` `node --check internal/dashboard/web/app.js && bash scripts/dashboard_uat.sh` -> `TODO`
  - `Golden` `bash scripts/golden_check.sh` (unchanged) -> `TODO`
  - `Gates` `bash scripts/verify.sh && bash scripts/dashboard_smoke.sh` -> `TODO`

### Done (2026-12-12)
- `4.1` `go test -v ./internal/engine -run TestCaptureKymo && go test -v ./internal/dashboard -run TestStateViewIncludesSpatialProfile` -> PASS; mutation proof on `TestCaptureKymoDirectionalAndProfile` (collapsed `CargoRetrograde` to code `1`) -> FAIL (`got 1 want 2`), restored -> PASS.
- `4.2` `node --check internal/dashboard/web/app.js` -> `ok`; `emdash` check -> empty (`emdash: ok`); `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (2m45s, 1440px, 1280px, and 390px zero overflow, 0 console errors).
- `Golden` `bash scripts/golden_check.sh` -> PASS (unchanged `5db0e064...`).
- `Purity` `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `Gates` `bash scripts/verify.sh` -> `verify: ok` (1m16s); `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.

## v7 Next-Generation Overhaul Roadmap (2026-12-17)

Full 4-phase overhaul approved to deliver clean, merged vertical slices:
- **v7 Phase 1 (`feat/v7-phase1-foundations-60fps`):** Fold PR #41 v6 findings, fix `float32` `MotorATP` saturation (`4096.0`), raise playback speed to `0.1x-64x` with server SSE kymograph coalescing and client `requestAnimationFrame` + `ImageData` rendering, overhaul Live Lab above-the-fold layout, charts, scrubber sync, causal state breakdown, and playtest bug fixes.
- **v7 Phase 2:** Next-gen ALS biophysics (`Ca2+`/Miro1 arrest vs damaged-mito `ROS` split, deterministic disease/drug intervention timeline, ATP-coupled track repair, Michaelis-Menten motors, NMJ retraction, FF vs S motor neuron profiles, 9/9 calibration + auto-calibrator).
- **v7 Phase 3:** Zoomable `200 um` microscope viewport, click-to-inspect/follow cargo, direct perturbation brushes (laser sever, tetanic burst, live drug dosing with chart markers), synchronized split-screen twin axons.
- **v7 Phase 4:** Universal arbitrary-axis `1D`/`2D` sweeps (lifting 20-replicate cap, click-cell-to-Live-Lab), longitudinal checkpoints + Kaplan-Meier NMJ survival curves, Bliss independence synergy surface + regime detector.

## v7 Phase 1: Foundations, 60 FPS Engine/UI, & Live Lab Overhaul (2026-12-17)

- **Tier:** `T2` (escalate to `T3` if golden gate, race detector, or Playwright UAT fails twice on the same issue); antislop mode: `during` (`session override`).
- **Branch:** `feat/v7-phase1-foundations-60fps` (with `e2ed14b` from PR #41 folded in).
- **Deliverables:**
  1. `1.1` `float64` `Observables.MotorATP` + `State.Signature()` bit-width update, `SetSpeed` up to `64x`, read-only cargo causal breakdown (`MotileFraction`, `DetachedFraction`, `DemandFraction`), and golden regeneration (`golden.json`).
  2. `1.2` Bounded SSE kymograph burst coalescing (`<= 2` frames per 100 ms tick) in `internal/dashboard/server.go`.
  3. `1.3` `requestAnimationFrame` + `ImageData` canvas rendering (`live.js`), `64x` playback controls, unified `setSurvival` verdict, full-width scrubber synced to KPIs & chart cursors, chart Y/X ticks + survival threshold lines, spatial profile color swatches + log/distal toggle + inline hover readouts, cargo state breakdown bar, above-the-fold Live Lab layout, and `demo.js`/`params.js` slider sync & `Stationary` column fix.
- **Verification Ledger:**
  - `1.1` `go test -v ./internal/bio -run TestMotorATPNoFloat32Clamp && go test -v ./internal/engine -run 'TestSetSpeedUpTo64x|TestTelemetryCargoBreakdownSums'` + mutation proof -> `TODO`
  - `1.2` `go test -v ./internal/dashboard -run TestPublishCoalescesKymoBurst` + mutation proof -> `TODO`
  - `1.3` `node` ESM syntax check + `emdash` check + `bash scripts/dashboard_uat.sh` -> `TODO`
  - `Golden` `bash scripts/golden_check.sh` -> `TODO`
  - `Purity` `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> `TODO`
  - `Gates` `bash scripts/verify.sh && bash scripts/dashboard_smoke.sh` -> `TODO`

### Done (2026-12-17)
- `1.1` `go test -v ./internal/bio -run TestMotorATPNoFloat32Clamp` (`0.032s` total package, `0.00s` test) & `go test -v ./internal/engine -run 'TestSetSpeedUpTo64x|TestTelemetryCargoBreakdownSums'` (`0.005s`) -> PASS; mutation proof on `TestMotorATPNoFloat32Clamp` (`float32` accumulation) -> FAIL (`saturated at 4096`), restored -> PASS; `TestStepZeroAllocs` -> PASS (`0` allocs/tick).
- `1.2` `go test -v ./internal/dashboard -run TestPublishCoalescesKymoBurst` (`0.011s`) -> PASS; mutation proof (unbounded kymo publish) -> FAIL (`got 11`), restored -> PASS; `go test -race -v ./internal/dashboard -run TestDemoSavedBeforeDoneStatus` -> PASS (`0.10s`).
- `1.3` `esm: ok` (12 modules), `emdash: ok`, `bash scripts/dashboard_uat.sh` -> `als dashboard UAT: ok` / `dashboard uat: ok` (0 console errors across 1440x1000, 1280x720, 390x844, dark/light themes); 64x Playwright check (`speedLabel: 64.0x`, `t 141.30 s` in 2.2s, immediate pause/reset, profile/kymo hover, frame scrub, 0 errors, `logs: ok`).
- `Golden` `bash scripts/golden_check.sh` -> PASS (`3.304s`; `golden.json` updated for `float64` `MotorATP`, `0` drift on biological metrics).
- `Purity` `go list -deps ./internal/engine ./internal/bio | grep -E 'net/http|internal/dashboard'` -> empty (`purity: ok`).
- `Gates` `bash scripts/verify.sh` -> `verify: ok` (including `-race`); `bash scripts/dashboard_smoke.sh` -> `dashboard smoke: ok`.


## v7 Rolled-Up Overhaul + Zero-to-Hero Academy + Discovery Campaign (2026-12-18)

Branch: `feat/v7-complete-biophysics-microscope-discovery` (branched from merged PR #42 `origin/main` `47f3989`).

- [x] Stage 1 (Phase 2): Next-gen coupled biophysics (`ROS` leak/damage, synaptic `Ca2+`/Miro1 arrest, ATP-coupled repair, Michaelis-Menten motors, irreversible NMJ retraction), zero-alloc intervention timeline (`step`/`ramp`/`pulse`/`trigger_atp_lt`), `LaserSever`/`TetanicBurst`, `CargoWindow`/`CargoDetail`, 6 new `v7-*` presets, `FitCalibrationTargets` 9/9 optimizer (`v7-calibrated-9of9`), `SweepMaxReplicates=100`, golden fingerprints unchanged on legacy rows.
- [x] Stage 2 (Phase 3): Zoomable 100-400 um Microscope (`microscope.js`), click-to-inspect `Cargo #ID`, `Laser sever`, `Tetanic burst`, live dosing, timeline templates, split-screen `Twin Axons` (`twin.go`), `Auto-calibrate (9/9)` UI, `v7_api.go` routes + tests.
- [x] Stage 3 (Phase 4): Discovery Workbench (`internal/sim/discovery.go`, `internal/dashboard/discovery.go`, `discovery.js`) with 1D/2D sweeps, Kaplan-Meier survival, Bliss synergy, longitudinal checkpoints, regime detection, CSV/Markdown export, plus headless CLI (`als-sim fit`, `als-sim discover`, `als-sim run -override -schedule-json`).
- [x] Stage 4: Pre-registered `v7-H1..v7-H5` in `HYPOTHESES.md`, executed full deterministic campaign + `Chase-1..Chase-5` mechanistic follow-ups (~3,400+ trajectories), validated against primary peer-reviewed literature, appended verbatim to `RESULTS.md`.
- [x] Stage 5: Live-connected **Zero-to-Hero Academy** (`academy.js`, `Learn` button, 5 modules, animated mini-axon + kymograph sandbox, 5 one-click Live Lab launches, 10-question quiz, 18-term searchable glossary, `academy.js` registered in `TestEmbeddedStaticModules`) plus standalone interactive HTML learning artifact.


## v8 Scientific Rigor, Mitophagy & 8-Chapter Masterclass (2026-12-18)

Branch: `feat/v8-scientific-rigor-mitophagy-masterclass` (from merged PR #43 `origin/main` `f49df74`).

- [x] Track A1: Added `mitophagy_rate` + `fission_asymmetry` (default `0`, `EvidenceReferenceInformed`) + `MitophagyCleared` telemetry (`0 allocs/tick` preserved in `TestStepZeroAllocsV8`), Tier 1 mutation proof confirmed (`expected mitophagy_cleared > 0, got 0`), `TestTimestepConvergence` passing across `dt = 0.005 / 0.010 / 0.020 s`.
- [x] Track A2: Split `validation_targets.csv` into **4 Input Anchors + 6 Emergent Phenotypes (10/10)** with new `healthy_homeostasis_300s` target; `v7-calibrated-9of9` and `als-sim fit` pass `10/10` (`4/4 anchors + 6/6 emergent`); Option A turnover alignment (`health_decay=0.0004/s`, `mitophagy_rate=0.006/0.015/s`, `fission_asymmetry=0.15`) eliminates the `480 s` senescence cliff and separates healthy (`5.89 mM, 0 um ret`) from ALS (`1.28 mM, 19.8 um ret`).
- [x] Track A3: Upgraded `RunDiscovery` with Holm-Bonferroni adjusted pairwise contrasts, Student `t`, BCa bootstrap 95% CIs, and Cohen's `d` (rendered in `discovery.js` and Markdown export).
- [x] Track A4: Pre-registered and executed `v8-H1..v8-H3` (`8001+`) verbatim in `RESULTS.md`; refreshed `MODEL_CARD.md` (`v0.4.0`) and `ASSUMPTIONS.md`.
- [x] Track B: Upgraded live dashboard Academy (`academy.js`) to 8 chapters (clickable 8-node causal loop SVG, v1-v8 timeline, mitophagy sandbox toggle, 5 Predict-then-Launch missions, 12 flashcards, 16-question exam, 28-term glossary) and created standalone `als_complete_masterclass.html`.


## v9 Frontier Discovery Campaign ("Operation Wall Maria", 2026-12-18)

Branch: `exp/v9-frontier-discoveries` (from `feat/v8-scientific-rigor-mitophagy-masterclass` `20074af`, PR #44 open). Frozen v8 engine (`internal/engine/` and `internal/bio/` untouched; golden invariant preserved).

- [x] Pre-registered `v9-H1..v9-H5` in `HYPOTHESES.md` (held-out seeds `9001..9425`, Holm-Bonferroni `alpha=0.05`, 5,000-rep BCa 95% CIs, Cohen's `d`).
- [x] Executed `v9-H1..v9-H5` (`1,440` runs in `915.3 s`) plus post-hoc `v9-Chase` (`345` runs in `251.9 s`, seeds `9501..9535`); appended verbatim tables, verdicts, and citations (Kleele 2021, Zala 2013, Lee 2012, Benatar 2018) to `RESULTS.md`.
- [x] Discovery Workbench parity (`internal/dashboard/web/index.html`, `js/discovery.js`): added `retracted` metric, 5 v9 frontier parameter axes, and 3 quick-launch templates (`v9-H1`, `v9-H2`, `v9-H3`).
- [x] Built standalone interactive monograph `als_v9_frontier_discoveries.html` embedding verbatim observed JSON (`10` interactive SVG charts, dark/light toggle, zero external CDNs).


## Paused-by-Default Startup + Cognitive-Science Learning Studio (2026-12-19)

Branch: `feat/paused-startup-and-cognitive-academy` (from merged PR #46 `main` `b45522b`). Zero edits to `internal/engine/` or `internal/bio/`.

- [x] `cmd/als-sim/cli.go`: added `-autoplay` flag (default `false`) and `serveRunnerConfig(seed, autoPlay)` so dashboard starts paused at `step 0` (`TestServeDefaultsToPaused` mutation-proven).
- [x] `internal/dashboard/web/index.html`, `js/live.js`: initial `Play` label and paused prompt, plain-English KPI tooltips, and dismissible `#live-coach` banner wired to `#btn-play`.
- [x] `internal/dashboard/web/js/academy.js`, `styles.css`: redesigned Academy into 4-mode **ALS Learning Studio** (`Guided Path` 12 micro-bites with inline SVGs + Predict-first + Feynman 1-line check + paused Live Coach launch, `Spaced Review` persistent Leitner boxes, `Sandbox Challenges` with auto-detection, `Reference & Exam` with 8-node causal SVG, v1-v9 timeline, 30-term glossary, 16-question exam feeding Spaced Review).
