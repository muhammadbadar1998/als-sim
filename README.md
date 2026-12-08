# ALS Axonal Transport & Energy-Starvation Simulator

This repository is a deterministic, pure-Go laboratory for one question in ALS research:

> When a motor neuron loses STMN2 and its mitochondria are held in place by SNPH, what has to
> change for the far end of the axon to keep enough ATP to survive?

It is not a clinical model and it does not claim to reproduce a human disease. It is a
hypothesis-testing instrument. One Go binary runs the simulation and serves a local dashboard at
`http://127.0.0.1:8080`.

**Selected project goal (amended 2026-12-08 after confirmation v4):** the SNPH stationary pool
dominates distal NMJ ATP survival. Mid-axon docking is the mechanism: disabling it in the
ALS-like state raises distal ATP by 9.7 ATP and lowers jam density from 0.787 to 0.094. Releasing
the SNPH brake is the dominant rescue; STMN2 rescue alone with the brake engaged does not rescue.
The original combination goal is unresolved, because dual rescue does not beat release alone by a
detectable margin (v4 MDE 1.19 ATP). The goal is a model question, not a clinical claim.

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

### Fission and fusion

Phase 12c gives every mitochondrion a size. ATP output scales with size. A damaged mitochondrion
below the fission health threshold splits into two half-size fragments, one of which gets a small
rescue bonus. Two mitochondria in the same lane within the fusion distance merge into one larger
one with a size-weighted health plus the rescue bonus. The population is capped at twice the initial
count. The six live parameters are `fission_rate`, `fusion_rate`, `fission_health`,
`fusion_distance`, `mito_size_max`, and `fusion_rescue`. The dashboard reports mean size, fusion
events, and fission events. These are calibration targets, not measured rates.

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

The dashboard has seven tabs:

1. **Live simulation:** the current axon, kymograph, statistics, and the four-beat presenter demo
   with a server-computed evidence line.
2. **Config and sweep:** parameters, presets, the STMN2 x SNPH sweep, and CSV exports.
3. **Validation:** calibration with evidence classes, reproducibility, the phase boundary with
   bootstrap intervals, paired effects, and the report download.
4. **Explore:** mechanism ablation, one-at-a-time sensitivity, global and Sobol sensitivity, the
   PCr grid, the delivery horizon, the glycolysis 2x2, and the held-out confirmation run.
5. **Runs:** every saved sweep, comparison, ablation, grid, horizon, glycolysis, and confirmation
   run, with replay, comparison, delete, and raw CSV.
6. **About:** what the app shows, in plain language or technical reading level.
7. **Engineering progress:** the six work trackers.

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
- **Mean size** is the average mitochondrial size, relative to the initial size.
- **Fusion events** and **Fission events** are cumulative counts in the run.

The stat cards show the **last single run**. The comparison table below them shows **seed means**.
That difference is deliberate. A single run can look better or worse than the average, especially
near the threshold.

### Comparison table

The guided demo runs one scenario at a time. The key comparison runs four scenarios by five seeds
and reports:

- `n`, the number of runs per scenario.
- Mean distal ATP and a 95% confidence interval.
- The survival fraction, for example `4/10`, with a Wilson 95% interval.
- Motor ATP use, the attached fraction, the mean stress, and the mean size, in addition to NMJ
  health, dying-back, track integrity, and jam density means.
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
  for each SNPH level. Each crossing also has a bootstrap 95% CI from 1000 binomial resamples
  of the cell survival outcomes. It is labeled grid-limited because it comes from a coarse grid.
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

Completed sweeps, comparisons, and ablations are saved automatically. A cancelled or failed job is not saved,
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

| Scenario | n | Mean ATP | 95% CI | Survival | Mean stress | Mean size | Verdict |
|---|---:|---:|---|---:|---:|---:|---|
| Healthy | 10 | 1.770 | 1.194 to 2.345 | 6/10 | 0.087 | 1.44 | Survives |
| ALS-like | 10 | 1.060 | 0.675 to 1.445 | 2/10 | 0.088 | 1.40 | Collapse |
| Release the brake | 10 | 1.409 | 1.059 to 1.758 | 5/10 | 0.087 | 1.42 | Collapse |
| Dual rescue | 10 | 2.846 | 1.631 to 4.061 | 7/10 | 0.087 | 1.48 | Survives |

Paired effects:

- Release the brake minus ALS-like: **+0.3485 ATP**, 95% CI **-0.124 to +0.821**, 80% of seeds
  positive.
