# Plan: Phase 12a Explicit Motor Kinetics

**Program context:** Phase 11 persistence is merged. This is the first of three new-biology
mechanisms the user requested: 12a explicit motor kinetics, 12b calcium and ROS stress, and 12c
mitochondrial fission and fusion. They cannot be one vertical slice because each changes the
state, parameters, observables, validation run, and dashboard contract. 12a is first because it
extends the existing transport path and closes the loop between motor work and ATP starvation.

**Tier:** T3 for the mechanism design, T2 for implementation. Escalation trigger: a calibration
shift that makes the 120 s baseline collapse, or a determinism/race failure in the new cargo field.

**Branch:** `feat/motor-kinetics`, created from updated `main`. `main` stays merge-only. Open a
Draft PR.

## Goal

Make the implicit kinesin and dynein motors explicit enough to measure motor attachment,
detachment, and ATP cost, without changing the STMN2 or SNPH axes or forking the runner. A motor
that cannot work because the local ATP is gone should detach and wait, which feeds back into the
same energy-starvation hypothesis the project exists to test.

## What changes

- A mitochondrion has an explicit attached or detached motor state.
- An attached moving mitochondrion consumes ATP from its local bin.
- A broken track increases the chance of detachment.
- A detached mitochondrion waits, then reattaches.
- The dashboard reports the attachment fraction and cumulative motor ATP use.
- The comparison, phase-map data, raw CSV, validation record, and README include the new readings.

## What does not change

- STMN2 and SNPH remain the sweep axes.
- The 120 s calibration window, geometry defaults, and fixed timestep stay the same.
- The ATP survival threshold and NMJ demand definitions stay the same.
- The phase map still colors by distal ATP or survival probability. Motor readings are additional
  columns, not a new phase-map axis.
- No calcium, ROS, fission, or fusion code in this phase.

## Mechanism design

### Parameters

Add three live parameters to `internal/bio/params.go` and `ParamSpecs`:

| Key | Label | Default | Range | Unit | Meaning |
|---|---|---:|---|---|---|
| `motor_attach` | Motor attachment rate | 1.2 | 0.1 to 10 | 1/s | Rate at which a detached motor rejoins. |
| `motor_detach` | Motor detachment rate | 0.6 | 0 to 10 | 1/s | Baseline detachment rate, applied strongly at broken tracks. |
| `motor_atp_cost` | Motor ATP cost | 0.02 | 0 to 1 | ATP/s | ATP consumed by one attached moving cargo. |

These are model calibration targets, not measured biology. The attachment and detachment targets
come from the motor pausing regimes already described in the bio context. The ATP cost is an
aggregate per-cargo rate informed by kinesin ATP hydrolysis, not a per-step molecular count.

### State

Add one per-cargo flag:

```go
Attached []uint8
```

in `engine.CargoSoA` and `engine.Cargo`. It is `1` when a motor is attached and `0` when the cargo is
anchored or detached.

Update every cargo lifecycle path:

- `NewState` allocates the slice with the existing cargo capacity.
- `AddCargo` appends the flag.
- `RemoveCargo` swaps and pops it.
- `Clone` copies it.
- `Signature` hashes it.
- `Module.Init` sets moving cargo to attached and anchored cargo to detached.
- `spawnFresh` creates attached anterograde cargo.
- Release from SNPH anchoring sets the cargo attached.
- Reaching the NMJ or the soma resets the flag appropriately.

### One tick

For moving cargo only:

1. If detached, decrement the timer and reattach with probability `motor_attach * dt`. A detached
   cargo does not move and does not consume motor ATP this tick.
2. If attached, consume `motor_atp_cost * dt` from the local ATP bin. If the bin cannot pay, set the
   bin to zero, detach, and start a short wait.
3. At a broken track, detach with probability `motor_detach * dt` and start a short wait. This
   replaces the old fixed `0.5 * dt` jam chance at breaks. Occupancy stalls remain unchanged.
4. Attached cargo runs the existing speed, pause, occupancy, and endpoint logic.

Anchored cargo stays detached and does not consume motor ATP. The existing `CargoJammed` state stays
available for occupancy stalls; it also ends detached so the cargo must reattach.

### Observables

Add two observables to `engine.Observables` and `engine.Telemetry`:

