# Phase 20: Scientific Method Hardening and Presentation

Tier: T3 for the statistics and confirmation design, T2 for UI work.

Status: implementation-ready. Phase 19 is merged. Phases 21 to 23 (glycolysis, discrete MT
breakage, activity-dependent transport) stay queued after this phase and are only summarized at
the bottom.

## Goal

Make every headline claim survive a held-out test, correct for multiple comparisons, and state
what would refute it. Then present the stabilized claims to lay and expert audiences with
server-computed evidence lines and a click-through that fails when evidence is missing.

## Deliverables

1. **Pre-registration.** `HYPOTHESES.md` written and committed before any confirmation run. It
   must state, per claim: hypothesis, primary endpoint (mean distal ATP at 120 s), secondary
   endpoints (survival fraction, NMJ health gate), seed families, comparison families, decision
   rules, and explicit falsification criteria.
2. **Held-out confirmation seeds.** Calibration seeds 1 to 10 are fixed. Confirmation uses seeds
   101 to 110 and may not be used for tuning. Runs: 4 scenarios x 10 seeds; horizon 3 lengths x
   2 buffers x 10 seeds; PCr grid 4 x 4 x 3 x 10. Done when a saved confirmation run exists and
   RESULTS.md reports it separately from calibration.
3. **Multiplicity correction.** Two-sided paired t p-values plus Holm adjustment within each
   declared family. New fields on `sim.PairedStats`: `p_value`, `p_adjusted`. Done when tables
   show both and a unit test reproduces a known Holm example.
4. **Power and minimum detectable effect.** Report `MDE = (t(0.975, df) + t(0.80, df)) * sd *
   sqrt(2/n)` for each paired family, with n and sd. Done when METHODS.md lists MDE per family.
5. **Assumption ensemble.** Every headline claim names its energy-transport assumption:
   ATP-only, finite PCr, or both. Confirmation must include both for the horizon claim.
6. **Methods document.** `METHODS.md`: design, seed families, endpoint definitions, correction
   family definitions, power, assumptions, and known threats to validity.
7. **Presentation.** Four-beat guided mode with a server-computed evidence line per beat; lay and
   expert About toggle; axis labels and legends on kymograph, heatmap, and stat colors; UAT
   presentation gate with one screenshot per beat, zero console errors, and a mobile check.
8. **Docs.** RESULTS.md gains calibration versus confirmation and adjusted p-values. README links
   HYPOTHESES.md, METHODS.md, RESULTS.md.

## Target files

| Path | Change |
|---|---|
| `HYPOTHESES.md`, `METHODS.md` | New pre-registration and methods records |
| `internal/sim/uncertainty.go` | Paired p-value, Holm helper, MDE helper |
| `internal/sim/uncertainty_test.go` | Known-value tests for p, Holm, MDE |
| `internal/dashboard/demo.go` | Confirmation label and summary payload |
| `internal/dashboard/confirmation.go` | Confirmation request, summary, CSV, report |
| `internal/dashboard/runstore.go` | `RunKindConfirmation` save and latest |
| `internal/dashboard/api.go`, `server.go` | Confirmation run, latest, CSV, report routes |
| `internal/dashboard/web/index.html` | Confirmation panel, lay/expert toggle, legends, beat evidence |
| `internal/dashboard/web/app.js` | Confirmation wiring, toggle, evidence lines, axis labels |
| `internal/dashboard/web/styles.css` | Toggle and legend styles |
| `scripts/dashboard_uat.cjs` | Presentation gate: beats, screenshots, console, mobile |
| `scripts/dashboard_smoke.sh` | Confirmation endpoint, CSV, report checks |
| `RESULTS.md`, `README.md`, `.kilo/work/*` | Confirmation results and status |

## Design decisions (resolved)

- Primary endpoint: mean distal ATP at 120 s. Survival fraction is secondary, and the NMJ health
  gate is 0.50.
- Calibration seeds 1 to 10; confirmation seeds 101 to 110. Common seeds across configurations
  keep paired comparisons valid.
- Comparison families, declared once: (a) Phase 13 scenario paired effects, (b) horizon length by
  supply contrasts, (c) grid shuttle-rate contrasts within scenario. Holm within each family.
