# MS-02b: Halaman siswa admin (CRUD, filter, paginasi, PIN sekali) + perbaikan pola MS-01b [UI]
Eksekutor: Gemini
Dep: MS-02a [x] (domain siswa), MS-01b [x] (pola CRUD), PL-15 [x].
Konteks: G-060 (pola CRUD staf), G-061 (tiket ini: PIN sekali tanpa redirect, filter lintas aksi, menu cocok terpanjang, remah grup, dialog `open`), HO-139 (tiga MINOR MS-01b), mockup A2 Siswa (`docs/mockups/png/a2-admin-siswa.png`), `docs/mockups/komponen.html`. Kolom "Selesai/Nilai" di A2 adalah ilustrasi rekap ujian, BUKAN bagian halaman ini (lihat kontrak untuk kolom).

## Kontrak (sudah ditulis Claude, JANGAN diubah)
`internal/halaman/kontrak.go`: `Remah.Grup`, `PengelolaSiswa`, `Deps.Siswa`, `MenuUntuk` (cocok terpanjang), "Pola CRUD staf" (atribut `open`), "Rute MS-02b", serta tanda tangan `master.NISSah`/`master.PINSah`. Baca seluruhnya.

## Bagian A: perbaikan pola (MINOR HO-139), kerjakan dulu
1. Dialog `open` tanpa JS: semua dialog yang dibuka server (kelas.html dan siswa.html) dirender dengan `open` + `data-buka-otomatis`; `dasar.js` untuk dialog itu: `d.close(); d.showModal();`. Perilaku `replaceState` saat tutup tetap.
2. `MenuUntuk` cocok terpanjang tanpa pengecualian Href (`menu.go:27-31` sekarang).
3. Remah grup: `partial/header.html` merender `Grup` sebagai teks biasa (tanpa `<a>`, tanpa `aria-current`); `kelas.go` memakai `{Label: "Data master", Grup: true}`; siswa sama.

## Bagian B: halaman siswa
- `internal/master/siswa.go`: tambah `NISSah`, `PINSah` (pembungkus `polaNIS`/`polaPIN`; NISSah melakukan TrimSpace dulu) + tes tabel di `siswa_test.go` (tanpa DB). Fungsi lain TIDAK diubah.
- `internal/halaman/siswa.go` (baru), `web/templates/halaman/siswa.html` (baru), `pasang.go` (5 rute), `menu.go` admin = [Beranda, Kelas, Siswa (`i-users`)], `cmd/server/main.go` `Siswa: <master.Layanan yang sama dengan Kelas>` (satu instance `master.BaruLayanan(conn)` dipakai keduanya).
- Teks dan perilaku persis seperti kontrak "Rute MS-02b". Tambahan:
  - Aksi Reset PIN memakai ikon `i-lock` (atau tambah Lucide `key-round` sebagai `i-key-round`), `aria-label="Reset PIN <nama>"`.
  - Dialog PIN: PIN tampil besar dengan `font-variant-numeric: tabular-nums`, `letter-spacing` lebar, dibungkus `<output>`; fokus awal di tombol "Selesai". Tidak ada tombol salin (butuh izin clipboard; di luar scope).
  - Field PIN di form tambah: `inputmode="numeric"`, `autocomplete="off"`, `maxlength="6"`, `pattern="[0-9]{6}"`, label "PIN (opsional)" dengan bantuan "Kosongkan agar dibuat otomatis".
  - Badge status memakai kelas badge komponen.html (Aktif = sukses, Nonaktif = netral).
  - Paginasi: `<nav aria-label="Halaman">`, halaman aktif `aria-current="page"`, sebelumnya/berikutnya nonaktif di ujung (`aria-disabled="true"`, bukan `<a href>`). Tampilkan maks 5 nomor di sekitar halaman aktif.

