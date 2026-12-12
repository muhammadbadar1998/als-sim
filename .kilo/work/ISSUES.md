# Issues

## Open

- **Calibration values are unverified.** The parameter table in `.kilo/BIO_CONTEXT.md` contains
  starting values only. They must be tuned against the reference mechanisms and recorded as
  measured findings before any biological claim.
- **Browser console check may be un-runnable.** The sandbox may have no browser. The dashboard
  smoke covers HTTP, SSE, and CSV; the browser click-through and console check will be recorded as
  un-runnable if no browser is available.
- **Git history depends on initialization.** ALS started without `.git`. The bootstrap commit
  requires `git init` plus `git add` and `git commit`; if git is unavailable, the files remain
  untracked and the step is marked blocked.
- **Sweep performance is bounded.** The default sweep uses a reduced population and duration to
  keep the dashboard responsive. Record the exact settings with every sweep result.
- **Sensitivity step can hit degenerate spec minima.** The first Morris screen includes zero ATP
  decay and zero track catastrophe, which dominate the ranking. Use bounded relative/log steps
  before using sensitivity to rank mechanisms.
- **Time-to-threshold is a startup-transient marker.** Every EDA group crosses at about 1 s
  because distal ATP starts below threshold. Revise or deprecate it before mechanism timing claims.

## Resolved

- None yet.
- [2026-12-07] [RESOLVED] Sensitivity spec-minimum degeneracies are bounded by half/double
  multiplicative steps for positive defaults, with a regression test.

## Notes

- The append-only plugin blocks `write` over existing `.kilo/work/*.md`. Use `edit` and keep the
  existing text in `oldString`.
- The engine and biology packages must not import `net/http` or dashboard packages.
- External scientific repositories are calibration references only; do not vendor or execute them.

## Cross-references

- Engine and biology invariants: `AGENTS.md`, `.kilo/BIO_CONTEXT.md`.
- Process and dashboard rules: `.kilo/WORKFLOW.md`.

## 2026-12-07 Calibration Update

- [2026-12-07] [UPDATE] ATP defaults were retuned so the baseline sustains distal ATP above the
  1.5 threshold for 120 s while low STMN2 plus high SNPH anchoring collapses. The values remain
  calibration targets, not validated biology; see `PROGRESS.md`.
- [2026-12-07] [OPEN] Browser click-through remains un-runnable because headless Chrome hangs on
  the open SSE stream.

## 2026-12-07 Sweep Update

- [2026-12-07] [UPDATE] The sweep now defaults to 800 mitochondria, couples the SNPH axis to
  anchoring and release, and supports 1 to 5 replicates with common random numbers. The smoke test
  still uses 200 mitochondria for speed.
- [2026-12-07] [OPEN] Single-seed scenario results are unstable; use replicates for any biological
  claim.

## 2026-12-07 Browser UAT Resolved

- [DONE] Browser click-through now runs via `bash scripts/dashboard_uat.sh` (Playwright 1.65.1,
  scratch server). Observed `dashboard uat: ok` with no console errors.

## 2026-12-07 Interactive Demo MVP Fixes

- [2026-12-07] [FIXED] Kymograph blank and axon washed green: `engine.KymoFrame.Codes` and
  `.Tracks` are `[]uint8`, which Go marshals as base64 strings; the browser indexed them as
  arrays. Added `decodeBytes` and `normalizeFrame` in `app.js`. Evidence: UAT kymograph colored
  pixels 0 before, over 100 after.
- [2026-12-07] [FIXED] Cancel run and Download CSV stayed visible at idle because `.btn {
  display: inline-flex }` overrode the `hidden` attribute. Added `[hidden] { display: none
  !important; }`. Evidence: UAT idle visibility checks pass.
- [2026-12-07] [FIXED] Phase-map data table check raced the sweep SSE done event. UAT now waits
  for 25 rows. Evidence: UAT pass.
- [2026-12-07] [OPEN] No commit or Draft PR yet; the user has not requested one.

## 2026-12-07 Phase 9 Findings

- [2026-12-07] [OPEN] Baseline seed sensitivity: 10-seed mean 1.383 (4/10) vs 5-seed 1.716. This
  is a calibration or sample-size follow-up, not changed in this phase.
- [2026-12-07] [OPEN] The 0.50 phase boundary is non-monotonic in SNPH at 10 replicates. Treat it
  as grid and replicate limited.
- [2026-12-07] [CLOSED] The demo PR was merged. This phase is on `feat/validation-uncertainty`.

## 2026-12-07 Phase 10 Notes

