# Results: current claims and historical experiments

Reader-facing record of the current confirmation and the Phase 28 rebaseline, followed by the
historical Phase 18 to 21 experiments. Every number here comes from a saved run and its CSV export.
Model observations, not validated biology.

## Current claims

The current claims are confirmation v4 on the Phase 25 docked model (section
`Confirmation v4 on the docked model`): H5 is supported, H1 is unresolved, H2 is supported, and H3
is supported as exploratory. Phase 29 scopes H5 across STMN2 and length: the docking-off rescue is
supported at all three STMN2 levels and is length-dependent. The Phase 28 section records the
current-model phase map and a descriptive 10-seed comparison. Everything above the v4 section is
historical and labeled by the model era that produced it.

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

## Confirmation on held-out seeds

Pre-registered in `HYPOTHESES.md` before this run. Seeds 101 to 110, 160 runs in 40.0 s. Decisions follow the frozen rules.

| ID | Claim | Outcome | Reason |
|---|---|---|---|
| H1 | Combination beats either single intervention | supported | positive, Holm-adjusted p below 0.05, interval excludes zero; positive, Holm-adjusted p below 0.05, interval excludes zero |
| H2 | Finite PCr rescues long axons | supported | 2000 um: ATP-only 0.87, PCr 1.64; 3000 um: ATP-only 0.00, PCr 1.61; positive, Holm-adjusted p below 0.05, interval excludes zero |
| H3 | Shuttle rate helps impaired transport | unresolved | diff +0.009, adjusted p 1.0000, interval [-0.037, 0.056] |

| Family | Effect | n | Mean diff | 95% CI | p | p adjusted |
|---|---|---:|---:|---|---:|---:|
| F1 scenario effects | Release minus ALS-like | 10 | -0.152 | [-0.937, +0.633] | 0.6710 | 0.6710 |
| F1 scenario effects | Dual rescue minus ALS-like | 10 | +1.038 | [+0.186, +1.890] | 0.0223 | 0.0446 |
| F1 scenario effects | Dual rescue minus Release | 10 | +1.190 | [+0.493, +1.887] | 0.0038 | 0.0115 |
| F2 horizon supply | Finite PCr minus ATP only at 1000 um | 10 | -0.597 | [-0.597, -0.597] | 0.0000 | 0.0000 |
| F2 horizon supply | Finite PCr minus ATP only at 2000 um | 10 | +0.768 | [+0.576, +0.959] | 0.0000 | 0.0000 |
| F2 horizon supply | Finite PCr minus ATP only at 3000 um | 10 | +1.609 | [+1.554, +1.664] | 0.0000 | 0.0000 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, Healthy | 10 | -0.007 | [-0.051, +0.036] | 0.7054 | 1.0000 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, ALS-like | 10 | +0.009 | [-0.037, +0.056] | 0.6575 | 1.0000 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, Dual rescue | 10 | +0.012 | [-0.022, +0.046] | 0.4423 | 1.0000 |

| Family | n | Max SD | Minimum detectable difference |
|---|---:|---:|---:|
| F1 scenario effects | 10 | 1.191 | 1.675 |
| F2 horizon supply | 10 | 0.268 | 0.377 |
| F3 grid shuttle | 10 | 0.065 | 0.092 |

What changed against calibration:

1. H1 is supported on held-out seeds. Dual rescue beats ALS-like by +1.038 ATP (adjusted p 0.0446) and release-only by +1.190 ATP (adjusted p 0.0115). Release-only versus ALS-like is -0.152 ATP on confirmation, so the earlier positive calibration estimate for release alone did not replicate.
2. H2 is supported. ATP-only gives 0.87 ATP at 2000 um and 0.00 at 3000 um; finite PCr gives 1.64 and 1.61.
3. H3 is unresolved. Shuttle 0.2 to 0.5 at capacity 30 changes ALS-like distal ATP by only +0.009 (adjusted p 1.0). The calibration grid suggested an effect; the held-out test does not confirm it. This is the hardening working as intended.
4. The 1000 um horizon row has zero variance across seeds, so its p-value is reported as not applicable rather than zero.

The presentation may use H1 and H2 only. H3 is an exploratory calibration observation, not a confirmed result.

## Confirmation v2 on held-out seeds 201-210

Analysis v2 per the `HYPOTHESES.md` amendment: decisions use Holm-adjusted intervals (per-rank alpha
alpha/(m-r)), zero-variance contrasts are excluded from families, and the v2 block is seeds 201 to
210. 160 runs in about 40 s. v1 (seeds 101 to 110) stays above as the historical record; the two
tables are never merged.

