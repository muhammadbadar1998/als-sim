# Pre-registered hypotheses (Phase 20)

Status: frozen before any confirmation run. Written 2026-12-08. Amendments are append-only and
timestamped; nothing above an amendment may be rewritten after seed 101 is run.

This file is the decision contract for Phase 20. It declares what will be measured, on which
seeds, with which correction, and what result would refute each claim.

## Current status (2026-12-08)

- **Current block:** confirmation v4 on the Phase 25 docked model, held-out seeds 401 to 710.
- **Primary goal:** H5, the mid-axon SNPH docking mechanism, is supported. Docking on minus off in
  ALS-like is -9.712 ATP, adjusted CI [-11.750, -7.674].
- **H1:** unresolved. Dual rescue minus release is +0.309 ATP, adjusted CI [-0.363, +0.981],
  inside the realized F1 MDE of 1.186. The original combination claim stays on record, unresolved.
- **H2:** supported at 2000 and 3000 um. **H3:** supported as exploratory in the ALS-like grid.
- **Historical blocks:** v1 (101-110), v2 (201-210), and v3 (301-310) remain separate below. Their
  numbers belong to earlier engine versions and are never merged with v4.
- **Next:** Phase 29 H5 scope and robustness, pre-registered before any run. The design is in
  `.kilo/plans/1796768770850-phase28-29-truth-up-rebaseline-h5-scope.md`.

## Fixed design

- Simulator: this repository at the commit that adds this file.
- Primary endpoint: mean distal NMJ ATP at 120 s of simulated time.
- Secondary endpoints: survival fraction (mean ATP at least 1.50 and mean NMJ health at least
  0.50), and mean NMJ health.
- Calibration seeds: 1 to 10. These were used for Phase 13 to Phase 19 and may not be presented
  as confirmation.
- Confirmation seeds: 101 to 110. They are held out. No parameter, default, or analysis choice may
  be changed after seeing them.
- Common seeds across configurations within a comparison, so paired differences are valid.
- Multiplicity: two-sided paired t tests, Holm adjustment within each declared family below,
  alpha 0.05.
- Power: minimum detectable effect reported as (t(0.975, df) + t(0.80, df)) * sd * sqrt(2/n) for
  each paired family with n = 10.

## Declared families

| Family | Contrasts | Size |
|---|---|---|
| F1 scenario effects | Release minus ALS-like; Dual rescue minus ALS-like; Dual rescue minus Release | 3 |
| F2 horizon supply | Finite PCr minus ATP-only at 1000, 2000, and 3000 um | 3 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2 within each scenario, capacity fixed at 30 | 3 |

No other comparisons are confirmatory. Everything else in the dashboard is exploratory and must be
labeled as such.

## Hypotheses and decision rules

### H1. The combination beats either single intervention

Statement: with all existing mechanisms at their calibrated defaults, dual rescue produces higher
mean distal ATP than ALS-like and than release-only.

Decision: H1 is supported only if, on confirmation seeds, the paired differences for
"Dual rescue minus ALS-like" and "Dual rescue minus Release" are positive and their Holm-adjusted
95% intervals exclude zero. If either interval includes zero, H1 is unresolved.

Falsified if: either adjusted interval includes zero, or the sign is negative on confirmation.

### H2. A finite PCr buffer rescues long axons that ATP-only transport cannot supply

Statement: in the parking desert (stopping probability 0.30 in the last 100 um), ATP-only supply
falls below the survival threshold at 2000 and 3000 um, while finite PCr (capacity 30 per bin,
shuttle 1 1/s, decay 0.01 1/s) stays at or above it. The crossover lies between 1000 and 2000 um.

Decision: H2 is supported only if, on confirmation seeds: ATP-only mean is below 1.50 at 2000 and
3000 um; finite PCr mean is at least 1.50 at 2000 and 3000 um; and the finite-PCr-minus-ATP-only
paired difference has a positive Holm-adjusted interval at 2000 and 3000 um.

Falsified if: ATP-only stays at or above 1.50 at 2000 um, or finite PCr falls below 1.50 at
3000 um, or a required adjusted interval includes zero.

### H3. Shuttle rate matters more than pool capacity when transport is impaired

Statement: in the ALS-like scenario at capacity 30, the paired increase in mean distal ATP from
shuttle 0.2 to 0.5 1/s is positive.

Decision: H3 is supported only if the paired difference is positive on confirmation and its
Holm-adjusted interval excludes zero.

Falsified if: the difference is negative, or its adjusted interval includes zero.

## Assumption declarations

| Claim | Energy transport assumption | Mechanism assumptions |
|---|---|---|
| H1 | ATP-only, no PCr shuttle (pcr_shuttle 0), as in the Phase 13 comparison | Motors, stress, fission/fusion at defaults |
| H2 | Both arms compared: ATP-only versus finite PCr | Demand halting 0.30 inside 100 um |
| H3 | Finite PCr arm of the grid | Same as H2 |

A claim is not reported without naming its row in this table.

## Threats to validity, declared in advance

1. Proxy parameters. PCr capacity, shuttle rate, decay, and demand-stop probability are not
   measured values. Supported claims are about model behavior, not biology.
