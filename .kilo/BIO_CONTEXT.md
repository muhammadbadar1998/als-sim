# Biological Context: ALS Axonal Transport & Energy Starvation

This file is pinned to the system prompt through `kilo.jsonc` `instructions`. It prevents domain
drift. Every data structure, spatial grid, solver step, and dashboard view must serve a named
biological observable below. Do not add generic game mechanics that obscure these observables.

## Why This Model Exists

The simulator tests a mesoscale hypothesis about Amyotrophic Lateral Sclerosis (ALS): how
microtubule track integrity (through `STMN2`) and mitochondrial anchoring (through `SNPH`)
interact nonlinearly to govern distal neuromuscular junction (NMJ) ATP survival. The model is not
a whole-cell molecular simulation and does not claim clinical validity. It is a calibrated,
deterministic, spatially explicit transport model whose parameters can be swept and whose outputs
can be compared against the reference work listed below.

## Physical System: 1D Multi-Lane Motor Neuron Axon

The spatial domain is a one-dimensional axon with `N` parallel microtubule lanes, divided into
discrete bins of width `bin` micrometres.

- **Soma (`x = 0`, minus / `-` end):** the spinal cord cell body. It generates fresh, high-health
  mitochondria and microtubule repair cargo, and it recycles damaged mitochondria returning from
  the axon. Cargo that reaches `x = 0` in the retrograde direction is removed and replaced by a
  fresh soma-derived organelle.
- **Axon shaft (`x in [0, L]`, `L = 1,000-5,000 um`, `N` lanes):** the long rail corridor. Each
  lane is a polarized microtubule track; each bin carries a track integrity value and a broken
  flag. ATP is stored per bin and diffuses in one dimension.
- **Neuromuscular junction / NMJ (`x = L`, plus / `+` end):** the distal muscle synapse. It
  continuously consumes ATP to sustain synaptic firing. When distal ATP falls below a survival
  threshold, a dying-back process accumulates; sustained deficit reduces NMJ health and can
  trigger distal degeneration.

## Core Biological Actors

1. **Microtubules (directional tracks).** Polarized rails across all `N` lanes. They undergo
   stochastic fraying and collapse ("catastrophe") and active repair. A damaged bin slows, stalls,
   or derails passing cargo. Track integrity is a per-lane, per-bin scalar in `[0, 1]`; a broken
   bin is a persistent local defect until repaired.
2. **Stathmin-2 (`STMN2`, track resilience and regrowth).** A tubulin-binding protein required to
   stabilize and regrow damaged microtubule tracks. In about 97% of ALS cases, nuclear TDP-43
   mislocalization causes splicing errors that deplete `STMN2`, increasing track catastrophe and
   preventing repair. In the model, `STMN2` expression in `[0, 1]` scales repair and suppresses
   catastrophe.
3. **Mitochondria (mobile ATP batteries).** Organelles carrying an internal `Health` value in
   `[0, 1]` that decays over time. Healthy mitochondria generate high local and distal ATP.
   Aged or damaged mitochondria generate minimal ATP and create local metabolic stress until
   recycled at the soma. Each mitochondrion is a cargo entity in the SoA state.
4. **Kinesin (`KIF5A`) and dynein (molecular motors).** ATP-consuming motors that walk along
   intact tracks at roughly `0.3-1.0 um/s`. The model represents the fast regime at about
   `0.77 um/s`, the slower regime at about `0.36 um/s`, and stochastic pauses. Kinesin drives
   anterograde (`0 -> L`) delivery of fresh mitochondria and track-repair packets. Dynein drives
   retrograde (`L -> 0`) clearance of damaged mitochondria. Motors are modeled as per-cargo state
   (direction, speed regime, pause timer) rather than separate entities, to keep the SoA layout
   flat and the entity count bounded.
