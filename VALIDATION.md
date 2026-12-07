# Validation Record

Model observations, not validated biology. This file records one reproducibility run from the
local dashboard. It is not a clinical claim.

- Date: 2026-12-07
- Model: Phase 12b, combined calcium and ROS stress field
- Distal ATP survival threshold: 1.50
- NMJ health threshold: 0.50
- Fixed timestep: 0.01 s
- Scenario duration: 120 s
- Initial mitochondria: 800
- Motor parameters: attach 1.2 1/s, detach 0.6 1/s, ATP cost 0.02 ATP/s
- Stress parameters: production 0.005 a.u./ATP, decay 0.5 1/s, diffusion 1.0 bin^2/s, track damage
  0.002 1/s per a.u., mitochondrial damage 0.002 1/s per a.u.

## Method

The phase map runs a 5 by 5 STMN2 x SNPH grid with 10 replicates per cell, seed base 7, and common
random numbers across cells. Each cell reports the mean distal ATP, a 95% confidence interval using
Student t, the survival count and fraction, and a Wilson 95% interval for survival. The phase
boundary is the interpolated STMN2 value where the survival fraction crosses 0.50 for each SNPH
level. It is labeled grid-limited.

The comparison runs the four scenario presets by 10 seeds each (seeds 1 to 10), 120 s per run. The
same seed is used for every scenario, so the paired differences use common random numbers.

The Phase 12b stress model adds one per-bin stress field. Mitochondrial ATP production adds stress
in that bin, and NMJ activity adds a small stress source at the distal bin. Stress decays, diffuses
in one dimension, lowers track integrity, and lowers mitochondrial health. The validation records
the mean stress per grid cell and scenario.

## Reproduce

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -data-dir data
```

Then open `http://127.0.0.1:8080`:

1. Config and sweep: STMN2 0.05 to 0.95, 5 steps; SNPH 0.05 to 0.95, 5 steps; 120 s; 10
   replicates; seed 7; 800 mitochondria. Start the sweep.
2. Live: Run 10-seed validation, or send 4 presets by seeds 1 to 10 to `POST /api/demo`.
3. Validation: review the tables and download the report.

The sweep is 250 runs. It completed in 14.0 s on the development machine with four workers.

## Phase map

| STMN2 | SNPH | n | Mean ATP | 95% CI | Survival | Mean stress |
|---:|---:|---:|---:|---|---:|---:|
| 0.05 | 0.05 | 10 | 1.771 | 1.137 to 2.405 | 5/10 | 0.0676 |
| 0.05 | 0.27 | 10 | 1.601 | 0.931 to 2.271 | 4/10 | 0.0677 |
| 0.05 | 0.50 | 10 | 1.231 | 0.906 to 1.557 | 3/10 | 0.0679 |
| 0.05 | 0.72 | 10 | 1.028 | 0.508 to 1.548 | 3/10 | 0.0677 |
| 0.05 | 0.95 | 10 | 1.256 | 0.649 to 1.863 | 3/10 | 0.0674 |
| 0.27 | 0.05 | 10 | 2.441 | 1.747 to 3.135 | 8/10 | 0.0676 |
| 0.27 | 0.27 | 10 | 1.690 | 1.104 to 2.276 | 7/10 | 0.0677 |
| 0.27 | 0.50 | 10 | 1.796 | 1.000 to 2.592 | 5/10 | 0.0679 |
| 0.27 | 0.72 | 10 | 1.383 | 0.741 to 2.024 | 5/10 | 0.0677 |
| 0.27 | 0.95 | 10 | 1.276 | 0.699 to 1.853 | 4/10 | 0.0674 |
| 0.50 | 0.05 | 10 | 1.999 | 1.306 to 2.692 | 7/10 | 0.0676 |
| 0.50 | 0.27 | 10 | 1.873 | 1.092 to 2.655 | 7/10 | 0.0677 |
| 0.50 | 0.50 | 10 | 1.694 | 1.214 to 2.175 | 5/10 | 0.0679 |
| 0.50 | 0.72 | 10 | 1.631 | 0.536 to 2.726 | 3/10 | 0.0677 |
| 0.50 | 0.95 | 10 | 1.527 | 1.056 to 1.998 | 4/10 | 0.0674 |
| 0.72 | 0.05 | 10 | 3.329 | 2.380 to 4.279 | 10/10 | 0.0676 |
| 0.72 | 0.27 | 10 | 2.607 | 1.839 to 3.375 | 10/10 | 0.0677 |
| 0.72 | 0.50 | 10 | 1.976 | 1.301 to 2.652 | 6/10 | 0.0679 |
| 0.72 | 0.72 | 10 | 2.576 | 1.378 to 3.774 | 6/10 | 0.0677 |
| 0.72 | 0.95 | 10 | 2.128 | 1.277 to 2.978 | 7/10 | 0.0674 |
| 0.95 | 0.05 | 10 | 3.399 | 2.746 to 4.052 | 10/10 | 0.0677 |
| 0.95 | 0.27 | 10 | 2.871 | 1.662 to 4.079 | 8/10 | 0.0677 |
| 0.95 | 0.50 | 10 | 3.164 | 2.374 to 3.954 | 9/10 | 0.0679 |
| 0.95 | 0.72 | 10 | 3.600 | 2.274 to 4.925 | 8/10 | 0.0677 |
| 0.95 | 0.95 | 10 | 2.719 | 1.546 to 3.892 | 6/10 | 0.0674 |

