// Package halaman memegang handler HTML server-side untuk area publik dan staf
// (admin/guru). API JSON siswa tidak di sini.
//
// File ini KONTRAK UI-02/AU-04 dari perancang (Claude, G-055). Implementasi di file
// lain paket ini oleh eksekutor, test-first. Jangan ubah file ini.
package halaman

import (
	"context"
	"log/slog"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
)

// PendaftarUjian adalah bagian ujian.Layanan yang dipakai beranda (mudah dipalsukan di tes).
type PendaftarUjian interface {
	Daftar(ctx context.Context, p auth.Pelaku) ([]ujian.Ujian, error)
}

// PengelolaKelas adalah bagian master.Layanan untuk halaman kelas (MS-01b, G-060).
// *master.Layanan memenuhinya; tes memakai tiruan.
type PengelolaKelas interface {
	DaftarKelas(ctx context.Context) ([]master.Kelas, error)
	AmbilKelas(ctx context.Context, id uint64) (master.Kelas, error)
	BuatKelas(ctx context.Context, pelakuID uint64, nama string, tingkat int) (master.Kelas, error)
	UbahKelas(ctx context.Context, pelakuID, id uint64, nama string, tingkat int) (master.Kelas, error)
	HapusKelas(ctx context.Context, pelakuID, id uint64) error
}

// Deps dirakit di cmd/server/main.go (composition root, G-056). httpx TIDAK
// mengimpor halaman maupun auth: auth sudah mengimpor httpx (siklus).
type Deps struct {
	Log        *slog.Logger
	Renderer   *tampilan.Renderer
	Penyimpan  auth.Penyimpan
	Pembatas   *auth.PembatasMasuk
	CookieAman bool // config.CookieSecure
	Ujian      PendaftarUjian
	Jam        func() time.Time // hanya untuk TAMPILAN (beranda); keputusan bisnis tetap NOW() DB
	// Masuk memanggil auth.MasukStafTerbatas; diinjeksi agar handler bisa diuji tanpa DB.
	Masuk func(ctx context.Context, in auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error)
	Kelas PengelolaKelas // MS-01b
}

// ItemMenu satu tautan sidebar. Ikon = id simbol di web/static/icons/ikon.svg.
type ItemMenu struct {
	Label string
	Href  string
	Ikon  string
	Aktif bool
}

// Remah satu langkah breadcrumb. Href kosong = halaman saat ini (aria-current="page").
type Remah struct {
	Label string
	Href  string
}

// Layout adalah data wajib setiap halaman staf (template layout_admin). Halaman
// menanamkan Layout di struct datanya sendiri, mis. struct{ Layout; Ujian []ujian.Ujian }.
type Layout struct {
	Judul  string
	Pelaku auth.Pelaku
	Menu   []ItemMenu
	Remah  []Remah
}

