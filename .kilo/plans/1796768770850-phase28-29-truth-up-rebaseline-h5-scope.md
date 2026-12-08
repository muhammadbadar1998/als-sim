# Phase 28-29: Record Truth-Up, Docked-Model Rebaseline, Release, and H5 Scope

## Status and baseline

- **Update 2026-12-08T23:07Z:** PR #31 merged as `a78b396`. Phase 28 docs are on main. No tag or
  release exists yet. The demo-readiness section at the end now sits between the merge and the
  `v0.2.0` tag.
- PR #30 merged on GitHub at 2026-12-08T22:05Z. It contains the Phase 25, 26, and 27 commits.
  PR #28 and PR #29 were closed because their commits shipped inside #30.
- Local `main` is stale at `8363a6d` (PR #27). Local branch `feat/phase27-hardening` is clean at
  `9ea8c79` and already pushed.
- PR #25 (`docs/phase22-closeout`) is OPEN, `CONFLICTING`, and behind main. Its Phase 22 closeout
  edits are not on main, but main has advanced through Phases 24 to 27.
- No tags and no GitHub release exist. `internal/version/version.go` and the Makefile both say
  `0.2.0`.
- 33 saved runs exist under `data/runs/`. `data/` is gitignored.
- The user selected all options: closeout, docs truth-up, full current-model rebaseline, release
  tag, and the next H5 science program.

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
6. **Phase 29 design.** Full factorial docking x STMN2 x energy x length grid on the frozen model,
   pre-registered before any run. Details below.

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

## Phase 29: H5 scope and robustness program

Start only after Phase 28 merges and `v0.2.0` is tagged. Branch: `feat/phase29-h5-scope`. Tier: T3
for the pre-registration and statistics, T2 for the job and dashboard, T1 for docs. No model
change.

### 29.1 Scientific question

v4 established H5 at one point: ALS-like brake, STMN2 0.10, 2000 um, ATP-only energy transport,
120 s. Phase 29 asks whether the docking-off rescue is robust or conditional:

1. Does the docking-off rescue persist across track integrity (STMN2 0.10, 0.35, 0.80)?
2. Is the rescue modified by energy supply (ATP-only, finite PCr, glycolysis on)?
3. Is the rescue modified by axon length (1000, 2000, 3000 um)?

Primary endpoint: mean distal ATP at 120 s. Secondary: jam density, stationary fraction, survival.

### 29.2 Pre-registration first

Commit a v5 amendment to `HYPOTHESES.md` alone before any run.

- Held-out seeds 801 to 832, 32 seeds per cell, selected by a power check from the Phase 28 pilot
  SDs. Pre-declared rule: smallest n at least 10 whose scope-family MDE is at most 2.0 ATP,
  capped so the job stays at or below 2500 steps. With the v4 F5 SD of 2.849, n = 32 gives an MDE
  near 2.0.
- Grid: docking on/off (`snph_dock_rate` 0.27 vs 0) x STMN2 0.10/0.35/0.80 x energy ATP-only /
  finite PCr (capacity 30, shuttle 1, decay 0.01) / glycolysis (`glycolysis_rate` 1.5) x length
  1000/2000/3000 um. ALS-like brake (`snph_anchor` 0.95, `snph_release` 0.02) in every cell.
  54 cells x 32 seeds = 1728 runs.
- Families:
  - F6 STMN2 scope: docking off minus on at the three STMN2 levels, ATP-only, 2000 um (3).
  - F7 energy interaction: docking effect under PCr minus docking effect under ATP-only, and the
    same for glycolysis, at STMN2 0.10 and 2000 um (2).
  - F8 length interaction: docking effect at 1000 and 3000 um minus the 2000 um effect, at
    STMN2 0.10 and ATP-only (2).
  - Exploratory dose response: `snph_dock_rate` 0.135 and 0.54 versus 0.27 at the reference cell,
    10 seeds, not confirmatory.
- Decision rules: analysis v2, Holm within family, adjusted intervals, zero-variance exclusion,
  MDE reported. A contrast inside its MDE is unresolved, not evidence of absence.
- Scope decision table:
  - F6 supported at all three STMN2 levels and no energy or length interaction: H5 is robust.
  - An interaction is supported: H5 is conditional. Name the condition and narrow the README
    claim.
  - F6 fails at high STMN2: record that track repair substitutes for brake release.
  - F6 fails at 1000 um: record the length boundary.
  - F6 fails at 3000 um with both ATP-only and PCr: record a floor effect and do not claim a
    length interaction.
- Do not re-test H1. Do not change the model after the pre-registration commit.

Done when: the v5 amendment is committed before the first run, with the power check and the exact
seed block.

### 29.3 Experiment job and dashboard parity

Clone the `pcrgrid.go` pattern into `internal/dashboard/dockgrid.go`:

- `DockGridRequest(seeds, baseSeed, durationS)`: 54 cells, label `dock-grid`, `DemoStep.Config`
  encodes dock, STMN2, energy, and length; `Overrides` sets the exact parameters.
- `DockGridResult`: axes, seeds, runs, threshold, cells, effects, decisions, MDE.
- `DockGridCell`: dock rate, STMN2, energy key and label, axon length, `sim.CellStats`,
  `EDAQuantiles`, verdict.
- Summarizer groups by config, computes seed-paired docking effects within each cell, and applies
  the F6/F7/F8 families.
- CSV and Markdown writers with the full cell table and the effect table.

Add:

- `GET/POST` routes: `POST /api/eda/dock-grid`, `GET /api/eda/dock-grid/latest`,
  `GET /api/runs/{id}/dock-grid.csv`, `GET /api/runs/{id}/dock-grid.md`.
- `RunKindDockGrid`, `SavedRun.DockGrid`, `hashPayload` field, `summaryOf` case, `SaveDockGrid`,
  and `demo.go` finish and save dispatch.
- Schema bump to v3 with a migration test: v1 and v2 records load with `DockGrid` nil and remain
  valid, without fabricated data.
- Explore tab "Scope" chip and panel: start form (seeds 32, base seed 801, duration 120), progress,
  cancel, three heatmaps (one per length; x = STMN2, y = energy; cell = docking-off minus on ATP
  effect), full table, CSV and Markdown links, empty/loading/error states.
- `scripts/dashboard_smoke.sh` check for the new endpoint and saved run.
- `scripts/dashboard_uat.cjs` coverage for the Scope panel, heatmap, table, CSV, mobile, and no
  console errors.

Done when: request-shape, job, effect, store, migration, CSV, and API tests pass, and the panel is
wired with no dead controls.

### 29.4 Run and record

- Run `bash scripts/golden_check.sh` immediately before the run. If it fails, stop.
- Run the 1728-run grid on seeds 801 to 832. Record run id, wall time, and step count.
- Append a `RESULTS.md` "H5 scope" section, a `VALIDATION.md` block, a `METHODS.md` v5 section, and
  the phase record in all six trackers.
- Update the README primary claim to the scope result. If H5 is conditional, state the condition
  in the first paragraph and in the dashboard About tab.
- Update `.kilo/BIO_CONTEXT.md` if the scope changes the supported claim.

Done when: the decision table is written with adjusted intervals and MDE, and every claim names
its seed block and evidence class.

### 29.5 Gates and release

- `bash scripts/verify.sh`, smoke, UAT, race, build.
- Bump `internal/version` and Makefile to `0.3.0`, run `make build && ./bin/als-sim -version`,
  commit, and open a Draft PR.
- After merge: tag `v0.3.0` and create the GitHub release with the H5 scope decision.

## Target files

| Path | Phase | Change |
|---|---|---|
| `.kilo/plans/1796800000000-phase22-breakage-plan.md` | 28 | Port the PR #25 observed ledger. |
| `.kilo/work/PLAN.md`, `PROGRESS.md`, `ISSUES.md`, `OPTIMIZATIONS.md` | 28 | Append closeout, rebaseline, docs, release. |
| `README.md` | 28, 29 | Current claims, phase map, About-level copy, status, API, limits. |
| `RESULTS.md`, `VALIDATION.md`, `METHODS.md`, `CALIBRATION.md`, `HYPOTHESES.md` | 28, 29 | Current index, v4 methods, Phase 28 rebaseline, v5 pre-registration and scope. |
| `.kilo/BIO_CONTEXT.md` | 28, 29 | Seven-view dashboard contract, parameter rows, functional forms, current claim. |
| `AGENTS.md` | 28 | Architecture and quality table additions. |
| `internal/dashboard/web/index.html` | 28, 29 | About truth-up, Scope panel. |
| `internal/dashboard/web/app.js`, `styles.css` | 29 | Scope panel rendering, heatmap, states. |
| `internal/dashboard/dockgrid.go`, `dockgrid_test.go` | 29 | New job, summarizer, CSV, Markdown. |
| `internal/dashboard/runstore.go`, `runstore_test.go` | 29 | Run kind, schema v3 migration. |
| `internal/dashboard/demo.go`, `api.go`, `server.go` | 29 | Finish/save dispatch and routes. |
| `scripts/dashboard_smoke.sh`, `scripts/dashboard_uat.cjs` | 29 | Scope coverage. |
| `internal/version/version.go`, `Makefile` | 29 | Bump to 0.3.0. |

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
| Release | `gh release view v0.2.0` | release exists with notes | TODO after merge |
| Repo About | `gh repo view --json description,repositoryTopics` | updated description and topics | TODO after merge |

### Phase 29

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Pre-registration first | `git log -1 --format=%H -- HYPOTHESES.md` | v5 commit before run | TODO |
| Request shape | `go test ./internal/dashboard -run TestDockGridRequestShape` | 54 cells x seeds steps | TODO |
| Job | `go test ./internal/dashboard -run TestDockGridJob` | 54 cells, correct n | TODO |
| Effects and decisions | `go test ./internal/dashboard -run 'TestDockGridEffects|TestDockGridDecisions'` | F6/F7/F8 values | TODO |
| Store and migration | `go test ./internal/dashboard -run 'TestRunStoreMigration|TestDockGridSaved'` | v3 migration, saved run | TODO |
| CSV and report | `go test ./internal/dashboard -run TestDockGridExport` | headers and decision rows | TODO |
| Grid run | 1728-run job | completed; run id and wall time recorded | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |
| Browser UAT | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | TODO |
| Version | `make build && ./bin/als-sim -version` | `0.3.0 (commit ..., built ...)` | TODO |
| Release | `gh release view v0.3.0` | release exists with scope decision | TODO |

## UAT states to check

- About tab: plain and technical toggle, H5 primary claim, H1 unresolved, no stale combination-only
  copy, version in footer.
- Live tab: stationary fraction, break events, activity state, docked count, demand stopped,
  glycolysis ATP, and mean lactate cards render and update.
- Config and sweep: the current 9 x 9 x 10 run completes; heatmap mean and survival modes; boundary
  table with intervals; summary and per-run CSV.
- Explore Scope panel: empty, loading, error, and completed states; three heatmaps; table; CSV and
  Markdown; cancel.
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

- Re-testing H1 on new seeds.
- Per-cargo SNPH heterogeneity and spatial docking gradients. These are Phase 30 candidates.
- New engine mechanisms, new observables beyond the H5 scope cell, or parameter retuning.
- Clinical claims, patient data, cloud deployment, auth, and GPU work.
- Rewriting or pooling the v1-v4 confirmation blocks.

## Open questions with defaults

1. Phase map resolution: 9 x 9 x 10 versus 5 x 5 x 10. Default: 9 x 9 x 10, because the docked
   model changed the boundary and 810 runs fit the 60 s budget.
2. Release tag: `v0.2.0`. Default: yes, matching the current code version.
3. PR #25: close or rebase. Default: port and close, because it conflicts and main has moved four
   phases past it.
4. Phase 29 seed block: 801 to 832. Default: yes, 32 seeds, subject to the pre-declared power rule.
5. Phase 29 energy arms: ATP-only, finite PCr, glycolysis 1.5. Default: yes.
6. Phase 29 dose response: exploratory only. Default: yes, 10 seeds at the reference cell.

## Merge order

1. Phase 28 docs and rebaseline PR. Merge to `main`.
2. Tag and release `v0.2.0`, update repository About.
3. Phase 29 pre-registration and implementation PR. Merge to `main`.
4. Tag and release `v0.3.0`.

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
| Release | `gh release view v0.2.0` | release exists | TODO after merge |
| Repo About | `gh repo view --json description,repositoryTopics` | updated | TODO after merge |

### Risks and stop conditions

- **The demo still says combination wins anywhere.** Stop and fix before rehearsal.
- **The 10-seed comparison makes dual look better.** Report the interval and say it is unresolved;
  do not upgrade the claim from one demo sample.
- **Port 8080 is occupied.** Stop the stale server first; do not kill unrelated processes.
- **UAT uses the old 5-seed string.** Update the assertion with the copy; do not weaken it.
- **Release tag already exists.** Stop and report; do not move a tag.
- **No browser available for rehearsal.** Mark the rehearsal un-runnable and do not claim a clean
  click-through.

### Out of scope

- Phase 29 H5 scope grid and its pre-registration.
- Engine, biology, or parameter changes.
- New dashboard features beyond the demo copy and paired effect.
- Clinical claims and patient data.
