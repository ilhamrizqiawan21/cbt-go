# Handoff 2026-12-11 (UI-10a..e selesai, di-commit dan di-push; OP-03 berikutnya)

## Keputusan
- G-097..G-100 di `docs/DECISION.md`. G-100: UI-10d dipecah, sisa audit jadi UI-10e; aset statis di-embed (`web/embed.go`) dan `?v=` = hash HEAD, jadi verifikasi JS/CSS di browser wajib build ulang + hard reload.
- Fokus setelah Esc: dialog dibuka server lewat navigasi (`?ubah=`/`?hapus=`/`?tambah=`/`?reset=`), jadi fokus sebelum `showModal()` adalah BODY. `dasar.js` `cariPemicu()` mencari tautan pemicu dan memfokuskannya saat `close`.
- Owner: Claude menentukan sendiri butir berikutnya, tanpa pertanyaan penutup (memori `jangan-tanya-butir-berikutnya`).

## Status
- UI-10a..e = `[r]` (HO-255..HO-261), menunggu review terpisah dengan "Prompt review" `docs/eksekusi/04-PROMPT.md`; LULUS -> `[x]`, perbarui bagian C.
- Di-commit sebagai SATU commit karena hunk antar item bertumpuk di berkas yang sama (tidak bisa dipisah per item). Dikecualikan: `.claude/` (lokal) dan `deploy/backup_test.go` (tes OP-03 merah-dulu).
- Bukti: `make check` + DB hijau di semua paket kecuali `deploy` (merah: `deploy/cbt-backup.sh` belum ada, OP-03). Audit browser: 20 halaman x 360/1280 x terang/gelap, 0 kegagalan kontras/overflow/nama aksesibel.
- `make test-race` tidak dijalankan (tidak menyentuh sesi/goroutine).

## Masalah terbuka
- Dialog POST Kelas/Ujian/Guru/Siswa tidak diuji di browser (hanya tes handler; Mapel diuji di browser).
- Urutan Tab diaudit lewat skrip (urutan DOM, tanpa tabindex positif), bukan menekan Tab per elemen.
- Temuan audit lama: nama sekolah/logo di sidebar masih kotak "CBT" (MS-09b); "Cetak kartu" tanpa menu sendiri di Siswa; `docs/DESIGN.md` masih menyebut sprite 37 ikon (sekarang 40).

## Langkah berikutnya
1. Review terpisah UI-10a..e (sesi/model lain), lalu `[x]`.
2. OP-03 backup + uji restore (antrean 18, rincian G-093 di TODO bagian E): buat `deploy/cbt-backup.sh` + unit/timer systemd sampai `deploy/backup_test.go` hijau (tes sudah ditulis dulu, tinggal di-commit bersama implementasinya).
3. Lalu PW-05..PW-08, LP-05.

## Env dan alat
- Tes: `export PATH=$PATH:~/.local/go/bin; export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"; CBT_WAJIB_DB=1 make check`. Tanpa `tr -d` kutip, DSN gagal login.
- Browser: `go run ./scripts/fixture-sesi.go --serve --demo --addr :8791` (admin `fixture-admin` / `FixtureAdmin123!`, guru `fixture-sesi-guru` / `FixtureSandi123!`). Hentikan dengan `kill -TERM $(pgrep -x fixture-sesi)`.
- Skrip audit kontras/Tab/overflow: scratchpad sesi (`audit.js`), mungkin sudah terhapus; logikanya dirangkum di HO-261.
