# Phase 23: Activity-Dependent Mitochondrial Transport

Tier: T2 (feature to an approved plan; escalate to T3 on the second failed attempt at the same
problem). No new statistics.

Plan written before any engine change, per the roadmap gate.

## Why this phase

The queued roadmap item after Phase 22 is activity-dependent transport. The grounding references
are Kang et al. 2013 (J Cell Biol 202:351, "Kinesin-1-syntaphilin coupling mediates
activity-dependent regulation of axonal mitochondrial transport") and Chen and Sheng 2013
(Ca2+-dependent inactivation of kinesin arrests mitochondrial motion in both directions):
neuronal activity immobilizes axonal mitochondria, and the immobilization is mediated by the same
SNPH anchoring axis the model already carries.

The mesoscale mapping proposed here: synaptic firing at the distal NMJ zone drives a stochastic
activity signal; while the zone is active, anterograde mitochondria dock there with higher
probability (the SNPH-mediated activity arrest) and motor attachment is suppressed (Ca2+
inactivation). Docked mitochondria are the anchored load that Phase 22 breakage already feeds on,
so activity-dependent docking closes the loop: firing raises distal congestion, congestion raises
load-triggered breakage, and under STMN2 loss plus the SNPH brake the corrected model gains back a
mechanism that can produce a distal ATP deficit without the velocity-compounding artifact.

## Decisions taken

- Activity is a per-run scalar signal on the distal NMJ zone: a Poisson arrival at `activity_rate`,
  decaying at `activity_decay`, clamped to [0, 1]. It is telemetry-visible as `activity_state`.
- While `activity_state > 0`, an anterograde motile cargo in the demand zone docks at
  `activity_stop_prob` per tick (same path as the demand-site stop), and the SNPH anchoring bonus
  `activity_anchor_bonus` raises the anchor probability. Motor re-attachment in the active zone is
  scaled down by the activity level (Ca2+ arrest proxy).
- Four new live parameters. All other mechanics (Phase 22 breakage, SNPH release, stress) are
  unchanged; activity only modulates docking and attachment.
- The Phase 22 calibration gate is extended: the four scenarios rerun with activity on. The target
  is an ALS-like deficit under STMN2 loss plus the SNPH brake (docked pile-up + breakage cascade)
  while the baseline sustains; whether that deficit appears is the empirical question of the phase.

## Deliverables

1. **Activity signal in the engine/bio.** `internal/bio/step.go`: `activity_state` updated each
   tick (arrival at `activity_rate`, decay at `activity_decay`), and `engine.Obs.ActivityState`
   plus a `docked_count` observable (mitochondria in the active zone in the anchored state).
   Done when tests assert the state rises under arrivals, decays to zero without arrivals, and the
   observables track it.
2. **Activity-modulated docking.** In the cargo step, an anterograde cargo inside the demand zone
   docks at `activity_stop_prob * activity_state` per tick; the SNPH anchor probability gains
   `activity_anchor_bonus * activity_state`; motor re-attachment in the active zone is scaled by
   `1 - 0.5*activity_state`. Done when tests show docking rises with activity and falls with
   `activity_rate = 0`, and attachment drops in the active zone.
3. **Four new live parameters.** `activity_rate` (default 2.0 1/s), `activity_decay` (0.5 1/s),
   `activity_stop_prob` (0.05), `activity_anchor_bonus` (0.30), with specs, calibration entries
   (all `model_proxy` with the Kang/Chen-Sheng source notes), and evidence classes. Done when the
   calibration coverage test passes with the derived count.
4. **Dashboard parity.** Config controls (live), Live telemetry cards for `activity_state` and
   `docked_count`, sweep stats and CSVs carrying both, EDA metric rows, Validation tab entries,
   UAT coverage. Done when every new observable and parameter is exposed in the same milestone.
5. **Extended calibration gate.** Rerun the four scenarios x 10 seeds at 120 s with activity on
   (defaults) and record the means beside the Phase 22 baseline in VALIDATION.md. Accept when the
   baseline sustains distal ATP above 1.50; record whether the ALS-like deficit reappears and, if
   so, at what magnitude. Done when the observed table is recorded.
6. **Docs.** BIO_CONTEXT calibration table rows and evidence classes, METHODS assumption lines
   (activity is a firing proxy; Ca2+ arrest is modeled as docking and attachment suppression),
   PROGRESS/PLAN/ISSUES phase record, CALIBRATION.md gap update. Done when every number comes
   from a run or a test.

## Target files

| Path | Change |
|---|---|
| `internal/bio/params.go` | four live activity specs and typed fields |
| `internal/bio/calibration.go` | entries + evidence classes (`model_proxy`) |
| `internal/bio/step.go` | activity state, docking, attachment modulation |
| `internal/bio/module.go` | observables reset |
| `internal/engine/types.go` | `Obs.ActivityState`, `Obs.DockedCount`; telemetry fields |
| `internal/engine/telemetry.go` | metrics rows |
| `internal/bio/bio_test.go` | activity tests |
| `internal/sim/uncertainty.go`, `internal/sim/sweep.go` | `activity_state`/`docked` in stats |
| `internal/dashboard/demo.go`, `internal/dashboard/eda.go` | result fields, EDA metrics |
| `internal/dashboard/web/index.html`, `app.js` | cards, controls, CSV columns |
| `scripts/dashboard_smoke.sh`, `scripts/dashboard_uat.cjs` | presence and card checks |
| `.kilo/BIO_CONTEXT.md`, `METHODS.md`, `CALIBRATION.md`, `VALIDATION.md`, work docs | records |

## Definition of Done

- `gofmt -l .` empty; `go vet ./...` clean; `go test ./...` green; `go build ./...` green.
- New tests fail for the right reason before the implementation.
- `activity_state` and `docked_count` observable in telemetry, Live cards, sweep stats, CSVs.
- The four params live-apply in Config; Validation shows `model_proxy` with the sources.
- Extended gate table recorded; baseline sustains.
- `bash scripts/dashboard_smoke.sh` and `bash scripts/dashboard_uat.sh` green.
- Draft PR with the verification ledger.

## UAT

Run the server, then: Live tab shows the activity state and docked count cards; Config applies the
four activity params live; a run with `activity_rate = 0` shows a flat activity state and near-zero
docking; the sweep CSV header carries `activity_state` and `docked_count`; Validation shows the
`model_proxy` rows. Screenshots for the cards and controls.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Activity state | `go test ./internal/bio -run TestActivityState` | pass | TODO |
| Docking | `go test ./internal/bio -run TestActivityDocking` | pass | TODO |
| Attach modulation | `go test ./internal/bio -run TestActivityAttachment` | pass | TODO |
| Observables | `go test ./internal/bio -run TestActivityObservables` | pass | TODO |
| Extended gate | 4 scenarios x 10 seeds, 120 s, activity on | baseline > 1.50; ALS-like deficit recorded | TODO |
| Format/vet | `gofmt -l .`, `go vet ./...` | clean | TODO |
| Suite | `go test ./...`, `go build ./...` | green | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | ok | TODO |
| UAT | `bash scripts/dashboard_uat.sh` | ok | TODO |

## Out of scope

- A spatial activity field beyond the distal zone (no per-bin activity this phase).
- Force/electrical models of firing; activity is a Poisson proxy.
- Changing the Phase 22 breakage formulas or the velocity semantics.
- New validation claims; the extended gate is the only rerun.

## Open questions

- Q1 Activity scope: distal NMJ zone only (recommended) versus per demand-site signals. Recommend
  distal zone only.
- Q2 Defaults: `activity_rate` 2.0 1/s, `activity_decay` 0.5 1/s, `activity_stop_prob` 0.05,
  `activity_anchor_bonus` 0.30 (recommended; final values set by the extended gate).
- Q3 If the extended gate does not restore an ALS-like deficit, accept the recorded phenotype and
  keep activity as a mild modulator (recommended) versus a stronger activity parameterization.
- Q4 Whether `activity_state` should feed the stress field: no (recommended; keep stress sources
  unchanged).
