# MS-03b: Halaman impor siswa [UI]
Eksekutor: Gemini (G-067). Pri: P0. Dep: MS-03a [x] (domain `BacaImpor`, `TulisTemplateImpor`, `PratinjauImpor`, `SimpanImpor`), MS-02b [x] (halaman siswa).
Konteks: antrean C no. 1 (tabel `siswa`, G-073). G-049 (impor + excelize), G-074 (rancangan halaman ini), pedoman akses data `docs/ARCHITECTURE.md` bagian DB-05, contoh halaman terbaru `internal/halaman/guru.go` dan `mapel.go`.

## Kontrak (sudah ditulis Claude, JANGAN diubah)
- `internal/halaman/kontrak.go`: `PengimporSiswa`, `PenyimpanPratinjau`, `UmurPratinjauImpor`, `MaksPratinjauImpor`, tanda tangan `BaruPratinjauMemori`, `Deps.Impor`, `Deps.Pratinjau`, bagian "Rute MS-03b impor siswa".
- `internal/master/impor_kontrak.go` (MS-03a, tidak berubah).

## Langkah
1. `internal/halaman/pratinjau.go` (baru): `BaruPratinjauMemori` sesuai kontrak (mutex, jam disuntikkan, token `crypto/rand` 16 byte hex, sekali pakai, buang kedaluwarsa lalu tertua).
2. `internal/halaman/impor.go` + `web/templates/halaman/impor.html` (baru): rute dan tampilan sesuai kontrak. Satu template dengan tiga keadaan (unggah, pratinjau, hasil) boleh; data halaman satu struct.
3. Form unggah: `enctype="multipart/form-data"`, `<input type="file" name="berkas" accept=".csv,.xlsx" required>` di dalam `.field` + `.label`. Langkah 1-3 cukup sebagai `<ol>` biasa; jangan membuat komponen stepper baru.
4. `pasang.go`: lima rute admin (GET unggah, GET template.csv, GET template.xlsx, POST pratinjau, POST simpan). Rute statis `/admin/siswa/impor...` harus tidak bentrok dengan `POST /admin/siswa/{id}`: buktikan dengan tes `POST /admin/siswa/impor` tidak masuk handler ubah siswa.
5. `siswa.html`: tombol "Impor siswa" di bilah-alat. `cmd/server/main.go`: `Impor: masterLayanan`, `Pratinjau: halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, time.Now)`.
6. Kelas CSS hanya yang ada (`tabel`, `tabel-bungkus`, `angka`, `kartu`, `field`, `label`, `input`, `galat`, `peringatan-galat`, `tombol`, `tombol-utama`, `kosong`, `meta`); cek di `app.css` sebelum dipakai. Bila input file butuh gaya, satu aturan `.input[type=file]` dengan token yang ada.

## Tes wajib (tulis dulu, tunjukkan gagal)
Go `internal/halaman/pratinjau_test.go`:
1. Taruh/Ambil sukses sekali; Ambil kedua -> false. Pelaku lain -> false DAN entri pemilik tetap ada. Kedaluwarsa (jam maju 15 menit + 1 detik) -> false. Penuh (`maks` + 1) -> entri tertua hilang, terbaru ada. Token 32 karakter hex, dua token berbeda. `go test -race` dengan Taruh/Ambil bersamaan dari 20 goroutine.
Go `internal/halaman/impor_test.go` (tiruan `PengimporSiswa`, penyimpan nyata dengan jam tiruan):
2. Tanpa login 303 `/login`; guru/siswa 403 untuk kelima rute.
3. GET unggah 200 dengan tautan template + keterangan kolom; tanpa kelas -> "Buat kelas dulu" (pakai `Deps.Kelas` tiruan kosong).
4. Template CSV dan XLSX: status 200, Content-Type dan Content-Disposition persis kontrak, isi diawali header `nis,nama,kelas,pin` (CSV) / file XLSX yang bisa dibaca `master.BacaImpor` dengan 0 baris.
5. POST ekstensi `.txt` -> 400 + "Pilih file .csv atau .xlsx."; body > batas -> 413 + "File lebih dari 5 MB."; CSV rusak (header salah) -> 400 + "File tidak bisa dibaca." + rincian.
6. POST CSV dengan galat -> 200, tabel galat, TANPA form simpan, penyimpan TIDAK berisi entri. CSV bersih -> 200, form simpan dengan token, tabel maksimal 100 baris + "dan N baris lainnya" (uji dengan 150 baris), PIN dari file TIDAK muncul di HTML (uji dengan PIN unik di file, `strings.Contains` body false).
7. POST simpan token sah -> 200, `Cache-Control: no-store`, PIN mentah muncul di tabel hasil, `SimpanImpor` dipanggil dengan baris dan format yang sama dengan pratinjau; token dipakai ulang -> 303 `?pesan=pratinjau-kedaluwarsa`; token pelaku lain -> 303 sama; `ErrImporBerGalat` -> 409 + galat terbaru tanpa tombol simpan.
8. `POST /admin/siswa/impor` tidak bentrok dengan `POST /admin/siswa/{id}` (langkah 4).
`cmd/server/main_test.go`: `GET /admin/siswa/impor` tanpa login -> 303 `/login`.