| ID | Claim | Outcome | Reason |
|---|---|---|---|
| H1 | Combination beats either single intervention | unresolved | diff +1.046, adjusted p 0.0770, adjusted interval [-0.114, 2.206]; positive, Holm-adjusted p below 0.05, adjusted interval excludes zero |
| H2 | Finite PCr rescues long axons | supported | 2000 um: ATP-only 0.88, PCr 1.61; 3000 um: ATP-only 0.00, PCr 1.61; positive, Holm-adjusted p below 0.05, adjusted interval excludes zero |
| H3 | Shuttle rate helps impaired transport | unresolved | diff +0.023, adjusted p 0.8129, adjusted interval [-0.035, 0.082] |

| Family | Effect | n | Mean diff | 95% CI | Adjusted 95% CI | p | p adjusted |
|---|---|---|---|---:|---|---:|---:|---:|
| F1 scenario effects | Release minus ALS-like | 10 | -0.060 | [-1.072, +0.952] | [-1.072, +0.952] | 0.8959 | 0.8959 |
| F1 scenario effects | Dual rescue minus ALS-like | 10 | +1.046 | [+0.069, +2.024] | [-0.114, +2.206] | 0.0385 | 0.0770 |
| F1 scenario effects | Dual rescue minus Release | 10 | +1.107 | [+0.535, +1.679] | [+0.365, +1.848] | 0.0018 | 0.0053 |
| F2 horizon supply | Finite PCr minus ATP only at 1000 um | 10 | -0.597 | [-0.597, -0.597] | [-0.597, -0.597] | 0.0000 | 0.0000 |
| F2 horizon supply | Finite PCr minus ATP only at 2000 um | 10 | +0.731 | [+0.377, +1.085] | [+0.377, +1.085] | 0.0012 | 0.0012 |
| F2 horizon supply | Finite PCr minus ATP only at 3000 um | 10 | +1.614 | [+1.560, +1.668] | [+1.549, +1.678] | 0.0000 | 0.0000 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, Healthy | 10 | +0.012 | [-0.027, +0.051] | [-0.027, +0.051] | 0.5041 | 0.8129 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, ALS-like | 10 | +0.023 | [-0.022, +0.069] | [-0.035, +0.082] | 0.2710 | 0.8129 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, Dual rescue | 10 | -0.008 | [-0.025, +0.009] | [-0.028, +0.012] | 0.3302 | 0.8129 |

| Family | n | Max SD | Minimum detectable difference |
|---|---|---:|---:|---:|
| F1 scenario effects | 10 | 1.414 | 1.990 |
| F2 horizon supply | 10 | 0.495 | 0.696 |
| F3 grid shuttle | 10 | 0.063 | 0.089 |

What changed on v2:

1. H1 flipped from supported (v1) to unresolved. Dual rescue still beats release-only on v2 (+1.107,
   adjusted p 0.0053, adjusted interval [0.365, 1.848]), but the dual-rescue-minus-ALS-like contrast
   no longer survives the stricter rule: the raw interval is positive, yet the Holm-adjusted interval
   [-0.114, 2.206] includes zero because the F1 family now uses adjusted intervals. Report it as
   unresolved; do not delete the v1 result.
2. H2 is supported again. ATP-only gives 0.88 ATP at 2000 um and 0.00 at 3000 um; finite PCr gives
   1.61 at both, with adjusted intervals that exclude zero.
3. H3 stays unresolved, inside the 0.089 MDE as on v1. The shuttle-rate effect is not confirmed on
   either block.
4. The 1000 um horizon row has zero variance and is excluded from its family under the v2 rule; its
   p and adjusted interval are reported as not applicable.
5. v2 means: Healthy 1.888 (7/10), ALS-like 1.812 (4/10), Release 1.752 (6/10), Dual rescue 2.858
   (9/10). The ALS-like mean sits above the 1.50 threshold on this block, which is why the
   dual-rescue advantage narrows relative to v1.

Presentation claims must be re-read against v2: only H2 is currently supported under the v2 rule.
H1 and H3 are unresolved.

## Glycolysis and PCr 2x2 (exploratory)

Parking desert at 2000 um, stopping probability 0.30 in the last 100 um. Glycolysis off or on (1.5 ATP/s per bin), PCr off or on (capacity 30, shuttle 1 1/s, decay 0.01 1/s). Healthy and ALS-like presets, seeds 1 to 10, 80 runs in 21.0 s. Exploratory, not pre-registered.

