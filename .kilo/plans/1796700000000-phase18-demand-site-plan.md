# Phase 18 Plan: Demand-Site Mitochondrial Halting and Restart

**Tier:** T3 design (this plan), T2 implementation. Escalate to T3 if determinism or the
SoA layout is challenged during implementation.

**Status:** Awaiting approval. No production code before approval.

## Hypothesis

Mitochondria stop near the distal demand site with a probability and restart at a rate, rather
than only being parked by SNPH. Adding demand-site halting (`ps`) and restart (`kw`) tests a
sharper question than Phase 13 did: when SNPH anchoring is high, does physiological
demand-site delivery still place working mitochondria at the NMJ, or does anchoring dominate?

This is a named literature mechanism: `lenafabr/mitofusion` uses a demand-site stopping
probability `ps`, a restart rate `kw`, and a health decay `kd`. It is listed in
`.kilo/BIO_CONTEXT.md` as a calibration-only reference, so no code is imported.

Why this mechanism, in order of evidence:

1. Fission/fusion and track integrity are the strongest non-bookkeeping effects in the current
   screens. A delivery-timing mechanism is the missing piece between them.
2. Ablation showed the only one-sided delta is disabling fission/fusion in Healthy. Whether
   halting/restart changes that is a direct test.
3. It separates two visually identical states, SNPH-anchored cargo and demand-stopped cargo,
   which the dashboard currently cannot distinguish.

## Deliverables

1. New live parameters `demand_stop_prob` (`ps`, fraction, default 0.30) and
   `demand_restart` (`kw`, 1/s, default 0.05), both `model_proxy` until a published value and
   unit is recorded. Done when they appear in `/api/params`, the Config tab, presets, and the
   calibration table.
2. Per-cargo stop/restart state in the existing SoA layout, no new per-entity pointers.
   Done when `go test ./internal/engine` still proves flat state and zero-alloc steps.
3. Demand region near the distal end, defined by `demand_zone_um` (default 100 um) and applied
   only to anterograde cargo. Done when a unit test shows stopping probability rises only
   inside the zone.
4. New observables: demand-stopped fraction and demand-stopped mitochondria at the distal bin.
   Done when they appear in telemetry, stats, CSV, the Runs store, and the Live stat cards.
5. Determinism: identical config and seed produce identical signatures with the new mechanism.
   Done when the determinism test hashes match across two runs.
6. Dashboard parity: parameters, observables, and one Explore comparison are exposed in the same
   milestone. Done when UAT clicks them.

## Target files

| Path | Change |
|---|---|
| `internal/engine/state.go` | Add `CargoStopped []uint8`, `CargoRestartTimer []float32`, demand-zone helpers |
| `internal/engine/params.go` | Add specs for `demand_stop_prob`, `demand_restart`, `demand_zone_um` |
| `internal/bio/step.go` | Apply halting and restart to anterograde cargo inside the demand zone |
| `internal/bio/observe.go` | Compute demand-stopped counts and fractions |
| `internal/bio/params.go` | Defaults and keys |
| `internal/bio/calibration.go` | Evidence class `model_proxy` for the three keys |
| `internal/sim/sweep.go`, `uncertainty.go` | Carry the new observables through stats and CSV |
| `internal/dashboard/demo.go`, `runstore.go` | Extend result rows and CSVs |
| `internal/dashboard/web/*` | Stat cards, config rows, Explore comparison, About tab text |
| `scripts/dashboard_smoke.sh`, `dashboard_uat.cjs` | Cover the new parameters and observables |
| `README.md`, `VALIDATION.md`, `.kilo/work/*` | Record observed results |

## Test strategy (write first)

- `TestDemandStopOnlyInsideZone`: cargo outside the zone never stops from `ps`; inside, the
  rate matches `ps` within Monte Carlo tolerance over many trials.
- `TestDemandRestartRate`: stopped cargo restarts at `kw`; mean stop duration is `1/kw` within
  tolerance.
- `TestDemandDeterminism`: same seed and config, identical state hash after 1000 ticks.
- `TestDemandObservables`: stopped fraction and distal stopped count match a hand-built state.
- `TestDemandAblation`: with `ps` 0 the Explore ablation reproduces the pre-Phase 18 Healthy
  mean within its interval; with `ps` high, distal ATP changes monotonically in a smoke run.
- Mutation check for each new guard per the AGENTS.md verification protocol.

## Definition of Done