## Phase boundary at 0.50 survival

| SNPH | STMN2 boundary | Status |
|---:|---:|---|
| 0.05 | 0.05 | grid point |
| 0.275 | 0.125 | interpolated, grid-limited |
| 0.50 | 0.275 | interpolated, grid-limited |
| 0.725 | 0.275 | interpolated, grid-limited |
| 0.95 | 0.575 | interpolated, grid-limited |

The boundary is not monotonic in SNPH at 10 replicates. Treat it as grid-limited and
replicate-limited, not a sharp biological threshold.

## 10-seed comparison

| Scenario | n | Mean ATP | 95% CI | Survival | Mean stress | Verdict |
|---|---:|---:|---|---:|---:|---|
| Healthy | 10 | 1.468 | 0.958 to 1.978 | 5/10 | 0.0674 | Collapse |
| ALS-like | 10 | 0.809 | 0.580 to 1.038 | 0/10 | 0.0675 | Collapse |
| Release the brake | 10 | 1.375 | 1.030 to 1.720 | 5/10 | 0.0676 | Collapse |
| Dual rescue | 10 | 3.343 | 1.275 to 5.412 | 8/10 | 0.0674 | Survives |

## Paired effects

| Effect | n | Mean difference | 95% CI | Positive seeds |
|---|---:|---:|---|---:|
| Release the brake - ALS-like | 10 | +0.5664 ATP | +0.225 to +0.908 | 90% |
| Dual rescue - ALS-like | 10 | +2.5343 ATP | +0.483 to +4.586 | 90% |
| Healthy - ALS-like | 10 | +0.6592 ATP | +0.282 to +1.037 | 80% |

## Observations

1. The stress field is active and nearly uniform at the default parameters. Mean stress is about
   0.0674 to 0.0679 in every grid cell and scenario. ATP production is widespread and diffusion
   smooths local differences, so the default field acts as a broad stress load rather than a sharp
   distal gradient.
2. The stress load lowers every scenario. The healthy baseline falls from 2.146 to 1.468 ATP, and
   the release condition falls from 1.699 to 1.375 ATP. Both means are below the 1.50 threshold.
3. Releasing the SNPH brake still improves ATP. The paired release effect is +0.5664 ATP with a 95%
   interval of +0.225 to +0.908, and 9 of 10 seeds improve. The effect is decisive, but it does not
   lift the release mean above the threshold under this stress load.
4. ALS-like collapses in all 10 seeds. Dual rescue survives in 8 of 10 seeds and is the only
   condition with a mean above the threshold.
5. Healthy survives in 5 of 10 seeds. The mean is just below the threshold, so the baseline is
   stress-sensitive.
6. The 0.50 boundary remains non-monotonic in SNPH at 10 replicates.

## Limitations

- The model is not clinically validated.
- The stress parameters are calibration targets. The field is a proxy for calcium and ROS, not a
  measured biochemical concentration.
- The default field is nearly uniform. A later phase could add a localized calcium source or slower
  diffusion if a sharp distal stress gradient is needed.
- Ten seeds per cell is a small sample; intervals are wide and the boundary is grid-limited.
- The comparison uses four preset scenarios, not a continuous parameter sweep.
- The pre-Phase-12b validation values are superseded by this record.