- Dual rescue minus ALS-like: **+1.7858 ATP**, 95% CI **+0.881 to +2.691**, 100% of seeds positive.
- Healthy minus ALS-like: **+0.7097 ATP**, 95% CI **+0.127 to +1.292**, 80% of seeds positive.

What this means, and what it does not:

1. Fusion dominates the population dynamics. A 120 s run records about 430 to 485 fusion events
   and 35 to 52 fission events, and the mean size rises to about 1.4 to 1.5.
2. The three mechanisms interact. Larger mitochondria produce more ATP and therefore more stress,
   so mean stress rises from about 0.067 to about 0.087.
3. Releasing the brake still improves ATP, but the paired interval crosses zero: +0.3485 ATP with
   80% of seeds improving. The release mean is below the threshold.
4. Dual rescue is the only condition whose mean and paired interval clear the threshold: mean 2.846
   ATP and +1.7858 ATP over ALS-like with 100% of seeds improving.
5. ALS-like collapses at 1.060 ATP with 2 of 10 seeds. Healthy survives on the mean at 1.770 ATP
   with 6 of 10 seeds.
6. The 0.50 phase boundary is not monotonic in SNPH at 10 replicates. The grid and sample size limit
   how sharply it can be resolved.

This is why the project reports intervals and survival fractions. A single mean would hide exactly
the uncertainty the model needs to expose.

## Experiment development: implementations and results

The simulator grew through three mechanism phases, an exploratory ablation, a calibration audit,
and a sensitivity screen. The full observed tables are in [`VALIDATION.md`](./VALIDATION.md);
this section is the README-level record.

### Scientific implementations

- **Motor kinetics (Phase 12a):** per-cargo attached state, local ATP cost, detachment at
  broken tracks, and reattachment.
- **Stress field (Phase 12b):** one per-bin stress pool with production from ATP turnover,
  clearance, diffusion, track damage, and mitochondrial damage.
- **Fission and fusion (Phase 12c):** size-dependent ATP output, fission of damaged cargo,
  fusion of nearby cargo, and a population cap.
- **Exploratory ablation (Phase 13):** five mechanism configurations (`all`, `no-stress`,
  `no-fission-fusion`, `no-motor`, `core`) by four scenarios by 10 seeds, with group means,
  seed-paired deltas, quantiles, and correlations computed in Go.
- **Calibration evidence audit:** every parameter is labeled `literature_range`,
  `reference_informed`, `model_proxy`, `output_unit`, or `configuration_range`. Only motor
  speeds carry a published range in the current context (about 0.3 to 1.0 um/s). Stress,
  fission/fusion, SNPH/STMN2 targets, and most remaining values are authored proxies or
  model bookkeeping, and the dashboard shows that class on the Validation tab.

### Observed EDA results

The 5 x 4 x 10 ablation completed 200 runs in 48.1 s. The all-mechanisms configuration
reproduces the 10-seed comparison exactly: Healthy 1.770, ALS-like 1.060, Release the brake
1.409, Dual rescue 2.846 ATP.

- **Combination evidence:** Dual rescue is the highest mean in every configuration and has the
  largest paired gain, +1.7858 ATP over ALS-like with 95% CI +0.881 to +2.691 and 100% of
  seeds positive.
- **Single-intervention limit:** Release the brake minus ALS-like is only +0.3485 ATP with
  95% CI -0.124 to +0.821.
- **Strongest ablation delta:** disabling fission/fusion lowers Healthy distal ATP by -0.390
  ATP, 95% CI -0.703 to -0.077. This is the only fully one-sided configuration delta.
- **Correlations over 200 per-run finals:** mean track integrity +0.573, jam density -0.322,
  and the other observables at most 0.122 in magnitude. These are observational, not causal.
- **Time to threshold caveat:** every group crosses at about 1 s because distal ATP starts
  below threshold. Treat that field as a startup-transient marker until its definition is
  revised.

### Revised sensitivity screen and Phase 15 decisions

The sensitivity job is a Morris one-at-a-time screen over live parameters. After the first
screen hit degenerate spec minima, the step was revised to bounded multiplicative
perturbations (half and double for positive defaults). The revised 288-run screen completed
in 66.1 s.

Top absolute effects:

| Rank | Parameter | Evidence class | Effect |
|---:|---|---|---:|
| 1 | `atp_decay` | `output_unit` | -6.192 |
| 2 | `track_catastrophe` | `reference_informed` | -3.349 |
| 3 | `fusion_rescue` | `reference_informed` | +2.058 |
| 4 | `kinesin_fast` | `literature_range` | +2.023 |
| 5 | `atp_production` | `output_unit` | +1.833 |
| 6 | `nmj_demand` | `output_unit` | -1.722 |
| 7 | `health_decay` | `reference_informed` | -1.604 |
| 9 | `stmn2` | `model_proxy` | +0.989 |

