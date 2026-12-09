# Validation Record

Model observations, not validated biology. This file records one reproducibility run from the
local dashboard with the current model. It is not a clinical claim.

## Record index

- **Current claims:** confirmation v4 on the Phase 25 docked model, at the `Confirmation v4` section
  near the end. H5 is supported, H1 is unresolved, H2 is supported, H3 is exploratory support.
- **Current-model phase map:** the Phase 28 9 x 9 x 10 rebaseline section near the end.
- **Historical:** the Phase 12a to 12c, Phase 13 to 21, and corrected-model gate sections below.
  They record the model at the time of that phase. Do not compare them with v4 as if the engine
  were unchanged.

- Date: 2026-12-07
- Model: Phase 12a motor kinetics, Phase 12b stress field, Phase 12c fission and fusion
- Distal ATP survival threshold: 1.50
- NMJ health threshold: 0.50
- Fixed timestep: 0.01 s
- Scenario duration: 120 s
- Initial mitochondria: 800
- Motor parameters: attach 1.2 1/s, detach 0.6 1/s, ATP cost 0.02 ATP/s
- Stress parameters: production 0.005 a.u./ATP, decay 0.5 1/s, diffusion 1.0 bin^2/s, track damage
  0.002, mitochondrial damage 0.002
- Fission and fusion parameters: fission 0.02 1/s, fusion 0.02 1/s, fission health 0.5, fusion
  distance 5 um, maximum size 2.0, fusion rescue 0.1

## Method

The phase map runs a 5 by 5 STMN2 x SNPH grid with 10 replicates per cell, seed base 7, and common
random numbers across cells. Each cell reports the mean distal ATP, a 95% confidence interval using
Student t, the survival count and fraction, and a Wilson 95% interval for survival. The phase
boundary is the interpolated STMN2 value where the survival fraction crosses 0.50 for each SNPH
level. It is labeled grid-limited.

The comparison runs the four scenario presets by 10 seeds each (seeds 1 to 10), 120 s per run. The
same seed is used for every scenario, so the paired differences use common random numbers.

The current model adds three mechanisms: explicit motor attachment and ATP cost, a per-bin stress
field, and mitochondrial fission and fusion with size-dependent ATP output. The validation records
mean stress, mean size, fusion events, and fission events.

## Reproduce

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -data-dir data
```

Then open `http://127.0.0.1:8080`:

1. Config and sweep: STMN2 0.05 to 0.95, 5 steps; SNPH 0.05 to 0.95, 5 steps; 120 s; 10
   replicates; seed 7; 800 mitochondria. Start the sweep.
2. Live: Run 10-seed validation, or send 4 presets by seeds 1 to 10 to `POST /api/demo`.
3. Validation: review the tables and download the report.

The sweep is 250 runs. It completed in 15.0 s on the development machine with four workers.

## Phase map

| STMN2 | SNPH | n | Mean ATP | 95% CI | Survival | Mean size |
|---:|---:|---:|---:|---|---:|---:|
| 0.05 | 0.05 | 10 | 1.378 | 0.975 to 1.780 | 3/10 | 1.42 |
| 0.05 | 0.27 | 10 | 1.619 | 0.943 to 2.296 | 3/10 | 1.41 |
| 0.05 | 0.50 | 10 | 1.317 | 0.966 to 1.667 | 3/10 | 1.42 |
| 0.05 | 0.72 | 10 | 1.125 | 0.528 to 1.722 | 2/10 | 1.41 |
| 0.05 | 0.95 | 10 | 1.393 | 0.856 to 1.930 | 5/10 | 1.41 |
| 0.27 | 0.05 | 10 | 2.197 | 1.376 to 3.018 | 7/10 | 1.42 |
| 0.27 | 0.27 | 10 | 1.545 | 1.034 to 2.055 | 6/10 | 1.44 |
| 0.27 | 0.50 | 10 | 1.529 | 1.112 to 1.947 | 6/10 | 1.42 |
| 0.27 | 0.72 | 10 | 1.387 | 0.679 to 2.095 | 4/10 | 1.43 |
| 0.27 | 0.95 | 10 | 1.639 | 0.896 to 2.383 | 5/10 | 1.43 |
| 0.50 | 0.05 | 10 | 2.587 | 1.677 to 3.498 | 7/10 | 1.46 |
| 0.50 | 0.27 | 10 | 1.872 | 1.215 to 2.529 | 6/10 | 1.45 |
| 0.50 | 0.50 | 10 | 1.874 | 1.287 to 2.461 | 6/10 | 1.46 |
| 0.50 | 0.72 | 10 | 1.890 | 0.763 to 3.017 | 4/10 | 1.45 |
| 0.50 | 0.95 | 10 | 1.984 | 1.139 to 2.829 | 7/10 | 1.45 |
| 0.72 | 0.05 | 10 | 2.992 | 1.887 to 4.097 | 9/10 | 1.49 |
| 0.72 | 0.27 | 10 | 2.230 | 1.232 to 3.228 | 5/10 | 1.47 |
| 0.72 | 0.50 | 10 | 2.168 | 1.680 to 2.656 | 8/10 | 1.47 |
| 0.72 | 0.72 | 10 | 2.236 | 0.853 to 3.620 | 5/10 | 1.46 |
| 0.72 | 0.95 | 10 | 2.359 | 0.769 to 3.949 | 5/10 | 1.46 |
| 0.95 | 0.05 | 10 | 2.689 | 2.182 to 3.196 | 10/10 | 1.50 |
| 0.95 | 0.27 | 10 | 3.306 | 1.230 to 5.383 | 9/10 | 1.50 |
| 0.95 | 0.50 | 10 | 3.464 | 2.653 to 4.274 | 9/10 | 1.51 |
| 0.95 | 0.72 | 10 | 2.328 | 0.791 to 3.865 | 6/10 | 1.50 |
| 0.95 | 0.95 | 10 | 3.171 | 1.977 to 4.365 | 8/10 | 1.49 |

Mean stress is about 0.086 to 0.088 in every cell. Fusion events range from about 429 to 485 per
run and fission events from about 35 to 52.

## Phase boundary at 0.50 survival

| SNPH | STMN2 boundary | Status |
|---:|---:|---|
| 0.05 | 0.1625 | interpolated, grid-limited |
| 0.275 | 0.20 | interpolated, grid-limited |
| 0.50 | 0.20 | interpolated, grid-limited |
| 0.725 | 0.725 | interpolated, grid-limited |
| 0.95 | 0.05 | grid point |

The boundary is not monotonic in SNPH at 10 replicates. Treat it as grid-limited and
replicate-limited, not a sharp biological threshold.

## 10-seed comparison

| Scenario | n | Mean ATP | 95% CI | Survival | Mean stress | Mean size | Fused | Fissioned | Verdict |
|---|---:|---:|---|---:|---:|---:|---:|---:|---|
| Healthy | 10 | 1.770 | 1.194 to 2.345 | 6/10 | 0.087 | 1.44 | 448 | 45 | Survives |
| ALS-like | 10 | 1.060 | 0.675 to 1.445 | 2/10 | 0.088 | 1.40 | 433 | 51 | Collapse |
| Release the brake | 10 | 1.409 | 1.059 to 1.758 | 5/10 | 0.087 | 1.42 | 436 | 46 | Collapse |
| Dual rescue | 10 | 2.846 | 1.631 to 4.061 | 7/10 | 0.087 | 1.48 | 474 | 42 | Survives |

## Paired effects

| Effect | n | Mean difference | 95% CI | Positive seeds |
|---|---:|---:|---|---:|
| Release the brake - ALS-like | 10 | +0.3485 ATP | -0.124 to +0.821 | 80% |
| Dual rescue - ALS-like | 10 | +1.7858 ATP | +0.881 to +2.691 | 100% |
| Healthy - ALS-like | 10 | +0.7097 ATP | +0.127 to +1.292 | 80% |

## Observations

1. Fusion dominates the population dynamics at the default parameters. A 120 s run records about
   430 to 485 fusion events and 35 to 52 fission events, and the mean size rises to about 1.4 to 1.5
   times the initial size.