// Kontrak fungsi (diimplementasikan eksekutor):
//
//	// Pasang mendaftarkan semua rute paket ini ke mux. Dipanggil lewat
//	// httpx.Deps.Rute yang diisi main.go: func(m *http.ServeMux) { halaman.Pasang(m, d) }.
//	func Pasang(mux *http.ServeMux, d Deps)
//
//	// MenuUntuk mengembalikan menu sidebar untuk peran, dengan Aktif pada item yang
//	// Href-nya sama dengan path atau menjadi prefiksnya (segmen penuh). Satu tabel
//	// menu per peran di menu.go. HANYA halaman yang sudah ada (R-24): saat UI-02
//	// admin = [Beranda /admin], guru = [Beranda /guru]. Peran lain -> nil.
//	func MenuUntuk(peran auth.Peran, path string) []ItemMenu
//
// Rute (semua POST dilindungi http.CrossOriginProtection yang sudah ada di router):
//   - GET  /{$}     -> 303 ke /login (halaman statis index.html tidak dipakai lagi).
//   - GET  /login   -> form (mockup P1). Sudah login sebagai staf -> 303 ke beranda perannya.
//     Siswa yang login -> tetap tampilkan form (login siswa di AU-12).
//   - POST /login   -> Deps.Masuk. Sukses: auth.TulisCookie lalu 303 ke /admin atau /guru.
//     ErrKredensialSalah/ErrAkunNonaktif -> 401, render ulang form dengan SATU pesan
//     "Username atau kata sandi salah", username diisi ulang, sandi TIDAK.
//     *auth.GalatTunggu -> 429 + header Retry-After (detik dibulatkan ke atas) + pesan
//     "Terlalu banyak percobaan. Coba lagi dalam N detik." Galat lain -> 500 halaman galat.
//   - POST /logout  -> Penyimpan.Hapus(token cookie) bila ada, auth.HapusCookie, 303 ke /login.
//     Tanpa cookie tetap 303 (idempoten).
//   - GET  /admin   -> auth.WajibPeran(PeranAdmin): beranda admin.
//   - GET  /guru    -> auth.WajibPeran(PeranGuru): beranda guru.
//
// Middleware auth.Sesi diisi main.go ke httpx.Deps.Sesi; httpx.NewRouter membungkus
// mux dengannya di dalam CSRF, sehingga WajibPeran dan GET /login bisa membaca
// auth.PelakuDari(ctx). httpx.NewRouter TIDAK lagi mendaftarkan GET /{$} (pola ganda
// membuat ServeMux panik); GET /{$} milik halaman.
//
// Pola CRUD staf (G-060, MS-01b; dipakai ulang semua halaman master berikutnya):
//   - Server-side penuh. Form = <form method="post"> di dalam <dialog> komponen.html;
//     tanpa fetch/XHR. Sukses -> 303 (PRG) ke halaman daftar dengan ?pesan=<kode>.
//   - Dialog dibuka lewat URL agar keadaan bisa diuji dari Go: ?tambah=1, ?ubah=<id>,
//     ?hapus=<id>. Server merender dialog itu dengan atribut data-buka-otomatis;
//     dasar.js memanggil showModal() untuk dialog itu saat DOMContentLoaded dan, saat
//     ditutup (Batal/Escape), mengganti URL ke halaman daftar tanpa query
//     (history.replaceState). Tombol Tambah/Ubah/Hapus adalah <a href> ke URL itu,
//     jadi tetap berfungsi bila JS gagal (halaman dirender dengan dialog terbuka).
//   - Galat validasi/konflik: render ULANG halaman daftar (bukan redirect) dengan
//     dialog yang sama terbuka, nilai isian dipertahankan, galat inline di bawah field
//     (aria-invalid + aria-describedby), fokus ke field galat pertama (autofocus).
//     Status HTTP: 400 input, 409 konflik, 404 id tidak ada (halaman galat).
//   - Pesan sukses: ?pesan hanya berisi kode dari peta tetap di Go; teks tidak pernah
//     diambil dari URL dan tidak memuat data (nama kelas tidak ikut URL). Peta MS-01b:
//     kelas-dibuat -> "Kelas ditambahkan", kelas-diubah -> "Kelas diperbarui",
//     kelas-dihapus -> "Kelas dihapus". Kode tak dikenal diabaikan. Dirender sebagai
//     toast di #wadah-toast (partial toast), role="status".
//   - Pelaku = auth.PelakuDari(ctx) (dijamin WajibPeranHalaman); pelakuID = Pelaku.ID.
//
// Rute MS-01b (semua auth.WajibPeranHalaman(terlarang, PeranAdmin)):
//   - GET  /admin/kelas                 -> daftar (DaftarKelas): No, Nama (kiri), Tingkat,
//     Jumlah siswa, Aksi (ubah, hapus). Kosong -> state kosong komponen.html + tombol tambah.
//   - POST /admin/kelas                 -> BuatKelas; sukses 303 /admin/kelas?pesan=kelas-dibuat.
//   - POST /admin/kelas/{id}            -> UbahKelas; sukses 303 ...?pesan=kelas-diubah.
//   - POST /admin/kelas/{id}/hapus      -> HapusKelas; sukses 303 ...?pesan=kelas-dihapus.
//     master.ErrKelasDipakai -> 409, dialog hapus terbuka dengan pesan galat di dalamnya.
//   - {id} bukan bilangan > 0, atau ?ubah/?hapus id tidak ada -> 404 halaman galat.
//   - Validasi bentuk di handler memakai konstanta master (MaksRuneNamaKelas,
//     TingkatMin/Maks) agar galat inline tahu field-nya; master tetap otoritas akhir
//     (ErrInputKelas yang lolos -> galat umum di dialog, 400). ErrNamaKelasDipakai ->
//     galat inline field nama, 409.
