# MS-03a: Impor siswa CSV/XLSX (domain, tanpa UI) [DB]
Eksekutor: Gemini
Dep: MS-02a [x], MS-01a [x]. Dipecah dari MS-03 (pola G-043): halaman unggah, pratinjau, dan tombol unduh template = MS-03b setelah GV-02. Dipakai MS-05 (kartu login memakai PIN dari SimpanImpor).
Konteks: TODO MS-03, G-049 (excelize + batas), G-028/G-030 (PIN 6 digit argon2id), pola `internal/master/siswa.go` (pakai ulang `normalisasiSiswa`, `polaPIN`, `bangkitkanPIN`, `nomorMySQL`).

## Kontrak (sudah ditulis Claude, JANGAN diubah)
`internal/master/impor_kontrak.go` (baca utuh: konstanta, galat, tipe, tanda tangan fungsi) dan `audit.AksiSiswaImpor` di `internal/audit/audit.go`.

## Dependensi baru
`go get github.com/xuri/excelize/v2@latest` (G-049). Laporkan versi yang terpasang dan keluaran `govulncheck`. Tidak boleh ada dependensi lain.

## 1. `internal/master/impor_baca.go` (fungsi murni)
`BacaImpor(r, f)`:
- Baca lewat `io.LimitReader(r, MaksUkuranImpor+1)`; lebih dari MaksUkuranImpor -> ErrFileImpor.
- CSV: `encoding/csv`, buang BOM UTF-8, pemisah `,` lalu bila header hanya 1 kolom coba ulang dengan `;` (Excel lokal Indonesia), `FieldsPerRecord = -1`, `LazyQuotes = false`.
- XLSX: `excelize.OpenReader(bytes.NewReader(b), excelize.Options{UnzipSizeLimit: MaksUnzipImpor, UnzipXMLSizeLimit: MaksUnzipImpor})`, lembar PERTAMA (`GetSheetList()[0]`), `Rows` iterator, `Close` keduanya. Sel diambil sebagai teks tampilan (NIS berawalan 0 harus utuh bila sel bertipe teks).
- Header sesuai `KolomImpor` (lihat komentar kontrak). Kolom wajib nis, nama, kelas.
- Baris yang semua selnya kosong setelah TrimSpace dilewati (tidak dihitung). Lebih dari MaksBarisImpor baris data -> ErrFileImpor (berhenti membaca begitu lewat).
- Galat dibungkus `fmt.Errorf("%w: <alasan bahasa Indonesia>", ErrFileImpor)`. Format tidak dikenal -> ErrFileImpor.
`TulisTemplateImpor(w, f)`: hanya baris header `nis,nama,kelas,pin` (CSV) atau lembar "Siswa" dengan header yang sama dan kolom nis/pin berformat teks (XLSX). Tanpa baris isian palsu.

## 2. `internal/master/impor.go`
`PratinjauImpor(ctx, baris)`: tanpa menulis apa pun, maksimal DUA query (tidak N+1):
- per baris: `normalisasiSiswa` (NIS/nama), PIN kosong atau `polaPIN`; galat -> GalatBaris kolom terkait, pesan Indonesia.
- NIS duplikat DI FILE: galat pada kemunculan kedua dst., pesan menyebut baris pertama.
- Satu query `SELECT nis FROM siswa WHERE nis IN (...)` -> galat "NIS sudah terdaftar".
- Satu query `SELECT id, nama FROM kelas` (tabel kecil), cocokkan nama TrimSpace tidak peka huruf -> KelasID; tidak ada -> galat kolom kelas.
- Satu baris boleh punya beberapa galat. Urutan Galat menurut Baris lalu Kolom.
- `len(baris) > MaksBarisImpor` -> ErrFileImpor.
`SimpanImpor(ctx, pelakuID, baris, f)`:
1. Jalankan PratinjauImpor; ada galat -> `(nil, hasil, ErrImporBerGalat)`.
2. Bangkitkan PIN yang kosong, hitung semua hash SEBELUM transaksi dengan `PekerjaHashImpor` goroutine (errgroup TIDAK boleh, dependensi baru; pakai sync.WaitGroup + channel), batal bila ctx batal.
3. `db.DalamTx`: INSERT berkelompok maks 500 baris per statement; duplikat NIS (balapan dengan admin lain, `nomorMySQL == kodeDuplikat`) -> rollback semua dan `ErrNISDipakai`; kelas terhapus di tengah (FK) -> rollback, ErrInputSiswa. Ambil ID dengan `SELECT id, nis FROM siswa WHERE nis IN (...)` di tx (jangan bergantung urutan LastInsertId berkelompok).
4. SATU `audit.Catat` di tx yang sama: Aksi `AksiSiswaImpor`, Objek "siswa", detail `{"jumlah": n, "format": f}`; TANPA NIS/nama/PIN.
5. Kembalikan `[]SiswaTerimpor` (urut menurut Baris) + hasil.

## Tes wajib
`impor_baca_test.go` (tanpa DB): CSV koma, CSV titik koma, BOM, header beda huruf/urutan, tanpa kolom pin, kolom asing -> ErrFileImpor, kolom wajib hilang, baris kosong dilewati, 2000 baris lolos dan 2001 ditolak, > 5 MB ditolak, XLSX dibuat di tes dengan excelize (NIS teks "00123" utuh), XLSX rusak (byte acak) -> ErrFileImpor, template CSV/XLSX bisa dibaca ulang BacaImpor dengan 0 baris.
`impor_test.go` [DB]: `TestImpor_NISDuplikatDiFile`, `TestImpor_NISSudahAdaDiDB`, `TestImpor_KelasTidakAda`, `TestImpor_PINTidakSah`, `TestImpor_PratinjauTidakMenulis`, `TestImpor_SimpanSemuaAtauTidak` (satu baris galat -> 0 siswa baru, ErrImporBerGalat), `TestImpor_SimpanSukses` (PIN file dipakai, PIN kosong dibangkitkan 6 digit, `auth.Cocok(hash, pin)` benar, satu baris log_aktivitas tanpa PIN/NIS di detail), `TestImpor_BalapanNIS` (NIS dimasukkan langsung via SQL sesudah pratinjau sebelum tx: simpan gagal ErrNISDipakai, 0 siswa baru), `TestImpor_KueriTidakNPlusSatu` (500 baris tetap selesai; jumlah query dipatok bila ada helper, selain itu cukup ukur waktu < 60 detik dan catat di HANDOFF).

File boleh diubah: `internal/master/impor_baca.go`, `impor_baca_test.go`, `impor.go`, `impor_test.go` (semua baru), `go.mod`, `go.sum`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: `internal/master/impor_kontrak.go`, `siswa.go` (hanya dipakai, tidak diubah), `internal/audit/**`, `internal/sesi/**` (Codex paralel), paket lain.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `CBT_WAJIB_DB=1 go test -race -count=1 ./internal/master`, `make check`, dan `make vuln` (atau govulncheck dalam verifikasi.sh) hijau; keluaran asli ditempel.
Di luar scope: halaman/handler unggah dan unduh template (MS-03b), kartu login (MS-05), memperbarui siswa yang sudah ada lewat impor (ditolak sebagai galat NIS sudah terdaftar).