| Glycolysis | PCr | Scenario | n | Mean ATP | 95% CI | Survival | Verdict |
|---|---|---|---|---|---|---|---|
| off | off | Healthy | 10 | 0.57 | [0.27, 0.88] | 0/10 | Collapse |
| off | off | ALS-like | 10 | 0.50 | [0.33, 0.67] | 0/10 | Collapse |
| off | on | Healthy | 10 | 1.56 | [1.51, 1.62] | 10/10 | Survives |
| off | on | ALS-like | 10 | 1.58 | [1.53, 1.62] | 10/10 | Survives |
| on | off | Healthy | 10 | 1.05 | [0.78, 1.32] | 2/10 | Collapse |
| on | off | ALS-like | 10 | 0.99 | [0.84, 1.14] | 0/10 | Collapse |
| on | on | Healthy | 10 | 1.67 | [1.60, 1.73] | 9/10 | Survives |
| on | on | ALS-like | 10 | 1.63 | [1.56, 1.70] | 10/10 | Survives |

| Effect | n | Mean diff | 95% CI | p |
|---|---:|---:|---|---:|
| Glycolysis on minus off, PCr off, Healthy | 10 | +0.477 | [+0.437, +0.516] | 0.0000 |
| Glycolysis on minus off, PCr on, Healthy | 10 | +0.104 | [+0.029, +0.179] | 0.0121 |
| PCr on minus off, glycolysis off, Healthy | 10 | +0.990 | [+0.683, +1.296] | 0.0000 |
| PCr on minus off, glycolysis on, Healthy | 10 | +0.617 | [+0.330, +0.903] | 0.0009 |
| Glycolysis on minus off, PCr off, ALS-like | 10 | +0.487 | [+0.462, +0.512] | 0.0000 |
| Glycolysis on minus off, PCr on, ALS-like | 10 | +0.054 | [-0.035, +0.144] | 0.2043 |
| PCr on minus off, glycolysis off, ALS-like | 10 | +1.074 | [+0.909, +1.240] | 0.0000 |
| PCr on minus off, glycolysis on, ALS-like | 10 | +0.641 | [+0.494, +0.789] | 0.0000 |

Reading the 2x2:

1. PCr is the dominant rescue. Turning PCr on raises distal ATP by +1.074 in ALS-like and +0.990 in Healthy when glycolysis is off.
2. Glycolysis alone is not enough to survive the parking desert. It adds +0.477 (Healthy) and +0.487 (ALS-like) ATP, but survival stays 2/10 in Healthy and 0/10 in ALS-like.
3. The two buffers overlap. With PCr on, glycolysis adds only +0.104 in Healthy and +0.054 in ALS-like, and the ALS-like interval crosses zero.
4. The PCr effect shrinks when glycolysis is on (+1.074 to +0.641 in ALS-like), consistent with partial substitution rather than additivity.

This is exploratory evidence that local glycolytic ATP cannot replace spatial energy transport at this calibration, while a phosphocreatine shuttle can. It does not enter the pre-registered confirmation set.

## Confirmation v3 on the corrected model (historical)

The only current-claims confirmation. Pre-registered in HYPOTHESES.md (amendment 2026-12-08) and run
on the corrected engine (velocity de-compounding, load-gated breakage, activity transport,
calibration audit) with held-out seeds 301 to 310, 120 s, analysis-v2 decision rules. v1 (101-110)
and v2 (201-210) stay above as historical; the tables are never merged.

| ID | Claim | Outcome | Reason |
|---|---|---|---|
| H1 | Combination beats either single intervention | unresolved | Dual-minus-ALS +2.527, d 0.498, adjusted p 0.2990, adjusted interval [-1.779, 6.834] crosses zero; dual-minus-release -2.092; both inside the F1 MDE 7.716 |
| H2 | Finite PCr rescues long axons | supported | 2000 um: ATP-only 0.85, PCr 1.58; 3000 um: ATP-only 0.00, PCr 1.58; positive, Holm-adjusted p below 0.05, adjusted interval excludes zero |
| H3 | Shuttle rate helps impaired transport | unresolved | The shuttle 0.5 vs 0.2 contrasts are exactly zero variance on v3; reported not applicable |

| Family | Effect | n | Mean diff | d | Adjusted 95% CI | Bootstrap 95% CI | p adjusted |
|---|---|---|---:|---:|---|---|---:|
| F1 scenario effects | Release minus ALS-like | 10 | +4.620 | 1.035 | [+0.480, +8.760] | [+2.063, +7.372] | 0.0289 |
| F1 scenario effects | Dual rescue minus ALS-like | 10 | +2.527 | 0.498 | [-1.779, +6.834] | [-0.239, +5.662] | 0.2990 |
| F1 scenario effects | Dual rescue minus Release | 10 | -2.092 | -0.381 | [-6.016, +1.832] | [-5.197, +1.277] | 0.2990 |
| F2 horizon supply | Finite PCr minus ATP only at 1000 um | 10 | -0.597 | n/a | n/a | n/a | n/a |
| F2 horizon supply | Finite PCr minus ATP only at 2000 um | 10 | +0.731 | 1.421 | [+0.363, +1.098] | [+0.424, +1.030] | 0.0015 |
| F2 horizon supply | Finite PCr minus ATP only at 3000 um | 10 | +1.577 | 22.207 | [+1.517, +1.638] | [+1.537, +1.620] | 0.0000 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2, all scenarios | 10 | 0.000 | n/a | n/a | n/a | n/a |

