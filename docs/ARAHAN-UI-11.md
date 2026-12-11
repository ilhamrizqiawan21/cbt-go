# ARAHAN UI-11: pematangan UI panel admin (eksekutor Codex)

Ditulis Claude (arsitek/desainer, delegasi owner) 2026-12-11, berdasar audit render nyata (fixture demo, Playwright 1280/360, terang/gelap) atas arahan owner: "frontend menu role admin masih jauh dari matang". Keputusan: G-102. Sumber aturan: `~/Projects/standar-ui-project` (rules 02, 03, 04, 06, 08, 11 + `projects/cbt-sekolah/`), `docs/DESIGN.md`, skill `antislop-ui`.

## 0. Cara kerja Codex (wajib dibaca)
- Kerjakan berurutan **UI-11a → UI-11h**. Satu item selesai (tes hijau + entri HO) baru pindah ke item berikutnya. Jangan lompat, jangan gabung.
- **Tidak commit, tidak push.** Setiap item: tulis entri `docs/HANDOFF.md` (`### HO-<n> | <tanggal> | Codex | UI-11x`) berisi perintah dan keluaran ASLI, daftar berkas diubah, screenshot yang dilihat, sisa masalah. Status item di `docs/TODO.md` bagian E: `[~]` saat mulai, `[r]` saat selesai.
- **Review dilakukan Claude SEKALI di akhir** setelah UI-11h `[r]` (permintaan owner). Jadi setiap item harus berdiri sendiri dan terbukti; jangan menunda bukti ke akhir.
- Tes: `export PATH=$PATH:~/.local/go/bin; export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"; CBT_WAJIB_DB=1 make check`. Jangan mencetak DSN.
- Browser: `go run ./scripts/fixture-sesi.go --serve --demo --addr :8791` (admin `fixture-admin` / `FixtureAdmin123!`, guru `fixture-guru-demo` / `FixtureGuru123!`). Aset di-embed: **build ulang + hard reload** setiap kali CSS/JS berubah (G-100), kalau tidak yang teruji skrip lama.
- Batas: tanpa dependensi baru, tanpa framework/bundler, tanpa migrasi, tanpa warna baru di luar `token.css` (kecuali yang disebut eksplisit di sini). CSP tetap `style-src 'self'` dan `script-src 'self'`: tidak ada `style=""` atau skrip inline.
- Yang berubah di template bersama ikut berlaku untuk `/guru/*`. Periksa juga halaman guru di UI-11h.
- Bila arahan di sini bertentangan dengan kode yang ditemukan, berhenti pada butir itu, tulis di HO, kerjakan butir lain. Jangan menebak keputusan produk.

## 1. Ringkasan temuan audit (bukti 2026-12-11)
| # | Tingkat | Temuan | Bukti |
|---|---|---|---|
| 1 | BLOCKER | Menu "Kartu login" 404 | `GET /admin/siswa/kartu` tanpa `?kelas=` → `Galat(404)` di `internal/halaman/kartu.go:74-77`; menu `menu.go:19` menaut tanpa parameter |
| 2 | MAJOR | Toast sukses tidak pernah hilang sendiri dan muncul lagi | Diukur: opasitas 1 setelah 7 dtk; `?pesan=` tetap di URL setelah ditutup → muncul lagi saat muat ulang dan Back. `partial/crud.html:1-12`, `dasar.js:7` |
| 3 | MAJOR | Toast menutupi tombol topbar (Keluar, tema) | `.wilayah-toast { top: var(--s-4) }` `app.css:231` |
| 4 | MAJOR | Aksi Tambah/Ubah/Hapus/Reset adalah `<a href>` yang memuat ulang seluruh halaman hanya untuk membuka dialog | `kelas.html:13,41,44` dan pola sama di siswa/guru/mapel/ujian/hub/soal (G-097) |
| 5 | MAJOR | Aset statis tanpa `Cache-Control`, ETag, Last-Modified, kompresi: tiap navigasi mengunduh ulang CSS 55 KB, JS, sprite (juga di layar ujian siswa) | `curl -I /static/css/app.css` ; `internal/httpx/router.go:29` |
| 6 | MAJOR | Bentrok kelas `.progres`: aturan PW-05 (`width:96px;height:8px`) menimpa batang progres layar ujian siswa | `app.css` baris ~437 vs ~638 (dua definisi `.progres`), dipakai `siswa-sesi.html:30` |
| 7 | MAJOR | Breadcrumb tidak seragam: kadang diawali grup non-tautan ("Data master", "Sistem", "Pemantauan"), kadang "Beranda" (monitor), Akun hanya "Akun"; ponsel hanya menampilkan item terakhir yang sama dengan H1 | `Remah` di 20 handler `internal/halaman/*.go` |
| 8 | MAJOR | Perataan tabel tidak sesuai standar owner | Header `th.kiri` di hasil, log, pelanggaran, rekap, pantau, impor, nilai-essay, siswa, soal; `tbody th` ikut berlatar header (kolom Ujian/Siswa ber-tint di Hasil, Pelanggaran, Pemantauan); bilangan bulat rata kanan (Hasil, Pemantauan); desimal (Bobot `2.00`) rata tengah |
| 9 | MAJOR | Tabel daftar di 360 px: NIS/Kelas patah 3 baris, tabel digulir ke samping | screenshot `/admin/siswa` 360 |
| 10 | MAJOR | Sidebar warna polos tanpa karakter (permintaan owner: beri pola) | – |
| 11 | MINOR | Dialog tanpa tombol tutup (X), tanpa kunci gulir body | standar rules/04 |
| 12 | MINOR | Bilah filter tidak seragam: Siswa/Kelas/Guru/Mapel tanpa label + "Terapkan" sekunder; Ujian/Log/Pelanggaran berlabel + 7 kontrol membungkus 2 baris + "Tampilkan" primer; tombol Tambah melayang sendirian (Ujian) | screenshot |
| 13 | MINOR | Siswa: kartu lipat "Impor siswa" di atas daftar + celah kosong ±60 px sebelum tabel; halaman impor sendiri sudah ada | `siswa.html:11-31` |
| 14 | MINOR | Halaman anak ujian (Soal, Kelas, Token, Nilai essay, Rekap, Pantau) kehilangan tab hub; hub punya tautan polos "Kembali ke daftar ujian" | screenshot `/admin/ujian/1/soal` |
| 15 | MINOR | Kolom aksi Soal tidak sejajar (panah naik/turun hilang di baris pertama/terakhir menggeser ikon) | screenshot soal |
| 16 | MINOR | Pengaturan: field berimpitan (tanpa jarak antar-field), judul bagian menempel | screenshot |
| 17 | MINOR | Pemantauan/Pelanggaran: 4 kartu angka seragam menempel ke tabel; batang progres abu-abu; "0%" turun ke baris bawah | screenshot |
| 18 | MINOR | Halaman galat 404 tanpa jalan keluar, judul Kapital Semua | `galat.html` |
| 19 | MINOR | `/favicon.ico` 404 di setiap halaman; `siswa.js` + `soal.js` dimuat di semua halaman admin | log server; `layout/admin.html:11-12` |
| 20 | MINOR | Log: baris setinggi 2-3 baris (Pelaku, Objek, Keterangan membungkus) | screenshot `/admin/log` |

