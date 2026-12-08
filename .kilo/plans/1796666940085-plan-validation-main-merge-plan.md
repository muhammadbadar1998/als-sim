# Refinement Phase: Analysis v2, Dashboard Structure, and Debt

Tier: T3 for the statistics change, T2 for UI and cleanup.

This phase is heavy refinement only. No new biology. The queued microtubule breakage and
activity-dependent transport phases stay deferred. Plan is based on the debug findings from
PR #22 and the merged state after PR #21.

## Decisions taken

- Statistics: analysis v2 with Holm-adjusted intervals, zero-variance contrasts excluded from
  families, and confirmation on a fresh held-out block 201 to 210. Results on 101 to 110 stay on
  record as v1. HYPOTHESES.md is amended before the v2 run.
- Explore: one tab, section chips (Ablation, Sensitivity, Energy, Confirmation) showing one group
  at a time.
- Sobol: mechanism-set selector (Mechanics, Energy, All) instead of one 15-key list.

## Prerequisite

Merge or cherry-pick PR #22 (`fix/phase21-defects`) first. It repairs the broken confirmation and
glycolysis download links, the cancelled-status bug, the fragile smoke parsers, the README tab and
API lists, and removes dead code. Do not re-implement those fixes here.

## Deliverables and ordered tasks

1. **Freeze v2 rules before data.** Append an amendment to `HYPOTHESES.md`:
   - Decisions use Holm-adjusted 95% intervals, not raw intervals with adjusted p.
   - Zero-variance contrasts (SD = 0) are excluded from Holm families and reported as not
     applicable.
   - Confirmation v2 uses seeds 201 to 210. v1 (101 to 110) remains in RESULTS as historical.
   Commit this amendment alone before task 3's confirmation run.
2. **Statistics v2 in `internal/sim`.**
   - Exclude SD=0 effects from `HolmAdjust` input; return adjusted alpha per rank so callers can
     compute adjusted intervals.
   - Add `AdjustedCI(mean, sd, n, alphaAdj)` and expose per-effect `ci95_low_adj`,
     `ci95_high_adj`.
   - Tests: known Holm vector, degenerate contrast handling, adjusted CI wider than raw CI,
     monotonicity.
