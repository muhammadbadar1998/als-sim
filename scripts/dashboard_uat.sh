#!/usr/bin/env bash
# Browser-level UAT for the ALS dashboard (Playwright 1.65.1).
# Mirrors the EconData Go browser smoke pattern: build the server, start it on a
# scratch port, run a Playwright CJS script, and clean up.
set -euo pipefail
cd "$(dirname "$0")/.."

work="$(mktemp -d)"
server_pid=""
cleanup() {
  if [[ -n "$server_pid" ]]; then
    kill "$server_pid" 2>/dev/null || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT

port="${ALS_UAT_PORT:-18181}"

if [[ -z "${NODE_PATH:-}" ]]; then
  for candidate in "$HOME"/.npm/_npx/*/node_modules; do
    if [[ -f "$candidate/playwright/package.json" ]]; then
      export NODE_PATH="$candidate"
      break
    fi
  done
fi
if [[ -z "${NODE_PATH:-}" ]]; then
  echo "==> installing Playwright 1.65.1"
  npm install --prefix "$work/deps" --silent playwright@1.65.1
  export NODE_PATH="$work/deps/node_modules"
fi
export PLAYWRIGHT_BROWSERS_PATH="${PLAYWRIGHT_BROWSERS_PATH:-$HOME/.cache/ms-playwright}"

echo "==> building als-sim"
CGO_ENABLED=0 go build -trimpath -o "$work/als-sim" ./cmd/als-sim

echo "==> starting server on 127.0.0.1:$port"
"$work/als-sim" -addr "127.0.0.1:$port" -work-dir "$PWD/.kilo/work" -data-dir "$work/data" -seed 1 -log-format json -log-level warn >"$work/server.log" 2>&1 &
server_pid=$!

ready=0
for _ in $(seq 1 60); do
  if curl -fsS "http://127.0.0.1:$port/api/health" >/dev/null 2>&1; then
    ready=1
    break
  fi
  if ! kill -0 "$server_pid" 2>/dev/null; then
    echo "server exited early" >&2
    tail -20 "$work/server.log" >&2
    exit 1
  fi
  sleep 0.5
done
if [[ "$ready" -ne 1 ]]; then
  echo "server did not become ready" >&2
  tail -20 "$work/server.log" >&2
  exit 1
fi

echo "==> running browser UAT"
ALS_BASE_URL="http://127.0.0.1:$port" ALS_UAT_ARTIFACTS="${ALS_UAT_ARTIFACTS:-output/uat}" node scripts/dashboard_uat.cjs
echo "dashboard uat: ok"