## 2. Prinsip yang mengikat semua item
- **`<a>` hanya untuk navigasi** (pindah ke URL lain yang masuk akal dibuka di tab baru: menu, breadcrumb, tab hub, paginasi, header urut, "Hapus filter", "Buka rekap", "Pantau", unduh template). **Semua yang membuka dialog atau menjalankan aksi = `<button>`.** Ini definisi "jangan pakai href" dari owner.
- Satu fokus per layar, aksi utama halaman (Tambah …) selalu di kepala halaman kanan, satu tombol primer per layar.
- Spasi hanya token `--s-*`, ukuran huruf hanya `--text-*`. Tidak ada angka ajaib baru selain yang tertulis di arahan ini.
- Anggaran performa per halaman admin: tidak ada request baru selain favicon (yang menghapus 404); total JS bersama naik ≤ 4 KB (belum terkompresi) dari `dasar.js` hari ini; tidak ada polling baru; tidak ada `fetch` untuk membuka dialog kecuali pola "muat" di UI-11b.

---

## UI-11a Fondasi: toast, dialog, aset, bug kritis
**Berkas boleh diubah:** `web/static/js/dasar.js`, `web/static/js/{monitor,ujian}.js` (hanya pemanggilan toast), `web/static/css/app.css`, `web/templates/partial/{toast,crud}.html`, `web/templates/layout/{admin,dasar,siswa}.html`, `web/templates/galat.html`, `web/templates/halaman/{kartu,pantau,soal,nilai-essay,pengaturan,monitor,siswa-sesi}.html` (hanya bagian toast/progres/skrip), `internal/httpx/router.go` (+ tes), `internal/halaman/kartu.go` (+ tes), `internal/halaman/pasang.go` (favicon), `web/static/favicon.svg` (baru).

1. **Kartu login 404 (BLOCKER).** `GET /admin/siswa/kartu` tanpa `kelas` → 200 dengan keadaan baru `"pilih"`: kartu berisi `<form method="get">` select kelas (label "Kelas", opsi "VII-A (32 siswa)", dari `d.Kelas.DaftarKelas`) + tombol primer "Lanjut". `kelas` ada tapi tidak sah/tidak ada → tetap 404. Tanpa kelas sama sekali → state kosong "Belum ada kelas" + tautan ke `/admin/kelas`. Tes: tanpa parameter 200 + select; `kelas=abc` 404; `kelas=999` 404.
2. **Toast, satu mekanisme.** Di `dasar.js` buat API global `window.CBT_TOAST(pesan, jenis)` dengan `jenis` ∈ `sukses|info|peringatan|galat`:
   - Wadah tunggal `.wilayah-toast` (dibuat sekali bila belum ada, `role` tidak di wadah; wadah `aria-live="polite"`, untuk `galat`/`peringatan` toast ber-`role="alert"`, lainnya `role="status"`).
   - Isi: ikon (`i-circle-check` sukses, `i-info` info, `i-triangle-alert` peringatan, `i-circle-alert` galat), teks `<strong>`, tombol tutup (`aria-label="Tutup notifikasi"`).
   - Tutup otomatis: sukses/info 5 dtk, peringatan 8 dtk, galat tidak otomatis. Timer **jeda** saat `mouseenter`/`focusin`, lanjut saat `mouseleave`/`focusout`.
   - Maksimal 3 toast; yang tertua ditutup saat yang ke-4 datang.
   - Keluar: tambah `.is-keluar`, hapus elemen pada `transitionend` **dengan cadangan `setTimeout` 300 ms** (agar tetap hilang saat `prefers-reduced-motion` atau transisi tidak jalan). Ganti `CBT_TUTUP_TOAST` lama dengan ini (pertahankan nama lama sebagai alias agar `ujian.js` tidak patah).
   - Partial `toast-sukses` TIDAK lagi merender kotak toast; render `<template data-toast="sukses">{{.}}</template>`. Saat `DOMContentLoaded`, `dasar.js` membaca semua `template[data-toast]` → `CBT_TOAST(...)` → hapus template. Halaman yang menulis `.wilayah-toast` sendiri (`soal.html`, `nilai-essay.html`, `pengaturan.html`, `monitor.html`, `monitor.js`, `pantau`) dipindah ke pola ini/`CBT_TOAST`.
   - **URL dibersihkan segera** saat muat: bila ada `pesan` di query → `history.replaceState` tanpa `pesan` (parameter lain dipertahankan). Tambah `pageshow` (`event.persisted`) → hapus semua toast yang tersisa agar Back tidak menampilkan ulang.
   - Posisi staf: `top: calc(56px + var(--s-3) + env(safe-area-inset-top))`, `right: var(--s-4)`, lebar `min(360px, 100vw - 32px)`; ≤ 600 px: `left/right: var(--s-2)`, lebar penuh. Tidak pernah menutupi topbar. Toast siswa (`.wadah-toast` bawah tengah, AC-03) tetap, hanya memakai fungsi tutup yang sama.
   - Tes Playwright (skrip di HO): muncul → hilang sendiri ≤ 5,5 dtk; hover menahan; tombol tutup menghapus elemen ≤ 300 ms (juga dengan `reducedMotion: 'reduce'`); muat ulang dan Back tidak memunculkan lagi; URL tanpa `pesan`.
