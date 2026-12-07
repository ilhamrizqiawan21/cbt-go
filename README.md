# cbt-go
Aplikasi CBT (ujian berbasis komputer) untuk jaringan LAN sekolah. Go 1.26 + MySQL 8.

Status: **fondasi**: server, konfigurasi, migrasi skema inti, kontrak pelanggaran. Belum ada fitur ujian.
Aplikasi **belum siap dipakai ujian** sampai gate G1–G3 di `docs/ROADMAP.md` lulus.

## Mulai
```bash
make db-up
cp .env.example .env
make run            # buka http://localhost:8080/healthz
make check
```

## Membuat admin pertama
Migrasi tidak menyertakan akun bawaan. Buat admin pertama secara interaktif di terminal (kata sandi minimal 12 karakter, tidak di-echo):
```bash
DATABASE_DSN='cbt:<password>@tcp(127.0.0.1:3307)/cbt_sekolah_go?parseTime=true&loc=Asia%2FJakarta&time_zone=%27%2B07%3A00%27' \
  go run ./cmd/server admin buat --username admin
```

## Tes Database
Tes `[DB]` memakai paket `internal/testdb` yang membuat database sementara `cbt_test_<rand8>` di MySQL nyata dan menghapusnya di `t.Cleanup`.
```bash
make db-up
export TEST_DATABASE_DSN='cbt:<password>@tcp(127.0.0.1:3307)/cbt_sekolah_go_test?parseTime=true&loc=Asia%2FJakarta&time_zone=%27%2B07%3A00%27'
make test-db
```
Jika `TEST_DATABASE_DSN` kosong saat `CBT_WAJIB_DB=1` atau `CI` aktif, tes `[DB]` akan gagal (`t.Fatal`). Tanpa variabel tersebut, tes `[DB]` dilewati (`t.Skip`).

Catatan hak akses: `scripts/init-test-db.sql` hanya dijalankan oleh MySQL saat volume `mysql-data` baru dibuat. Untuk volume lama yang sudah ada, jalankan GRANT manual:
```bash
docker compose exec mysql mysql -uroot -p... -e 'GRANT ALL PRIVILEGES ON `cbt\_test\_%`.* TO "cbt"@"%"; FLUSH PRIVILEGES;'
```

## Dokumen
- `AGENTS.md`: aturan & pembagian tim AI (Claude / Codex / Gemini)
- `docs/ROADMAP.md`: urutan pekerjaan dan siapa eksekutornya
- `docs/DECISION.md`: keputusan arsitektur (append-only)
- `docs/WORKFLOW_TIM_AI.md`: format tiket, laporan, review
- `docs/eksekusi/`: paket temuan dari perbandingan dengan CBT-Sekolah
