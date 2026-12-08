# BS-06a: Salin soal antarujian (domain, tanpa UI) [DB]
Eksekutor: Gemini
Dep: BS-02a [x] (LayananSoal, kunciUjianDanCekBerjalan), AU-05 [x] (akses). Dipecah dari BS-06 (pola G-043): pemilih soal di halaman = BS-06b setelah GV-02.
Konteks: TODO BS-06 dan BS-07, G-051, pola `internal/bank/soal.go` (pakai ulang `kunciUjianDanCekBerjalan`, `formatBobot`, objek/akses yang sama). Hasil HO-095 (audit N+1): fungsi ini WAJIB berjumlah query tetap.

## Kontrak (sudah ditulis Claude, JANGAN diubah)
`internal/bank/salin_kontrak.go` (baca utuh: galat, tanda tangan, aturan 1-5) dan `audit.AksiSoalSalin` di `internal/audit/audit.go`.

## Implementasi `internal/bank/salin.go` (baru)
Ikuti aturan 1-5 di kontrak, sesuai urutannya. Catatan:
- Placeholder `IN (...)` dan VALUES banyak baris dibangun dengan `strings.Builder` + `?` (pola `impor.go` MS-03a); tidak boleh ada interpolasi nilai.
- Bobot: baca `bobot` sebagai teks/desimal lalu tulis ulang apa adanya, atau lewat `formatBobot` dari bilangan seratus; hasil salinan harus sama persis dengan asal (uji).
- `opsi`/`kunci` NULL (essay_kertas) tetap NULL; `gambar` NULL tetap NULL.
- Error dibungkus `fmt.Errorf("bank: <konteks>: %w", err)`; galat domain dikembalikan apa adanya.

## Tes wajib `internal/bank/salin_test.go` [DB]
`TestSalin_Sukses` (3 soal: PG, menjodohkan, essay_kertas; ujian tujuan sudah punya 2 soal -> urutan 3,4,5 mengikuti urutan ASAL, bukan urutan argumen; semua kolom sama persis termasuk bobot dan gambar; ID baru berbeda; soal asal tidak berubah; satu baris log_aktivitas `soal.salin` dengan detail asal_id dan jumlah, tanpa pertanyaan/kunci),
`TestSalin_BedaMapel` (ErrSalinBedaMapel, 0 soal baru),
`TestSalin_SoalBukanMilikAsal` (satu ID dari ujian lain -> ErrInputSoal, 0 soal baru),
`TestSalin_MasukanTidakSah` (asal == tujuan, kosong, duplikat ID, lebih dari MaksSoalPerUjian -> ErrInputSoal),
`TestSalin_MelebihiBatasTujuan` (tujuan 199 soal + salin 2 -> ErrInputSoal, tetap 199),
`TestSalin_TujuanBerjalan` (sesi `sedang_ujian` di tujuan -> ErrSoalTerkunci 409; sesi berjalan di ASAL tetap boleh),
`TestSalin_Akses` (guru pengampu mapel boleh; guru lain -> galat akses yang sama dengan BS-02a; admin boleh),
`TestSalin_UjianTidakAda` (asal atau tujuan tidak ada -> ErrSoalTidakAda).

File boleh diubah: `internal/bank/salin.go` (baru), `internal/bank/salin_test.go` (baru), `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: `internal/bank/salin_kontrak.go`, `soal.go`, `tipe.go`, `validasi.go` (hanya dipakai), `internal/audit/**`, `internal/testdb/**` dan `internal/db/**` (Codex paralel di PL-13), `internal/sesi/**`, paket lain, `go.mod`.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `CBT_WAJIB_DB=1 go test -race -count=1 ./internal/bank`, `make check` DENGAN `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`; keluaran asli ditempel.
Di luar scope: halaman pemilih soal (BS-06b), salin lintas mapel, salin gambar sebagai berkas baru, hitung ulang nilai bila tujuan sudah punya sesi `selesai` (BS-07 butir NL-02, belum dikerjakan untuk Buat/Ubah juga).
