# ALS Axonal Transport & Energy-Starvation Simulator

This repository is a deterministic, pure-Go laboratory for one question in ALS research:

> When a motor neuron loses STMN2 and its mitochondria are held in place by SNPH, what has to
> change for the far end of the axon to keep enough ATP to survive?

It is not a clinical model and it does not claim to reproduce a human disease. It is a
hypothesis-testing instrument. One Go binary runs the simulation and serves a local dashboard at
`http://127.0.0.1:8080`.

## Why this question

ALS kills motor neurons. The longest motor axons must keep the neuromuscular junction (NMJ) supplied
with ATP. Mitochondria are the ATP source, and they travel along microtubules from the cell body
(soma) to the distal axon.

Two proteins sit at the center of the model:

- **STMN2 (stathmin-2)** helps keep microtubules stable and repair them. In most ALS cases, TDP-43
  pathology lowers STMN2, so tracks become fragile and breaks persist.
- **SNPH (syntaphilin)** anchors mitochondria to microtubules. It acts as a parking brake. In ALS,
  damaged mitochondria can stay parked, blocking lanes and failing to reach the NMJ.

The interaction is the point. A common therapeutic idea is to release the SNPH brake so
mitochondria can move. But if the tracks are already broken, moving mitochondria may simply pile up
at dead ends. The model asks whether releasing SNPH helps, hurts, or only helps after STMN2 is
restored above some threshold.

## The causal chain

```mermaid
flowchart LR
  STMN2[STMN2] --> Tracks[Microtubule integrity]
  Tracks --> Transport[Mitochondrial transport]
  SNPH[SNPH anchoring] --> Transport
  SNPH --> Jams[Lane jams]
  Jams --> Transport
  Transport --> ATP[Distal NMJ ATP]
  ATP --> Survival[NMJ health and survival]
```

A healthy axon has intact tracks, a moderate parking brake, and enough moving mitochondria to keep
ATP above the survival threshold at the NMJ. Lower STMN2 increases track catastrophe and blocks
repair. Strong SNPH anchoring parks mitochondria and creates lane occupancy. Those two effects can
combine: parked mitochondria block the few intact routes, while broken tracks stop the mitochondria
that do move.

## What the simulator computes

The model is a one-dimensional axon with `N` parallel microtubule lanes. The default is 2,000 um
long, 8 lanes, and 5 um bins, which gives 400 bins per lane.

- **Soma (`x = 0`):** produces fresh mitochondria and recycles damaged ones that return.
- **Axon shaft:** each lane has a track integrity value and a broken flag in every bin. Each bin has
  an ATP pool.
- **NMJ (`x = L`):** consumes ATP continuously. When distal ATP stays below the survival threshold,
  dying-back accumulates and NMJ health falls.
- **Mitochondria:** each cargo entry has a position, lane, health, state, motor, velocity, and
  timer. Healthy mitochondria produce ATP; damaged ones produce little and are more likely to be
  recycled at the soma.
- **Motors:** kinesin moves cargo toward the NMJ and dynein moves it back. Motors attach and detach
  explicitly, consume local ATP while attached, and detach more often at broken tracks. The model
  uses fast, slow, and paused regimes with a fixed timestep of 0.01 s.
- **SNPH:** controls whether cargo is anchored. Anchored cargo stays in place, occupies a bin, and
  blocks passing cargo.
- **ATP:** is produced by mitochondria, diffuses in one dimension, decays, and is consumed at the
  NMJ.

One tick does this work:

1. Every 10 ticks, update track integrity, catastrophe, and repair.
2. Clear the per-bin occupancy map and mark anchored mitochondria.
3. For every mitochondrion, decay health, produce ATP, update the motor state, move, and handle
   anchoring, release, jams, and recycling.
4. Diffuse ATP, apply NMJ demand, and update NMJ health and dying-back.
5. Sample telemetry at 10 Hz and record a kymograph row at 5 Hz.

### Explicit motor kinetics