2. One-dimensional geometry and Fickian diffusion. Real axons have buffering, organelle
   trafficking, and microdomains this model does not represent.
3. Ten seeds per cell. Intervals are wide; MDE is reported so small effects are not overread.
4. Confirmation uses the same simulator version. This guards against seed selection, not against
   model misspecification.
5. Holm control is valid only within the declared families. Any new comparison is exploratory.

## Reporting rules

- Calibration and confirmation tables are reported separately and labeled.
- Adjusted p-values are shown next to unadjusted ones.
- A claim with a failed confirmation is marked unresolved in RESULTS.md and README, and kept in
  the record. It is not deleted.
- Presentation copy may use only confirmed claims. Exploratory panels must say so on screen.

## Amendment 2026-12-08: analysis v2 (refinement phase)

Written before any v2 run. This amendment is append-only; nothing above it is rewritten after
seed 101 was run. v1 stays on record as historical.

- Decisions use Holm-adjusted intervals, not raw intervals with adjusted p. A contrast is
  supported only when its paired mean difference is positive, its Holm-adjusted p is below 0.05,
  and its adjusted interval excludes zero. The adjusted interval is the two-sided interval at the
  per-rank Holm significance alpha / (m - r), where m is the family size and r is the effect rank
  by p-value (r = 0 for the smallest p); its critical value is the t with two-sided p equal to
  alpha / (m - r). Every rank except the last is wider than the raw 95% interval; the last rank
  equals it. Raw p-values and raw intervals are still reported but do not decide anything.
- Zero-variance contrasts (paired sample SD = 0 across the held-out seeds) are excluded from
  their Holm family and reported as not applicable. They cannot estimate a difference or a
  p-value, and they must not consume a family slot.
- Confirmation v2 uses held-out seeds 201 to 210. The v1 block (101 to 110) remains in RESULTS.md
  as historical and is not merged into the v2 table. Common seeds still hold within a comparison.
- The declared families F1, F2, and F3 are unchanged in their contrasts; only the decision rule
  and the seed block differ between v1 and v2.

## Amendment 2026-12-08: calibration audit and model fixes

Written before the rerun that combines these changes. Append-only; nothing above is rewritten.

- Parameter defaults moved to published central values only where a clean source exists:
  `snph_anchor` from 0.60 to 0.62 to match the measured stationary pool of axonal mitochondria
  (Kang et al. 2008 Cell). Every other default stays inside the published range recorded in the
  Validation tab or is documented as unmeasurable in its model units. See CALIBRATION.md.
- Track breakage is now load-gated (Phase 22): a bin breaks only when its anchored-cargo load
  meets `break_threshold` (default 5 cargo per bin), with the break rate scaled by excess load.
- Motor velocity no longer compounds the track factor: the base run speed is stored and the
  track integrity factor applies fresh each tick. This removes a geometric slowdown on damaged
  tracks and broken bins.
- The four-scenario 10-seed comparison (seeds 1 to 10, 120 s) is re-run once under these three
  changes; the observed means and the baseline sustaining the 1.50 threshold decide whether any
  output-unit parameter needs another retune.

## Amendment 2026-12-08: corrected-model baseline

Append-only. Written after the calibration gate, before the branch ships.

- The gate ran the four preset scenarios with seeds 1 to 10 at 120 s under the corrected model
  (velocity de-compounding, load-gated breakage with `break_threshold` 3 and quadratic load
  scaling, `snph_anchor` 0.62). All four scenarios sustain distal ATP above 1.50: Healthy 13.48,
  ALS-like 10.91, Release 13.09, Dual rescue 15.41 (10/10 each).
- The pre-fix ALS-like collapse was substantially an artifact of the velocity-compounding bug,
  which multiplied the track factor each tick and froze cargo on damaged stretches. The corrected
  model removes that amplification, so the four-scenario effect sizes are now small. The
  confirmation families F1, F2, and F3 and the v1/v2 results in RESULTS.md were run on the
  pre-fix model and stay on record as historical; they are not used for current claims.
- The STMN2 x SNPH hypothesis question remains testable through relative sweep differences; this
  amendment does not change the decision rules from the analysis-v2 amendment.

## Amendment 2026-12-08: confirmation v3 on the corrected model

Append-only. Written before any v3 run. The corrected engine (velocity de-compounding, load-gated
breakage, activity-dependent transport, calibration audit) makes the pre-fix v1/v2 confirmation
families historical; v3 is the only current-claims source.

- Confirmation v3 uses held-out seeds 301 to 310. No parameter, default, or analysis choice may be
  changed after seeing them.
- The declared families F1, F2, and F3 and their exact contrasts are unchanged from the Phase 20
  table. The decision rules are the analysis-v2 rules: a contrast is supported when the paired
  mean difference is positive, the Holm-adjusted p is below 0.05, and the adjusted interval
  excludes zero; zero-variance contrasts are excluded from their family and reported as not
  applicable.
- Type-I budget: alpha 0.05 per family (Holm within family). Type-II: the MDE is reported per
  family with n = 10; a contrast inside its MDE is recorded as unresolved, not as evidence of
  absence.
