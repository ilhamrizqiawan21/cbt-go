GO ?= go
BIN := bin/cbt-go
VERSI ?= $(shell git describe --tags --always --dirty)
GOVULNCHECK_VERSI ?= v1.10.0

.PHONY: check fmt vet test test-race test-db build release vuln run db-up db-down apk apk-cek perbarui-bukti-aplikasi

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

## apk: APK ujian Android bertanda tangan rilis (EB-01, G-123); butuh toolchain scripts/android-env.sh
## Timpa: make apk APK_VERSI=1.0.1 APK_KODE=2 APK_NAMA="CBT MTsN 1" APK_SERVER=http://10.0.0.2:8080/
APK_VERSI ?= 1.2.0
APK_KODE ?= 3
APK_NAMA ?= CBT Ujian
APK_SERVER ?= http://192.168.1.10:8080/
apk:
	@test -f "$${CBT_KEYSTORE_PROPS:-$$HOME/.config/cbt-go/rilis.properties}" || { echo "keystore rilis tidak ada (lihat EB-00)"; exit 1; }
	. scripts/android-env.sh && cd android && ./gradlew --no-daemon -q testDebugUnitTest lintRelease assembleRelease \
		-Pcbt.versiNama="$(APK_VERSI)" -Pcbt.versiKode="$(APK_KODE)" -Pcbt.namaAplikasi="$(APK_NAMA)" -Pcbt.serverBawaan="$(APK_SERVER)"
	mkdir -p output
	cp android/app/build/outputs/apk/release/app-release.apk "output/cbt-ujian-$(APK_VERSI).apk"
	. scripts/android-env.sh && apksigner verify --print-certs "output/cbt-ujian-$(APK_VERSI).apk" | grep -E "Signer #1 certificate (DN|SHA-256)"
	cd output && sha256sum "cbt-ujian-$(APK_VERSI).apk"

## perbarui-bukti-aplikasi: salin ulang akar dan daftar cabut key attestation Google
## (EB-07, G-127) ke internal/perangkat/data; jalankan di mesin berinternet sebelum rilis.
perbarui-bukti-aplikasi:
	curl -fsS -m 60 -o internal/perangkat/data/akar-google.json https://android.googleapis.com/attestation/root
	curl -fsS -m 60 -o internal/perangkat/data/cabut-google.json https://android.googleapis.com/attestation/status
	go test ./internal/perangkat/ -run TestDataGoogleTerbaca

## apk-cek: tes unit + lint modul Android tanpa membuat APK rilis
apk-cek:
	. scripts/android-env.sh && cd android && ./gradlew --no-daemon -q testDebugUnitTest lintDebug
