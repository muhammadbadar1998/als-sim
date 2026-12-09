# Simplifications

## Landed

- None yet.

## Remaining

- One SoA state type shared by the runner, module, snapshot, kymograph, and dashboard serializer.
- One seeded RNG owned by the runner; the module receives it as an argument and never allocates
  randomness.
- One `SimModule` interface for the ALS module and future modules; no dashboard-specific engine
  hooks.
- One embedded dashboard bundle; no npm, bundler, CDN, or separate asset pipeline.
- One work-doc parser that returns raw Markdown, escaped HTML, and checkbox counts for all six
  trackers.
- One sweep runner used by the dashboard job manager; no duplicate simulation loop in the HTTP
  handler.

## 2026-12-07 Demo Job

- [DONE] Replaced four synchronous scenario POSTs per run with one background demo job.
- [DONE] Comparison rows render from `state.compareRows` only; removed the direct-DOM row writer
  and the duplicate `telemetryMean` path.
- [DONE] One `normalizeFrame` boundary for kymograph frames from `/api/kymograph` and SSE.
- [DONE] Removed the redundant "Run this step" button; Start demo and Next step cover the guided
  flow.

## 2026-12-07 Validation

- [DONE] All statistics live in `internal/sim`; the browser renders server numbers and does not
  recompute confidence intervals.
- [DONE] The Validation tab reads the latest comparison and sweep state; no duplicate API or
  second copy of the results.

## 2026-12-07 Performance

- [DONE] One observable boundary: `engine.ObserveState` computes the telemetry means and jam
  density; `bio.Step` no longer duplicates that work.
- [DONE] The cargo step reuses the current bin index instead of recomputing it.
- [DONE] `clear` replaces the manual occupancy loop.

## 2026-12-07 Persistence

- [DONE] One `RunStore` owns saves, list, load, delete, and raw CSV. The sweep and demo managers
  call it after completion; no duplicate persistence paths.
- [DONE] The Runs tab reuses the existing comparison and phase-map renderers for saved records.

## 2026-12-07 Motor Kinetics

- [DONE] One `Attached` flag covers attached, detached, anchored, and jammed lifecycle endings.
- [DONE] The motor cost and attachment stay in the existing cargo loop; there is no second motor
  SoA.

## 2026-12-07 Stress Field

- [DONE] One per-bin scalar, one temp buffer, and one mean observable; no separate calcium and ROS
  fields.
- [DONE] Track and mitochondrial damage reuse the existing `updateTracks` and cargo loop.

## 2026-12-07 Fission and Fusion

- [DONE] One `Size` field and one pass handle fission and fusion; no separate mitochondrial
  subpopulation structure.
- [DONE] The merge uses swap-and-pop and the split appends within the preallocated capacity.

## 2026-12-08 Mid-axon Docking

- [DONE] One two-state hazard reuses `Cargo.State` and `Cargo.Timer`; no new per-cargo field and
  no separate docking queue.
- [DONE] The observable is derived in `ObserveState`; no stored duplicate in `Observables`.

## 2026-12-08 Phase 28 Record Truth-Up

- [DONE] No code simplification. Phase 28 is docs, About copy, and saved-run evidence only.
- [DONE] The README now points to the current plan and keeps historical model numbers in labeled
  sections instead of presenting them as current.

## 2026-12-08 Phase 28.9 Demo Readiness

- [DONE] Removed the hardcoded combination-win branch in `buildTakeaway`; the direct paired effect
  now carries the decision and the unresolved caveat.
- [DONE] No new state or helper; the pair is one entry in the existing comparison pair list.

## 2026-12-09 Phase 29 Scope Grid

- [DONE] One reusable scope-grid contract covers the Stage A builder, effects, MDEs, decisions,
  CSV, and Markdown. Later stages add a builder, not a second reporting path.
- [DONE] No new runtime state; the experiment uses the existing demo job runner and saved-run store.

## 2026-12-09 Phase 30 Validity Foundation

- [DONE] One embedded target table serves the API and UI. No duplicate target list in JavaScript.
- [DONE] Observed values are omitted until a validation run exists, rather than adding placeholder
  numbers.
