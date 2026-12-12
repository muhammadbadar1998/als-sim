# Methods

This file records how claims are produced and tested. It is written for readers who want to check
the reasoning, not just the numbers. Pre-registration is in [`HYPOTHESES.md`](./HYPOTHESES.md);
observed values are in [`RESULTS.md`](./RESULTS.md).

## Design

- Deterministic simulator, fixed timestep 0.01 s, seeded ChaCha8 random stream.
- One-dimensional axon of parallel microtubule lanes, 5 um bins, per-bin ATP and stress, mobile
  mitochondria with health and size, explicit motor kinetics, SNPH anchoring, and an optional
  phosphocreatine shuttle.
- Primary endpoint: mean distal NMJ ATP at 120 s.
- Secondary endpoints: survival fraction (ATP at least 1.50 and NMJ health at least 0.50) and mean
  NMJ health.
- Calibration seeds 1 to 10. Confirmation seeds 101 to 110 (v1), 201 to 210 (v2), 301 to 310
  (v3), and 401 to 710 (v4). Confirmation seeds are never used for tuning.
- Analysis v2 decision rules apply to every block from v2 onward, with the seed block and the
  goal decision recorded in HYPOTHESES.md before the run.

## Inference

- Paired differences by seed for every comparison, so random variation shared by both arms cancels.
- Two-sided paired t tests. 95% intervals use the t critical value at n-1 degrees of freedom.
- Holm adjustment within the pre-declared families: F1 scenario effects, F2 horizon supply,
  F3 grid shuttle rate, and in v4 the F5 docking ablation. Any other comparison is exploratory.
  Analysis v2 (frozen in `HYPOTHESES.md` before the 201 to 210 run): decisions use Holm-adjusted
  intervals, one per family member at per-rank alpha alpha/(m-r), and zero-variance contrasts are
  excluded from their family and reported as not applicable. v1 (seeds 101 to 110) used adjusted
  p-values with raw intervals and is retained as the historical record.
- Minimum detectable difference for each family:
  `(t(0.975, df) + t(0.80, df)) * max_sd * sqrt(2/n)` with n = 10, alpha 0.05, power 0.80.

| Family | n | Max SD observed (v2) | MDE (v2) |
|---|---:|---:|---:|
| F1 scenario effects | 10 | 1.414 | 1.990 |
| F2 horizon supply | 10 | 0.495 | 0.696 |
| F3 grid shuttle | 10 | 0.063 | 0.089 |

A difference smaller than the MDE in its family is not interpreted, even when a raw p-value looks
small. This is why the F3 shuttle result is reported as unresolved.

The v4 F1 block uses n = 310 per scenario. Its realized MDE is 1.186 ATP, computed from the
observed paired standard deviations. The v2 table above is retained as the seed-block record that
the rules were frozen on; it is not the v4 MDE.

## Assumptions and known threats

| Assumption | Consequence | Mitigation |
|---|---|---|
| ATP and PCr are per-bin scalars with Fickian diffusion | Energy reach is set by the diffusion length | Report the assumption with every claim; compare ATP-only and PCr arms |
| PCr capacity, rate, decay, and demand-stop probability are proxies | Values are not measured biology | Label every parameter with an evidence class; state the class in the dashboard |
| One-dimensional geometry | No real microdomains, organelle crowding, or glia | Claims are about model behavior, not tissue |
| Ten seeds per cell in the horizon, shuttle, docking, and phase-map families | Wide intervals, limited power | Report MDE; do not interpret sub-MDE effects. The v4 F1 scenario block uses 310 seeds. |
| Same simulator version for calibration and confirmation | Guards seed selection, not model misspecification | Confirmation is described as such, never as external validation |
| Holm family definitions | Control is valid only inside declared families | Families frozen in HYPOTHESES.md before confirmation |

## Reproducibility

Every result is reproducible from a saved run: the Runs tab stores the exact steps, seed set,
content hash, and raw per-run CSV. Confirmation and exploratory outputs are separate run kinds, and
`RESULTS.md` always says which seeds produced a table.

## Decision outcomes