3. **Dialog standar** (`.dialog` semua halaman): kepala dialog = judul + tombol X (`tombol tombol-ikon tombol-hantu`, `aria-label="Tutup"`, `data-tutup-dialog`) rata kanan; `html:has(dialog[open]:modal) { overflow: hidden; }` (kunci gulir); `.dialog .isi { max-height: calc(100dvh - 160px); overflow-y: auto; }` agar kaki (Batal/Simpan) selalu terlihat. Dialog konfirmasi (hapus/reset) boleh ditutup klik backdrop; dialog form tidak (hindari kehilangan isian). Ubah partial `dialog-hapus` + semua dialog form secara konsisten.
4. **Bentrok `.progres`.** Ganti kelas PW-05 di `pantau.html` menjadi `.progres-soal`; aturan `.progres { width:96px … }` di akhir `app.css` dihapus. Gaya `.progres-soal`: `appearance:none; width:96px; height:8px; border:0; border-radius:4px; background: color-mix(in oklab, var(--border) 70%, transparent)` + `::-webkit-progress-bar` (latar sama), `::-webkit-progress-value` dan `::-moz-progress-bar` `background: var(--primary); border-radius:4px`. Sel progres: `display:inline-flex; align-items:center; gap: var(--s-2); white-space:nowrap` sehingga "0%" sebaris. Verifikasi screenshot layar ujian siswa 360: batang progres atas selebar layar, tinggi 4 px.
5. **Cache dan kompresi aset (`internal/httpx/router.go`).** Bungkus handler `/static/`:
   - Request dengan `?v=` sama dengan versi aset saat ini → `Cache-Control: public, max-age=31536000, immutable`.
   - `/static/fonts/*` (dirujuk CSS tanpa `?v`) → `Cache-Control: public, max-age=2592000`.
   - Lainnya → `Cache-Control: no-cache` + `ETag` dari hash isi (hitung sekali saat start, tidak per request); dukung `If-None-Match` → 304.
   - Kompresi gzip untuk `text/css`, `application/javascript`/`text/javascript`, `image/svg+xml` bila `Accept-Encoding` memuat gzip: hasil gzip dihitung **sekali** saat start dari FS embed (map path → []byte), header `Content-Encoding: gzip`, `Vary: Accept-Encoding`. Font woff2 tidak dikompresi ulang.
   - Versi aset: ambil dari sumber yang sama dengan fungsi template `aset` (`internal/tampilan/renderer.go`); jangan menduplikasi logika, ekspor satu fungsi.
   - Tes Go: header cache per jenis URL, 304 dengan ETag, gzip benar (dekompres = isi asli), tanpa `Accept-Encoding` tetap mentah, path di luar FS 404, header keamanan tetap ada.
