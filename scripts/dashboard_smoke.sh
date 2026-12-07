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

echo "state"
curl -fsS "$BASE/api/state" >"$TMP/state.json"
grep -q '"telemetry"' "$TMP/state.json"

echo "history"
curl -fsS "$BASE/api/history?limit=5" >"$TMP/history.json"
grep -q '"samples"' "$TMP/history.json"

echo "demo"
curl -fsS -X POST "$BASE/api/demo" \
  -H 'Content-Type: application/json' \
  -d '{"label":"smoke","steps":[{"label":"Healthy","preset":"baseline","seed":1,"duration_s":1,"pace":0}]}' \
  >"$TMP/demo.json"
DEMO_ID="$(sed -n 's/.*"id":"\([^"]*\)".*/\1/p' "$TMP/demo.json")"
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
ID="$(sed -n 's/.*"id":"\([^"]*\)".*/\1/p' "$TMP/sweep.json")"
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

curl -fsS "$BASE/api/sweep/$ID/export.csv" >"$TMP/sweep.csv"
head -n 1 "$TMP/sweep.csv" | grep -q 'stmn2,snph'
test "$(wc -l <"$TMP/sweep.csv")" -ge 10

echo "dashboard smoke: ok"