v3 means: Healthy 13.625 (10/10), ALS-like 10.365 (10/10), Release 14.984 (10/10), Dual rescue
12.892 (10/10). MDE v3: F1 7.716, F2 0.723, F3 0.000.

What v3 shows:

1. H2 replicates on the corrected engine at both long horizons, so finite phosphocreatine supply
   remains the one supported claim.
2. H1 stays unresolved. Release alone now beats the ALS-like state (+4.620, adjusted p 0.0289,
   adjusted interval excludes zero), but the combination contrast (dual minus ALS-like) is inside
   its MDE and its adjusted interval crosses zero, so the combination claim is not supported.
3. H3 is not testable on v3: the shuttle rate has no effect on the grid cells (exact zero
   variance), consistent with the mechanism analysis where the energy-buffer parameters are within
   noise of zero on the corrected model.
4. Degenerate contrasts (zero variance, and the 1000 um horizon where the difference is
   numerically constant) are excluded from their Holm family and reported not applicable, per the
   analysis-v2 rule.


## Confirmation v4 on the docked model (current claims)

Run 2026-12-08 on the Phase 25 docked model (engine commit `5b5f12f`, pre-registration `42c6c75`).
F1 uses held-out seeds 401-710 (310 per cell); F2, F3, and F5 use 401-410 (10 per cell). Primary
endpoint: mean distal NMJ ATP at 120 s. Analysis-v2 rules; Holm within family; zero-variance
contrasts excluded and reported not applicable.

Means:

| Scenario | n | Mean distal ATP | Survival | Stationary fraction |
|---|---:|---:|---:|---:|
| Healthy | 310 | 4.909 | 285/310 | 0.615 |
| ALS-like | 310 | 0.884 | 19/310 | 0.953 |
| Release the brake | 310 | 15.551 | 308/310 | 0.017 |
| STMN2 rescue with brake | 310 | 0.883 | 20/310 | 0.953 |
| Dual rescue | 310 | 15.861 | 310/310 | 0.129 |
| ALS-like docking off | 10 | 10.741 | 10/10 | 0.072 |

Decisions:

| ID | Claim | Outcome |
|---|---|---|
| H1 | Combination beats either single intervention | unresolved |
| H2 | Finite PCr rescues long axons | supported |
| H3 | Shuttle rate helps impaired transport (exploratory) | supported |
| H5 | Mid-axon docking raises jam density and changes distal ATP in ALS-like | supported |

Effects:

| Family | Contrast | n | Mean diff | d | Adjusted 95% CI | p adjusted |
|---|---|---|---:|---:|---|---:|
| F1 | Release minus ALS-like | 310 | +14.668 | 3.607 | [+14.112, +15.224] | 0.0000 |
| F1 | Dual rescue minus ALS-like | 310 | +14.977 | 3.681 | [+14.378, +15.576] | 0.0000 |
| F1 | Dual rescue minus Release | 310 | +0.309 | 0.059 | [-0.363, +0.981] | 0.6010 |
| F1 | STMN2 rescue minus ALS-like | 310 | -0.001 | -0.003 | [-0.019, +0.018] | 0.9526 |
| F1 | Dual rescue minus STMN2 rescue | 310 | +14.978 | 3.669 | [+14.395, +15.560] | 0.0000 |
| F2 | Finite PCr minus ATP only at 1000 um | 10 | -0.597 | n/a | n/a | n/a |
| F2 | Finite PCr minus ATP only at 2000 um | 10 | +0.585 | 0.917 | [+0.129, +1.042] | 0.0176 |
| F2 | Finite PCr minus ATP only at 3000 um | 10 | +1.604 | 16.892 | [+1.523, +1.684] | 0.0000 |
| F3 | Shuttle 0.5 minus 0.2, Healthy | 10 | 0.000 | n/a | n/a | n/a |
| F3 | Shuttle 0.5 minus 0.2, ALS-like | 10 | +0.067 | 1.676 | [+0.039, +0.096] | 0.0005 |
| F3 | Shuttle 0.5 minus 0.2, Dual rescue | 10 | 0.000 | n/a | n/a | n/a |
| F5 | Docking on minus off, ALS-like | 10 | -9.712 | -3.409 | [-11.750, -7.674] | 0.0000 |

MDE: F1 1.186 (max SD 5.253), F2 0.898 (0.639), F3 0.056 (0.040), F5 4.008 (2.849). The
pre-registered power check estimated 0.990 at n = 310 from the Phase 25 SD of 4.384; the observed
dual-minus-release SD was 5.253, so the realized F1 MDE is 1.186. The block size was fixed before
the run and is not changed after seeing it.

