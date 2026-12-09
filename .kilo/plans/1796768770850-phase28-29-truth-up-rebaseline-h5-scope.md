# Phase 28 to 33: Truth-Up, Rebaseline, Demo, and Biological Validity Overhaul

## Status and baseline

- **Reading order:** Phase 28 and Phase 28.9 are complete history. Phase 29 is complete and its
  evidence is in PR #33. The active work is the "Biological Assumptions, Data, and Validity
  Overhaul" section at the end of this file. The old Phase 30 to 32 scientific grids are paused and
  renumbered after the validity program.
- **Update 2026-12-09:** Phase 29 found that STMN2 0.10 versus 0.80 changes track integrity only
  from 0.976 to 0.985 and has no ATP effect. That is a structural assumption problem, not a
  parameter problem. The validity overhaul is the next program.
- **Update 2026-12-08T23:36Z:** `v0.2.0` is tagged and released. Demo readiness merged as PR #32
  (`a750b75`). The scientific program below is the next work.
- **Update 2026-12-08T23:07Z:** PR #31 merged as `a78b396`. Phase 28 docs are on main.
- PR #30 merged on GitHub at 2026-12-08T22:05Z. It contains the Phase 25, 26, and 27 commits.
  PR #28 and PR #29 were closed because their commits shipped inside #30.
- Local `main` is synced to `a750b75`; PR #25 is closed. `v0.2.0` is tagged and released.
- 33 or more saved runs exist under `data/runs/`. `data/` is gitignored.
- The user selected all options: closeout, docs truth-up, current-model rebaseline, demo readiness,
  release, and the full scientific validation program across H5 scope, falsification, H1 threshold,
  and replication.

## Current facts to write down, not re-derive

Current confirmation is v4 on the Phase 25 docked model (HYPOTHESES.md amendment 2026-12-08,
RESULTS.md `Confirmation v4`, VALIDATION.md section at the end):

| Scenario | n | Mean distal ATP | Survival | Stationary fraction |
|---|---:|---:|---:|---:|
| Healthy | 310 | 4.909 | 285/310 | 0.615 |
| ALS-like | 310 | 0.884 | 19/310 | 0.953 |
| Release the brake | 310 | 15.551 | 308/310 | 0.017 |
| STMN2 rescue with brake | 310 | 0.883 | 20/310 | 0.953 |
| Dual rescue | 310 | 15.861 | 310/310 | 0.129 |
| ALS-like docking off | 10 | 10.741 | 10/10 | 0.072 |

Key v4 effects:

- H1 unresolved: dual minus release +0.309 ATP, adjusted 95% CI [-0.363, +0.981], inside the
  realized F1 MDE of 1.186 ATP.
- H5 supported: docking on minus off -9.712 ATP, adjusted CI [-11.750, -7.674], jam density
  0.787 vs 0.094.
- H2 supported at 2000 and 3000 um: finite PCr minus ATP-only +0.585 and +1.604.
- H3 supported as exploratory: shuttle 0.5 minus 0.2 in ALS-like +0.067.
- The original combination claim stays on record as unresolved. The primary goal is the H5
  stationary-pool mechanism.

## Fixed decisions

1. **Docs policy.** `README.md` is a reader-facing summary and may be rewritten. `RESULTS.md`,
   `VALIDATION.md`, `HYPOTHESES.md`, `METHODS.md`, and `CALIBRATION.md` keep all historical
   blocks and gain a current-record index and clear era labels. `.kilo/work/*.md` is strictly
   append-only.
2. **Rebaseline is descriptive, not confirmatory.** The current-model phase map uses seeds 1 to 10
   and is labeled calibration. It does not replace the v4 held-out claims.
3. **Phase map settings.** 9 x 9 STMN2 x SNPH grid, 10 replicates per cell, 120 s, seed 7,
   800 mitochondria, threshold 1.50, NMJ health threshold 0.50. This is 810 runs and matches the
   Phase 27 scale budget.
4. **PR #25.** Port its still-valid Phase 22 ledger entries, then close it as superseded. Do not
   rebase or merge the branch.
5. **Release version.** Tag `v0.2.0` to match `internal/version`. Do not invent a new version
   number for a docs and evidence release. Phase 29 bumps to `0.3.0`.
6. **Scientific program.** Phases 29 to 32 are staged: H5 core scope, falsification battery, H1
   threshold discovery and confirmation, then replication and calibration. Each phase has its own
   pre-registration and seed block. Details below.

## Phase 28: Closeout, current-model rebaseline, docs truth-up, release

Branch: `docs/phase28-model-truth-up`, from updated `main`. Tier: T2 for experiment orchestration
and docs, T1 for mechanical edits. No engine, biology, or dashboard behavior change.

### 28.1 Sync and close PR #25

- `git fetch origin`, `git checkout main`, `git pull --ff-only`. Confirm `main` contains the
  PR #30 merge commit.
- Run `bash scripts/verify.sh` on `main` before branching.
- Read PR #25. Port into `.kilo/plans/1796800000000-phase22-breakage-plan.md`:
  - Phase 22 ledger observed output: four breakage tests pass; calibration gate Healthy 13.48,
    ALS-like 10.91, Release 13.09, Dual rescue 15.41, 10/10 each; verify, smoke, and UAT ok.
  - "Merged as PR #24" closeout bullets in `.kilo/work/PLAN.md` and `.kilo/work/PROGRESS.md`.
  - The CALIBRATION.md correction that the four-scenario rerun is complete.
  - The README note that the pre-fix confirmation families are historical.
- Close PR #25 with a comment: superseded by PR #30 and the Phase 28 truth-up; the useful Phase 22
  ledger entries were ported.

Done when: `git rev-parse main origin/main` agree after fetch, and PR #25 is CLOSED with the
porting comment.

### 28.2 Frozen-model proof

- `bash scripts/golden_check.sh`.
- Record the commit, version, and golden status that the rebaseline runs used.

Done when: the golden gate is green immediately before the runs. If it fails, stop and root-cause;
do not run the rebaseline on an unfrozen model.

### 28.3 Run the current-model rebaseline

Start the server with saved-run storage:

```bash
go run ./cmd/als-sim -addr 127.0.0.1:8080 -data-dir data -log-level warn
```

Run the phase map through `POST /api/sweep`:

```bash
curl -sf -X POST http://127.0.0.1:8080/api/sweep \
  -H 'Content-Type: application/json' \
  -d '{"stmn2_min":0.05,"stmn2_max":0.95,"stmn2_steps":9,"snph_min":0.05,"snph_max":0.95,"snph_steps":9,"duration_s":120,"seed":7,"mito_count":800,"replicates":10,"threshold":1.5,"nmj_health_threshold":0.5}'
```

Poll `GET /api/sweep/{id}` until done. Export `GET /api/sweep/{id}/export.csv` and
`GET /api/sweep/{id}/runs.csv` into `output/phase28/` (gitignored).

Run the four-scenario key comparison (Healthy, ALS-like, Release the brake, Dual rescue) at 10
common seeds through the Live tab. The five-scenario table including STMN2 rescue with brake stays
sourced from the v4 record; do not fabricate a fifth arm from this four-arm run. Record the saved
run id and its raw CSV.

Record in the plan and trackers:

- run ids, wall time, seeds, thresholds, model version, and golden status;
- the 81-cell mean ATP and survival map;
- the 0.50 boundary per SNPH level with bootstrap 95% CI;
- whether the boundary is monotonic, and if not, label it grid-limited;
- the four-scenario means, paired effects, and survival counts from the Phase 28 run, with the
  five-scenario v4 block cited separately.

Do not compare these numbers to Phase 12c as if they were the same model. Label the older map as
historical.

Done when: the saved runs exist, CSVs are exported, and the tables are recorded in the docs.

### 28.4 Documentation reconciliation