3. **Confirmation v2 in `internal/dashboard/confirmation.go`.**
   - Decisions: positive mean, adjusted alpha below 0.05, adjusted interval excludes zero.
   - CSV: numeric p columns empty when undefined, add `p_note` column ("not applicable, zero
     variance"). Report shows n/a consistently.
   - UI table adds adjusted CI columns.
   - Keep `base_seed` configurable; default UI 201 with range start 101 so v1 is reproducible.
4. **Count brittleness.**
   - Tests derive expected spec count from `ParamSpecs()` instead of the literal 45.
   - Smoke: compare calibration key count to `/api/params` spec count at runtime.
   - UAT: derive calibration row count from the API instead of the literal 45.
5. **Test cost.**
   - Move log-only probe tests (`demand_experiment_test.go`, PCr horizon probes) behind a `probe`
     build tag.
   - Document `go test -tags probe ./internal/bio` as the reproduction command in METHODS.md.
   - `verify.sh` stays untagged and green; race budget drops.
6. **Explore chips.**
   - Add a chip row with four groups; show one group of panels at a time; Confirmation always one
     click away.
   - Keyboard accessible with `aria-pressed`; deep-link the active chip in the URL hash.
   - UAT: visit each chip, assert visible panels and hidden others, screenshot each group.
7. **Sobol group selector.**
   - Add `group` to `POST /api/sensitivity/sobol` (`mechanics`, `energy`, `all`).
   - Mechanics keeps the current 8 keys; Energy uses `pcr_shuttle`, `pcr_diffusion`,
     `pcr_capacity`, `pcr_decay`, `glycolysis_rate`, `glucose_supply`, `lactate_clearance`;
     All unions them and auto-reduces base samples to fit the 800-step cap.
   - Result records the group; UI selector and table caption show it.
   - Tests: key counts per group, cap compliance, result group field.
8. **UAT flake.**
   - Before clicking Runs detail View, wait until `#runs-body tr` count is stable for two polls.
   - Keep the 60 s timeout; record the fix in ISSUES.
9. **Run confirmation v2** on seeds 201 to 210 after tasks 1 to 5 are committed.
   - 160 runs. Record H1 to H3 outcomes for v2 beside v1.
   - If a v2 outcome flips, mark it in RESULTS and README; do not delete v1.
10. **Docs debt pass.**
    - Append merge records for Phases 18 to 21 in `.kilo/work/PROGRESS.md` and `PLAN.md`.
    - Mark stale ISSUES items resolved by appending dated notes (PCr pool duplicate, Phase 18/19
      PR notes, Phase 20/21 implementation notes).
    - Update the program plan status section to point at this refinement phase.
    - METHODS.md: state that glycolytic ATP does not feed stress production and lactate has no
      diffusion; document v1 versus v2 analysis.
11. **Gates and PR.** `verify`, smoke, UAT, then Draft PR with the ledger.

## Target files

| Path | Change |
|---|---|
| `HYPOTHESES.md` | v2 amendment, new seed block, adjusted-interval rule |
| `METHODS.md` | analysis v2, probe tag command, assumptions |
| `RESULTS.md` | v2 confirmation beside v1 |
| `internal/sim/uncertainty.go`, tests | adjusted alpha/CI, degenerate exclusion |
| `internal/dashboard/confirmation.go`, tests | adjusted-interval decisions, CSV note, group field |
| `internal/dashboard/sensitivity.go`, tests | Sobol group selector |
| `internal/dashboard/web/{index.html,app.js,styles.css}` | chips, adjusted CI column, Sobol selector |
| `scripts/dashboard_smoke.sh`, `dashboard_uat.cjs` | derived counts, chip coverage, flake fix |
| `.kilo/work/*` | append-only debt cleanup |

## Definition of Done

- [ ] HYPOTHESES v2 amendment committed before the 201-210 run.
- [ ] Degenerate contrasts excluded from Holm; adjusted intervals implemented and tested.
- [ ] Confirmation v2 decisions use adjusted intervals; CSV has no "n/a" in numeric p columns.
- [ ] v2 confirmation recorded separately from v1; flips marked.
- [ ] Explore shows four chip groups with keyboard and hash support.
- [ ] Sobol group selector works for mechanics, energy, and all, within the step cap.
- [ ] Counts derived, not hardcoded; probe tests tagged.
- [ ] UAT stable across two consecutive runs.
- [ ] Work-doc merge records and stale ISSUES items resolved by append.
- [ ] `verify: ok`, smoke ok, UAT ok.

## Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| v2 amendment precedes run | `git log -- HYPOTHESES.md` | amendment commit before confirmation | TODO |
| Stats v2 | `go test ./internal/sim -run 'TestHolm|TestAdjustedCI|TestPairedPValue'` | pass | TODO |
| Confirmation v2 | `POST /api/eda/confirmation` base_seed 201 | decisions with adjusted CI | TODO |
| CSV note | `GET /api/runs/{id}/confirmation.csv` | empty p plus p_note | TODO |
| Chips | UAT | four groups toggle, screenshots | TODO |
| Sobol groups | `POST /api/sensitivity/sobol` group energy | group recorded, cap respected | TODO |
| Probe tag | `go test -tags probe ./internal/bio` | pass | TODO |
| Stability | two consecutive `dashboard_uat.sh` | both ok | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |

## Risks

- v2 changes recorded p-values. Keep v1 untouched and label both cohorts; never merge the tables.
- Adjusted intervals will be wider; a previously supported claim may become unresolved. That is an
  acceptable outcome and must be reported, not hidden.
- Chips can hide panels from UAT; the gate must assert visibility and hidden state per chip.
- Sobol All will be coarse; cap-driven auto-reduction must be surfaced in the result, not silent.
- Append-only docs conflict if phases run in parallel; run this phase alone.

## Out of scope

- No new biology, no parameter retuning, no presentation rewrite beyond chips and clarity.
- Microtubule breakage and activity-dependent transport remain queued.
- No external slides, video, or CDN assets.

## Open questions

None blocking. Defaults are fixed above: seeds 201 to 210, four chips, three Sobol groups.