5. **Syntaphilin (`SNPH`, the mitochondrial parking brake).** An axon-specific anchor protein that
   immobilizes mitochondria onto microtubule tracks. Under healthy stress responses, damaged
   mitochondria shed `SNPH` so they can return to the soma via dynein. In ALS, `SNPH`-anchored
   mitochondria remain locked onto tracks, acting as physical roadblocks that obstruct lanes and
   nucleate traffic jams. In the model, `SNPH` anchoring and release rates are parameters; anchored
   cargo occupies a bin and blocks passing cargo.

## Core Scientific Hypothesis

Current ALS therapies usually target one pathway in isolation: restoring `STMN2` versus
inhibiting or knocking out `SNPH` to mobilize stalled mitochondria.

**Primary question:** How do `STMN2`-mediated track integrity and `SNPH`-mediated mitochondrial
anchoring interact nonlinearly to govern distal NMJ ATP survival?

Specifically: when `STMN2` loss has already fragmented a critical fraction of microtubule tracks,
does releasing the `SNPH` parking brake restore ATP at the NMJ, or do newly mobilized mitochondria
simply pile up at dead-end track breaks, worsening congestion unless `STMN2` is rescued above a
threshold first?

**Selected project goal (2026-12-07, Phase 13 gate):** combination beats single intervention.
The project tests whether restoring STMN2 track integrity and releasing the SNPH brake together
outperform either change alone for distal NMJ ATP survival. This is a model goal, not a clinical
claim.

**Goal amendment (2026-12-08, after confirmation v4):** the combination goal is unresolved. The
supported primary claim is the SNPH stationary-pool mechanism: mid-axon docking raises jam density
and, in the ALS-like state, reduces distal ATP by 9.7 ATP relative to docking off. Releasing the
brake is the dominant rescue; STMN2 rescue alone with the brake engaged does not rescue, and dual
rescue does not beat release alone by a detectable margin at the v4 MDE of 1.19 ATP. The primary
experiment remains the `STMN2 x SNPH` phase sweep; the primary readout remains distal NMJ ATP. The
original combination claim stays on record as unresolved, not deleted.

**Scope update (2026-12-09, after Phase 29):** the docking-off rescue is supported at STMN2 0.10,
0.35, and 0.80 (+10.15 to +10.31 ATP at 2000 um) and is not modified by track integrity at this
scope. The magnitude is length-dependent: +19.3 ATP at 1000 um, +10.3 at 2000 um, and +4.4 at
3000 um. At 3000 um the docking-off mean is 4.37 ATP but only 19 of 64 seeds survive, so the rescue
is incomplete in the ATP-only condition. H5 remains supported, with a length-dependent magnitude.
Density was not held constant: `mito_count` stayed at 800, so density was 1.0 at 1000 um, 0.50 at
2000 um, and 0.33 at 3000 um. The length effect is provisional until the constant-density rerun.
The 3000 um floor and the energy context belong to the validity program.

The dashboard's `STMN2 x SNPH` phase sweep is the primary experiment for this question. The
distal NMJ ATP field is the primary readout; track integrity, jam density, mean mitochondrial
health, and dying-back are supporting observables.

## External Scientific References (Calibration Only)

These repositories are references for parameter ranges and physical mechanisms. Do not import,
vendor, or execute them, and do not copy their code into this project. The engine remains 100%
pure Go with a flat Struct-of-Arrays layout.

- `github.com/RangamaniLabUCSD/Mitochondrial-Transport-in-Axons`: mitochondrial bead dimensions,
  velocity regimes, fission/fusion rates, and physical jamming mechanics.
- `github.com/lenafabr/mitofusion`: mitochondrial health decay rate (`kd`), demand-site stopping
  probability (`ps`), restart rate (`kw`), and distal maintenance dynamics.
- `github.com/Archie-G/cytosim_MT_breaking`: discrete segment-level microtubule breakage
  thresholds.

All numeric values below are calibration targets, not validated biology. Record any change and
its source in `.kilo/work/PROGRESS.md` or `.kilo/work/ISSUES.md`.

