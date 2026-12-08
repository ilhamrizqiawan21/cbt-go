# MS-01b: Halaman kelas admin (CRUD) [UI]
Eksekutor: Gemini
Dep: MS-01a [x] (domain `master` kelas), UI-02 [x], PL-15 [x] (`WajibPeranHalaman`, galat 403/404 HTML).
Konteks: G-055 (arsitektur UI staf), G-056 (perakitan di main.go), G-060 (pola CRUD staf, tiket ini menjadi contoh untuk MS-02b, MS-06, MS-08b), mockup A2 Siswa (`docs/mockups/png/a2-admin-siswa.png`: tabel standar 03) dan `docs/mockups/komponen.html` (tabel, dialog form, dialog hapus, state kosong, toast). Halaman kelas sendiri belum ada di mockup (UI-00b): ikuti A2 + komponen, jangan menciptakan pola baru.

## Kontrak (sudah ditulis Claude, JANGAN diubah)
`internal/halaman/kontrak.go`: `PengelolaKelas`, `Deps.Kelas`, bagian "Pola CRUD staf" dan "Rute MS-01b". Baca seluruhnya sebelum mulai.

## Implementasi
- `internal/halaman/kelas.go` (baru): handler daftar/buat/ubah/hapus, peta kode pesan, validasi bentuk (konstanta `master.MaksRuneNamaKelas`, `master.TingkatMin/Maks`; nama di-TrimSpace sebelum dihitung rune).
- `internal/halaman/pasang.go`: empat rute admin.
- `internal/halaman/menu.go`: admin = [Beranda /admin, Kelas /admin/kelas]. Guru tidak berubah.
- `web/templates/halaman/kelas.html` (baru): layout admin; judul "Kelas", subjudul jumlah kelas ("12 kelas" / kosong: tanpa subjudul); toolbar dengan tombol utama "Tambah kelas" (`<a>` ke `?tambah=1`); tabel `.tabel` (No, Nama kelas `.kiri`, Tingkat, Jumlah siswa, Aksi); aksi ikon Ubah (`i-pencil`) dan Hapus (`i-trash-2`, kelas `hapus`), masing-masing `aria-label="Ubah kelas 8A"`/`"Hapus kelas 8A"` + `title`; state kosong "Belum ada kelas. Tambahkan kelas sebelum menambah siswa." + tombol tambah.
  - Dialog form (dipakai tambah dan ubah): judul "Tambah kelas"/"Ubah kelas"; field Nama kelas (wajib, `maxlength="50"`, autocomplete off) dan Tingkat (wajib, `<select>` 7, 8, 9); kaki: Batal (`<button type="button" data-tutup-dialog>`, menutup dialog lalu JS membuang query) lalu "Simpan kelas". Tombol submit memakai `data-kirim` (lihat JS).
  - Dialog hapus: judul "Hapus kelas 8A?", teks "Kelas yang masih punya siswa atau dipakai ujian tidak dapat dihapus."; kaki Batal (autofocus) lalu "Hapus kelas" (`tombol-bahaya`, form POST ke `/admin/kelas/{id}/hapus`). Galat 409 ditampilkan di dalam dialog: "Kelas ini masih punya siswa atau dipakai ujian. Pindahkan siswanya atau lepas dari ujian dulu."
  - Galat inline: "Nama kelas wajib diisi, maksimal 50 karakter.", "Pilih tingkat 7, 8, atau 9.", "Nama kelas ini sudah dipakai."
- `web/static/js/dasar.js`: (1) `dialog[data-buka-otomatis]` -> `showModal()` saat DOMContentLoaded; (2) event `close` pada dialog itu -> `history.replaceState(null, "", location.pathname)` (buang query); (3) form yang tombol `[data-kirim]`-nya ditekan: tombol di-`disabled` + `aria-busy="true"` saat submit (cegah submit ganda, standar 03). Perilaku lama (menu, tema, sandi, tab) tidak berubah.
- `web/static/icons/ikon.svg`: boleh menambah simbol Lucide `i-school` untuk menu Kelas (salin path Lucide resmi, sama seperti ikon lain).
- `web/static/css/app.css`: hanya bila komponen yang ada kurang (mis. `aria-invalid` pada `.input`); pakai token, tanpa warna lepas.
- `cmd/server/main.go`: `halamanDeps.Kelas = master.BaruLayanan(conn)`.