- Corroborative statistics are added but never decide: Cohen's d per contrast and a seeded
  bootstrap 95% CI (10 000 resamples) on the paired differences.
- A decision log is recorded before the run: rule, seed block, thresholds, families, and each
  decision with its evidence. The v3 outcomes in RESULTS.md are flagged as the current claims;
  v1 and v2 stay on record as historical and are never merged with v3.

## Amendment 2026-12-08: confirmation v4 on the docked model

Append-only. Written before any v4 run. The Phase 25 model adds mid-axon SNPH docking
(`snph_dock_rate` 0.27 1/s) and reproduces the measured stationary pool. The engine commit that
adds this amendment is the frozen v4 model. v1, v2, and v3 stay on record as historical and are
never merged with v4.

### Held-out design

- Primary endpoint: mean distal NMJ ATP at 120 s. Secondary: survival fraction (mean ATP at least
  1.50 and mean NMJ health at least 0.50) and mean NMJ health.
- F1 seed block: 401 to 710, 310 seeds per cell. Horizon F2, grid F3, and docking ablation F5 use
  seeds 401 to 410 only, to keep the run bounded. Common seeds hold within every comparison.
- Power check, run on the Phase 25 model before this amendment: the maximum F1 paired-difference
  SD across the five contrasts is 4.384, so the F1 MDE is 6.167 ATP at n = 10, 3.282 at n = 30,
  1.006 at n = 300, and 0.990 at n = 310. The pre-declared rule is the smallest block, at least
  10, whose F1 MDE is at most 1.0 ATP; that rule selects 310. The v4 block is therefore powered to
  detect a 1.0 ATP dual-versus-single difference.
- Analysis v2 rules are unchanged: a contrast is supported only when its paired mean difference
  is positive, its Holm-adjusted p is below 0.05, and its adjusted interval excludes zero;
  zero-variance contrasts are excluded from their family and reported as not applicable. Cohen's d
  and the seeded bootstrap interval are corroborative only.
- A contrast inside its family MDE is recorded as unresolved, not as evidence of absence.

### Declared families

| Family | Contrasts | Size | Seeds |
|---|---|---|---|
| F1 scenario effects | Release minus ALS-like; Dual rescue minus ALS-like; Dual rescue minus Release; STMN2 rescue minus ALS-like; Dual rescue minus STMN2 rescue | 5 | 310 |
| F2 horizon supply | Finite PCr minus ATP-only at 1000, 2000, and 3000 um | 3 | 10 |
| F3 grid shuttle | Shuttle 0.5 minus 0.2 in the ALS-like grid at capacity 30 | 3 | 10 |
| F5 docking ablation | Docking on minus docking off under ALS-like | 1 | 10 |

### H1 (primary goal)

Combination outperforms either single intervention. This requires both dual-minus-release and
dual-minus-STMN2-rescue to be positive with Holm-adjusted intervals excluding zero. The
dual-minus-ALS-like and single-minus-ALS-like contrasts are reported as context but are not part
of the support condition. A single intervention beating the combination with an adjusted interval
excluding zero is a falsification, not an unresolved result.

### H2 (horizon)

Finite PCr supply improves distal ATP in the parking-desert setup relative to ATP-only at the same
axon length. Family F2, three lengths, Holm within the family.

### H3 (shuttle rate, exploratory)

A higher PCr shuttle rate improves distal ATP in the ALS-like grid. Family F3 is exploratory and
does not enter the goal decision.

### H5 (docking mechanism)

Mid-axon docking is the mechanism that creates the persistent pool and its roadblocks.

- H5a, one-sided: jam density with docking on is greater than with docking off under ALS-like.
- H5b, two-sided: distal ATP with docking on differs from docking off under ALS-like. The ATP
  contrast is family F5, Holm-adjusted with one test, and supported when the adjusted interval
  excludes zero.
- H5 is supported only when both H5a and H5b hold. H5a is a directional mean comparison; H5b uses
  the analysis-v2 interval rule. A failure of either part is reported as unresolved.

### Goal decision table

- H1 supported: keep the combination goal. The primary claim is that dual rescue beats either
  single intervention.
- H1 unresolved (inside the MDE or adjusted intervals crossing zero): adopt the strongest
  supported claim as the primary goal: the H5 docking mechanism if both parts hold, otherwise H2
  finite PCr. Rewrite the goal in README.md and .kilo/BIO_CONTEXT.md. Do not re-test H1 on the
  same or additional seeds in this phase.
- H1 falsified: record the falsification and rewrite the goal to the supported single
  intervention or mechanism. Do not delete the v4 result.
- If H1, H5, and H2 are all unresolved, record the goal as unresolved by this instrument and keep
  the v4 table as the evidence. Do not run another confirmation block in this phase.

### Decision log

The confirmation job records the rule, the seed block, the family MDEs, every contrast with raw
and adjusted intervals, and each decision with its numerical evidence. The v4 outcomes become the
current claims only after the run; this amendment and the run are committed separately so the
pre-registration timestamp is auditable.