## Required Engine Architecture

- Pure Go, no CGo, no external runtime.
- Flat Struct-of-Arrays state: parallel `[]float32`, `[]uint8`, and `[]int32` slices. Zero
  per-entity heap pointers.
- Swap-and-pop lifecycles for cargo removal. Iteration order is deterministic.
- One deterministic seeded PRNG (`math/rand/v2` ChaCha8) owned by the runner. No package-level
  randomness and no map iteration inside `Step`.
- A clean `SimModule` runner interface so additional biology or physics modules can plug into the
  same harness later.
- Fixed simulation timestep. Wall-clock time only controls how many fixed ticks run; it never
  changes the outcome of a given tick sequence.
- Snapshots are deep struct copies plus RNG state bytes, not serialized pointer graphs.

## Spatial and Temporal Defaults

| Parameter | Default | Range | Notes |
|---|---|---|---|
| Axon length `L` | 2000 um | 1000-5000 um | Restart-only |
| Microtubule lanes `N` | 8 | 1-16 | Restart-only |
| Bin width | 5 um | fixed | `Bins = floor(L / 5)` |
| Timestep `dt` | 0.01 s | fixed | 100 ticks per simulated second |
| Initial mitochondria | 800 | 100-5000 | Restart-only |
| Kymograph sample rate | 5 Hz | fixed | One `Lanes x Bins` code row per sample |
| Telemetry sample rate | 10 Hz | fixed | One `Telemetry` row per sample |

## Parameter Calibration Table

