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

### Load-gated breakage, mid-axon docking, activity, and energy buffers

The current engine adds four mechanisms that the earlier sections do not describe:

- **Load-gated breakage (Phase 22):** a lane bin breaks only when its total cargo load meets
  `break_threshold` (default 3 cargo per bin). The break rate scales with the square of the load
  ratio, and a broken bin hard-stops passing cargo until it is repaired. This turns parked cargo
  into a local damage source.
- **Mid-axon SNPH docking (Phase 25):** motile cargo in the axon shaft dock at
  `snph_dock_rate * snph_anchor * dt`, outside the distal demand zone. Docking creates the
  persistent stationary pool that the measured data show. `stationary_fraction` is the anchored
  share of the population; `jam_density` remains the occupied-bin share.
- **Activity-dependent transport (Phase 23):** a distal activity proxy docks anterograde cargo in
  the demand zone, holds SNPH-anchored cargo there longer, and suppresses motor reattachment. It is
  a mild modulator at the defaults.
- **Optional energy buffers (Phases 18 to 21):** a finite phosphocreatine shuttle (capacity,
  shuttle rate, diffusion, decay) and a coarse glycolysis pathway with lactate inhibition. Both
  are off by default, so the earlier numbers reproduce. Their parameters are proxies.

These mechanisms are calibration targets, not measured biology. The current claims and their
uncertainty are in the Scientific process section and in [`RESULTS.md`](./RESULTS.md).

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
| Healthy | 0.35 | 0.62 | 0.15 | Baseline tracks and a moderate parking brake. |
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
- **Stationary fraction** is the anchored share of the mitochondrial population, the pool created
  by mid-axon SNPH docking.
- **Break events** and **break fraction** count load-gated track breaks and the broken-bin share.
- **Activity state** and **docked count** show the distal activity signal and cargo docked in the
  demand zone.
- **Demand stopped** counts cargo halted inside the demand zone.
- **Glycolysis ATP** and **mean lactate** are the optional glycolytic contribution and its local
  inhibitor.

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

#### Current-model phase map (Phase 28 rebaseline)

The map was rerun on the frozen Phase 25 docked model: 9 x 9 STMN2 x SNPH, 10 replicates, 120 s,
seed 7, 800 mitochondria, 810 runs in 56 s. This is a calibration record, not a new confirmation.
The current model is dominated by the SNPH axis. Most cells survive, and survival collapses only at
high SNPH. The 0.50 boundary appears only at SNPH 0.95 (STMN2 about 0.50, bootstrap 95% CI 0.05 to
0.69); the other SNPH rows do not cross. The full cell table and per-run CSV are in
[`RESULTS.md`](./RESULTS.md) and [`VALIDATION.md`](./VALIDATION.md).

| SNPH level | STMN2 0.05 | STMN2 0.50 | STMN2 0.95 |
|---:|---|---|---|
| 0.05 | 15.90 ATP, 10/10 | 16.20 ATP, 10/10 | 16.08 ATP, 10/10 |
| 0.50 | 12.04 ATP, 10/10 | 12.87 ATP, 10/10 | 11.88 ATP, 10/10 |
| 0.95 | 1.52 ATP, 3/10 | 1.51 ATP, 5/10 | 1.32 ATP, 4/10 |

The older 5 x 5 map in the experiment-development section, and the Phase 12c summary tables, are
historical. They were run before load-gated breakage, activity, and mid-axon docking, so their
boundary is not the current model's boundary.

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

## What the current confirmation found (v4)

The current claims come from confirmation v4 on the Phase 25 docked model. F1 uses held-out seeds
401 to 710 (310 per scenario); the horizon, grid, and docking arms use seeds 401 to 410. The full
tables and decision log are in [`RESULTS.md`](./RESULTS.md) and [`HYPOTHESES.md`](./HYPOTHESES.md).

| Scenario | n | Mean ATP | Survival | Stationary fraction |
|---|---:|---:|---:|---:|
| Healthy | 310 | 4.909 | 285/310 | 0.615 |
| ALS-like | 310 | 0.884 | 19/310 | 0.953 |
| Release the brake | 310 | 15.551 | 308/310 | 0.017 |
| STMN2 rescue with brake | 310 | 0.883 | 20/310 | 0.953 |
| Dual rescue | 310 | 15.861 | 310/310 | 0.129 |
| ALS-like docking off | 10 | 10.741 | 10/10 | 0.072 |

Paired effects:

- Release the brake minus ALS-like: **+14.668 ATP**, adjusted 95% CI **+14.112 to +15.224**.
- Dual rescue minus ALS-like: **+14.977 ATP**, adjusted 95% CI **+14.378 to +15.576**.
- Dual rescue minus Release the brake: **+0.309 ATP**, adjusted 95% CI **-0.363 to +0.981**,
  inside the realized F1 minimum detectable difference of 1.186 ATP.
- Docking on minus docking off in ALS-like: **-9.712 ATP**, adjusted 95% CI **-11.750 to -7.674**,
  with jam density 0.787 when docking is on and 0.094 when it is off.

What this means, and what it does not:

1. **H5 is supported.** The persistent stationary pool created by mid-axon docking is the dominant
   distal-ATP mechanism at these defaults. Turning docking off in the ALS-like state raises distal
   ATP by 9.7 ATP and largely clears the lane jams.
2. **H1 is unresolved.** Releasing the brake and dual rescue both rescue the ALS-like state, but
   dual rescue does not beat release alone by a detectable margin. The combination claim is kept
   on record as unresolved, not deleted.
3. **STMN2 rescue with the brake engaged does not rescue.** The mean is 0.883 ATP with 20 of 310
   seeds surviving, indistinguishable from ALS-like.
4. **H2 is supported.** A finite phosphocreatine buffer rescues the long-axon parking desert at
   2000 and 3000 um.
5. **H3 is supported as exploratory.** A higher shuttle rate raises ALS-like distal ATP by 0.067
   ATP in the grid.
6. **The stationary-pool calibration matches the measured pool.** The default model records 0.616
   stationary and 0.383 motile, and the snph-deletion perturbation raises the motile fraction to
   0.903.

Phase 29 H5 core scope (2026-12-09) adds 18 cells by 64 held-out seeds, seeds 801 to 864, for 1152
runs. The docking-off rescue is supported at STMN2 0.10 (+10.15 ATP), 0.35 (+10.31), and 0.80
(+10.25), and no STMN2 interaction is detected. The magnitude is length-dependent: +19.3 ATP at
1000 um, +10.3 at 2000 um, and +4.4 at 3000 um. At 3000 um the docking-off mean is 4.37 ATP but
only 19 of 64 seeds survive, so the rescue is incomplete there. H5 is supported, with a
length-dependent magnitude.

Density was not held constant in this scope: `mito_count` stayed at 800, so density was 1.0 at
1000 um, 0.50 at 2000 um, and 0.33 at 3000 um. The length effect is provisional and confounded with
density. Phase 32 reruns the scope with density held at 1.7 per lane per 10 um.

The Phase 28 rebaseline comparison on seeds 1 to 10 is descriptive, not confirmatory. It records
Healthy 4.504 (9/10), ALS-like 0.843 (0/10), Release 15.669 (10/10), and Dual rescue 17.178 (10/10)
ATP. The held-out v4 block above remains the current claim.

### Historical 10-seed comparison (Phase 12c model)

This table is retained for history. It was run before load-gated breakage, activity, and mid-axon
docking. Do not compare it with the v4 table as if the model were the same.

| Scenario | n | Mean ATP | 95% CI | Survival | Mean stress | Mean size | Verdict |
|---|---:|---:|---|---:|---:|---:|---|
| Healthy | 10 | 1.770 | 1.194 to 2.345 | 6/10 | 0.087 | 1.44 | Survives |
| ALS-like | 10 | 1.060 | 0.675 to 1.445 | 2/10 | 0.088 | 1.40 | Collapse |
| Release the brake | 10 | 1.409 | 1.059 to 1.758 | 5/10 | 0.087 | 1.42 | Collapse |
| Dual rescue | 10 | 2.846 | 1.631 to 4.061 | 7/10 | 0.087 | 1.48 | Survives |

The old paired effects were release minus ALS-like +0.3485 ATP (95% CI -0.124 to +0.821), dual
minus ALS-like +1.7858 ATP (+0.881 to +2.691), and healthy minus ALS-like +0.7097 ATP (+0.127 to
+1.292). They belong to the pre-docking model.

## Experiment development: implementations and results

The simulator grew through three mechanism phases, an exploratory ablation, a calibration audit,
and a sensitivity screen. The full observed tables are in [`VALIDATION.md`](./VALIDATION.md);
this section is the README-level record.

