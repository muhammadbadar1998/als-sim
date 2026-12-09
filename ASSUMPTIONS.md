# Assumptions Register

ALS Axon Lab, 2026-12-09. This file lists the biological and numerical assumptions that shape the
model, how each is evidenced, and whether it is validated, a proxy, or a known gap. It is the
assumption register, not a claim of biological validation.

## Unit contract

- Distances are micrometres, time is seconds, and concentrations are model units.
- ATP is a model bookkeeping unit. The model does not claim an absolute ATP concentration or flux.
  Claims use normalized ATP, survival fractions, and relative paired effects.
- Diffusion coefficients use `bin^2/s` and are converted to `um^2/s` for comparison where noted.
- The NMJ survival threshold and NMJ demand are model definitions, not clinical thresholds.
- A parameter may move to a stronger evidence class only when a published value and unit are
  recorded in its source note.

## Assumptions

| Assumption | Model role | Evidence | Status | Action |
|---|---|---|---|---|
| One-dimensional axon with 8 parallel lanes, 5 um bins, 2000 um default | Geometry | `configuration_range` | Setup choice | Documented scale; length sweeps must hold density constant |
| Fixed 0.01 s timestep | Numerics | Numerical choice | Deterministic | Keep fixed |
| STMN2 loss raises basal microtubule catastrophe | Track integrity | Conflicting: PNAS 2025 finds no baseline polymer difference; bioRxiv 2026 finds increased basal polymerization | Weak assumption | Phase 31 makes basal catastrophe weak and STMN2-independent |
| STMN2 loss impairs recovery after acute microtubule injury | Track integrity and recovery | PNAS 2025; bioRxiv 2026; Nature Neurosci 2023 | Directional support, no model-unit half-time | Phase 31 adds an acute injury assay and STMN2-dependent recovery |
| A bin breaks only when cargo load meets `break_threshold` | Breakage | `model_proxy`; cytosim break threshold is not convertible to cargo counts | Structural gap | Phase 31 makes breakage depend on integrity plus load |
| `break_threshold` 3 cargo per bin | Breakage | `model_proxy` | Proxy | Keep, but re-evaluate after Phase 31 |
| Mitochondrial density 0.50 per lane per 10 um | Population | Published 1.7 +/- 0.4 (Kang 2008) | 0.29x deviation | Phase 32 raises default and scales count with length |
| Stationary pool about 62% and motile 38% | SNPH docking | Kang 2008 | Matched at 120 s | Preserve under density change |
| Motile velocity 0.5 +/- 0.4 um/s | Motors | Kang 2008 | Matched | Preserve under density change |
| Fission and fusion attempt rates 0.02 1/s | Organelle dynamics | Published per-organelle rates about 0.02 to 0.1 per minute | Too many events | Phase 32 corrects event rates, not only totals |
| ATP production 6.0 ATP/s per mitochondrion | Energy | `output_unit` | Bookkeeping | No absolute ATP claim |
| ATP diffusion 5 bin^2/s and PCr diffusion 10 bin^2/s | Energy | Vendelin 2008; de Graaf 2000 | Inside published ranges | Keep |
| PCr shuttle and glycolysis parameters | Energy buffers | `model_proxy` | Off by default | Keep exploratory |
| Stress field is an arbitrary a.u. proxy | Stress | `model_proxy` | Exploratory | Do not use in primary claims |
| Activity signal is a firing proxy | Activity | `model_proxy` | Exploratory | Do not use in primary claims |
| SNPH docking rate 0.27 1/s | Stationary pool | `model_proxy` calibrated to pool fraction | Proxy | Keep; revalidate after density change |
| NMJ survival is distal ATP below 1.50 with NMJ health below 0.50 | Outcome | `output_unit` | Model definition | Do not call a clinical threshold |
| Motor speeds 0.77 and 0.36 um/s | Motors | Literature range about 0.1 to 1.0 um/s | Matched | Keep |
| Motor ATP cost 0.02 ATP/s per cargo | Motors | Aggregate proxy from kinesin hydrolysis | Proxy | Do not treat as per-motor count |
| 120 s run is an acute transport window | Time scale | Model choice | Not disease progression | Add a 600 s recovery assay in Phase 31 |

## Known unresolved gaps

1. The STMN2 axis is structurally weak because breakage is load-gated. Phase 31 addresses this.
2. Mitochondrial density is below the published range. Phase 32 addresses this.
3. Fission and fusion event counts exceed published per-organelle rates. Phase 32 addresses this.
4. Absolute ATP is not calibrated. The unit contract keeps claims relative.
5. The stress, activity, PCr, glycolysis, and break-threshold parameters are proxies and are not
   primary claims.

## Data sources

- Kang et al. 2008, Cell 132:762-773: mitochondrial density, stationary pool, and velocity.
- Safiulina and Kaasik 2013, PLoS Biol 11:e1001755; Twig et al. 2008, BBA 1777:1248; Yu et al.
  2016, Sci Rep 6:18981: fission and fusion event rates.
- Klim et al. 2019, Nat Neurosci 22:167-179; Melamed et al. 2019, Nat Neurosci: STMN2 depletion.
- PNAS 2025, doi 10.1073/pnas.2502294122: STMN2 and microtubule assembly, with no baseline
  polymer difference.
- bioRxiv 2026.11.07.764673: STMN2 depletion and impaired microtubule recovery, preprint and
  directional only.
- Nature Neurosci 2023, doi 10.1038/s41593-023-01496-0: STMN2 loss and axonal collapse.
- Vendelin 2008, Am J Physiol 295:C1302; de Graaf et al. 2000: ATP and PCr diffusion.
- The cytosim_MT_breaking reference: break-threshold concept, not a convertible cargo count.