- H1 combination beats single intervention: supported on v1 (101-110), unresolved on v2
  (201-210), unresolved on v3 (301-310), and unresolved on v4 (401-710). On v4 release alone
  beats ALS-like (+14.668 ATP), but dual minus release is +0.309 ATP, adjusted CI [-0.363,
  +0.981], inside the realized F1 MDE of 1.186.
- H2 finite PCr rescues long axons: supported on v1, v2, v3, and v4 (2000 and 3000 um).
- H3 shuttle rate helps impaired transport: unresolved on v1 to v3; supported as exploratory in
  the v4 ALS-like grid (+0.067 ATP). The Healthy and Dual cells are zero-variance and excluded.
- H5 mid-axon docking mechanism: tested on v4, supported. Docking on minus off in ALS-like is
  -9.712 ATP, adjusted CI [-11.750, -7.674], and jam density falls from 0.787 to 0.094 when
  docking is off.

v4 is the current-claims block (seed block 401-710, docked model, pre-registered decision log).
H5 is the primary goal; H2 is supported; H3 is exploratory support; H1 is unresolved and stays on
record. Corroborative statistics (Cohen's d, seeded bootstrap CI) are reported but never decide.

## Glycolysis extension (exploratory)

A coarse glycolytic pathway was added after Phase 20: per-bin production proportional to a rate
parameter, falling as local ATP rises and inhibited by lactate, with a clearance term. It is off by
default, so every earlier number reproduces. The Phase 21 2x2 is exploratory and outside the
pre-registered confirmation families; its intervals are reported but not Holm adjusted.

Two energy-model assumptions are recorded here because they change how the numbers read:

- Glycolytic ATP does not feed the stress field. Stress is produced only by mitochondrial ATP
  output and NMJ demand, so the 2x2 glycolysis arms keep the stress budget identical to the
  ATP-only arms.
- Lactate has no diffusion. It is produced and cleared in the same bin, so it acts as a local
  inhibitor only. A diffusing lactate pool would need a new parameter and a new evidence class.

## Calibration probes behind a build tag

Long log-only probes (the demand-site horizon and phosphocreatine experiments) run only under the
`probe` tag so the default test suite stays fast:

```
go test -tags probe ./internal/bio
```

They are reproduction commands, not pass/fail claims; `verify.sh` stays untagged. The behavioral
suite runs under the same tag:

```
go test -tags probe ./internal/bio -run TestBehavior
```

It gates motile velocity (0.568 um/s against the published 0.5 +/- 0.4 um/s band, passes) and
records the stationary-pool deviation (0.1% anchored against the published ~62%) as a surfaced
gap, not a hidden one; see CALIBRATION.md "Behavioral gaps".

## Golden determinism gate

`internal/golden` fingerprints a fixed matrix (the four preset scenarios at seeds 1-2 plus two
sweep-grid cells) as the state signature plus final telemetry, committed in
`internal/golden/testdata/golden.json`. `verify.sh` runs `scripts/golden_check.sh`, so any silent
engine change that alters any fingerprinted run fails the gate. This exists because the
velocity-compounding bug silently changed every recorded number; the gate catches that class of
change.

Deliberate engine changes bump the golden file and must record the cause in the calibration change
log (see CALIBRATION.md and the phase records):

```
GOLDEN_UPDATE=1 go test ./internal/golden -run TestGoldenUpdate
go test ./internal/golden -run TestGoldenGate   # confirms the new file is reproducible
```

A bump without a recorded engine change in the change log is a process violation.

## Mechanism contribution (full Sobol, corrected model)

Run: `group=full` (20 keys: mechanics 8 + energy 7 + break_threshold + 4 activity), base samples
16, one shift, seed 1, 60 s, corrected model. The Sobol estimator was corrected to the Saltelli
2010 first-order and Jansen 1999 total-effect forms (the earlier implementation paired the wrong
hybrid for the total effect and produced non-physical negative totals).

| Rank | Parameter | Total effect |
|--:|---|---:|
| 1 | `snph_anchor` | 1.625 |
| 2 | `snph_release` | 0.219 |
| 3 | `fusion_rate` | 0.209 |
| 4 | `fission_rate` | 0.205 |
| 5 | `break_threshold` | 0.121 |
| 6 | `stress_production` | 0.034 |
| 7-20 | `track_repair`, `stmn2`, `pcr_decay`, `track_catastrophe`, `glycolysis_rate`, `glucose_supply`, `lactate_clearance`, `pcr_shuttle`, `activity_stop_prob`, `pcr_capacity`, `pcr_diffusion`, `activity_rate`, `activity_anchor_bonus`, `activity_decay` | 0.017 or below |

Conclusion: the SNPH anchoring propensity dominates distal ATP variance, with the anchoring
release and the fission/fusion cluster secondary and breakage small; the energy-buffer, activity,
and stress parameters are within noise of zero on this budget. Caveat: at 16 base samples and 20
dimensions the first-order estimates are noisy (several negative, which is not physical), so only
the total-effect ranking is trustworthy; the 800-step cap allows at most 36 base samples for 20
keys. A trustworthy first-order decomposition needs a larger step budget or a reduced parameter
set. Treat this as a screening ordering, not calibrated variance shares.

## Activity-dependent transport (Phase 23)

- The distal activity signal is a Poisson firing proxy: arrivals at `activity_rate` into a state
  that decays at `activity_decay`, clamped to [0, 1]. It is not an electrical model.
- Ca2+-mediated arrest (Kang 2013 J Cell Biol 202:351; Chen and Sheng 2013) is mapped to two
  model effects: anterograde cargo dock in the demand zone at `activity_stop_prob * activity`,
  and SNPH-anchored cargo there release slower (hold `activity_anchor_bonus * activity`). Motor
  re-attachment in the zone is scaled by `1 - 0.5 * activity`.
- Activity does not feed the stress field; stress sources are unchanged.
- The Phase 23 gate (VALIDATION.md) shows the defaults act as a mild distal modulator: all four
  scenarios sustain, ALS-like stays lowest with the highest docked count.

## Mid-axon SNPH docking (Phase 25)

- The mechanism is a two-state Markov pool. Motile cargo in the axon shaft dock with hazard
  `snph_dock_rate * snph_anchor * dt`; anchored cargo release with the existing
  `snph_release * (1 - 0.5 * snph_anchor) * dt`. The equilibrium stationary fraction is about
  `d/(d+r)`, so the measured ~62% stationary pool calibrates `snph_dock_rate` to 0.27 1/s at the
  other defaults.
- This is the most identifiable choice at the measured level. Kang 2008 reports a population
  fraction, not per-organelle docking rates, so a per-cargo SNPH distribution is not identifiable
  from the available data. The aggregate two-state model is falsifiable through its perturbation
  response: lowering `snph_anchor` to 0.05 with default release must raise the motile fraction
  into the published snph-deletion band (76 +/- 20%).
- Docking is restricted to `0 < x < L - demand_zone_um`; the distal demand zone keeps its
  activity-dependent docking. Anchored cargo never move through fusion or fission: a fusion
  involving an anchored cargo keeps the merged cargo at the anchored position and anchored.
- New observable: `stationary_fraction` = anchored / total cargo. It is distinct from
  `jam_density`, which measures occupied bins. Both are exposed in the live telemetry, sweep and
  comparison CSVs, saved runs, and the dashboard.
- Behavioral gates: velocity 0.565 um/s (published 0.5 +/- 0.4), motile 38.3% (published
  38 +/- 16), stationary 61.6% (published ~62), deletion perturbation 90.3% (published 76 +/- 20).
  Commands: `go test -tags probe ./internal/bio -run TestBehavior -v` and
  `go test -tags probe ./internal/sim -run TestStationaryPoolCalibrationGate -v`.
- Golden fingerprints changed by design. The baseline seed-1 signature moved from `d6782c70...` to
  `919f8360...`; the golden file was rebased once with `GOLDEN_UPDATE=1 go test ./internal/golden
  -run TestGoldenUpdate`. The mutation proof (docking disabled) drops the stationary gate to 0.001
  and fails, then passes after restore.
- Run schema v2: old v1 records load with a `legacy` marker and the dashboard renders their
  `stationary_fraction` as `n/a`. No value is invented for records that predate the observable.

## Record truth-up and current-model rebaseline (Phase 28)

- The Phase 28 map is descriptive calibration, not confirmation. It uses seeds 1 to 10 with a
  common random number seed of 7, 10 replicates per cell, 120 s, 800 mitochondria, and the frozen
  Phase 25 docked engine. It does not enter any confirmation family.
- Map: 9 x 9 STMN2 x SNPH cells, 810 runs. The boundary is interpolated at 0.50 survival with a
  1000-resample binomial bootstrap, and it is labeled grid-limited. Only the SNPH 0.95 row
  crosses.
- The four-scenario comparison uses seeds 1 to 10 and is labeled descriptive. The current claims
  remain the v4 held-out block.
- Docs policy: `README.md` is the reader summary; `RESULTS.md`, `VALIDATION.md`, `HYPOTHESES.md`,
  and this file keep every historical block with an era label. `.kilo/work/*.md` is append-only.
- The golden gate must be green immediately before the rebaseline. A map produced on an unfrozen
  model is not recorded as evidence.


## Phase 29 H5 core scope method

- Pre-registration: HYPOTHESES.md v5, committed before the run. Seed block 801 to 864, 64 per
  cell. Docking on/off x STMN2 0.10/0.35/0.80 x length 1000/2000/3000 um, ALS-like brake,
  ATP-only, 800 mitochondria, 120 s. 18 cells, 1152 runs.
- Families: F6 STMN2 main docking effects at 2000 um (3); F7 length interactions at STMN2 0.10
  (2); F8 STMN2 interactions at 2000 um (2). Holm within family, zero-variance exclusion, MDE
  reported.
- Decision rule: an F6 contrast is supported only if its adjusted interval excludes zero and its
  mean exceeds the family MDE. An F7/F8 interaction is supported in either direction if its
  adjusted interval excludes zero above the MDE. A contrast inside its MDE is unresolved.
- Presentation fix: the first job used a single outcome label that called a supported negative
  interaction "falsified". The rule was corrected to label interactions by sign, and the same
  pre-registered seed block was rerun. The effects are deterministic and unchanged; the second run
  is the record.
- Run: `scope-grid-1796775359618345780-demo-1`, 1152 runs in 233 s. Golden green before the run.
  Realized MDE: F6 1.685, F7 2.885, F8 1.083.
- Result: F6 supported at all three STMN2 levels; F7 supported in both directions; F8 unresolved.
  The rescue is length-dependent and incomplete at 3000 um in ATP-only.
- The scope grid is descriptive of the pre-registered conditions. The 3000 um floor and the energy
  context are handed to Phase 30A, not interpreted as a general failure.


## Phase 6 Headless Confirmation & Performance Gates (v6, 2026-12-12)

- **Unified job broadcaster & SSE helper (`internal/dashboard/jobs.go`):** `JobBroadcaster[T]` and
  `ServeJobSSE[T]` replace duplicated subscriber maps and SSE loops across `sweep.go`, `demo.go`, and
  `api.go`.
- **Headless CLI (`cmd/als-sim`):** exposes `serve`, `run`, `sweep`, `confirm`, `calibrate`, and
  `export` sharing `dashboard.RunStore` and `dashboard.WriteRunBundleZIP`.
- **Allocation & benchmark gates:** `TestStepZeroAllocs` (`//go:build !race`) enforces `0` heap
  allocations per tick at `800` and `5000` mitochondria; `.github/workflows/ci.yml` executes
  `BenchmarkStep800|BenchmarkStep5000|BenchmarkObserve800` on every CI run.
- **Confirmation v6:** executed via `als-sim confirm -seeds 40 -base-seed 1001 -duration 120` on the
  frozen post-overhaul model (`golden: 5db0e064...`, `330` runs in `121.37 s`, run
  `confirmation-1797096376591388838-demo-1`).
