# Handoff 2026-12-17 (Claude)

## Status
- Kode HO-333 dan HO-341 belum di-commit (64 berkas berubah, 15 baru). Sesi ini tidak commit; menunggu keputusan owner.
- Build, vet, gofmt bersih. `make test-race`: semua ok kecuali `TestAdmin_ResetSandi` sekali (flaky, lulus saat diulang; lihat HO-342 di `docs/HANDOFF.md`).
- TODO.md: BS-08/09, UJ-05, SE-07, PW-04 disinkronkan ke `[r]`.

## Terbuka
- Review sesi bersih: HO-332/333/341 (BS-11..15, UJ-03, UI-09, SE-11, UJ-07, RU-01, UJ-08, PW-04b).
- Uji impor bank end-to-end di browser; pantau flaky `TestAdmin_ResetSandi` (kini mencetak err).
- Data `cbt_go`: 9 ruang dan 327 penempatan dari uji HO-341.
- Owner: peran pengawas per ruang (P2), berita acara gabungan beda jenjang, kartu login ruang/kursi, uji beban LAN.

## Langkah berikutnya
1. Commit bila owner setuju (format `<ID> <ringkasan>; HO-<n>`, sebut semua ID).
2. Review sesi bersih.

Env: Go di `~/.local/go/bin`; DSN tes dari `.env`.
Siap di-clear.
