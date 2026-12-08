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
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
)

// PendaftarUjian adalah bagian ujian.Layanan yang dipakai beranda (mudah dipalsukan di tes).
type PendaftarUjian interface {
	Daftar(ctx context.Context, p auth.Pelaku) ([]ujian.Ujian, error)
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