| Key | Meaning | Starting value | Unit | Apply |
|---|---|---|---|---|
| `stmn2` | STMN2 expression | 0.35 | fraction | live |
| `snph_anchor` | SNPH anchoring propensity | 0.62 | fraction | live |
| `snph_release` | SNPH release rate | 0.15 | 1/s | live |
| `snph_dock_rate` | Mid-axon SNPH docking rate | 0.27 | 1/s | live |
| `snph_damage_shed` | Damaged-mito SNPH shedding | 0.35 | fraction | live |
| `lane_switch_rate` | Lateral lane-switch rate | 0.40 | 1/s | live |
| `kinesin_fast` | Kinesin fast run speed | 0.77 | um/s | live |
| `kinesin_slow` | Kinesin slow run speed | 0.36 | um/s | live |
| `dynein_fast` | Dynein fast run speed | 0.77 | um/s | live |
| `dynein_slow` | Dynein slow run speed | 0.36 | um/s | live |
| `motor_attach` | Motor attachment rate | 1.2 | 1/s | live |
| `motor_detach` | Motor detachment rate | 0.6 | 1/s | live |
| `motor_atp_cost` | Motor ATP cost | 0.02 | mM/s | live |
| `stress_production` | Stress production per ATP | 0.005 | a.u./mM | live |
| `stress_decay` | Stress clearance | 0.5 | 1/s | live |
| `stress_diffusion` | Stress diffusion | 25.0 | um^2/s | live |
| `stress_track_damage` | Stress track damage | 0.002 | 1/s per a.u. | live |
| `stress_mito_damage` | Stress mitochondrial damage | 0.002 | 1/s per a.u. | live |
| `fission_rate` | Fission rate | 0.02 | 1/s | live |
| `fusion_rate` | Fusion rate | 0.02 | 1/s | live |
| `fission_health` | Fission health threshold | 0.5 | fraction | live |
| `fusion_distance` | Fusion distance | 5 | um | live |
| `mito_size_max` | Maximum mitochondrial size | 2.0 | relative | live |
| `fusion_rescue` | Fusion rescue bonus | 0.1 | fraction | live |
| `health_decay` | Mitochondrial health decay `kd` | 0.002 | 1/s | live |
| `atp_production` | ATP per healthy mitochondrion | 6.0 | mM/s | live |
| `atp_decay` | ATP decay | 0.50 | 1/s | live |
| `atp_diffusion` | ATP diffusion coefficient | 125.0 | um^2/s | live |
| `nmj_demand` | NMJ ATP demand | 1.0 | mM/s | live |
| `nmj_survival_threshold` | NMJ ATP survival threshold | 1.5 | mM | live |
| `dying_back_rate` | Dying-back accumulation rate | 0.02 | 1/s | live |
| `spawn_rate` | Soma mitochondrial supply | 2.0 | 1/s | live |
| `recycle_threshold` | Health below which retrograde clearance is favored | 0.25 | fraction | live |
| `track_catastrophe` | Base catastrophe rate | 0.005 | 1/s | live |
| `track_repair` | Base repair rate | 0.010 | 1/s | live |
| `break_threshold` | Track break load threshold | 3 | cargo per bin | live |
| `activity_rate` | Distal activity rate | 2.0 | 1/s | live |
| `activity_decay` | Distal activity decay | 0.5 | 1/s | live |
| `activity_stop_prob` | Activity docking probability | 0.05 | fraction | live |
| `activity_anchor_bonus` | Activity SNPH hold | 0.30 | fraction | live |
| `demand_stop_prob` | Demand-site stopping probability | 0.30 | fraction | live |
| `demand_restart` | Demand-site restart rate | 0.05 | 1/s | live |
| `demand_zone_um` | Distal demand zone width | 15 | um | live |
| `pcr_shuttle` | Phosphocreatine shuttle rate | 0 | 1/s | live |
| `pcr_diffusion` | Phosphocreatine diffusion | 250 | um^2/s | live |
| `pcr_capacity` | Phosphocreatine pool capacity | 30 | mM | live |
| `pcr_setpoint` | Phosphocreatine ATP equilibrium setpoint | 2.0 | mM | live |
| `pcr_decay` | Phosphocreatine decay | 0.01 | 1/s | live |
| `glycolysis_rate` | Glycolysis rate | 0 | mM/s | live |
| `glucose_supply` | Glucose supply | 1 | fraction | live |
| `lactate_clearance` | Lactate clearance | 0.1 | 1/s | live |
| `lactate_diffusion` | Lactate diffusion | 50 | um^2/s | live |
| `axon_length` | Axon length `L` | 2000 | um | restart |
| `lanes` | Parallel microtubule lanes `N` | 8 | count | restart |
| `mito_count` | Initial mitochondrial population | 800 | count | restart |
| `burn_in_s` | Steady-state burn-in | 0 | s | restart |

Calibration note (2026-12-07): `atp_production` (2.0 to 6.0), `atp_diffusion` (0.80 to 5.0), and
`nmj_demand` (4.0 to 1.0) were retuned so the baseline sustains distal ATP above the 1.5 threshold
for at least 120 s while low STMN2 plus high SNPH anchoring collapses. These remain calibration
targets, not validated biology; the observed run is in `.kilo/work/PROGRESS.md`.

Calibration note (2026-12-07, Phase 12a): the explicit motor model adds `motor_attach` 1.2 1/s,
`motor_detach` 0.6 1/s, and `motor_atp_cost` 0.02 ATP/s. These are model targets. The ATP cost is an
aggregate per-cargo rate informed by kinesin hydrolysis, not a per-step count. The motor model
changes the observed values: the 10-seed means are healthy 2.146 ATP (6/10 survive), ALS-like 0.935
(2/10), release 1.699 (6/10), and dual rescue 3.273 (7/10). The observed run is in `VALIDATION.md`.

Calibration note (2026-12-07, Phase 12b): the combined calcium and ROS stress field adds
`stress_production` 0.005 a.u./ATP, `stress_decay` 0.5 1/s, `stress_diffusion` 1.0 bin^2/s,
`stress_track_damage` 0.002 1/s per a.u., and `stress_mito_damage` 0.002 1/s per a.u. These are
model proxies, not measured biochemical values. The default field is broad and nearly uniform at
about 0.067 mean stress. The 10-seed means are healthy 1.468 (5/10), ALS-like 0.809 (0/10), release
1.375 (5/10), and dual rescue 3.343 (8/10). The observed run is in `VALIDATION.md`.

