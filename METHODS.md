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
- Calibration seeds 1 to 10. Confirmation seeds 101 to 110, never used for tuning.

## Inference

- Paired differences by seed for every comparison, so random variation shared by both arms cancels.
- Two-sided paired t tests. 95% intervals use the t critical value at n-1 degrees of freedom.
- Holm adjustment within three pre-declared families: F1 scenario effects, F2 horizon supply,
  F3 grid shuttle rate. Any other comparison is exploratory.
- Minimum detectable difference for each family:
  `(t(0.975, df) + t(0.80, df)) * max_sd * sqrt(2/n)` with n = 10, alpha 0.05, power 0.80.

| Family | n | Max SD observed | MDE |
|---|---:|---:|---:|
| F1 scenario effects | 10 | 1.191 | 1.675 |
| F2 horizon supply | 10 | 0.268 | 0.377 |
| F3 grid shuttle | 10 | 0.065 | 0.092 |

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

- H1 combination beats single intervention: supported on held-out seeds.
- H2 finite PCr rescues long axons: supported on held-out seeds.
- H3 shuttle rate helps impaired transport: unresolved; the held-out effect is within the MDE.

Presentation and README claims may use H1 and H2. H3 stays exploratory until a larger design is
pre-registered.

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

They are reproduction commands, not pass/fail claims; `verify.sh` stays untagged.
