# Plan: Interactive MVP Demo for the 2026-12-08 Presentation

**User requirement (verbatim):** "let's focus on getting some sort of a interactive but also highly functional demo/mvp out I will be showing it to some people tomorrow"

**Tier:** T2. Escalation trigger: a data race, deadlock, or determinism failure in the chunked demo job escalates the affected step to T3.

**Branch:** `feat/demo-mvp-presentation`. `main` stays merge-only. Open a Draft PR.

## Current State

The dashboard already has the four scenario presets, a comparison table, a phase-map sweep, history backfill, NMJ survival status, 16x speed, and Playwright UAT. It is feature-complete but not presentation-ready:

- Scenario runs block one HTTP request for 120 simulated seconds, so the UI appears frozen during a run.
- The browser kymograph is not cleared on reset or reconnect, so frames mix across runs and duplicate after SSE reconnects.
- The phase map normalizes color to the result min/max instead of the 1.50 survival threshold, and shows no cell values or axis ticks.
- The comparison table has no empty state, no takeaway, and no export.
- The footer literally says "Draft without direction."
- The guided narrative is minimal, so a presenter has to improvise the story.

## Decisions

1. Keep the existing three tabs, controls, and dark instrument identity. Add a presenter flow; do not replace free-form use.
2. Run scenarios as a background demo job that steps the live runner in 100-tick chunks and streams progress over SSE. Pause the runner first. This keeps the UI responsive and the kymograph moving.
3. Guided flow: four single-seed steps at 120 s and a 16x target pace (about 7.5 s each, about 30 s total). The 3-seed comparison stays a separate button at maximum speed. The phase map stays a separate finale.
4. Keep the 120 s calibration window. Do not change biology, constants, or presets for the demo.
5. Every displayed number comes from `engine.Telemetry` or a sweep result. The takeaway is computed from the actual rows and labelled "model observation, not validated biology."
6. Phase map color is anchored to `nmj_survival_threshold` (default 1.50), with cell values, axis ticks, and an accessible data table.
7. Design direction: dark scientific instrument, one green accent, amber for anchored cargo, red for starving. System sans for text, monospace for numbers. Dials ENERGY 1 / RHYTHM 2 / MOTION 1. Write `DESIGN.md`. Remove the draft footer.
8. Antislop: resolve the mode at implementation start; recommended `during`. Run the scoped Delivery Gate report before delivery.

## Deliverables

### D1. Demo job backend

Done when: `POST /api/demo` starts a job, `GET /api/demo/{id}` returns progress and results, `GET /api/demo/{id}/events` streams progress, cancel works, a second start returns 409, and mutating controls return 409 while a job runs.

- New `internal/dashboard/demo.go` with `DemoManager`, `DemoJob`, `DemoRequest`, `DemoStep`, `DemoResult`, and `DemoStatus`.
- The job pauses the runner, applies the preset, sets the seed (which resets the state), clears the client view through a `step_start` event, and calls `StepTicks` in 100-tick chunks.
- Pacing: `pace` means simulated seconds per wall second. `0` means maximum speed. Use a timer between chunks and keep the runner lock free during sleeps.
- Cancellation: a context checked before every chunk and during every sleep. Cancelled jobs leave the runner paused.
- Result per step: label, preset, seed, distal ATP, NMJ health, dying back, mean track integrity, jam density, mito count, verdict, and wall duration.
- Logging events: `demo_start`, `demo_step_start`, `demo_progress`, `demo_step_done`, `demo_done`, `demo_error`, `demo_cancel`, with `component=demo`, `demo_id`, `scenario`, `seed`, `done`, `total`, `duration_ms`.
- Server shutdown cancels and drains an active job.

### D2. Runner and kymograph reset contract

Done when: a reset or a new demo step clears the browser frames and chart series, the scrubber resets, and reconnecting SSE does not duplicate frames.