- [2026-12-07] [NOTE] `state.Obs` mean track integrity, mean mitochondrial health, and jam density
  are updated by `engine.ObserveState`, not by `bio.Step`. Direct callers must call `Observe` at
  telemetry boundaries. The runner, sweep, and bio test helper do.
- [2026-12-07] [OPEN] Baseline seed sensitivity from Phase 9 remains open. Performance work did
  not change the model or the calibration.
- [2026-12-07] [OPEN] No commit or Draft PR yet for the performance branch.
- [2026-12-07] [DONE] Commit `49145f8`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/3.

## 2026-12-07 Phase 11 Notes

- [2026-12-07] [NOTE] The store writes a temp directory and renames it into place. Corrupt meta
  records are skipped with `run_meta_error`; invalid ids return `run not found`.
- [2026-12-07] [NOTE] Only completed grouped comparisons (`comparison`, `validation`) and sweeps
  are saved. Guided single-step runs and cancelled jobs are not.
- [2026-12-07] [OPEN] No commit or Draft PR yet for the persistence branch.
- [2026-12-07] [DONE] Commit `74b0347`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/4.

## 2026-12-07 Phase 12a Notes

- [2026-12-07] [NOTE] The motor parameters are calibration targets. The ATP cost is an aggregate
  per-cargo rate, not a per-step molecular count.
- [2026-12-07] [NOTE] The motor model changes the stochastic trajectory. The pre-12a validation
  values are superseded by the Phase 12a record in VALIDATION.md.
- [2026-12-07] [OPEN] No commit or Draft PR yet for the motor branch.
- [2026-12-07] [DONE] Commit `775d237`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/5.

## 2026-12-07 Phase 12b Notes

- [2026-12-07] [NOTE] The stress field is nearly uniform at the default parameters (about 0.067).
  It acts as a broad load. A localized calcium source or slower diffusion would be a later
  refinement.
- [2026-12-07] [NOTE] The stress parameters are proxies, not measured concentrations. The pre-12b
  validation values are superseded by VALIDATION.md.
- [2026-12-07] [OPEN] No commit or Draft PR yet for the stress branch.
- [2026-12-07] [DONE] Commit `a976a3e`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/6.

## 2026-12-07 Phase 12c Notes

- [2026-12-07] [NOTE] Fusion dominates the defaults: about 430 to 485 fusion events and 35 to 52
  fission events per 120 s run.
- [2026-12-07] [NOTE] The three mechanisms interact. Larger mitochondria raise stress, and the
  paired release interval crosses zero again with fission and fusion on.
- [2026-12-07] [OPEN] No commit or Draft PR yet for the fission and fusion branch.
- [2026-12-07] [DONE] Commit `aadeeed`; Draft PR
  https://github.com/muhammadbadar1998/als-sim/pull/7.

## Open research questions 2026-12-08

- [OPEN] **Finite PCr pool.** The shuttle probe has no capacity limit or decay, so PCr can act
  as an unbounded battery over 120 s. Add a pool cap (about 30 mM equivalent) and PCr decay,
  then repeat the parking-desert comparison. This decides whether the 100 um rescue survives.
- [OPEN] **Shuttle-rate sweep.** Vary `pcr_shuttle` from 0 to 5 1/s and `pcr_diffusion` from 5
  to 30 bin^2/s with common seeds. Report where the 16 um horizon disappears.
- [OPEN] **Horizon vs axon length.** Repeat the probe at 1000 and 3000 um to see whether the
  ATP-only horizon and the PCr rescue scale with geometry.
- [OPEN] **PCr observables and dashboard parity.** PCr fields are internal to the probe; expose
  mean PCr and terminal PCr only after the finite-pool model is settled.
- [DONE] **Demand-site dashboard parity.** Parameters are live in Config; `demand_stopped` is
  in telemetry metrics, the Live stat cards, sweep stats, and both raw CSVs.
- [OPEN] **Presentation gate.** Record the four-beat demo click-through and screenshots in UAT.
- [OPEN] **Phase 18 PR.** Dashboard parity is in place; the branch still needs the ablation run
  and a Draft PR.

- [2026-12-08] [RESOLVED] **Finite PCr pool.** Cap 30 per bin and 0.01 1/s decay tested. Parking
  100 um survives at 1.549 ATP (5/5) versus 0.852 (0/5) without a shuttle, but is below the
  no-parking 1.942 ATP. Claim narrowed: parking is only viable with a PCr-like buffer and is
  never better than mobile cargo. Recorded in `VALIDATION.md`.
- [OPEN] **PCr capacity and shuttle grid.** Run capacity 5/15/30/60 and shuttle 0.2/0.5/1/2 1/s
  with common seeds and bootstrap intervals.

