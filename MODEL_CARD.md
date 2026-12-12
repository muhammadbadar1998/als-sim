# Model Card: ALS Axon Lab

- **Model:** ALS Axon Lab, deterministic axonal transport and distal NMJ ATP simulator.
- **Version:** 0.3.0, Phase 30 validity foundation.
- **Owner:** ALS Axon Lab project.
- **Last updated:** 2026-12-09.

## Intended use

The model is a hypothesis-testing instrument for how STMN2-mediated microtubule integrity and
SNPH-mediated mitochondrial anchoring interact with distal NMJ ATP in an ALS-like state. It is used
for deterministic simulations, parameter sweeps, dashboard demonstrations, and pre-registered
experiments. It is not a clinical tool, a diagnostic, a patient-specific model, or a predictor of
human disease course.

## Scale and units

- One-dimensional axon, 1000 to 5000 um, 8 parallel lanes by default, 5 um bins.
- Fixed timestep 0.01 s. The standard transport run is 120 s. The Phase 31 recovery assay is 600 s.
- Distances in micrometres, time in seconds, ATP in model units.
- ATP is bookkeeping. Absolute concentration and flux are not claimed.
- NMJ survival is distal ATP below 1.50 model units with NMJ health below 0.50. This is a model
  definition, not a clinical threshold.

## Inputs and outputs

Inputs: geometry, mitochondrial count, STMN2 expression, SNPH anchoring and release, mid-axon
docking, motor speeds and attachment, ATP production and diffusion, stress, fission and fusion,
activity, demand halting, and optional PCr and glycolysis.

Outputs: distal NMJ ATP, NMJ health, survival, track integrity, break fraction and break events,
jam density, stationary fraction, mean mitochondrial health and size, motor ATP, stress, and
optional PCr, lactate, and glycolytic ATP.

## Core assumptions

1. The axon is a one-dimensional multi-lane corridor. Three-dimensional geometry is out of scope.
2. Motor cargo follows a flat Struct-of-Arrays state with deterministic seeded randomness.
3. The primary H5 mechanism is the mid-axon SNPH stationary pool. Releasing the brake is the
   dominant rescue in the current model.
4. STMN2 loss is currently modeled as a basal catastrophe promoter and repair factor. This is under
   revision because the baseline evidence conflicts and the model's STMN2 axis is weak.
5. Breakage is load-gated. A bin breaks only when cargo load meets a threshold. This makes STMN2
   nearly inert in unloaded bins and is a known structural gap.
6. Mitochondrial density is 0.50 per lane per 10 um against a published 1.7 +/- 0.4. This is a
   known deviation.
7. Fission and fusion produce more events than published per-organelle rates. This is a known gap.
8. ATP production, NMJ demand, and survival thresholds are model units. They are not absolute
   biological values.
9. Stress, activity, PCr, glycolysis, and break-threshold parameters are proxies and are not
   primary claims.

## Validation status

Matched or inside published ranges:

- Stationary pool about 62%, motile about 38% at the default.
- Motile velocity about 0.5 um/s inside the published 0.1 to 1.0 um/s range.
- ATP and PCr diffusion parameters inside the recorded literature ranges.

Known deviations and open gaps:

- Mitochondrial density is 0.29x the published value.
- STMN2 0.10 versus 0.80 changes track integrity only from 0.976 to 0.985 and has no ATP effect.
  The STMN2 assumption is being corrected in Phase 31.
- Fission and fusion event counts exceed published per-organelle rates.
- Absolute ATP is not validated.
- The Phase 29 length effect is confounded with density because `mito_count` was fixed while length
  changed. It is provisional until the constant-density rerun.

See [VALIDATION.md](./VALIDATION.md), [CALIBRATION.md](./CALIBRATION.md), and
[ASSUMPTIONS.md](./ASSUMPTIONS.md) for the evidence classes, sources, and gaps.

## Data provenance

The target table is in `internal/bio/testdata/validation_targets.csv` and is embedded in the
binary. Primary sources include Kang et al. 2008, Safiulina and Kaasik 2013, Twig et al. 2008,
Klim et al. 2019, Melamed et al. 2019, PNAS 2025, bioRxiv 2026, Nature Neurosci 2023, Vendelin 2008,
and de Graaf et al. 2000. The bioRxiv 2026 result is a preprint and is used only as a directional
target.

## Limitations

- Not clinically validated.
- Not a patient-specific model.
- Does not predict human disease progression.
- Absolute ATP units are bookkeeping.
- Three-dimensional geometry and molecular detail are out of scope.
- The model is sensitive to parameters that are proxies, not measurements.
- A result is reported with its seed block, interval, and minimum detectable difference.

## Ethical and communication notes

Do not present model outputs as clinical evidence. Do not claim a treatment effect. Do not omit the
seed block, interval, survival fraction, and model version when reporting a result. Label any
unmeasured value as a proxy.
