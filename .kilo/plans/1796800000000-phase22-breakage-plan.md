# Phase 22: Discrete Load-Threshold Microtubule Breakage

Tier: T2 (feature to an approved plan; escalation to T3 on the second failed attempt at the same
problem). No T3 statistics in this phase; the previous phase shipped the analysis v2 machinery.

Plan written before any engine change, per the roadmap gate.

## Why this phase

The queued roadmap item is discrete segment-level microtubule breakage, grounded in the calibration
reference `github.com/Archie-G/cytosim_MT_breaking`. In that reference, a fiber breaks at the
segment with the highest local load when that load exceeds a per-segment `breaking_threshold`
(reference example: 50 pN), via a probability check. The current model instead breaks bins at a
flat stochastic rate (`track_catastrophe`) regardless of local conditions.

The mesoscale mapping proposed here: a bin's track breaks when the local cargo load at that bin
(`Occupancy[lane*bins+bin]`) meets or exceeds a `break_threshold` (cargo per bin), and the break
rate scales with how far the load sits above the threshold. STMN2 still scales the base damage
rate, so low STMN2 makes load-triggered breakage more likely. This makes the two intervention axes
interact concretely: SNPH anchoring parks cargo and raises occupancy, which now nucleates discrete
track breaks; STMN2 loss lowers the resilience of the same tracks. The phase adds the primary
observable the reference reports, the count of break events, plus the broken-bin fraction.

## Decisions taken

- Breakage is load-gated and probabilistic: a bin is eligible to break only when its occupancy is
  at least `break_threshold`, and the per-bin break rate is the existing STMN2-scaled catastrophe
  rate multiplied by the occupancy excess above threshold (minimum 1 at threshold).
- No new force field. Occupancy is the load proxy, already present in the SoA fields and measured
  per lane and bin, so there is no new state.
- Repair stays as today (probabilistic at `track_repair * STMN2`; a repaired bin is set to 0.45
  integrity, above the break threshold, which gives hysteresis without a new parameter).
- One new live parameter, `break_threshold`, with the default chosen by a calibration gate so the
  baseline still sustains distal ATP above 1.50 at 120 s.

## Deliverables

1. **Load-gated breakage in `updateTracks`.** `internal/bio/step.go`: a bin breaks only when
   `s.Fields.Occupancy[i] >= break_threshold`; the break rate is
   `kCat * max(1, occupancy - break_threshold + 1)`, keeping `kCat = track_catastrophe * (1 + 2*(1-stmn2))`.
   Done when unit tests show: no break below threshold, break events above threshold scale with
   excess load, STMN2 scaling still applies, and a fixed seed reproduces the same event count.
2. **Parameter `break_threshold`.** `internal/bio/params.go` spec (live, min 1, max 64, step 1),
   `calibration.go` entry with evidence class `model_proxy`, source note citing the reference's
   threshold concept. Default set by the calibration gate (starting candidate 5 cargo per bin).
   Done when the spec, calibration entry, and calibration test all pass with the count derived as
   in the refinement phase (no literal counts).
3. **Observables.** `break_events` (cumulative uint64, telemetry metric) and `break_fraction`
   (mean broken-bin fraction across lanes) in `engine.Obs`, telemetry rows, the Live stat cards,
   sweep stats, and both raw CSVs. Done when a test asserts both values move from zero with
   load-triggered breakage and stay zero with no qualifying occupancy.
4. **Dashboard parity.** Config control (live apply) for `break_threshold`; Live stat card for
   break events; break fraction in sweep stats and CSV; Validation tab entry; UAT coverage of the
   card and control. Done when the dashboard exposes every new observable and parameter in the
   same milestone, per the Dashboard-First parity rule.
5. **Calibration gate.** Rerun the four-scenario 10-seed comparison (Healthy, ALS-like, Release,
   Dual rescue; seeds 1 to 10; 120 s) under the new breakage. Accept when the Healthy mean distal
   ATP stays above 1.50 at the chosen `break_threshold`; otherwise lower the threshold budget by
   raising the default and rerun once. Record the observed values beside the Phase 21 numbers.
6. **Docs.** BIO_CONTEXT calibration table row, METHODS assumption (occupancy is the load proxy
   for tension; breakage is load-gated, not a flat rate), PROGRESS/PLAN/ISSUES phase record.
   Done when every documented number comes from a run or a test.