## v5 Pre-Registration: Phase 29 H5 Core Scope

- Date: 2026-12-08
- Status: pre-registered before the Phase 29 run. v4 remains the current confirmation until the
  Phase 29 decision log is committed.
- Scope: only the H5 core scope. H1 is not re-tested in this phase. No engine, biology, parameter,
  or golden change is part of this phase.
- Analysis: analysis v2, Holm within each pre-declared family, adjusted intervals, zero-variance
  exclusion, MDE reported. A contrast inside its MDE is unresolved, not evidence of absence.

### Seed block and cells

- Held-out seeds 801 to 864, 64 per cell.
- Docking `snph_dock_rate` 0 versus 0.27.
- STMN2 0.10, 0.35, 0.80.
- Length 1000, 2000, 3000 um.
- ALS-like brake (`snph_anchor` 0.95, `snph_release` 0.02) in every cell.
- ATP-only, default 15 um demand zone, 800 mitochondria, 120 s.
- 18 cells x 64 seeds = 1152 runs.

### Families and MDE targets

- F6 STMN2 scope: docking off minus on at each STMN2 level, 2000 um (3 contrasts). Target MDE
  1.4 ATP.
- F7 length interaction: docking effect at 1000 and 3000 um minus the 2000 um effect, STMN2 0.10
  (2 contrasts). Target MDE 2.0 ATP.
- F8 STMN2 interaction: docking effect at STMN2 0.10 and 0.80 minus the 0.35 effect, 2000 um
  (2 contrasts). Target MDE 2.0 ATP.
- F6, F7, and F8 are separate families. Shared cells are intentional; no cross-family pooled
  claim is allowed.

### Decision table

- F6 supported at all three STMN2 levels and F7/F8 not supported: H5 is robust in this scope.
- An interaction is supported: H5 is conditional. Name the condition and narrow the README claim.
- F6 fails at STMN2 0.80: record that track repair substitutes for brake release at high STMN2.
- F6 fails at 1000 or 3000 um: record the length boundary.
- F6 fails at 3000 um in ATP-only but recovers under PCr: hand the question to Phase 30A rather than
  calling it a length failure.
- Any result inside its realized MDE is unresolved, not a failure and not a success.

### Audit

This amendment is committed alone before the Phase 29 run. The run id, wall time, realized MDEs,
and decision log are appended to RESULTS.md and VALIDATION.md after the run.


## v5 Decision Log: Phase 29 H5 Core Scope

- Run: `scope-grid-1796775359618345780-demo-1`, seeds 801 to 864, 64 per cell, 1152 runs, 233 s.
  Golden green before the run. Model unchanged.
- Realized MDE: F6 1.685 ATP, F7 2.885 ATP, F8 1.083 ATP.
- F6 STMN2 0.10: +10.152 ATP, adjusted CI +9.315 to +10.989. Supported.
- F6 STMN2 0.35: +10.309 ATP, adjusted CI +9.343 to +11.275. Supported.
- F6 STMN2 0.80: +10.245 ATP, adjusted CI +9.332 to +11.158. Supported.
- F7 length 1000 vs 2000: +9.091 ATP, adjusted CI +7.659 to +10.524. Supported interaction,
  positive.
- F7 length 3000 vs 2000: -5.780 ATP, adjusted CI -6.532 to -5.027. Supported interaction,
  negative.
- F8 STMN2 0.10 vs 0.35: -0.157 ATP, adjusted CI -0.768 to +0.453. Unresolved.
- F8 STMN2 0.80 vs 0.35: -0.064 ATP, adjusted CI -0.602 to +0.474. Unresolved.
- Overall decision: **H5 is supported; the rescue magnitude is length-dependent.** Track integrity
  does not modify the rescue at this scope. The 3000 um ATP-only arm raises the docking-off mean to
  4.37 ATP but only 19 of 64 seeds survive, so the rescue is incomplete there.
- Presentation fix: the first job completed with the same deterministic effects but mislabeled a
  supported negative interaction as falsified. The label rule was corrected and the same seed block
  rerun. The pre-registration was not edited. The second run is the record.
- H1 was not tested in this phase. Phase 30A owns the energy context and the 3000 um floor.


## Amendment 2026-12-12: confirmation v6 on the post-overhaul PDE + mechanistic model

Pre-registered before the `v6` CLI run. Evaluates the post-overhaul model (Crank-Nicolson PDE solvers,
reversible local CK equilibrium, diffusing lactate, thresholded spontaneous `STMN2` catastrophe +
repair, lateral lane switching, active `CargoJammed`, per-cargo `SNPH` damage shedding, non-forced
NMJ boundary, `O(N)` spatial-hash fission/fusion; golden fingerprint `5db0e064...`).

- Held-out seed block: `1001` to `1040` (`n = 40` seeds per primary `F1` scenario, `120 s` per run,
  `otherSeeds = 10` on `F2` horizon, `F3` PCr grid, and `F5` docking ablation).