| File | Required change |
|---|---|
| `README.md` | Lead with the v4 current claims table above. Replace the stale Phase 12c 10-seed table with the current table or move it under "Historical model records". Fix "Headline confirmation (v3, the only current claims)" to v4 current, with v1-v3 historical. Fix the scenario table Healthy anchor from 0.60 to 0.62. Add a banner over the Phase 12-21 experiment sections: those numbers belong to the model at that phase, not the docked model. Add the current-model phase map and boundary from 28.3. Add the missing Live observables: stationary fraction, break events and break fraction, activity state, docked count, demand stopped, glycolysis ATP, mean lactate. Fix the program status to cover Phases 1 to 28 and point to this plan. Fix the API list: remove the duplicate `POST /api/eda/ablation`; add the sensitivity global and Sobol routes, the confirmation and glycolysis latest and CSV/MD routes, and `GET /api/version`. Update Limits: v4 F1 uses 310 seeds, F2/F3/F5 use 10, phase maps use 10. |
| `RESULTS.md` | Add a top "Current claims" index pointing to the v4 section. Change the v3 heading from "current claims" to "historical". Append the Phase 28 current-model phase map and comparison as a new section. Keep v1-v4 separate. |
| `VALIDATION.md` | Add a top record index: current claims are v4 and the Phase 28 rebaseline; the Phase 12a-12c sections are historical. Add the Phase 28 phase map and comparison tables. Keep all old tables. |
| `METHODS.md` | Add v4 and Phase 28 method notes: 310-seed F1 block, 10-seed F2/F3/F5, power check, goal decision, H5. Fix the false v3-only-current statement. Update the inference family list to F1/F2/F3/F5. Change the threats row "Ten seeds per cell" to distinguish 310-seed F1 from 10-seed other families and phase maps. |
| `CALIBRATION.md` | Append a status correction: the four-scenario rerun in item 4 is complete (Phase 22 gate and v4). Record that the density deviation (0.50 vs 1.7 per lane per 10 um, 0.29x) remains open. |
| `HYPOTHESES.md` | Add a top "Current status" block: v4 is current; H1 unresolved, H2 supported, H3 exploratory supported, H5 supported; primary goal is H5. Do not rewrite the frozen amendments. |
| `.kilo/BIO_CONTEXT.md` | Change the dashboard contract from three views to the seven tabs. Add the missing calibration rows for `demand_stop_prob`, `demand_restart`, `demand_zone_um`, `pcr_shuttle`, `pcr_diffusion`, `pcr_capacity`, `pcr_decay`, `glycolysis_rate`, `glucose_supply`, `lactate_clearance`. Add the missing functional forms for demand halting, PCr shuttle and capacity, and glycolysis and lactate. Add the current H5 primary claim and the unresolved combination claim. Correct the evidence-class examples so they match `internal/bio/calibration.go`. |
| `AGENTS.md` | Add `internal/logging`, `internal/golden`, `internal/version`, `scripts/golden_check.sh`, and `.github/workflows/ci.yml` to the architecture and quality tables. Keep the existing commands. |

No em dashes. No fabricated numbers. Every new number must come from a saved run or the v4 record.

Done when: the stale phrases below return no hits outside explicitly labeled historical sections:

```bash
rg -n "v3, the only current claims|Only motor speeds carry a literature range|has three views|0\\.35 \\| 0\\.60" README.md internal/dashboard/web/index.html .kilo/BIO_CONTEXT.md METHODS.md
```

### 28.5 About tab truth-up

Edit `internal/dashboard/web/index.html` only.

- Plain language: keep the cable and battery explanation. Replace the combination-only question
  with the current finding: the parking brake is the dominant brake in the model; turning docking
  off in the ALS-like state raises distal ATP by 9.7 ATP; releasing the brake is the dominant
  rescue; restoring STMN2 while the brake stays engaged does not rescue; fixing both does not beat
  releasing the brake alone by a detectable margin at the current effect size.
- Technical: add mid-axon SNPH docking and `snph_dock_rate`, the stationary fraction, load-gated
  breakage, activity-dependent transport, and the optional PCr and glycolysis buffers. State that
  v4 is the current confirmation and H5 is the supported claim while H1 is unresolved.
- Biology list: add the stationary pool, activity signal, PCr shuttle, and glycolysis.
- Evidence classes: replace "Only motor speeds carry a literature range" with the correct list:
  `stmn2`, `snph_anchor`, motor speeds, `atp_diffusion`, `pcr_diffusion`, and the fission/fusion
  reference-informed cluster. Stress, PCr rate and capacity, glycolysis, activity, and demand are
  proxies.
- Tabs list: include the energy and confirmation panels under Explore and the saved-run kinds.
- Keep the model caveat and the version footer.

Done when: plain and technical copy both match the v4 record, and the UAT toggle still works.

### 28.6 Trackers

Append, never rewrite:

- `PROGRESS.md`: PR #30 merged, PRs #28 and #29 closed as stacked, Phase 28 start, rebaseline run
  ids and observed tables, docs truth-up, release tag.
- `PLAN.md`: Phase 28 plan link, deliverables, and observed output.
- `ISSUES.md`: resolve stale items (calibration values, browser check, sweep performance,
  sensitivity minima, baseline seed sensitivity), record the phase-boundary rebaseline result,
  keep the density deviation, H1 unresolved, per-cargo SNPH heterogeneity, and spatial docking
  gradient open, record PR #25 closed.
- `OPTIMIZATIONS.md`: 9 x 9 x 10 wall time and Step800 status.
- `SIMPLIFICATIONS.md` / `ABSTRACTIONS.md`: only if the docs work removes a duplicated source of
  truth, for example by pointing BIO_CONTEXT at `ParamSpecs` instead of copying rows.

Done when: every tracker has a dated Phase 28 section.

### 28.7 Gates, commit, Draft PR

- `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`, `go test -race ./... -count=1`,
  `CGO_ENABLED=0 go build ./...`.
- `bash scripts/verify.sh`, `bash scripts/dashboard_smoke.sh`, `bash scripts/dashboard_uat.sh`.
- `node --check internal/dashboard/web/app.js`.
- Commit `docs(program): truth-up the record to the docked model` and open a Draft PR with the
  verification ledger.

### 28.8 Release and repository About

After the PR merges:

```bash
git checkout main && git pull --ff-only
git tag -a v0.2.0 -m "ALS Axon Lab 0.2.0: docked model, confirmation v4, release hardening"
git push origin v0.2.0
gh release create v0.2.0 --title "ALS Axon Lab v0.2.0" --notes-file output/phase28/release-notes.md
```

Release notes must contain: the H5 supported claim, H1 unresolved, H2 supported, H3 exploratory,
the v4 seed block, the current phase map run id, and the gate results. No clinical claim.

Update the repository About:

```bash
gh repo edit --description "Deterministic Go simulator of axonal transport and distal NMJ ATP in ALS-like conditions" \
  --add-topic als --add-topic axon-transport --add-topic mitochondria --add-topic stmn2 --add-topic snph \
  --add-topic computational-biology --add-topic go --add-topic simulation
```

Done when: `gh release view v0.2.0` shows the release and `gh repo view --json description,repositoryTopics`
shows the updated fields.

## Scientific validation program: Phases 29 to 32