Playwright (`playwright-cli`, DB `cbt_test_*` dengan 2 kelas, dihapus sesudahnya; data sintetis; tempel angka asli):
9. Unduh template CSV -> isi 30 siswa (10 dengan PIN, 20 kosong) -> unggah -> pratinjau 30 baris, PIN "Dari file"/"Dibuat otomatis" -> simpan -> hasil 30 baris dengan PIN -> salah satu siswa ber-PIN otomatis login di `/siswa/login` dengan PIN dari tabel hasil.
10. File dengan NIS ganda + kelas tidak ada -> tabel galat dengan nomor baris benar; tidak ada siswa tersimpan (hitung baris DB sebelum/sesudah).
11. XLSX 2000 baris (dibuat skrip) -> pratinjau menampilkan 100 baris + "dan 1900 baris lainnya" -> simpan; tempel waktu pratinjau dan waktu simpan (detik).
12. Tombol kembali browser sesudah simpan lalu kirim ulang -> "Pratinjau sudah kedaluwarsa..." (sekali pakai), tidak ada siswa ganda.
13. 360 px dan 1280 px, terang dan gelap, untuk keadaan unggah, pratinjau dengan galat, dan hasil: ukur `scrollWidth <= clientWidth` pada `document.documentElement` (tabel boleh bergulir di dalam `.tabel-bungkus`); screenshot SESUDAH transisi selesai.

## Bukti mutasi (tempel, kembalikan)
a. `Ambil` tidak menghapus entri -> tes 1 dan 12 FAIL.
b. Pratinjau menampilkan PIN dari file -> tes 6 FAIL.
c. `Ambil` dengan pelaku lain menghapus entri pemilik -> tes 1 FAIL.

## File
Boleh diubah: `internal/halaman/pratinjau.go` (baru), `internal/halaman/pratinjau_test.go` (baru), `internal/halaman/impor.go` (baru), `internal/halaman/impor_test.go` (baru), `web/templates/halaman/impor.html` (baru), `web/templates/halaman/siswa.html`, `internal/halaman/pasang.go`, `web/static/css/app.css` (hanya bila perlu, token yang ada), `cmd/server/main.go`, `cmd/server/main_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: file kontrak, migrasi, semua file `internal/master/*` (domain MS-03a tetap; bila ada cacat domain, BERHENTI dan laporkan), `go.mod`/`go.sum`, `.env.example`.

## Kriteria terima
Tes gagal dulu (tempel), `gofmt -l cmd internal` kosong (cek keluaran), `go vet ./...`, `go test -race ./internal/halaman`, `make check` dengan DSN uji + `CBT_WAJIB_DB=1` SESUDAH edit terakhir, Playwright 9-13 dengan angka asli, Design Gate + Delivery Gate antislop berupa ukuran + screenshot, entri HANDOFF.

## Di luar scope
Kartu login cetak (MS-05), unduh daftar PIN sebagai file, impor guru/soal, perbarui siswa yang sudah ada lewat impor (NIS yang sudah ada = galat, sesuai MS-03a).
