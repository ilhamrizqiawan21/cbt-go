GO ?= go
BIN := bin/cbt-go
VERSI ?= $(shell git describe --tags --always --dirty)
GOVULNCHECK_VERSI ?= v1.10.0

.PHONY: check fmt vet test test-race test-db build release vuln run db-up db-down

## check: gerbang wajib sebelum laporan selesai
check: fmt vet test

fmt:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt belum bersih:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

test:
	$(GO) test -count=1 ./...

test-race:
	$(GO) test -race -count=1 ./...

test-db:
	CBT_WAJIB_DB=1 $(GO) test -count=1 -p 4 ./...

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-X main.versi=$(VERSI)" -o $(BIN) ./cmd/server

release:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w -X main.versi=$(VERSI)" -o "dist/cbt-go-$(VERSI)-linux-amd64" ./cmd/server
	cd dist && sha256sum "cbt-go-$(VERSI)-linux-amd64" > SHA256SUMS

vuln:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSI) ./...

run:
	set -a; . ./.env; set +a; $(GO) run ./cmd/server

db-up:
	docker compose up -d mysql

db-down:
	docker compose down