6. **Favicon:** `web/static/favicon.svg` = kotak bersudut 6 px warna hex hasil konversi `oklch(0.5 0.2 275)` (`--primary` terang; hitung dan tulis nilainya di HO; satu-satunya warna literal yang diizinkan karena SVG favicon tidak membaca token) dengan teks "CBT" putih 700. `<link rel="icon" type="image/svg+xml" href="{{aset "favicon.svg"}}">` di tiga layout. Rute `GET /favicon.ico` → 301 ke URL aset itu. Tes rute.
7. **Font preload** di tiga layout: `<link rel="preload" href="/static/fonts/plus-jakarta-sans-latin-wght-normal.woff2" as="font" type="font/woff2" crossorigin>`. URL harus **persis** sama dengan yang diminta CSS (tanpa `?v`), buktikan di tab Network hanya 1 request font.
8. **Skrip per halaman:** hapus `siswa.js` dan `soal.js` dari `layout/admin.html`; tambah `{{block "skrip" .}}{{end}}` sebelum `</head>`(defer) seperti `layout/siswa.html`, lalu definisikan blok `skrip` hanya di halaman yang memakainya (cari pemakai dengan `grep -n "data-" web/static/js/{siswa,soal}.js` lalu cocokkan atributnya ke template).
9. **Halaman galat** (`galat.html`): lencana ikon 56 px (`i-search` untuk 404, `i-lock` untuk 403, `i-triangle-alert` untuk 500), judul kalimat biasa ("Halaman tidak ditemukan", "Akses ditolak", "Terjadi kesalahan"), teks 1 kalimat yang bisa ditindaklanjuti, `p.meta` "Kode 404", tombol primer "Kembali ke beranda" (`href="/"`) untuk SEMUA status, ditambah tombol sekunder "Muat ulang" (`<button data-muat-ulang>`, ditangani `dasar.js`) khusus 500. Teks judul berasal dari Go; ubah peta pesannya di Go dan tesnya.
10. **Skip-link** (belum ada): elemen pertama `<body>` di `layout/admin.html` = `<a class="lompat-konten" href="#konten-utama">Lompat ke konten</a>`; `<main class="konten" id="konten-utama" tabindex="-1">`. CSS: tersembunyi di luar layar, tampil di kiri atas (`z-index: var(--z-toast)`, latar `--card`, ring fokus) saat `:focus-visible`. Ikon status toast: `i-circle-check`, `i-info`, `i-triangle-alert`, `i-circle-alert` semuanya sudah ada di sprite.

## UI-11b Aksi tanpa href: dialog dibuka di klien
**Berkas boleh diubah:** `web/static/js/dasar.js`, `web/templates/partial/crud.html`, `web/templates/halaman/{kelas,siswa,guru,mapel,ujian,ujian-hub,soal}.html`, `internal/halaman/*_test.go` yang memeriksa tautan dialog. **Handler Go `?tambah=`/`?ubah=`/`?hapus=`/`?reset=` TIDAK dihapus**: tetap dipakai saat POST gagal validasi (dialog dirender terbuka dengan galat) dan sebagai deep link.

Kontrak markup (berlaku semua halaman):
```html
<!-- Tambah -->
<button type="button" class="tombol tombol-utama" data-buka-dialog="dlg-kelas-form"
        data-mode="tambah" data-aksi="/admin/kelas" data-judul="Tambah kelas" data-tombol="Simpan kelas">…</button>
<!-- Ubah: nilai field dari data baris (sudah ada di tabel) -->
<button type="button" class="tombol tombol-ikon tombol-kecil" data-buka-dialog="dlg-kelas-form"
        data-mode="ubah" data-aksi="/admin/kelas/3" data-judul="Ubah kelas" data-tombol="Simpan kelas"
        data-isi-nama="VII-A" data-isi-tingkat="7" aria-label="Ubah kelas VII-A" title="Ubah kelas VII-A">…</button>
<!-- Hapus / reset: satu dialog konfirmasi per halaman -->
<button type="button" class="tombol tombol-ikon tombol-kecil hapus" data-buka-dialog="dlg-kelas-hapus"
        data-aksi="/admin/kelas/3/hapus" data-judul="Hapus kelas VII-A?" aria-label="Hapus kelas VII-A" title="Hapus kelas VII-A">…</button>
<!-- Dialog yang datanya TIDAK ada di baris (daftar centang, banyak field): muat dari server -->
<button type="button" … data-muat-dialog="/admin/ujian?ubah=5">…</button>
```
Perilaku `dasar.js`:
1. Klik `[data-buka-dialog]`: ambil dialog; set `form.action = data-aksi`; set teks `[data-judul-dialog]` dan `[data-tombol-kirim]` bila atribut ada; untuk setiap `form.elements`: bila ada `data-isi-<name>` → isi nilainya (checkbox: `"1"` = checked; select: set `value`), bila tidak ada → kembali ke nilai bawaan dari atribut `data-bawaan` pada field (server merender `data-bawaan` untuk field yang punya nilai awal non-kosong, mis. tingkat "7"); hapus semua `.galat`, `[data-galat]`, `aria-invalid`, `.peringatan-galat` sisa render server; `showModal()`; fokus ke field pertama yang tidak `hidden`/`disabled`. Hidden input `kueri` (G-099) tetap dari server, jangan ditimpa.
2. Klik `[data-muat-dialog]`: tombol `aria-busy="true"` + `disabled`; `fetch(url, {credentials:'same-origin', headers:{'Accept':'text/html'}})`; `DOMParser`; ambil `dialog[data-buka-otomatis]` dari hasil; ganti dialog ber-`id` sama di dokumen (atau tambahkan ke `main` bila belum ada); `showModal()`. Gagal (status ≠ 200, jaringan, dialog tidak ditemukan) → `location.href = url` (cadangan, tidak diam).
3. Penutupan: fokus kembali ke tombol pemicu (simpan referensinya saat buka; native dialog sudah melakukannya, pastikan tetap benar setelah dialog diganti pada pola "muat"). `cariPemicu()` untuk dialog yang dibuka server (galat POST) dicocokkan ke `[data-buka-dialog][data-aksi="<action form>"]`, bukan lagi `a[href]`.
4. Tidak ada perubahan URL saat dialog dibuka di klien.