## Tes wajib (tulis dulu, tunjukkan gagal; tiruan `PengelolaSiswa`/`PengelolaKelas`, tanpa DB kecuali master)
`internal/halaman/siswa_test.go`:
1. Akses: tanpa login 303, guru 403 HTML, admin 200; nama/NIS ter-escape.
2. Filter: `?cari=nab&kelas=3&hal=2` diteruskan ke tiruan sebagai FilterSiswa{3,"nab",2}; `kelas=x`/`hal=-1` -> 0/1; hal > jumlah halaman -> halaman terakhir; cari 101 rune -> 400 + galat inline, tiruan DaftarSiswa tidak menerima cari itu.
3. Nomor urut global (hal 2 baris pertama = 51) dan teks "Menampilkan 51-100 dari 132 siswa"; paginasi aria benar di halaman pertama/terakhir.
4. Kosong tanpa filter vs dengan filter: teks berbeda sesuai kontrak; tanpa kelas -> "Buat kelas dulu" menaut `/admin/kelas?tambah=1`.
5. POST tambah sukses -> 200 (bukan 303), header `Cache-Control: no-store`, PIN tiruan muncul tepat sekali di body, TIDAK di header Location/URL; PIN kosong diteruskan "" ke tiruan; filter hidden dipertahankan di render.
6. POST tambah validasi: NIS `"a b"`, nama 151 rune multibita, kelas kosong, kelas id tak ada di daftar, PIN `"12a456"` -> 400, galat inline per field, tiruan tidak dipanggil; ErrNISDipakai -> 409 inline NIS.
7. POST ubah: checkbox aktif hilang -> aktif=false; ada -> true; sukses 303 ke `/admin/siswa?cari=..&kelas=..&hal=..&pesan=siswa-diubah` (urutan dari url.Values.Encode); nilai filter liar (`kelas=<script>`) tidak terbawa mentah.
8. POST reset-pin -> 200 no-store, PIN tampil, teks "keluar dari perangkat"; id tidak ada -> 404.
9. POST hapus: sukses 303 `pesan=siswa-dihapus`; ErrSiswaPunyaSesi -> 409 dialog hapus dengan pesan "Nonaktifkan saja lewat Ubah".
10. Log: tiruan logger (slog ke buffer) menerima galat 500 dari tiruan; buffer TIDAK memuat PIN pada alur sukses tambah/reset.
11. POST cross-site -> 403 (lewat `httpx.NewRouter`).
`internal/halaman/halaman_test.go` / `kelas_test.go`:
12. `TestMenuUntuk`: `/admin/siswa/x` -> hanya Siswa aktif; `/admin` -> hanya Beranda; `/adminx` -> tidak ada yang aktif; menu tidak punya pengecualian (tes dengan tabel menu tiruan bila perlu: Href `/a` dan `/a/b`, path `/a/b/c` -> hanya `/a/b`).
13. Remah grup: HTML kelas memuat "Data master" tanpa `<a` di sekitarnya dan tanpa `aria-current` pada label itu.
14. Dialog `?tambah=1` (kelas dan siswa) dirender dengan atribut `open`.
`internal/master/siswa_test.go`:
15. `TestNISSah`, `TestPINSah` tabel (spasi tepi, 32/33 karakter, karakter `./-`, huruf; PIN 5/6/7 digit, huruf).

## Bukti mutasi (wajib ditempel; kembalikan sesudahnya)
a. Sukses tambah memakai 303 dengan PIN di query -> tes 5 FAIL.
b. Hidden filter tidak dibawa di redirect ubah -> tes 7 FAIL.
c. MenuUntuk kembali ke "semua yang cocok aktif" -> tes 12 FAIL.
d. Dialog tanpa `open` -> tes 14 FAIL.

## Verifikasi browser (playwright-cli, DB `cbt_test_*` sintetis, hapus sesudahnya)
Data: 2 kelas, 120 siswa sintetis (nama "Siswa Uji 001"...; buat lewat SQL dengan hash PIN dari `BuatSiswa` atau lewat UI untuk sebagian). Alur: cari + filter kelas + pindah ke halaman 3 -> ubah satu siswa -> kembali ke halaman 3 dengan filter sama dan toast; tambah siswa tanpa PIN -> dialog PIN tampil, muat ulang halaman (F5) tidak menampilkan PIN lagi tanpa konfirmasi kirim ulang; reset PIN; hapus siswa yang punya `sesi_ujian` (sisipkan lewat SQL) -> 409. Matikan JS (`playwright-cli` konteks dengan `javaScriptEnabled: false`, atau `run-code`) dan buka `?tambah=1`: form tampil dan bisa dikirim. 360 px dan 1280 px, terang dan gelap: tabel bergulir di dalam `.tabel-bungkus`, paginasi tidak melebar halaman, target 44 px, konsol 0 galat. Tempel keluaran eval + path tangkapan layar (di luar repo).

File boleh diubah: `internal/halaman/siswa.go` (baru), `internal/halaman/siswa_test.go` (baru), `internal/halaman/kelas.go`, `internal/halaman/kelas_test.go`, `internal/halaman/menu.go`, `internal/halaman/pasang.go`, `internal/halaman/halaman_test.go`, `internal/master/siswa.go` (hanya NISSah/PINSah), `internal/master/siswa_test.go`, `web/templates/halaman/siswa.html` (baru), `web/templates/halaman/kelas.html`, `web/templates/partial/header.html`, `web/static/js/dasar.js`, `web/static/css/app.css`, `web/static/icons/ikon.svg`, `cmd/server/main.go`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: `internal/halaman/kontrak.go`, `internal/master/` selain dua fungsi + tesnya, `internal/sesi/**`, `internal/auth/**`, `internal/httpx/**`, migrasi, `go.mod`/`go.sum`. Codex mungkin sedang mengerjakan tiket API siswa/pelanggaran di `internal/httpx`/handler API: jangan sentuh.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `go test -race -count=3 ./internal/halaman ./cmd/server`, `CBT_WAJIB_DB=1 go test -race -count=2 ./internal/master`, `make check` DENGAN `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`; keluaran asli ditempel; bukti browser; Design Gate antislop.
Di luar scope: impor CSV/XLSX (MS-03b; tombol ekspor/impor di A2 TIDAK dibuat sekarang, R-24), aksi massal (MS-04), cetak kartu (MS-05), tombol salin PIN.