**Status 2026-12-09:** Phase 29 is complete (PR #33). Phase 30 to 32 below are paused and renumbered
to Phase 34 and later. The active plan is the Biological Assumptions, Data, and Validity Overhaul at
the end of this file.

Phase 29 starts after `v0.2.0` and after the demo. Phases 30 to 32 are gated: each one starts only
after the prior phase's decision log is committed, and each gets its own pre-registration commit
before any run. Phase 31 has two: discovery and confirmation. This program replaces the earlier
single 54-cell Phase 29 design.

Tier: T3 for the pre-registration, power, and decision rules; T2 for the scope-grid, dashboard,
and saved-run work; T1 for docs and trackers. No model change.

Why the design changed:

- Energy arms at the default 15 um demand zone are likely inert. PCr only matters in the 100 um
  parking desert, so energy must be tested in that context.
- The interaction MDE is about twice the main-effect MDE. A 64-seed block is needed for a roughly
  2.0 ATP interaction target; 32 seeds only supports a main-effect target.
- Confirmatory families must stay separate from exploratory surfaces. A staged program avoids
  mixing discovery and confirmation in one run.

Shared contract:

- Primary endpoint: mean distal ATP at the run duration.
- Docking on/off means mid-axon SNPH docking (`snph_dock_rate` 0.27 versus 0). Distal activity
  docking is unchanged unless a stage names it as an ablation.
- Secondary: jam density, stationary fraction, survival, and the ablation-specific observables.
- Analysis v2: Holm within a pre-declared family, adjusted intervals, zero-variance exclusion,
  MDE reported. A contrast inside its MDE is unresolved, not evidence of absence.
- Seed ledger: Phase 29 801-864; Phase 30 865-960; Phase 31 discovery 961-992 and confirmation
  993-1120; Phase 32 replication 1121-1312. No block overlaps v4 (401-710).
- Step cap: every job stays at or below `demoMaxSteps` 2500. If a builder would exceed it, split
  the job by stage; do not truncate.
- Evidence storage: saved runs live under `data/runs/` (gitignored); CSV and Markdown exports go to
  `output/phase29/` to `output/phase32/`; docs record the run id, wall time, seed block, and MDE.
- No model change after a stage's pre-registration commit. If a bug is found, stop and return to a
  model phase.

Program outcomes:

- H5 is either robust across the tested STMN2, length, energy, density, and duration conditions,
  or conditional with a named boundary.
- The falsification battery names any mechanism or context that removes the docking effect.
- H1 is either conditionally supported below a STMN2 threshold, or remains unresolved or
  falsified in the tested range.
- The replication phase either reproduces the H5 effect and H1 boundary on new seeds or reports a
  non-replication.

What would falsify H5:

- A docking-off minus on interval that includes zero in a condition and is above its MDE.
- An energy, density, duration, or ablation interaction that removes the effect.
- A replication that reverses the sign or misses the original interval by more than its MDE.
- A model bug or parameter change introduced after the pre-registration.

### Phase 29: H5 core scope (confirmatory)

Question: does the docking-off rescue persist across track integrity and axon length at the v4
reference condition?

Design:

- Docking `snph_dock_rate` 0 versus 0.27.
- STMN2 0.10, 0.35, 0.80.
- Length 1000, 2000, 3000 um.
- ALS-like brake (`snph_anchor` 0.95, `snph_release` 0.02) in every cell.
- ATP-only (PCr and glycolysis off), default 15 um demand zone, 800 mitochondria, 120 s.
- 18 cells x 64 seeds = 1152 runs, seeds 801-864.

Families:

- F6 STMN2 scope: docking off minus on at each STMN2 level, 2000 um (3 contrasts).
- F7 length interaction: docking effect at 1000 and 3000 um minus the 2000 um effect, STMN2 0.10
  (2 contrasts).
- F8 STMN2 interaction: docking effect at STMN2 0.10 and 0.80 minus the 0.35 effect, 2000 um
  (2 contrasts).

F6, F7, and F8 are separate families. Shared cells are intentional, and no cross-family pooled p
value or meta-claim is allowed.

Power and MDE:

- Main effect at n=64: about 1.4 ATP using the v4 F5 SD of 2.849.
- Interaction at n=64: about 2.0 ATP under the conservative independent-difference assumption.
- Pre-declare both targets. If the realized SD is larger, report the larger MDE and do not claim a
  sub-MDE interaction.

Decision table:

- F6 supported at all three STMN2 levels and F7/F8 not supported: H5 is robust in this scope.
- An interaction is supported: H5 is conditional. Name the condition and narrow the README claim.
- F6 fails at STMN2 0.80: track repair substitutes for brake release at high STMN2.
- F6 fails at 1000 or 3000 um: record the length boundary.
- F6 fails at 3000 um in ATP-only but recovers under PCr: hand the question to Phase 30A rather than
  calling it a length failure.

Run and record:

- Commit `HYPOTHESES.md` v5 alone before the run, with the seed block, family definitions, MDE
  targets, and decision table.
- Start the server and post the stage:
  `POST /api/eda/scope-grid` with
  `{"stage":"h5-core","seeds":64,"base_seed":801,"duration_s":120}`.
- Run golden, then the 1152-run job. Record run id, wall time, and step count.
- Append `RESULTS.md`, `VALIDATION.md`, `METHODS.md`, all six trackers, and update README/BIO_CONTEXT
  if the claim narrows.
- Bump to `0.3.0`, tag, and release after merge.

### Phase 30: Falsification battery

Pre-registration: commit a v6 amendment to `HYPOTHESES.md` with the four sub-experiments, families
F9 to F12, seeds 865-960, MDE targets, and fallback rules before any run. Each sub-experiment is a
separate job and a separate family. 30A, 30B, and 30C use seeds 865-928 (64); 30D uses seeds
929-960 (32).

30A Energy context:

- STMN2 0.10, ALS-like brake, 3000 um, parking desert (`demand_stop_prob` 0.30,
  `demand_zone_um` 100), 800 mitochondria, 120 s.
- Docking on/off x energy ATP-only / finite PCr (capacity 30, shuttle 1, decay 0.01) /
  glycolysis (`glycolysis_rate` 1.5).
- 6 cells x 64 = 384 runs.
- F9 energy interaction: docking effect under PCr minus ATP-only, and under glycolysis minus
  ATP-only (2). Target MDE 2.0.
- Decision: if an energy arm removes the docking effect, H5 is energy-conditional. If the effect
  persists in all three, H5 is robust to the energy context.

30B Density:

- STMN2 0.10, ALS-like brake, 2000 um, ATP-only, 120 s.
- Docking on/off x `mito_count` 800, 1600, 2720 (density 0.50, 1.00, 1.70 per lane per 10 um).
- 6 cells x 64 = 384 runs. The 2720 arm is the published-density target.
- F10 density interaction: docking effect at 1600 and 2720 minus the 800 effect (2). Target MDE
  2.0. If 2720 exceeds the wall-time budget, use 2400 and record 1.50 as the highest tested level;
  do not silently lower the claim.

30C Duration:

- Reference ALS-like, STMN2 0.10, 2000 um, ATP-only, 800 mitochondria.
- Docking on/off x duration 120 and 240 s.
- 4 cells x 64 = 256 runs.
- F11 duration interaction: docking effect at 240 minus 120 s (1). Target MDE 2.0.
- Decision: if the effect shrinks to inside the MDE by 240 s, record a time boundary.

30D Mechanism ablations (exploratory):

- Reference ALS-like, STMN2 0.10, 2000 um, ATP-only, 120 s.
- Docking on/off x ablation: none, no breakage (`break_threshold` 1000), no activity
  (`activity_stop_prob` 0), no stress damage (`stress_track_damage` 0, `stress_mito_damage` 0),
  no fission/fusion (`fission_rate` 0, `fusion_rate` 0).
- 10 cells x 32 = 320 runs.
- F12 docking effect in each ablation (4 exploratory contrasts). Report effect sizes and CIs; do
  not promote to a confirmation claim in this phase.
- Decision: if H5 disappears under one ablation, name that mechanism as a dependency. Do not
  remove the feature without a separate model phase.

### Phase 31: H1 threshold discovery and confirmation

Pre-registration v7a: commit the discovery design, the selection rule, and seeds 961-992 before the
discovery run. Pre-registration v7b: after discovery, commit the selected STMN2 levels, the
confirmation families, and seeds 993-1120 before the confirmation run. The selection rule must not
change between the two commits.

Discovery (exploratory, seeds 961-992, 32 each):

- STMN2 0.05, 0.10, 0.20, 0.35, 0.50, 0.65, 0.80, 0.95.
- Three brake arms at each STMN2: ALS-like (anchor 0.95, release 0.02), Release (anchor 0.05,
  release 0.80), Dual-like (anchor 0.20, release 0.40). STMN2 is set by the grid level in every arm;
  the preset's own STMN2 value is overridden.
- 2000 um, ATP-only, 800 mitochondria, 120 s.
- 8 x 3 x 32 = 768 runs.
- Primary discovery statistic: paired Dual-like minus Release at each STMN2, with a 95% interval.
- Selection rule, frozen before the run: choose the lowest STMN2 where the dual-minus-release
  interval excludes zero and the mean is at least 1.5 ATP. If no level qualifies, H1 is not
  supported in this range and the confirmation does not run.

Confirmation (seeds 993-1120, 128 each):

- Take the selected STMN2 and its two neighboring grid levels (3 levels). If the selected level is
  at 0.05 or 0.95, use the two levels on the available side instead. Run Dual-like and Release at
  each level, 2,000 um, ATP-only, 800 mitochondria, 120 s.
- Up to 3 levels x 2 arms x 128 = 768 runs.
- F13 H1 threshold confirmation: dual minus release at each level (2 or 3 contrasts, depending on
  the edge). Target MDE 1.0 ATP.
- Decision: if the selected level has an adjusted interval excluding zero above the MDE, H1 is
  conditionally supported below a STMN2 boundary. If not, H1 remains unresolved or is falsified
  in this range. Do not generalize beyond the tested levels.

### Phase 32: Replication and external calibration

Pre-registration: commit a v8 amendment with the replication seeds, the H5 and H1 replication
rules, and the calibration checks before any run.

Replication:

- Repeat Phase 29 Stage A on seeds 1121-1184 (64): 18 cells x 64 = 1152 runs.
- Repeat the Phase 31 confirmation on seeds 1185-1312 (128): up to 3 levels x 2 arms x 128 = 768
  runs.
- Re-run the 9 x 9 x 10 phase map on seeds 1-10 for calibration, 810 runs.
- F14 replication: the three Phase 29 STMN2 main effects, 64 seeds. H5 replicates if all three
  are positive with adjusted intervals excluding zero and the effect is not reversed.
- H1 boundary replicates if the confirmed level is within one grid step of the Phase 31 result.

External calibration checks:

- Healthy stationary fraction versus the published 0.62; the model records 0.615.
- ALS-like stationary fraction; docking-off stationary fraction.
- Motor speed regimes within the published 0.3 to 1.0 um/s band.
- Density 0.50 versus the published 1.7; Phase 30B is the causal test, this is the audit.
- If a calibration check fails, record it as a model limitation. Do not adjust parameters after
  the pre-registration; a parameter change requires a new model phase and a new golden gate.

### Scope-grid implementation

Build one reusable contrast-grid contract in `internal/dashboard/scopegrid.go`:

- `ScopeStage` enum: `h5-core`, `energy`, `density`, `duration`, `ablation`, `threshold-discovery`,
  `threshold-confirm`, `replication`.
- `ScopeGridRequest(stage, seeds, baseSeed, durationS) DemoRequest`.
- `ScopeCell`: stage, label, config, dock rate, STMN2, length, energy key, mito count, demand
  zone, duration, ablation, `sim.CellStats`, `EDAQuantiles`, verdict.
- `ScopeEffect`: family, label, A/B config, `PairedEffect` fields.
- `ScopeResult`: stage, seeds, runs, threshold, cells, effects, decisions, MDE.
- `SummarizeScope`: group by config, build paired effects between the declared A/B cells within a
  family, apply Holm, exclude zero-variance contrasts, and compute family MDE.
- CSV and Markdown writers with the full cell table and the effect table.

Run store:

- Add `RunKindScopeGrid`, `SavedRun.ScopeGrid`, `hashPayload` field, `contentHash` mapping,
  `summaryOf` case, `SaveScopeGrid`, and the `demo.go` finish and save dispatch.
- Bump `RunSchemaVersion` to 3 and migrate v1 and v2 records with `ScopeGrid` nil. Test that old
  records remain valid and no data is fabricated.

API and UI:

- `POST /api/eda/scope-grid` with a stage field; `GET /api/eda/scope-grid/latest`.
- `GET /api/runs/{id}/scope-grid.csv` and `.md`.
- Explore "Scope" chip and panel with a stage selector. Only implemented stages are shown; do not
  ship disabled or coming-soon stages.
- For `h5-core`, render a heatmap with x = STMN2, y = length, cell = docking-off minus on ATP,
  plus the cell table and effect table. For later stages, render the stage's primary contrast.
- Empty, loading, error, completed, saved-run, CSV, and Markdown states.
- Extend `demoResultSample` to fill `BreakFraction`, `ActivityState`, and `DockedCount` from
  `DemoResult`; the current function leaves them at zero. Add a test for the mapping.

Tests and mutation:

- Request shape: Stage A is 18 cells x 64 = 1152 steps.
- Cap: every stage builder stays at or below `demoMaxSteps` 2500; add `TestScopeGridFitsDemoCap`.
- Job: 18 cells, correct n, correct run label.
- Effects: F6/F7/F8 values from synthetic seeds; zero-variance exclusion.
- Store: schema v3 migration, save/load, content hash, summary count.
- CSV/Markdown headers and decision rows.
- UI: stage selector, start, progress, cancel, heatmap, table, CSV/MD, empty/loading/error.
- Mutation proofs: remove the A/B pair and watch the effect test fail; remove the zero-variance
  guard and watch the degenerate test fail.

Gates:

- `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...`,
  `CGO_ENABLED=0 go build ./...`.
- `bash scripts/golden_check.sh` before every evidence run.
- `bash scripts/verify.sh`, `bash scripts/dashboard_smoke.sh`, `bash scripts/dashboard_uat.sh`.
- CI must be green before merge.

### Program release order

1. Phase 29 branch `feat/phase29-h5-scope`: scope-grid infrastructure, Stage A, pre-registration,
   run, docs. Merge, tag `v0.3.0`, release.
2. Phase 30 branch `feat/phase30-falsification`: Stages B, pre-registration, four jobs, docs. Merge,
   tag `v0.3.1`, release.
3. Phase 31 branch `feat/phase31-h1-threshold`: Stage C discovery and confirmation, docs. Merge,
   tag `v0.4.0`, release.
4. Phase 32 branch `feat/phase32-replication`: replication and calibration audit. Merge, tag
   `v0.4.1`, release.

Each phase gets a new pre-registration commit before its first run. A phase that finds a model bug
stops and returns to a model phase; it does not patch the model inside the analysis branch.

### Program verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Phase 29 pre-registration | `git log -1 --format=%H -- HYPOTHESES.md` | v5 commit before run | TODO |
| Phase 30 pre-registration | `git log -1 --format=%H -- HYPOTHESES.md` | v6 commit before 30A | TODO |
| Phase 31 discovery pre-registration | `git log -1 --format=%H -- HYPOTHESES.md` | v7a before discovery | TODO |
| Phase 31 confirmation pre-registration | `git log -1 --format=%H -- HYPOTHESES.md` | v7b before confirmation | TODO |
| Phase 32 pre-registration | `git log -1 --format=%H -- HYPOTHESES.md` | v8 before replication | TODO |
| Scope request shape | `go test ./internal/dashboard -run TestScopeGridRequestShape` | 18 cells x 64 | pass |
| Scope job | `go test ./internal/dashboard -run TestScopeGridJob` | 18 cells, 16 effects, 3 MDE | pass |
| Scope effects | `go test ./internal/dashboard -run 'TestScopeGridJob|TestScopeOutcome'` | F6/F7/F8 and zero-variance | pass |
| Store migration | `go test ./internal/dashboard -run 'TestRunStoreMigratesV2ScopeGridNil|TestScopeGridSavedAndExported'` | v3 migration, saved run | pass |
| CSV and report | `go test ./internal/dashboard -run TestScopeGridSavedAndExported` | headers and rows | pass |
| Phase 29 run | 1152-run job | run id, wall time, seed block 801-864 | `scope-grid-1796775359618345780-demo-1`, 233 s, seeds 801-864 |
| Golden | `bash scripts/golden_check.sh` | ok before run | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | TODO |
| Phase 29 release | `gh release view v0.3.0` | release with scope decision | TODO |
| Phase 30 gates | four jobs plus verify/smoke/UAT | all green; decision log | TODO |
| Phase 31 gates | discovery and confirmation plus verify/smoke/UAT | all green; boundary decision | TODO |
| Phase 32 gates | replication and calibration plus verify/smoke/UAT | all green; replication decision | TODO |

### Program risks

- **Multiple testing.** Each family is pre-declared and Holm-corrected. Do not add post hoc
  contrasts to a family.
- **Interaction power.** If the realized interaction MDE is larger than the target, report it and
  do not claim a smaller effect.
- **Energy arms are inert.** The parking desert is the only context where PCr is expected to
  matter; a null energy interaction is a result, not a failed run.
- **Density runtime.** The 2720-mitochondria arm is heavier. If a two-seed pilot exceeds the
  wall-time budget, use 2400 and record 1.50 as the highest tested density.
- **H1 discovery HARKing.** Freeze the selection rule before the discovery run. The confirmation
  uses new seeds and the same rule.
- **No model changes after pre-registration.** A bug stops the phase.
- **No clinical claims.** Every result is a model observation with a seed block and an MDE.

## Target files

| Path | Phase | Change |
|---|---|---|
| `.kilo/plans/1796800000000-phase22-breakage-plan.md` | 28 | Port the PR #25 observed ledger. |
| `.kilo/work/PLAN.md`, `PROGRESS.md`, `ISSUES.md`, `OPTIMIZATIONS.md` | 28 | Append closeout, rebaseline, docs, release. |
| `README.md` | 28, 29 to 32 | Current claims, phase map, About-level copy, status, API, limits, program results. |
| `RESULTS.md`, `VALIDATION.md`, `METHODS.md`, `CALIBRATION.md`, `HYPOTHESES.md` | 28, 29 to 32 | Current index, v4 methods, Phase 28 rebaseline, v5 pre-registration, each phase's decision log. |
| `.kilo/BIO_CONTEXT.md` | 28, 29 to 32 | Seven-view dashboard contract, parameter rows, functional forms, current claim. |
| `AGENTS.md` | 28 | Architecture and quality table additions. |
| `internal/dashboard/web/index.html` | 28, 29 to 32 | About truth-up, Scope panel and stage selector. |
| `internal/dashboard/web/app.js`, `styles.css` | 29 to 32 | Scope panel rendering, heatmaps, tables, states. |
| `internal/dashboard/scopegrid.go`, `scopegrid_test.go` | 29 to 32 | Reusable contrast grid, stage builders, effects, CSV, Markdown. |
| `internal/dashboard/runstore.go`, `runstore_test.go` | 29 | Run kind, schema v3 migration. |
| `internal/dashboard/demo.go`, `api.go`, `server.go` | 29 to 32 | Sample mapping, finish/save dispatch, stage routes and exports. |
| `scripts/dashboard_smoke.sh`, `scripts/dashboard_uat.cjs` | 29 to 32 | Scope coverage for each stage. |
| `internal/version/version.go`, `Makefile` | 29 to 32 | Version bumps and release tags. |

## Verification ledger

Rows start as TODO and must hold observed output before the phase is called done.

### Phase 28

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Main synced | `git rev-parse main origin/main` | same commit after fetch | `b798534` on both after fetch |
| PR #25 closed | `gh pr view 25 --json state` | `CLOSED` with porting comment | `CLOSED` with porting comment |
| Frozen model | `bash scripts/golden_check.sh` | ok before runs | `ok` (2.061s) |
| 9 x 9 x 10 phase map | `POST /api/sweep` with 28.3 body | 810 runs; run id; wall time recorded | 810 runs, 56 s, `sweep-1796769384231764937-sweep-1` |
| Current comparison | Live key comparison, 10 seeds | 4 scenario means and paired effects recorded; v4 cited for the fifth arm | 9 s, `comparison-1796769780748485452-demo-1`; Healthy 4.504, ALS 0.843, Release 15.669, Dual 17.178 |
| Boundary | sweep export | 9 SNPH rows with bootstrap 95% CI | only SNPH 0.95 crosses at STMN2 0.50, CI 0.05 to 0.69 |
| Stale docs gone | `rg` command in 28.4 | no hits outside labeled historical text | no hits |
| About copy | UAT About toggle | plain and technical match v4 | UAT ok |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | `verify: ok` |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | `dashboard smoke: ok` |
| Browser UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok`, no console errors | `dashboard uat: ok` |
| Release | `gh release view v0.2.0` | release exists with notes | `v0.2.0` published 2026-12-08 |
| Repo About | `gh repo view --json description,repositoryTopics` | updated description and topics | topics set: als, amyotrophic-lateral-sclerosis, axon-transport, mitochondria, stmn2, snph, computational-biology, go, simulation |

### Phase 29 to 32

Use the program verification ledger above. It is the single ledger for the scientific program. Do
not keep a second copy here.

## UAT states to check

- About tab: plain and technical toggle, H5 primary claim, H1 unresolved, no stale combination-only
  copy, version in footer.
- Live tab: stationary fraction, break events, activity state, docked count, demand stopped,
  glycolysis ATP, and mean lactate cards render and update.
- Config and sweep: the current 9 x 9 x 10 run completes; heatmap mean and survival modes; boundary
  table with intervals; summary and per-run CSV.
- Explore Scope panel: empty, loading, error, and completed states; stage selector; H5 core
  heatmap (STMN2 x length, docking effect); cell and effect tables; CSV and Markdown; cancel.
  Later stages add their own primary contrast, not dead or coming-soon options.
- Mobile 390 x 844: no overflow or clipped cards.
- Keyboard: tabs, About toggle, Scope controls reachable by Tab with a visible focus ring.
- No browser console errors.

## Failure modes and stop conditions

- **Golden fails before the rebaseline.** Stop. Do not record numbers from an unfrozen model.
- **Phase map contains NaN or Inf.** Stop and root-cause before writing tables.
- **Boundary is non-monotonic.** Record it as grid-limited. Do not smooth or force it.
- **PR #25 has unique content not ported.** Port it before closing.
- **A docs number has no saved run or v4 source.** Remove it or mark it historical. Never invent.
- **The release tag already exists.** Stop and report; do not force-push or move a tag.
- **Phase 29 pre-registration is edited after a run.** Invalidate the run and restart from a clean
  pre-registration commit.
- **Phase 29 cannot reach the pre-declared MDE inside 2500 steps.** Reduce axes by the pre-declared
  rule or declare the test underpowered. Do not claim a sub-MDE effect.
- **Any model change after the v5 pre-registration.** Stop and return to a model phase. The
  pre-registration and golden are invalidated.

## Out of scope

- Re-testing the frozen v1 to v4 blocks. Phase 31 tests a new threshold hypothesis on new seeds.
- Per-cargo SNPH heterogeneity and spatial docking gradients. These are later candidates.
- New engine mechanisms, new observables beyond the scope cells, or parameter retuning.
- Clinical claims, patient data, cloud deployment, auth, and GPU work.
- Rewriting or pooling the v1 to v4 confirmation blocks.

## Open questions with defaults

1. Structural scope: change track integrity, STMN2 recovery, density, and fission/fusion in one
   validity program. Default: yes, staged in Phases 31 and 32.
2. STMN2 role: make recovery primary and keep the basal catastrophe effect weak. Default: yes,
   because the baseline literature conflicts and the recovery phenotype is consistent.
3. Density default: 2720 for 8 lanes and 2000 um, with a 2400 fallback if performance fails.
   Default: yes.
4. ATP units: keep model units and validate normalized behavior only. Default: yes.
5. Old grids: pause Phase 30A to 32 until confirmation v6 exists. Default: yes.
6. Recovery horizon: 600 s for the injury assay, separate from the 120 s transport runs. Default:
   yes.
7. Confirmation v6 seed block: new block starting at 2001, pre-registered before the run. Default:
   yes.

## Merge order

1. Phase 28 docs and rebaseline. Merged, `v0.2.0` tagged.
2. Demo readiness. Merged as PR #32.
3. Phase 29 H5 core scope. Done, PR #33; tag `v0.3.0` after merge.
4. Phase 30 validity foundation. Merge, tag `v0.3.1`.
5. Phase 31 track integrity and STMN2 recovery. Merge, tag `v0.3.2`.
6. Phase 32 density, fission/fusion, and units. Merge, tag `v0.3.3`.
7. Phase 33 confirmation v6 and external validation. Merge, tag `v0.4.0`.
8. Old Phase 34 grids resume after the validity program.

## Phase 28.9 Demo Readiness 2026-12-08

Scope: make the live demo truthful and rehearsed. Phase 29 is out of scope for this section.

### Observed baseline

- PR #31 merged at 2026-12-08T23:07:03Z as `a78b396`. Local `main` is still `b798534`; the local
  branch `docs/phase28-model-truth-up` is clean but three commits ahead of local main and already
  merged through PR #31.
- No tag and no GitHub release exist. `internal/version/version.go` is `0.2.0`.
- Five stale `als-sim` servers are running on ports 8080 to 8084. They must be stopped before the
  demo so the audience sees one current server.
- The demo copy contradicts the current claims:
  - `internal/dashboard/web/index.html:54` says the project goal is combination beats single
    intervention.
  - `internal/dashboard/web/app.js:1281` calls Healthy the baseline for the goal test.
  - `internal/dashboard/web/app.js:1296` frames dual rescue as a combination test without the
    unresolved caveat.
  - `internal/dashboard/web/app.js:1629-1630` hardcodes "the combination beat the single
    intervention" when the dual point estimate is larger than release. This is false at v4: dual
    minus release is +0.309 ATP inside the 1.186 MDE.
  - `README.md` demo step 4 says restoring STMN2 and releasing the brake together repairs tracks
    and improves delivery, which reads as a combination win.
- The demo comparison currently uses 5 seeds (`DEMO_SEEDS = 5`). A 5-seed sample can overstate the
  dual minus release difference. The recorded 10-seed comparison gives dual minus release about
  +1.51 ATP with a wide interval that crosses zero, which matches the v4 "unresolved" decision.

### Fixed decisions

1. **Demo seed count is 10.** Change `DEMO_SEEDS` to 10 so the demo matches the Validation
   comparison and gives a stable interval. Runtime is about 9 s for 40 runs.
2. **Add the direct paired effect.** `summarizeDemo` gains
   `Dual rescue - Release the brake` with `a = dual-rescue`, `b = stmn2-loss-snph-release`. The
   takeaway must use this direct contrast, not infer it from two ALS-like contrasts.
3. **No combination win language.** The takeaway says the difference is unresolved when the
   dual-minus-release interval crosses zero, and labels a sample difference as an illustration
   even when the interval excludes zero. The held-out v4 block remains the claim.
4. **H5 framing.** The story is: the brake dominates; releasing it is the dominant rescue; dual
   rescue does not add a detectable amount over release alone at the current effect size.
5. **Release after the demo fix.** Merge the demo fix, then tag `v0.2.0` on that main commit. This
   replaces the earlier tag timing in the merge order above.
6. **Phase 29 is out of scope.** Do not start the H5 scope grid before the demo.

### Tasks

#### 28.9.1 Sync and clean the environment

- `git fetch origin`, `git checkout main`, `git pull --ff-only`, confirm `main` is `a78b396` or later.
- Delete the merged local branch `docs/phase28-model-truth-up` if it is fully contained in main.
- Stop the five stale servers on 8080 to 8084. Start no more than one server at a time during the
  demo rehearsal.
- Run `bash scripts/golden_check.sh` and `bash scripts/verify.sh` on synced main.

Done when: one main commit, no stale server, golden and verify green.

#### 28.9.2 Demo copy and paired effect

Target files:

| File | Change |
|---|---|
| `internal/dashboard/demo.go` | Add the `Dual rescue - Release the brake` pair to `summarizeDemo`. |
| `internal/dashboard/web/app.js` | `DEMO_SEEDS = 10`; update all four narrations; use the direct dual-minus-release pair in `setDemoStep` evidence and `buildTakeaway`; remove the hardcoded combination win. |
| `internal/dashboard/web/index.html` | Change line 52 to 10 seeds, line 54 to the H5 framing, and line 63 to the new step 1 narration. |
| `README.md` | Rewrite "A five-minute demo" for 10 seeds and the H5 framing. Add a "do not say" guardrail. |
| `scripts/dashboard_uat.cjs` | Update seed-count expectations and assert the takeaway has the direct comparison and no combination win. |

Required takeaway behavior:

- Keep the observed rows summary, survival counts, and release-minus-ALS-like effect.
- Add dual minus ALS-like as supporting context.
- Add dual minus release as the deciding context:
  - If its 95% CI excludes zero: state the sample difference and add that the v4 held-out block
    treats the combination as unresolved because the effect is inside its MDE.
  - If its 95% CI crosses zero: state that the demo does not resolve the combination question and
    that v4 also records it as unresolved.
- Never emit "combination beat" or "beats single intervention".

Required narration rewrite:

1. Healthy: healthy tracks, moderate brake, baseline distal ATP.
2. ALS-like: low STMN2, high anchoring, parked pool, jam, distal ATP under pressure.
3. Release the brake: low STMN2, weak anchoring, fast release, cargo moves, distal ATP recovers.
4. Dual rescue: STMN2 restored and brake released. Ask whether dual adds over release alone. Point
   at the direct paired effect, not at two ALS-like contrasts.

Done when: the live copy, README, and takeaway all tell the same H5 story.

#### 28.9.3 Tests and mutation proof

- Add a Go test for `summarizeDemo` with synthetic four-scenario results. Assert the paired list
  contains `Dual rescue - Release the brake`, with the correct `a` and `b`, and that its mean diff
  is dual minus release.
- Extend `scripts/dashboard_uat.cjs`:
  - guided labels remain Healthy, ALS-like, Release the brake, Dual rescue;
  - key comparison shows n = 10;
  - `#takeaway` contains the direct dual-minus-release text;
  - `#takeaway` does not match `/combination beat|beats single intervention/i`;
  - no console errors.
- Mutation proof: remove the new pair from `summarizeDemo`, run the Go test, watch it fail, restore,
  watch it pass. For the copy guard, temporarily restore the old takeaway string, run the UAT
  assertion, watch it fail, restore.

Done when: the Go test and UAT assertion fail on the old behavior and pass on the new behavior.

#### 28.9.4 Demo rehearsal

- Start one server:
  `go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work -data-dir data`
- Pre-run the 10-seed key comparison and a 5 x 5 x 5 phase map; confirm both save and export.
- Run two full click-throughs with a timer. Capture screenshots to `output/demo/`.
- Verify the About plain and technical copy, the stationary fraction card, the jam density card, and
  the Validation v4 block.
- Check a 390 x 844 viewport and keyboard focus on the demo buttons.

Demo script:

| Time | Action | Point to say |
|---|---|---|
| 0:00 | Live tab | Distal ATP, track integrity, jam density, stationary fraction. The brake creates the pool. |
| 0:30 | Start demo | Four 120 s runs, 10-seed comparison next. |
| 0:35 | Step 1 Healthy | Tracks healthy, moderate brake, ATP above threshold. |
| 0:55 | Step 2 ALS-like | Low STMN2, strong brake, parked pool, high jam, ATP collapse. |
| 1:15 | Step 3 Release the brake | Weak brake, cargo moves, ATP recovers. This is the dominant rescue. |
| 1:35 | Step 4 Dual rescue | Tracks repaired and brake released. The direct dual-minus-release effect decides whether dual adds. |
| 2:00 | Run key comparison | 10-seed means, intervals, survival. Read the takeaway. Say the combination question is unresolved at this sample and in v4. |
| 3:00 | Open phase map | 5 x 5 x 5 for speed, mean and survival, boundary table. Note the 9 x 9 x 10 Phase 28 map is in Validation. |
| 4:00 | Validation | Calibration classes, v4 block, H5 supported, H1 unresolved. |
| 4:30 | About | One sentence on the model caveat. |

Guardrails:

- Say "model observation, not validated biology" at least once.
- Say "H5 supported" and "H1 unresolved" in the same breath.
- Do not say the combination wins, is better, or is the goal.
- Do not mix the 10-seed demo interval with the 310-seed v4 claim.
- Call the phase boundary grid-limited.

Done when: two rehearsals finish under six minutes with no console error and the screenshots exist.

#### 28.9.5 Release

- Commit `fix(dashboard): align the guided demo with H5`.
- Open a Draft PR with the verification ledger, merge after review, then:
  - `git tag -a v0.2.0 -m "ALS Axon Lab 0.2.0: docked model, v4, demo readiness"`
  - `git push origin v0.2.0`
  - `gh release create v0.2.0` using the updated `output/phase28/release-notes.md`
  - update the repository About description and topics.
- Update all six trackers with the demo fix, gates, PR, tag, and rehearsal result.

Done when: `gh release view v0.2.0` shows the release and the demo branch is merged.

### Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Main synced | `git rev-parse main origin/main` | `a78b396` or later on both | `a78b396` on both after fetch |
| Stale servers gone | `ss -ltnp` or `/proc` scan | no listeners on 8081 to 8084 | no listeners on 8080 to 8084 |
| Golden | `bash scripts/golden_check.sh` | ok | `ok` (2.005s) |
| Direct pair test | `go test ./internal/dashboard -run TestDemoSummariesIncludeDualMinusRelease -v` | pass | pass |
| Mutation proof | remove pair, run direct pair test | fail, then pass after restore | FAIL `dual-minus-release pair missing`, then PASS |
| Copy guard | `bash scripts/dashboard_uat.sh` | takeaway has direct pair, no combination win, n=10 | `dashboard uat: ok` |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | `verify: ok` |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | `dashboard smoke: ok` |
| UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | `dashboard uat: ok` |
| JS syntax | `node --check internal/dashboard/web/app.js` | ok | ok |
| Rehearsal | two timed click-throughs | under 6 min, screenshots in `output/demo/` | two UAT click-throughs; second 162 s; screenshots copied |
| CI | `gh pr checks` | verify pass, GitGuardian pass | verify pass 2m6s and 2m36s; GitGuardian pass |
| Release | `gh release view v0.2.0` | release exists | `v0.2.0` published 2026-12-08 |
| Repo About | `gh repo view --json description,repositoryTopics` | updated | topics set |

### Risks and stop conditions

- **The demo still says combination wins anywhere.** Stop and fix before rehearsal.
- **The 10-seed comparison makes dual look better.** Report the interval and say it is unresolved;
  do not upgrade the claim from one demo sample.
- **Port 8080 is occupied.** Stop the stale server first; do not kill unrelated processes.
- **UAT uses the old 5-seed string.** Update the assertion with the copy; do not weaken it.
- **Release tag already exists.** Stop and report; do not move a tag.
- **No browser available for rehearsal.** Mark the rehearsal un-runnable and do not claim a clean
  click-through.

### Out of scope (for demo readiness)

- The scientific program was out of scope for demo readiness. It is now the active work in the
  section above.
- Engine, biology, or parameter changes.
- New dashboard features beyond the demo copy and paired effect.
- Clinical claims and patient data.

## Biological Assumptions, Data, and Validity Overhaul (Phase 30 to 33, 2026-12-09)

Status: new direction after Phase 29. This supersedes the old Phase 30 to 32 grid designs, which
are paused and renumbered to Phase 34 and later. The H5 Phase 29 result is current only for the
current model; any model change invalidates it and requires a new confirmation.

### What Phase 29 exposed

- STMN2 0.10 versus 0.80 changed mean track integrity only from 0.976 to 0.985 and did not change
  distal ATP. The STMN2 axis is structurally weak.
- The current `updateTracks` code applies catastrophe only when a bin load is at or above
  `break_threshold`. Unloaded bins therefore never accumulate damage, and STMN2 loss is nearly
  inert. This is a structural assumption, not a calibration miss.
- The current law `kCat = track_catastrophe * (1 + 2 * (1 - stmn2))` treats STMN2 as a basal
  catastrophe promoter. Recent work instead supports a recovery and resilience role: STMN2
  depletion impairs microtubule recovery after nocodazole washout or local severing, while the
  direction of basal microtubule stability is uncertain and may even increase polymerization.
- Mitochondrial density is 0.50 per lane per 10 um against 1.7 +/- 0.4 published, a 0.29x
  deviation.
- Phase 29 held `mito_count` fixed at 800 while changing length, so density was 1.0 at 1000 um,
  0.50 at 2000 um, and 0.33 at 3000 um. The observed length effect is confounded with density. It
  cannot be interpreted as a pure length effect until density is held constant.
- Fission and fusion attempts produce 430 to 485 fusion events per 120 s at 800 mitochondria,
  far above published per-organelle frequencies.
- ATP production is bookkeeping. Absolute ATP units are not comparable to measured concentration
  or flux and must not be presented as such.

### Fixed decisions

1. **Change the model, not only the parameters.** Correct the track integrity structure, the
   STMN2 role, the mitochondrial density default, and the fission/fusion event rates.
2. **Separate basal and recovery phenotypes.** The model must distinguish baseline microtubule
   stability from recovery after acute injury. H1 is tested under recovery, not only at baseline.
3. **All prior claims become historical after the model change.** Re-run a new confirmation v6 on
   new seeds. Do not carry v4 or Phase 29 claims forward.
4. **Unit contract.** ATP remains a model unit. Claims use normalized ATP, survival, and relative
   effects. No absolute concentration or clinical claim without a conversion backed by data.
5. **Calibration and validation are separate.** Calibration uses seeds 1 to 10. Validation uses a
   new held-out block. Confirmation v6 uses a later block. No tuning on validation or confirmation
   seeds.
6. **Dashboard-first parity.** Every new parameter, observable, and recovery preset is exposed in
   the dashboard in the same phase.
7. **Pause the old grids.** Phase 30A to 32 grids are frozen until the validity program passes and
   confirmation v6 exists.

### Phase 30: Validity foundation, no simulation-model change

Deliverables:

1. `ASSUMPTIONS.md`: one row per biological assumption with the parameter or mechanism, units,
   evidence class, source, model role, validation target, sensitivity status, and whether the
   assumption is structural or a proxy. This is the assumption register, not a new claim.
2. Unit contract in `ASSUMPTIONS.md` and README: ATP is a model unit; diffusion and geometry units
   are explicit; no absolute ATP concentration claim.
3. `internal/bio/testdata/validation_targets.csv` with columns:
   `id,phenotype,condition,metric,value,min,max,unit,source,doi,evidence_class,notes`.
   The file is tracked and embedded with `//go:embed`; do not put it under the gitignored `data/`.
4. `internal/bio/validation_targets.go` with typed targets, `//go:embed` of the CSV, and
   `ValidationTargets()`.
5. Validation tab data source: `GET /api/validation` returns the target rows. The table displays
   phenotype, condition, target, unit, source, and status. Until a validation run exists, observed
   cells show `not measured`, never a fabricated value.
6. `MODEL_CARD.md`: intended use, scale, units, assumptions, validation status, limitations, and
   data provenance. Link it from README and About.
7. Tests that every target has a source, unit, range, and non-empty phenotype.
8. Correct the Phase 29 wording in README, RESULTS, and BIO_CONTEXT: the length difference is
   confounded with density because `mito_count` was fixed. Mark the length effect as provisional
   until the constant-density rerun.

Initial target rows:

| Phenotype | Condition | Target | Source |
|---|---|---|---|
| Mitochondrial density | Healthy axon | 1.7 +/- 0.4 per lane per 10 um | Kang 2008 Cell 132:762-773 |
| Motile fraction | Healthy | 38 +/- 16% | Kang 2008 |
| Motile fraction | SNPH deletion or low anchor | 76 +/- 20% | Kang 2008 |
| Motile velocity | Healthy | 0.5 +/- 0.4 um/s | Kang 2008 |
| Fission/fusion event rate | Healthy | 0.02 to 0.1 events per mitochondrion per minute | Safiulina and Kaasik 2013; Twig 2008; Yu 2016 |
| ATP diffusion | Model | 52 to 120 um^2/s | Vendelin 2008; de Graaf 2000 |
| PCr diffusion | Model | about 640 um^2/s | de Graaf 2000 |
| STMN2 depletion | TDP-43 or ASO | 50 to 85% mRNA reduction | Klim 2019; Melamed 2019 |
| STMN2 recovery | After nocodazole or severing | Depletion slows recovery; baseline direction uncertain | PNAS 2025; bioRxiv 2026 (preprint); Nature Neurosci 2023 |

The STMN2 baseline and recovery rows are directional targets. Do not invent a numerical
half-time. The recovery target is relative: low STMN2 must recover more slowly than high STMN2 by
a pre-declared margin, measured in the new recovery assay.

### Phase 31: Track integrity and STMN2 structural correction

Model changes:

- Apply baseline integrity dynamics to every lane bin, not only loaded bins:
  `integrity += dt * (repair * (1 - integrity) - catastrophe * integrity)`.
- Keep basal catastrophe and basal repair weak and largely STMN2-independent, so STMN2 loss does
  not collapse unloaded tracks by itself. The default `stmn2_catastrophe_gain` is 0 at baseline
  and may rise only under injury or stress, never 2.0.
- Make recovery repair strongly STMN2-dependent only below a recovery threshold:
  `kRep = track_repair * (0.2 + 0.8 * stmn2)` when `integrity < recovery_integrity`, otherwise
  `kRep = track_repair`. This separates baseline stability from recovery capacity.
- Make breakage a consequence of low integrity plus load: a bin can break only when its integrity
  is below a new `break_integrity` proxy and its load meets `break_threshold`. The break hazard
  scales with `(1 - integrity) * (load / threshold)^2`.
- Add an acute injury assay, not a new molecular species. Parameters:
  `injury_time_s`, `injury_duration_s`, `injury_severity`, applied to a mid-axon segment.
  The assay measures recovery half-time, residual integrity, and recovered fraction.
- Add a `Nocodazole recovery` preset: low versus high STMN2, same injury, 600 s horizon. This is
  the first test that can separate STMN2 recovery from basal stability.
- Add an injury observable and CSV fields: `recovery_half_time_s`, `residual_integrity`,
  `recovered_fraction`, and `mean_integrity`.
- Add dashboard controls for the injury parameters and the recovery preset, with a recovery chart
  and seed table. No CLI-only feature.

Calibration and validation:

- Calibration seeds 1 to 10. Validation seeds 1201 to 1260.
- Directional acceptance: low STMN2 recovers more slowly than high STMN2 by at least 25% in
  recovery half-time, and the injury produces a measurable integrity drop in both arms.
- Baseline acceptance: no requirement that low STMN2 collapses baseline integrity, because the
  published baseline evidence is conflicting.
- If the recovery difference cannot be produced without collapsing baseline ATP, record that the
  model cannot separate the two phenotypes and stop; do not tune to a hidden target.
- Golden rebase is deliberate and recorded. Old fingerprints are retained in the ledger.

### Phase 32: Density, organelle dynamics, and units

- Set the default mitochondrial count to 2720 for 8 lanes and 2000 um, which is 1.7 per lane per
  10 um. Add a validation test that computes density from `mito_count`, `lanes`, and `axon_length`.
- When a run changes length, scale `mito_count` with length to hold density constant, or record
  density as a separate factor. Do not repeat the Phase 29 confound. The length-scope rerun must
  hold density at 1.7 per lane per 10 um at 1000, 2000, and 3000 um.
- Keep 2720 as the default only if the performance gate passes. If it fails, use 2400 (1.5) and
  record 1.5 as the highest tested density; do not silently lower the claim.
- Re-calibrate docking, release, and demand stopping at the new density. The stationary and motile
  fractions must stay within the Kang 2008 ranges.
- Correct fission and fusion event rates to the published per-organelle range. Either lower the
  attempt rates or reinterpret them as per-organelle hazards. Validate event counts per
  mitochondrion per minute, not only event totals.
- Re-calibrate size-dependent ATP output and the population cap after the rate change.
- Keep ATP as a model unit. Add a unit contract test that no documented claim uses an absolute ATP
  concentration.
- Golden rebase is deliberate and recorded.

### Phase 33: Recalibration, confirmation v6, and external validation

- Calibration seeds 1 to 10. Validation seeds 1201 to 1260. Confirmation v6 uses a new block,
  starting at 2001; the exact block is pre-registered before the run.
- Re-run the H5 core scope and the H1 threshold discovery and confirmation under the corrected
  model. Do not reuse the Phase 29 seeds or claims as confirmation.
- Run the validation panel: density, motile fraction, velocity, fission/fusion rate, STMN2
  recovery, ATP buffer behavior, and the phase map. Observed values come from a saved
  validation-panel run and its CSV, never from hand-entered numbers.
- Add a model comparison: corrected recovery model versus a no-recovery variant, docking on and
  off, and breakage on and off. Report out-of-sample differences.
- Update README, About, RESULTS, VALIDATION, METHODS, HYPOTHESES v6, CALIBRATION, BIO_CONTEXT, and
  all six trackers. Old v1 to v4 and Phase 29 blocks stay historical.
- Release as `v0.4.0` after merge. Resume the old Phase 34 grids only after this release.

### Target files

| Path | Phase | Change |
|---|---|---|
| `ASSUMPTIONS.md` | 30 | Assumption register and unit contract. |
| `MODEL_CARD.md` | 30 | Intended use, scale, assumptions, validation status, limitations. |
| `internal/bio/testdata/validation_targets.csv` | 30 | Published phenotypes, ranges, sources, units, embedded. |
| `internal/bio/validation_targets.go`, `validation_targets_test.go` | 30 | Typed targets and tests. |
| `internal/dashboard/api.go`, `server.go` | 30 | `GET /api/validation`, target rows. |
| `internal/dashboard/web/index.html`, `app.js` | 30, 31, 33 | Validation target table, injury controls, recovery chart. |
| `internal/bio/params.go`, `calibration.go` | 31, 32 | Injury, recovery, density, fission/fusion, unit metadata. |
| `internal/bio/step.go`, `module.go` | 31, 32 | Track integrity dynamics, injury window, density, event rates, observables. |
| `internal/engine/state.go` | 31 | Injury and recovery state, no per-entity pointers. |
| `scripts/dashboard_smoke.sh`, `dashboard_uat.cjs` | 30, 31, 33 | Validation and recovery coverage. |
| `scripts/validation_check.sh`, `Makefile` | 33 | Fixed validation panel and observed-vs-target report. |
| `README.md`, `RESULTS.md`, `VALIDATION.md`, `METHODS.md`, `HYPOTHESES.md`, `CALIBRATION.md`, `.kilo/BIO_CONTEXT.md` | 30 to 33 | Assumption and target record, recovery methods, v6 claims. |
| `internal/version/version.go`, `Makefile` | 33 | Bump to 0.4.0. |

### Verification ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Assumption register | `rg -n "TODO|TBD" ASSUMPTIONS.md` | no placeholders | no hits |
| Target schema | `go test ./internal/bio -run TestValidationTargets` | every target has source and unit | pass |
| Density | `go test ./internal/bio -run TestDefaultDensity` | 1.7 +/- 0.4 per lane per 10 um | TODO Phase 32 |
| Recovery direction | `go test ./internal/bio -run TestSTMN2Recovery` | low STMN2 slower than high | TODO Phase 31 |
| Fission/fusion rate | `go test ./internal/bio -run TestFissionFusionRate` | within published per-organelle range | TODO Phase 32 |
| Determinism | `go test ./internal/engine -run TestDeterminism` | identical signatures | pass |
| Golden | `bash scripts/golden_check.sh` | deliberate rebase only | `ok` |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | `verify: ok` |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | `dashboard smoke: ok` |
| UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | `dashboard uat: ok` |
| Validation panel | `make validation` | observed vs target table | TODO Phase 33 |
| Confirmation v6 | pre-registered job | new seeds, decision log | TODO Phase 33 |
| Phase 30 release | `gh release view v0.3.1` | release with target table | TODO after merge |
| Release | `gh release view v0.4.0` | release with validity report | TODO Phase 33 |

### Risks and stop conditions

- **The model changes.** Every prior numerical claim becomes historical. Re-confirm v6; do not
  cherry-pick old seeds.
- **Baseline STMN2 evidence conflicts.** Do not force a basal integrity difference. The recovery
  phenotype is the primary target.
- **Density confound.** Phase 29 changed length with fixed `mito_count`, so the length effect is
  confounded with density. Do not report a pure length effect until the constant-density rerun.
- **Density hurts performance.** Use 2400 only if 2720 fails the wall-time gate, and record 1.5 as
  the tested density.
- **Fission/fusion recalibration destabilizes ATP.** Recalibrate size-dependent output; do not
  keep the old ATP calibration by hiding the rate change.
- **Absolute ATP temptation.** Keep model units; do not claim measured concentration.
- **Golden rebase without a model change.** Stop. Golden changes only with a recorded structural
  change.
- **A target cannot be met.** Record the model limitation and downgrade the claim; do not invent a
  target or tune on validation seeds.

### Out of scope

- Absolute ATP concentration or flux validation.
- Clinical outcomes and patient data.
- Per-cargo SNPH heterogeneity and spatial docking gradients.
- New molecular species beyond STMN2-driven recovery, track integrity, density, and fission/fusion
  event rates.
- The old Phase 30A to 32 grids. They resume after confirmation v6 as Phase 34 and later.