- `applyStatus` tracks the previous step. When the new step is lower than the previous step, clear `state.kymo`, `state.series`, `state.follow`, and `state.scrub`.
- On SSE `hello`, replace the client kymograph from `/api/kymograph?limit=600` instead of appending to stale frames.
- `addFrame` ignores frames whose step is not newer than the last client frame.
- The demo `step_start` event also triggers the clear, so the view is clean before the first new frame.

### D3. Guided presenter panel

Done when: Start demo, Run this step, Next step, Reset demo, and Cancel work; four rows appear; a takeaway appears; buttons disable while running; every existing free-form control still works.

- Steps: 1 Healthy (`baseline`), 2 ALS-like (`stmn2-loss-snph-brake`), 3 Release the brake (`stmn2-loss-snph-release`), 4 Dual rescue (`dual-rescue`).
- Each guided step is one demo job at 120 s and pace 16, using the current seed (default 1).
- Narration line per step states what changed and what to watch, without predicting the result.
- After the fourth step, `buildTakeaway(rows, threshold)` computes a sentence from the actual values: which survives, which collapses, and which is highest. It must handle unexpected outcomes neutrally.
- Keep a "Run one scenario" row with the four existing buttons for free-form exploration.
- "Run key comparison" runs four scenarios by three seeds in one job at pace 0, replaces the table with n=3 means, and shows progress.
- "Open phase map" switches to Config and starts the existing 5x5, 5-replicate, 120 s sweep.
- "Reset demo" restores baseline, clears rows and takeaway, and resets the live view.

### D4. Comparison clarity

Done when: the table has an empty state, a threshold note, verdicts, n=1 or n=3 labels, a CSV export, and a clear button.

- Store comparison rows in `state.compareRows` and render from data, not only the DOM.
- Empty state: "No runs yet. Start with Healthy."
- Threshold note: "Verdict: distal ATP at or above 1.50 and NMJ health at or above 0.50."
- "Download comparison CSV" builds a real CSV from `state.compareRows`.
- The takeaway card sits below the table and is updated from the rows.

### D5. Phase map clarity

Done when: color is anchored to the 1.50 threshold, cell values and axis ticks render, a data table exists, and CSV still works.

- Replace min/max normalization with a fixed scale around the threshold: below-threshold cells move red to amber, above-threshold cells move amber to green.
- Draw the ATP value in each cell when the grid is 8x8 or smaller; skip text on larger grids.
- Draw STMN2 and SNPH tick labels for each step.
- Add a legend that names the threshold value.
- Add a `<details>` element with a table of STMN2, SNPH, distal ATP, and verdict for every cell.
- Update the canvas accessible description with the cell count above threshold.

### D6. Presentation polish

Done when: the draft footer is gone, `DESIGN.md` exists, contrast and focus checks pass, and no control is dead.

- New `DESIGN.md` with identity, palette, typography, dials, and one-line reasons for the major visual choices.
- Footer becomes a real identity line, for example "ALS Axon Lab 0.2.0 - deterministic model - local only".
- Add the model caveat near the demo: "Model observation, not validated biology."
- Disable all demo, control, parameter, and sweep buttons while a demo runs; show Cancel.
- Keep the existing focus outlines and 44 px targets. Verify at 1440x900, 1280x720, and 390 px wide.

### D7. Demo script and verification

Done when: README has a 5-minute talk track, UAT covers the guided flow, and all gates are green.

- README Demo section: exact clicks, what to say, and the CSV step.
- Extend `scripts/dashboard_uat.cjs` for the guided four steps, takeaway, 3-seed comparison, phase-map data table, and kymograph reset.
- Add a demo endpoint check to `scripts/dashboard_smoke.sh`.
- Append results to the six work trackers; never rewrite them.

## Target Files