- [2026-12-08] [RESOLVED] **PCr capacity and shuttle grid.** 4x4x3x10 grid with intervals run;
  results in `RESULTS.md`. ALS-like survival rises with shuttle rate; capacity helps weak
  scenarios and taxes strong ones.
- [2026-12-08] [RESOLVED] **Horizon vs axon length.** ATP-only collapses at 2000 and 3000 um;
  finite PCr survives. Crossover between 1 and 2 mm. Recorded in `RESULTS.md`.
- [OPEN] **Phase 19 PR.** Branch `feat/pcr-grid` ready; needs commit and Draft PR.
- [2026-12-08] [NOTE] **H3 unresolved on held-out seeds.** Shuttle 0.2 to 0.5 changes ALS-like
  distal ATP by +0.009 (adjusted p 1.0), inside the 0.092 MDE. Treat as exploratory.
- [2026-12-08] [NOTE] **Release-only did not replicate.** Confirmation release minus ALS-like is
  -0.152 ATP. Do not present release alone as beneficial.
- [2026-12-08] [DONE] **Phase 20 implementation.** Confirmation, Holm, MDE, METHODS, evidence
  lines, About toggle, UAT gates. No PR yet.
- [OPEN] **Phase 21 planning.** Glycolysis and lactate per the roadmap plan.
- [2026-12-08] [NOTE] **Glycolysis and PCr overlap.** Exploratory 2x2: glycolysis alone adds about
  0.48 ATP without survival; PCr adds about 1.07 and survives. With PCr on, glycolysis adds at
  most 0.104 and the ALS-like interval crosses zero. Do not claim additivity.
- [2026-12-08] [DONE] **Phase 21 implementation.** Params, pathway, observables, 2x2 job, panel,
  exports. No PR yet.
- [OPEN] **Phase 22 planning.** Discrete microtubule breakage per the roadmap.
- [OPEN] **UAT flake.** The Runs detail View click timed out once under table re-render; timeout
  raised to 60 s. Watch for recurrence.
- [2026-12-08] [RESOLVED] **Phase 18 PR.** Merged as PR #18 (demand-site halting, PCr shuttle).
- [2026-12-08] [RESOLVED] **Phase 19 PR.** Merged as PR #19 (PCr grid, delivery horizon).
- [2026-12-08] [RESOLVED] **Phase 20 implementation PR.** Merged as PR #20 (confirmation, Holm,
  presentation gates).
- [2026-12-08] [RESOLVED] **Phase 21 implementation PR.** Merged as PR #21 (glycolysis, 2x2);
  defect fixes merged as PR #22.
- [2026-12-08] [RESOLVED] **UAT flake.** Fixed in `232a94c`; the Runs detail View click now waits
  for a stable `#runs-body tr` count over two polls before clicking.
- [2026-12-08] [SUPERSEDED] **Phase 22 planning (discrete microtubule breakage).** The
  refinement-phase plan (analysis v2, chips, Sobol groups, debt) replaced it; discrete track
  breakage stays a later roadmap item.
- [2026-12-08] [NOTE] **H1 flip under analysis v2.** On seeds 201 to 210 the dual-rescue-minus-
  ALS-like adjusted interval crosses zero, so H1 is unresolved under the amended rule; v1 stays
  on record as supported. Only H2 is currently supported for presentation.
- [2026-12-08] [RESOLVED] **Phase 22 planning.** Plan written at
  `.kilo/plans/1796800000000-phase22-breakage-plan.md` (load-threshold breakage, `break_threshold`
  gate, break observables, calibration gate). Awaiting approval before engine work.
- [2026-12-08] [RESOLVED] **Sensitivity 400 after int-kind params.** `ValidateParams` enforces
  whole numbers for `ParamInt`; the samplers now round via `roundForKind`.
- [2026-12-08] [RESOLVED] **Velocity compounding.** `Cargo.Vel` stored the track-scaled speed, so
  the track factor multiplied every tick; it now stores the base run speed.
- [2026-12-08] [RESOLVED] **Fusion moved parked cargo.** Demand-stopped cargo fused with moving
  cargo and its position left the demand zone; parked cargo are now skipped in fission/fusion.
- [2026-12-08] [DONE] **Calibration gate decision.** Under the corrected model all four scenarios
  sustain; the old ALS-like collapse was largely an artifact of the compounding bug. Recorded in
  VALIDATION.md; confirmation families stay historical.
- [2026-12-08] [NOTE] **Breakage form.** Load-gated breakage uses `kCat * (load / threshold)^2`
  with a total-cargo load proxy and hard stall on broken bins; `break_threshold` default 3.
