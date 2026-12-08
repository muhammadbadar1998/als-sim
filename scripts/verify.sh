#!/usr/bin/env bash
# ALS simulator verification gate: format, vet, tests, race, build.
set -euo pipefail
cd "$(dirname "$0")/.."

unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  echo "gofmt needed:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go build ./...
bash scripts/golden_check.sh
echo "verify: ok"
