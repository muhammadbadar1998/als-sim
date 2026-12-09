# Optimizations

## Open

- **Zero-allocation runner hot path.** `Advance` and the biology `Step` should avoid per-tick
  allocations. Reuse scratch slices for ATP diffusion and kymograph code rows; preallocate cargo
  capacity.
- **Kymograph ring buffer.** Keep a fixed-size ring of `Lanes x Bins` `uint8` rows sampled at 5 Hz.
  Bound memory and avoid copying the whole ring on every request.
- **SSE bandwidth.** Send compact telemetry and one kymograph row per sample. Drop events for slow
  clients instead of blocking the simulation loop.
- **Sweep concurrency.** Use a bounded worker pool (`min(GOMAXPROCS, 4)`) with one independent
  state and RNG per cell. Results must not depend on completion order.

## Deferred Candidates

- Offscreen caching of the axon viewport only if canvas redraw dominates.
- Telemetry downsampling for sessions longer than the ring buffer.
- Batch ATP diffusion with a tridiagonal solve only if profiling shows the explicit stencil
  dominating.

## Measured Findings

- Pending: cargo step time, track update time, ATP diffusion time, SSE serialization size, sweep
  wall time for a 9x9 grid.

## 2026-12-07 Demo Job

- [DONE] Scenario runs step in 100-tick chunks and release the runner lock between chunks, so the
  sim loop keeps publishing kymograph frames during a paced demo.
- [DONE] Demo progress uses the existing SSE pattern; the job buffers 32 progress events and drops
  for slow clients.
- [OBSERVED] Guided step wall time is about 7.5 s at pace 16 when compute allows; comparison runs
  at pace 0.

## 2026-12-07 Validation Workload

- [OBSERVED] 5x5x10 sweep: 250 runs, 120 s each, 800 mitochondria, 16.0 s wall time with four
  workers.
- [DONE] Per-run rows are retained for the per-run CSV but excluded from status JSON.
- [NOTE] The statistics pass adds a small post-run cost per cell; no hot-path allocation change
  was made in this phase.

## 2026-12-07 Performance and Scale

- [BASELINE] Before optimization: Step800 18.68 us/op; Observe800 4.45 us/op, 2 allocs, 864 B;
  RunCell120s 219.1 ms/op, 89 allocs, 86.3 KB.
- [DONE] Removed the per-tick duplicate telemetry observable pass from `bio.Step`; the means and
  jam density are computed by `engine.ObserveState` at telemetry boundaries and at the end of each
  sweep run.
- [DONE] Removed the per-sample `make([]uint8, bins)` jam-density scratch allocation.
- [DONE] Reused the already computed bin index for the current cargo bin and used `clear` for the
  occupancy array.
- [AFTER] Step800 14.09 us/op, 0 allocs; Observe800 4.32 us/op, 1 alloc, 448 B; RunCell120s
  163.5 ms/op, 88 allocs, 85.9 KB.
- [OBSERVED] 9x9x10 sweep: 810 runs, 120 s, 800 mitochondria, 40.0 s wall time with four workers.
- [OBSERVED] KymoFrameJSON 5.33 us/op, 2 allocs, 9544 B; TelemetryJSON 1.77 us/op, 2 allocs,
  1008 B.

## 2026-12-07 Persistence

- [DONE] Run list reads only `meta.json`; raw CSV hash verification happens on detail load and raw
  download, not during list.
- [DONE] Records are staged in a hidden temp directory and renamed, so incomplete runs never appear.

## 2026-12-07 Motor Kinetics

- [OBSERVED] 5x5x10 sweep 250 runs in 13.0 s with four workers.
- [DONE] Motor cost is per attached moving cargo per tick; the cargo loop remains allocation-free.
- [NOTE] Motor ATP use is about 1.1k to 1.6k ATP per 120 s run.

## 2026-12-07 Stress Field

- [OBSERVED] 5x5x10 sweep 250 runs in 14.0 s with four workers.
- [DONE] Stress diffusion uses the preallocated `StressTemp`; no per-tick allocation.
- [NOTE] The step remains allocation-free; the stress passes are O(bins).

## 2026-12-07 Fission and Fusion

- [OBSERVED] 5x5x10 sweep 250 runs in 15.0 s with four workers.
- [DONE] Fusion partner search is a bounded same-lane scan; the state is preallocated for twice the
  initial population.
- [NOTE] The cargo state is allocated at 2x the initial count, so fission does not reallocate.

## 2026-12-08 Mid-axon Docking

- [NOTE] Docking adds one deterministic RNG draw per motile cargo in the shaft; no allocation and
  no new slice. Benchmarks are deferred to Phase 27.
- [DONE] The demo job cap is 2500 steps for the 1680-step v4 confirmation; the full Sobol budget
  stays at 800 as a separate constant. This avoids an 18-minute Sobol run.

## 2026-12-08 Phase 27 Refresh

- [OBSERVED] Step800 19.6 us/op, 0 allocs; Observe800 8.09 us/op, 1 alloc 1280 B; RunCell120s
  212.2 ms/op, 156 allocs 165 KB; KymoFrameJSON 5.67 us/op; TelemetryJSON 2.22 us/op.
- [OBSERVED] 9 x 9 x 10 sweep (810 runs, 120 s, 800 mitochondria) completed in 54.0 s with four
  workers, under the 60 s scale budget.
- [DONE] `internal/version` and `-version` with ldflags stamping; `make build` injects version,
  commit, and date.
- [DONE] CI workflow runs `verify.sh` plus the probe suite. GitHub Actions is un-runnable in this
  environment; the local gates are green.
- [CORRECTED 2026-12-08] CI is green on PR #30. Both `verify` jobs passed (2m26s and 2m35s), and
  GitGuardian passed. The earlier un-runnable note is superseded.

## 2026-12-08 Phase 28 Rebaseline

- [OBSERVED] 9 x 9 x 10 phase map, 810 runs, 56 s wall time with four workers, under the 60 s
  scale budget. Step800 remains 19.6 us/op and zero allocations.
- [OBSERVED] Four-scenario 10-seed comparison completed in 9 s.
- [DONE] Phase map and comparison exported to `output/phase28/` (gitignored); run ids recorded in
  RESULTS.md and VALIDATION.md.
- [OPEN] No performance regression found; no optimization change needed in Phase 28.

## 2026-12-08 Phase 28.9 Demo Readiness

- [OBSERVED] Demo key comparison doubled from 20 to 40 runs (10 seeds); UAT still completes
  comfortably inside its 180 s comparison wait and its total click-through took 162 s.
- [OBSERVED] No engine or allocation change; Step800 and the golden fingerprints are unchanged.

## 2026-12-09 Phase 29 Scope Grid

- [OBSERVED] 18 cells x 64 seeds = 1152 runs in 233 s, about 0.81 s per run including 3000 um
  restarts. Well inside the 2500-step cap and the evidence-run budget.
- [OBSERVED] No engine or allocation change; golden fingerprints unchanged.

## 2026-12-09 Phase 30 Validity Foundation

- [OBSERVED] No simulation hot-path change. Target parsing is a 9-row embedded CSV and is not on
  the Step path.
- [OBSERVED] Golden fingerprints unchanged; verify, smoke, and UAT remain green.