- [2026-12-08] [OPEN] **Phase 23 planning.** Activity-dependent mitochondrial transport per the
  roadmap. Plan at `.kilo/plans/1796820000000-phase23-activity-transport-plan.md`; awaiting
  approval before engine work.
- [2026-12-08] [DONE] **Phase 23.** Approved and implemented (`feat/activity-transport`): distal
  activity signal, activity docking and SNPH hold, `activity_state`/`docked_count` observables,
  dashboard parity. Extended gate: all scenarios sustain; activity is a mild distal modulator; no
  ALS-like deficit restored (accepted per the plan Q3 default).
- [2026-12-08] [DONE] **Phase 24 method hardening.** v3 confirmation (H1 unresolved, H2 supported,
  H3 zero-variance), golden gate, behavioral gap recorded, full-Sobol mechanism ranking, evidence
  lint. Branch `feat/phase24-method-hardening`.
- [2026-12-08] [NOTE] **Sobol estimator fixed.** The earlier total-effect estimator used the wrong
  hybrid and produced negative totals; corrected to Saltelli 2010 / Jansen 1999.
- [2026-12-08] [OPEN] **Stationary-pool gap.** The model reproduces velocity but not the ~62%
  stationary pool; a mid-axon SNPH docking mechanism is a future biology phase.
- [2026-12-08] [DONE] **Stationary-pool gap closed (Phase 25).** Mid-axon docking reproduces
  61.6% stationary and the snph-deletion response (90.3% motile). See CALIBRATION.md.
- [2026-12-08] [NOTE] The Phase 25 docking mechanism changes the golden fingerprints and the run
  schema (v2). Old v1 runs render `stationary_fraction` as `n/a`.
- [2026-12-08] [DONE] **Confirmation v4 capacity.** The first v4 run was truncated at the demo
  800-step cap; raised to 2500 and decoupled the Sobol budget at 800. The truncated run is not a
  result. A cap-cover test now guards the 1680-step v4 request.
- [2026-12-08] [DONE] **Seed-paired effects.** F5 mixes 310-seed and 10-seed arms; pairing now
  matches by seed, not index. Regression test added.
- [2026-12-08] [RESULT] **H1 unresolved, H5 supported.** Dual rescue does not beat release alone
  by a detectable margin; disabling docking raises ALS-like ATP by 9.7. The primary goal moves to
  H5 per the pre-registered goal-decision table.
- [2026-12-08] [DONE] **PR #25 closeout ported.** The Phase 22 ledger and tracker merge records
  are on the Phase 28 branch; PR #25 is closed as superseded after push.
- [2026-12-08] [RESOLVED] **Calibration rerun pending.** The corrected-model four-scenario gate and
  v4 are recorded; CALIBRATION.md item 4 is no longer pending.
- [2026-12-08] [RESOLVED] **Browser console and sweep performance** were already green; they stay
  closed. The Phase 28 gates re-run them.
- [2026-12-08] [OPEN] **Density deviation.** The model runs 0.50 mitochondria per lane per 10 um
  against 1.7 published (0.29x). Not addressed by Phase 28.
- [2026-12-08] [OPEN] **Phase 29 H5 scope.** Pre-register the docking x STMN2 x energy x length
  grid before any run. Per-cargo SNPH heterogeneity and a spatial docking gradient remain Phase 30
  candidates.
- [2026-12-08] [RESOLVED] **Demo copy contradicted v4.** `app.js` hardcoded "combination beat the
  single intervention"; the guided demo now uses a direct 10-seed dual-minus-release pair and says
  the combination is unresolved. UAT guards the copy.
- [2026-12-09] [RESOLVED] **H5 core scope.** H5 is supported across STMN2 at 2000 um and is
  length-dependent. At 3000 um the rescue is incomplete (4.37 ATP mean, 19/64 survival).
- [2026-12-09] [OPEN] **3000 um floor and energy context.** Handed to Phase 30A: parking desert and
  energy buffers at 3000 um.
- [2026-12-09] [OPEN] **H1 not tested.** Phase 31 owns the threshold discovery and confirmation.
- [2026-12-09] [RESOLVED] **Phase 29 length effect confounded with density.** Documented as
  provisional in README, RESULTS, and BIO_CONTEXT; constant-density rerun is Phase 32/33.
- [2026-12-09] [OPEN] **STMN2 axis structurally weak.** Phase 31 decouples basal integrity from load
  and makes recovery STMN2-dependent.
- [2026-12-09] [OPEN] **Density and fission/fusion deviations.** Phase 32 raises density to 1.7 and
  corrects event rates. Absolute ATP remains a model unit.