| Path | Change |
|---|---|
| `internal/dashboard/demo.go` | New demo job manager, request normalization, chunked runner loop, cancel, status, SSE plumbing. |
| `internal/dashboard/demo_test.go` | New lifecycle, busy guard, cancel, unknown preset, logging, and SSE tests. |
| `internal/dashboard/api.go` | Demo routes and 409 guards on control, params, presets, and sweep start. |
| `internal/dashboard/server.go` | Construct the demo manager, register routes, shut it down. |
| `internal/dashboard/web/index.html` | Presenter panel, progress, takeaway, empty state, comparison CSV, phase-map data table. |
| `internal/dashboard/web/app.js` | Demo state machine, job SSE, chunk progress, kymograph reset, threshold heatmap, tick labels, CSV. |
| `internal/dashboard/web/styles.css` | Presenter panel, step strip, progress, takeaway, table, disabled states, mobile layout. |
| `DESIGN.md` | New direction file. |
| `README.md` | Updated demo talk track and API list. |
| `scripts/dashboard_uat.cjs` | Guided flow and new UI assertions. |
| `scripts/dashboard_smoke.sh` | One demo-job smoke check. |
| `.kilo/work/PROGRESS.md`, `.kilo/work/PLAN.md`, `.kilo/work/ISSUES.md` | Append-only results, timings, and follow-ups. |

## API Contract

`POST /api/demo` body:

```json
{
  "label": "guided",
  "steps": [
    {"label": "Healthy", "preset": "baseline", "seed": 1, "duration_s": 120, "pace": 16},
    {"label": "ALS-like", "preset": "stmn2-loss-snph-brake", "seed": 1, "duration_s": 120, "pace": 16}
  ]
}
```

- Response `202`: `{"id":"demo-1","status":"running","total":2}`.
- `GET /api/demo/{id}`: `{id,status,done,total,current,steps,results,error}`.
- `GET /api/demo/{id}/events`: SSE `progress` events `{id,status,done,total,current,phase,sim_seconds,duration_s}` and a final `done`.
- `POST /api/demo/{id}/cancel`: `202` while running, `409` when finished.
- `GET /api/demo/active`: active snapshot or `204`.
- One active demo at a time. `POST /api/control`, `POST /api/params`, `POST /api/preset`, `POST /api/presets/{name}`, and `POST /api/sweep` return `409 {"error":"demo run in progress"}` while active.
- Clamp `duration_s` to 1..600, `pace` to 0..16, `seed` to at least 1, and `steps` to 1..12. Unknown presets fail the job with a clear error.

## Data Flow and Failure Modes

- The job runs on the live runner so `/api/stream` keeps publishing status, telemetry, and kymograph frames while the job steps.
- The sim loop calls `Advance`, which returns immediately while paused; the job calls `StepTicks` per chunk. Both take the runner lock only briefly.
- A reset makes the next status step smaller than the previous one, which triggers the client clear. The `step_start` event makes the clear immediate.
- Unknown preset, invalid step, cancelled job, or panic: mark the job `error` or `cancelled`, keep the runner paused, log once, and re-enable the UI.
- Browser refresh during a job: on load call `GET /api/demo/active` and resume the progress view.
- Slow demo SSE client: buffered channel with drop, matching the existing hub behavior.
- Compute-bound pacing: a 120 s run may be slower than 16x on the presentation laptop. Progress uses simulated seconds, so the UI stays truthful. Record the observed wall time.

## Definition of Done

- [ ] `gofmt -l .` is empty.
- [ ] `go vet ./...` passes.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] `CGO_ENABLED=0 go build ./...` passes.
- [ ] `bash scripts/verify.sh` prints `verify: ok`.
- [ ] `bash scripts/dashboard_smoke.sh` prints `dashboard smoke: ok`.
- [ ] `bash scripts/dashboard_uat.sh` prints `dashboard uat: ok`.
- [ ] Guided demo completes four steps, shows four rows, and shows a data-derived takeaway.
- [ ] Comparison completes with n=3 rows and a working CSV.
- [ ] Phase map renders threshold-anchored colors, values, ticks, and a data table.
- [ ] No browser console errors.
- [ ] No dead controls; buttons disable while a job runs.
- [ ] `DESIGN.md` exists and the draft footer is gone.
- [ ] Work trackers are appended with timings and observed output.

## UAT and Verification Ledger

