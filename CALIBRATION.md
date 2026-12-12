# Calibration Audit 2026-12-08

Every ALS parameter is listed below with its model default, its evidence class (as shown in the
Validation tab), the published anchor found for it, and the gap that keeps it out of a stronger
class. The audit rule is the one in `.kilo/BIO_CONTEXT.md`: a parameter moves up a class only when
a specific published value and unit are recorded in the source note.

Class ladder: `literature_range` (published value/range) > `reference_informed` (named mechanism,
value not measured) > `model_proxy` (authored proxy in model units) > `output_unit` (ATP
bookkeeping) / `configuration_range` (setup geometry). No entry is validated biology.

## Parameters with a published anchor (literature_range)

| Parameter | Default | Published anchor | Source |
|---|---|---|---|
| `stmn2` | 0.35 (about 65% depletion) | STMN2 mRNA reduced about 50-85% after TDP-43 knockdown in human motor neurons; the 0.35 baseline sits inside that range | Klim et al. 2019 Nat Neurosci 22:167-179; Melamed et al. 2019 Nat Neurosci (PMC6348009) |
| `snph_anchor` | 0.62 | 38 +/- 16% of axonal mitochondria motile, so the stationary pool is about 62%; snph deletion raises motile to 76 +/- 20%. Default moved 0.60 to 0.62 to match | Kang et al. 2008 Cell 132:762-773 |
| `kinesin_fast` | 0.77 um/s | KIF5A single-motor 0.45 +/- 0.11 um/s; kinesin-1 gliding 0.73-0.88 um/s; processive range 0.1-1.0 um/s | EMBO J 2022 (PMC9346498); Ebbing et al. 2008 Hum Mol Genet; kinesin-1 review 2021 |
| `kinesin_slow` | 0.36 um/s | Motile mitochondrial pool 0.2-2.0 um/s, average 0.5 +/- 0.4 um/s | Kang 2008 Cell; review PMC7572491 |
| `dynein_fast` | 0.77 um/s | Shares the kinesin gliding range; dynein drives retrograde mitochondrial transport in the same pool | Ebbing 2008; Kang 2008 |
| `dynein_slow` | 0.36 um/s | Retrograde velocity in the 0.2-2.0 um/s motile pool | Kang 2008; review PMC7572491 |

## Reference-informed parameters (named mechanism, value not measured)

| Parameter | Default | Reference note |
|---|---|---|
| `track_catastrophe` | 0.005 1/s | No measured catastrophe rate in per-bin units; starting target only. |
| `track_repair` | 0.010 1/s | Track regrowth rate not measured in these units. |
| `motor_atp_cost` | 0.02 ATP/s | Kinesin hydrolyzes 1 ATP per 8 nm step (standard chemomechanical coupling); at 0.77 um/s that is about 96 ATP/s per active motor. This parameter is the model's aggregate share, not a per-step count. |
| `fission_rate` / `fusion_rate` | 0.02 1/s | Published per-organelle event rates: 0.023 +/- 0.003 events per mitochondrion per minute (Safiulina and Kaasik 2013 PLoS Biol 11:e1001755), about 0.05 per minute in axons (Yu et al. 2016 Sci Rep 6:18981), about 5 fusion-fission cycles per hour (Twig et al. 2008 BBA 1777:1248). The model rate is a per-tick attempt probability, so observed event counts exceed the per-organelle rates; kept as a calibration target. |
| `fusion_rescue` | 0.1 | Complementation on fusion is real (Twig 2008); the numeric bonus is a model target. |
| `health_decay` | 0.002 1/s | kd from the mitofusion reference (lenafabr/mitofusion); not independently measured. |
| `atp_diffusion` | 5 bin^2/s (125 um^2/s) | Measured intracellular ATP diffusion: 52-83 um^2/s in cardiomyocytes (Vendelin 2008 Am J Physiol 295:C1302), about 120 um^2/s for ATP-Cy3B in A549 cytoplasm (2023), estimated 500 um^2/s for neuronal ATP (de Graaf et al. 2000). The model value sits inside the range. |
| `pcr_diffusion` | 10 bin^2/s (250 um^2/s) | Published neuronal phosphocreatine diffusion about 640 um^2/s (de Graaf et al. 2000); the model proxy is lower. |

