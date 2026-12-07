# Plan Validation: Merge Phase 13 to Main and Continue at the Goal Gate

**User requirement:** validate the existing program plan and update it so all changes land on `main`.

**Decision selected:** merge PR #8 only, then keep the repo's merge-only / Draft-PR workflow for future work. Do not switch to direct-to-main work.

**Tier:** T1 for the merge and verification steps. No new simulation behavior in this slice.

## Validation summary

- Phases 9–12c and Phase 13 are implemented and verified on `feat/eda-explore` in Draft PR #8:
  - commits `4540774` and `50d25db`;
  - `verify: ok`, race pass, `dashboard smoke: ok`, `dashboard uat: ok`;
  - full 5 x 4 x 10 ablation completed in 48.1 s.
- The existing program plan still shows Phase 13 checkboxes and a verification ledger as TODO/unticked. Treat those as stale historical state after the merge; this validation plan and `.kilo/work/PLAN.md` are the source of truth for what remains.
- Phase 13 asked how the 0.50 phase boundary moves under each ablation, but the delivered EDA does not compute an ablation phase boundary. Carry that forward explicitly; do not treat the EDA as answering Q4.
- Current time-to-threshold is non-discriminating: every group crosses at 1.0/1.0/1.1 s because distal ATP starts below threshold. Do not use it for the goal decision or mechanism timing until its definition is revised or it is deprecated.
- The goal-definition gate is still open. No demo v2, README goal copy, Phase 15 recalibration, or new biology starts before the user selects a goal.

## Ordered tasks

1. Preflight read-only:
   - `git fetch origin`
   - `gh pr view 8 --json state,mergeable,headRefName,baseRefName,commits`
   - `git status --short`
   - Confirm PR #8 is open, targets `main`, and the working tree is clean.
2. Merge PR #8 into `main` with a merge commit:
   - `gh pr merge 8 --merge`
   - Do not push directly to `main`. Do not squash or rebase; prior PRs in this repo preserved merge history.
3. Sync and prove local `main` contains the work:
   - `git checkout main`
   - `git pull --ff-only origin main`
   - `git log --oneline -5 main`
   - `git branch --contains 50d25db` includes `main`
   - `git status --short` is clean.
4. Post-merge verification on `main`:
   - `gofmt -l .`
   - `go vet ./...`
   - `go test ./... -count=1`
   - `bash scripts/verify.sh`
   - Start a scratch server, then run `bash scripts/dashboard_smoke.sh` and `bash scripts/dashboard_uat.sh`.
   - Record observed output in `.kilo/work/PROGRESS.md` and `.kilo/work/PLAN.md` only through a new docs Draft PR if the ledger needs updating; never edit those files directly on `main`.
5. Present the goal-definition gate and stop:
   - Use the EDA evidence already recorded in `VALIDATION.md`.
   - Recommended goal: **Combination beats single intervention**, because Dual rescue minus ALS-like is +1.7858 ATP with 95% CI +0.881 to +2.691 and Dual rescue is highest in every ablation configuration.
   - Conservative fallback: **A calibrated instrument, not a claim**, because most single-mechanism deltas cross zero.
   - Do not start Phase 14 or Phase 15 until the user selects or refines a goal.

## Plan corrections to carry forward

- Add an ablation phase-boundary study to a later phase, or explicitly mark Phase 13 Q4 out of scope and answer it in Phase 16 validation hardening.
- Revise or deprecate time-to-threshold so it measures mechanism timing rather than the initial equilibration transient.
- Phase 15 must record an accept-or-retune decision per mechanism before any parameter default changes.
- Phase 17 must refresh the README benchmark table with all three mechanisms enabled.
- The baseline 10-seed sensitivity (6/10 survive) remains an accepted model observation until Phase 15 decides otherwise; it is not a code defect.

## Definition of done

- [ ] PR #8 is merged into `main` by a merge commit.
- [ ] Local `main` is synced and contains `50d25db`.
- [ ] `bash scripts/verify.sh` prints `verify: ok` on `main`.
- [ ] Dashboard smoke and UAT pass against a scratch server built from `main`.
- [ ] The goal-definition gate is presented with the EDA evidence and no Phase 14/15 work is started.
- [ ] No direct commits were made to `main`; future work continues through Draft PRs.

## Out of scope

- No new biology, parameter retuning, performance work, or demo copy changes.
- No goal rewrite before the gate.
- No cleanup of stale TODO text in the old program plan in this slice.
