# Validation Record

Model observations, not validated biology. This file records one reproducibility run from the
local dashboard. It is not a clinical claim.

- Date: 2026-12-07
- Engine: `feat/validation-uncertainty`
- Distal ATP survival threshold: 1.50
- NMJ health threshold: 0.50
- Fixed timestep: 0.01 s
- Scenario duration: 120 s
- Initial mitochondria: 800

## Method

The phase map runs a 5 by 5 STMN2 x SNPH grid with 10 replicates per cell, seed base 7, and common
random numbers across cells. Each cell reports the mean distal ATP, a 95% confidence interval using
Student t, the survival count and fraction, and a Wilson 95% interval for survival. The phase
boundary is the interpolated STMN2 value where the survival fraction crosses 0.50 for each SNPH
level. It is labeled grid-limited.

The comparison runs the four scenario presets by 10 seeds each (seeds 1 to 10), 120 s per run. The
same seed is used for every scenario, so the paired differences use common random numbers.

## Reproduce

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work
```

Then open `http://127.0.0.1:8080`:

1. Config and sweep: STMN2 0.05 to 0.95, 5 steps; SNPH 0.05 to 0.95, 5 steps; 120 s; 10
   replicates; seed 7; 800 mitochondria. Start the sweep.
2. Live: Run 10-seed validation, or send 4 presets by seeds 1 to 10 to `POST /api/demo`.
3. Validation: review the tables and download the report.

The sweep is 250 runs. It completed in 16.0 s on the development machine with four workers.

## Phase map

| STMN2 | SNPH | n | Mean ATP | 95% CI | Survival |
|---:|---:|---:|---:|---|---:|
| 0.05 | 0.05 | 10 | 1.634 | 1.271 to 1.998 | 5/10 |
| 0.05 | 0.27 | 10 | 1.487 | 0.951 to 2.023 | 6/10 |
| 0.05 | 0.50 | 10 | 1.472 | 0.984 to 1.959 | 4/10 |
| 0.05 | 0.72 | 10 | 1.352 | 0.585 to 2.120 | 3/10 |
| 0.05 | 0.95 | 10 | 1.275 | 0.768 to 1.782 | 3/10 |
| 0.27 | 0.05 | 10 | 2.269 | 1.637 to 2.902 | 8/10 |
| 0.27 | 0.27 | 10 | 1.197 | 0.742 to 1.652 | 4/10 |
| 0.27 | 0.50 | 10 | 1.479 | 0.889 to 2.068 | 3/10 |
| 0.27 | 0.72 | 10 | 1.706 | 1.063 to 2.350 | 5/10 |
| 0.27 | 0.95 | 10 | 2.034 | 1.015 to 3.053 | 5/10 |
| 0.50 | 0.05 | 10 | 2.637 | 1.164 to 4.110 | 7/10 |
| 0.50 | 0.27 | 10 | 1.998 | 1.106 to 2.890 | 5/10 |
| 0.50 | 0.50 | 10 | 2.201 | 1.464 to 2.937 | 8/10 |
| 0.50 | 0.72 | 10 | 1.672 | 0.659 to 2.685 | 5/10 |
| 0.50 | 0.95 | 10 | 2.109 | 1.094 to 3.124 | 6/10 |
| 0.72 | 0.05 | 10 | 2.643 | 1.600 to 3.686 | 9/10 |
| 0.72 | 0.27 | 10 | 3.029 | 2.014 to 4.043 | 9/10 |
| 0.72 | 0.50 | 10 | 2.374 | 1.409 to 3.340 | 8/10 |
| 0.72 | 0.72 | 10 | 2.561 | 1.042 to 4.080 | 6/10 |
| 0.72 | 0.95 | 10 | 2.625 | 1.479 to 3.770 | 7/10 |
| 0.95 | 0.05 | 10 | 3.434 | 2.209 to 4.658 | 8/10 |
| 0.95 | 0.27 | 10 | 2.719 | 1.933 to 3.505 | 8/10 |
| 0.95 | 0.50 | 10 | 4.033 | 2.530 to 5.535 | 9/10 |
| 0.95 | 0.72 | 10 | 3.322 | 1.979 to 4.665 | 8/10 |
| 0.95 | 0.95 | 10 | 3.757 | 1.430 to 6.083 | 8/10 |

## Phase boundary at 0.50 survival

| SNPH | STMN2 boundary | Status |
|---:|---:|---|
| 0.05 | 0.05 | grid point |
| 0.275 | 0.1625 | interpolated, grid-limited |
| 0.50 | 0.365 | interpolated, grid-limited |
| 0.725 | 0.275 | interpolated, grid-limited |
| 0.95 | 0.275 | interpolated, grid-limited |

The boundary is not monotonic in SNPH at 10 replicates. The 0.05 and 0.275 SNPH rows cross early;
the 0.725 and 0.95 rows cross near the same STMN2 value. Treat the boundary as grid-limited and
replicate-limited, not a sharp biological threshold.

## 10-seed comparison

| Scenario | n | Mean ATP | 95% CI | Survival | Verdict |
|---|---:|---:|---|---:|---|
| Healthy | 10 | 1.383 | 0.939 to 1.828 | 4/10 | Collapse |
| ALS-like | 10 | 1.183 | 0.725 to 1.641 | 3/10 | Collapse |
| Release the brake | 10 | 1.708 | 1.100 to 2.316 | 5/10 | Survives |
| Dual rescue | 10 | 4.107 | 2.525 to 5.688 | 9/10 | Survives |

## Paired effects

| Effect | n | Mean difference | 95% CI | Positive seeds |
|---|---:|---:|---|---:|
| Release the brake - ALS-like | 10 | +0.525 ATP | -0.039 to +1.089 | 70% |
| Dual rescue - ALS-like | 10 | +2.9235 ATP | +1.519 to +4.328 | 90% |
| Healthy - ALS-like | 10 | +0.2002 ATP | -0.320 to +0.720 | 70% |

## Observations

1. Dual rescue is the clearest effect. The mean is 4.107 ATP, 9 of 10 seeds survive, and the paired
   gain over ALS-like is +2.9235 ATP with a 95% interval above zero.
2. Releasing the SNPH brake has a positive release effect: mean 1.708 vs 1.183, paired +0.525 ATP.
   The 10-seed interval crosses zero (-0.039 to +1.089), so this record does not establish a
   decisive release effect at this sample size.
3. The baseline is near the threshold at 10 seeds: mean 1.383, 4 of 10 survive, 95% CI 0.939 to
   1.828. The earlier 5-seed demo mean was 1.716. The baseline survival margin is seed-sensitive.
4. ALS-like is the lowest scenario at 1.183 ATP, 3 of 10 survive.
5. No phase-map cell reached 10 of 10 survival. Survival fractions ranged from 0.30 to 0.90.
   Higher STMN2 generally raises ATP, but the SNPH axis is not monotonic at this replicate count.
6. The 5 by 5 grid with 10 replicates completed in 16.0 s. More replicates are feasible before an
   optimization pass.

## Limitations

- The model is not clinically validated.
- Ten seeds per cell is a small sample; confidence intervals are wide and the phase boundary is
  sensitive to the sampled seeds.
- The phase boundary is linear interpolation on a coarse 5 by 5 grid. It is not a measured
  transition.
- The comparison uses the four preset scenarios, not a continuous parameter sweep.
- Common random numbers reduce paired noise but do not remove seed dependence.
- The baseline result suggests that the current calibration does not guarantee a clear 1.50 ATP
  margin for the healthy scenario at 10 seeds. A calibration review or a larger replicate count is
  a follow-up, not a change made in this validation phase.
