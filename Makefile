GO ?= go
BIN := bin/als-sim
VERSION ?= 0.3.0
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X github.com/muhammadbadar1998/als-sim/internal/version.Version=$(VERSION) -X github.com/muhammadbadar1998/als-sim/internal/version.Commit=$(COMMIT) -X github.com/muhammadbadar1998/als-sim/internal/version.Date=$(DATE)

.PHONY: build run test race fmt vet verify smoke uat clean

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/als-sim

run:
	$(GO) run ./cmd/als-sim

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

fmt:
	gofmt -w .

vet:
	$(GO) vet ./...

verify:
	bash scripts/verify.sh

smoke:
	bash scripts/dashboard_smoke.sh

uat:
	bash scripts/dashboard_uat.sh

clean:
	rm -rf bin
