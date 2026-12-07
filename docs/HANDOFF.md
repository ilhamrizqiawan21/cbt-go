# HANDOFF.md: jurnal pekerjaan (append-only, entri terbaru di BAWAH)

Setiap agen (Claude, Codex, Gemini) WAJIB menambah satu entri setiap selesai bekerja atau berhenti di tengah jalan, agar agen atau sesi berikutnya bisa melanjutkan tanpa menebak.

## Template
```
### HO-<nomor> | <YYYY-MM-DD> | <Agen> | <ID TODO>
Status: selesai | sebagian | terblokir | menunggu review
Dikerjakan: <ringkas, apa yang berubah>
File: <daftar file>
Bukti: <perintah yang dijalankan + ringkasan keluaran asli>
Belum diverifikasi: <jujur>
Keputusan terkait: <G-xxx atau "tidak ada">
Lanjutan: <langkah berikut + siapa>
```

---

### HO-001 | 2026-12-07 | Claude | PL-01, PL-02, PL-03, DB-01, AC-00
Status: selesai
Dikerjakan: Fondasi repo dari nol. Server Go 1.26 (graceful shutdown), config env dengan default LAN, router stdlib + `/healthz` + header keamanan + CrossOriginProtection, runner migrasi ter-embed, skema inti 00001, kontrak `PencatatPelanggaran`, dokumen tim AI, paket eksekusi disalin ke `docs/eksekusi/`.
File: `cmd/server`, `internal/{config,db,httpx,sesi}`, `migrations/`, `web/`, `Makefile`, `docker-compose.yml`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `docs/*`.
Bukti: di container `golang:1.26`: `make check` lulus (4 paket ok), `make test-race` lulus, `make build` menghasilkan `bin/cbt-go`.
Belum diverifikasi: migrasi 00001 belum dijalankan ke MySQL nyata; `verifikasi.sh` belum dijalankan (belum ada commit, govulncheck belum terpasang). Go belum terpasang di host.
Keputusan terkait: G-001..G-006
Lanjutan: owner centang `eksekusi/02-KEPUTUSAN.md`; Codex mengerjakan PL-09 (uji migrasi MySQL); Claude menulis kontrak PL-06, AU-01, SE-01, BS-01.

### HO-002 | 2026-12-07 | Claude | (perencanaan)
Status: selesai
Dikerjakan: Remote `origin` → github.com/ilhamrizqiawan21/cbt-go (repo kosong, belum di-push). TODO rinci per komponen (`docs/TODO.md`, 15 komponen). Jurnal HANDOFF dan aturan wajib pencatatan.
File: `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`, `docs/ROADMAP.md`, `AGENTS.md`
Bukti: `git remote -v` menunjukkan origin; `git ls-remote` kosong.
Belum diverifikasi: –
Keputusan terkait: G-012, G-013, G-014
Lanjutan: owner commit + push awal; lalu PL-09 (Codex).

### HO-003 | 2026-12-07 | Claude | DB-02, DB-03, DB-04 + dokumen produk
Status: selesai
Dikerjakan: PRD v1 (tujuan, FR/NFR yang dipetakan ke ID TODO, alur, pertanyaan terbuka), ERD (mermaid + mesin status), SCHEMA (kamus data, bentuk JSON soal/jawaban, invariants), ARCHITECTURE, kerangka DESIGN yang merujuk standar-ui-project + antislop. Migrasi 00001 direvisi mengikuti PRD.
File: `docs/{PRD,ERD,SCHEMA,ARCHITECTURE,DESIGN,TODO,DECISION}.md`, `AGENTS.md`, `migrations/00001_init.sql`
Bukti: 00001 diterapkan ke container `mysql:8.4` (TZ +07:00) dan ke-16 tabel terbentuk tanpa error. Percobaan pertama menemukan CHECK `ck_sl_pemilik` ditolak karena kolomnya dipakai FK dengan ON DELETE CASCADE, jadi constraint itu dihapus dan aturannya dipindah ke aplikasi. `make check` dijalankan ulang (lihat commit).
Belum diverifikasi: runner `db.Migrate` (kode Go) belum diuji ke MySQL; itu PL-09. DESIGN.md masih kerangka.
Keputusan terkait: G-015, G-016, G-017, G-018 (menunggu)
Lanjutan: owner memilih mode antislop dan mengonfirmasi O-4; Claude mengerjakan UI-01; Codex mengerjakan PL-09.
