#!/usr/bin/env bash
# Dashboard smoke test. Start the server first:
#   go run ./cmd/als-sim -addr 127.0.0.1:8080 -work-dir .kilo/work
set -euo pipefail

BASE="${BASE_URL:-http://127.0.0.1:8080}"
TMP="${TMPDIR:-/tmp}/als-dashboard-smoke-$$"
mkdir -p "$TMP"
trap 'rm -rf "$TMP"' EXIT

echo "health"
curl -fsS "$BASE/api/health" >"$TMP/health.json"
grep -q '"ok":true' "$TMP/health.json"

echo "work docs"
curl -fsS "$BASE/api/work" >"$TMP/work.json"
grep -q '"files"' "$TMP/work.json"
grep -q '"PLAN"' "$TMP/work.json"

echo "params"
curl -fsS "$BASE/api/params" >"$TMP/params.json"
grep -q '"specs"' "$TMP/params.json"

echo "calibration"
curl -fsS "$BASE/api/calibration" >"$TMP/calibration.json"
grep -q '"entries"' "$TMP/calibration.json"
grep -q '"stmn2"' "$TMP/calibration.json"
grep -q '"source"' "$TMP/calibration.json"
spec_count="$(grep -o '"key":' "$TMP/params.json" | wc -l)"
cal_count="$(grep -o '"key":' "$TMP/calibration.json" | wc -l)"
test "$spec_count" -ge 1
test "$cal_count" -eq "$spec_count"

echo "validation targets"
curl -fsS "$BASE/api/validation" >"$TMP/validation.json"
grep -q '"targets"' "$TMP/validation.json"
grep -q '"density_healthy"' "$TMP/validation.json"
grep -q '"stmn2_recovery"' "$TMP/validation.json"

echo "runs"
curl -fsS "$BASE/api/runs" >"$TMP/runs.json"
grep -q '"runs"' "$TMP/runs.json"

echo "state"
curl -fsS "$BASE/api/state" >"$TMP/state.json"
grep -q '"telemetry"' "$TMP/state.json"
grep -q '"break_fraction"' "$TMP/state.json"
grep -q '"break_events"' "$TMP/state.json"
grep -q '"activity_state"' "$TMP/state.json"
grep -q '"docked_count"' "$TMP/state.json"
grep -q '"stationary_fraction"' "$TMP/state.json"

echo "history"
curl -fsS "$BASE/api/history?limit=5" >"$TMP/history.json"
grep -q '"samples"' "$TMP/history.json"

echo "demo"
curl -fsS -X POST "$BASE/api/demo" \
  -H 'Content-Type: application/json' \
  -d '{"label":"smoke","steps":[{"label":"Healthy","preset":"baseline","seed":1,"duration_s":1,"pace":0}]}' \
  >"$TMP/demo.json"
