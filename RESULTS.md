# Results: energy buffering and the delivery horizon

Reader-facing record of the Phase 19 experiments. Every number here comes from a saved run and its CSV export. Model observations, not validated biology.

## Commands

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080
curl -X POST localhost:8080/api/eda/pcr-grid -d '{"seeds":10,"base_seed":1,"duration_s":120}'
curl -X POST localhost:8080/api/eda/horizon  -d '{"seeds":10,"base_seed":1,"duration_s":120}'
```

The same runs are available in the Explore tab, with CSV and Markdown downloads, and are saved under Runs.

## PCr capacity and shuttle grid

480 runs, 10 seeds per cell, 120 s, survival threshold 1.50 ATP. Capacity is ATP-equivalent per bin; shuttle rate is 1/s.

| Capacity | Shuttle rate | Scenario | n | Mean ATP | 95% CI | Survival | Verdict |
|---:|---:|---|---:|---:|---|---:|---|
| 5 | 0.2 | Healthy | 10 | 1.81 | [1.35, 2.27] | 6/10 | Survives |
| 5 | 0.2 | ALS-like | 10 | 1.25 | [0.98, 1.52] | 2/10 | Collapse |
| 5 | 0.2 | Dual rescue | 10 | 2.55 | [1.68, 3.41] | 7/10 | Survives |
| 5 | 0.5 | Healthy | 10 | 1.92 | [1.53, 2.30] | 8/10 | Survives |
| 5 | 0.5 | ALS-like | 10 | 1.47 | [1.31, 1.63] | 4/10 | Collapse |
| 5 | 0.5 | Dual rescue | 10 | 2.59 | [1.75, 3.42] | 9/10 | Survives |
| 5 | 1 | Healthy | 10 | 1.94 | [1.58, 2.31] | 10/10 | Survives |
| 5 | 1 | ALS-like | 10 | 1.57 | [1.45, 1.68] | 8/10 | Survives |
| 5 | 1 | Dual rescue | 10 | 2.59 | [1.76, 3.42] | 10/10 | Survives |
| 5 | 2 | Healthy | 10 | 1.94 | [1.58, 2.31] | 8/10 | Survives |
| 5 | 2 | ALS-like | 10 | 1.59 | [1.48, 1.70] | 9/10 | Survives |
| 5 | 2 | Dual rescue | 10 | 2.60 | [1.77, 3.42] | 10/10 | Survives |
| 15 | 0.2 | Healthy | 10 | 1.83 | [1.53, 2.14] | 7/10 | Survives |
| 15 | 0.2 | ALS-like | 10 | 1.53 | [1.46, 1.60] | 4/10 | Survives |
| 15 | 0.2 | Dual rescue | 10 | 2.45 | [1.66, 3.24] | 9/10 | Survives |
| 15 | 0.5 | Healthy | 10 | 1.85 | [1.55, 2.15] | 9/10 | Survives |
| 15 | 0.5 | ALS-like | 10 | 1.56 | [1.50, 1.62] | 10/10 | Survives |
| 15 | 0.5 | Dual rescue | 10 | 2.46 | [1.68, 3.24] | 9/10 | Survives |
| 15 | 1 | Healthy | 10 | 1.86 | [1.57, 2.15] | 10/10 | Survives |
| 15 | 1 | ALS-like | 10 | 1.60 | [1.55, 1.66] | 10/10 | Survives |
| 15 | 1 | Dual rescue | 10 | 2.47 | [1.70, 3.25] | 10/10 | Survives |
| 15 | 2 | Healthy | 10 | 1.91 | [1.64, 2.18] | 9/10 | Survives |
| 15 | 2 | ALS-like | 10 | 1.62 | [1.54, 1.70] | 8/10 | Survives |
| 15 | 2 | Dual rescue | 10 | 2.51 | [1.75, 3.26] | 10/10 | Survives |
| 30 | 0.2 | Healthy | 10 | 1.72 | [1.50, 1.93] | 10/10 | Survives |
| 30 | 0.2 | ALS-like | 10 | 1.52 | [1.50, 1.54] | 8/10 | Survives |
| 30 | 0.2 | Dual rescue | 10 | 2.30 | [1.60, 2.99] | 10/10 | Survives |
| 30 | 0.5 | Healthy | 10 | 1.72 | [1.51, 1.93] | 9/10 | Survives |
| 30 | 0.5 | ALS-like | 10 | 1.54 | [1.50, 1.57] | 8/10 | Survives |
| 30 | 0.5 | Dual rescue | 10 | 2.29 | [1.60, 2.99] | 10/10 | Survives |
| 30 | 1 | Healthy | 10 | 1.77 | [1.57, 1.96] | 9/10 | Survives |
| 30 | 1 | ALS-like | 10 | 1.61 | [1.55, 1.67] | 8/10 | Survives |
| 30 | 1 | Dual rescue | 10 | 2.31 | [1.62, 3.00] | 10/10 | Survives |
| 30 | 2 | Healthy | 10 | 1.83 | [1.65, 2.01] | 10/10 | Survives |
| 30 | 2 | ALS-like | 10 | 1.68 | [1.57, 1.78] | 8/10 | Survives |
| 30 | 2 | Dual rescue | 10 | 2.36 | [1.70, 3.03] | 10/10 | Survives |
| 60 | 0.2 | Healthy | 10 | 1.63 | [1.50, 1.75] | 10/10 | Survives |
| 60 | 0.2 | ALS-like | 10 | 1.55 | [1.53, 1.57] | 10/10 | Survives |
| 60 | 0.2 | Dual rescue | 10 | 2.07 | [1.53, 2.61] | 9/10 | Survives |
| 60 | 0.5 | Healthy | 10 | 1.59 | [1.52, 1.66] | 10/10 | Survives |
| 60 | 0.5 | ALS-like | 10 | 1.61 | [1.55, 1.67] | 10/10 | Survives |
| 60 | 0.5 | Dual rescue | 10 | 2.04 | [1.53, 2.55] | 10/10 | Survives |
| 60 | 1 | Healthy | 10 | 1.71 | [1.61, 1.81] | 10/10 | Survives |
| 60 | 1 | ALS-like | 10 | 1.75 | [1.64, 1.87] | 10/10 | Survives |
| 60 | 1 | Dual rescue | 10 | 2.15 | [1.68, 2.61] | 10/10 | Survives |
| 60 | 2 | Healthy | 10 | 1.90 | [1.75, 2.05] | 10/10 | Survives |
| 60 | 2 | ALS-like | 10 | 1.83 | [1.59, 2.08] | 9/10 | Survives |
| 60 | 2 | Dual rescue | 10 | 2.25 | [1.82, 2.68] | 10/10 | Survives |

Reading the grid:

1. ALS-like survival depends strongly on shuttle rate: 2/10 at capacity 5 and rate 0.2, 8/10 at rate 0.5 to 1, and 8 to 10/10 at higher capacities. The buffer substitutes for healthy transport.
2. Capacity is not free. Healthy mean ATP falls from 1.94 at capacity 5 and rate 1 to 1.71 at capacity 60, and dual rescue falls from 2.59 to 2.15. Energy parked in the buffer is energy not available as free ATP in this bookkeeping.
3. The best ALS-like cell (capacity 60, rate 2, 1.83 ATP, 9/10) still sits below dual rescue in every cell (2.04 to 2.60). The Phase 13 goal result holds under every capacity and shuttle choice tested.

## Delivery horizon versus axon length

60 runs, 10 seeds per cell, 120 s. Parking desert: stopping probability 0.30 inside the last 100 um. ATP only has no shuttle; finite PCr uses capacity 30 per bin, shuttle 1 1/s, decay 0.01 1/s.

| Axon length (um) | Supply | n | Mean ATP | 95% CI | Survival | Verdict |
|---:|---|---:|---:|---|---:|---|
| 1000 | ATP only | 10 | 7.14 | [5.94, 8.33] | 10/10 | Survives |
| 1000 | Finite PCr | 10 | 6.54 | [5.34, 7.74] | 10/10 | Survives |
| 2000 | ATP only | 10 | 0.57 | [0.27, 0.88] | 0/10 | Collapse |
| 2000 | Finite PCr | 10 | 1.56 | [1.51, 1.62] | 10/10 | Survives |
| 3000 | ATP only | 10 | 0.00 | [0.00, 0.00] | 0/10 | Collapse |
| 3000 | Finite PCr | 10 | 1.58 | [1.55, 1.60] | 10/10 | Survives |

Reading the horizon table:

1. At 1000 um, ATP-only transport is better (7.14 versus 6.54 ATP). Short axons do not need a buffer, and loading PCr costs free ATP.
2. At 2000 um the ordering flips: ATP-only collapses (0.57 ATP, 0/10) while finite PCr survives (1.56 ATP, 10/10).
3. At 3000 um ATP-only is exhausted (0.00 ATP, 0/10) and finite PCr holds 1.58 ATP with 10/10 survival.
4. The crossover is between 1 and 2 mm under this calibration. That is a model prediction with a clean interval separation, not a biological measurement.

## Known-ness check and score

What is established: ATP diffusion is limited in long axons, mitochondria are positioned at demand sites, and the creatine kinase/phosphocreatine system acts as a spatial energy buffer. The direction of these results is therefore expected, and the crossover is a property of this model calibration.

What is new here: the quantified, intervaled crossover length for this model, and the trade-off that PCr capacity helps weak scenarios while taxing strong ones. Both are model-level contributions.

| Axis | Score | Reason |
|---|---:|---|
| Real within model | 5/5 | 480 and 60 runs, 10 seeds per cell, disjoint 95% intervals at the crossover |
| Substantial for project | 4/5 | Sets the energy-supply assumption for every later phase and explains the Phase 18 flip |
| Novel as science | 1/5 | Mechanism known; values are calibration targets |
| Overall | 2/5 | Rigorous model evidence, not a discovery |

## Limitations

- PCr capacity, shuttle rate, and decay are proxies, not measured concentrations or kinetics.
- ATP and PCr are per-bin scalars with Fickian diffusion. No glycolysis, no mitochondrial membrane potential, no spatial microdomains.
- The demand-site halting probability is a proxy and the parking desert uses a fixed 100 um zone.
- Ten seeds per cell means the intervals are wide. They are reported, not hidden.
- Geometry changes restart the run, so cross-length comparisons hold calibration fixed but not trajectory.