## Model proxies (no measured value exists in these units)

`snph_release` (release kinetics not measured; Kang 2008 shows immobilization, not rates),
`recycle_threshold`, `demand_stop_prob`, `demand_restart`, `demand_zone_um` (set to one ATP decay
length, about 16 um), `break_threshold` (cargo per bin; the cytosim_MT_breaking reference uses a
50 pN force threshold, which is not convertible to cargo counts), `activity_rate`,
`activity_decay`, `activity_stop_prob`, `activity_anchor_bonus` (activity is a firing proxy from
Kang 2013 JCB and Chen and Sheng 2013; no measured values exist in these units), `motor_attach`,
`motor_detach`, all `stress_*` (arbitrary a.u. field), `fission_health`, `fusion_distance` (about
1 in 14 mitochondrial contacts fuse, Safiulina 2013; 5 um is a contact-reach proxy),
`mito_size_max`, `dying_back_rate`, `spawn_rate`.

## Output-unit ATP bookkeeping (not convertible to measured flux)

`atp_production` (6.0 ATP/s per mitochondrion; a real organelle produces orders of magnitude more,
so this is a bookkeeping unit), `atp_decay`, `nmj_demand`, `nmj_survival_threshold` (model survival
definition, not a clinical threshold).

## Configuration ranges (setup, not measurements)

`axon_length` (1000-5000 um), `lanes` (1-16), `mito_count` (100-5000). Measured axonal
mitochondrial density is about 1.7 +/- 0.4 per 10 um (Kang 2008), about 340 over 2000 um; the
model runs 800 (100 per lane across 8 lanes) to keep jamming possible, a documented modeling choice.

## Gaps and pending work

1. No measured values exist for the a.u. stress field, the ATP bookkeeping units, `bin^2/s` beyond
   the conversions above, or `cargo per bin`; these cannot move out of proxy/output/configuration
   classes by literature alone.
2. The fission/fusion attempt rates produce more events than published per-organelle frequencies;
   matching event rates would change the Phase 12c calibration and is a modeling decision, not a
   parameter swap.
3. Defaults were changed only where a clean published central value exists: `snph_anchor` 0.60 to
   0.62. All other defaults already sit inside published ranges or are documented as unmeasurable.
4. The gate reran the four scenarios under the corrected model (velocity de-compounding,
   load-gated breakage with `break_threshold` 3, `snph_anchor` 0.62). All four sustain distal ATP
   above 1.50 (Healthy 13.48, ALS-like 10.91, Release 13.09, Dual rescue 15.41); the old ALS-like
   collapse was largely an artifact of the velocity-compounding bug. The corrected-model baseline
   is in VALIDATION.md; the confirmation families stay historical.

## Behavioral gaps (2026-12-08, probe suite)

The corrected model reproduces motile transport velocity but not the stationary pool at the
defaults, measured by `go test -tags probe ./internal/bio -run TestBehavior`:

| Phenotype | Published (Kang 2008) | Model (10 seeds, 120 s) | Status |
|---|---|---|---|
| Motile velocity | 0.5 +/- 0.4 um/s | 0.568 um/s | gate passes |
| Motile fraction | 38 +/- 16% | 99.2% | recorded deviation |
| SNPH stationary pool | ~62% | 0.1% | recorded deviation |
| Density (per lane, per 10 um) | 1.7 +/- 0.4 | 0.50 (0.29x) | recorded deviation |

Reasoning: the model's SNPH anchoring propensity applies at initialization and at the axon end
only; mid-axon docking happens only through the demand zone and activity, so an anchored cargo is
released (0.15 1/s) and recycled rather than forming a persistent stationary pool. Reproducing
the stationary/motile balance needs a mid-axon SNPH docking mechanism, which is a new biology
phase, not a calibration target. Until then the deviation is recorded, not hidden.

## Stationary-pool closure (2026-12-08, Phase 25)

The mid-axon docking mechanism adds `snph_dock_rate` 0.27 1/s (`model_proxy`) and a proportional
docking hazard `snph_dock_rate * snph_anchor * dt` in the axon shaft. The defaults now reproduce the
measured pool rather than recording a deviation:

| Phenotype | Published (Kang 2008) | Model (10 seeds, 120 s) | Status |
|---|---|---|---|
| Motile velocity | 0.5 +/- 0.4 um/s | 0.565 um/s | gate passes |
| Motile fraction | 38 +/- 16% | 38.3% | gate passes |
| SNPH stationary pool | ~62% | 61.6% | gate passes |
| snph-deletion motile (anchor 0.05) | 76 +/- 20% | 90.3% | perturbation gate passes |
| Density (per lane, per 10 um) | 1.7 +/- 0.4 | 0.50 (0.29x) | recorded deviation |

The deletion perturbation holds release kinetics at the default and lowers only `snph_anchor`, so
it tests the mechanism response rather than only the baseline point. The five-scenario gate (five
scenarios x 10 seeds x 120 s, common seeds) records Baseline 4.504 ATP and 9/10 survival, ALS-like
0.843 and 0/10, Release 15.669 and 10/10, STMN2 rescue with brake 0.765 and 0/10, and Dual rescue
17.178 and 10/10. The gate requires the Healthy baseline to stay viable (at least 7/10) and does
not require a scenario ordering.

Golden fingerprints were deliberately rebased once for the mechanism change; the old baseline
seed-1 signature was `d6782c70...` and the new one is `919f8360...`. The run schema moved to v2 and
old v1 records render `stationary_fraction` as `n/a`, never as zero. The density deviation remains
open.

## Overhaul Phase 1: Implicit PDE & Physical Units (2026-12-12)

1. Diffusion coefficients (`atp_diffusion` 125 um^2/s, `pcr_diffusion` 250 um^2/s, `stress_diffusion`
   25 um^2/s, new `lactate_diffusion` 50 um^2/s) converted from `bin^2/s` to physical `um^2/s` and
   integrated with an unconditionally stable Crank-Nicolson Thomas solver with zero-flux Neumann
   boundaries (`internal/bio/pde.go`). `atp_diffusion` (50-500 um^2/s) and `pcr_diffusion`
   (200-650 um^2/s) carry `literature_range` evidence class.
2. Concentration/flux bookkeeping units labeled `mM` / `mM/s`; PCr shuttle replaced with reversible
   local creatine kinase equilibrium around `pcr_setpoint` (2.0 mM) across every bin.
3. Golden fingerprints deliberately rebased for the Crank-Nicolson solver and CK kinetics: baseline
   seed-1 signature moved from `919f8360...` to `f6ad32f6...`. Behavioral gates (`velocity` 0.561
   um/s, `motile` 39.5%, `stationary` 60.4%, deletion perturbation 90.3%) remain green.

## Overhaul Phase 2: Mechanistic Biophysical Fidelity (2026-12-12)

1. Added thresholded spontaneous `STMN2` catastrophe (`stmn2 < 0.25`) + `Tracks.Repair` accumulation,
   lateral `lane_switch_rate` (0.40 1/s), active `CargoJammed` + `true_jam_fraction`, per-cargo
   `Cargo.SNPH` damage shedding (`snph_damage_shed` 0.35), non-forced NMJ boundary, steady-state
   `burn_in_s` (0 s default), and `O(N)` spatial-hash fission/fusion with `(distance, index)`
   tie-breaking (`0 B/op, 0 allocs/op`).
2. Behavioral gates remain green under `-tags probe`: `velocity` 0.568 um/s ([0.1, 0.9]), `motile`
   33.3% ([22%, 54%]), `stationary` 55.2% ([46%, 78%]), deletion perturbation 33.3% -> 82.3%
   ([56%, 96%]). `TestStationaryPoolCalibrationGate` passes (Baseline 4.537 mM, 8/10; ALS-like
   0.755 mM, 0/10; Release 14.877 mM, 10/10; STMN2 rescue with brake 0.718 mM, 0/10; Dual rescue
   17.823 mM, 10/10).
3. Golden fingerprints deliberately rebased for Phase 2 mechanics: baseline seed-1 signature moved
   from `f6ad32f6...` to `5db0e064...`. Run schema bumped to v4 (`v1–v3` backward compatible).
