# CLAUDE.md

Instruksi global (`~/.claude/CLAUDE.md`) berlaku penuh sebagai default (peran, cara kerja, handoff, UI). File ini hanya memuat fakta khusus repo dan tidak menimpa aturan global.

Baca `AGENTS.md` untuk peta aturan, aturan keras, perintah, dan cara membaca dokumen besar. Alur item ada di `docs/TODO.md` A.1.

## Fakta repo
- Handoff sesi mengikuti global: `.claude/HANDOFF.md` (lokal, tidak di-commit). Jangan tertukar dengan `docs/HANDOFF.md` = jurnal HO resmi yang ditulis tiap selesai atau berhenti (lihat `AGENTS.md`).
- Pesan commit: `<ID> <ringkasan>; HO-<n>`. Bila hunk antar item bertumpuk di berkas yang sama, satu commit boleh memuat beberapa item; sebut semua ID dan HO di pesan.
- Perintah tes: lihat `AGENTS.md` bagian Perintah (`CBT_WAJIB_DB=1 make check`, `make test-race` bila relevan).
- Aset statis di-embed (`web/embed.go`) dan `?v=` memakai hash HEAD (G-100): verifikasi JS/CSS di browser wajib build ulang binary dan hard reload.

## Eksekusi paralel (wajib)
Setiap langkah yang memuat dua perintah shell independen atau lebih dijalankan lewat skill `parallel-exec` (`node ~/.claude/skills/parallel-exec/scripts/par.mjs "label::perintah" ...`), bukan satu per satu. Contoh gabungan umum: `gofmt -l` + `go vet` + `go test` paket yang berubah + build fixture.
- Tetap berurutan: edit lalu tes, dan dua perintah yang berbagi DB tes (`TEST_DATABASE_DSN`), port (fixture `:18088`/`:18091`, `make run`), atau direktori keluaran yang sama. Paket Go yang memakai DB tes yang sama jangan diparalelkan manual; biarkan `go test ./...` yang mengaturnya.
- Suite penuh (`make check` ±7 menit) dijalankan di latar belakang; kerjakan langkah independen lain selagi menunggu, jangan polling.
- Baca kegagalan tiap perintah sampai sebabnya jelas sebelum menyimpulkan hasil gabungan.

## UI
Acuan UI hanya dua: `~/Projects/standar-ui-project` (global + `projects/cbt-sekolah/`) dan skill `antislop-ui`. Selebihnya mengikuti bagian 4 instruksi global.

Model harian = Opus (effort medium); `/effort low` untuk edit kecil, `/effort high` hanya untuk bug sulit/rancangan. Sonnet boleh untuk langkah mekanis.

Hemat konteks:
- Satu sesi = satu item TODO; setelah entri HANDOFF selesai, sarankan `/clear`.
- Jangan baca ulang file yang baru diedit; jangan baca file docs besar penuh, pakai offset/limit atau Grep.
