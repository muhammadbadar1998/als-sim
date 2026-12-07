GO ?= go
BIN := bin/als-sim

.PHONY: build run test race fmt vet verify smoke uat clean

build:
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN) ./cmd/als-sim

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