2. The three mechanisms interact. Larger mitochondria produce more ATP and therefore more stress,
   so mean stress rises from about 0.067 to about 0.087.
3. Releasing the brake still improves ATP, but the paired interval now crosses zero: +0.3485 ATP
   with a 95% interval of -0.124 to +0.821 and 80% of seeds improving. The release mean is below
   the threshold.
4. Dual rescue is the only condition whose mean and paired interval clear the threshold: mean 2.846
   ATP and +1.7858 ATP over ALS-like with 100% of seeds improving.
5. ALS-like collapses at 1.060 ATP with 2 of 10 seeds surviving. Healthy survives on the mean at
   1.770 ATP with 6 of 10 seeds.
6. The 0.50 boundary is not monotonic in SNPH at 10 replicates.

## Phase 13 mechanism ablation

The Explore ablation runs five configurations by four scenarios by 10 seeds, 120 s per run,
for 200 runs. It completed in 48.1 s. The same seeds are used in every configuration and
scenario. The reference configuration is all mechanisms at their defaults. The configuration
overrides are:

| Configuration | Overrides |
|---|---|
| All mechanisms | none |
| No stress field | `stress_production` 0, `stress_track_damage` 0, `stress_mito_damage` 0 |
| No fission or fusion | `fission_rate` 0, `fusion_rate` 0 |
| No motor cost | `motor_atp_cost` 0, `motor_detach` 0, `motor_attach` 10 |
| Core model | all three override sets together |

| Configuration | Scenario | n | Mean ATP | 95% CI | Survival | ATP p10 | ATP p50 | ATP p90 | Verdict |
|---|---|---:|---:|---|---:|---:|---:|---:|---|
| All mechanisms | Healthy | 10 | 1.770 | 1.194 to 2.345 | 6/10 | 0.836 | 1.817 | 2.621 | Survives |
| All mechanisms | ALS-like | 10 | 1.060 | 0.675 to 1.445 | 2/10 | 0.607 | 0.815 | 1.758 | Collapse |
| All mechanisms | Release the brake | 10 | 1.409 | 1.059 to 1.758 | 5/10 | 0.955 | 1.382 | 1.750 | Collapse |
| All mechanisms | Dual rescue | 10 | 2.846 | 1.631 to 4.061 | 7/10 | 1.203 | 2.708 | 4.722 | Survives |
| No stress field | Healthy | 10 | 2.158 | 0.815 to 3.501 | 4/10 | 0.622 | 1.220 | 4.569 | Collapse |
| No stress field | ALS-like | 10 | 1.224 | 0.750 to 1.698 | 3/10 | 0.597 | 1.089 | 2.153 | Collapse |
| No stress field | Release the brake | 10 | 1.526 | 1.283 to 1.769 | 5/10 | 1.267 | 1.583 | 1.857 | Survives |
| No stress field | Dual rescue | 10 | 4.551 | 2.505 to 6.596 | 10/10 | 2.030 | 4.124 | 8.994 | Survives |
| No fission or fusion | Healthy | 10 | 1.380 | 0.764 to 1.996 | 4/10 | 0.530 | 1.089 | 2.553 | Collapse |
| No fission or fusion | ALS-like | 10 | 1.159 | 0.832 to 1.486 | 2/10 | 0.679 | 1.066 | 1.572 | Collapse |
| No fission or fusion | Release the brake | 10 | 1.819 | 0.867 to 2.772 | 3/10 | 0.878 | 1.267 | 3.332 | Survives |
| No fission or fusion | Dual rescue | 10 | 3.226 | 2.202 to 4.251 | 9/10 | 1.820 | 2.939 | 5.334 | Survives |
| No motor cost | Healthy | 10 | 2.006 | 1.041 to 2.971 | 5/10 | 0.848 | 1.573 | 3.875 | Survives |
| No motor cost | ALS-like | 10 | 1.082 | 0.648 to 1.517 | 3/10 | 0.417 | 1.001 | 1.923 | Collapse |
| No motor cost | Release the brake | 10 | 1.490 | 1.106 to 1.873 | 5/10 | 0.959 | 1.435 | 2.042 | Collapse |
| No motor cost | Dual rescue | 10 | 2.919 | 1.949 to 3.889 | 9/10 | 1.604 | 2.516 | 4.494 | Survives |
| Core model | Healthy | 10 | 1.649 | 1.045 to 2.253 | 6/10 | 0.777 | 1.661 | 2.300 | Survives |
| Core model | ALS-like | 10 | 1.147 | 0.771 to 1.522 | 3/10 | 0.567 | 1.053 | 1.793 | Collapse |
| Core model | Release the brake | 10 | 1.622 | 1.178 to 2.066 | 6/10 | 0.969 | 1.611 | 2.164 | Survives |
| Core model | Dual rescue | 10 | 3.581 | 2.220 to 4.943 | 10/10 | 1.773 | 3.399 | 5.764 | Survives |

Configuration deltas are paired by seed against all mechanisms:

| Delta | Scenario | n | Mean difference | 95% CI | Positive seeds |
|---|---|---:|---:|---|---:|
| No stress field - all mechanisms | Healthy | 10 | +0.389 | -0.606 to +1.383 | 50% |
| No stress field - all mechanisms | ALS-like | 10 | +0.164 | -0.226 to +0.554 | 60% |
| No stress field - all mechanisms | Release the brake | 10 | +0.117 | -0.154 to +0.388 | 60% |
| No stress field - all mechanisms | Dual rescue | 10 | +1.705 | -0.083 to +3.493 | 80% |
| No fission or fusion - all mechanisms | Healthy | 10 | -0.390 | -0.703 to -0.077 | 10% |
| No fission or fusion - all mechanisms | ALS-like | 10 | +0.099 | -0.212 to +0.409 | 70% |
| No fission or fusion - all mechanisms | Release the brake | 10 | +0.411 | -0.528 to +1.351 | 50% |
| No fission or fusion - all mechanisms | Dual rescue | 10 | +0.381 | -0.982 to +1.743 | 70% |
| No motor cost - all mechanisms | Healthy | 10 | +0.236 | -0.374 to +0.846 | 50% |
| No motor cost - all mechanisms | ALS-like | 10 | +0.022 | -0.378 to +0.423 | 30% |
| No motor cost - all mechanisms | Release the brake | 10 | +0.081 | -0.113 to +0.276 | 60% |
| No motor cost - all mechanisms | Dual rescue | 10 | +0.073 | -1.159 to +1.304 | 60% |
| Core model - all mechanisms | Healthy | 10 | -0.120 | -0.601 to +0.360 | 40% |
| Core model - all mechanisms | ALS-like | 10 | +0.087 | -0.124 to +0.297 | 40% |
| Core model - all mechanisms | Release the brake | 10 | +0.214 | -0.270 to +0.698 | 60% |
| Core model - all mechanisms | Dual rescue | 10 | +0.735 | -0.459 to +1.930 | 80% |

Pearson correlations with distal ATP over 200 per-run finals:

| Observable | n | Pearson r |
|---|---:|---:|
| Mean track integrity | 200 | +0.573 |
| Jam density | 200 | -0.322 |
| Mean mitochondrial health | 200 | +0.122 |
| Mean stress | 200 | -0.112 |
| Mean mitochondrial size | 200 | +0.067 |
| Attached fraction | 200 | +0.115 |

Observations:

1. The `all` configuration reproduces the 10-seed comparison exactly: Healthy 1.770,
   ALS-like 1.060, Release the brake 1.409, and Dual rescue 2.846.
2. Dual rescue is the highest mean in every configuration, from 2.846 with all mechanisms
   to 4.551 with no stress field, and it survives in 7 to 10 of 10 seeds per configuration.
   Under this calibration, the combined intervention is the most stable strong condition.
3. Disabling fission and fusion is the only configuration delta whose interval is entirely
   below zero: Healthy -0.390 ATP, 95% CI -0.703 to -0.077, with 10% positive seeds.
   That supports a real contribution of fission/fusion dynamics to the healthy baseline,
   but the effect is not consistent across scenarios.