- `MotorATP`: cumulative ATP consumed by motors in the run, in ATP.
- `AttachedFraction`: attached cargo divided by total cargo, in `[0, 1]`.

`engine.ObserveState` computes the attachment fraction. `bio.Step` accumulates `MotorATP`. Add the
matching metrics `motor_atp` and `motor_attach`.

### Data path

Add `MotorATP` and `AttachedFraction` to:

- `sim.Sample`, `sim.CellStats` (mean and sample SD).
- `sim.SweepCell` top-level means.
- `sim.SweepRun` raw rows.
- Sweep summary CSV and per-run CSV.
- `dashboard.DemoResult` and the demo summary path.
- The saved-run raw CSV.
- The comparison table, phase-map data table, and Live stat cards.
- The Validation reproducibility table.

The existing content hash covers the new summary fields automatically. No schema version bump is
needed because the fields are additive and the persistence phase has no deployed records.

## Calibration and validation

Add the three parameters to `internal/bio/calibration.go` with source notes and `Validated: false`.
Update `.kilo/BIO_CONTEXT.md` with the same defaults, ranges, and the explicit statement that they
are calibration targets.

Because the model changes, re-run:

1. A 5 by 5 grid with 10 replicates, 120 s, 800 mitochondria, seed 7.
2. A 10-seed comparison of the four presets at 120 s.

Update `VALIDATION.md` and the README validation table with the new observed values. The old
validation numbers are for the previous model and must not be presented as current.

The acceptance for the mechanism is not a particular survival pattern. It is that the mechanism is
visible, measurable, deterministic, and documented. If the baseline or release result changes, record
it as an observed model change.

## Deliverables

1. **Engine state and telemetry**
   - `Attached` in the cargo SoA and all lifecycle paths.
   - `MotorATP` and `AttachedFraction` in observables, telemetry, and metrics.
   - Signature and clone coverage.
   - Unit tests for clone, swap-and-pop, and signature sensitivity.

2. **Bio mechanism**
   - Three parameters, specs, typed fields, and `SetParams` wiring.
   - Attachment, detachment, ATP cost, and reattachment in `Step`.
   - Init and spawn attached-state coverage.
   - Tests for motor ATP accumulation, attachment bounds, forced detachment at broken tracks,
     determinism, and zero allocations.
   - Calibration entries and bio-context update.

3. **Statistics and exports**
   - Sample, stats, sweep cell, raw run, summary CSV, per-run CSV.
   - Demo result, comparison CSV, saved-run raw CSV.
   - Tests for the new means and SDs.

4. **Dashboard**
   - Live stat cards for motor attachment and motor ATP use.
   - Comparison columns with n, ATP interval, survival, motor ATP, attachment fraction, and verdict.
   - Phase-map data columns for the new readings.
   - Validation reproducibility columns.
   - Runs detail columns.
   - CSV headers updated.
   - Empty, loading, and error states unchanged.

5. **Validation and documentation**
   - Fresh 5x5x10 sweep and 10-seed comparison.
   - `VALIDATION.md` and README updated with observed numbers and the new mechanism.
   - `.kilo/BIO_CONTEXT.md` calibration table updated.
   - Six work trackers appended.
   - README explains the motor mechanism in the same plain-language style as the existing model.

## Target files

| Path | Change |
|---|---|
| `internal/engine/types.go` | `Attached` cargo field, observables, telemetry fields. |
| `internal/engine/state.go` | Allocate, append, swap-pop, clone, and signature coverage. |
| `internal/engine/telemetry.go` | Attachment fraction and motor ATP metrics. |
| `internal/bio/params.go` | Three keys, typed fields, specs, `SetParams`. |
| `internal/bio/calibration.go` | Three calibration entries. |
| `internal/bio/module.go` | Init attached states and motor accumulators. |
| `internal/bio/step.go` | Attachment, ATP cost, detachment, reattachment. |
| `internal/bio/*_test.go` | Motor mechanism, bounds, determinism, allocations. |
| `internal/sim/uncertainty.go` | Sample and cell stats fields and summaries. |
| `internal/sim/sweep.go` | Cell means and raw-run fields. |
| `internal/dashboard/demo.go` | Result fields and sample conversion. |
| `internal/dashboard/sweep.go` | CSV columns. |
| `internal/dashboard/runstore.go` | Raw CSV columns. |
| `internal/dashboard/web/index.html` | Stat cards and table headers. |
| `internal/dashboard/web/app.js` | Telemetry, comparison, phase data, validation, runs. |
| `internal/dashboard/web/styles.css` | Stat row fit if needed. |
| `.kilo/BIO_CONTEXT.md` | Motor calibration table rows. |
| `README.md`, `VALIDATION.md` | Mechanism description and fresh observations. |
| `.kilo/work/*.md` | Append-only phase record. |