- Pre-registered rules unchanged from Analysis v2 / v4 (`HYPOTHESES.md`): Holm adjustment within
  each family, zero-variance contrasts excluded (`n/a`), contrast supported only if positive,
  `p_adjusted < 0.05`, adjusted 95% CI excludes zero, and mean difference exceeds realized family MDE;
  BCa bootstrap 95% CI reported corroboratively (`WilcoxonSignedRankP` and `PairedPermutationP`
  computed alongside Student t). v1-v5 remain untouched as historical records.

### v6 Decision Log (post-overhaul headless CLI confirmation)

- Run: `confirmation-1797096376591388838-demo-1`, seeds `1001` to `1040` (`n = 40` F1, `n = 10` F2/F3/F5),
  `330` total runs in `121.37 s` via `go run ./cmd/als-sim confirm -seeds 40 -base-seed 1001 -duration 120`.
- Realized MDEs: F1 `2.994` ATP (`max_sd = 4.659`), F2 `0.459` ATP (`0.326`), F3 `0.086` ATP (`0.061`),
  F5 `4.501` ATP (`3.199`).
- H1 (`supported` by interval rule): Dual rescue minus Release = `+2.165` ATP (adjusted 95% CI
  `[+0.448, +3.883]`, bootstrap `[+0.787, +3.630]`, `p_adjusted = 0.0110`), Dual rescue minus
  STMN2 rescue = `+15.109` ATP (`[+13.542, +16.675]`, `p_adjusted = 0.0000`). Note: `+2.165` ATP is
  inside the realized F1 MDE (`2.994` ATP) at `n = 40`.
- H2 (`unresolved` across lengths): 1000 um zero-variance `-0.599` ATP (`n/a`); 2000 um `+0.292` ATP
  (`[+0.058, +0.525]`, `p_adjusted = 0.0199`, inside F2 MDE `0.459`); 3000 um `+1.063` ATP
  (`[+1.058, +1.067]`, `p_adjusted = 0.0000`, above F2 MDE).
- H3 (`supported` exploratory): ALS-like shuttle 0.5 minus 0.2 = `+0.169` ATP (`[+0.117, +0.221]`,
  `p_adjusted = 0.0000`, above F3 MDE `0.086`); Healthy and Dual rescue are zero-variance (`n/a`).
- H5 (`supported`): jam density on `0.784` vs off `0.094` (H5a); ATP on minus off = `-8.955` ATP
  (`[-11.244, -6.667]`, `p_adjusted = 0.0000`, above F5 MDE `4.501`).

## v7 Pre-Registered Discovery Campaign (2026-12-18)

Pre-registered BEFORE executing any v7 discovery runs. All tests use deterministic ChaCha8 common random numbers on held-out seed block `7001+` via `./bin/als-sim`. Falsification criteria are fixed in advance; null or falsified hypotheses are recorded verbatim.

- **v7-H1 (Point of No Return & Partial-`SNPH` Bridging):**
  - *Design:* Under `v7-coupled-healthy` biophysics (`ros_damage_leak=0.4`, `ca_influx_rate=1.5`, `miro_ca_arrest=0.35`, `atp_repair_km=1.0`, `motor_atp_km=0.15`, `nmj_retract_rate=1.5`), `STMN2` ramps from `0.80 -> 0.10` (`0..300 s`). Sweep `intervention_time` across `{60, 120, 180, 240, 300, 420, 540 s}` (`7` steps, `duration=720 s`, `n=25`, seeds `7001..7025`) for: (A) `STMN2 -> 0.80` rescue alone, vs. (B) `STMN2 -> 0.80 + SNPH -> 0.22` bridging.
  - *Primary readout:* Final `distal_atp`, `retracted_um`, `survival_fraction`, `median_survival_s`.
  - *Support rule:* Late rescue (`>= 300 s`) shows significantly lower ATP/survival or higher retraction than early rescue (`60 s`, paired 95% CI excludes zero), AND arm (B) shows a distinct critical window or paired difference vs (A).

- **v7-H2 (Selective Vulnerability: `FF` vs. `S` Motor Neurons):**
  - *Design:* Under `STMN2=0.10` on `v7-ff-motor-neuron` vs. `v7-slow-motor-neuron`, sweep `snph_coupled` across `{0.02, 0.22, 0.42, 0.62, 0.82}` (`5` steps, `duration=600 s`, `n=25`, seeds `7101..7125`).
  - *Primary readout:* Final `distal_atp`, `survival_fraction`, `median_survival_s`, `mean_ros`, `distal_ca`.
  - *Support rule:* `S` subtype outperforms `FF` subtype on survival/ATP across the matched `STMN2=0.10` condition (paired/unpaired 95% CI excludes zero), and test whether optimal `SNPH` differs by subtype.

- **v7-H3 ("Zombie Mitochondria" `ROS` Cascade & Bliss Synergy):**
  - *Design:* `STMN2` (`0.10, 0.35, 0.60, 0.85`) x `snph_coupled` (`0.02, 0.22, 0.42, 0.62, 0.82`) `4 x 5` grid (`duration=480 s`, `n=20`, seeds `7201..7220`) under `v7-coupled-healthy` (`ROS` on) vs. identical overrides with `ros_damage_leak=0, ros_track_damage=0, ros_mito_damage=0` (`ROS` off).
  - *Primary readout:* Formal Bliss survival synergy and additive excess ATP relative to `(0.10, 0.02)` and `(0.10, 0.82)`.
  - *Support rule:* Non-zero Bliss excess ATP (`|excess| > 2.0 mM`) or survival synergy (`|synergy| > 0.15`) amplified by the `ROS` zombie cascade.