DEMO_ID="$(grep -o '"id":"[^"]*"' "$TMP/demo.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$DEMO_ID"

demo_done=0
for _ in $(seq 1 60); do
  curl -fsS "$BASE/api/demo/$DEMO_ID" >"$TMP/demo-status.json"
  if grep -q '"status":"done"' "$TMP/demo-status.json"; then
    demo_done=1
    break
  fi
  sleep 0.5
done
test "$demo_done" -eq 1
grep -q '"results"' "$TMP/demo-status.json"
grep -q '"distal_atp"' "$TMP/demo-status.json"

echo "sse"
curl -fsS -N --max-time 3 "$BASE/api/stream" >"$TMP/stream.txt" || true
grep -q 'event: telemetry' "$TMP/stream.txt"
grep -q 'event: kymo' "$TMP/stream.txt"

echo "sweep"
curl -fsS -X POST "$BASE/api/sweep" \
  -H 'Content-Type: application/json' \
  -d '{"stmn2_min":0.2,"stmn2_max":0.6,"stmn2_steps":3,"snph_min":0.2,"snph_max":0.8,"snph_steps":3,"duration_s":8,"seed":7,"mito_count":200}' \
  >"$TMP/sweep.json"
ID="$(grep -o '"id":"[^"]*"' "$TMP/sweep.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$ID"

done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/sweep/$ID" >"$TMP/sweep-status.json"
  if grep -q '"status":"done"' "$TMP/sweep-status.json"; then
    done=1
    break
  fi
  sleep 0.5
done
test "$done" -eq 1
grep -q '"stats"' "$TMP/sweep-status.json"
grep -q '"boundary"' "$TMP/sweep-status.json"

curl -fsS "$BASE/api/sweep/$ID/export.csv" >"$TMP/sweep.csv"
head -n 1 "$TMP/sweep.csv" | grep -q 'stmn2,snph,n,distal_atp'
head -n 1 "$TMP/sweep.csv" | grep -q 'survival_fraction'
head -n 1 "$TMP/sweep.csv" | grep -q 'stationary_fraction'
test "$(wc -l <"$TMP/sweep.csv")" -ge 10

curl -fsS "$BASE/api/sweep/$ID/runs.csv" >"$TMP/sweep-runs.csv"
head -n 1 "$TMP/sweep-runs.csv" | grep -q 'cell,rep,seed'
head -n 1 "$TMP/sweep-runs.csv" | grep -q 'stationary_fraction'
test "$(wc -l <"$TMP/sweep-runs.csv")" -eq 10

echo "saved run"
runs_id=""
for _ in $(seq 1 40); do
  curl -fsS "$BASE/api/runs" >"$TMP/runs.json"
  runs_id="$(grep -o '"id":"[^"]*"' "$TMP/runs.json" | head -n 1 | sed 's/"id":"//;s/"//')"
  if [ -n "$runs_id" ]; then
    break
  fi
  sleep 0.5
done
test -n "$runs_id"
curl -fsS "$BASE/api/runs/$runs_id" >"$TMP/run.json"
grep -q '"kind":"sweep"' "$TMP/run.json"
curl -fsS "$BASE/api/runs/$runs_id/runs.csv" >"$TMP/run-runs.csv"
head -n 1 "$TMP/run-runs.csv" | grep -q 'cell,rep,seed'

echo "eda"
curl -fsS -X POST "$BASE/api/eda/ablation" \
  -H 'Content-Type: application/json' \
  -d '{"seeds":1,"base_seed":1,"duration_s":1}' \
  >"$TMP/eda.json"
EDA_ID="$(grep -o '"id":"[^"]*"' "$TMP/eda.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$EDA_ID"

eda_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$EDA_ID" >"$TMP/eda-status.json"
  if grep -q '"status":"done"' "$TMP/eda-status.json"; then
    eda_done=1
    break
  fi
  sleep 0.5
done
test "$eda_done" -eq 1
grep -q '"eda"' "$TMP/eda-status.json"
grep -q '"groups"' "$TMP/eda-status.json"
grep -q '"correlations"' "$TMP/eda-status.json"

eda_run_id=""
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/api/eda/latest" >"$TMP/eda-latest.json"; then
    eda_run_id="$(grep -o '"id":"[^"]*"' "$TMP/eda-latest.json" | head -n 1 | sed 's/"id":"//;s/"//')"
    if [ -n "$eda_run_id" ]; then
      break
    fi
  fi
  sleep 0.5
done
test -n "$eda_run_id"
grep -q '"kind":"ablation"' "$TMP/eda-latest.json"
curl -fsS "$BASE/api/runs/$eda_run_id/eda.csv" >"$TMP/eda.csv"
head -n 1 "$TMP/eda.csv" | grep -q 'config,scenario,n,distal_atp_mean'
curl -fsS "$BASE/api/runs/$eda_run_id/eda.md" >"$TMP/eda.md"
grep -q 'Ablation' "$TMP/eda.md"
curl -fsS "$BASE/api/runs/$eda_run_id/runs.csv" >"$TMP/eda-runs.csv"
head -n 1 "$TMP/eda-runs.csv" | grep -q 'scenario,preset,config'

echo "pcr grid"
curl -fsS -X POST "$BASE/api/eda/pcr-grid" \
  -H 'Content-Type: application/json' \
  -d '{"seeds":1,"base_seed":1,"duration_s":1}' >"$TMP/grid.json"
GRID_ID="$(grep -o '"id":"[^"]*"' "$TMP/grid.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$GRID_ID"
grid_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$GRID_ID" >"$TMP/grid-status.json"
  if grep -q '"status":"done"' "$TMP/grid-status.json"; then grid_done=1; break; fi
  sleep 0.5
done
test "$grid_done" -eq 1
grep -q '"pcr_grid"' "$TMP/grid-status.json"
grid_run_id=""
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/api/eda/pcr-grid/latest" >"$TMP/grid-latest.json"; then
    grid_run_id="$(grep -o '"id":"[^"]*"' "$TMP/grid-latest.json" | head -n 1 | sed 's/"id":"//;s/"//')"
    if [ -n "$grid_run_id" ]; then break; fi
  fi
  sleep 0.5
done
test -n "$grid_run_id"
grep -q '"kind":"pcr-grid"' "$TMP/grid-latest.json"
curl -fsS "$BASE/api/runs/$grid_run_id/pcr-grid.csv" >"$TMP/grid.csv"
head -n 1 "$TMP/grid.csv" | grep -q 'capacity,shuttle_rate,scenario'

echo "horizon"
curl -fsS -X POST "$BASE/api/eda/horizon" \
  -H 'Content-Type: application/json' \
  -d '{"seeds":1,"base_seed":1,"duration_s":1}' >"$TMP/horizon.json"
HORIZON_ID="$(grep -o '"id":"[^"]*"' "$TMP/horizon.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$HORIZON_ID"
horizon_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$HORIZON_ID" >"$TMP/horizon-status.json"
  if grep -q '"status":"done"' "$TMP/horizon-status.json"; then horizon_done=1; break; fi
  sleep 0.5
done
test "$horizon_done" -eq 1
grep -q '"horizon"' "$TMP/horizon-status.json"

echo "glycolysis"
curl -fsS -X POST "$BASE/api/eda/glycolysis" \
  -H 'Content-Type: application/json' \
  -d '{"seeds":1,"base_seed":1,"duration_s":1}' >"$TMP/gly.json"
GLY_ID="$(grep -o '"id":"[^"]*"' "$TMP/gly.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$GLY_ID"
gly_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$GLY_ID" >"$TMP/gly-status.json"
  if grep -q '"status":"done"' "$TMP/gly-status.json"; then gly_done=1; break; fi
  sleep 0.5
done
test "$gly_done" -eq 1
grep -q '"glycolysis"' "$TMP/gly-status.json"
grep -q '"cells"' "$TMP/gly-status.json"
gly_run_id=""
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/api/eda/glycolysis/latest" >"$TMP/gly-latest.json"; then
    gly_run_id="$(grep -o '"id":"[^"]*"' "$TMP/gly-latest.json" | head -n 1 | sed 's/"id":"//;s/"//')"
    if [ -n "$gly_run_id" ]; then break; fi
  fi
  sleep 0.5
done
test -n "$gly_run_id"
curl -fsS "$BASE/api/runs/$gly_run_id/glycolysis.csv" >"$TMP/gly.csv"
head -n 1 "$TMP/gly.csv" | grep -q 'glycolysis,pcr,scenario'
curl -fsS "$BASE/api/runs/$gly_run_id/glycolysis.md" >"$TMP/gly.md"
grep -q 'Glycolysis' "$TMP/gly.md"

echo "scope grid"
curl -fsS -X POST "$BASE/api/eda/scope-grid" \
  -H 'Content-Type: application/json' \
  -d '{"stage":"h5-core","seeds":1,"base_seed":801,"duration_s":1}' >"$TMP/scope.json"
SCOPE_ID="$(grep -o '"id":"[^"]*"' "$TMP/scope.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$SCOPE_ID"
scope_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$SCOPE_ID" >"$TMP/scope-status.json"
  if grep -q '"status":"done"' "$TMP/scope-status.json"; then scope_done=1; break; fi
  sleep 0.5
done
test "$scope_done" -eq 1
grep -q '"scope_grid"' "$TMP/scope-status.json"
grep -q '"decisions"' "$TMP/scope-status.json"
scope_run_id=""
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/api/eda/scope-grid/latest" >"$TMP/scope-latest.json"; then
    scope_run_id="$(grep -o '"id":"[^"]*"' "$TMP/scope-latest.json" | head -n 1 | sed 's/"id":"//;s/"//')"
    if [ -n "$scope_run_id" ]; then break; fi
  fi
  sleep 0.5
done
test -n "$scope_run_id"
grep -q '"kind":"scope-grid"' "$TMP/scope-latest.json"
curl -fsS "$BASE/api/runs/$scope_run_id/scope-grid.csv" >"$TMP/scope.csv"
head -n 1 "$TMP/scope.csv" | grep -q 'stage,dock_rate,stmn2'
curl -fsS "$BASE/api/runs/$scope_run_id/scope-grid.md" >"$TMP/scope.md"
grep -q 'h5-core' "$TMP/scope.md"

echo "confirmation"
curl -fsS -X POST "$BASE/api/eda/confirmation" \
  -H 'Content-Type: application/json' \
  -d '{"seeds":1,"base_seed":101,"duration_s":1}' >"$TMP/conf.json"
CONF_ID="$(grep -o '"id":"[^"]*"' "$TMP/conf.json" | head -n 1 | sed 's/"id":"//;s/"//')"
test -n "$CONF_ID"
conf_done=0
for _ in $(seq 1 120); do
  curl -fsS "$BASE/api/demo/$CONF_ID" >"$TMP/conf-status.json"
  if grep -q '"status":"done"' "$TMP/conf-status.json"; then conf_done=1; break; fi
  sleep 0.5
done
test "$conf_done" -eq 1
grep -q '"confirmation"' "$TMP/conf-status.json"
grep -q '"decisions"' "$TMP/conf-status.json"
conf_run_id=""
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/api/eda/confirmation/latest" >"$TMP/conf-latest.json"; then
    conf_run_id="$(grep -o '"id":"[^"]*"' "$TMP/conf-latest.json" | head -n 1 | sed 's/"id":"//;s/"//')"
    if [ -n "$conf_run_id" ]; then break; fi
  fi
  sleep 0.5
done
test -n "$conf_run_id"
grep -q '"kind":"confirmation"' "$TMP/conf-latest.json"
curl -fsS "$BASE/api/runs/$conf_run_id/confirmation.csv" >"$TMP/conf.csv"
head -n 1 "$TMP/conf.csv" | grep -q 'family,effect,n,mean_diff'

echo "dashboard smoke: ok"