Everything in this section records the model at the phase named. These numbers are historical.
They are not current claims and must not be compared with the v4 table above as if the engine were
unchanged.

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
  `reference_informed`, `model_proxy`, `output_unit`, or `configuration_range`. Published anchors
  include `stmn2`, `snph_anchor`, the motor speeds, `atp_diffusion`, `pcr_diffusion`, and the
  fission/fusion cluster. Stress, PCr rate and capacity, glycolysis, activity, and demand remain
  model proxies. The dashboard shows the class for every parameter on the Validation tab.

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
- [`ASSUMPTIONS.md`](./ASSUMPTIONS.md): assumption register, unit contract, evidence status, and data sources.
- [`MODEL_CARD.md`](./MODEL_CARD.md): intended use, scale, assumptions, validation status, and limitations.
- [`CALIBRATION.md`](./CALIBRATION.md): parameter evidence classes and the calibration audit.
- [`VALIDATION.md`](./VALIDATION.md): observed runs, phase maps, and the current validation record.

Headline confirmation (v4, the current claims): on the Phase 25 docked model and held-out seeds
401 to 710, H5 (the mid-axon docking mechanism) is supported: docking on minus off in ALS-like is
-9.712 ATP, adjusted CI [-11.750, -7.674], and jam density falls from 0.787 to 0.094 when docking
is off. H2 (finite PCr rescues long axons) is supported at 2000 and 3000 um. H3 (shuttle rate) is
supported as exploratory in the ALS-like grid. H1 (combination beats either single intervention) is
unresolved: dual rescue minus release is +0.309 ATP, adjusted CI [-0.363, +0.981], inside the
realized 1.186 ATP minimum detectable difference. Release alone is the dominant rescue, and STMN2
rescue with the brake engaged does not rescue. Phase 29 scopes H5 on 18 cells by 64 held-out seeds:
the rescue is supported at all three STMN2 levels (+10.15 to +10.31 ATP), length-dependent (+19.3
at 1000 um, +10.3 at 2000 um, +4.4 at 3000 um), and incomplete at 3000 um. The v1, v2, v3, v4, and
Phase 29 blocks are kept separate and never merged. See RESULTS.md for every block.

## Results

[`RESULTS.md`](./RESULTS.md) holds the current v4 confirmation, the Phase 29 H5 core scope, and the
Phase 28 current-model phase map, plus the historical Phase 19 energy experiments. Current
headline: H5 is supported and length-dependent (docking off raises ALS-like ATP by 10.3 at
2000 um), H1 is unresolved, H2 is supported, and H3 is supported as
exploratory. The Phase 28 9 x 9 x 10 map records 810 runs in 56 s and shows that the SNPH axis
dominates the current model.

The Phase 19 tables remain useful as history. A finite PCr buffer is a length-dependent insurance,
costing about 0.6 ATP at 1 mm and rescuing the terminal from 0.00 to 1.58 ATP at 3 mm on the
pre-docking model. Glycolysis alone raises distal ATP by about 0.48 but does not rescue survival,
while a finite PCr shuttle raises it by about 1.07 and survives; the buffers overlap.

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

1. Open the dashboard and leave the live run playing. Point at distal ATP, track integrity, jam
   density, and the stationary fraction. The stationary fraction is the pool created by mid-axon
   SNPH docking.
2. Click **Start demo**. Step 1 is Healthy: moderate brake and distal ATP above threshold.
3. Click **Next step**. Step 2 is ALS-like: STMN2 is depleted and SNPH anchoring is high, so the
   stationary pool and jam density rise and distal ATP collapses.
4. Click **Next step**. Step 3 releases the brake while STMN2 stays low. Cargo moves and distal ATP
   recovers. This is the dominant rescue.
5. Click **Next step**. Step 4 restores STMN2 and releases the brake. The direct question is
   whether dual rescue adds over release alone.
6. Click **Run key comparison**. It replaces the single-seed rows with 10-seed means, intervals,
   and survival counts, and fills the direct Dual rescue minus Release the brake paired effect.
   Read the takeaway. At this sample, and in the held-out v4 block, the combination is unresolved.
   Download the CSV. The stat cards show the last single run; the table shows means.
7. Click **Open phase map**. When the sweep completes, switch between Mean ATP and Survival
   probability, point at the 1.50 ATP boundary, the cell values, and the boundary table. The SNPH
   axis dominates the current model. Download the summary and per-run CSV.
8. Open **Validation**. Review the calibration classes, the 310-seed v4 block, and the paired
   effects. Download the report.

