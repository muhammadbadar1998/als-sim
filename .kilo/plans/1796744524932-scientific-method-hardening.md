# Scientific Method Hardening (Phase 24)

Tier: T3 for the statistical and protocol designs (confirmation v3 pre-registration, bootstrap
protocol, golden-gate design, behavioral validation bands), T2 for the enforcement and dashboard
work. Escalation: go up on a second failed attempt at any single problem.

Branch: `feat/method-hardening` (main is merge-only; Draft PR on completion).

## Context and why

This session exposed three scientific-method failures:

1. The motor velocity-compounding bug silently changed every simulation number; the confirmation
   families (seeds 101-110, 201-210) were run on the buggy engine and are now historical. Claims
   must be re-established on the engine that exists.
2. Most parameters are `model_proxy`/`output_unit` in units with no measured counterpart; the
   evidence-class audit depends on source notes that are not machine-checked.
3. The corrected model shows small scenario effect sizes, so "which mechanisms matter" must be
   answered quantitatively rather than by narrative.

Goal: a machine-checkable scientific-method layer over the corrected engine, plus one fresh
pre-registered confirmation (v3) that becomes the only current-claims source.

## Decisions taken (user-approved)

- **Confirmation v3**: same F1/F2/F3 families and contrasts, fresh held-out seeds 301 to 310,
  analysis-v2 decision rules, pre-registered decision log written before the run. v3 is the only
  current-claims source; v1/v2 stay historical.
- **Inference**: the frozen t-based Holm rule stays primary; add Cohen's d to every paired effect
  and a seeded bootstrap CI (10 000 resamples, seeded from the run seed) as corroborative, never
  co-decisional.
- **Behavioral validation**: hard gate where the model observable is directly comparable
  (motile velocity 0.5 +/- 0.4 um/s, motile fraction 38 +/- 16%, stationary pool ~62%, Kang 2008);
  record a documented deviation where geometry differs (per-lane density vs per-10-um density).
- **Golden determinism gate**: a committed golden JSON fingerprinting the four scenarios at seeds
  1-2 plus the sweep-grid center and one off-center cell, hashed via `State.Signature` plus the
  final `Telemetry`; checked by `verify.sh` and CI; deliberate engine changes bump the golden file
  through a documented procedure tied to the calibration change log.
- **Mechanism contribution**: a new Sobol "full" group (mechanics 8 + energy 7 + break_threshold +
  4 activity = 20 keys) with cap-driven base-sample reduction, and a written conclusion protocol
  recording top contributors by total-effect median and non-contributors below a stated threshold.
- **Evidence-class enforcement**: a Go check that every calibration source note either cites a
  published value+unit (for `literature_range`/`reference_informed`) or explicitly declares the
  value unmeasurable in model units (for `model_proxy`/`output_unit`/`configuration_range`).

## Ordered tasks

1. **Pre-register v3.** Append a HYPOTHESES amendment: families F1/F2/F3 unchanged, seeds 301-310,
   analysis-v2 rules, decision log artifact, and a type-I budget (alpha 0.05 per family) and
   type-II note (MDE reported, n=10). Commit alone before any v3 run.
2. **Inference machinery.** In `internal/sim`: `PairedStats` and the dashboard `PairedEffect` gain
   `cohens_d`; add `SeededBootstrapCI(meanDiff, samples []float64, seed, resamples) (low, high)`
   on the paired differences. Confirmation report, CSV, and UI gain `cohens_d` and
   `bootstrap_ci_low/high` columns. Tests: known vector for d, bootstrap stability under resample
   count, seed determinism.
3. **Decision log infrastructure.** A `DecisionLog` recorder in the dashboard confirmation path
   (rule, seed block, thresholds, each decision with its evidence) exported as Markdown alongside
   the report; UAT covers the export.
4. **Golden determinism gate.** `internal/engine/golden.go`: run the fixed matrix, emit
   `{config, seed, signature, telemetry}` rows; `scripts/golden_check.sh` compares fresh runs to
   the committed `testdata/golden.json`; wired into `verify.sh`. A documented bump procedure in
   METHODS (regenerate + record the change in the calibration change log). Test: a deliberately
   mutated engine must fail the gate (mutation check).
5. **Behavioral validation suite.** `internal/bio/behavior_test.go`: measure motile-fraction,
   stationary-pool fraction, and motile velocity from corrected-model runs with fixed seeds;
   assert the Kang 2008 ranges (with SD tolerance) where comparable; assert the per-lane density
   deviation record exists and is within a stated factor. Mutation check on one band.