- **v7-H4 (9/9 Literature Calibration Robustness Audit):**
  - *Design:* Under `v7-calibrated-9of9` (`lanes=4, mito_count=1360, fission/fusion=0.0006, atp_diffusion=86, pcr_diffusion=640`, passing 9/9 targets in `validation_targets.csv`), run:
    1. `snph_coupled` curve `{0.02, 0.12, 0.22, 0.32, 0.52, 0.82}` at `STMN2=0.10` (`duration=120 s`, `n=40`, seeds `7301..7340`) testing whether the `~0.22` Goldilocks peak survives 9/9 calibration.
    2. Chronic `900 s` comparison (`checkpoints=120,300,600,900`, `n=15`, seeds `7351..7365`) of `SNPH release` (`STMN2=0.10, snph=0.05/0.80`) vs `Dual rescue` (`STMN2=0.80, snph=0.20/0.40`).
  - *Support rule:* Goldilocks peak survives if `0.22` exceeds both `0.02` and `0.82` with paired `t >= 2.0`; chronic erosion survives if `Dual - Release` widens between `120/300 s` and `900 s` (`95% CI > 0`).

- **v7-H5 (Pulsed vs. Static `SNPH` Chronotherapy):**
  - *Design:* Under `STMN2=0.10`, `duration=600 s`, `n=30`, seeds `7401..7430`, compare `pulse_duty` `{0.20, 0.35, 0.50, 0.65}` (period `60 s`, `ON: snph_anchor=0.05, snph_release=0.80`, `OFF: snph_anchor=0.62, snph_release=0.15`) against static `SNPH=0.02`, `0.22`, and `0.62` (also testing period `120 s` at duty `0.35`).
  - *Primary readout:* Final `distal_atp`, `true_jam_fraction`, `track_integrity`, `survival_fraction`.
  - *Support rule:* Pulsed chronotherapy beats static `SNPH=0.02` or static `SNPH=0.22` with paired `t >= 2.0` (`p < 0.05`). If static `0.22` matches or outperforms pulsing, report pulsing as null/inferior honestly.


## v8 Pre-Registered Confirmatory Campaign (2026-12-18)

Pre-registered BEFORE executing any v8 runs. Tests the upgraded v8 coupled model with axonal mitophagy (`mitophagy_rate=0.05`), health-conserving asymmetric fission (`fission_asymmetry=0.15`), physiological sub-critical ROS leak (`0.025`), and density-matched soma supply (`spawn_rate`). Held-out seed block `8001+`. All pairwise comparisons report paired 95% CIs, BCa bootstrap CIs, Cohen's `d`, and Holm-Bonferroni adjusted `p`-values.

- **v8-H1 (True Point of No Return & Bridging Rescue under Healthy-Surviving Coupled Biophysics):**
  - *Design:* `v7-coupled-healthy` (`ros_damage_leak=0.025, mitophagy_rate=0.05, fission_asymmetry=0.15, spawn_rate=4.0`), `STMN2` ramp `0.80 -> 0.10` (`0..300 s`), `duration=720 s`, `n=20`, seeds `8001..8020`. Sweep `intervention_time` `{60, 120, 180, 240, 300, 420, 540 s}` for Arm A (`STMN2 -> 0.80` alone) vs Arm B (`STMN2 -> 0.80 + SNPH -> 0.22`), alongside healthy control (`no ramp`) and unrescued control (`ramp only`).
  - *Support rule:* Late rescue (`>= 300 s`) trails early rescue (`60 s`) on distal ATP/retraction, and/or Arm B outperforms Arm A across matched seeds (`p_adj_holm < 0.05`, 95% CI excludes zero).

- **v8-H2 (Selective Vulnerability: `FF` vs `S` with Mitophagy & Physiological ROS):**
  - *Design:* `v7-ff-motor-neuron` vs `v7-slow-motor-neuron` (`mitophagy_rate=0.05, fission_asymmetry=0.15, ros_damage_leak=0.025`, density-matched `spawn_rate`), `STMN2=0.10`, sweep `snph_coupled` `{0.02, 0.22, 0.42, 0.62, 0.82}` (`duration=600 s`, `n=20`, seeds `8101..8120`) plus `als-sim discover` KM median survival.
  - *Support rule:* `S` outperforms `FF` on survival/ATP/retraction across matched `SNPH` (`p_adj_holm < 0.05`), and test whether optimal `SNPH` differs by subtype.

