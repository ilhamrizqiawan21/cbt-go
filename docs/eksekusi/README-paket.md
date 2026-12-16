# Paket Eksekusi CBT Go (6 Desember 2026)

> **ARSIP, bukan alur kerja (sejak G-078).** Alur kerja aktif ada di `AGENTS.md` dan `docs/TODO.md` A.1. `03-TODO.md` hanya arsip persyaratan (lihat `00-ADAPTASI.md`). Hanya `04-PROMPT.md` yang masih dipakai.

Menggantikan blueprint "CBT Next". Basisnya repo `cbt-go` yang sudah ada (commit f6215fb), dibandingkan dengan `CBT-Sekolah` (commit 64a9679).

## Cara pakai
1. Ekstrak folder ini menjadi `cbt-go/docs/eksekusi/`.
2. Baca `01-TEMUAN.md`, lalu setujui atau ubah `02-KEPUTUSAN.md`.
3. Beri agen eksekutor isi `04-PROMPT.md`.
4. Kerjakan `03-TODO.md` berurutan, satu item sekali, review diff sebelum lanjut.

## Apa yang sudah dan belum diverifikasi
- Dijalankan 6 Des (Go 1.26.6): `gofmt -l .` bersih; `go test ./internal/penilaian` lulus.
- TIDAK dijalankan: `make check` penuh, `make test-race`, `govulncheck`, uji beban, uji perangkat. Unduhan modul Go diblokir jaringan lingkungan peninjau.
- Temuan di `01-TEMUAN.md` berasal dari membaca kode; belum direproduksi dengan menjalankan aplikasi.
- Hasil "SIAP PRODUKSI" di docs/TODO.md (17 Okt) adalah catatan lama, tidak diulang, dan tidak membahas selisih dengan CBT-Sekolah sesudahnya.

Status paket: siap dieksekusi. Status aplikasi: **belum siap dipakai ujian** sampai gate G1-G3 lulus.