6. **Mechanism contribution protocol.** Add the "full" Sobol group in
   `internal/dashboard/sensitivity.go` (+UI selector option, caption), run the ranked table on the
   corrected model at the default seeds, append the ranked top/non-contributor conclusion to
   METHODS and CALIBRATION. Test: group key count = 20, cap compliance.
7. **Evidence-class enforcement.** `internal/bio/calibration_test.go` walk: literature/reference
   entries cite a value+unit source; proxy/output/configuration entries contain an
   unmeasurable-units declaration. Mutation check on one entry.
8. **Run confirmation v3.** Execute seeds 301-310 (160 runs) on a scratch server, record decisions
   beside v1/v2 in RESULTS (v3 = current claims), update README headline, METHODS decision
   outcomes, VALIDATION gate row.
9. **Docs and gates.** PROGRESS/PLAN/ISSUES records, BIO_CONTEXT evidence table if classes move,
   CALIBRATION.md mechanism section; `bash scripts/verify.sh`, smoke, UAT; Draft PR with ledger.

## Target files

| Path | Change |
|---|---|
| `HYPOTHESES.md` | v3 pre-registration amendment (append-only) |
| `internal/sim/uncertainty.go` | Cohen's d, `SeededBootstrapCI` |
| `internal/dashboard/demo.go` | `PairedEffect` d + bootstrap fields |
| `internal/dashboard/confirmation.go` | decision log, report/CSV columns |
| `internal/dashboard/web/{index.html,app.js}` | confirmation columns, Sobol Full option |
| `internal/engine/golden.go`, `internal/engine/golden_test.go` | gate + mutation test |
| `testdata/golden.json` | committed fingerprint matrix |
| `scripts/golden_check.sh`, `scripts/verify.sh` | gate wiring |
| `internal/bio/behavior_test.go` | behavioral suite |
| `internal/dashboard/sensitivity.go` | "full" Sobol group |
| `internal/bio/calibration_test.go` | evidence-class enforcement |
| `RESULTS.md`, `VALIDATION.md`, `README.md`, `METHODS.md`, `CALIBRATION.md` | v3 + records |
| `.kilo/work/{PROGRESS,PLAN,ISSUES}.md` | phase records |

## Definition of Done

- `gofmt -l .` empty; `go vet ./...` clean; `go test ./...` green; `go build ./...` green.
- New tests fail for the right reason before implementation; mutation checks pass.
- Golden gate fails on a deliberately mutated engine and passes after restore; wired into
  `verify.sh`.
- v3 decisions recorded with the pre-registered decision log; v3 is flagged as the only
  current-claims source in RESULTS/README.
- Cohen's d and bootstrap CI visible in the confirmation table, CSV, and report.
- Behavioral suite gates velocity/fraction/stationary-pool; density recorded as a deviation.
- "Full" Sobol group live in the dashboard with the ranked conclusion appended to METHODS.
- Evidence-class enforcement passes with a mutation check.
- `bash scripts/verify.sh`, `dashboard smoke`, `dashboard uat` green; Draft PR with the ledger.

## UAT

Confirmation panel shows the new columns; decision log downloads as Markdown; Sobol selector has
"Full parameters" and its table ranks 20 keys; Live tab unchanged; no console errors.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Inference tests | `go test ./internal/sim -run TestCohenD|TestBootstrapCI` | pass | TODO |
| Golden gate | `bash scripts/golden_check.sh` | ok | TODO |
| Golden mutation | mutated engine vs golden | fail | TODO |
| Behavior suite | `go test ./internal/bio -run TestBehavior` | pass (bands) | TODO |
| Mechanism | `go test ./internal/dashboard -run TestSobolFull` | pass | TODO |
| Evidence lint | `go test ./internal/bio -run TestEvidenceSources` | pass | TODO |
| v3 run | 160 runs, seeds 301-310 | recorded | TODO |
| Gates | `verify.sh`, smoke, UAT | ok | TODO |

## Out of scope

- New biology mechanisms (activity/breakage tuning stays as is).
- Changing the analysis-v2 decision rule or the F1/F2/F3 contrasts.
- Clinical validation claims.
- Performance optimization.

## Open questions

None; all design decisions were resolved in the interview (v3 structure, inference role, behavior
gates, golden matrix, Sobol full group, evidence enforcement). Implementation follows the ordered
task list.