4. Removing the stress field produces the largest dual-rescue mean increase, +1.705 ATP,
   but the interval nearly touches zero (-0.083 to +3.493) and the healthy interval is very
   wide, so the ablation does not settle the stress contribution.
5. Mean track integrity has the strongest observational correlation with distal ATP (+0.573),
   followed by jam density (-0.322). The other correlations are weak. These are not causal
   effects and do not rank the mechanisms by themselves.
6. Time to threshold did not discriminate: every group reports p10/p50/p90 of 1.0/1.0/1.1 s
   and 100% crossed, because distal ATP starts below the survival threshold during initial
   equilibration. Treat that field as a startup-transient marker until its definition is
   changed; it is not evidence about mechanism timing.

## Parameter sensitivity screening

The Explore sensitivity job is a Morris-style one-at-a-time screen over live parameters.
It ran 288 runs (32 live parameters x low/base/high x 3 seeds, 120 s) in 66.1 s. The base
controller for this screen is the Healthy preset, so the base summary should be read as the
Healthy baseline, not the ALS-like state.

Top absolute effects (distal ATP change from low to high):

| Rank | Parameter | Evidence class | Low | Base | High | Mean low | Mean base | Mean high | Effect |
|---:|---|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | `atp_decay` | `output_unit` | 0.000 | 0.500 | 1.750 | 687.145 | 1.948 | 0.084 | -687.060 |
| 2 | `track_catastrophe` | `reference_informed` | 0.000 | 0.005 | 0.030 | 12.996 | 1.948 | 0.803 | -12.192 |
| 3 | `nmj_demand` | `output_unit` | 0.000 | 1.000 | 6.000 | 3.387 | 1.948 | 0.070 | -3.317 |
| 4 | `fission_health` | `model_proxy` | 0.250 | 0.500 | 0.750 | 1.900 | 1.948 | 4.090 | +2.190 |
| 5 | `health_decay` | `reference_informed` | 0.000 | 0.002 | 0.0145 | 2.094 | 1.948 | 0.000 | -2.094 |
| 6 | `stress_decay` | `model_proxy` | 0.000 | 0.500 | 1.750 | 0.588 | 1.948 | 2.160 | +1.572 |
| 7 | `dynein_fast` | `literature_range` | 0.295 | 0.770 | 1.245 | 2.711 | 1.948 | 1.260 | -1.451 |
| 8 | `stress_production` | `model_proxy` | 0.000 | 0.005 | 0.030 | 2.121 | 1.948 | 0.922 | -1.199 |
| 9 | `atp_production` | `output_unit` | 3.500 | 6.000 | 8.500 | 1.010 | 1.948 | 2.127 | +1.117 |
| 10 | `stress_track_damage` | `model_proxy` | 0.000 | 0.002 | 0.027 | 2.105 | 1.948 | 1.057 | -1.048 |

Observations:

1. The ranking is dominated by bookkeeping and threshold parameters. `atp_decay`, `nmj_demand`,
   and `atp_production` are `output_unit` parameters: changing them changes the ATP pool
   definition and the survival target directly, so a large effect there is not a biological
   discovery.
2. The top two rows are degenerate screen extremes, not tuned biology. Setting `atp_decay`
   to 0 removes ATP clearance, and setting `track_catastrophe` to 0 removes track loss.
   The next sensitivity iteration should use bounded relative or log perturbations around
   each default instead of spec-minimum extremes.
3. The stress field matters under this screen: faster stress clearance raises distal ATP
   (+1.572), more stress production lowers it (-1.199), and more stress track damage lowers it
   (-1.048). All three are `model_proxy` parameters, so this is a within-model sensitivity
   statement, not a measured stress effect.
4. Fission/fusion parameters also screen strongly (`fission_health` +2.190, `fusion_rescue`
   +0.926, `fission_rate` +0.899, `fusion_rate` +0.809). Combined with the ablation delta,
   this makes the fission/fusion pathway a priority for proper calibration before any claim.
5. `dynein_fast` is the strongest literature-range parameter in the top 10 (-1.451), but its
   low/high step is a model speed step, not a new measured value.

## Revised bounded-step sensitivity screen

The first screen used quarter-span steps and could reach spec-minimum degeneracies. The
method was revised to bounded multiplicative steps: positive defaults are run at half and
double the default, clamped to the parameter spec. The revised screen also ran 288 runs
(32 live parameters x low/base/high x 3 seeds, 120 s) in 66.1 s, using the Healthy preset as
the base controller.

Top absolute effects under the revised steps:

| Rank | Parameter | Evidence class | Low | Base | High | Mean low | Mean base | Mean high | Effect |
|---:|---|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | `atp_decay` | `output_unit` | 0.250 | 0.500 | 1.000 | 6.620 | 1.948 | 0.429 | -6.192 |
| 2 | `track_catastrophe` | `reference_informed` | 0.0025 | 0.005 | 0.010 | 4.785 | 1.948 | 1.436 | -3.349 |
| 3 | `fusion_rescue` | `reference_informed` | 0.050 | 0.100 | 0.200 | 1.347 | 1.948 | 3.404 | +2.058 |
| 4 | `kinesin_fast` | `literature_range` | 0.385 | 0.770 | 1.540 | 1.595 | 1.948 | 3.618 | +2.023 |
| 5 | `atp_production` | `output_unit` | 3.000 | 6.000 | 10.000 | 1.101 | 1.948 | 2.934 | +1.833 |
| 6 | `nmj_demand` | `output_unit` | 0.500 | 1.000 | 2.000 | 3.118 | 1.948 | 1.396 | -1.722 |
| 7 | `health_decay` | `reference_informed` | 0.001 | 0.002 | 0.004 | 2.914 | 1.948 | 1.310 | -1.604 |
| 8 | `atp_diffusion` | `output_unit` | 2.500 | 5.000 | 5.000 | 0.863 | 1.948 | 1.948 | +1.085 |
| 9 | `stmn2` | `model_proxy` | 0.175 | 0.350 | 0.700 | 1.574 | 1.948 | 2.563 | +0.989 |
| 10 | `dynein_slow` | `literature_range` | 0.180 | 0.360 | 0.720 | 2.189 | 1.948 | 1.264 | -0.925 |

Phase 15 accept-or-retune decisions after the revised screen:

| Mechanism | Decision | Reason |
|---|---|---|
| ATP/NMJ bookkeeping (`atp_*`, `nmj_*`) | Accept | These define the ATP scale and survival target. Their large effects are expected and are not biological evidence. |
| Track catastrophe/repair | Accept defaults; prioritize calibration | `track_catastrophe` is the strongest non-bookkeeping effect and track integrity has the strongest EDA correlation (+0.573). Replace the reference-informed rate with a published value and unit before any retune. |
| Stress field | Accept defaults; prioritize proxy calibration | Bounded effects remain material (`stress_decay` +0.849), but all stress parameters are `model_proxy`, so no measured stress retune is justified yet. |
| Fission/fusion | Accept defaults; prioritize calibration | `fusion_rescue` is the strongest biological-pathway effect (+2.058) in the revised screen. Fission/fusion health, distance, size, and rescue remain proxies or reference-informed targets. |
| Motors | Accept defaults | Motor parameters are moderate in the revised screen. Literature-range speeds are already bounded by the 0.3 to 1.0 um/s context range; no retune from sensitivity alone. |

No parameter default was changed in this phase.

## Global sensitivity screen

The Explore global sensitivity job samples all live parameters jointly with a Latin
hypercube over the bounded low/high steps and ranks Pearson and Spearman correlations with
distal ATP. A 64-sample screen completed in 16.0 s using the Healthy preset.

Top absolute Spearman correlations:

| Rank | Parameter | Evidence class | Pearson r | Spearman r |
|---:|---|---|---:|---:|
| 1 | `atp_decay` | `output_unit` | -0.351 | -0.424 |
| 2 | `atp_production` | `output_unit` | +0.275 | +0.382 |
| 3 | `nmj_demand` | `output_unit` | -0.212 | -0.289 |
| 4 | `dynein_slow` | `literature_range` | -0.230 | -0.288 |
| 5 | `kinesin_fast` | `literature_range` | +0.306 | +0.251 |
| 6 | `snph_release` | `model_proxy` | -0.108 | -0.248 |
| 7 | `fission_rate` | `reference_informed` | +0.228 | +0.237 |
| 8 | `health_decay` | `reference_informed` | -0.240 | -0.230 |
| 9 | `track_catastrophe` | `reference_informed` | -0.246 | -0.217 |
| 10 | `stress_production` | `model_proxy` | -0.025 | -0.209 |

The global screen tempers the one-at-a-time ranking. Output-unit bookkeeping still dominates.
Among literature-range parameters, motor speeds rank highest. `stmn2` is only +0.089 by
Spearman across the joint sample, so the selected goal should not be read as a claim that
STMN2 alone dominates the joint parameter space.

## Sobol variance-based sensitivity

The Sobol job uses Saltelli A/B/AB sampling over eight key mechanism parameters
(`stmn2`, `snph_anchor`, `snph_release`, `track_catastrophe`, `track_repair`,
`stress_production`, `fission_rate`, `fusion_rate`) inside the bounded low/high steps.
A 64-base-sample screen completed 640 runs in 145.2 s using the Healthy preset. The
estimator uses `f0² = mean(A·B)` and was checked with a dominant-variable regression test.

| Rank | Parameter | Evidence class | First order | Total effect |
|---:|---|---|---:|---:|
| 1 | `stmn2` | `model_proxy` | -0.188 | +0.756 |
| 2 | `fusion_rate` | `reference_informed` | +0.150 | +0.545 |
| 3 | `snph_release` | `model_proxy` | +0.022 | +0.540 |
| 4 | `snph_anchor` | `model_proxy` | +0.472 | +0.498 |
| 5 | `track_catastrophe` | `reference_informed` | +0.228 | +0.480 |
| 6 | `stress_production` | `model_proxy` | -0.127 | +0.450 |
| 7 | `track_repair` | `reference_informed` | +0.369 | -0.326 |
| 8 | `fission_rate` | `reference_informed` | -0.055 | +0.075 |

First-order indices sum to 0.872. The decomposition is therefore usable as a within-model
screen, but total effects remain noisy at this sample size: `track_repair` is negative and
several totals share interaction variance. Treat Sobol here as a prioritization tool for
calibration, not as a precise variance apportionment. The next rigor iteration should use
quasi-random Sobol sequences and larger base samples.

## Revised quasi-random Sobol screen

The Sobol sampler was revised from independent LHS matrices to scrambled Halton
quasi-random points. The estimator was rechecked with a dominant-variable regression test.
A 64-base-sample screen completed 640 runs in 150.3 s using the Healthy preset.

| Rank | Parameter | Evidence class | First order | Total effect |
|---:|---|---|---:|---:|
| 1 | `track_catastrophe` | `reference_informed` | +0.100 | +0.665 |
| 2 | `track_repair` | `reference_informed` | -0.261 | +0.623 |
| 3 | `fusion_rate` | `reference_informed` | -0.114 | +0.309 |
| 4 | `fission_rate` | `reference_informed` | -0.113 | +0.249 |
| 5 | `stmn2` | `model_proxy` | -0.113 | +0.225 |
| 6 | `snph_anchor` | `model_proxy` | +0.719 | +0.195 |
| 7 | `snph_release` | `model_proxy` | -0.055 | +0.116 |
| 8 | `stress_production` | `model_proxy` | +0.128 | +0.031 |

First-order indices sum to 0.292, lower than the LHS screen, and several first-order
estimates are negative. The total-effect ranking is therefore still a prioritization
screen, not a precise apportionment. It does shift the emphasis toward the track and
fission/fusion pathway: the top four total effects are all `reference_informed` parameters.
The next rigor iteration should repeat the screen with independent shifts and larger base
samples before using Sobol totals to rank mechanisms.

## Demand-site delivery horizon (Phase 18 probe)

This probe asks a question the model could not ask before demand-site halting existed:
does parking mitochondria near the distal demand site raise distal ATP? Five seeds per cell,
120 s, healthy preset parameters, stopping probability 0.30 and restart 0.05 1/s.

| Distance from synapse | Mean distal ATP |
|---|---:|
| No demand halting (ps = 0) | 2.201 |
| 5 um | 2.201 |
| 10 um | 2.201 |
| 20 um | 2.148 |
| 50 um | 1.060 |
| 100 um | 0.852 |

The same pattern holds in the ALS-like and dual-rescue presets. Disabling stress production
at the 100 um zone does not rescue the result (0.848 ATP), so the collapse is not a stress
artifact.

Mechanism: ATP decays at 0.50 1/s and diffuses at 5 bin^2/s, which gives a decay length of
sqrt(5 / 0.50) = 3.16 bins, about 16 um on a 5 um grid. Mitochondria parked further than about
one decay length from the synapse cannot feed it: their ATP decays before it reaches the
terminal bin. Parking at 5 to 20 um is neutral; parking at 50 to 100 um starves the terminal.

Interpretation, stated as a model prediction and not a biological measurement:

1. Demand-site halting has a distance budget. It is safe within roughly one ATP decay length
   of the synapse and harmful beyond it.
2. Halting alone does not increase ATP at any tested distance. It can only avoid a penalty.
   Raising distal ATP still requires more mitochondria, healthier cargo, or higher production.
3. The result is a testable interaction for the goal: releasing the SNPH brake while
   demand-stopping far from the synapse can move mitochondria from one parked pool into
   another and still fail.

Probe file: `internal/bio/demand_experiment_test.go` (deterministic, 5 seeds, logs the table).

### Is this known, and how much does it count?

Literature check (read, not imported):

- ATP diffusion in long axons is repeatedly described as limited, and mitochondria are
  described as positioned at high-demand sites. Reviews and primary papers state that local
  mitochondria are needed because ATP cannot travel far. This makes the qualitative result
  expected, not novel.
- The quantitative form is the standard reaction-diffusion decay length,
  sqrt(D / k). That is textbook physics applied to a modeled axon, not a new law.
- The creatine kinase / phosphocreatine shuttle is well documented as a spatial energy
  buffer that overcomes ATP diffusion limits. This model omits it, so the 16 um horizon is a
  property of these assumptions, not a measurement of a real axon.

Methodology and assumptions audit:

| Assumption | Effect on the result | Risk |
|---|---|---|
| ATP is one scalar per bin with first-order decay and Fickian diffusion | Sets the 16 um horizon directly | High: real axons buffer ATP with PCr and local glycolysis |
| No phosphocreatine shuttle, no glycolysis | Removes the dominant spatial energy buffer | High: horizon is likely an underestimate of reach |
| ATP production is added to the cargo bin only | Parking distance matters strongly | Medium: real mitochondria couple to local ATPases |
| Demand zone is a fixed distance from the terminal | The tested knob is the hypothesis itself | Medium: circular if the zone is not independently justified |
| 5 seeds, 120 s, one preset per cell | Means are stable within the probe but unquantified | Medium: no intervals reported yet |
| Stress production disabled control | Rules out oxidative damage as the cause | Low: control was run |

Score, on a 1 to 5 scale:

| Axis | Score | Reason |
|---|---:|---|
| Real within the model | 5/5 | Deterministic, reproducible, stress-controlled, monotone in distance |
| Substantial for the project | 3/5 | Changes the Phase 18 default zone, gives a testable prediction, but no external data |
| Novel as science | 1/5 | Diffusion-limited ATP supply and local mitochondrial positioning are established |
| Overall contribution | 2/5 | A model design constraint, not a discovery |

Verdict: record it as a design constraint and a presentation point, not a breakthrough. The
honest claim is: in this model, demand-site parking is only safe within about one ATP decay
length of the synapse; adding a phosphocreatine shuttle is the obvious next test of whether
that bound survives a more realistic energy buffer.

## Multi-shift Sobol stability

Sobol indices were repeated with two independent Halton shifts (32 base samples each, 640
runs, 150.2 s). The table reports the median across shifts with the observed range.