What v4 shows:

1. H1 is unresolved. Dual rescue and release alone are statistically indistinguishable: +0.309
   ATP, adjusted interval [-0.363, +0.981], inside the 1.186 MDE. Both rescue the ALS-like state;
   STMN2 rescue with the brake engaged does not (-0.001, interval [-0.019, +0.018]). The
   combination beats STMN2 rescue alone, but not release alone.
2. H5 is supported. Turning mid-axon docking off in the ALS-like state raises distal ATP by 9.712
   ATP and lowers jam density from 0.787 to 0.094. The persistent stationary pool, not track
   repair, is the dominant distal-ATP mechanism at these defaults.
3. H2 replicates on the docked model at 2000 and 3000 um. H3 is supported in the ALS-like grid
   (exploratory; Healthy and Dual are zero-variance and excluded).
4. Goal decision per the pre-registered table: H1 is unresolved and H5 is supported, so the
   primary goal moves to the H5 mechanism. The original combination claim is kept on record as
   unresolved, not deleted. The goal text in README and BIO_CONTEXT is amended accordingly. No
   further H1 confirmation block is run in this phase.

Capacity incident: the first v4 launch was truncated at the demo job's 800-step cap. The cap was
raised to 2500, the Sobol budget was decoupled at 800, and the run was repeated. The truncated job
is not used as a result.

## Phase 28 current-model rebaseline (2026-12-08)

This is a descriptive calibration record on the frozen Phase 25 docked model, not a confirmation.
It was run after PR #30 merged and before any Phase 29 work. The golden gate was green before the
runs. Saved run: `sweep-1796769384231764937-sweep-1` (phase map) and
`comparison-1796769780748485452-demo-1` (comparison).

### Phase map

9 x 9 STMN2 x SNPH, 10 replicates per cell, 120 s, seed 7, 800 mitochondria, threshold 1.50. The
810 runs completed in 56 s. The full cell table is in `VALIDATION.md`; the summary CSV and per-run
CSV were exported during the run.

| SNPH level | STMN2 0.05 | STMN2 0.50 | STMN2 0.95 |
|---:|---|---|---|
| 0.05 | 15.90 ATP, 10/10 | 16.20 ATP, 10/10 | 16.08 ATP, 10/10 |
| 0.50 | 12.04 ATP, 10/10 | 12.87 ATP, 10/10 | 11.88 ATP, 10/10 |
| 0.95 | 1.52 ATP, 3/10 | 1.51 ATP, 5/10 | 1.32 ATP, 4/10 |

Boundary at 0.50 survival:

| SNPH | STMN2 boundary | Status | Bootstrap 95% CI |
|---:|---:|---|---:|
| 0.05 | not crossed | not crossed in grid | - |
| 0.16 | not crossed | not crossed in grid | - |
| 0.27 | not crossed | not crossed in grid | - |
| 0.39 | not crossed | not crossed in grid | - |
| 0.50 | not crossed | not crossed in grid | - |
| 0.61 | not crossed | not crossed in grid | - |
| 0.72 | not crossed | not crossed in grid | - |
| 0.84 | not crossed | not crossed in grid | - |
| 0.95 | 0.50 | interpolated, grid-limited | 0.05 to 0.69 |

The current model is dominated by the SNPH axis. Most cells survive, and survival collapses only at
high SNPH. The boundary is found only at SNPH 0.95, so it is not monotonic across the SNPH axis and
remains grid-limited. This map replaces the Phase 12c map as the current-model reference; the old
map stays below as history.

### Comparison

Four scenarios by 10 common seeds (1 to 10), 120 s, same model:

| Scenario | n | Mean ATP | 95% CI | Survival |
|---|---:|---:|---|---:|
| Healthy | 10 | 4.504 | 3.014 to 5.994 | 9/10 |
| ALS-like | 10 | 0.843 | 0.536 to 1.151 | 0/10 |
| Release the brake | 10 | 15.669 | 13.020 to 18.318 | 10/10 |
| Dual rescue | 10 | 17.178 | 14.298 to 20.058 | 10/10 |

Paired effects:

| Effect | n | Mean difference | 95% CI | Positive seeds |
|---|---:|---:|---|---:|
| Release the brake - ALS-like | 10 | +14.826 ATP | +12.040 to +17.611 | 100% |
| Dual rescue - ALS-like | 10 | +16.335 ATP | +13.458 to +19.211 | 100% |
| Healthy - ALS-like | 10 | +3.660 ATP | +2.404 to +4.917 | 100% |

These are calibration values. The current-claims table is the v4 block above, not this 10-seed
comparison.

