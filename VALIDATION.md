# Validation Record

Model observations, not validated biology. This file records one reproducibility run from the
local dashboard. It is not a clinical claim.

- Date: 2026-12-07
- Model: Phase 12a, explicit motor kinetics
- Distal ATP survival threshold: 1.50
- NMJ health threshold: 0.50
- Fixed timestep: 0.01 s
- Scenario duration: 120 s
- Initial mitochondria: 800
- Motor parameters: attach 1.2 1/s, detach 0.6 1/s, ATP cost 0.02 ATP/s

## Method

The phase map runs a 5 by 5 STMN2 x SNPH grid with 10 replicates per cell, seed base 7, and common
random numbers across cells. Each cell reports the mean distal ATP, a 95% confidence interval using
Student t, the survival count and fraction, and a Wilson 95% interval for survival. The phase
boundary is the interpolated STMN2 value where the survival fraction crosses 0.50 for each SNPH
level. It is labeled grid-limited.

The comparison runs the four scenario presets by 10 seeds each (seeds 1 to 10), 120 s per run. The
same seed is used for every scenario, so the paired differences use common random numbers.

The Phase 12a motor model gives every mitochondrion an explicit attached or detached motor. Attached
moving cargo pays `motor_atp_cost` from its local ATP bin. Broken tracks detach cargo at
`motor_detach`. Detached cargo waits and rejoins at `motor_attach`. The validation records the
cumulative motor ATP use and the attached fraction for each run.

## Reproduce

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -data-dir data
```

Then open `http://127.0.0.1:8080`:

1. Config and sweep: STMN2 0.05 to 0.95, 5 steps; SNPH 0.05 to 0.95, 5 steps; 120 s; 10
   replicates; seed 7; 800 mitochondria. Start the sweep.
2. Live: Run 10-seed validation, or send 4 presets by seeds 1 to 10 to `POST /api/demo`.
3. Validation: review the tables and download the report.

The sweep is 250 runs. It completed in 13.0 s on the development machine with four workers.

## Phase map

| STMN2 | SNPH | n | Mean ATP | 95% CI | Survival | Motor ATP | Attach |
|---:|---:|---:|---:|---|---:|---:|---:|
| 0.05 | 0.05 | 10 | 1.621 | 1.220 to 2.022 | 5/10 | 1232 | 56% |
| 0.05 | 0.27 | 10 | 1.341 | 0.842 to 1.841 | 3/10 | 1233 | 55% |
| 0.05 | 0.50 | 10 | 1.222 | 0.815 to 1.629 | 4/10 | 1225 | 55% |
| 0.05 | 0.72 | 10 | 1.545 | 0.677 to 2.412 | 4/10 | 1217 | 56% |
| 0.05 | 0.95 | 10 | 1.280 | 0.698 to 1.862 | 2/10 | 1164 | 55% |
| 0.27 | 0.05 | 10 | 1.860 | 1.195 to 2.524 | 7/10 | 1329 | 60% |
| 0.27 | 0.27 | 10 | 1.980 | 0.569 to 3.391 | 4/10 | 1321 | 61% |
| 0.27 | 0.50 | 10 | 1.907 | 1.067 to 2.748 | 6/10 | 1315 | 60% |
| 0.27 | 0.72 | 10 | 1.501 | 0.770 to 2.232 | 5/10 | 1296 | 60% |
| 0.27 | 0.95 | 10 | 1.747 | 0.581 to 2.912 | 4/10 | 1246 | 60% |
| 0.50 | 0.05 | 10 | 2.519 | 1.517 to 3.520 | 8/10 | 1410 | 66% |
| 0.50 | 0.27 | 10 | 2.547 | 1.207 to 3.887 | 7/10 | 1420 | 66% |
| 0.50 | 0.50 | 10 | 2.133 | 1.464 to 2.802 | 7/10 | 1402 | 65% |
| 0.50 | 0.72 | 10 | 2.071 | 0.969 to 3.174 | 6/10 | 1391 | 65% |
| 0.50 | 0.95 | 10 | 2.027 | 0.952 to 3.101 | 5/10 | 1335 | 65% |
| 0.72 | 0.05 | 10 | 3.657 | 2.596 to 4.718 | 10/10 | 1511 | 70% |
| 0.72 | 0.27 | 10 | 3.068 | 1.512 to 4.624 | 9/10 | 1501 | 71% |
| 0.72 | 0.50 | 10 | 2.839 | 1.994 to 3.684 | 10/10 | 1495 | 70% |
| 0.72 | 0.72 | 10 | 2.130 | 1.123 to 3.137 | 6/10 | 1506 | 72% |
| 0.72 | 0.95 | 10 | 3.246 | 1.242 to 5.250 | 7/10 | 1425 | 70% |
| 0.95 | 0.05 | 10 | 3.467 | 2.183 to 4.752 | 9/10 | 1617 | 76% |
| 0.95 | 0.27 | 10 | 4.132 | 3.217 to 5.047 | 10/10 | 1619 | 76% |
| 0.95 | 0.50 | 10 | 2.849 | 1.718 to 3.979 | 8/10 | 1614 | 77% |
| 0.95 | 0.72 | 10 | 2.916 | 1.739 to 4.093 | 7/10 | 1603 | 76% |
| 0.95 | 0.95 | 10 | 3.190 | 1.815 to 4.565 | 8/10 | 1533 | 75% |