Phase 15 decisions recorded after the revised screen:

- Accept ATP/NMJ bookkeeping as model output units; do not retune from sensitivity.
- Accept track, stress, fission/fusion, and motor defaults for now.
- Prioritize literature calibration for track catastrophe/repair and fission/fusion.
- No parameter default changed.

### Global sensitivity screen

A Latin-hypercube global sensitivity job samples all live parameters jointly inside the bounded
low/high steps and ranks Pearson and Spearman correlations with distal ATP. A 64-sample screen
completed in 16.0 s. The strongest correlations are still the output-unit bookkeeping
parameters (`atp_decay` Spearman -0.424, `atp_production` +0.382, `nmj_demand` -0.289),
followed by literature-range motor speeds (`dynein_slow` -0.288, `kinesin_fast` +0.251).
`stmn2` is only +0.089 by Spearman across the joint sample. The global screen therefore
tempers the one-at-a-time ranking and does not support reading the goal as a claim that
STMN2 alone dominates the joint parameter space.

### Sobol variance-based sensitivity

A Saltelli Sobol screen over eight key mechanism parameters decomposes distal ATP variance
into first-order and total effects. The corrected estimator uses `f0² = mean(A·B)` and a
dominant-variable regression test. A 64-base-sample screen completed 640 runs in 145.2 s.
First-order indices sum to 0.872. Total effects rank `stmn2` (0.756), `fusion_rate` (0.545),
`snph_release` (0.540), `snph_anchor` (0.498), and `track_catastrophe` (0.480) highest.
`track_repair` is negative by total effect, so the ranking is a calibration-prioritization
screen at this sample size, not a precise variance apportionment. The next rigor iteration
should use quasi-random Sobol sequences and larger base samples.

### Discovered: the demand-site delivery horizon

A Phase 18 probe asked whether parking mitochondria near the distal demand site raises distal
ATP. It does not. It has a distance budget set by the ATP decay length.

| Distance from synapse | Mean distal ATP |
|---|---:|
| No demand halting | 2.201 |
| 5 um | 2.201 |
| 10 um | 2.201 |
| 20 um | 2.148 |
| 50 um | 1.060 |
| 100 um | 0.852 |

With ATP decay 0.50 1/s and diffusion 5 bin^2/s, the decay length is sqrt(5 / 0.50) = 3.16
bins, about 16 um. Mitochondria parked beyond one decay length cannot feed the terminal:
their ATP decays before it arrives. Disabling stress production does not change the result, so
this is a transport and diffusion effect, not a stress artifact. Five seeds per cell, 120 s,
healthy preset. This is a model prediction, not a biological measurement.

The horizon does not survive a known omitted mechanism. Adding a coarse-grained
phosphocreatine shuttle (excess ATP loads into PCr, PCr diffuses faster, the terminal regenerates
ATP) flips the result: parking at 100 um with the shuttle on gives 3.798 ATP and 5/5 survival,
versus 0.852 and 0/5 with ATP-only transport. The 16 um bound is therefore a property of the
ATP-only assumption, not a robust biological prediction.

A finite pool test (cap 30 ATP-equivalent per bin, 0.01 1/s decay) gives the bounded answer:
parking at 100 um with a finite shuttle survives at 1.549 ATP (5/5), but leaving mitochondria
mobile is better at 1.942 ATP (5/5). Pool size 5 and faster decay change this by about 0.04 ATP.
The defensible claim is narrow: demand-site parking is only viable with a PCr-like buffer, and
it is never better than leaving cargo in transport in this model. Distal ATP conclusions here
depend strongly on the energy-transport assumption, so every parking claim must state whether a
shuttle is on.

### Multi-shift Sobol stability

Sobol indices are now repeated across independent Halton shifts, and the table reports the
median together with the observed range. A two-shift screen (32 base samples each, 640 runs,
150.2 s) showed that only `track_catastrophe` has a total-effect interval entirely above zero
(+0.684, range 0.642 to 0.726). `fusion_rate` (+0.660, 0.088 to 1.233) and `stmn2` (+0.469,
-0.110 to 1.048) have wide intervals that include zero, so they cannot be called dominant at
this budget. The ranges are the point: they quantify sampling noise instead of hiding it.

### Revised quasi-random Sobol screen

