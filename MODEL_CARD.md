# Model Card: ALS Axon Lab

- **Model:** ALS Axon Lab, deterministic axonal transport and distal NMJ ATP simulator.
- **Version:** 0.4.0 (v8 Scientific Rigor, Mitophagy & Coupled Biophysics).
- **Owner:** ALS Axon Lab project.
- **Last updated:** 2026-12-18.

## Intended use

The model is a hypothesis-testing instrument for how `STMN2`-mediated microtubule integrity,
`SNPH`-mediated mitochondrial anchoring, axonal quality control (mitophagy and asymmetric fission),
`Ca2+`/Miro1 signaling, and oxidative stress interact to govern distal NMJ ATP survival in an
ALS-like state. It is used for deterministic simulations, parameter sweeps, interactive exploration,
teaching, and pre-registered experiments. It is **not** a clinical tool, a diagnostic, a
patient-specific model, or a predictor of human disease progression.

## Scale and units

- One-dimensional axon, 1000 to 5000 um, 8 parallel lanes by default (`4` lanes in the 10/10
  calibrated preset to match published per-lane density), 5 um bins.
- Fixed timestep `dt = 0.01 s` (verified convergent across `dt = 0.005, 0.010, 0.020 s` in
  `TestTimestepConvergence`). Standard acute window `120 s`; chronic/recovery windows `300 to 900 s`;
  optional steady-state pre-equilibration via `burn_in_s` (up to `600 s`).
- Distances in micrometres, time in seconds, ATP/PCr/Ca2+/ROS in model units.
- ATP is bookkeeping. Absolute biological concentration and single-organelle flux are not claimed;
  claims rely on normalized ATP, survival fractions, and matched-seed paired effects.
- NMJ survival is defined as `distal_atp >= 1.50` model units **and** `nmj_health >= 0.50` (a model
  definition, not a clinical threshold).

## Architecture and physics (v6 through v8)

- **PDE transport:** Crank-Nicolson implicit diffusion solvers for ATP, PCr, stress, ROS, and
  `Ca2+`, unconditionally stable across timesteps and diffusion constants.
- **Organelle dynamics:** Flat Struct-of-Arrays (SoA) mitochondria (`0 B/op`, `0 allocs/tick` on
  `BenchmarkStep800` and `BenchmarkStep5000`) with `O(N)` spatial-hash fission/fusion, health-conserving
  asymmetric fission (`fission_asymmetry`), and axonal mitophagy clearance (`mitophagy_rate`, tracked
  by `mitophagy_cleared`) replacing legacy free-energy health bonuses in v8 presets.
- **Transport & anchoring:** Kinesin/dynein speeds, lateral lane switching around broken bins,
  per-cargo `SNPH` damage shedding, non-forced NMJ boundary, load-gated plus spontaneous `STMN2`
  track catastrophe and repair, and optional Michaelis-Menten ATP motor gating (`motor_atp_km`).
- **Coupled v7/v8 loops (default `0` for backward compatibility):** Damaged-mitochondrion `ROS`
  leak and bystander oxidation (`ros_*`), distal synaptic `Ca2+` influx / MCU buffering / Miro1
  arrest (`ca_*`, `miro_ca_arrest`), ATP-coupled track repair (`atp_repair_km`), physical irreversible
  NMJ retraction (`nmj_retract_rate`), and zero-alloc scheduled interventions (`step`, `ramp`,
  `pulse`, `trigger_atp_lt`).
- **Determinism & statistics:** Seeded ChaCha8 RNG with common random numbers (CRN) across
  contrasts. `RunDiscovery` computes Student `t`, BCa bootstrap 95% CIs, Cohen's `d`,
  Holm-Bonferroni family-adjusted `p`-values, exact Kaplan-Meier survival curves, and Bliss synergy.

## Validation status (10/10 = 4 Input Anchors + 6 Emergent Phenotypes)

To avoid conflating hard-coded input parameters with emergent predictions,
`internal/bio/testdata/validation_targets.csv` tags every target as **`anchor`** or **`emergent`**:

- **Input anchors (4/4):** `density_healthy`, `atp_diffusion`, `pcr_diffusion`, `stmn2_depletion`.
- **Emergent phenotypes (6/6 in `v7-calibrated-9of9` / `als-sim fit`):**
  `motile_fraction_healthy`, `motile_fraction_snph_low`, `velocity_healthy`, `fission_fusion_rate`,
  `stmn2_recovery` (directional `>= 1.20x`), and `healthy_homeostasis_300s` (surviving 300 s
  healthy turnover with `mean_mito_health >= 0.25`).
- Legacy default parameters intentionally keep `v6` backward compatibility for golden fingerprint
  regression protection (`density` `0.50` vs `1.7`, v7/v8 loops defaulted to `0`).

## Key falsifications and limitations recorded

- **Unbuffered `ROS` runaway (`v7-H3` / `Chase-1A`):** With zero mitophagy, `ros_damage_leak`
  triggers a global extinction cliff at `0.020` (`20x` below the old `0.400` preset), killing even
  healthy `STMN2=0.85` axons. v8 adds mitophagy + asymmetric fission + physiological `health_decay`.
- **Pulsed `SNPH` chronotherapy (`v7-H5` / `Chase-5`):** Falsified against static partial `SNPH`
  (`0.22`); slow square-wave toggling increases jams and loses to its time-averaged static anchor
  via Jensen's inequality.
- **9/9 senescence cliff (`Chase-4`):** Fixed in v8 by matching `health_decay = 0.0004/s` to the
  axonal transit timescale alongside gentle mitophagy (`0.006/s`) and asymmetric fission (`0.15`).
- **Known proxies & limits:** Stress, activity, Ca2+/ROS rates, PCr capacity, glycolysis, and
  `break_threshold` are `model_proxy` values, not wet-lab measurements. Geometry is 1D; axonal
  length comparisons must hold mitochondrial density constant. Absolute ATP is bookkeeping only.

See [VALIDATION.md](./VALIDATION.md), [CALIBRATION.md](./CALIBRATION.md),
[ASSUMPTIONS.md](./ASSUMPTIONS.md), [HYPOTHESES.md](./HYPOTHESES.md), and
[RESULTS.md](./RESULTS.md).

## Ethical and communication notes

Do not present model outputs as clinical evidence or patient predictions. Always report seed block,
interval (95% CI / BCa), survival fraction, effect size, multiplicity adjustment (Holm), and model
version. Explicitly distinguish `anchor` inputs from `emergent` phenotypes and label proxy values.
