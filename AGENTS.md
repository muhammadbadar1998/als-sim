# AGENTS.md

ALS Axonal Transport & Energy-Starvation Simulator is a deterministic, pure-Go,
Struct-of-Arrays (SoA) laboratory for a mesoscale ALS hypothesis: how `STMN2`-mediated
microtubule integrity and `SNPH`-mediated mitochondrial anchoring interact to govern distal NMJ
ATP survival. It ships as one Go binary that runs the simulation and serves a zero-build-step
localhost dashboard.

- ALWAYS USE PARALLEL TOOLS WHEN APPLICABLE.
- The default branch is `main` and it is **merge-only** after the initial bootstrap commit. Work on
  a `type/slug` branch, push it, and open a **Draft PR**. The only exception is an explicit user
  instruction for that specific change.
- Prefer automation: execute requested actions without confirmation unless blocked by missing
  information or safety/irreversibility.
- **Low-noise output:** do not narrate file reads or routine tool calls; output a concise plan
  before editing, blockers if any, and the final verification commands/output.
- **Single vertical slice:** finish one cohesive, tested slice before starting another.
- **Workflow:** read [`.kilo/WORKFLOW.md`](./.kilo/WORKFLOW.md) before planning any change.
- **Domain:** read [`.kilo/BIO_CONTEXT.md`](./.kilo/BIO_CONTEXT.md) before changing the engine,
  biology, parameters, or dashboard observables.

## Architecture Facts

| Path | Purpose |
|---|---|
| `cmd/als-sim/` | Entry point: flags, runner, dashboard server, graceful shutdown. |
| `internal/engine/` | SoA state, ChaCha8 RNG, params, runner, telemetry, kymograph ring, snapshots. **No `net/http`, no UI imports.** |
| `internal/bio/` | ALS module: tracks/`STMN2`, mitochondria, motors, `SNPH`, ATP, NMJ. **No `net/http`, no UI imports.** |
| `internal/sim/` | Module registry, presets, deterministic sweep runner. |
| `internal/dashboard/` | Stdlib HTTP server, REST API, SSE streams, sweep job manager, run store, work-doc parser. |
| `internal/dashboard/web/` | `//go:embed` HTML/CSS/JS. Zero build step; no npm or CDN. |
| `internal/logging/` | Structured `slog` events and request IDs. |
| `internal/golden/` | Deterministic fingerprint gate over a fixed run matrix. |
| `internal/version/` | Build identity stamped by the Makefile; feeds `-version` and `/api/version`. |
| `.kilo/work/` | Six append-only trackers plus the antislop core. |
| `scripts/verify.sh` | Format, vet, test, race, build gate. |
| `scripts/golden_check.sh` | Golden fingerprint gate used before evidence runs. |
| `scripts/dashboard_smoke.sh` | HTTP, SSE, sweep, and CSV smoke against a running server. |
| `scripts/dashboard_uat.sh` | Playwright 1.65.1 browser click-through against a scratch server. |
| `.github/workflows/ci.yml` | Remote `verify.sh` and probe-suite gate. |

`internal/engine` and `internal/bio` must have **zero** imports of `net/http` or
`internal/dashboard`. Verify with `go list -deps ./internal/engine ./internal/bio`.

## Build and Dev

- **Go:** 1.25+; local toolchain is 1.26.8. **No CGo**, no external runtime dependencies.
- **Build:** `go build ./...` or `make build` (`bin/als-sim`).
- **Run:** `go run ./cmd/als-sim` or `make run`; dashboard at `http://127.0.0.1:8080`.
- **Test:** `go test ./...`; race: `go test -race ./...`; single test:
  `go test ./internal/<pkg> -run TestName -v`.
- **Format:** `gofmt -w .`; CI checks `gofmt -l .`.
- **Verify:** `bash scripts/verify.sh` (gofmt + vet + tests + race + build).
- **Dashboard smoke:** start the server, then `bash scripts/dashboard_smoke.sh`.
- **Dashboard UAT:** `bash scripts/dashboard_uat.sh` (Playwright 1.65.1, scratch server, screenshots
  in `output/uat/`).
- **Hermetic tests:** fixed seeds, `t.TempDir()`, no network; dashboard tests use `httptest`.

## Engine and Biology Invariants

- **SoA only:** parallel `[]float32`, `[]uint8`, `[]int32`. No per-entity heap pointers. Use
  swap-and-pop for cargo removal.
- **Determinism:** all randomness comes from the runner's seeded ChaCha8 RNG. Never use package
  globals or iterate maps in `Step`. Two identical configs and seeds produce identical
  signatures.
- **Fixed timestep:** `dt = 0.01 s`. Wall-clock time only controls how many ticks run; it never
  changes the outcome of a tick sequence.
- **Module purity:** `internal/bio` receives `*engine.State`, `*engine.RNG`, and `dt`; it must not
  reach into the dashboard or mutate global state.
- **Dashboard-first parity:** every new parameter, solver behavior, observable, or sweep capability
  must be exposed in the dashboard in the same milestone.
- **No fabricated data:** every chart, table, and CSV row comes from the engine or the work docs.
- **No stubs:** a module is done only when its math tests, parameter controls, observables,
  dashboard view, and verification ledger exist.

## Quality Checks

| Area | Checks |
|---|---|
| All | `bash scripts/verify.sh` |
| Engine | `go test ./internal/engine` (RNG, state, snapshot, determinism) |
| Biology | `go test ./internal/bio` (tracks, ATP, transport, observables) |
| Sim/sweep | `go test ./internal/sim` (registry, sweep determinism) |
| Dashboard | `go test ./internal/dashboard` (work parser, API, CSV) |
| Purity | `go list -deps ./internal/engine ./internal/bio` has no `net/http` or `internal/dashboard` |
| Dashboard UAT | `bash scripts/dashboard_smoke.sh`, then `bash scripts/dashboard_uat.sh` |

If a check cannot run (for example no browser for a manual console check), state exactly which
check was not run. Never claim green without running it.

## Verification Protocol

Evidence is a command you ran and the output it produced, not "the tests pass".

| Tier | Applies to | Required |
|---|---|---|
| 0 | Every change | `gofmt -l .`, `go vet ./...`, `go test ./...`, `go build ./...` |
| 1 | Any new/changed test | Mutation proof: break the guard, watch the test fail, restore, watch it pass |
| 2 | Observable behavior: server, API, SSE, sweep, CSV | Run it end-to-end in a scratch dir; check exit code and side effects |
| 3 | Documentation claims | Every documented command has been run once or is covered by a test |
| 4 | Before declaring done | Ledger cell holds observed output; no `TODO`; un-runnable checks named |

Mutation check (restore afterwards):

```bash
cp internal/<pkg>/<file>.go /tmp/kilo/<file>.go.bak
# reintroduce the exact bug the test claims to catch
go test ./internal/<pkg> -run <TestName>   # must FAIL
cp /tmp/kilo/<file>.go.bak internal/<pkg>/<file>.go
go test ./internal/<pkg> -run <TestName>   # must PASS
```

<!-- antislop:start -->
## antislop

For UI, copy, people, mobile layout, code comments, or a pixel clone from a reference, read
`.kilo/work/antislop.md` (core) and then the skill for the task. The core is the project filter for
this dashboard; it self-scopes to UI, copy, and code-comment work. Before starting UI, web, copy,
or code-comment work, follow the core's "Two Usage Modes" section in strict order: explicit session
instruction first, then global preference, then ask. A session instruction always wins. For a task
with no UI, copy, interface, or comment surface, do not load or apply antislop and do not ask the
mode question.
<!-- antislop:end -->
