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

## Revisi 1 (review HO-092)
Ubah HANYA yang di bawah; file boleh diubah sama dengan di atas.
1. MAJOR `impor_baca.go:64-70`: nomor `Baris` CSV harus nomor baris FISIK di file (kontrak `BarisImpor.Baris`). `encoding/csv` membuang baris yang benar-benar kosong dan sel berkutip bisa memuat baris baru, jadi penghitung `barisKe++` bergeser. Pakai `cr.FieldPos(0)` sesudah setiap `Read` (baris fisik awal rekaman). Tes baru: CSV `"nis,nama,kelas\n001,A,7A\n\n\n002,B,7B\n"` -> Baris 2 dan 5; satu sel berkutip berisi baris baru -> baris rekaman sesudahnya ikut benar. XLSX tetap memakai nomor baris lembar (periksa: baris kosong di tengah lembar tidak menggeser nomor; tambahkan tes bila belum ada).
2. MAJOR `impor_test.go:326`: `TestImpor_KueriTidakNPlusSatu` gagal di `go test -race` (73,5 s, batas 60 s; tanpa -race 13 s). Batas waktu hanya berlaku TANPA race detector: tambah `internal/master/race_aktif_test.go` (`//go:build race`, `const raceAktif = true`) dan `race_mati_test.go` (`//go:build !race`, `const raceAktif = false`); di tes, `t.Logf` durasi dan `t.Fatalf` hanya bila `!raceAktif`. Fungsi tetap wajib selesai untuk 500 baris di kedua mode.
3. MINOR `go.mod`: `excelize/v2` dipakai langsung tetapi bertanda `// indirect`, dan `go.sum` belum lengkap. Jalankan `go mod tidy`; tempel `go mod tidy -diff` kosong.
4. MINOR `impor.go:47,106,135`: `barisGagal` tidak dipakai (`_ = barisGagal`). Hapus.
5. MINOR `impor.go:119-134`: baris yang punya galat lain (mis. kelas tidak ada) tidak diberi galat "NIS sudah terdaftar" walau NIS-nya ada di DB (NIS-nya sudah ikut di query). Laporkan galat DB untuk SEMUA baris yang NIS-nya sah dan bukan duplikat file, tetap satu query, tetap urut Baris lalu Kolom. Tes: satu baris dengan NIS terdaftar + kelas tidak ada -> dua galat (nis, kelas).
Kriteria terima: sama dengan di atas, ditambah `go mod tidy -diff` kosong dan `CBT_WAJIB_DB=1 go test -race -count=1 ./internal/master` hijau.

## Revisi 2 (review HO-094)
1. BLOCKER `impor_baca.go:70` (`barisKe, _ := cr.FieldPos(0)` sebelum cek `err`): bila `Read` mengembalikan galat parse, `FieldPos(0)` PANIK (`out of range index passed to FieldPos`), dibuktikan untuk kutip liar di sel pertama, kutip tak tertutup, teks sesudah kutip, dan galat di baris header. Kontrak `BacaImpor` mewajibkan ErrFileImpor, bukan panik. Perbaikan: panggil `FieldPos(0)` HANYA bila `err == nil`; pada galat pakai `csv.ParseError.StartLine` (atau `Line` bila StartLine 0).
2. Tes wajib (gagal dulu = panik): `TestBacaImpor_CSVRusak` tabel minimal 3 kasus di atas, data di baris 2 -> `errors.Is(err, ErrFileImpor)`, pesan memuat "baris 2", tanpa panik. Header rusak (`"a"x,b`) -> ErrFileImpor.
3. Bukti `make check` di HO-093 berjalan TANPA `TEST_DATABASE_DSN` (master 0.124s, auth 3.892s = tes [DB] dilewati). Ulangi dengan `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`, lalu tempel keluarannya.
Kriteria terima: tes Revisi 2 gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `CBT_WAJIB_DB=1 go test -race -count=1 ./internal/master`, `make check` dengan DB, `make vuln`.
