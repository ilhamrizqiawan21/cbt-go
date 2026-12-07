#!/usr/bin/env bash
# Gerbang verifikasi. Jalankan dari mana saja di dalam repo cbt-go.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
mkdir -p /tmp/cbt-verif
gagal=0
jalan() {
  local nama="$1"; shift
  echo "== $nama"
  if "$@" >"/tmp/cbt-verif/$nama.log" 2>&1; then echo "LULUS"
  else echo "GAGAL (lihat /tmp/cbt-verif/$nama.log)"; tail -20 "/tmp/cbt-verif/$nama.log"; gagal=1; fi
}
jalan check make check
jalan race make test-race
jalan build make build
if command -v govulncheck >/dev/null; then jalan vuln govulncheck ./...
else echo "== vuln"; echo "GAGAL: govulncheck belum terpasang (go install golang.org/x/vuln/cmd/govulncheck@latest)"; gagal=1; fi
echo "== tes yang di-skip"
export CBT_WAJIB_DB=1
if ! go test -p 1 -count=1 -v ./... >/tmp/cbt-verif/verbose.log 2>&1; then echo "GAGAL: go test -v"; gagal=1; fi
if grep -- '--- SKIP' /tmp/cbt-verif/verbose.log; then echo "GAGAL: ada tes SKIP"; gagal=1; else echo "tidak ada baris SKIP"; fi
[ "$gagal" -eq 0 ] && echo "VERIFIKASI LULUS" || echo "VERIFIKASI GAGAL"
exit "$gagal"
