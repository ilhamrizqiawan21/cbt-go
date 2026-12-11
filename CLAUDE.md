# CLAUDE.md

Instruksi global (`~/.claude/CLAUDE.md`) berlaku penuh sebagai default (peran, cara kerja, handoff, UI). File ini hanya memuat fakta khusus repo dan tidak menimpa aturan global.

Baca `AGENTS.md` untuk peta aturan, aturan keras, perintah, dan cara membaca dokumen besar. Alur item ada di `docs/TODO.md` A.1.

## Fakta repo
- Handoff sesi mengikuti global: `.claude/HANDOFF.md` (lokal, tidak di-commit). Jangan tertukar dengan `docs/HANDOFF.md` = jurnal HO resmi yang ditulis tiap selesai atau berhenti (lihat `AGENTS.md`).
- Pesan commit: `<ID> <ringkasan>; HO-<n>`. Bila hunk antar item bertumpuk di berkas yang sama, satu commit boleh memuat beberapa item; sebut semua ID dan HO di pesan.
- Perintah tes: lihat `AGENTS.md` bagian Perintah (`CBT_WAJIB_DB=1 make check`, `make test-race` bila relevan).
- Aset statis di-embed (`web/embed.go`) dan `?v=` memakai hash HEAD (G-100): verifikasi JS/CSS di browser wajib build ulang binary dan hard reload.

## UI
Acuan UI hanya dua: `~/Projects/standar-ui-project` (global + `projects/cbt-sekolah/`) dan skill `antislop-ui`. Selebihnya mengikuti bagian 4 instruksi global.