| Rank | Parameter | Evidence class | First order (median, range) | Total effect (median, range) |
|---:|---|---|---|---|
| 1 | `track_catastrophe` | `reference_informed` | +0.214 [0.014, 0.415] | +0.684 [0.642, 0.726] |
| 2 | `fusion_rate` | `reference_informed` | -0.135 [-0.451, 0.182] | +0.660 [0.088, 1.233] |
| 3 | `stmn2` | `model_proxy` | +0.243 [-0.138, 0.625] | +0.469 [-0.110, 1.048] |
| 4 | `snph_release` | `model_proxy` | +0.040 [-0.096, 0.176] | +0.331 [-0.067, 0.730] |
| 5 | `snph_anchor` | `model_proxy` | +0.538 [0.052, 1.024] | +0.296 [-0.257, 0.849] |
| 6 | `track_repair` | `reference_informed` | +0.249 [-0.144, 0.641] | +0.279 [-0.064, 0.623] |
| 7 | `fission_rate` | `reference_informed` | +0.488 [0.326, 0.649] | +0.213 [-0.212, 0.639] |
| 8 | `stress_production` | `model_proxy` | +0.429 [0.159, 0.699] | +0.156 [-0.230, 0.543] |

Interpretation:

1. Only `track_catastrophe` has a total-effect interval entirely above zero
   (0.642 to 0.726). It is the one parameter this screen robustly implicates.
2. `fusion_rate` and `stmn2` medians are large but their intervals include zero
   (`fusion_rate` 0.088 to 1.233; `stmn2` -0.110 to 1.048). Their rank is unstable at this
   budget, so they cannot be called dominant yet.
3. The wide ranges quantify the sampling noise that made the single-shift screens
   overconfident. Reporting medians with ranges is now the default multi-shift behavior.
4. Raising base samples to 64 with two shifts would exceed the 800-step job cap with eight
   parameters (64 x 2 x 10 = 1280). The next rigor step is batched job execution rather than
   silently truncating the design.

## Does the horizon survive a phosphocreatine shuttle?

The delivery-horizon result above is sensitive to how energy moves. Real neurons buffer ATP with
the creatine kinase / phosphocreatine shuttle, which the ATP-only model omits. I added a
coarse-grained PCr pool: excess ATP loads into PCr, PCr diffuses faster than ATP, and the
terminal regenerates ATP from PCr. Shuttle off reproduces the original model.

Five seeds per cell, 120 s, healthy preset, stopping probability 0.30:

| Case | Mean distal ATP | Survived |
|---|---:|---:|
| No parking, shuttle on | 2.501 | 5/5 |
| Parking at 15 um, shuttle off | 2.201 | 4/5 |
| Parking at 15 um, shuttle on | 2.501 | 5/5 |
| Parking at 100 um, shuttle off | 0.852 | 0/5 |
| Parking at 100 um, shuttle on | 3.798 | 5/5 |

The 16 um horizon is not a robust property of the biology model. It is a property of ATP-only
transport. With a PCr shuttle, parking 100 um from the synapse not only rescues the terminal, it
produces the highest distal ATP in the probe, because parked cargo keep producing and PCr carries
the energy the rest of the way.

Caveats, stated plainly:

- The PCr pool has no capacity limit and no decay in this implementation. Over 120 s it can act
  as an unbounded battery. A finite pool (about 30 mM in cells) would bound the benefit.
- Shuttle rate 1/s and PCr diffusion 10 bin^2/s are proxies, not measured values.
- Loading only above 1 ATP per bin is a modeling choice, not a measured CK equilibrium.
- Five seeds, healthy preset, no intervals.

What this means for the earlier finding, and for its score:

1. The horizon result is real within the ATP-only model but not robust to a known omitted
   mechanism. Its external novelty score stays 1/5, and its robustness claim drops.
2. The more defensible contribution is methodological: distal ATP conclusions in this model are
   highly sensitive to the energy-transport assumption. Any SNPH or parking claim must state
   whether a PCr shuttle is on.
3. The next test is a finite PCr pool with a capacity cap and a comparison at several shuttle
   rates. Until then, do not present the horizon as a biological prediction.

## Finite phosphocreatine pool

The unbounded shuttle overstated the rescue. This version caps each bin at 30 ATP-equivalent of
PCr and adds 0.01 1/s decay. Five seeds, 120 s, healthy preset, shuttle on at 1 1/s.

| Case | Mean distal ATP | Survived |
|---|---:|---:|
| No parking, cap 30 | 1.942 | 5/5 |
| Parking 100 um, cap 30 | 1.549 | 5/5 |
| Parking 100 um, cap 5 | 1.508 | 4/5 |
| Parking 100 um, cap 30, decay 0.10 1/s | 1.547 | 5/5 |

Conclusions that survive all three probes:

1. Without a shuttle, parking 100 um from the synapse collapses the terminal (0.852 ATP, 0/5).
2. With a finite shuttle, the same parking survives (1.549 ATP, 5/5), but it underperforms
   leaving mitochondria mobile (1.942 ATP, 5/5).
3. The honest claim is therefore narrow: demand-site parking is only viable when a PCr-like
   buffer exists, and even then it is not better than leaving cargo in transport. The earlier
   "parking horizon" is an ATP-only artifact, and the "shuttle rescue" is an upper bound at
   infinite pool size.
4. Pool size between 5 and 30 and faster decay change the result by about 0.04 ATP, less than
   the gap to the no-parking case.

These are model predictions with proxy shuttle parameters and five seeds. No interval is
reported yet. The next rigor step is a shuttle-rate and capacity grid with common seeds and
bootstrap intervals, not a wider claim.

## Bootstrap phase-boundary intervals

Sweep boundary points now include bootstrap 95% CIs from 1000 deterministic binomial
resamples of the cell survival outcomes. A fresh 5 x 5 x 10 sweep (250 runs, 14.0 s) gave:

| SNPH | STMN2 boundary | Bootstrap 95% CI | Method |
|---:|---:|---:|---|
| 0.05 | 0.16 | 0.05 to 0.35 | interpolated, grid-limited |
| 0.27 | 0.20 | 0.05 to 0.64 | interpolated, grid-limited |
| 0.50 | 0.20 | 0.05 to 0.54 | interpolated, grid-limited |
| 0.72 | 0.73 | 0.05 to 0.95 | interpolated, grid-limited |
| 0.95 | 0.05 | 0.05 to 0.73 | grid point |

The intervals are wide and remain grid-limited. They are a sampling-uncertainty statement
for the coarse grid, not a continuous boundary measurement.

## Calibration gate 2026-12-08 (corrected model baseline)

This record supersedes the Phase 12a-12c scenario means as the current calibration baseline. It
runs the four preset scenarios with seeds 1 to 10 at 120 s under three deliberate changes that
landed together on `feat/phase22-breakage`: the motor velocity de-compounding fix, load-gated
discrete track breakage (`break_threshold` 3, quadratic load scaling, total-cargo load proxy,
hard stall on broken bins), and `snph_anchor` 0.62.

| Scenario | Mean distal ATP | SD | Survival (of 10) |
|---|---:|---:|---:|
| Healthy (baseline) | 13.48 | 3.35 | 10/10 |
| ALS-like (STMN2 loss + SNPH brake) | 10.91 | 3.63 | 10/10 |
| Release (STMN2 loss + SNPH release) | 13.09 | 4.56 | 10/10 |
| Dual rescue | 15.41 | 5.12 | 10/10 |

Interpretation: under the corrected model all four scenarios sustain distal ATP above 1.50. The
ALS-like scenario is the lowest mean and dual rescue the highest, but the differences are small
relative to the seed spread and the old ALS-like collapse is not reproduced. The pre-fix collapse
was substantially an artifact of the velocity-compounding bug, which multiplied the track factor
each tick and froze cargo on damaged stretches; the corrected model removes that amplification.
The STMN2 x SNPH question remains testable through relative sweep differences with smaller effect
sizes. The confirmation families in RESULTS.md (seeds 101-110 and 201-210) were run on the
pre-fix model and stay on record as historical.

