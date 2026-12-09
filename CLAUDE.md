# CLAUDE.md
Baca `AGENTS.md` dulu. Claude di repo ini = arsitek, desainer UI, eksekutor kode, dan reviewer (G-078). Owner memilih model per sesi (mis. Sonnet untuk eksekusi, Opus untuk review/rancangan).

Alur tetap (tanpa tiket; acuan tunggal `docs/TODO.md`):
1. Ambil item teratas `docs/TODO.md` bagian C. Rincian di bagian E; bila status antrean `perlu rinci`, lengkapi dulu subtugas, tes wajib, file boleh diubah, dan di luar scope di bagian E, plus kontrak di `*_kontrak.go` bila perlu.
2. Status `[~]`, tes dulu (bukti gagal), implementasi sekecil mungkin, `make check` dengan DSN uji + `CBT_WAJIB_DB=1` (lihat memori lingkungan tes), `make test-race` bila menyentuh sesi/goroutine.
3. UI: Playwright 360/1280 px terang/gelap + skill antislop, mengikuti `~/Projects/standar-ui-project` dan `docs/DESIGN.md`.
4. Entri `docs/HANDOFF.md` (nomor HO berikutnya), status `[r]`.
5. Review terpisah memakai "Prompt review" `docs/eksekusi/04-PROMPT.md` (file:baris + BLOCKER/MAJOR/MINOR). LULUS -> `[x]`, perbarui bagian C, commit. Push oleh owner.
6. Keputusan teknis diputuskan Claude lalu dicatat di `docs/DECISION.md` (append-only, "Diputuskan Claude (delegasi owner)"); keputusan produk ditanyakan ke owner.