## Definition of Done

- [ ] `Attached` is present in every cargo lifecycle path and in the signature.
- [ ] Three parameters appear in the dashboard config and calibration table.
- [ ] Motor attachment and motor ATP use appear in Live, the comparison, the phase data, the
      Validation tab, and the runs detail.
- [ ] All CSVs include the new readings.
- [ ] Motor ATP accumulates and attachment stays in `[0, 1]`.
- [ ] A forced broken track with `motor_attach = 0` detaches an attached cargo deterministically.
- [ ] The existing determinism, zero-allocation, race, and store tests pass.
- [ ] A fresh 5x5x10 sweep and 10-seed comparison are recorded.
- [ ] `VALIDATION.md`, README, BIO_CONTEXT, and the six work trackers are updated.
- [ ] `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...`, build, verify, smoke,
      and UAT pass.

## UAT and verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Engine lifecycle | `go test ./internal/engine` | clone, swap-pop, signature | TODO |
| Motor mechanism | `go test ./internal/bio -run TestMotor` | ATP, bounds, forced detach | TODO |
| Determinism | `go test ./internal/bio -run TestDeterminism` | identical signatures | TODO |
| Allocations | `go test ./internal/bio -run TestStepAllocatesNothing` | 0 allocs | TODO |
| Statistics | `go test ./internal/sim` | new means and SDs | TODO |
| Persistence | `go test ./internal/dashboard` | new CSV headers and store | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| Browser UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | TODO |
| Fresh sweep | API 5x5x10, seed 7 | completes, values recorded | TODO |
| Fresh comparison | API 4 scenarios x 10 seeds | summaries recorded | TODO |

Manual check:

1. Start the server and run the guided demo.
2. Confirm the two new stat cards update.
3. Run the key comparison and confirm the new columns and CSV.
4. Run the phase map and confirm the new data columns.
5. Load a saved run and confirm the new detail columns.
6. Repeat at 390 px width and confirm no overflow.

## Out of scope

- Calcium or ROS stress. This is 12b.
- Mitochondrial fission or fusion. This is 12c.
- Changes to STMN2, SNPH, NMJ demand, or the 120 s window.
- New phase-map axes or new sweep dimensions.
- Clinical claims or external biological validation.

## Open questions with recommended defaults

1. ATP cost unit: per attached cargo per second, deducted from the local bin. Recommended: yes.
2. Detachment at broken tracks: replace the old fixed jam chance with `motor_detach`. Recommended:
   yes; keep occupancy stalls.
3. Defaults: attach 1.2 1/s, detach 0.6 1/s, ATP cost 0.02 ATP/s. Recommended: yes, then validate.
4. `Attached` in `CargoSoA`: recommended rather than a separate motor SoA, because the motor is a
   property of the cargo.
5. Validation window: keep 120 s and re-run the same 5x5x10 and 10-seed comparison. Recommended:
   yes, so the before and after are comparable.

## Ordered implementation tasks

1. Sync `main` and use `feat/motor-kinetics`.
2. Add the cargo flag and telemetry fields; update state lifecycle and signature tests.
3. Add the parameters, specs, calibration entries, init, spawn, and Step dynamics.
4. Add bio tests for ATP cost, bounds, forced detachment, determinism, and allocations.
5. Extend the statistics, sweep, demo, and store CSV paths.
6. Update the dashboard stat cards, comparison, phase data, validation, and runs columns.
7. Run a fresh 5x5x10 sweep and 10-seed comparison; update VALIDATION.md and README.
8. Update BIO_CONTEXT and the six work trackers.
9. Run the full gate and UAT; open the Draft PR.

## Next phases

- **12b Calcium and ROS stress:** upstream stress field, damage and clearance, dose response.
- **12c Mitochondrial fission and fusion:** size and health subpopulations, fusion rescue, fission
  damage, recycling.

Each gets its own plan, branch, validation run, and Draft PR after 12a is merged.