## Tes wajib `internal/halaman/kelas_test.go` (tulis dulu, tunjukkan gagal; tiruan `PengelolaKelas`, tanpa DB)
1. Akses: tanpa login -> 303 /login; guru -> 403 HTML; admin -> 200 dengan tabel berisi nama kelas ter-escape (`<b>` tidak menjadi elemen).
2. Daftar kosong -> teks state kosong + tautan `?tambah=1`.
3. `?tambah=1` -> dialog form dengan `data-buka-otomatis`; `?ubah=<id>` -> dialog berisi nilai kelas itu; `?ubah=999` dan `?hapus=999` (AmbilKelas ErrKelasTidakAda) -> 404; `?ubah=abc` -> 404.
4. POST buat sukses -> 303 `/admin/kelas?pesan=kelas-dibuat`, tiruan menerima pelakuID admin, nama ter-trim, tingkat int. GET `?pesan=kelas-dibuat` -> toast "Kelas ditambahkan"; `?pesan=<script>` -> tidak ada toast dan teks itu tidak muncul di HTML.
5. POST validasi: nama kosong / 51 rune multibita / tingkat "6" / tingkat "x" -> 400, dialog terbuka, galat inline di field yang benar, nilai isian dipertahankan, tiruan TIDAK dipanggil. Nama tepat 50 rune multibita -> diteruskan.
6. POST nama dipakai (tiruan ErrNamaKelasDipakai) -> 409, galat inline field nama. ErrInputKelas dari tiruan -> 400 galat umum di dialog.
7. POST ubah -> UbahKelas dengan id path; id path tidak ada -> 404.
8. POST hapus sukses -> 303 `?pesan=kelas-dihapus`; ErrKelasDipakai -> 409, dialog hapus terbuka dengan pesan galat.
9. POST tanpa header origin yang sah (cross-site) -> 403 (CrossOriginProtection yang ada; satu tes lewat `httpx.NewRouter` seperti tes CSRF login).
10. `TestMenuUntuk`: admin kini punya Beranda + Kelas; `/admin/kelas` menandai Kelas aktif, bukan Beranda; `/admin/kelasx` tidak menandai Kelas.
11. Galat lain dari tiruan (mis. galat DB) -> 500 halaman galat, pesan internal tidak bocor ke HTML.

## Bukti mutasi (wajib ditempel; kembalikan sesudahnya)
a. Hapus validasi rune di handler -> tes 5 FAIL.
b. Teks toast diambil dari query -> tes 4 FAIL.
c. Rute kelas memakai WajibPeranHalaman(terlarang, PeranAdmin, PeranGuru) -> tes 1 FAIL.

## Verifikasi browser (playwright-cli, DB `cbt_test_*` sintetis, hapus sesudahnya; lihat memori/HANDOFF HO-131 untuk caranya)
Alur nyata dengan `master` asli: tambah 8A, tambah nama ganda (galat inline), ubah ke 8B, hapus kelas kosong, coba hapus kelas berisi siswa (sisipkan satu siswa lewat SQL) -> galat 409 di dialog. Ukur di 360 px dan 1280 px, terang dan gelap: tabel di dalam `.tabel-bungkus` bergulir horizontal di 360 px (bukan halaman), target sentuh 44 px di ponsel, fokus masuk ke dialog saat terbuka dan kembali ke halaman saat ditutup, Escape menutup dialog dan URL kembali `/admin/kelas`, tombol simpan tidak bisa ditekan dua kali, konsol 0 galat (CSP). Tempel keluaran eval dan path tangkapan layar (di luar repo).

File boleh diubah: `internal/halaman/kelas.go` (baru), `internal/halaman/kelas_test.go` (baru), `internal/halaman/pasang.go`, `internal/halaman/menu.go`, `internal/halaman/halaman_test.go` (hanya TestMenuUntuk), `web/templates/halaman/kelas.html` (baru), `web/static/js/dasar.js`, `web/static/css/app.css`, `web/static/icons/ikon.svg`, `cmd/server/main.go` (satu baris Deps), `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: `internal/halaman/kontrak.go`, `internal/master/**`, `internal/sesi/**` (Codex AC-01/SE-06 sedang di sana), `internal/auth/**`, `internal/httpx/**`, migrasi, `go.mod`/`go.sum`.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `go test -race -count=3 ./internal/halaman ./cmd/server`, `make check` DENGAN `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`; keluaran asli ditempel; bukti browser; Design Gate antislop (seperti HO-129).
Di luar scope: halaman siswa (MS-02b), guru/mapel (MS-06, MS-08b), grup menu sidebar (dibuat saat item ketiga "Data master" masuk), paginasi (kelas < 50 baris).
