# Abstractions

## Extracted (keep these boundaries)

- `engine.State`: flat SoA storage for geometry, cargo, tracks, ATP fields, and observables. No
  per-entity heap pointers.
- `engine.RNG`: the sole randomness source, with serializable ChaCha8 state for snapshots.
- `engine.SimModule`: the module contract (`ParamSpecs`, `DefaultParams`, `Params`, `SetParams`,
  `NewState`, `Init`, `Step`, `Observe`, `Snapshot`, `Restore`).
- `engine.Runner`: the only mutation path for time, play/pause, speed, telemetry history, and the
  kymograph ring. Read paths use a read lock.
- `engine.KymoRing`: fixed-size ring of `Lanes x Bins` occupancy codes.
- `sim.SweepRunner`: deterministic per-cell seeds and bounded concurrency.
- `dashboard.WorkDoc`: one parsed tracker document (raw Markdown, escaped HTML, checkbox counts,
  mtime, error).

## Proposed

- `engine.ParamSpec`: key, label, group, kind, default, range, options, apply mode, and unit. The
  dashboard and the engine share it.
- `engine.Telemetry`: one named-observable snapshot used by SSE, charts, and CSV.
- `dashboard.StreamEvent`: typed SSE payload (`status`, `telemetry`, `frame`, `kymo`, `sweep`).
- `sim.Preset`: typed parameter bundle with A/B variants and a stable JSON shape.

## 2026-12-07 Demo Job

- [ADDED] `dashboard.DemoManager`: single-active-job owner with `Start`, `Get`, `Busy`, `Active`,
  and `Shutdown`.
- [ADDED] `dashboard.DemoJob`: request steps, chunked runner loop, pacing, cancel, progress
  subscribers, and a JSON-safe snapshot.
- [ADDED] `normalizeFrame`: browser boundary that accepts base64 or numeric byte payloads for
  kymograph `codes` and `tracks`.

## 2026-12-07 Validation

- [ADDED] `sim.CellStats`, `sim.PairedStats`, and `sim.BoundaryPoint`: shared uncertainty
  contracts for the sweep, demo, API, and UI.
- [ADDED] `dashboard.DemoSummary` and `dashboard.PairedEffect`: grouped scenario summaries and
  paired effects.
- [ADDED] `bio.CalibrationEntry`: static calibration metadata keyed by parameter.

## 2026-12-07 Performance

- [ADDED] Benchmarks as performance contracts: `BenchmarkStep800`, `BenchmarkObserve800`,
  `BenchmarkRunCell120s`, `BenchmarkKymoFrameJSON`, and `BenchmarkTelemetryJSON`.
- [DONE] `engine.ObserveState` is the single telemetry observable boundary. `bio.Step` owns the
  dynamics; the runner and sweep observe at their cadence.

## 2026-12-07 Persistence

- [ADDED] `dashboard.RunStore`: dependency-free local record store with `SavedRun`, `RunSummary`,
  atomic directory writes, content and raw hashes, and schema migration.
- [ADDED] `POST /api/runs/{id}/replay`: replays a stored sweep config or comparison steps.

## 2026-12-07 Motor Kinetics

- [ADDED] `Attached` cargo field and `MotorATP` and `AttachedFraction` observables as the motor
  state contract.
- [ADDED] `motor_attach`, `motor_detach`, and `motor_atp_cost` as live calibration parameters.

## 2026-12-07 Stress Field

- [ADDED] `FieldSoA.Stress` and `MeanStress` as the stress contract.
- [ADDED] Five stress parameters as live calibration targets.

## 2026-12-07 Fission and Fusion

- [ADDED] `CargoSoA.Size`, `MeanSize`, `Fused`, and `Fissioned` as the fission and fusion contract.
- [ADDED] Six fission and fusion parameters as live calibration targets.

## 2026-12-08 Mid-axon Docking

- [ADDED] `snph_dock_rate` as a live `model_proxy` parameter and the mid-axon docking hazard.
- [ADDED] `stationary_fraction` as the per-cargo stationary-pool observable, distinct from the
  per-bin `jam_density`.
- [ADDED] The F5 docking-ablation family and the seed-matched paired-effect contract; F1 now
  covers both single interventions.

## 2026-12-08 Phase 27 Hardening

- [ADDED] `internal/version` as the single build identity contract; the dashboard version reads it.
- [ADDED] `.github/workflows/ci.yml` as the remote gate mirroring `scripts/verify.sh` plus the
  probe suite.

## 2026-12-08 Phase 28 Record Truth-Up

- [DONE] Docs now use era labels: current claims are v4 plus the Phase 28 rebaseline; earlier
  sections are historical. No new runtime boundary was introduced.
- [DONE] `.kilo/BIO_CONTEXT.md` dashboard contract now names the seven tabs and the current
  parameter surface.
- [OPEN] Phase 29 adds a dock-grid experiment and a run-store kind; that contract is not yet
  implemented.

## 2026-12-08 Phase 28.9 Demo Readiness

- [ADDED] The comparison contract now exposes a direct `Dual rescue - Release the brake` paired
  effect, so the guided demo can decide the combination question without inferring it from two
  ALS-like contrasts.

## 2026-12-09 Phase 29 Scope Grid

- [ADDED] `ScopeGridRequest`, `ScopeResult`, `ScopeCell`, and `ScopeEffect` as the pre-registered
  contrast-grid contract; Stage A (`h5-core`) is the first builder. The run store kind is
  `scope-grid`, schema v3.

## 2026-12-09 Phase 30 Validity Foundation

- [ADDED] `bio.ValidationTarget` and embedded `validation_targets.csv` as the external-phenotype
  contract. `GET /api/validation` serves the rows; the Validation tab renders them with observed
  values marked `not measured` until a validation panel exists.
- [ADDED] `ASSUMPTIONS.md` and `MODEL_CARD.md` as the assumption and unit-contract boundary.
