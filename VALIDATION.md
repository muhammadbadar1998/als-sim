# Validation Record

Model observations, not validated biology. This file records one reproducibility run from the
local dashboard with the current model. It is not a clinical claim.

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

## Limitations

- The model is not clinically validated.
- The motor, stress, and fission/fusion parameters are calibration targets, not measured values.
- Fission and fusion are simplified: size changes ATP output, fusion merges two cargo in the same
  lane within the fusion distance, and the population is capped at twice the initial count.
- Ten seeds per cell is a small sample; intervals are wide and the boundary is grid-limited.
- The comparison uses four preset scenarios, not a continuous parameter sweep.
- Earlier validation records for the pre-12a, pre-12b, and pre-12c models are superseded by this
  record.