## Calibration gate 2026-12-08 (Phase 23: activity-dependent transport)

Runs the four preset scenarios with seeds 1 to 10 at 120 s under the Phase 23 defaults: the
Phase 22 corrected model plus a stochastic distal activity signal (`activity_rate` 2.0 1/s,
`activity_decay` 0.5 1/s) that docks anterograde mitochondria in the demand zone
(`activity_stop_prob` 0.05) and holds SNPH-anchored cargo there (`activity_anchor_bonus` 0.30).

| Scenario | Mean distal ATP | SD | Survival (of 10) | Activity state | Docked | Break events |
|---|---:|---:|---:|---:|---:|---:|
| Healthy (baseline) | 11.66 | 3.75 | 10/10 | 0.87 | 0.3 | 8.4 |
| ALS-like (STMN2 loss + SNPH brake) | 10.33 | 2.90 | 10/10 | 0.76 | 1.0 | 9.5 |
| Release (STMN2 loss + SNPH release) | 13.64 | 4.06 | 10/10 | 0.72 | 0.1 | 11.2 |
| Dual rescue | 15.16 | 5.55 | 10/10 | 0.81 | 0.4 | 7.7 |

Interpretation: with activity on, all four scenarios still sustain distal ATP above 1.50, and the
ALS-like mean stays the lowest (10.33) with the highest docked count (1.0), consistent with the
SNPH brake immobilizing mitochondria under firing. The activity signal is near-saturated (rate
2.0 1/s against decay 0.5 1/s gives an expected level of 4, clamped to 1), and the docking rates
are mild at the defaults, so the phase records activity as a mild distal modulator rather than a
restored ALS-like deficit. This matches the Phase 23 plan's Q3 default: accept and record the
phenotype.

## Confirmation v3 2026-12-08 (historical)

Seeds 301-310, 120 s, corrected model, analysis-v2 rules with the degenerate-contrast exclusion.

| Scenario | Mean distal ATP | SD | Survival (of 10) |
|---|---:|---:|---:|
| Healthy | 13.625 | 4.522 | 10/10 |
| ALS-like | 10.365 | 3.160 | 10/10 |
| Release | 14.984 | 3.737 | 10/10 |
| Dual rescue | 12.892 | 4.560 | 10/10 |

H1 unresolved (dual minus ALS-like +2.527, inside MDE 7.716; adjusted interval crosses zero);
H2 supported (2000/3000 um); H3 unresolved (shuttle contrasts zero-variance). Full table in
RESULTS.md; this block is the only current-claims confirmation.

## Confirmation v4 on the docked model (2026-12-08)

The Phase 25 model adds mid-axon SNPH docking. F1 uses held-out seeds 401-710 (310 per cell);
F2, F3, and F5 use 401-410. Means:

| Scenario | n | Distal ATP | SD | Survival | Stationary |
|---|---:|---:|---:|---:|---:|
| Healthy | 310 | 4.909 | - | 285/310 | 0.615 |
| ALS-like | 310 | 0.884 | - | 19/310 | 0.953 |
| Release | 310 | 15.551 | - | 308/310 | 0.017 |
| STMN2 rescue with brake | 310 | 0.883 | - | 20/310 | 0.953 |
| Dual rescue | 310 | 15.861 | - | 310/310 | 0.129 |
| ALS-like docking off | 10 | 10.741 | - | 10/10 | 0.072 |

H1 unresolved: dual minus release +0.309, adjusted interval [-0.363, +0.981], inside the realized
F1 MDE of 1.186; dual minus STMN2 rescue +14.978. H2 supported (2000/3000 um). H3 supported in the
ALS-like grid as exploratory. H5 supported: docking on minus off -9.712 ATP, adjusted interval
[-11.750, -7.674], jam density 0.787 vs 0.094. Goal decision: adopt H5 as the primary goal; keep
the combination claim on record as unresolved. Full table in RESULTS.md.

## Phase 28 current-model rebaseline 2026-12-08

Descriptive calibration record, not a confirmation. Frozen Phase 25 docked model, golden gate green
before the runs. Server command:

```bash
go run ./cmd/als-sim -addr 127.0.0.1:18083 -data-dir data -log-level warn
```

Phase sweep request:

```json
{"stmn2_min":0.05,"stmn2_max":0.95,"stmn2_steps":9,"snph_min":0.05,"snph_max":0.95,"snph_steps":9,"duration_s":120,"seed":7,"mito_count":800,"replicates":10,"threshold":1.5,"nmj_health_threshold":0.5}
```

Saved run `sweep-1796769384231764937-sweep-1`: 810 runs in 56 s, seed 7, 10 replicates per cell.

### Full phase map

