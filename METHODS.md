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
- Calibration seeds 1 to 10. Confirmation seeds 101 to 110 (v1) and 201 to 210 (v2), never used for
  tuning. v2 runs under the amended decision rule recorded in HYPOTHESES.md.

## Inference

- Paired differences by seed for every comparison, so random variation shared by both arms cancels.
- Two-sided paired t tests. 95% intervals use the t critical value at n-1 degrees of freedom.
- Holm adjustment within three pre-declared families: F1 scenario effects, F2 horizon supply,
  F3 grid shuttle rate. Any other comparison is exploratory.
- Analysis v2 (frozen in `HYPOTHESES.md` before the 201 to 210 run): decisions use Holm-adjusted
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

## Assumptions and known threats

| Assumption | Consequence | Mitigation |
|---|---|---|
| ATP and PCr are per-bin scalars with Fickian diffusion | Energy reach is set by the diffusion length | Report the assumption with every claim; compare ATP-only and PCr arms |
| PCr capacity, rate, decay, and demand-stop probability are proxies | Values are not measured biology | Label every parameter with an evidence class; state the class in the dashboard |
| One-dimensional geometry | No real microdomains, organelle crowding, or glia | Claims are about model behavior, not tissue |
| Ten seeds per cell | Wide intervals, limited power | Report MDE; do not interpret sub-MDE effects |
| Same simulator version for calibration and confirmation | Guards seed selection, not model misspecification | Confirmation is described as such, never as external validation |
| Holm family definitions | Control is valid only inside declared families | Families frozen in HYPOTHESES.md before confirmation |

## Reproducibility

Every result is reproducible from a saved run: the Runs tab stores the exact steps, seed set,
content hash, and raw per-run CSV. Confirmation and exploratory outputs are separate run kinds, and
`RESULTS.md` always says which seeds produced a table.

## Decision outcomes

- H1 combination beats single intervention: supported on v1 (101-110), unresolved on v2
  (201-210), unresolved on v3 (301-310) on the corrected engine. On v3 release alone beats the
  ALS-like state (+4.620, adjusted p 0.0289), but dual minus ALS-like (+2.527) is inside its MDE
  7.716 and its adjusted interval crosses zero.
- H2 finite PCr rescues long axons: supported on v1, v2, and v3.
- H3 shuttle rate helps impaired transport: unresolved on v1-v3; on v3 the shuttle contrasts are
  exactly zero-variance, consistent with the mechanism analysis where the energy-buffer parameters
  are within noise of zero on the corrected model.

v3 is the only current-claims block (seed block 301-310, corrected engine, pre-registered decision
log). Presentation and README claims may use H2. H1 is unresolved and H3 is not testable on v3.
Corroborative statistics (Cohen's d, seeded bootstrap CI) are reported but never decide.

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

