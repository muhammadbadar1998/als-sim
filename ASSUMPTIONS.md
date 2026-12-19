# Assumptions Register

ALS Axon Lab, updated 2026-12-18 (v8 Scientific Rigor overhaul). This file lists the biological
and numerical assumptions shaping the simulator, how each is evidenced, and whether it is an input
anchor, an emergent validation target, a proxy, or a known gap.

## Unit contract

- Distances are micrometres (`um`), time is seconds (`s`), and concentrations are model units.
- ATP is a bookkeeping unit. Absolute biological concentration and flux are not claimed; claims use
  normalized ATP, survival fractions, Kaplan-Meier times, and matched-seed paired effects.
- Diffusion coefficients are parameterized in `um^2/s` (converted internally for Crank-Nicolson
  solves on `5 um` bins).
- NMJ survival (`distal_atp >= 1.50` and `nmj_health >= 0.50`) is a model definition, not a clinical
  threshold.
- Parameters may move to a stronger evidence class only when a published value and unit are
  recorded in `internal/bio/calibration.go` (`TestEvidenceSources` lints every entry).

## Assumptions

| Assumption | Model role | Evidence | Kind / Status | Action / Verification |
|---|---|---|---|---|
| 1D axon, 8 parallel lanes default (`4` in calibrated preset), `5 um` bins | Geometry | `configuration_range` | Setup choice | Length sweeps (`FF` vs `S`) scale `mito_count` and `spawn_rate` with length |
| Fixed `dt = 0.01 s` timestep | Numerics | Numerical choice | Verified | `TestTimestepConvergence` passes across `0.005 / 0.010 / 0.020 s` |
| `burn_in_s` pre-equilibration (up to `600 s`) | Initialization | Numerical choice | Verified | Tested in `v8-H3` (`300 s` burn-in Goldilocks invariance) |
| Crank-Nicolson PDE diffusion (ATP, PCr, Stress, ROS, Ca2+) | Transport | Numerical method | Verified | Unconditionally stable (`pde_test.go`) |
| `STMN2` loss raises catastrophe and impairs acute repair | Track integrity | Klim/Melamed 2019; PNAS 2025; bioRxiv 2026; Nat Neurosci 2023 | `anchor` (depletion) + `emergent` (recovery `>= 1.20x`) | Verified in `validation_targets.csv` |
| Load-gated + spontaneous catastrophe threshold (`break_threshold = 3`) | Breakage | `model_proxy` | Proxy | Re-evaluate sensitivity when tuning new disease axes |
| Mitochondrial density `1.7 +/- 0.4` per lane per `10 um` | Population | Kang et al. 2008 *Cell* 132:762-773 | `anchor` (`0.50` legacy default; `1.70` calibrated) | `v7-calibrated-9of9` matches `1.70` exactly |
| Stationary pool ~62% / motile ~38%, `snph-/-` ~76% | SNPH docking | Kang et al. 2008 | `emergent` | Both healthy and low-SNPH motile targets pass |
| Motile velocity `0.5 +/- 0.4 um/s` | Motors | Kang et al. 2008 | `emergent` | Verified inside `[0.1, 0.9] um/s` |
| Fission & fusion rate `0.02 - 0.10 /min` per mito | Organelle dynamics | Safiulina & Kaasik 2013; Twig 2008; Yu 2016 | `emergent` | `v7-calibrated-9of9` (`0.0006/s`) passes published band |
| Health-conserving asymmetric fission (`fission_asymmetry = 0.15` in v8) | Quality control | Twig et al. 2008 *EMBO J* 27:433-446 | `reference_informed` | Verified in `TestMitophagyAndAsymmetricFission` (mean health conserved) |
| Axonal mitophagy clearance (`mitophagy_rate = 0.006 - 0.015 /s` in v8) | Quality control | Ashrafi et al. 2014 *JCB*; Evans & Holzbaur 2020 *JCB* | `reference_informed` | Eliminates `480 s` senescence cliff (`healthy_homeostasis_300s`) |
| Mitochondrial `health_decay = 0.0004 /s` in v8 (`0.002 /s` legacy) | Aging | Model timescale alignment | Proxy / aligned | Matches axonal transit time so soma supply keeps distal end alive |
| Damaged-mito `ROS` leak + bystander oxidation (`ros_*`) | Oxidative loop | Zorov et al. 2014 *Physiol Rev* 94:909-950 (RIRR) | `model_proxy` | `Chase-1A` pinned extinction cliff at `0.020` without mitophagy; v8 runs `0.030` with active mitophagy |
| Synaptic `Ca2+` influx, buffering, Miro1 arrest (`ca_*`, `miro_ca_arrest`) | Demand / arrest | Wang & Schwarz 2009 *Cell* 136:163-174 | `reference_informed` / `model_proxy` | Exact rates are proxies; mechanism anchored |
| Michaelis-Menten motor ATP gating (`motor_atp_km`) | Motor kinetics | Schnitzer & Block 1997; Visscher 1999 | `reference_informed` | Effective axonal Km is a model target |
| Physical irreversible NMJ retraction (`nmj_retract_rate`) | Dying-back | `model_proxy` | Proxy | Captures irreversible length loss during starvation |
| ATP production `6.0 mM/s`, decay `0.50 /s`, NMJ demand `1.0 mM/s` | Energy | `output_unit` | Bookkeeping | No absolute biological ATP claim |
| ATP diffusion `86 um^2/s` (cal), PCr diffusion `640 um^2/s` (cal) | Energy | Vendelin 2008; de Graaf 2000 | `anchor` | Inside published ranges |
| Stress, activity, PCr pool, glycolysis, demand halting | Secondary loops | `model_proxy` | Proxy | Exploratory unless separately pre-registered |
| Statistical inference uses paired CRN + Holm-Bonferroni + BCa CI | Statistics | Standard practice | Enforced in code | `internal/sim/discovery.go` and `uncertainty.go` |