- [ ] `PS_OFF` (ps = 0) reproduces the current 10-seed comparison within interval: Healthy 1.770,
      ALS-like 1.060, Release 1.409, Dual rescue 2.846 ATP.
- [ ] `PS_ON` default run recorded with group means, intervals, and survival.
- [ ] Determinism, race, build, format, vet, and `scripts/verify.sh` pass.
- [ ] Dashboard smoke and UAT pass with the new controls and observables.
- [ ] VALIDATION records both the reproduction and the new-mechanism run, with intervals.
- [ ] No parameter default changed except the three new keys.

## UAT

```bash
bash scripts/verify.sh
go run ./cmd/als-sim -addr 127.0.0.1:8080
bash scripts/dashboard_smoke.sh
bash scripts/dashboard_uat.sh
```

Browser states to check: Config shows the three keys and applies them; Live shows stopped
fraction; ablation with `ps` 0 matches the recorded baseline; Explore shows the new comparison;
Runs reloads a run that contains the new columns.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Parameters exposed | `curl -fsS localhost:8080/api/params` | three keys present | TODO |
| Stop only in zone | `go test ./internal/bio -run TestDemandStopOnlyInsideZone` | pass | TODO |
| Restart rate | `go test ./internal/bio -run TestDemandRestartRate` | pass | TODO |
| Determinism | `go test ./internal/bio -run TestDemandDeterminism` | pass | TODO |
| Observables | `go test ./internal/bio -run TestDemandObservables` | pass | TODO |
| Baseline reproduction | 10-seed comparison, ps = 0 | means match within CI | TODO |
| New mechanism run | 10-seed comparison, ps = 0.30 | recorded | TODO |
| Gates | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Dashboard | smoke + UAT | both ok | TODO |

## Out of scope

- No retuning of existing defaults.
- No two-dimensional demand sweep; one comparison plus the existing phase map is enough.
- No new UI tab; extend existing cards and tables.
- No clinical claim.

## Open questions

1. Zone definition: fixed `demand_zone_um` (recommended, simple, visible) or a fraction of axon
   length?
2. Should demand halting compete with SNPH anchoring in the same tick with SNPH winning
   (recommended) or be independent draws?
3. Should the default `ps` be 0 until Phase 19 calibration (recommended for a strict
   reproduction gate) or 0.30 to show the mechanism immediately?

Recommended defaults: fixed 100 um zone, SNPH wins ties, and `ps` default 0.30 with a recorded
`ps = 0` reproduction run, so the dashboard shows the mechanism while the baseline claim is still
verifiable.

## Amendment 2026-12-08: probe result, defaults, and presentation

The Phase 18 probe (5 seeds, 120 s) found that demand-site parking beyond about 20 um from
the synapse starves the terminal, while 5 to 20 um is neutral. The ATP decay length is about
16 um. This changes two defaults:

- `demand_zone_um` default becomes 15 (one decay length), not 100. A 100 um zone is retained as
  the "parking desert" comparison condition.
- The reproduction gate stays: `ps = 0` must match the recorded 10-seed means.

Known-ness and scoring for this result are recorded in `VALIDATION.md` under "Is this known,
and how much does it count?". Verdict: real within the model (5/5), substantial for the
project (3/5), novel as science (1/5), overall 2/5. It is a design constraint, not a
breakthrough.

### Presentation and communication workstream

Goal: the same build works for a lay audience in 5 minutes and for an expert in 20, without
fabricating anything.

1. One-sentence story, lay: "A nerve cell's batteries must be parked close to the synapse,
   because energy cannot travel far inside the cell." Expert: "Reaction-diffusion of ATP bounds
   the useful anchoring distance; the model quantifies that bound and tests SNPH/STMN2
   interactions against it."
2. Demo script v3: four beats, one visual each. Beat 1 live axon, beat 2 ALS-like collapse,
   beat 3 release-only result, beat 4 combination result. Every number on screen must be one
   the audience can point at in a table.
3. Visual cleanup: consistent units and labels, one accent color per meaning (ATP, integrity,
   jam), axis labels on the kymograph and heatmap, and a legend for evidence classes. No new
   chart without an empty, loading, and error state.
4. Lay/expert toggle for the About page copy: plain-language paragraph plus the technical
   paragraph, same claims.
5. Presentation gate: record a 5-minute click-through in the UAT script and screenshot each
   beat; do not claim a demo passed without that evidence.

Recommended next implementation order: dashboard parity for Phase 18 (parameters,
observables, stats, CSV, stat cards), then the presentation workstream, then the ablation run
that tests the horizon prediction inside the dashboard.
