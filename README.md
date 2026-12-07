# cbt-go
Aplikasi CBT (ujian berbasis komputer) untuk jaringan LAN sekolah. Go 1.26 + MySQL 8.

Status: **fondasi** — server, konfigurasi, migrasi skema inti, kontrak pelanggaran. Belum ada fitur ujian.
Aplikasi **belum siap dipakai ujian** sampai gate G1–G3 di `docs/ROADMAP.md` lulus.

## Mulai
```bash
make db-up
cp .env.example .env
make run            # buka http://localhost:8080/healthz
make check
```

## Dokumen
- `AGENTS.md` — aturan & pembagian tim AI (Claude / Codex / Gemini)
- `docs/ROADMAP.md` — urutan pekerjaan dan siapa eksekutornya
- `docs/DECISION.md` — keputusan arsitektur (append-only)
- `docs/WORKFLOW_TIM_AI.md` — format tiket, laporan, review
- `docs/eksekusi/` — paket temuan dari perbandingan dengan CBT-Sekolah