## Known unresolved gaps

1. **Legacy default vs calibrated preset:** Legacy default keeps `0.50` mitos/lane/10 um and v7/v8 loops off (`0`) solely so existing golden fingerprints remain regression-stable; scientific experiments should use `v7-calibrated-9of9` (`10/10`) or `v7-coupled-*` presets.
2. **Spatial soma biogenesis:** New mitochondria spawn at `x ~ 0` (`soma`); replacing cleared distal organelles across `2000-3500 um` creates realistic transport lag (`~1 h` transit time).
3. **1D geometry and omitted cell types:** Astrocytes, Schwann cells, microglia, and 3D branching are outside scope.
4. **Proxy parameters:** Exact rates for `ROS`, `Ca2+`, `stress`, `activity`, `PCr`, `glycolysis`, and `nmj_retract_rate` are unmeasured proxies; sensitivity checks and ablation comparisons are mandatory before drawing mechanistic claims.
5. **Non-CI historical probe:** `TestV4PowerCheck` (`-tags probe`) targets an obsolete v4 `MDE <= 1.0 ATP` sizing rule and is intentionally excluded from CI.

## Primary sources

- Kang et al. 2008, *Cell* 132(1):137-148 / 762-773: `SNPH` docking, density, stationary pool, velocity.
- Twig et al. 2008, *EMBO J* 27:433-446 & *BBA* 1777:1248: asymmetric fission segregating depolarized daughters for mitophagy.
- Wang & Schwarz 2009, *Cell* 136(1):163-174: Miro1/`Ca2+`-dependent kinesin-1 arrest.
- Zhu & Sheng 2011, *J. Biol. Chem.* 286(26):23432-23440: `snph-/-` in `SOD1^G93A` mice did not slow onset or lifespan.
- Safiulina & Kaasik 2013, *PLoS Biol* 11:e1001755; Yu et al. 2016, *Sci Rep* 6:18981: fission/fusion event rates.
- Ashrafi et al. 2014, *J. Cell Biol.* 206(5):655-670; Evans & Holzbaur 2020, *J. Cell Biol.* 219:e201909099: local axonal PINK1/Parkin mitophagy.
- Zorov, Juhaszova & Sollott 2014, *Physiol. Rev.* 94(3):909-950: ROS-induced ROS release (RIRR).
- Kaplan et al. 2014, *Neuron* 81:333-348; Nijssen et al. 2017, *Acta Neuropathol.*: `FF` vs `S`/oculomotor vulnerability.
- Lin et al. 2017, *Neuron* 94(3):595-610: stress-induced `SNPH` release and retrograde clearance.
- Klim et al. 2019, *Nat. Neurosci.* 22:167-179; Melamed et al. 2019, *Nat. Neurosci.* 22:180-190; Baughn et al. 2023, *Science* 379:1140-1149: TDP-43 loss -> `STMN2` cryptic splicing & ASO rescue.
- Vendelin et al. 2008, *Am. J. Physiol.* 295:C1302; de Graaf et al. 2000: ATP and PCr diffusion.
- PNAS 2025 (`doi:10.1073/pnas.2502294122`); bioRxiv 2026 (`2026.11.07.764673`, preprint directional only); Nat Neurosci 2023 (`doi:10.1038/s41593-023-01496-0`).
