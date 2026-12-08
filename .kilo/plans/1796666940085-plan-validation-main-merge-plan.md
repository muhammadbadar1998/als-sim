# Future Roadmap: Evidence, Presentation, and New Mechanisms

Supersedes the earlier main-merge validation plan in this file. Phase 18 (demand-site halting and
the PCr shuttle) is merged. This plan sequences the three directions you selected: evidence
consolidation, presentation, and new biology. Each phase ships as its own branch and Draft PR,
merged before the next starts. Detailed design for a phase is written at that phase's start,
following the program plan.

Tier: T3 for the science phases (19, 21 to 23), T2 for presentation work (20).

## Order and rationale

1. Phase 19, evidence consolidation. Every presentation and new-mechanism claim depends on
   intervals that do not exist yet for the PCr result.
2. Phase 20, presentation. Copy and visuals should present stabilized numbers, not numbers that
   may change in Phase 19.
3. Phase 21, glycolysis and lactate. Directly tests the energy-transport assumption that flipped
   the Phase 18 conclusions.
4. Phase 22, discrete microtubule breakage. Sharpens track physics.
5. Phase 23, activity-dependent transport. Closes the loop between demand and delivery.

## Phase 19: Evidence consolidation

Deliverables:

1. PCr capacity and shuttle grid: capacities 5, 15, 30, 60; shuttle rates 0.2, 0.5, 1, 2 1/s;
   three scenarios (healthy, ALS-like, dual rescue); 10 seeds; 120 s. Done when a saved run
   exists with per-cell 95% intervals and survival fractions.
2. Horizon versus axon length: parking desert at 1000, 2000, 3000 um, ATP-only versus finite PCr,
   10 seeds. Done when a table with intervals is recorded.
3. A results document with the stabilized numbers, each table reproducible from a saved run or a
   recorded command. Done when every number in it traces to a CSV or API response.

Implementation notes:

- Add a dedicated PCr grid job rather than generalizing the sweep: reuse the demo manager, a new
  `POST /api/eda/pcr-grid` and a summary type, mirroring the Phase 13 ablation shape.
- Keep the grid under the scale budget: 480 runs is about 2 minutes at current timings. If it
  exceeds 5 minutes, drop to 5 seeds and state that in the output.
- Reuse `sim.CellStats` and `sim.PairedDiff` for intervals. No new statistics code unless a test
  proves the existing one wrong.
- Results document: `.kilo/work/` trackers stay append-only; put the reader-facing document at
  `RESULTS.md` and link it from README. Tables must be copy-pasteable from the CSV exports.

UAT: run the grid in Explore, verify the heatmap and interval table, download the CSVs, reload the
saved run.

DoD: `verify: ok`, smoke, UAT, and a results table whose intervals are visible in the dashboard.

## Phase 20: Presentation

Deliverables:

1. Four-beat guided mode in Live: axon baseline, ALS-like collapse, release-only, combination.
   Each beat shows a server-computed evidence line with the interval. Done when the beat copy
   never states a number that is not in a table.
2. About page lay and expert toggle. Same claims, two reading levels. Done when both levels are
   checked by a reader and the toggle is keyboard accessible.
3. Visual pass: axis labels and units on the kymograph and heatmap, one legend for evidence
   classes and colors, consistent palette for ATP, integrity, jam, demand-stopped. No new chart
   without empty, loading, and error states.
4. Presentation gate in `scripts/dashboard_uat.cjs`: click through all four beats, capture one
   screenshot per beat, assert zero console errors, and check the mobile layout. Done when the
   script fails if a beat or screenshot is missing.

Out of scope: external slide decks, video, and any CDN dependency.

## Phase 21: Glycolysis and lactate

Add a second energy pathway so energy-transport conclusions can be tested against two supplies.

Parameters (all `model_proxy` until a published value and unit are recorded):
`glycolysis_rate`, `glucose_supply`, `lactate_clearance`. Per-bin glycolysis produces ATP at a
rate that falls as local ATP rises, with a glucose supply and lactate clearance term.

Experiment: 2x2 design, glycolysis on/off by PCr on/off, over the parking desert and the healthy
and ALS-like presets, 10 seeds. Report distal ATP and survival with intervals.

Done when: `verify: ok`, dashboard parity for the three parameters and the glycolysis ATP
fraction observable, and a recorded 2x2 table.

## Phase 22: Discrete microtubule breakage

Replace the scalar broken flag with segment-level integrity and a breakage threshold, informed by
the `cytosim_MT_breaking` reference (calibration only, no code import). Breakage propagates
locally; repair follows STMN2. Observables: broken segment count and mean segment integrity.

Experiment: compare segment breakage against the current flag model on the 10-seed comparison and
the phase map. Done when the difference is reported with intervals and no determinism regression.

## Phase 23: Activity-dependent transport

Make demand halting and restart depend on local ATP and distance to the terminal instead of a fixed
probability. This closes the loop opened in Phase 18. Done when the parking desert is re-run with
the loop enabled and the result is compared to the fixed-probability model.

## Cross-cutting rules

- One branch and Draft PR per phase, `type(scope): summary`, merged before the next starts.
- Dashboard parity in the same milestone for every new parameter and observable.
- Every finding gets the practice you asked for: a known-ness check against the literature, a
  short methodology and assumptions audit, and a 1 to 5 score for real, substantial, and novel.
- No parameter default changes without a recorded before/after validation run.
- Work docs: append only. After each merge, record commit, PR, and observed output.
- Stale-doc cleanup: the Phase 18 notes in `.kilo/work/PROGRESS.md` still say "no PR yet"; append
  the merge record in Phase 19.

## Verification ledger (fill per phase)

| Phase | Command | Expected | Observed |
|---|---|---|---|
| 19 | `POST /api/eda/pcr-grid` 4x4x3x10 | saved run with intervals | TODO |
| 19 | horizon probe at 1000/2000/3000 um | table with intervals | TODO |
| 19 | `bash scripts/verify.sh` | `verify: ok` | TODO |
| 20 | `bash scripts/dashboard_uat.sh` | beats and screenshots pass | TODO |
| 21 | 2x2 glycolysis x PCr | table with intervals | TODO |
| 22 | segment breakage comparison | intervaled difference | TODO |
| 23 | closed-loop parking desert | comparison recorded | TODO |

## Risks

- Grid runtime may exceed the budget; mitigate with fewer seeds and state it.
- PCr capacity and shuttle rate are not identifiable from these probes alone; report grids, not
  point estimates.
- Append-only work docs cause merge conflicts when phases run in parallel; merge phases
  sequentially.
- Presentation copy can drift from the data; every number must be rendered from the API.

## Open questions

1. Results document format: `RESULTS.md` with tables plus CSV exports (recommended) or a generated
   HTML report. Default: markdown, because the dashboard already exports CSV and Markdown.
2. Grid seeds: 10 (recommended) or 20 if runtime allows and intervals are too wide.
3. Glycolysis baseline: keep the pathway off by default so Phase 18 numbers reproduce exactly
   (recommended), and enable it only in the 2x2 experiment.