Calibration note (2026-12-07, Phase 12c): the fission and fusion model adds `fission_rate` 0.02 1/s,
`fusion_rate` 0.02 1/s, `fission_health` 0.5, `fusion_distance` 5 um, `mito_size_max` 2.0, and
`fusion_rescue` 0.1. These are model targets. Fusion dominates the defaults: a 120 s run records
about 430 to 485 fusion events and 35 to 52 fission events, and mean size rises to about 1.4 to 1.5.
The 10-seed means are healthy 1.770 (6/10), ALS-like 1.060 (2/10), release 1.409 (5/10), and dual
rescue 2.846 (7/10). The paired release effect is +0.3485 ATP with an interval crossing zero. The
observed run is in `VALIDATION.md`.

Calibration audit (2026-12-08): every parameter now carries a source note in the Validation tab.
Parameters with clean published anchors were moved up an evidence class and their notes cite the
value: `stmn2` (Klim 2019 / Melamed 2019, 50-85% depletion), `snph_anchor` (Kang 2008, stationary
pool about 62%), the motor speeds (Ebbing 2008 / EMBO J 2022 / Kang 2008), `atp_diffusion` and
`pcr_diffusion` (Vendelin 2008 / de Graaf 2000), and `fission_rate`/`fusion_rate` (Twig 2008 /
Safiulina and Kaasik 2013 / Yu 2016). `snph_anchor` default moved from 0.60 to 0.62 to match the
measured stationary fraction; all other defaults were already inside the published ranges or are
recorded as unmeasurable in their model units (`a.u.` stress, ATP bookkeeping, `bin^2/s`,
`cargo per bin`).

Calibration note (2026-12-08, Phase 22 gate): the four-scenario 10-seed rerun that exercises the
`snph_anchor` change, the load-threshold breakage, and the motor velocity de-compounding fix is
complete. All four scenarios sustain (Healthy 13.48, ALS-like 10.91, Release 13.09, Dual rescue
15.41); the corrected-model baseline is in VALIDATION.md. Confirmation v4 later re-ran the
scenarios on the docked model with 310 seeds (Healthy 4.909, ALS-like 0.884, Release 15.551,
STMN2 rescue with brake 0.883, Dual rescue 15.861).

Calibration note (2026-12-08, Phase 25): the mid-axon SNPH docking mechanism adds
`snph_dock_rate` 0.27 1/s as a `model_proxy`. The rate is not measured; the target is the
population fraction. The two-state equilibrium `d/(d+r)` with default `snph_anchor` 0.62 and
`snph_release` 0.15 gives about 62% stationary. The 10-seed probe records 0.616 stationary and
0.383 motile, and lowering `snph_anchor` to 0.05 raises the motile fraction to 0.903 (published
snph-deletion band 76 +/- 20%). The five-scenario gate is in `CALIBRATION.md`.

## Parameter Evidence Classes

Every parameter in the calibration table carries one evidence class. The class is data, not a
claim of validation:

| Class | Meaning | Parameters |
|---|---|---|
| `literature_range` | A published value or range with a recorded source. | `stmn2` (about 50-85% depletion range, Klim 2019 / Melamed 2019), `snph_anchor` (about 0.5-0.8 stationary fraction, Kang 2008), `kinesin_fast`, `kinesin_slow`, `dynein_fast`, `dynein_slow` (motile pool 0.1-2.0 um/s, Ebbing 2008 / EMBO J 2022 / Kang 2008), `atp_diffusion` (50-500 um^2/s, Vendelin 2008 / de Graaf 2000), `pcr_diffusion` (200-650 um^2/s, de Graaf 2000) |
| `reference_informed` | Informed by a named reference mechanism, but the numeric value is not measured. | `track_catastrophe`, `track_repair`, `motor_atp_cost`, `fission_rate`, `fusion_rate`, `fusion_rescue`, `health_decay` |
| `model_proxy` | An authored proxy for a process that is not measured in these units. | `snph_release`, `snph_dock_rate`, `snph_damage_shed`, `lane_switch_rate`, `recycle_threshold`, `demand_stop_prob`, `demand_restart`, `demand_zone_um`, `pcr_shuttle`, `pcr_capacity`, `pcr_setpoint`, `pcr_decay`, `glycolysis_rate`, `glucose_supply`, `lactate_clearance`, `lactate_diffusion`, `break_threshold`, `activity_rate`, `activity_decay`, `activity_stop_prob`, `activity_anchor_bonus`, `motor_attach`, `motor_detach`, all `stress_*`, `fission_health`, `fusion_distance`, `mito_size_max`, `dying_back_rate`, `spawn_rate` |
| `output_unit` | Part of the model's ATP bookkeeping and survival definition. | `atp_production`, `atp_decay`, `nmj_demand`, `nmj_survival_threshold` |
| `configuration_range` | A setup range for geometry or population size, not a biological measurement. | `axon_length`, `lanes`, `mito_count`, `burn_in_s` |

The dashboard Validation tab shows the class for every parameter. A parameter may move to a
stronger class only when a specific published value and unit are recorded in the source note.
Until then, sensitivity analysis must treat `model_proxy` and `output_unit` parameters as
uncertain.

Starting functional forms:

- Catastrophe and spontaneous STMN2 collapse: `kCat = track_catastrophe * (1 + 2 * (1 - stmn2))`;
  when `stmn2 < 0.25`, spontaneous catastrophe `kSpont = 0.25 * track_catastrophe * ((0.25 - stmn2)/0.25)^2`
  also breaks tracks independently of cargo load.
- Track breakage: load-gated + spontaneous. A lane-bin breaks at rate `kSpont` plus
  `kCat * (load / break_threshold)^2` when `load >= break_threshold` (default 3). Broken bins
  hard-stop passing cargo until repaired via `Tracks.Repair` (`kRep = track_repair * stmn2`,
  assisted 1.5x when proximal adjacent cargo is present).
- Lateral lane switching & true jams: when motile cargo encounters a broken bin or occupied target
  bin, it attempts a lateral lane switch (`lane_switch_rate`) to an adjacent intact, unoccupied
  lane; if blocked on all adjacent lanes or failing the switch roll, it enters `CargoJammed`
  (tracked via `true_jam_fraction`, distinct from `jam_density` and `stationary_fraction`).
- Mitochondrial ATP output: `atp_production * health * size`.
- Per-cargo SNPH & damage shedding: `Cargo.SNPH[i]` relaxes toward `snph_anchor` when healthy and
  sheds toward `snph_anchor * (1 - snph_damage_shed * (1 - snph_anchor))` when
  `health < recycle_threshold`. Both mid-axon docking (`snph_dock_rate * Cargo.SNPH * dt`) and
  release (`snph_release * (1 - 0.5 * Cargo.SNPH) * dt`) use per-cargo SNPH.
- NMJ boundary (`x >= L`): damaged cargo (`health < recycle_threshold`) turns retrograde on dynein;
  healthy cargo anchors with probability `Cargo.SNPH` or enters `CargoDemand` otherwise.
- Steady-state burn-in: when `burn_in_s > 0`, `Init` pre-advances the system for `burn_in_s`
  seconds before resetting `Time = 0`, `Step = 0`, and cumulative counters.
- Fission and fusion (`O(N)` spatial hash): ATP output scales with size. Uses a flat per-lane-bin
  linked list (`cellHead`/`cargoNext`) with deterministic `(distance, index)` partner tie-breaking.
