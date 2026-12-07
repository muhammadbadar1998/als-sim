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