Penerapan (cek seluruhnya dengan `grep -nE 'href="[^"]*(tambah|ubah|hapus|reset)' web/templates -r` dan `grep -n 'Kueri.Aksi' web/templates -r`; hasil akhir: 0 pemicu dialog berupa `<a>`):
| Halaman | Pola |
|---|---|
| Kelas: tambah, ubah, hapus | `data-buka-dialog` |
| Siswa: tambah, ubah, reset PIN, hapus, aksi massal | `data-buka-dialog`; dialog "PIN siswa" setelah POST tetap dirender server |
| Guru: tambah, ubah, reset sandi, hapus | `data-buka-dialog` (mapel pengampu = teks di baris: bila form ubah guru memuat daftar centang mapel, pakai `data-muat-dialog`) |
| Mapel: tambah, ubah, hapus, kelola pengampu | tambah/ubah/hapus `data-buka-dialog`; kelola pengampu `data-muat-dialog` |
| Ujian (daftar + hub): tambah, ubah, hapus | tambah `data-buka-dialog`; ubah `data-muat-dialog` (kelas/acak/token tidak ada di baris); hapus `data-buka-dialog` |
| Soal: hapus | `data-buka-dialog`. Naik/turun tetap `<form method="post"><button>` (sudah aksi POST). Tambah/ubah soal = halaman penuh (override cbt-sekolah), boleh tetap `<a>` karena navigasi |
| State kosong "Tambah …" | sama dengan tombol Tambah di kepala halaman |

Tes: tes render Go diperbarui (cari `data-buka-dialog`, `data-aksi`, nilai `data-isi-*` ter-escape: nama berisi `"<'&` tetap aman); Playwright per halaman di atas: buka ubah → nilai terisi benar → simpan → toast → baris berubah; buka tambah setelah ubah → field kosong/bawaan (tidak membawa nilai baris sebelumnya); galat validasi POST → dialog terbuka dengan galat, Esc → fokus ke tombol pemicu; hitung request jaringan saat membuka dialog `data-buka-dialog` = 0.

## UI-11c Tabel sesuai standar owner
**Berkas boleh diubah:** `web/static/css/app.css`, `web/templates/partial/crud.html`, semua template halaman yang memuat `<table class="tabel">`, `internal/halaman/*` (hanya format angka desimal dan tes), `internal/tampilan/renderer.go` (fungsi template `desimal`).

Aturan (standar `rules/03` + keputusan owner):
- **Semua `<th>` di `<thead>` rata tengah**, termasuk kolom nama dan kolom yang bisa diurut. Hapus kelas `kiri`/`kanan` dari `thead th` di seluruh template.
- Isi rata tengah secara bawaan. **Kiri**: nama orang, judul ujian/soal/mapel, teks panjang (keterangan, daftar mapel, pertanyaan). **Kanan**: desimal saja (bobot, rata-rata, nilai) dengan `tabular-nums`. Bilangan bulat (jumlah, peserta, durasi) tengah.
- Selektor latar header dibatasi: `.tabel thead th` (bukan `.tabel th`). `tbody th[scope=row]` tampil seperti `td` (latar transparan, bobot 500, garis atas `--border`). Hapus aturan khusus `tabel-rekap tbody th` / `tabel-log tbody th` yang jadi berlebih.
- Tinggi baris 40 px, padding sel 8 × 12 px. Sel yang berisi `.aksi` (tombol 32 px): `padding-block: 4px`. Sel entitas boleh dua baris "judul + `.meta`" (Ujian, Siswa di Pelanggaran); sel lain satu baris: `white-space:nowrap` untuk kode/NIS/tanggal/IP, teks panjang pakai `.sel-potong` + `title` berisi teks penuh.
- Kolom "No" sempit (`width: 56px`), teksnya "No" (bukan "No."). Kolom pilih 44 px. Kolom Aksi selalu punya header "Aksi" dan berada paling kanan.
- Kolom aksi sejajar: `.aksi { display:inline-grid; grid-auto-flow:column; grid-auto-columns: var(--control-h-sm); gap: var(--s-1); }`. Bila satu baris tidak punya aksi tertentu (panah naik di baris pertama Soal), render `<span class="slot-aksi" aria-hidden="true"></span>` selebar 32 px agar ikon lain tidak bergeser.
- Desimal: fungsi template `desimal` (koma Indonesia, 2 angka: `2,00`, `13,50`; nilai kosong `–`). Pakai untuk Bobot dan Rata-rata/nilai.
- Hover baris tetap; tanpa zebra, tanpa garis vertikal.

Matriks per tabel (header semua tengah; yang tertulis = perataan isi):
| Halaman | Kiri | Kanan | Lainnya tengah |
|---|---|---|---|
| Kelas | Nama kelas | – | No, Tingkat, Jumlah siswa, Aksi |
| Siswa | Nama siswa | – | Pilih, No, NIS (nowrap), Kelas (nowrap), Status, Aksi |
| Guru | Nama guru, Mapel (potong) | – | No, Username, Status, Aksi |
| Mapel | Nama mapel, Guru pengampu | – | No, Kode, Aksi |
| Ujian | Ujian (+meta mapel) | – | Jadwal, Durasi, Kelas, Token, Status, Aksi |
| Soal | Pertanyaan | Bobot | No, Tipe, Aksi |
| Hasil & rekap | Ujian (+meta) | Rata-rata | Status, Peserta, Selesai, Essay, Aksi ("Buka rekap" `tombol tombol-kecil`) |
| Ujian berlangsung | Ujian (+meta) | – | Peserta, Mengerjakan, Selesai, Terkunci, Offline, Pelanggaran, Progres soal, Aksi |
| Pelanggaran | Siswa (+meta NIS), Ujian | – | Waktu (nowrap), Kelas, Jenis, Perangkat |
| Log aktivitas | Pelaku (potong 20ch), Aksi, Keterangan (potong) | – | Waktu (nowrap), Objek, IP |
| Rekap, Nilai essay, Impor (pratinjau) | nama siswa, teks | nilai/skor desimal | sisanya |