The Sobol sampler was revised to scrambled Halton quasi-random points, with the estimator
rechecked on a dominant-variable test. A 64-base-sample screen completed 640 runs in
150.3 s. First-order indices sum to 0.292. Total effects rank `track_catastrophe` (0.665),
`track_repair` (0.623), `fusion_rate` (0.309), `fission_rate` (0.249), and `stmn2` (0.225)
highest. Several first-order estimates are negative, so this remains a within-model
prioritization screen. The next rigor iteration should repeat the screen with independent
shifts and larger base samples.

### Bootstrap phase-boundary intervals

Each sweep boundary point now carries a bootstrap 95% CI from 1000 deterministic binomial
resamples of the cell survival outcomes. A fresh 5 x 5 x 10 sweep (250 runs, 14.0 s) gave:

| SNPH | STMN2 boundary | Bootstrap 95% CI |
|---:|---:|---:|
| 0.05 | 0.16 | 0.05 to 0.35 |
| 0.27 | 0.20 | 0.05 to 0.64 |
| 0.50 | 0.20 | 0.05 to 0.54 |
| 0.72 | 0.73 | 0.05 to 0.95 |
| 0.95 | 0.05 | 0.05 to 0.73 |

The intervals are wide, so the boundary remains grid- and replicate-limited. They quantify
sampling uncertainty on the current grid; they do not make the boundary continuous.

The remaining methodology steps are stronger global sensitivity and a benchmark refresh with
all mechanisms enabled.

## Scientific process

- [`HYPOTHESES.md`](./HYPOTHESES.md): pre-registered claims, seed families, correction families, and falsification criteria, frozen before confirmation.
- [`METHODS.md`](./METHODS.md): design, paired inference, Holm correction, minimum detectable differences, assumptions, and threats to validity.
- [`RESULTS.md`](./RESULTS.md): calibration and held-out confirmation tables with adjusted p-values.

Headline confirmation (v3, the only current claims): on the corrected engine and held-out seeds
301 to 310, H2 (finite PCr rescues long axons) is supported (2000 um: ATP-only 0.85 vs PCr 1.58;
3000 um: 0.00 vs 1.58). H1 (combination beats either single intervention) is unresolved: release
alone beats the ALS-like state (+4.620, adjusted p 0.0289), but dual rescue minus ALS-like (+2.527)
is inside its 7.716 minimum detectable difference and its adjusted interval crosses zero. H3
(shuttle rate helps impaired transport) is unresolved because the shuttle contrasts are exactly
zero-variance on v3. See RESULTS.md for v3 and the historical v1/v2 tables; the blocks are kept
separate and never merged.

## Results

[`RESULTS.md`](./RESULTS.md) records the stabilized Phase 19 experiments with intervals: the
phosphocreatine capacity and shuttle grid, and the delivery horizon across 1000, 2000, and
3000 um axons. Headline: a finite PCr buffer is a length-dependent insurance, costing about
0.6 ATP at 1 mm and rescuing the terminal from 0.00 to 1.58 ATP at 3 mm.


Glycolysis was added after the confirmation phase. The exploratory 2x2 shows that glycolysis
alone raises distal ATP by about 0.48 but does not rescue survival, while a finite PCr shuttle
raises it by about 1.07 and survives. The two buffers overlap. See RESULTS.md.

## Build and run

```bash
go build ./...
go run ./cmd/als-sim
```

Or build the stamped binary and print its identity:

```bash
make build
./bin/als-sim -version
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

Benchmarks run with Go 1.26.8 on the development machine (AMD Ryzen 5 8645HS). The table is
the Phase 27 refresh with the motor, stress, fission/fusion, activity, and mid-axon docking
mechanisms enabled.

```bash
go test ./internal/bio -bench 'BenchmarkStep800|BenchmarkObserve800' -benchmem -run '^$' -count=3
go test ./internal/sim -bench BenchmarkRunCell120s -benchmem -run '^$' -count=3
go test ./internal/dashboard -bench 'BenchmarkKymoFrameJSON|BenchmarkTelemetryJSON' -benchmem -run '^$' -count=2
```

| Benchmark | Median result | Allocations |
|---|---|---|
| `Step800` | 19.6 us/op | 0 allocs |
| `Observe800` | 8.09 us/op | 1 alloc, 1280 B |
| `RunCell120s` | 212.2 ms/op | 156 allocs, 165 KB |
| `KymoFrameJSON` | 5.67 us/op | 2 allocs, 9545 B |
| `TelemetryJSON` | 2.22 us/op | 2 allocs, 1376 B |

The earlier optimization removed a duplicate telemetry pass. `bio.Step` used to recompute mean
track integrity, mean mitochondrial health, and jam density on every tick. `engine.ObserveState`
now computes them at telemetry boundaries, and the sweep observes once at the end of each run.
The per-sample jam-density scratch allocation is also gone.

A Phase 27 9 by 9 grid with 10 replicates (810 runs, 120 s, 800 mitochondria) completed in
54.0 s with four workers, under the 60 s scale budget. The docking mechanism adds one RNG draw
per motile cargo in the shaft but no allocation; `Step800` stays at zero allocations. The sweep
exposes progress, an ETA, and cancel for larger runs.

Older records: the pre-mechanism benchmark table and the 40.0 s sweep were recorded before
Phase 12a, 12b, and 12c. The Phase 12c 5 by 5 by 10 validation sweep (250 runs) completed in
15.0 s on the same machine.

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
8. **Mitochondrial fission and fusion** (done): size-dependent ATP output, fission of damaged
   cargo, fusion of nearby cargo, and a population cap.
9. **Exploratory data analysis** (done): mechanism ablation, group summaries, seed-paired
   deltas, quantiles, correlations, Explore tab, and goal-definition gate.
10. **Goal and calibration** (done): selected goal recorded, calibration evidence classes,
    Morris sensitivity screening, revised bounded-step screen, and Phase 15 accept-or-retune
    decisions.
11. **Goal-aligned demo v2** (done): guided demo copy and takeaway state the combination goal
    with server-computed paired-effect evidence.
12. **Method hardening** (done): confirmation v3, golden determinism gate, behavioral suite,
    full-Sobol mechanism ranking, evidence-class lint, and the stationary-pool gap surfaced.
13. **Stationary-pool closure** (done): mid-axon SNPH docking, the `snph_dock_rate` live
    parameter, the `stationary_fraction` observable across the dashboard and CSVs, run schema v2,
    a five-scenario calibration gate, and a deliberate golden rebase. The defaults reproduce
    velocity, motile fraction, and the ~62% stationary pool.
14. **Confirmation v4 and goal decision** (done): 310-seed F1 block on the docked model; H1
    unresolved (release alone equals dual within the MDE), H5 supported (docking off raises
    ALS-like ATP by 9.7), H2 supported, H3 supported as exploratory. The primary goal moved to
    the H5 mechanism; the original combination claim is recorded as unresolved.
15. **Hardening and release** (done): benchmark refresh with docking enabled, `internal/version`
    with a stamped `-version` flag, a GitHub Actions CI gate, and the final docs.

The program plan is in
`.kilo/plans/1796759880593-stationary-pool-confirmation-hardening.md`.
The Phase 12a plan is in `.kilo/plans/1796615968070-motor-kinetics-plan.md`. The Phase 12b and
12c plans are in the program plan.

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
- `POST /api/eda/ablation`, `GET /api/eda/latest`, `GET /api/runs/{id}/eda.csv`,
  `GET /api/runs/{id}/eda.md`
- `POST /api/eda/ablation`, `POST /api/eda/pcr-grid`, `POST /api/eda/horizon`,
  `POST /api/eda/glycolysis`, `POST /api/eda/confirmation`
- `GET /api/eda/latest`, `GET /api/eda/pcr-grid/latest`, `GET /api/eda/horizon/latest`,
  `GET /api/eda/glycolysis/latest`, `GET /api/eda/confirmation/latest`
- `GET /api/runs/{id}/eda.csv`, `/eda.md`, `/pcr-grid.csv`, `/pcr-grid.md`, `/horizon.csv`,
  `/horizon.md`, `/glycolysis.csv`, `/glycolysis.md`, `/confirmation.csv`, `/confirmation.md`
- `POST /api/sensitivity`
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
`.github/workflows/ci.yml` runs the same verify script plus the probe behavioral suite on push and
pull request. It ran green on PR #30: both `verify` jobs passed (2m26s and 2m35s), and the
GitGuardian check passed. The follow-up docs commit `7f8e9fa` also passed both `verify` jobs
(2m34s and 2m1s).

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
- Sensitivity rankings are within-model screening results, not causal effects. Output-unit and
  model-proxy parameters must not be treated as measured biology.
- The stationary-pool mechanism and confirmation v4 changed the model and the primary goal; both
  changes are recorded in CALIBRATION.md and RESULTS.md. Future mechanisms must keep the dashboard
  parity, golden, and pre-registration gates.

## Scientific references

Calibration references only; no code is imported or executed:

- `github.com/RangamaniLabUCSD/Mitochondrial-Transport-in-Axons`
- `github.com/lenafabr/mitofusion`
- `github.com/Archie-G/cytosim_MT_breaking`

The parameter values are starting points, not validated biology.
