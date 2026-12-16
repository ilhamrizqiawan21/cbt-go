# Handoff sesi 2026-12-16 (Claude), lanjutan HO-333

## Keputusan (tercatat di docs/DECISION.md G-120)
- Owner setuju batas JS 56 KB dan impor bank hanya XLSX/CSV (DOCX ditunda; `.xls` lama tidak didukung; template Excel/CSV sudah ada di halaman impor).
- `deploy/cbt-backup.sh`: unggahan tak terbaca -> backup SQL tetap terbit, keluar kode 2 (sebagian).
- Skor essay dipertahankan saat tipe soal berubah (hanya soal bertipe essay yang menghitungnya). Penghapusan skor di `bank.Ubah` (HO-332) dicabut: `internal/bank/soal.go` dikembalikan ke HEAD (tanpa diff).

## Status
- `make check` penuh: semua lulus kecuali 2 tes, keduanya sudah diperbaiki dan lulus ulang: `deploy` (TetapTerbitJikaUnggahanGagal) dan `penilaian` (HitungUlangSetelahUbahSoal). `go test` ulang `./internal/penilaian ./internal/bank ./deploy` lulus; gofmt/vet bersih.
- Browser (fixture, playwright) terverifikasi: cache soal UI-09, pratinjau guru, bank/impor/pratinjau tema gelap di 1280 dan 360, tanpa scroll horizontal, konsol bersih. Fixture dihentikan.
- `make test-race` dijalankan di latar belakang, log `/tmp/claude-1000/s/468910141976/scratchpad/race.log` (baris `exit=`); hasil belum dibaca saat handoff.

## File diubah sesi ini
- `deploy/cbt-backup.sh`, `deploy/backup_test.go`, `docs/DECISION.md` (G-120), `internal/bank/soal.go` (kembali ke HEAD; index staged ikut direset).

## Terbuka
- Baca `race.log`; bila ada race, telusuri sebab sebelum mengubah.
- Belum: antislop-ui (hanya bila owner minta), review sesi bersih HO-332 dan HO-333, uji impor end-to-end di browser (unggah, pratinjau, simpan; baru tes Go), entri `docs/HANDOFF.md` (jurnal HO) untuk sesi ini, commit (hanya bila owner minta).
- Status TODO tertinggal: PW-04, SE-07, NL-03, LP-03, UJ-05, BS-08/09.

## Langkah berikutnya
1. Cek `race.log`. 2. Tulis entri jurnal `docs/HANDOFF.md`. 3. Review sesi bersih, lalu commit bila owner minta.

## Env
Go di `~/.local/go/bin`; DSN tes dari `.env` (AGENTS.md); fixture `scripts/fixture-sesi.go` :18088 (hentikan SIGTERM); login siswa 409 bila perangkat lain aktif <1 menit (fitur audit).

Siap di-clear.