| STMN2 | SNPH | n | Mean ATP | 95% CI | Survival | Track | Jam | Stationary |
|---:|---:|---:|---:|---|---:|---:|---:|---:|
| 0.05 | 0.05 | 10 | 15.904 | 12.633 to 19.174 | 10/10 | 0.976 | 0.026 | 0.018 |
| 0.05 | 0.16 | 10 | 17.096 | 14.308 to 19.883 | 10/10 | 0.976 | 0.100 | 0.066 |
| 0.05 | 0.27 | 10 | 15.946 | 13.050 to 18.842 | 10/10 | 0.975 | 0.176 | 0.128 |
| 0.05 | 0.39 | 10 | 13.776 | 10.882 to 16.670 | 10/10 | 0.976 | 0.270 | 0.204 |
| 0.05 | 0.50 | 10 | 12.037 | 9.998 to 14.075 | 10/10 | 0.976 | 0.356 | 0.304 |
| 0.05 | 0.61 | 10 | 9.698 | 7.012 to 12.384 | 10/10 | 0.976 | 0.456 | 0.416 |
| 0.05 | 0.72 | 10 | 5.327 | 3.806 to 6.847 | 8/10 | 0.976 | 0.564 | 0.563 |
| 0.05 | 0.84 | 10 | 3.429 | 2.390 to 4.467 | 6/10 | 0.976 | 0.653 | 0.718 |
| 0.05 | 0.95 | 10 | 1.516 | 1.049 to 1.982 | 3/10 | 0.977 | 0.746 | 0.881 |
| 0.16 | 0.05 | 10 | 16.351 | 13.322 to 19.381 | 10/10 | 0.977 | 0.026 | 0.018 |
| 0.16 | 0.16 | 10 | 16.876 | 14.219 to 19.533 | 10/10 | 0.977 | 0.099 | 0.068 |
| 0.16 | 0.27 | 10 | 16.058 | 12.654 to 19.463 | 10/10 | 0.977 | 0.181 | 0.129 |
| 0.16 | 0.39 | 10 | 13.677 | 10.807 to 16.547 | 10/10 | 0.977 | 0.279 | 0.209 |
| 0.16 | 0.50 | 10 | 12.043 | 10.049 to 14.038 | 10/10 | 0.977 | 0.364 | 0.305 |
| 0.16 | 0.61 | 10 | 9.634 | 7.046 to 12.222 | 10/10 | 0.977 | 0.456 | 0.428 |
| 0.16 | 0.72 | 10 | 5.287 | 3.983 to 6.591 | 9/10 | 0.978 | 0.567 | 0.573 |
| 0.16 | 0.84 | 10 | 3.389 | 2.370 to 4.408 | 6/10 | 0.978 | 0.645 | 0.714 |
| 0.16 | 0.95 | 10 | 1.283 | 0.901 to 1.666 | 4/10 | 0.978 | 0.758 | 0.884 |
| 0.27 | 0.05 | 10 | 17.109 | 13.736 to 20.482 | 10/10 | 0.978 | 0.026 | 0.018 |
| 0.27 | 0.16 | 10 | 17.116 | 14.757 to 19.474 | 10/10 | 0.979 | 0.097 | 0.065 |
| 0.27 | 0.27 | 10 | 16.135 | 12.755 to 19.515 | 10/10 | 0.979 | 0.183 | 0.131 |
| 0.27 | 0.39 | 10 | 13.676 | 10.596 to 16.756 | 9/10 | 0.978 | 0.274 | 0.213 |
| 0.27 | 0.50 | 10 | 12.232 | 10.141 to 14.322 | 10/10 | 0.978 | 0.342 | 0.290 |
| 0.27 | 0.61 | 10 | 9.683 | 7.239 to 12.127 | 10/10 | 0.979 | 0.464 | 0.426 |
| 0.27 | 0.72 | 10 | 5.065 | 3.694 to 6.437 | 9/10 | 0.979 | 0.553 | 0.562 |
| 0.27 | 0.84 | 10 | 3.539 | 2.336 to 4.741 | 7/10 | 0.979 | 0.665 | 0.731 |
| 0.27 | 0.95 | 10 | 1.387 | 0.936 to 1.837 | 3/10 | 0.979 | 0.743 | 0.883 |
| 0.39 | 0.05 | 10 | 16.596 | 13.212 to 19.980 | 10/10 | 0.980 | 0.028 | 0.020 |
| 0.39 | 0.16 | 10 | 17.961 | 15.045 to 20.876 | 10/10 | 0.980 | 0.094 | 0.064 |
| 0.39 | 0.27 | 10 | 16.111 | 13.002 to 19.220 | 10/10 | 0.980 | 0.181 | 0.130 |
| 0.39 | 0.39 | 10 | 14.630 | 11.306 to 17.953 | 10/10 | 0.980 | 0.252 | 0.196 |
| 0.39 | 0.50 | 10 | 12.367 | 9.713 to 15.021 | 10/10 | 0.980 | 0.362 | 0.301 |
| 0.39 | 0.61 | 10 | 9.643 | 7.451 to 11.836 | 10/10 | 0.980 | 0.459 | 0.419 |
| 0.39 | 0.72 | 10 | 5.473 | 3.723 to 7.223 | 9/10 | 0.980 | 0.571 | 0.573 |
| 0.39 | 0.84 | 10 | 3.188 | 2.390 to 3.985 | 6/10 | 0.980 | 0.654 | 0.717 |
| 0.39 | 0.95 | 10 | 1.462 | 0.985 to 1.939 | 4/10 | 0.980 | 0.746 | 0.882 |
| 0.50 | 0.05 | 10 | 16.200 | 12.997 to 19.403 | 10/10 | 0.981 | 0.025 | 0.018 |
| 0.50 | 0.16 | 10 | 17.705 | 15.319 to 20.091 | 10/10 | 0.981 | 0.099 | 0.066 |
| 0.50 | 0.27 | 10 | 16.486 | 13.277 to 19.696 | 10/10 | 0.981 | 0.187 | 0.130 |
| 0.50 | 0.39 | 10 | 14.191 | 11.036 to 17.346 | 10/10 | 0.981 | 0.268 | 0.203 |
| 0.50 | 0.50 | 10 | 12.872 | 10.265 to 15.480 | 10/10 | 0.981 | 0.352 | 0.304 |
| 0.50 | 0.61 | 10 | 9.517 | 6.980 to 12.055 | 10/10 | 0.981 | 0.458 | 0.418 |
| 0.50 | 0.72 | 10 | 5.879 | 4.028 to 7.731 | 9/10 | 0.981 | 0.561 | 0.558 |
| 0.50 | 0.84 | 10 | 3.206 | 2.507 to 3.905 | 7/10 | 0.981 | 0.657 | 0.714 |
| 0.50 | 0.95 | 10 | 1.505 | 1.076 to 1.935 | 5/10 | 0.982 | 0.747 | 0.884 |
| 0.61 | 0.05 | 10 | 16.365 | 13.472 to 19.258 | 10/10 | 0.982 | 0.029 | 0.019 |
| 0.61 | 0.16 | 10 | 18.136 | 15.197 to 21.075 | 10/10 | 0.982 | 0.098 | 0.067 |
| 0.61 | 0.27 | 10 | 16.773 | 13.145 to 20.402 | 10/10 | 0.982 | 0.183 | 0.128 |
| 0.61 | 0.39 | 10 | 13.890 | 11.025 to 16.755 | 10/10 | 0.982 | 0.269 | 0.206 |
| 0.61 | 0.50 | 10 | 12.602 | 10.248 to 14.956 | 10/10 | 0.982 | 0.366 | 0.302 |
| 0.61 | 0.61 | 10 | 9.449 | 7.109 to 11.790 | 10/10 | 0.982 | 0.464 | 0.421 |
| 0.61 | 0.72 | 10 | 5.828 | 3.901 to 7.755 | 9/10 | 0.982 | 0.565 | 0.568 |
| 0.61 | 0.84 | 10 | 3.421 | 2.336 to 4.506 | 6/10 | 0.982 | 0.664 | 0.725 |
| 0.61 | 0.95 | 10 | 1.374 | 1.003 to 1.746 | 4/10 | 0.982 | 0.751 | 0.885 |
| 0.72 | 0.05 | 10 | 16.257 | 12.880 to 19.634 | 10/10 | 0.983 | 0.031 | 0.021 |
| 0.72 | 0.16 | 10 | 17.255 | 14.813 to 19.697 | 10/10 | 0.983 | 0.097 | 0.068 |
| 0.72 | 0.27 | 10 | 15.893 | 12.898 to 18.887 | 10/10 | 0.983 | 0.177 | 0.125 |
| 0.72 | 0.39 | 10 | 14.284 | 11.220 to 17.349 | 10/10 | 0.983 | 0.268 | 0.204 |
| 0.72 | 0.50 | 10 | 12.159 | 9.734 to 14.584 | 10/10 | 0.983 | 0.366 | 0.307 |
| 0.72 | 0.61 | 10 | 9.800 | 6.853 to 12.748 | 9/10 | 0.983 | 0.466 | 0.431 |
| 0.72 | 0.72 | 10 | 5.612 | 3.919 to 7.306 | 8/10 | 0.983 | 0.571 | 0.567 |
| 0.72 | 0.84 | 10 | 3.127 | 2.304 to 3.950 | 7/10 | 0.983 | 0.653 | 0.716 |
| 0.72 | 0.95 | 10 | 1.405 | 0.974 to 1.836 | 5/10 | 0.983 | 0.753 | 0.884 |
| 0.84 | 0.05 | 10 | 16.703 | 13.804 to 19.602 | 10/10 | 0.984 | 0.029 | 0.020 |
| 0.84 | 0.16 | 10 | 17.956 | 14.896 to 21.015 | 10/10 | 0.984 | 0.102 | 0.070 |
| 0.84 | 0.27 | 10 | 16.294 | 13.113 to 19.475 | 10/10 | 0.984 | 0.177 | 0.126 |
| 0.84 | 0.39 | 10 | 13.796 | 10.624 to 16.967 | 10/10 | 0.984 | 0.273 | 0.205 |
| 0.84 | 0.50 | 10 | 11.904 | 9.847 to 13.961 | 10/10 | 0.984 | 0.366 | 0.312 |
| 0.84 | 0.61 | 10 | 9.359 | 7.056 to 11.662 | 10/10 | 0.984 | 0.464 | 0.420 |
| 0.84 | 0.72 | 10 | 5.634 | 3.881 to 7.387 | 9/10 | 0.984 | 0.568 | 0.565 |
| 0.84 | 0.84 | 10 | 3.482 | 2.726 to 4.238 | 7/10 | 0.984 | 0.653 | 0.718 |
| 0.84 | 0.95 | 10 | 1.355 | 0.941 to 1.768 | 2/10 | 0.984 | 0.743 | 0.874 |
| 0.95 | 0.05 | 10 | 16.075 | 12.727 to 19.422 | 10/10 | 0.985 | 0.026 | 0.018 |
| 0.95 | 0.16 | 10 | 18.133 | 14.932 to 21.334 | 10/10 | 0.985 | 0.098 | 0.066 |
| 0.95 | 0.27 | 10 | 15.579 | 12.382 to 18.775 | 10/10 | 0.985 | 0.182 | 0.131 |
| 0.95 | 0.39 | 10 | 14.001 | 11.195 to 16.807 | 10/10 | 0.985 | 0.273 | 0.209 |
| 0.95 | 0.50 | 10 | 11.875 | 9.975 to 13.776 | 10/10 | 0.985 | 0.362 | 0.305 |
| 0.95 | 0.61 | 10 | 10.129 | 7.851 to 12.407 | 10/10 | 0.985 | 0.468 | 0.423 |
| 0.95 | 0.72 | 10 | 5.263 | 3.780 to 6.746 | 9/10 | 0.985 | 0.552 | 0.556 |
| 0.95 | 0.84 | 10 | 3.873 | 2.663 to 5.084 | 9/10 | 0.985 | 0.650 | 0.716 |
| 0.95 | 0.95 | 10 | 1.319 | 0.903 to 1.734 | 4/10 | 0.985 | 0.751 | 0.887 |

