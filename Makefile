GO ?= go
BIN := bin/cbt-go

.PHONY: check fmt vet test test-race build run db-up db-down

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

build:
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN) ./cmd/server

run:
	set -a; . ./.env; set +a; $(GO) run ./cmd/server

db-up:
	docker compose up -d mysql

db-down:
	docker compose down