## Phase 29 H5 core scope (2026-12-09)

Pre-registered v5, held-out seeds 801 to 864, 64 per cell. 18 cells, 1152 runs, 233 s. Saved run
`scope-grid-1796775359618345780-demo-1`. The model was frozen and the golden gate was green before
the run.

Presentation note: the first 1152-run job completed with the same effects, but its decision labels
called a supported negative interaction "falsified". The label logic was corrected and the same
pre-registered seed block was rerun. The effects are deterministic and unchanged; the second run is
the record. The pre-registration was not edited.

### MDE

| Family | n | Max SD | MDE |
|---|---:|---:|---:|
| F6 STMN2 scope | 64 | 3.350 | 1.685 |
| F7 length interaction | 64 | 5.734 | 2.885 |
| F8 STMN2 interaction | 64 | 2.154 | 1.083 |

### Families

| Family | Contrast | Mean diff | Adjusted 95% CI | Outcome |
|---|---|---:|---|---|
| F6 | STMN2 0.10: docking off - on | +10.152 ATP | +9.315 to +10.989 | supported |
| F6 | STMN2 0.35: docking off - on | +10.309 ATP | +9.343 to +11.275 | supported |
| F6 | STMN2 0.80: docking off - on | +10.245 ATP | +9.332 to +11.158 | supported |
| F7 | Length 1000 vs 2000: effect difference | +9.091 ATP | +7.659 to +10.524 | supported interaction, positive |
| F7 | Length 3000 vs 2000: effect difference | -5.780 ATP | -6.532 to -5.027 | supported interaction, negative |
| F8 | STMN2 0.10 vs 0.35: effect difference | -0.157 ATP | -0.768 to +0.453 | unresolved |
| F8 | STMN2 0.80 vs 0.35: effect difference | -0.064 ATP | -0.602 to +0.474 | unresolved |

### Length dependence at STMN2 0.35

The three STMN2 levels are within about 0.2 ATP of each other at every length, so the 0.35 row is
representative.

| Axon length | Docking off: mean ATP (survival) | Docking on: mean ATP (survival) | Off minus on |
|---:|---|---|---:|
| 1000 um | 28.30 ATP (64/64) | 8.96 ATP (64/64) | +19.34 ATP |
| 2000 um | 11.21 ATP (64/64) | 0.90 ATP (5/64) | +10.31 ATP |
| 3000 um | 4.37 ATP (19/64) | 0.001 ATP (0/64) | +4.37 ATP |

### Decision log

- F6 is supported at all three STMN2 levels. Track integrity does not modify the docking-off rescue
  at this scope.
- F7 is supported in both directions. The rescue is strongest at 1000 um and weakest at 3000 um.
- F8 is unresolved at both contrasts. The STMN2 interaction is smaller than 1.1 ATP.
- Overall: **H5 is supported; the rescue magnitude is length-dependent.** At 3000 um the docking-off
  mean rises above threshold but only 19 of 64 seeds survive, so the rescue is incomplete at that
  length in the ATP-only condition.
- H1 was not tested in this phase.

### Limitations

- 120 s, ATP-only, standard 15 um demand zone, ALS-like brake, 800 mitochondria.
- Density was not held constant across length. With 800 mitochondria, density was 1.0 at 1000 um,
  0.50 at 2000 um, and 0.33 at 3000 um. The length effect is confounded with density and is
  provisional until the constant-density rerun.
- The 3000 um ATP-only arm is floor-limited. Phase 30A tests the parking desert and energy buffers.
- These are model observations, not validated biology.


## Confirmation v6 on the post-overhaul PDE + mechanistic model

Run 2026-12-12 via headless CLI (`als-sim confirm -seeds 40 -base-seed 1001 -duration 120`, run
`confirmation-1797096376591388838-demo-1`, wall time `121.37 s`, golden fingerprint `5db0e064...`).
F1 uses held-out seeds `1001`–`1040` (`n = 40` per primary cell); F2, F3, and F5 use seeds `1001`–`1010`
(`n = 10` per cell); `330` total runs.

Means:

| Scenario | n | Mean distal ATP | Survival | Stationary fraction |
|---|---:|---:|---:|---:|
| Healthy | 40 | 5.220 | 36/40 | 0.548 |
| ALS-like | 40 | 0.871 | 3/40 | 0.890 |
| Release the brake | 40 | 13.801 | 40/40 | 0.014 |
| STMN2 rescue with brake | 40 | 0.858 | 1/40 | 0.906 |
| Dual rescue | 40 | 15.966 | 40/40 | 0.122 |
| ALS-like docking off | 10 | 9.825 | 10/10 | 0.072 |

Decisions:

| ID | Claim | Outcome |
|---|---|---|
| H1 | Combination beats either single intervention | supported (inside MDE; see note) |
| H2 | Finite PCr rescues long axons | unresolved |
| H3 | Shuttle rate helps impaired transport (exploratory) | supported |
| H5 | Mid-axon docking raises jam density and changes distal ATP in ALS-like | supported |

Effects:

| Family | Contrast | n | Mean diff | d | Adjusted 95% CI | Bootstrap 95% CI | p adjusted |
|---|---|---:|---:|---:|---|---|---:|
| F1 | Release minus ALS-like | 40 | +12.930 | 3.112 | [+11.287, +14.573] | [+11.677, +14.174] | 0.0000 |
| F1 | Dual rescue minus ALS-like | 40 | +15.096 | 4.000 | [+13.480, +16.712] | [+13.929, +16.220] | 0.0000 |
| F1 | Dual rescue minus Release | 40 | +2.165 | 0.465 | [+0.448, +3.883] | [+0.787, +3.630] | 0.0110 |
| F1 | STMN2 rescue minus ALS-like | 40 | -0.013 | -0.075 | [-0.069, +0.043] | [-0.066, +0.040] | 0.6401 |
| F1 | Dual rescue minus STMN2 rescue | 40 | +15.109 | 3.994 | [+13.542, +16.675] | [+13.941, +16.241] | 0.0000 |
| F2 | Finite PCr minus ATP only at 1000 um | 10 | -0.599 | n/a | n/a | [-0.599, -0.599] | n/a |
| F2 | Finite PCr minus ATP only at 2000 um | 10 | +0.292 | 0.894 | [+0.058, +0.525] | [+0.092, +0.481] | 0.0199 |
| F2 | Finite PCr minus ATP only at 3000 um | 10 | +1.063 | 202.450 | [+1.058, +1.067] | [+1.060, +1.066] | 0.0000 |
| F3 | Shuttle 0.5 minus 0.2, Healthy | 10 | -0.000 | -0.303 | [-0.000, +0.000] | [-0.000, +0.000] | 0.3632 |
| F3 | Shuttle 0.5 minus 0.2, ALS-like | 10 | +0.169 | 2.773 | [+0.117, +0.221] | [+0.133, +0.204] | 0.0000 |
| F3 | Shuttle 0.5 minus 0.2, Dual rescue | 10 | 0.000 | n/a | n/a | [0.000, 0.000] | n/a |
| F5 | Docking on minus off, ALS-like | 10 | -8.955 | -2.799 | [-11.244, -6.667] | [-10.966, -7.233] | 0.0000 |

MDE: F1 `2.994` (`max_sd = 4.659`), F2 `0.459` (`0.326`), F3 `0.086` (`0.061`), F5 `4.501` (`3.199`).

What v6 shows:

1. **H5 remains strongly supported** after all Phase 1-2 PDE and mechanistic additions: turning
   mid-axon docking off raises ALS-like distal ATP by `+8.955` ATP (`[-11.244, -6.667]`) and cuts
   jam density from `0.784` to `0.094`.
2. **H1 shows a positive dual-minus-release gap (`+2.165` ATP, `p_adjusted = 0.0110`)**: under
   spontaneous `STMN2 < 0.25` catastrophe + repair (`Phase 2`), `Release` alone stabilizes at
   `13.801` ATP (`40/40`) vs `Dual rescue` at `15.966` ATP (`40/40`), yielding adjusted 95% CI
   `[+0.448, +3.883]`. Because `+2.165` sits below the `n = 40` realized F1 MDE (`2.994` ATP), the
   effect magnitude warrants confirmation at larger `n` before elevating H1 over H5.
3. **H3 is supported** in the ALS-like shuttle grid (`+0.169` ATP, `[+0.117, +0.221]`); **H2** shows
   a clear `3000 um` rescue (`+1.063` ATP) while `2000 um` (`+0.292` ATP) stays within the `n = 10`
   F2 MDE (`0.459`).

## Post-v6 Mechanistic Findings & Literature Validation (2026-12-12)

Post-overhaul (`v6`) experiments using `./bin/als-sim` identified and statistically confirmed two quantitative mechanistic predictions regarding `SNPH` modulation and `STMN2` epistasis.

### 1. Inverted-U ("Goldilocks") `SNPH` Therapeutic Window