Phase 12a adds a per-cargo attached state. An attached moving mitochondrion pays `motor_atp_cost`
from its local ATP bin. A broken track detaches it at `motor_detach`. Detached cargo waits and
rejoins at `motor_attach`. The dashboard reports the attached fraction and cumulative motor ATP use.
The three parameters are calibration targets, not measured values. The mechanism adds a feedback
path that the earlier model did not have: transport itself spends local ATP, and a mitochondrion
that cannot pay lets go and waits.

### Stress field

Phase 12b adds one per-bin stress field. Mitochondrial ATP production adds stress in that bin, and
NMJ activity adds a small source at the distal bin. Stress decays and diffuses in one dimension,
lowers track integrity, and lowers mitochondrial health. The five live parameters are
`stress_production`, `stress_decay`, `stress_diffusion`, `stress_track_damage`, and
`stress_mito_damage`. The dashboard reports the mean stress. The default field is broad and nearly
uniform, so it acts as a stress load rather than a sharp distal gradient. It is a proxy for calcium
and ROS, not a measured biochemical concentration.

Every run is deterministic from its seed. The state is a flat Struct-of-Arrays layout with parallel
typed slices: `[]float32` for positions, health, velocities, timers, and track fields; `[]uint8`
for per-entity flags and states; and `[]int16` for per-bin occupancy. There are no per-entity heap
pointers, and `Step` does not iterate maps. The same configuration and seed produce the same
result.

The parameter values are calibration targets from `.kilo/BIO_CONTEXT.md`, not measured clinical
values. The model is an instrument for comparing hypotheses under controlled conditions.

## The four demonstration scenarios

The presenter demo uses four presets. All values are fractions or rates in the units described in
the bio context.

| Scenario | STMN2 | SNPH anchor | SNPH release | What it represents |
|---|---:|---:|---:|---|
| Healthy | 0.35 | 0.60 | 0.15 | Baseline tracks and a moderate parking brake. |
| ALS-like | 0.10 | 0.95 | 0.02 | Low STMN2 and a strong brake, so tracks fray and mitochondria stay parked. |
| Release the brake | 0.10 | 0.05 | 0.80 | Low STMN2, but the brake is released so mitochondria can move. |
| Dual rescue | 0.80 | 0.20 | 0.40 | STMN2 restored and the brake released together. |

The phase map sweeps STMN2 on the x axis and the SNPH brake on the y axis. The SNPH axis is coupled:
a low value means weak anchoring and fast release, and a high value means strong anchoring and slow
release. A cell is one parameter combination, run several times with different seeds.

## How to read the dashboard

The dashboard has five tabs:

1. **Live:** the current axon, kymograph, statistics, and the presenter demo.
2. **Config and sweep:** parameters, presets, the STMN2 x SNPH sweep, and CSV exports.
3. **Validation:** calibration, reproducibility, the phase boundary, paired effects, and the
   report download.
4. **Runs:** saved sweeps and comparisons, with replay, comparison, delete, and raw CSV.
5. **Engineering:** the six work trackers.

### Live simulation

The Live tab shows the current axon state and the current run.

- **Distal NMJ ATP** is the ATP at the last bin, where the NMJ consumes it.
- **NMJ health** and **dying-back** show whether the distal end is under sustained energy stress.
- **Mean track integrity** is the average across all lane bins.
- **Jam density** is the fraction of bins that contain at least one anchored mitochondrion.
- **Mean mitochondrial health** and **mitochondrion count** show the population state.
- **Motor attachment** is the fraction of cargo with an attached motor.
- **Motor ATP use** is the cumulative ATP spent by motors in the run.
- **Mean stress** is the average stress across bins.

The stat cards show the **last single run**. The comparison table below them shows **seed means**.
That difference is deliberate. A single run can look better or worse than the average, especially
near the threshold.

### Comparison table

The guided demo runs one scenario at a time. The key comparison runs four scenarios by five seeds
and reports:

- `n`, the number of runs per scenario.
- Mean distal ATP and a 95% confidence interval.
- The survival fraction, for example `4/10`, with a Wilson 95% interval.
- Motor ATP use, the attached fraction, and the mean stress, in addition to NMJ health, dying-back,
  track integrity, and jam density means.