What to say, and what not to say:

- Say that H5 is supported and H1 is unresolved in the same breath.
- Say that the 10-seed demo is an illustration; the claim comes from the 310-seed v4 block.
- Do not say the combination wins, is better, or is the goal.
- Do not call the grid-limited phase boundary a measured threshold.
- Say "model observation, not validated biology" at least once.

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

The project is delivered in sequential phases. Phases 1 to 29 are done. Phase 30 is the current
validity foundation; Phase 31 is the next structural correction for track integrity and STMN2
recovery.

| Phase | Status | Delivered |
|---|---|---|
| 1 to 8 | done | Core engine and dashboard, demo, validation and uncertainty, performance, persistence, motor kinetics, stress, fission and fusion. |
| 9 to 12 | done | Ablation and goal gate, calibration evidence classes and sensitivity, goal-aligned demo v2, global and Sobol sensitivity. |
| 13 to 17 | done | Stationary-pool gap surfaced, phase-boundary bootstrap intervals, benchmark refresh, demand-site halting and the delivery horizon, PCr grid. |
| 18 to 21 | done | Glycolysis and lactate, analysis v2, discrete load-gated breakage and the calibration audit, activity-dependent transport. |
| 22 to 24 | done | Breakage plus corrected-model baseline, method hardening (confirmation v3, golden gate, behavioral suite, full Sobol, evidence lint), stationary-pool closure. |
| 25 to 27 | done | Mid-axon docking and `stationary_fraction`, confirmation v4 and the goal decision, benchmark and release hardening. |
| 28 | done | Record truth-up, About update, current-model 9 x 9 x 10 phase map, `v0.2.0` release. |
| 29 | done | Pre-registered H5 core scope: 18 cells x 64 seeds; H5 supported, with a length effect that is provisional because density was not held constant. |
| 30 | in progress | Validity foundation: assumption register, model card, published-phenotype targets, Validation tab target table. |
| 31 | next | Track integrity and STMN2 recovery correction: baseline stability separated from recovery, acute injury assay. |

The program plan for the current work is in
`.kilo/plans/1796768770850-phase28-29-truth-up-rebaseline-h5-scope.md`. The Phase 25 to 27 plan is
in `.kilo/plans/1796759880593-stationary-pool-confirmation-hardening.md`. The Phase 12a plan is in
`.kilo/plans/1796615968070-motor-kinetics-plan.md`.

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
- `POST /api/eda/pcr-grid`, `POST /api/eda/horizon`, `POST /api/eda/glycolysis`,
  `POST /api/eda/confirmation`
- `GET /api/eda/pcr-grid/latest`, `GET /api/eda/horizon/latest`, `GET /api/eda/glycolysis/latest`,
  `GET /api/eda/confirmation/latest`
- `GET /api/runs/{id}/eda.csv`, `/eda.md`, `/pcr-grid.csv`, `/pcr-grid.md`, `/horizon.csv`,
  `/horizon.md`, `/glycolysis.csv`, `/glycolysis.md`, `/confirmation.csv`, `/confirmation.md`
- `POST /api/sensitivity`, `POST /api/sensitivity/global`, `POST /api/sensitivity/sobol`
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
over the live view, preset apply, guided demo, 10-seed comparison with intervals and survival,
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
- `internal/logging`: structured `slog` events and request IDs.
- `internal/golden`: deterministic fingerprint gate over a fixed run matrix.
- `internal/version`: build identity stamped by the Makefile.
- `cmd/als-sim`: entry point and graceful shutdown.
- `scripts/`: `verify.sh`, `golden_check.sh`, dashboard smoke and Playwright UAT.
- `.github/workflows/ci.yml`: `verify.sh` plus the probe behavioral suite.

`internal/engine` and `internal/bio` must not import `net/http` or `internal/dashboard`. The
dashboard is the primary interface; a new parameter, solver behavior, observable, or sweep
capability is not complete until it appears there.

## Limits

- The model is not clinically validated.
- Parameter values are calibration targets, not measured patient values.
- The v4 scenario F1 block uses 310 seeds per scenario; the horizon, shuttle, and docking families
  use 10. Phase maps use 10 replicates per cell. Intervals are reported at every sample size, and
  a contrast inside its minimum detectable difference is called unresolved.
- The Phase 28 phase map is interpolated on a coarse grid and carries a bootstrap interval. It is
  not a continuous biological boundary.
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