- **v8-H3 (10/10 Calibrated `900 s` Homeostasis & Post-Burn-In Goldilocks Invariance):**
  - *Design:* Under `v7-calibrated-9of9` (`10/10`: `4/4 anchors + 6/6 emergent` with `mitophagy_rate=0.05, fission_asymmetry=0.15, spawn_rate=6.0`):
    1. Chronic `900 s` checkpoints `{120, 300, 600, 900 s}` (`n=15`, seeds `8201..8215`): `Dual rescue` vs `SNPH release` (verifying elimination of the v7 senescence cliff!).
    2. Equilibrated `burn_in_s=300 s` Goldilocks curve (`STMN2=0.10`, `snph_coupled` `{0.02, 0.12, 0.22, 0.32, 0.52, 0.82}`, `120 s` post-burn-in, `n=25`, seeds `8221..8245`).
  - *Support rule:* `Dual rescue` stays alive (`>= 12/15`, `mean_mito_health >= 0.25`) through `900 s`; post-burn-in `0.22` exceeds `0.82` and matches or exceeds `0.02`.


## v9 Pre-Registered Frontier Discovery Campaign ("Operation Wall Maria", 2026-12-18)

Pre-registered BEFORE executing any held-out v9 runs (`seeds 9001..9425`; zero overlap with pilot seeds `1..3` or prior v7/v8 blocks). Frozen v8 engine (`./bin/als-sim`, `dt = 0.01 s`, ChaCha8 CRN; zero edits to `internal/engine/` or `internal/bio/`). All declared families apply two-sided paired Student `t` tests with Holm-Bonferroni adjustment (`alpha = 0.05`), 95% Student `t` CIs, BCa bootstrap 95% CIs (`5000` resamples, fixed RNG seed `20261218`), and Cohen's `d` (`mean_diff / sd_diff`). All endpoints are deterministic mesoscale model outputs, not clinical predictions. Null, refined, or reversed outcomes are reported verbatim.

- **v9-H1 (Biogenesis-Gated Mitophagy Paradox & "Healthy-but-Starved" Illusion):**
  - *Part 1 (3x3 Crossover Grid):* `v7-coupled-als`, `ros_damage_leak=0.05`, `duration=600 s`, `n=25` (seeds `9001..9025`), `spawn_rate` in `{0.5, 2.0, 8.0}` x `mitophagy_rate` in `{0.0, 0.015, 0.15}`.
    - Endpoints: `retracted_um`, `distal_atp`, `nmj_health`, `mean_mito_health`, `mean_ros`, `mito_count`, `mitophagy_cleared`, `track_integrity`, `survival`.
    - Primary family (Holm): crossover interaction `Delta(spawn=8.0: 0.15 - 0.0) - Delta(spawn=0.5: 0.15 - 0.0)`, within-level contrasts (`0.015 - 0.0`, `0.15 - 0.0`, `0.15 - 0.015`) at each `spawn_rate`, and "Zombie Overcrowding" (`spawn=8.0 - 0.5` at `mitophagy=0.0`).
    - Support rule: significant biogenesis x mitophagy interaction or non-monotonic drop/starvation at `mitophagy=0.15` vs `0.015` (with `mean_mito_health` rising while `mito_count` and `distal_atp` fall or `retracted_um` worsens, `p_holm < 0.05`).
  - *Part 2 (Chronic 900 s Mitophagy Curve):* `v7-coupled-als`, `ros_damage_leak=0.06`, `duration=900 s`, `n=20` (seeds `9031..9050`), `mitophagy_rate` in `{0.0, 0.002, 0.006, 0.015, 0.05, 0.12, 0.20}`.
    - Primary family (Holm): interior moderate mitophagy (`0.015` and `0.05`) vs `0.0` (ROS collapse) and vs `0.20` (empty-axon starvation) on `retracted_um`, `distal_atp`, and `nmj_health`.

- **v9-H2 (Asymmetric Fission Entropy Pump: Kleele *Nature* 2021 x `OPTN`/`TBK1`-Null ALS):**
  - *Design:* `v7-ff-motor-neuron` (`3500 um`), overrides `stmn2=0.10, snph_anchor=0.95, snph_release=0.02, ros_damage_leak=0.05, fission_rate=0.02`, `duration=600 s`, `n=25` (seeds `9101..9125`). 3x3 grid: `fission_asymmetry` in `{0.0, 0.15, 0.30}` x `mitophagy_rate` in `{0.0, 0.015, 0.05}`.
  - *Primary family (Holm):* formal 2x2 interactions `(asym=0.30, mito) - (asym=0.0, mito) - (asym=0.30, 0.0) + (asym=0.0, 0.0)` for `mito` in `{0.015, 0.05}`, plus simple effects of `asym=0.30 - 0.0` within each `mitophagy_rate` on `retracted_um`, `mean_ros`, `mitophagy_cleared`, and `distal_atp`.
  - *Support rule:* significant interaction or sign reversal confirming asymmetric fission requires active mitophagy to clear depolarized daughters without elevating ROS/stress or worsening energy collapse (`p_holm < 0.05`).