- A verdict based on the mean: survives when mean distal ATP is at or above the threshold and mean
  NMJ health is at or above 0.50.

The paired-effects table uses the same seeds across scenarios. It answers a sharper question than
two separate means: for each seed, did releasing the brake increase distal ATP compared with the
ALS-like condition? The table reports the mean paired difference, its 95% interval, and the fraction
of seeds with a positive effect.

### Phase map

The phase map is the main experiment. STMN2 is on the x axis and the SNPH brake is on the y axis.
Each cell is a replicate-averaged run.

- **Mean ATP** colors cells around the 1.50 ATP survival threshold.
- **Survival probability** colors cells by the fraction of seeds that survived.
- The **0.50 boundary table** interpolates the STMN2 value where the survival fraction crosses 0.50
  for each SNPH level. It is labeled grid-limited because it comes from a coarse grid.
- The summary CSV has one row per cell. The per-run CSV has one row per seed, so the raw evidence is
  available.

### Validation

The Validation tab collects the evidence in one place:

- **Calibration:** every parameter, its current value, its reference target or range, and a source
  note. No entry is marked as validated biology.
- **Reproducibility:** the latest comparison and sweep summaries, including n, mean, 95% interval,
  survival, and verdict.
- **Phase boundary:** the interpolated 0.50 crossing table.
- **Paired effects:** the seed-matched differences between scenarios.
- **Download report:** a Markdown record built from the numbers on screen.

The Engineering tab reads the six `.kilo/work/*.md` trackers from disk and renders them without a
build step.

### Saved runs and replay

Completed sweeps and comparisons are saved automatically. A cancelled or failed job is not saved,
and the guided single-step demo does not create a library entry. Each saved run has a summary and a
raw per-run CSV, so the aggregate and the underlying evidence stay together.

The local store is dependency free. A run is written under:

```text
<data-dir>/runs/<run-id>/meta.json
<data-dir>/runs/<run-id>/runs.csv
```

The store writes a temporary directory and renames it into place, so a crash does not leave a
half-written run visible. Each record includes a content hash over the config, seed, thresholds,
and summary, plus a raw-file hash. Corrupt records are skipped with a warning rather than shown as
valid. Older record schemas are migrated on load.

The Runs tab lets you:

- view the summary and raw CSV for any saved run;
- load a saved run into the Validation tab;
- replay a saved run from its stored config and seed;
- compare two runs of the same kind, with a delta for each scenario or grid cell;
- delete a saved run.

Replay is deterministic because it restores the stored config, thresholds, and seeds before
starting a new job. The replayed job is saved as a new run, so the original record is never
overwritten.

## What the 10-seed validation run found

The recorded run is in [`VALIDATION.md`](./VALIDATION.md). The headline result:

| Scenario | n | Mean ATP | 95% CI | Survival | Mean stress | Verdict |
|---|---:|---:|---|---:|---:|---|
| Healthy | 10 | 1.468 | 0.958 to 1.978 | 5/10 | 0.0674 | Collapse |
| ALS-like | 10 | 0.809 | 0.580 to 1.038 | 0/10 | 0.0675 | Collapse |
| Release the brake | 10 | 1.375 | 1.030 to 1.720 | 5/10 | 0.0676 | Collapse |
| Dual rescue | 10 | 3.343 | 1.275 to 5.412 | 8/10 | 0.0674 | Survives |

Paired effects:

- Release the brake minus ALS-like: **+0.5664 ATP**, 95% CI **+0.225 to +0.908**, 90% of seeds
  positive.
- Dual rescue minus ALS-like: **+2.5343 ATP**, 95% CI **+0.483 to +4.586**, 90% of seeds positive.
- Healthy minus ALS-like: **+0.6592 ATP**, 95% CI **+0.282 to +1.037**, 80% of seeds positive.

What this means, and what it does not:

1. The stress field is active and nearly uniform at the defaults. Mean stress is about 0.0674 to
   0.0679 in every grid cell and scenario. The field is a broad load, not a sharp distal gradient.