- Motor attachment: detached cargo rejoins at `motor_attach`; attached moving cargo pays
  `motor_atp_cost * dt` from its local ATP bin. A broken track detaches it at `motor_detach`.
- Demand-site halting: anterograde cargo that reaches the distal `demand_zone_um` stops with
  probability `demand_stop_prob * dt` and restarts at `demand_restart`.
- Phosphocreatine shuttle (reversible local CK equilibrium): when `pcr_shuttle > 0`, each bin
  exchanges `ATP` and `PCr` reversibly around `pcr_setpoint` (default `2.0 mM`) at rate
  `pcr_shuttle * dt * (atp - pcr_setpoint)`, bounded by `[0, pcr_capacity]` and available pool.
  ATP, PCr, Stress, and Lactate integrate diffusion + linear decay via an unconditionally stable
  implicit Crank-Nicolson Thomas tridiagonal solver with zero-flux Neumann boundary conditions.
- Glycolysis: when `glycolysis_rate > 0`, each bin produces
  `glycolysis_rate * glucose_supply * deficit * dt / (1 + lactate)`, where deficit is the gap to
  the ATP target. Production adds half as much lactate, which diffuses at `lactate_diffusion` and
  clears at `lactate_clearance`.
- Stress source: `stress_production * ATP produced` per bin plus `stress_production * NMJ demand` at
  the distal bin. Stress clears at `stress_decay`, diffuses at `stress_diffusion`, and subtracts
  `stress_track_damage * stress` from track integrity and `stress_mito_damage * stress` from
  mitochondrial health.
- Fission and fusion population cap: capped at twice the initial count.
- Dynein clearance preference: damaged cargo below `recycle_threshold` is routed retrograde when
  released.

## Required Dashboard Contract

The localhost dashboard at `http://localhost:8080` is the primary interface. It is embedded in the
Go binary with `//go:embed`, uses no build step, and has seven tabs:

1. **Live Simulation and Kymograph.** Multi-lane axon viewport, real-time kymograph (`x` by time;
   diagonal streaks for motile mitochondria, vertical lines for anchored or jammed ones), live
   charts for distal NMJ ATP, mean track integrity, jam density, and stationary fraction, plus
   playback, pause, step, speed, reset, and a scrubber over recorded frames.
2. **Config and Sweep.** Every parameter in the table above, JSON preset import and export, and the
   batch `STMN2 x SNPH` 2D sweep with live progress, an interactive phase-diagram heatmap, and CSV
   export.
3. **Validation.** Calibration evidence classes, reproducibility, the phase boundary with bootstrap
   intervals, paired effects, and the Markdown report download.
4. **Explore.** Mechanism ablation, one-at-a-time and global and Sobol sensitivity, the PCr grid,
   the delivery horizon, the glycolysis 2x2, and the held-out confirmation run.
5. **Runs.** Saved sweeps, comparisons, ablations, grids, horizons, glycolysis, and confirmation
   records, with replay, two-run comparison, delete, and raw CSV.
6. **About.** Plain-language and technical descriptions of the model and its current claims.
7. **Engineering Progress.** A read-only view backed by `/api/work` that reads and renders the six
   `.kilo/work/*.md` trackers from disk.

Every new parameter, solver behavior, observable, or sweep capability must appear in this
dashboard in the same milestone. CLI-only features violate the Dashboard-First Feature Parity rule
in `.kilo/WORKFLOW.md`.

## Anti-Drift Invariants

- Every engine field maps to a named biological actor or observable.
- Every dashboard chart reads real engine telemetry or work-doc files; no fabricated data.
- No generic game mechanics, score systems, or decorative simulations.
- Units are explicit: micrometres, seconds, ATP units, and fractions in `[0, 1]`.
- Do not claim biological validation. The model is a hypothesis-testing instrument, and the
  parameters are calibration targets.