| Deliverable | Command | Expected | Observed |
|---|---|---|---|
| Demo job lifecycle | `go test ./internal/dashboard -run TestDemo` | start, progress, done, results | TODO |
| Demo busy guard | `go test ./internal/dashboard -run TestDemoGuard` | 409 and no state change | TODO |
| Demo cancel | `go test ./internal/dashboard -run TestDemoCancel` | cancelled and paused | TODO |
| Demo logs | `go test ./internal/dashboard -run TestDemoLogs` | required events present | TODO |
| Demo SSE | `curl -N --max-time 10 http://127.0.0.1:18080/api/demo/<id>/events` | progress and done frames | TODO |
| Kymograph reset | `bash scripts/dashboard_uat.sh` | scrubber resets, no duplicates | TODO |
| Guided flow | `bash scripts/dashboard_uat.sh` | 4 rows, takeaway, no console errors | TODO |
| Comparison | `bash scripts/dashboard_uat.sh` | n=3 rows and CSV link | TODO |
| Phase map | `bash scripts/dashboard_uat.sh` | values, ticks, threshold boundary, data table | TODO |
| Full gate | `bash scripts/verify.sh` | `verify: ok` | TODO |
| Browser gate | `bash scripts/dashboard_uat.sh` | `dashboard uat: ok` | TODO |
| Demo endpoint smoke | `bash scripts/dashboard_smoke.sh` | `dashboard smoke: ok` | TODO |

Manual check before delivery:

1. Start `go run ./cmd/als-sim -log-level warn`.
2. Open `http://127.0.0.1:8080` at 1440x900.
3. Click Start demo and watch the four steps; the kymograph must move and the scrubber must reset between steps.
4. Confirm the takeaway text matches the four rows.
5. Run key comparison; confirm n=3 and download the CSV.
6. Open the phase map; confirm the 1.50 boundary is visible and the data table has 25 rows.
7. Repeat at 1280x720 and 390 px wide; confirm no horizontal overflow.
8. Confirm no browser console errors.

Mutation checks for new guards:

```bash
cp internal/dashboard/demo.go /tmp/kilo/demo.go.bak
# break the busy guard so a second start is allowed
go test ./internal/dashboard -run TestDemoGuard   # must FAIL
cp /tmp/kilo/demo.go.bak internal/dashboard/demo.go
go test ./internal/dashboard -run TestDemoGuard   # must PASS
```

## Ordered Implementation Tasks

1. Add `DemoManager` and `DemoJob` with request normalization, chunked stepping, pacing, progress, cancel, and status.
2. Add demo routes, active-job recovery, and 409 guards, plus shutdown handling.
3. Write `demo_test.go` for lifecycle, busy, cancel, unknown preset, logs, and SSE; run the mutation check.
4. Fix the frontend kymograph reset, reconnect replacement, and monotonic `addFrame` before adding new UI.
5. Add the guided presenter panel and wire it to the demo job.
6. Add the comparison data model, empty state, takeaway, and CSV.
7. Add threshold-anchored phase-map colors, values, ticks, legend, and data table.
8. Add `DESIGN.md`, remove the draft footer, and check contrast, focus, and mobile layout.
9. Extend smoke and UAT; update README and work trackers.
10. Run the full gate, record observed output, and open the Draft PR.

## Out of Scope

- New biological mechanisms, calibration changes, or new observables.
- Persistence, auth, remote access, deployment, or video export.
- Full state rewind, multi-neuron networks, 3D geometry, or explicit motor particles.
- A full visual redesign; keep the existing instrument identity.
- Changing the 120 s calibration window.

## Open Questions with Recommended Defaults

1. Guided seed: use seed 1 for all four steps so they are comparable. Recommended: yes.
2. Guided pacing: 120 s at 16x, about 30 s total. Recommended: yes.
3. Comparison: keep 3 seeds and run it on demand. Recommended: yes.
4. Design direction: keep the dark lab-instrument look and formalize it in `DESIGN.md`. Recommended: yes.
5. Antislop mode: use `during`. Recommended: yes. The implementation agent must resolve this before the first UI edit if no saved preference exists.