2. The stress load lowers every condition. The healthy mean falls to 1.468 ATP and the release mean
   to 1.375 ATP, both below the 1.50 threshold.
3. Releasing the brake still helps: the paired effect is +0.5664 ATP with an interval above zero and
   9 of 10 seeds improving. It does not lift the release mean above the threshold under this stress
   load.
4. ALS-like collapses in all 10 seeds. Dual rescue survives in 8 of 10 and is the only condition
   with a mean above the threshold.
5. Healthy survives in 5 of 10 seeds. The baseline is stress-sensitive.
6. The 0.50 phase boundary is not monotonic in SNPH at 10 replicates. The grid and sample size limit
   how sharply it can be resolved.

This is why the project reports intervals and survival fractions. A single mean would hide exactly
the uncertainty the model needs to expose.

## Build and run

```bash
go build ./...
go run ./cmd/als-sim
```

Open `http://127.0.0.1:8080`.

Useful flags:

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -data-dir data -seed 1 -log-format json -log-level info
```

`-data-dir` sets where saved runs live. The default is `data`, which is git-ignored.

## A five-minute demo

1. Open the dashboard and leave the live run playing. Point at the distal ATP card and the survival
   threshold.
2. Click **Start demo**. When the Healthy step completes, click **Next step**. STMN2 is depleted
   and SNPH anchoring is high, so tracks fray and mitochondria stay parked.
3. Click **Next step**. The brake is released while STMN2 stays low, so mobile mitochondria can
   reach the distal axon even on damaged tracks.
4. Click **Next step**. Restoring STMN2 and releasing the brake together repairs the tracks and
   improves delivery.
5. Read the takeaway under the table. It is computed from the four rows, not prewritten.
6. Click **Run key comparison** to replace the single-seed rows with 5-seed means, intervals, and
   survival counts. Download the CSV. The stat cards show the last single run; the table shows means.
7. Click **Open phase map**. When the sweep completes, switch between Mean ATP and Survival
   probability, point at the 1.50 ATP boundary, the cell values, and the boundary table. Download
   the summary and per-run CSV.
8. Open **Validation**. Review the calibration targets, the 10-seed comparison, and the paired
   effects. Download the report.

Every number in the table, chart, and phase map comes from the engine or the sweep runner. The
observations are model outputs, not validated biology.

## Performance and scale

Benchmarks run with Go 1.26.8 on the development machine:

```bash
go test ./internal/bio -bench 'BenchmarkStep800|BenchmarkObserve800' -benchmem -run '^$'
go test ./internal/sim -bench BenchmarkRunCell120s -benchmem -run '^$'
go test ./internal/dashboard -bench 'BenchmarkKymoFrameJSON|BenchmarkTelemetryJSON' -benchmem -run '^$'
```

| Benchmark | Before | After |
|---|---|---|
| `Step800` | 18.68 us/op, 0 allocs | 14.09 us/op, 0 allocs |
| `Observe800` | 4.45 us/op, 2 allocs, 864 B | 4.32 us/op, 1 alloc, 448 B |
| `RunCell120s` | 219.1 ms/op, 89 allocs, 86.3 KB | 163.5 ms/op, 88 allocs, 85.9 KB |
| `KymoFrameJSON` | 5.54 us/op, 2 allocs, 9544 B | 5.33 us/op, 2 allocs, 9544 B |
| `TelemetryJSON` | 1.75 us/op, 2 allocs, 1008 B | 1.77 us/op, 2 allocs, 1008 B |

The optimization removed a duplicate telemetry pass. `bio.Step` used to recompute mean track
integrity, mean mitochondrial health, and jam density on every tick. `engine.ObserveState` now
computes them at telemetry boundaries, and the sweep observes once at the end of each run. The
per-sample jam-density scratch allocation is also gone.

A 9 by 9 grid with 10 replicates (810 runs, 120 s, 800 mitochondria) completed in 40.0 s with four
workers, under the 60 s scale budget. The sweep exposes progress, an ETA, and cancel for larger
runs.

These benchmark numbers were recorded before Phase 12a and Phase 12b. The motor and stress
mechanisms add work to every step. The Phase 12b 5 by 5 by 10 validation sweep (250 runs)
completed in 14.0 s on the same machine with four workers.

## Experiment and program status

The project is being delivered in phases:

1. **Core model and dashboard** (done): engine, biology, presets, live view, phase sweep.
2. **Interactive demo** (done): guided four-step flow, comparison, phase map, CSV.
3. **Validation and uncertainty** (done): confidence intervals, survival probability, boundary,
   paired effects, calibration record.
4. **Performance and scale** (done): benchmarks, duplicate-work removal, 9x9 grid support.
5. **Experiment library and persistence** (done): local run store, automatic save, replay, and
   two-run comparison.
6. **Explicit motor kinetics** (done): attached and detached cargo, local ATP cost, and motor
   observables.
7. **Calcium and ROS stress** (done): one per-bin stress field with production, clearance,
   diffusion, and track and mitochondrial damage.
8. **Mitochondrial fission and fusion** (next): population and quality dynamics.

The program plan is in `.kilo/plans/1796615968069-scientific-program-plan.md`. The Phase 12a plan is
in `.kilo/plans/1796615968070-motor-kinetics-plan.md`. The Phase 12b plan is in the program plan.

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
  `POST /api/sweep/{id}/cancel`, `GET /api/sweep/{id}/export.csv`,
  `GET /api/sweep/{id}/runs.csv`
- `POST /api/demo`, `GET /api/demo/active`, `GET /api/demo/{id}`,
  `GET /api/demo/{id}/events`, `POST /api/demo/{id}/cancel`
- `GET /api/calibration`
- `GET /api/runs`, `GET /api/runs/{id}`, `GET /api/runs/{id}/runs.csv`,
  `DELETE /api/runs/{id}`, `POST /api/runs/{id}/replay`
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

`scripts/dashboard_smoke.sh` checks health, work docs, parameters, calibration, state, history, runs,
the demo job, SSE, the sweep, the summary CSV, the per-run CSV, and the saved run record.

`scripts/dashboard_uat.sh` starts a scratch server and runs a Playwright 1.65.1 browser click-through
over the live view, preset apply, guided demo, 5-seed comparison with intervals and survival,
phase-map mean and survival modes, the boundary table, per-run CSV, the Validation tab and report
download, sweep cancel, engineering docs, playback, and responsive layouts. It fails on browser
console errors and writes screenshots to `output/uat/`.

Benchmarks are not part of the default gate. Run them with the commands in the performance section.

## Architecture

- `internal/engine`: flat SoA state, ChaCha8 RNG, params, runner, telemetry, kymograph ring,
  snapshots.
- `internal/bio`: ALS biology module.
- `internal/sim`: registry, presets, uncertainty statistics, deterministic sweep runner.
- `internal/dashboard`: stdlib HTTP server, SSE, REST, work-doc parser, embedded UI.
- `cmd/als-sim`: entry point and graceful shutdown.

`internal/engine` and `internal/bio` must not import `net/http` or `internal/dashboard`. The
dashboard is the primary interface; a new parameter, solver behavior, observable, or sweep
capability is not complete until it appears there.

## Limits

- The model is not clinically validated.
- Parameter values are calibration targets, not measured patient values.
- Ten seeds per cell is a small sample; intervals are wide and the phase boundary is
  replicate-limited.
- The phase boundary is interpolated on a coarse grid, not measured.
- The four scenarios are preset points, not a continuous clinical population.
- The next phases add persistence and one new biology mechanism. Neither changes the existing
  calibration without a recorded validation run.

## Scientific references

Calibration references only; no code is imported or executed:

- `github.com/RangamaniLabUCSD/Mitochondrial-Transport-in-Axons`
- `github.com/lenafabr/mitofusion`
- `github.com/Archie-G/cytosim_MT_breaking`

The parameter values are starting points, not validated biology.