## Target files

| Path | Change |
|---|---|
| `internal/bio/step.go` | `updateTracks` load-gated breakage, break event counter |
| `internal/bio/params.go` | `break_threshold` spec (live) |
| `internal/bio/calibration.go` | entry + evidence class `model_proxy` |
| `internal/engine/types.go` | `Obs.BreakEvents`, `Obs.BreakFraction`; telemetry metrics |
| `internal/engine/telemetry.go` | break metrics rows, Live stat card data |
| `internal/bio/module.go` | init/reset of the new observables |
| `internal/bio/bio_test.go` | threshold gating, excess-load scaling, determinism, observables |
| `internal/dashboard/web/index.html` | Live stat card, Config control, Validation entry |
| `internal/dashboard/web/app.js` | card/control wiring, CSV headers |
| `scripts/dashboard_smoke.sh` | break metrics presence |
| `scripts/dashboard_uat.cjs` | card and control coverage |
| `internal/bio/calibration_test.go` | derived count covers the new parameter |
| `.kilo/BIO_CONTEXT.md` | calibration table row, evidence class |
| `METHODS.md` | load-proxy assumption |
| `.kilo/work/{PROGRESS,PLAN,ISSUES}.md` | phase record |

## Definition of Done

- `gofmt -l .` empty; `go vet ./...` clean; `go test ./...` green; `go build ./...` green.
- New tests fail for the right reason before the implementation (mutation-adjacent guards).
- `break_fraction` and `break_events` observable in telemetry, Live cards, sweep stats, CSVs.
- `break_threshold` live-applies in Config and Validation shows the `model_proxy` class.
- Calibration gate row recorded with the 10-seed means; baseline sustains.
- `scripts/dashboard_smoke.sh` and `scripts/dashboard_uat.sh` green.
- Draft PR with the verification ledger.

## UAT

Run the server, then:
- Live tab: break-events card increments during a jam-heavy run; break-fraction card non-zero
  with high `snph_anchor`; both at zero in a short sparse run.
- Config: `break_threshold` control live-applies and the sweep CSV header carries
  `break_fraction`.
- Validation: the `break_threshold` row shows evidence class `model_proxy`.
- Screenshots for the Live cards and the Config control.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Gating test | `go test ./internal/bio -run TestBreakThresholdGating` | pass | pass (0.01s) |
| Scaling test | `go test ./internal/bio -run TestBreakExcessLoadScaling` | pass | pass (0.02s) |
| Determinism | `go test ./internal/bio -run TestBreakDeterminism` | pass | pass (0.01s) |
| Observables | `go test ./internal/bio -run TestBreakObservables` | pass | pass (0.01s) |
| Calibration gate | 4-scenario 10-seed run (seeds 1-10, 120 s) | Healthy mean ATP > 1.50 | all sustain: Healthy 13.48, ALS-like 10.91, Release 13.09, Dual rescue 15.41 |
| Format/vet | `gofmt -l .`, `go vet ./...` | clean | clean |
| Suite | `go test ./...`, `go build ./...` | green | green |
| Smoke | `bash scripts/dashboard_smoke.sh` | ok | `dashboard smoke: ok` |
| UAT | `bash scripts/dashboard_uat.sh` | ok | `dashboard uat: ok` |

## Out of scope

- Activity-dependent transport (deferred per the refinement plan).
- Real tension forces in pN; the load proxy is occupancy, and the reference threshold value is
  not converted to cargo counts.
- Removing `track_catastrophe`; it stays as the base damage rate.
- New validation claims; this phase changes the track model, so only the calibration gate and
  the existing experiment set are rerun.

## Open questions

- Q1 Break eligibility: occupancy at or above `break_threshold` (recommended, reference-faithful)
  versus integrity below a break threshold. Recommend occupancy.
- Q2 Default `break_threshold`: chosen by the calibration gate so the baseline sustains
  (recommended; starting candidate 5 cargo per bin).
- Q3 Rate scaling: gate the existing STMN2-scaled catastrophe rate (recommended) versus a new
  `break_prob` parameter. Recommend gating the existing rate.
- Q4 Probabilistic vs deterministic break at threshold: probabilistic via the seeded RNG
  (recommended, matches the reference probability check).