**Ponsel (≤ 600 px):** satukan tiga salinan mode kartu (`tabel-rekap`, `tabel-nilai-essay`, `tabel-log`) menjadi satu kelas generik `.tabel-responsif` pada `.tabel-bungkus`: `thead` disembunyikan aksesibel, tiap `tr` kartu 2 kolom, sel entitas (`[data-utama]`) melebar penuh di atas, label dari `data-label` (`td[data-label]::before`), kolom Aksi melebar penuh di bawah rata kanan dengan tombol 44 px, kolom No disembunyikan. Pasang `.tabel-responsif` + `data-label` di SEMUA tabel daftar pada matriks. Hasil: 0 gulir horizontal di 360 px, tidak ada NIS yang patah.

Tes: tes render per halaman memeriksa tidak ada `thead th` berkelas `kiri|kanan`, kolom Aksi ada, `data-label` lengkap; tes unit `desimal`. Playwright 360 + 1280 semua halaman matriks (scrollWidth == innerWidth).

## UI-11d Breadcrumb merata
**Berkas boleh diubah:** `internal/halaman/kontrak.go` (tipe `Remah`), semua handler yang mengisi `Remah`, `web/templates/partial/header.html`, `app.css`, tes.

- Hapus field `Grup` dari `Remah` dan cabangnya di `header.html`. Buat satu pembangun `remahStaf(awal string, langkah ...Remah) []Remah` yang selalu menaruh `{Label:"Beranda", Href: awal}` di depan (`awal` = `/admin` atau `/guru`). Beranda sendiri: `[{Label:"Beranda"}]`.
- Aturan: semua item kecuali terakhir punya `Href`; item terakhir tanpa `Href` → `aria-current="page"`; label terakhir = H1 halaman (atau nama tab untuk halaman anak ujian).
- Peta wajib (admin; guru sama dengan awalan `/guru` untuk rute yang ada):

| Rute | Remah |
|---|---|
| `/admin` | Beranda |
| `/admin/pemantauan`, `/admin/pelanggaran`, `/admin/log`, `/admin/kelas`, `/admin/siswa`, `/admin/guru`, `/admin/mapel`, `/admin/hasil`, `/admin/pengaturan`, `/admin/ujian` | Beranda › {label menu} |
| `/admin/siswa/kartu` | Beranda › Kartu login |
| `/admin/siswa/impor` | Beranda › Siswa › Impor siswa |
| `/admin/ujian/{id}` | Beranda › Daftar ujian › {judul} |
| `/admin/ujian/{id}/{soal,kelas,token,nilai-essay,rekap,monitor}` dan halaman pantau per ujian | Beranda › Daftar ujian › {judul} › {nama tab} |
| `/admin/ujian/{id}/nilai-essay/impor` | … › {judul} › Nilai essay › Impor |
| `/akun/sandi` | Beranda › Ganti kata sandi |
- Render: `<nav aria-label="Breadcrumb"><ol class="remah">`; item pertama ikon `i-house` 16 px + teks "Beranda"; pemisah = `<svg class="ikon remah-pemisah" aria-hidden="true"><use …#i-chevron-right>` (12 px, `--muted-foreground`) di dalam `<li aria-hidden="true">`; label panjang dipotong `max-width: 24ch` elipsis + `title`.
- ≤ 1023 px: hanya tampil item **induk langsung** sebagai tautan kembali: ikon `i-chevron-left` + label induk (target sentuh 44 px). Item lain dan item terakhir disembunyikan (H1 sudah menyebutnya). Di Beranda (tanpa induk) tampil teks "Beranda".
- Tes: satu tes tabel yang merender setiap rute GET staf di atas (admin dan guru) dan memeriksa urutan label, `href` semua kecuali terakhir, `aria-current` di terakhir, tidak ada item non-tautan di tengah.

## UI-11e Kepala halaman dan bilah filter seragam
**Berkas boleh diubah:** `app.css`, `partial/crud.html` (`bilah-cari`), template halaman daftar (kelas, siswa, guru, mapel, ujian, log, pelanggaran, hasil, pemantauan, ujian-hub), handler hanya bila data filter perlu dihitung (jumlah filter aktif).