## Phase boundary at 0.50 survival

| SNPH | STMN2 boundary | Status |
|---:|---:|---|
| 0.05 | 0.05 | grid point |
| 0.275 | 0.350 | interpolated, grid-limited |
| 0.50 | 0.1625 | interpolated, grid-limited |
| 0.725 | 0.275 | interpolated, grid-limited |
| 0.95 | 0.50 | interpolated, grid-limited |

The boundary is not monotonic in SNPH at 10 replicates. Treat it as grid-limited and
replicate-limited, not a sharp biological threshold.

## 10-seed comparison

| Scenario | n | Mean ATP | 95% CI | Survival | Motor ATP | Attach | Verdict |
|---|---:|---:|---|---:|---:|---:|---|
| Healthy | 10 | 2.146 | 1.319 to 2.972 | 6/10 | 1336 | 63% | Survives |
| ALS-like | 10 | 0.935 | 0.594 to 1.276 | 2/10 | 1111 | 54% | Collapse |
| Release the brake | 10 | 1.699 | 1.099 to 2.299 | 6/10 | 1250 | 58% | Survives |
| Dual rescue | 10 | 3.273 | 2.139 to 4.407 | 7/10 | 1542 | 73% | Survives |

## Paired effects

| Effect | n | Mean difference | 95% CI | Positive seeds |
|---|---:|---:|---|---:|
| Release the brake - ALS-like | 10 | +0.7645 ATP | +0.331 to +1.198 | 100% |
| Dual rescue - ALS-like | 10 | +2.3384 ATP | +1.230 to +3.446 | 90% |
| Healthy - ALS-like | 10 | +1.2112 ATP | +0.285 to +2.137 | 90% |

## Observations

1. Dual rescue is the strongest condition: mean 3.273 ATP, 7 of 10 seeds survive, and the paired
   gain over ALS-like is +2.338 ATP with an interval above zero.
2. Releasing the SNPH brake is now decisive at this sample size. The release mean is 1.699 vs 0.935
   for ALS-like, and the paired effect is +0.7645 ATP with a 95% interval of +0.331 to +1.198. All
   10 seeds improved.
3. The baseline survives on the mean at 2.146 ATP, but 4 of 10 seeds still collapse. The mean is
   above the threshold; the seed-level outcome is not uniform.
4. ALS-like is the lowest condition at 0.935 ATP, with 2 of 10 seeds surviving.
5. Motor attachment rises with STMN2. Mean attachment is about 55% at STMN2 0.05, 60% at 0.27, 65%
   at 0.50, 70% to 72% at 0.72, and 75% to 77% at 0.95. Better tracks support more attached motors,
   which is the expected direction and a new observable for the hypothesis.
6. Cumulative motor ATP is about 1,100 to 1,600 ATP per 120 s run. It is highest in the high-STMN2
   conditions, where more cargo stays attached and moving.
7. The 0.50 boundary remains non-monotonic in SNPH at 10 replicates.

## Limitations

- The model is not clinically validated.
- The three motor parameters are calibration targets. The ATP cost is an aggregate per-cargo rate,
  not a per-step molecular count. The attach and detach rates are not measured.
- Ten seeds per cell is a small sample; intervals are wide and the boundary is grid-limited.
- The comparison uses four preset scenarios, not a continuous parameter sweep.
- The pre-Phase-12a validation values are superseded by this record. The motor mechanism changes the
  stochastic trajectory and the observed ATP values, so the old numbers must not be presented as
  current.