- No tuning on confirmation seeds. If confirmation contradicts calibration, the claim is marked
  unresolved and not presented as a result.
- MDE uses paired t with alpha 0.05 and power 0.80, n fixed by the design.
- Presentation evidence lines render only values returned by the API; beat copy is static text
  with placeholders filled from `state.pairedEffects` and summaries.
- Lay and expert About text share the same claims; only reading level changes.

## Ordered tasks

1. Write `HYPOTHESES.md` and commit it on the branch before running confirmation.
2. Implement p-value, Holm, and MDE helpers with tests first.
3. Add the confirmation request and summary (comparison, horizon, grid) reusing `DemoResult`
   rows and `sim.CellStats`; no new statistics math beyond p, Holm, MDE.
4. Wire store, API, dashboard panel, CSV and report. Dashboard parity in the same milestone.
5. Run calibration re-check, then confirmation once. Record both in RESULTS.md with adjusted p.
6. Presentation: evidence lines, lay/expert toggle, axis labels, legends, palette consistency.
7. Extend UAT with the presentation gate and screenshots; extend smoke with confirmation.
8. Update METHODS.md and RESULTS.md from observed output, then commit and open the Draft PR.

## Tests

- `TestPairedPValue` against a hand-computed example.
- `TestHolmAdjustment` against a known vector, including ties.
- `TestMinimumDetectableDifference` against a hand-computed n=10 case.
- `TestConfirmationJob` end to end with 1 seed and 1 s duration.
- `TestConfirmationStore` save, load, latest, CSV header.
- UAT gate fails if a beat evidence line, screenshot, or console check is missing.

## Definition of Done

- [ ] HYPOTHESES.md committed before the confirmation run, with falsification criteria.
- [ ] Paired p-values and Holm adjustment visible in confirmation tables and reports.
- [ ] MDE reported per family in METHODS.md.
- [ ] Confirmation run saved and recorded separately from calibration in RESULTS.md.
- [ ] Headline claims name their energy-transport assumption.
- [ ] Four beats each show a server-computed evidence line; lay/expert toggle works by keyboard.
- [ ] UAT screenshots four beats and fails without them; smoke covers confirmation.
- [ ] `bash scripts/verify.sh` -> `verify: ok`; race pass; build clean.

## UAT and evidence

```bash
bash scripts/verify.sh
go run ./cmd/als-sim -addr 127.0.0.1:8080
bash scripts/dashboard_smoke.sh
bash scripts/dashboard_uat.sh
```

Check in the browser: confirmation panel runs and shows adjusted p; Explore tables show p and
p-adjusted; About toggle swaps reading levels; Live beats 1 to 4 each show an evidence line;
kymograph and heatmap have labeled axes; mobile layout keeps tabs and beats usable.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Pre-registration | `git log -- HYPOTHESES.md` | commit precedes confirmation | TODO |
| p, Holm, MDE | `go test ./internal/sim -run 'TestPairedPValue|TestHolm|TestMinimumDetectable'` | pass | TODO |
| Confirmation job | `POST /api/eda/confirmation` | saved run with adjusted p | TODO |
| Confirmation exports | `GET /api/runs/{id}/confirmation.csv` | header present | TODO |
| Presentation gate | `bash scripts/dashboard_uat.sh` | four beat screenshots | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |

## Risks

- Confirmation cost: 40 + 60 + 480 runs is about 2.5 minutes. If it exceeds 5 minutes, reduce the
  grid confirmation to 5 seeds and say so in RESULTS.md.
- Holm assumes a declared family. Do not redefine families after seeing results.
- Copy can drift from data. Every number must come from the API or a saved run.
- Append-only work docs conflict if this phase is parallelized with another; run it alone.

## Out of scope

- No new biology in this phase. Phases 21 to 23 stay queued: glycolysis and lactate, discrete
  microtubule breakage, activity-dependent transport.
- No external slides, video, or CDN assets.

## Second-run risk

If the confirmation run contradicts a calibration claim, downgrade that claim in RESULTS.md and
README, mark it unresolved in ISSUES.md, and do not build presentation copy on it. That is a
successful phase outcome, not a failure.
