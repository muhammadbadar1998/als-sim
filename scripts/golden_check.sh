#!/usr/bin/env bash
# Golden determinism gate: fresh runs of the fixed matrix must reproduce the
# committed internal/golden/testdata/golden.json. A silent model change fails
# here. Regenerate deliberately with GOLDEN_UPDATE=1 (see METHODS.md).
set -euo pipefail
go test ./internal/golden -run 'TestGoldenGate' -count=1