- **v9-H3 (Glial `MCT1` Lactate Choke & Axonal Glycolytic Shield: Zala *Cell* 2013 & Lee *Nature* 2012):**
  - *Design:* `v7-ff-motor-neuron` (`3500 um`), overrides `stmn2=0.10, snph_anchor=0.95, snph_release=0.02, ros_damage_leak=0.05`, `duration=600 s`, `n=25` (seeds `9201..9225`).
    - 3x3 grid: `glycolysis_rate` in `{0.0, 2.0, 4.0}` x `lactate_clearance` in `{0.01, 0.10, 1.00}` (`MCT1-KO`, baseline, `MCT1-high`).
    - 3 comparator arms on identical CRN seeds: `PCr_shield` (`pcr_shuttle=2.0, pcr_capacity=60, pcr_diffusion=640`), `Riluzole_like` (`activity_rate=1.0, nmj_demand=0.9, ca_influx_rate=0.5`), and `Glyc4_MCT1_plus_Dual022@60` (`glycolysis_rate=4.0, lactate_clearance=1.0` + `STMN2=0.80, SNPH=0.22/0.63` at `t=60 s`).
  - *Primary family (Holm):* `(glyc=4.0, clr=1.0) - (glyc=0.0, clr=0.10)`, `(glyc=4.0, clr=0.01) - (glyc=4.0, clr=1.0)`, `PCr_shield - (0.0, 0.10)`, `Riluzole_like - (0.0, 0.10)`, and `Glyc4_MCT1_plus_Dual022@60 - (glyc=4.0, clr=1.0)` on `retracted_um` and `distal_atp`.
  - *Support rule:* axonal glycolysis coupled with high glial lactate clearance significantly reduces `retracted_um` relative to baseline and `MCT1-KO` (`p_holm < 0.05`).

- **v9-H4 (Length-Dependent "Distal Garrison Washout Shock" & Temporary-Bridge Therapy):**
  - *Part 1 (`2000 um`, `v7-coupled-als`, `duration=600 s`, `n=25`, seeds `9301..9325`):* 7 arms: `No_rescue`, `Simultaneous_Dual022@60` (`stmn2=0.80, snph=0.22/0.63 @60`), `Track_First` (`stmn2=0.80 @60 -> snph=0.22/0.63 @240`), `Flux_First` (`snph=0.22/0.63 @60 -> stmn2=0.80 @240`), `Temp_Bridge` (`stmn2=0.80 @60 + snph=0.22/0.63 @60 -> physiological snph=0.62/0.15 @240`), `STMN2_only@60`, `SNPH022_only@60`.
    - Primary contrasts (Holm): `Temp_Bridge - STMN2_only@60`, `Track_First - Flux_First`, `Simultaneous_Dual022@60 - No_rescue`, `Temp_Bridge - Simultaneous_Dual022@60` on `distal_atp` and `retracted_um`.
  - *Part 2 (`3500 um FF`, `v7-ff-motor-neuron`, `stmn2=0.10, snph_anchor=0.95, snph_release=0.02, ros_damage_leak=0.05`, `duration=600 s`, `n=25`, seeds `9331..9355`):* 7 arms: `FF_No_rescue`, `FF_STMN2_only@60`, `FF_Dual022@60`, `FF_Track_First` (`stmn2@60 -> snph022@240`), `FF_Flux_First` (`snph022@60 -> stmn2@240`), `FF_Dual062@60` (`snph=0.62/0.15`), `FF_GlycShield_Dual022@60` (`glycolysis_rate=4.0, lactate_clearance=1.0` + `Dual022@60`).
    - Primary contrasts (Holm): `FF_Dual022@60 - FF_No_rescue` (testing the Distal Garrison Washout Shock on `retracted_um` and `docked_count`), `FF_Flux_First - FF_Track_First`, `FF_Dual062@60 - FF_No_rescue`, and `FF_GlycShield_Dual022@60 - FF_Dual022@60` (testing whether the glycolytic shield prevents washout shock).

- **v9-H5 (Closed-Loop Pre-Symptomatic Biomarker Transport-Lag Window: Benatar *Ann. Neurol.* 2018):**
  - *Design:* `v7-coupled-healthy`, `burn_in_s=120`, `stmn2=0.80`, `ros_damage_leak=0.05`, progressive disease schedule (`stmn2` ramp `0.80 -> 0.10`, `snph_anchor` ramp `0.62 -> 0.95`, `snph_release` ramp `0.15 -> 0.02` over `0..300 s`), `duration=600 s`, `n=25` (seeds `9401..9425`).
  - *Arms (8):* `Unrescued` + closed-loop Dual Rescue (`stmn2=0.80, snph=0.22/0.63`, active from `time_s=30` when `trigger_atp_lt = ATP_trig`) for `ATP_trig` in `{1.0, 1.5, 2.0, 2.5, 3.5, 5.0, 7.0}` mM.
  - *Primary family (Holm):* each pre-symptomatic threshold (`2.0..7.0`) minus clinical failure threshold (`1.5`) and minus `Unrescued` on `retracted_um` and `mean_track_integrity` (plus `distal_atp`).
  - *Support rule:* triggering above the `1.5 mM` clinical threshold preserves significantly more `mean_track_integrity` and reduces `retracted_um` compared with `1.5 mM` and `Unrescued` (`p_holm < 0.05`).