- **Exploratory 10-step `SNPH` sweep** (`0.02..0.92`, `n = 15`, `120 s`, `mito = 800`): distal NMJ ATP peaked at `SNPH = 0.22` (`15.112 mM` at `STMN2 = 0.10`; `17.338 mM` at `STMN2 = 0.80`) compared with near-complete `SNPH` ablation at `SNPH = 0.02` (`13.093 mM` and `12.610 mM`, respectively).
- **Paired confirmatory test** (`n = 60` common seeds across 3x20 batches with `-seed 4001`, `4002`, `4003`; `120 s`, `mito = 800`, comparing `SNPH = 0.22` minus `SNPH = 0.02`):
  - `STMN2 = 0.10`: `mean(0.22) = 15.676 mM` vs `mean(0.02) = 11.701 mM`; paired `diff = +3.975 mM`, `SD = 5.995`, `t = 5.14`, `95% CI = [+2.426, +5.524]`, positive in `44/60` seeds.
  - `STMN2 = 0.80`: `mean(0.22) = 17.742 mM` vs `mean(0.02) = 13.918 mM`; paired `diff = +3.824 mM`, `SD = 5.780`, `t = 5.12`, `95% CI = [+2.331, +5.318]`, positive in `41/60` seeds.
- **Mechanism:** High `SNPH` (`>= 0.80`) traps mitochondria in proximal/mid-axon gridlock, whereas near-zero `SNPH` (`0.02`) causes retrograde dynein washout and loss of distal synaptic retention; partial anchoring (`~0.22`) balances mobility with distal NMJ dwell time.

### 2. "Honeymoon-then-Erosion" Temporal Epistasis (`Dual rescue` vs `SNPH release`)

- **Trajectory progression** (`n = 8` at `120 s`, `300 s`, `600 s`; `n = 5` at `burn-in = 600 s + 300 s = 900 s`): `stmn2-loss-snph-release` peaked transiently at `300 s` (`21.676 mM`), then eroded (`12.737 mM` at `600 s`, `9.506 mM` at `900 s`) as `track_integrity` declined (`0.929 -> 0.840 -> 0.728 -> 0.672`) and `true_jam_fraction` rose (`0.197 -> 0.480 -> 0.656 -> 0.697`). Over the same `900 s` horizon, `dual-rescue` preserved `track_integrity = 0.976` and `22.576 mM` ATP.
- **Paired confirmatory chronic test** (`n = 15` seeds `5001-5015`, `burn-in = 600 s + duration = 300 s`):
  - `Dual rescue`: `ATP = 23.190 mM`, `track_integrity = 0.977`, `true_jam_fraction = 0.203`.
  - `SNPH release`: `ATP = 10.887 mM`, `track_integrity = 0.666`, `true_jam_fraction = 0.716`.
  - Paired (`Dual rescue - SNPH release`): `diff = +12.303 mM`, `SD = 5.954`, `t = 8.00`, `95% CI = [+9.006, +15.601]`, positive in `14/15` seeds.

### 3. Primary Literature Grounding & Calibration Scope

- **Established biology:**
  - **Kang et al., *Cell* (2008)** (*"Docking of axonal mitochondria by syntaphilin controls their mobility and affects short-term facilitation"*): established `SNPH` as the outer-membrane microtubule docking anchor maintaining stationary mitochondrial pools at presynaptic boutons for local energy and Ca2+ buffering, and showed `snph` deletion disrupts stationary synaptic retention.
  - **Zhu & Sheng, *J. Biol. Chem.* (2011)**, 286(26):23432-23440 (DOI `10.1074/jbc.M111.237818`, PMID `21518771`): crossing `SOD1^G93A` mice with `snph-/-` doubled axonal mitochondrial mobility **but failed to delay ALS onset, prevent motor neuron loss, or extend lifespan** — consistent with our model prediction that complete `SNPH` ablation (`0.02`) sacrifices distal retention and fails when underlying cytoskeletal pathology persists.
  - **Klim et al., *Nature Neuroscience* (2019)**: established that nuclear TDP-43 loss in ALS causes cryptic-exon splicing depletion of `STMN2`, impairing microtubule dynamics, axonal maintenance, and NMJ survival, and that restoring `STMN2` rescues axonal maintenance.
- **Novel model predictions:** While prior literature discusses `snph-/-` qualitatively and `STMN2 + SNPH` conceptually, it does not quantify either (a) a non-monotonic **inverted-U `SNPH` therapeutic window** (`~0.22` optimal between gridlock and retrograde washout) or (b) **acute-vs-chronic temporal epistasis inversion** where an early `SNPH`-release ATP surge (`300 s`) masks progressive `STMN2`-loss track erosion and `71.6%` active jamming by `900 s`.
- **Calibration caveat:** On current default parameters, the `Calibration` scorecard passes `5/9` targets (`motile_fraction_healthy`, `motile_fraction_snph_low`, `velocity_healthy`, `stmn2_depletion`, `stmn2_recovery`) with `4` known deviations (`density_healthy`: `0.500` vs `[1.3, 2.1]`; `fission_fusion_rate`: `0.568` vs `[0.02, 0.1]`; `atp_diffusion`: `125` vs `[52, 120]`; `pcr_diffusion`: `250` vs `640`).