- **Kepala halaman** (semua halaman staf): `.kepala-halaman` = flex `justify-content: space-between; align-items:flex-end; flex-wrap:wrap; gap: var(--s-3)`. Kiri: H1 + `p.meta`. Kanan `.aksi-kepala`: aksi halaman (primer paling kanan, sekunder di kirinya). ≤ 600 px: `.aksi-kepala` lebar penuh, tombol `flex:1`. Pindahkan tombol Tambah dari `.bilah-alat .dorong` ke sini (Kelas, Siswa, Guru, Mapel, Ujian). Siswa: sekunder "Impor siswa" (`<a>` ke `/admin/siswa/impor`, navigasi) + primer "Tambah siswa"; **hapus kartu lipat impor** (`siswa.html:11-31`) beserta data/tes `BukaImpor`/`GalatImpor` yang tidak lagi dipakai (pastikan galat impor tampil di halaman impor). Hub ujian: "Ubah" dan "Hapus" ke `.aksi-kepala`, hapus tautan "Kembali ke daftar ujian".
- **Ritme vertikal:** `.konten { gap: var(--s-5) }`; bungkus bilah filter + tabel + paginasi dalam `.blok-daftar { display:grid; gap: var(--s-3) }`; `.bilah-alat` tanpa `margin-bottom`. Temukan dan hapus celah ±60 px di Siswa (elemen kosong/margin ganda; tulis penyebabnya di HO).
- **Bilah filter** (satu partial `bilah-cari`, diperluas): baris utama = kolom cari (lebar 280 px, penuh di ponsel) + maksimal **2** select inline (label `sr-only`, opsi pertama "Semua …") + "Terapkan" (`tombol`, sekunder; tidak ada lagi "Tampilkan" primer) + "Hapus filter" (`tombol-hantu`, hanya bila ada filter aktif). Filter tambahan masuk `<details class="filter-lanjut">` dengan `<summary class="tombol">` "Filter lainnya" + lencana jumlah filter lanjutan yang aktif; `open` bila ada yang aktif; di dalamnya grid 2-4 kolom berlabel terlihat (`label` text-xs 500). Sebaran:
  | Halaman | Inline | Filter lainnya |
  |---|---|---|
  | Siswa | Kelas | – |
  | Kelas | Tingkat | – |
  | Guru | Status | – |
  | Mapel | – | – |
  | Ujian | Mapel, Status | Kelas, Durasi, Dari tanggal, Sampai tanggal |
  | Pelanggaran | Ujian, Kelas | Jenis, Dari tanggal, Sampai tanggal |
  | Log aktivitas | Pelaku, Jenis aksi | Dari tanggal, Sampai tanggal |
  Nama parameter GET tidak berubah (tes filter lama tetap hijau).
- **Strip ringkasan** (Ujian berlangsung, Pelanggaran): ganti 4 kartu seragam dengan satu `.kartu.strip-ringkas` berisi 4 sel `dl` dipisah garis vertikal 1 px `--border` (≤ 600 px: grid 2 × 2, garis horizontal). Label text-sm muted, angka text-2xl 700 `tabular-nums`. Warna hanya untuk status: Terkunci > 0 → `--destructive-text`, Offline > 0 → `--warning-text`; lainnya `--foreground`. Jarak ke tabel `var(--s-4)`.

## UI-11f Sidebar bermotif (permintaan owner)
**Berkas boleh diubah:** `web/static/css/app.css`, `docs/DESIGN.md` (baris keputusan sidebar).

Motif = **kotak penanda jawaban 6 px** (motif identitas DESIGN.md: pilihan A/B/C/D, grid navigasi soal, monitor), disusun seperti lembar jawaban dengan beberapa kotak "terisi". Bukan grid/dot stok (antislop R-07: pola wajib punya alasan identitas). Sudah diprototipe Claude dan dilihat di 1280/360 terang/gelap. CSS final (salin persis):
```css
.sidebar { isolation: isolate; }
.sidebar::before {
  content: ""; position: absolute; inset: 0 0 auto 0; height: 240px; z-index: -1; pointer-events: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='120' height='60' viewBox='0 0 120 60'%3E%3Cg fill='none' stroke='%23fff' stroke-opacity='.10'%3E%3Crect x='8.5' y='8.5' width='13' height='13' rx='3'/%3E%3Crect x='38.5' y='8.5' width='13' height='13' rx='3'/%3E%3Crect x='68.5' y='8.5' width='13' height='13' rx='3'/%3E%3Crect x='98.5' y='8.5' width='13' height='13' rx='3'/%3E%3Crect x='8.5' y='38.5' width='13' height='13' rx='3'/%3E%3Crect x='38.5' y='38.5' width='13' height='13' rx='3'/%3E%3Crect x='68.5' y='38.5' width='13' height='13' rx='3'/%3E%3Crect x='98.5' y='38.5' width='13' height='13' rx='3'/%3E%3C/g%3E%3Cg fill='%23fff' fill-opacity='.08'%3E%3Crect x='39' y='9' width='12' height='12' rx='3'/%3E%3Crect x='9' y='39' width='12' height='12' rx='3'/%3E%3Crect x='99' y='39' width='12' height='12' rx='3'/%3E%3C/g%3E%3C/svg%3E");
  background-size: 120px 60px;
  -webkit-mask-image: linear-gradient(to bottom, #000 0, #000 25%, transparent 100%);
  mask-image: linear-gradient(to bottom, #000 0, #000 25%, transparent 100%);
}
```
- `.sidebar` sudah `position: sticky` (desktop) dan `fixed` (≤ 1023), jadi `::before` absolut menempel ke sidebar; jangan ubah posisi itu.
- `mask-image` hanya memudarkan opasitas motif, bukan gradien warna (tidak melanggar "tanpa gradien" DESIGN.md). CSP `img-src 'self' data:` sudah mengizinkan data URI.
- Mode ringkas (rel ikon 72 px): motif tetap, terpotong lebar sidebar; periksa tidak ada artefak saat transisi.
- Kontras teks menu tidak berubah (motif ≤ 10 % putih di atas `--sidebar`); ukur ulang kontras item "Beranda" dan label grup di kedua tema, lampirkan angkanya.
- Kartu pengguna bawah (`.sidebar-bawah`): beri garis atas 1 px `color-mix(in oklab, var(--sidebar-muted) 25%, transparent)` dan latar sama dengan sidebar (hapus blok berlatar) agar bagian bawah tidak tampak sebagai tombol mati.
- Tambah satu baris di `docs/DESIGN.md` tabel keputusan: "Sidebar bermotif kotak penanda (G-102) | Permintaan owner agar sidebar tidak polos; motif identitas, bukan dekorasi stok".

## UI-11g Halaman spesifik
**Berkas boleh diubah:** template + handler halaman yang disebut, `app.css`, tes.