Boundary at 0.50 survival: only SNPH 0.95 crosses, at STMN2 0.50, method interpolated and
grid-limited, bootstrap 95% CI 0.05 to 0.69. Every other SNPH row is not crossed in the grid. The
current boundary is therefore not monotonic across SNPH; it is a single high-brake crossing.

### Four-scenario comparison

Saved run `comparison-1796769780748485452-demo-1`, 10 common seeds (1 to 10), 120 s.

| Scenario | n | Mean ATP | 95% CI | Survival |
|---|---:|---:|---|---:|
| Healthy | 10 | 4.504 | 3.014 to 5.994 | 9/10 |
| ALS-like | 10 | 0.843 | 0.536 to 1.151 | 0/10 |
| Release the brake | 10 | 15.669 | 13.020 to 18.318 | 10/10 |
| Dual rescue | 10 | 17.178 | 14.298 to 20.058 | 10/10 |

Paired effects: release minus ALS-like +14.826 ATP, 95% CI +12.040 to +17.611; dual minus ALS-like
+16.335 ATP, +13.458 to +19.211; healthy minus ALS-like +3.660 ATP, +2.404 to +4.917. These are
descriptive calibration values, not the v4 confirmation.

## Phase 29 H5 core scope 2026-12-09

Pre-registered v5. Frozen Phase 25 docked model, golden green before the run. Server command:

```bash
go run ./cmd/als-sim -addr 127.0.0.1:18088 -data-dir data -work-dir .kilo/work -log-level warn
```

Request:

```json
{"stage":"h5-core","seeds":64,"base_seed":801,"duration_s":120}
```

Saved run `scope-grid-1796775359618345780-demo-1`: 1152 runs in 233 s, seeds 801 to 864, 64 per cell.
A first job completed with the same deterministic effects but mislabeled a supported negative
interaction as falsified. The label logic was corrected and the same seed block rerun; the second run
is the record.

### MDE

| Family | n | Max SD | MDE |
|---|---:|---:|---:|
| F6 STMN2 scope | 64 | 3.350 | 1.685 |
| F7 length interaction | 64 | 5.734 | 2.885 |
| F8 STMN2 interaction | 64 | 2.154 | 1.083 |

### Full cell table

| STMN2 | Length | Dock | n | Mean ATP | 95% CI | Survival | Jam | Stationary | Verdict |
|---:|---:|---:|---:|---:|---|---:|---:|---:|---|
| 0.10 | 1000 | 0.00 | 64 | 28.333 | 26.950 to 29.716 | 64/64 | 0.184 | 0.088 | Survives |
| 0.10 | 2000 | 0.00 | 64 | 11.068 | 10.189 to 11.947 | 63/64 | 0.095 | 0.073 | Survives |
| 0.10 | 3000 | 0.00 | 64 | 4.373 | 3.889 to 4.856 | 18/64 | 0.066 | 0.067 | Collapse |
| 0.35 | 1000 | 0.00 | 64 | 28.301 | 27.151 to 29.451 | 64/64 | 0.180 | 0.086 | Survives |
| 0.35 | 2000 | 0.00 | 64 | 11.208 | 10.382 to 12.034 | 64/64 | 0.095 | 0.073 | Survives |
| 0.35 | 3000 | 0.00 | 64 | 4.372 | 3.884 to 4.860 | 19/64 | 0.063 | 0.064 | Collapse |
| 0.80 | 1000 | 0.00 | 64 | 28.981 | 27.596 to 30.366 | 64/64 | 0.180 | 0.087 | Survives |
| 0.80 | 2000 | 0.00 | 64 | 11.127 | 10.299 to 11.956 | 63/64 | 0.097 | 0.074 | Survives |
| 0.80 | 3000 | 0.00 | 64 | 4.459 | 3.939 to 4.978 | 18/64 | 0.066 | 0.066 | Collapse |
| 0.10 | 1000 | 0.27 | 64 | 9.090 | 8.630 to 9.550 | 64/64 | 0.924 | 0.951 | Survives |
| 0.10 | 2000 | 0.27 | 64 | 0.916 | 0.806 to 1.027 | 4/64 | 0.784 | 0.953 | Collapse |
| 0.10 | 3000 | 0.27 | 64 | 0.001 | -0.001 to 0.002 | 0/64 | 0.669 | 0.954 | Collapse |
| 0.35 | 1000 | 0.27 | 64 | 8.964 | 8.506 to 9.422 | 64/64 | 0.923 | 0.952 | Survives |
| 0.35 | 2000 | 0.27 | 64 | 0.899 | 0.792 to 1.006 | 5/64 | 0.784 | 0.953 | Collapse |
| 0.35 | 3000 | 0.27 | 64 | 0.001 | -0.001 to 0.003 | 0/64 | 0.669 | 0.954 | Collapse |
| 0.80 | 1000 | 0.27 | 64 | 9.032 | 8.582 to 9.481 | 64/64 | 0.924 | 0.952 | Survives |
| 0.80 | 2000 | 0.27 | 64 | 0.882 | 0.787 to 0.978 | 3/64 | 0.786 | 0.954 | Collapse |
| 0.80 | 3000 | 0.27 | 64 | 0.002 | -0.002 to 0.005 | 0/64 | 0.670 | 0.956 | Collapse |

### Families and decisions

| Family | Contrast | Mean diff | Adjusted 95% CI | Outcome |
|---|---|---:|---|---|
| F6 | STMN2 0.10: docking off - on | +10.152 ATP | +9.315 to +10.989 | supported |
| F6 | STMN2 0.35: docking off - on | +10.309 ATP | +9.343 to +11.275 | supported |
| F6 | STMN2 0.80: docking off - on | +10.245 ATP | +9.332 to +11.158 | supported |
| F7 | Length 1000 vs 2000: effect difference | +9.091 ATP | +7.659 to +10.524 | supported interaction, positive |
| F7 | Length 3000 vs 2000: effect difference | -5.780 ATP | -6.532 to -5.027 | supported interaction, negative |
| F8 | STMN2 0.10 vs 0.35: effect difference | -0.157 ATP | -0.768 to +0.453 | unresolved |
| F8 | STMN2 0.80 vs 0.35: effect difference | -0.064 ATP | -0.602 to +0.474 | unresolved |

Overall decision: **H5 is supported; the rescue magnitude is length-dependent.** STMN2 does not
modify the rescue at this scope. At 3000 um the docking-off mean is 4.37 ATP with 19 of 64 seeds
surviving, so the rescue is incomplete in the ATP-only condition.

## Limitations

- The model is not clinically validated.
- The motor, stress, and fission/fusion parameters are calibration targets, not measured values.
- Fission and fusion are simplified: size changes ATP output, fusion merges two cargo in the same
  lane within the fusion distance, and the population is capped at twice the initial count.
- Ten seeds per cell is a small sample for the phase maps and the horizon, shuttle, and docking
  families; intervals are wide and the boundary is grid-limited. The v4 F1 scenario block uses 310
  seeds and reports its own minimum detectable difference.
- The comparison uses four preset scenarios, not a continuous parameter sweep.
- Earlier validation records for the pre-12a, pre-12b, and pre-12c models are superseded by this
  record, and the 2026-12-08 gate record supersedes the Phase 12a-12c scenario means.
