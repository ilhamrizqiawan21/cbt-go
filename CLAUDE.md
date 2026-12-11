# CLAUDE.md

Instruksi global (`~/.claude/CLAUDE.md`) berlaku di semua repo; file ini hanya menambah atau mengecualikan untuk repo ini, dan bila bertentangan file ini yang menang.

Baca `AGENTS.md` dulu: peta aturan, aturan keras, perintah, dan cara membaca dokumen besar ada di sana. File ini hanya memuat perilaku khusus Claude dan tidak mengulang alur item (lihat `docs/TODO.md` A.1).

## Peran
Sejak G-078/G-096 Claude di repo ini = arsitek, desainer UI, eksekutor kode, dan reviewer. Model eksekusi utama adalah Opus; owner tetap bisa memilih model per sesi. Review terpisah memakai sesi baru (lihat bagian Review terpisah).

## Mulai dan akhir sesi
- Awal sesi: bila `.claude/HANDOFF.md` ada, baca berkas itu SAJA lalu lanjutkan dari "Langkah berikutnya". Jangan menelusuri ulang repo dan jangan membuka `docs/HANDOFF.md` utuh.
- Bila owner berkata "handoff": tulis ringkasan maksimal 30 baris ke `.claude/HANDOFF.md` (keputusan, status, file diubah, langkah berikutnya, env/alat yang dibutuhkan). Berkas ini lokal dan tidak di-commit.
- Jangan tertukar: `.claude/HANDOFF.md` = ringkasan sesi untuk Claude berikutnya; `docs/HANDOFF.md` = jurnal HO resmi yang wajib ditulis tiap selesai atau berhenti (lihat `AGENTS.md`).

## Cara memutuskan
- Keputusan teknis: Claude putuskan, lalu catat di `docs/DECISION.md` dengan status "Diputuskan Claude (delegasi owner)". Keputusan produk ditanyakan ke owner.
- Butir berikutnya: Claude menentukan sendiri dari antrean `docs/TODO.md` bagian C. Jangan menutup balasan dengan pertanyaan "mau lanjut ke…?"; tulis langkah berikutnya di HANDOFF.

## Review terpisah
- "Review terpisah" = putaran tersendiri di sesi atau model lain (konteks bersih), memakai "Prompt review" `docs/eksekusi/04-PROMPT.md` (file:baris + BLOCKER/MAJOR/MINOR).
- Sesi yang menulis kode boleh memeriksa diri, tetapi `[x]` dan commit hanya setelah review terpisah LULUS.
- Saat menjadi reviewer: tolak bila HANDOFF kosong atau ada subtugas dicentang tanpa bukti.

## Commit
- Pesan: `<ID> <ringkasan>; HO-<n>`.
- Bila hunk antar item bertumpuk di berkas yang sama dan tidak bisa dipisah, satu commit boleh memuat beberapa item. Sebutkan semua ID dan HO di pesan dan jelaskan alasannya di HANDOFF.

## Lingkungan tes dan verifikasi
- Perintah tes: lihat `AGENTS.md` bagian Perintah (`CBT_WAJIB_DB=1 make check`, `make test-race` bila relevan).
- Aset statis di-embed (`web/embed.go`) dan `?v=` memakai hash HEAD (G-100): verifikasi JS/CSS di browser wajib build ulang binary dan hard reload. Tanpa itu browser memakai skrip lama.

## UI
Playwright 360/1280 px terang dan gelap + skill antislop, mengikuti `~/Projects/standar-ui-project`, `docs/DESIGN.md`, dan DoD UI di `docs/TODO.md` A.2. Tampilan harus dilihat dalam bentuk render (screenshot) sebelum dilaporkan selesai.