1. **Tab hub di halaman anak ujian.** Jadikan daftar tab hub partial `tab-ujian` (dari `ujian-hub.html`), dibangun satu fungsi Go (yang sudah ada untuk hub) dengan parameter tab aktif. Render di hub dan semua halaman anak (Soal, Kelas, Token, Pantau/monitor per ujian, Nilai essay, Rekap) tepat di bawah kepala halaman; H1 halaman anak = judul ujian, `p.meta` = mapel + badge status (sama seperti hub). Hapus tombol "Kembali ke ujian"/"Kembali ke daftar ujian" yang digantikan tab + breadcrumb. Ponsel: tab gulir horizontal (sudah), tab aktif di-`scrollIntoView({inline:'center', block:'nearest'})` saat muat (di `dasar.js`, ≤ 10 baris).
2. **Soal:** H1 = judul ujian (pola halaman anak), lalu tab, lalu `h2.judul-bagian` "Bank soal" + `p.meta` jumlah butir. Tiga tombol tambah tetap tiga, ditaruh di `.aksi-kepala` dengan label ringkas: "Menjodohkan" dan "Essay kertas" (sekunder, ikon `i-plus`), "Pilihan ganda" (primer, paling kanan); bungkus dalam grup berlabel `aria-label="Tambah soal"` dan tambahkan teks kecil "Tambah soal:" di depannya (`.meta`, disembunyikan ≤ 600 px). Kolom aksi memakai slot (UI-11c).
3. **Pengaturan:** `.form-halaman` (lebar maks 720 px, satu kartu): judul bagian `h2` text-sm 600 + garis bawah 1 px `--border` + `margin-bottom: var(--s-4)`; antarfield `gap: var(--s-5)`; teks bantuan `.bantuan` (text-xs, `--muted-foreground`, `margin-top: var(--s-1)`, ditautkan `aria-describedby`); kaki form rata kanan dengan garis atas, tombol "Simpan pengaturan" ber-`data-kirim`.
4. **Ujian berlangsung:** strip ringkasan (UI-11e), progres (UI-11a #4), kolom Aksi berheader, angka bulat tengah. Tetap memperbarui tiap 10 dtk tanpa kedip (pertahankan skeleton/nilai lama saat memuat).
5. **Hasil & rekap:** matriks UI-11c, "4 ujian" di kaki pindah ke `p.meta` kepala halaman.
6. **Halaman galat** sudah di UI-11a; pastikan tautan sidebar mana pun tidak menghasilkan 404/500 (skrip UI-11h).

## UI-11h Audit akhir Codex (bukti untuk review Claude)
1. Skrip Playwright (taruh di `scripts/audit-ui/`, dijalankan dengan `node`, tanpa menambah dependensi repo; boleh memakai Playwright global seperti sesi sebelumnya) yang login admin dan guru demo, lalu untuk SETIAP rute di peta UI-11d + dialog ubah/hapus per halaman CRUD: screenshot 360 dan 1280, terang dan gelap; cek `scrollWidth <= innerWidth`, console error/warning = 0, request 4xx/5xx = 0, kontras teks AA (rasio ≥ 4,5 untuk teks < 24 px) pada elemen teks yang terlihat, setiap tombol/tautan punya nama aksesibel, target sentuh ≥ 44 px di 360.
2. Keyboard: Tab dari skip-link sampai tombol aksi tabel pertama, buka dialog dengan Enter, Esc menutup dan fokus kembali ke pemicu, toast dapat ditutup dengan keyboard.
3. Performa (catat angka di HO): ukuran transfer halaman `/admin/siswa` muat pertama vs muat kedua (kedua harus 0 byte aset statis dari jaringan: semua dari cache), jumlah request per navigasi, waktu buka dialog ubah (klik → dialog terlihat) < 100 ms tanpa request.
4. Skill `antislop-ui` + Delivery Gate: laporan PASS/FAIL per butir di HO, termasuk pembenaran motif sidebar (R-07).
5. Kirim ke Claude: daftar HO UI-11a..h, daftar berkas diubah (`git status --short`), lokasi screenshot. **Jangan commit.** Claude menjalankan review terpisah (`docs/eksekusi/04-PROMPT.md`) atas seluruh rangkaian, lalu `[x]` + commit bila LULUS.

## Di luar scope UI-11
Logo sekolah di sidebar (MS-09b), akun admin (AU-15), menu topbar desktop (standar `rules/02` "Responsive menu"; sidebar tetap, keputusan G-055), mengubah domain/SQL/migrasi, layar ujian siswa selain perbaikan bentrok `.progres` dan header cache, submit form via `fetch` (POST tetap PRG penuh).

## Prompt untuk Codex (tempel apa adanya)
```
Baca AGENTS.md, lalu docs/ARAHAN-UI-11.md sampai habis. Kerjakan UI-11a sampai UI-11h berurutan sesuai arahan itu,
satu subitem selesai (tes hijau + screenshot dilihat + entri docs/HANDOFF.md dengan keluaran perintah asli) baru lanjut.
Status di docs/TODO.md bagian E: [~] saat mulai, [r] saat selesai. Jangan commit, jangan push, jangan mengubah berkas
di luar daftar "Berkas boleh diubah" subitem tanpa menulis alasannya di HO. Bila arahan bertentangan dengan kode,
tulis di HO dan lanjutkan butir lain. Selesai UI-11h: laporkan daftar HO, `git status --short`, dan lokasi screenshot
untuk review Claude.
```
