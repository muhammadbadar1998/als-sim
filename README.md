# ALS Axonal Transport & Energy-Starvation Simulator

A deterministic, pure-Go, Struct-of-Arrays laboratory for a mesoscale ALS hypothesis: how
`STMN2`-mediated microtubule integrity and `SNPH`-mediated mitochondrial anchoring interact to
govern distal neuromuscular junction (NMJ) ATP survival.

The single `als-sim` binary runs the simulation and serves a zero-build-step dashboard at
`http://127.0.0.1:8080`.

## What It Models

- A 1D axon from soma (`x = 0`) to NMJ (`x = L`) with `N` parallel microtubule lanes and discrete
  spatial bins.
- Microtubule catastrophe and repair scaled by `STMN2` expression.
- Mitochondria with decaying health, carried by implicit kinesin (anterograde) and dynein
  (retrograde) motors with fast, slow, and paused regimes.
- `SNPH` anchoring and release. Anchored mitochondria block lanes and nucleate traffic jams.
- Per-bin ATP with one-dimensional diffusion, NMJ demand, survival threshold, and dying-back.
- A `STMN2 x SNPH` batch sweep for the primary interaction question.

See `.kilo/BIO_CONTEXT.md` for the domain contract and calibration references.

## Build and Run

```bash
go build ./...
go run ./cmd/als-sim
```

Open `http://127.0.0.1:8080`.

Useful flags:

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -seed 1 -log-format json -log-level info
```

## Dashboard

1. **Live Simulation and Kymograph:** multi-lane axon viewport, kymograph, distal NMJ ATP, mean
   track integrity, jam density, guided presenter demo, comparison table and takeaway, playback,
   pause, step, speed, reset, and a recorded-frame scrubber.
2. **Experiment Configurator and Sweep:** every parameter wired to the engine, JSON preset import
   and export, `STMN2 x SNPH` sweep, live progress, phase heatmap, CSV export. The SNPH sweep axis
   couples anchoring and release: low means a released brake, high a braked one. Each cell averages
   the configured replicates.
3. **Engineering and Agent Progress:** reads `.kilo/work/PLAN.md`, `PROGRESS.md`, `ISSUES.md`,
   `OPTIMIZATIONS.md`, `SIMPLIFICATIONS.md`, and `ABSTRACTIONS.md` through `/api/work`.

## Demo

The Live tab has a presenter demo panel. Each scenario runs 120 simulated seconds. The guided
flow runs four single-seed steps at a 16x target pace:

1. Healthy (`baseline`)
2. ALS-like (`stmn2-loss-snph-brake`)
3. Release the brake (`stmn2-loss-snph-release`)
4. Dual rescue (`dual-rescue`)

Each step appends a row to the comparison table. The 5-seed key comparison replaces the table with
seed means and an `(n=5)` label. The phase map starts the 5x5, 5-replicate, 120 s sweep at 800
mitochondria. The comparison and phase map both export real CSV. The NMJ status card compares
distal ATP with the live survival threshold, and the speed control reaches 16x.

### 5-minute talk track

1. Open `http://127.0.0.1:8080` and leave the Healthy run playing. Point at the distal ATP card
   and the survival threshold.
2. Click Start demo. When the Healthy step completes, click Next step. Say: STMN2 is depleted and
   SNPH anchoring is high, so tracks fray and mitochondria stay parked.
3. Click Next step. Say: the brake is released while STMN2 stays low, so mobile mitochondria can
   reach the distal axon even on damaged tracks.
4. Click Next step. Say: restoring STMN2 and releasing the brake together repairs the tracks and
   improves delivery.
5. Read the takeaway under the table. It is computed from the four rows, not prewritten.
6. Click Run key comparison to replace the single-seed rows with 5-seed means. Download the CSV.
   The stat cards above the charts show the last single run; the table shows the seed means.
7. Click Open phase map. When the sweep completes, point at the 1.50 ATP boundary, the cell values,
   and the phase-map data table. Download the sweep CSV.

Every number in the table, chart, and phase map comes from the engine or the sweep runner. The
model observations are not validated biology.

## Logging

The server emits one structured event per line. `-log-format json|text` and
`-log-level debug|info|warn|error` control the output. HTTP responses include an `X-Request-ID`
header that matches the `http_request` log event. Startup, shutdown, requests, SSE connections,
parameter and preset actions, sweeps, and work-doc failures all emit events. The contract is in
`.kilo/WORKFLOW.md`.

## API

- `GET /api/health`, `GET /api/version`
- `GET /api/state`, `GET /api/history?limit=`
- `GET /api/params`, `POST /api/params`
- `GET /api/preset`, `POST /api/preset`
- `GET /api/presets`, `POST /api/presets/{name}`
- `POST /api/control` (`play`, `pause`, `step`, `reset`, `speed`, `seed`)
- `GET /api/stream` (SSE: `status`, `telemetry`, `kymo`)
- `GET /api/kymograph?from=&to=`
- `POST /api/sweep`, `GET /api/sweep/{id}`, `GET /api/sweep/{id}/events`,
  `GET /api/sweep/{id}/export.csv`
- `POST /api/demo`, `GET /api/demo/active`, `GET /api/demo/{id}`,
  `GET /api/demo/{id}/events`, `POST /api/demo/{id}/cancel`
- `GET /api/work`, `GET /api/work/{name}`

While a demo job runs, control, parameter, preset, and sweep starts return `409`. Cancel the job
first or wait for it to finish.

## Verify

```bash
bash scripts/verify.sh
```

Start the server in another terminal, then:

```bash
bash scripts/dashboard_smoke.sh
bash scripts/dashboard_uat.sh
```

`scripts/dashboard_uat.sh` starts a scratch server and runs a Playwright 1.65.1 browser click-through
over the live view, preset apply, guided demo, 5-seed comparison, phase-map data table, CSV link,
engineering docs, and playback controls. It fails on browser console errors and writes screenshots
to `output/uat/`.

## Architecture

- `internal/engine`: flat SoA state, ChaCha8 RNG, params, runner, telemetry, kymograph ring,
  snapshots.
- `internal/bio`: ALS biology module.
- `internal/sim`: registry, presets, deterministic sweep runner.
- `internal/dashboard`: stdlib HTTP server, SSE, REST, work-doc parser, embedded UI.
- `cmd/als-sim`: entry point and graceful shutdown.

`internal/engine` and `internal/bio` must not import `net/http` or `internal/dashboard`.

## Scientific References

Calibration references only; no code is imported or executed:

- `github.com/RangamaniLabUCSD/Mitochondrial-Transport-in-Axons`
- `github.com/lenafabr/mitofusion`
- `github.com/Archie-G/cytosim_MT_breaking`

The parameter values are starting points, not validated biology.
