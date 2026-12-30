// Package halaman memegang handler HTML server-side untuk area publik dan staf
// (admin/guru). API JSON siswa tidak di sini.
//
// File ini KONTRAK UI-02/AU-04 dari perancang (Claude, G-055). Implementasi di file
// lain paket ini oleh eksekutor, test-first. Jangan ubah file ini.
package halaman

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/gambar"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/sesi"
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
	// HapusKelasBesertaSiswa: G-150, kelas + siswa yang belum pernah ujian, wajib ketik nama kelas.
	HapusKelasBesertaSiswa(ctx context.Context, pelakuID, id uint64, konfirmasiNama string) error
}

// PengelolaSandi memisahkan handler AU-10 dari transaksi dan SQL domain.
type PengelolaSandi interface {
	GantiSandi(context.Context, auth.Pelaku, string, string) error
	ResetSandiAdmin(context.Context, auth.Pelaku, string) (auth.SandiAdmin, error)
}

// PengelolaBankSoal adalah bagian bank.LayananBank untuk halaman /bank-soal (BS-11).
type PengelolaBankSoal interface {
	Daftar(ctx context.Context, p auth.Pelaku, f bank.SaringBank) (bank.HasilBank, error)
	HitungPerTipe(ctx context.Context, p auth.Pelaku, f bank.SaringBank) (map[bank.Tipe]int, error)
	Ambil(ctx context.Context, p auth.Pelaku, id uint64) (bank.ButirBank, error)
	Buat(ctx context.Context, p auth.Pelaku, m bank.MasukanButir) (bank.ButirBank, error)
	Ubah(ctx context.Context, p auth.Pelaku, id uint64, m bank.MasukanButir) (bank.ButirBank, error)
	Hapus(ctx context.Context, p auth.Pelaku, id uint64) error
	Tag(ctx context.Context, p auth.Pelaku) ([]string, error)
	Mapel(ctx context.Context, p auth.Pelaku) ([]bank.PilihanMapel, error)
	Tingkat(ctx context.Context) ([]int, error)
}

// PengelolaSoal adalah bagian bank.LayananSoal untuk halaman bank soal.
// Otorisasi ujian tetap dijalankan di domain bank, bukan di handler.
type PengelolaSoal interface {
	Daftar(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]bank.Soal, error)
	Buat(ctx context.Context, p auth.Pelaku, ujianID uint64, m bank.MasukanSoal) (bank.Soal, error)
	Ubah(ctx context.Context, p auth.Pelaku, soalID uint64, m bank.MasukanSoal) (bank.Soal, error)
	Hapus(ctx context.Context, p auth.Pelaku, soalID uint64) error
	AturUrutan(ctx context.Context, p auth.Pelaku, ujianID uint64, urutanID []uint64) error
}

// PengelolaEssay adalah bagian penilaian.LayananEssay untuk halaman nilai essay (NL-04b).
// Otorisasi ujian tetap di domain, bukan di handler.
type PengelolaEssay interface {
	Papan(ctx context.Context, p auth.Pelaku, ujianID uint64) (penilaian.PapanEssay, error)
	Simpan(ctx context.Context, p auth.Pelaku, ujianID uint64, masukan []penilaian.MasukanSkor) error
	// PratinjauImpor (NL-04c) memvalidasi baris file terhadap papan tanpa menulis.
	PratinjauImpor(ctx context.Context, p auth.Pelaku, ujianID uint64, baris []penilaian.BarisImporEssay) (penilaian.HasilImporEssay, error)
}

// PembacaRekap adalah bagian *laporan.Layanan untuk halaman rekap nilai (LP-01, G-089).
// Otorisasi ujian dan validasi kelas ada di domain.
type PembacaRekap interface {
	Rekap(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (laporan.Rekap, error)
}

// PembacaLog adalah bagian *laporan.Layanan untuk layar log aktivitas (LP-04, G-095).
// Hanya admin; otorisasi ada di domain.
type PembacaLog interface {
	DaftarLog(ctx context.Context, p auth.Pelaku, f laporan.FilterLog) (laporan.HalamanLog, error)
	PelakuLog(ctx context.Context, p auth.Pelaku) ([]laporan.OpsiPelaku, error)
	RingkasanLog(ctx context.Context, p auth.Pelaku, f laporan.FilterLog) ([]laporan.RingkasKelompok, error)
}

// PembacaDasbor adalah bagian *laporan.Layanan untuk beranda (G-094). StatusUjian
// tidak memeriksa peran: beranda hanya mengirim ID dari PendaftarUjian.Daftar yang
// sudah tersaring peran. AktivitasTerbaru hanya dipanggil untuk admin.
type PembacaDasbor interface {
	StatusUjian(ctx context.Context, ids []uint64) (map[uint64]laporan.StatusUjian, error)
	StatusKelas(ctx context.Context, ids []uint64) (map[uint64][]laporan.StatusKelas, error)
	AktivitasTerbaru(ctx context.Context, batas int) ([]laporan.Aktivitas, error)
}

// Deps dirakit di cmd/server/main.go (composition root, G-056). httpx TIDAK
// mengimpor halaman maupun auth: auth sudah mengimpor httpx (siklus).
type Deps struct {
	DirektoriBackup  string
	PermintaanBackup string
	Sandi            PengelolaSandi
	Log              *slog.Logger
	Renderer         *tampilan.Renderer
	Penyimpan        auth.Penyimpan
	Pembatas         *auth.PembatasMasuk
	// Aktivitas menerima log logout (AU-14); nil = tidak dicatat. cmd/server mengisi *sql.DB.
	Aktivitas  audit.Eksekutor
	CookieAman bool // config.CookieSecure
	Ujian      PendaftarUjian
	Jam        func() time.Time // hanya untuk TAMPILAN (beranda); keputusan bisnis tetap NOW() DB
	// Masuk memanggil auth.MasukStafTerbatas; diinjeksi agar handler bisa diuji tanpa DB.
	Masuk func(ctx context.Context, in auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error)
	Kelas PengelolaKelas // MS-01b
	Siswa PengelolaSiswa // MS-02b
	Guru  PengelolaGuru  // MS-06 (G-071)
	// Profil: ubah nama dan NIP/NUPTK/NPK oleh guru sendiri. nil = formulir tidak tampil.
	Profil PengelolaProfilGuru
	Mapel  PengelolaMapel // MS-08b (G-072)
	Impor  PengimporSiswa // MS-03b (G-074)
	// Pratinjau menyimpan baris impor yang sudah lolos pratinjau sampai disimpan (MS-03b).
	// cmd/server memakai BaruPratinjauMemori(UmurPratinjauImpor, MaksPratinjauImpor, time.Now).
	Pratinjau PenyimpanPratinjau
	// MS-09 (G-076). Sekolah dibuat di cmd/server dari AmbilPengaturan saat start (galat ->
	// server gagal start) lalu dipasang ke Renderer.AturSumberNamaSekolah(Sekolah.Nama).
	Pengaturan PengelolaPengaturan
	Sekolah    *SumberSekolah
	// PINMapel: PIN login siswa per mapel dan tingkat (halaman /admin/pin-ujian).
	PINMapel PengelolaPINMapel
	// Ruang: ruang ujian dan penempatan siswa (RU-01, G-122). nil = rute tidak dipasang.
	Ruang PengelolaRuang
	// UJ-01b + UJ-02b (G-080): halaman ujian admin dan guru. *ujian.Layanan.
	KelolaUjian PengelolaUjian
	// BS-02b: daftar dan CRUD soal pada satu ujian. *bank.LayananSoal.
	Soal       PengelolaSoal
	GambarSoal *gambar.Penyimpan
	// BS-11 (G-114): bank soal mandiri. *bank.LayananBank. nil = rute 404.
	BankSoal PengelolaBankSoal
	// NL-04b: papan dan simpan nilai essay kertas. *penilaian.LayananEssay.
	Essay PengelolaEssay
	// LP-01: rekap nilai per ujian/kelas. *laporan.Layanan.
	Rekap PembacaRekap
	// Beranda (G-094): status peserta, kesiapan ujian, aktivitas. *laporan.Layanan.
	// nil = beranda tampil tanpa angka peserta dan tanpa aktivitas.
	Dasbor PembacaDasbor
	// LP-04: log aktivitas admin. *laporan.Layanan. nil = rute 404.
	LogAktivitas PembacaLog
	// PW-05, PW-06, LP-05: pemantauan live, log kecurangan, hasil lintas ujian. *laporan.Layanan. nil = rute 404.
	Pantau PembacaPantau

	// AU-12b (G-063). MasukSiswa memanggil auth.MasukSiswaTerbatas (diinjeksi seperti Masuk).
	MasukSiswa func(ctx context.Context, in auth.MasukSiswaInput) (auth.SesiTerbit, error)
	UjianSiswa PembacaUjianSiswa
	Pemulai    sesi.Pemulai // *sesi.MulaiTerbatas (pembatas token UJ-06)
	// UI-03 (G-066): kerangka /siswa/sesi/{id}. Diisi layananSesi di main.go.
	SesiSiswa PembacaSesiSiswa
	// PW-01 (G-069): halaman monitor pengawas. Diisi layananSesi di main.go.
	Monitor PembacaMonitor
	// EB-07 (G-127): BUKTI_APLIKASI=wajib. true = setiap siswa wajib APK sekolah yang lolos
	// key attestation (Pelaku.AplikasiTerverifikasi), laptop dan HP sama; false = EB-03.
	WajibBuktiAplikasi bool
	// G-142: BUKTI_APLIKASI=bebas. true = siswa boleh ujian dari browser apa pun tanpa APK;
	// hanya APK sekolah versi lama yang tetap diminta memperbarui.
	BebasAplikasi bool
	// G-143: BOBOT_SOAL=admin. true = admin menetapkan poin per tipe soal di halaman mapel;
	// editor soal guru tidak menampilkan isian bobot.
	BobotDariMapel bool
	// EB-04: direktori berkas cbt-ujian-<versi>.apk (APK_DIR). Kosong/tidak ada = halaman
	// unduh menyatakan aplikasi belum tersedia.
	DirektoriAPK string
}

// PembacaMonitor adalah bagian *sesi.LayananDB untuk halaman monitor (PW-01).
// Sama dengan apistaf.PembacaMonitor; didefinisikan ulang agar halaman tidak
// mengimpor apistaf.
type PembacaMonitor interface {
	Monitor(ctx context.Context, oleh auth.Pelaku, ujianID uint64) (sesi.Monitor, error)
}

// PembacaUjianSiswa adalah bagian *sesi.LayananDB untuk beranda dan konfirmasi siswa.
type PembacaUjianSiswa interface {
	DaftarUjianSiswa(ctx context.Context, siswaID uint64) ([]sesi.UjianSiswa, error)
	AmbilUjianSiswa(ctx context.Context, siswaID, ujianID uint64) (sesi.UjianSiswa, error)
}

// PembacaSesiSiswa adalah bagian *sesi.LayananDB untuk kerangka halaman ujian (UI-03).
// Terpisah dari PembacaUjianSiswa agar kontrak ini tidak merusak build sebelum
// AmbilSesiSiswa diimplementasikan.
type PembacaSesiSiswa interface {
	AmbilSesiSiswa(ctx context.Context, siswaID, sesiID uint64) (sesi.UjianSiswa, error)
}

// PengelolaMapel adalah bagian master.Layanan untuk halaman mapel (MS-08b, G-072).
// Daftar guru untuk dialog penugasan diambil lewat Deps.Guru.DaftarGuru.
type PengelolaMapel interface {
	Daftar(ctx context.Context) ([]master.Mapel, error)
	Ambil(ctx context.Context, id uint64) (master.Mapel, error)
	Buat(ctx context.Context, pelakuID uint64, kode, nama string) (master.Mapel, error)
	Ubah(ctx context.Context, pelakuID, id uint64, kode, nama string) (master.Mapel, error)
	Hapus(ctx context.Context, pelakuID, id uint64) error
	AturGuru(ctx context.Context, pelakuID, mapelID uint64, guruIDs []uint64) error
	GuruMapel(ctx context.Context, mapelID uint64) ([]uint64, error)
	MapelGuru(ctx context.Context, guruID uint64) ([]uint64, error)
	PengampuSemua(ctx context.Context) (map[uint64][]master.Pengampu, error)
}

// PengimporSiswa adalah bagian master.Layanan untuk impor siswa (MS-03b, G-074).
// master.BacaImpor dan master.TulisTemplateImpor adalah fungsi paket, dipanggil langsung.
type PengimporSiswa interface {
	PratinjauImpor(ctx context.Context, baris []master.BarisImpor) (master.HasilImpor, error)
	SimpanImpor(ctx context.Context, pelakuID uint64, baris []master.BarisImpor, f master.FormatImpor) ([]master.SiswaTerimpor, master.HasilImpor, error)
}

// PenyimpanPratinjau menahan baris impor di memori proses antara pratinjau dan simpan
// (G-074): file tidak diunggah dua kali dan PIN dari file tidak pernah dikirim balik ke
// browser. Hilang saat server restart (admin cukup mengunggah ulang).
type PenyimpanPratinjau interface {
	// Taruh menyimpan baris milik pelakuID dan mengembalikan token acak (crypto/rand,
	// 16 byte, hex). Entri kedaluwarsa dibuang dulu; bila masih penuh (MaksPratinjauImpor),
	// entri TERTUA dibuang. Satu pelaku boleh punya beberapa token.
	Taruh(pelakuID uint64, f master.FormatImpor, baris []master.BarisImpor) (token string, err error)
	// Ambil mengembalikan dan MENGHAPUS entri (sekali pakai). ok=false bila token tidak
	// ada, kedaluwarsa, atau milik pelaku lain (entri milik pelaku lain TIDAK dihapus).
	Ambil(pelakuID uint64, token string) (f master.FormatImpor, baris []master.BarisImpor, ok bool)
}

// Batas penyimpan pratinjau (G-074).
const (
	UmurPratinjauImpor = 15 * time.Minute
	MaksPratinjauImpor = 20 // entri di seluruh proses; 20 x 2000 baris tetap kecil
)

// Implementasi (eksekutor, internal/halaman/pratinjau.go): aman dipakai bersamaan
// (sync.Mutex), jam disuntikkan agar kedaluwarsa bisa diuji tanpa tidur.
//
//	func BaruPratinjauMemori(umur time.Duration, maks int, jam func() time.Time) PenyimpanPratinjau

// PengelolaPengaturan adalah bagian master.Layanan untuk halaman pengaturan (MS-09, G-076).
type PengelolaPengaturan interface {
	AmbilPengaturan(ctx context.Context) (master.Pengaturan, error)
	UbahPengaturan(ctx context.Context, pelakuID uint64, p master.Pengaturan) (master.Pengaturan, error)
}

// PengelolaUjian adalah bagian ujian.Layanan untuk halaman ujian (UJ-01b + UJ-02b, G-080).
// Otorisasi (guru hanya mapel ampuannya) ada di domain.
type PengelolaUjian interface {
	Daftar(ctx context.Context, p auth.Pelaku) ([]ujian.Ujian, error)
	DaftarKelasUjian(ctx context.Context, p auth.Pelaku) (map[uint64][]uint64, error)
	Ambil(ctx context.Context, p auth.Pelaku, id uint64) (ujian.Ujian, error)
	Buat(ctx context.Context, p auth.Pelaku, m ujian.Masukan) (ujian.Ujian, error)
	Ubah(ctx context.Context, p auth.Pelaku, id uint64, m ujian.Masukan) (ujian.Ujian, error)
	Hapus(ctx context.Context, p auth.Pelaku, id uint64) error
	AturToken(ctx context.Context, p auth.Pelaku, id uint64, aktif bool) (string, error)
	AturKelas(ctx context.Context, p auth.Pelaku, ujianID uint64, kelasIDs []uint64) error
	KelasUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]uint64, error)
}

// SumberSekolah menahan pengaturan sekolah terakhir di memori proses agar setiap render
// tidak menanyai DB. Satu server, satu proses (G-032): pembaruan hanya lewat
// /admin/pengaturan, yang memanggil Simpan sesudah UbahPengaturan sukses.
// Implementasi (eksekutor, internal/halaman/sekolah.go), atomic.Pointer[master.Pengaturan]:
//
//	func BaruSumberSekolah(awal master.Pengaturan) *SumberSekolah
//	func (s *SumberSekolah) Ambil() master.Pengaturan   // salinan nilai
//	func (s *SumberSekolah) Nama() string               // Ambil().NamaSekolah
//	func (s *SumberSekolah) Simpan(p master.Pengaturan)
type SumberSekolah struct {
	p atomic.Pointer[master.Pengaturan]
}

// PengelolaGuru adalah bagian master.Layanan untuk halaman guru (MS-06, G-071).
// Sandi mentah dari BuatGuru/ResetSandiGuru hanya ditampilkan sekali di respons POST itu.
type PengelolaGuru interface {
	DaftarGuru(ctx context.Context) ([]master.Guru, error)
	AmbilGuru(ctx context.Context, id uint64) (master.Guru, error)
	BuatGuru(ctx context.Context, pelakuID uint64, m master.MasukanGuru) (master.Guru, string, error)
	UbahGuru(ctx context.Context, pelakuID, id uint64, m master.MasukanGuru, aktif bool) (master.Guru, error)
	ResetSandiGuru(ctx context.Context, pelakuID, id uint64) (master.Guru, string, error)
	HapusGuru(ctx context.Context, pelakuID, id uint64) error
}

// PengelolaProfilGuru adalah bagian master.Layanan untuk halaman Profil guru.
type PengelolaProfilGuru interface {
	AmbilGuru(ctx context.Context, id uint64) (master.Guru, error)
	UbahProfilGuru(ctx context.Context, id uint64, nama, nip string) (master.Guru, error)
}

// PengelolaSiswa adalah bagian master.Layanan untuk halaman siswa (MS-02b, G-061).
type PengelolaSiswa interface {
	DaftarSiswa(ctx context.Context, f master.FilterSiswa) (master.HalamanSiswa, error)
	AmbilSiswa(ctx context.Context, id uint64) (master.Siswa, error)
	BuatSiswa(ctx context.Context, pelakuID uint64, m master.MasukanSiswa) (master.Siswa, error)
	UbahSiswa(ctx context.Context, pelakuID, id uint64, m master.MasukanSiswa, aktif bool) (master.Siswa, error)
	HapusSiswa(ctx context.Context, pelakuID, id uint64) error
	AksiMassalSiswa(ctx context.Context, pelakuID uint64, ids []uint64, aksi string, kelasID uint64) error
}

// ItemMenu satu tautan sidebar. Ikon = id simbol di web/static/icons/ikon.svg.
// Grup = judul kelompok di sidebar; item bergrup sama harus berurutan, "" = tanpa judul.
type ItemMenu struct {
	Grup  string
	Label string
	Href  string
	Ikon  string
	Aktif bool
	// Segera menandai halaman yang belum dibangun: tampil redup berlencana "Segera",
	// bukan tautan, dan tidak pernah aktif.
	Segera bool
}

// Remah satu langkah breadcrumb. Href kosong = halaman saat ini (aria-current="page").
// Grup true = label kelompok menu tanpa halaman sendiri (mis. "Data master"): teks biasa,
// tanpa tautan dan tanpa aria-current (G-061).
type Remah struct {
	Label string
	Href  string
}

// remahStaf membentuk breadcrumb staf dengan Beranda sebagai akar tunggal.
// Langkah terakhir sengaja tidak diberi Href agar menjadi halaman aktif.
func remahStaf(awal string, langkah ...Remah) []Remah {
	if len(langkah) == 0 {
		return []Remah{{Label: "Beranda"}}
	}
	out := make([]Remah, 0, len(langkah)+1)
	out = append(out, Remah{Label: "Beranda", Href: awal})
	out = append(out, langkah...)
	return out
}

// Layout adalah data wajib setiap halaman staf (template layout_admin). Halaman
// menanamkan Layout di struct datanya sendiri, mis. struct{ Layout; Ujian []ujian.Ujian }.
type Layout struct {
	Judul  string
	Pelaku auth.Pelaku
	Menu   []ItemMenu
	Remah  []Remah
	// TanpaRemah menyembunyikan breadcrumb (beranda dan monitor, G-136).
	TanpaRemah bool
}

// Kontrak fungsi (diimplementasikan eksekutor):
//
//	// Pasang mendaftarkan semua rute paket ini ke mux. Dipanggil lewat
//	// httpx.Deps.Rute yang diisi main.go: func(m *http.ServeMux) { halaman.Pasang(m, d) }.
//	func Pasang(mux *http.ServeMux, d Deps)
//
//	// MenuUntuk mengembalikan menu sidebar untuk peran. Aktif = SATU item saja: item
//	// yang Href-nya sama dengan path atau prefiks segmen penuh path, dan di antara
//	// yang cocok dipilih Href TERPANJANG (G-061; jadi /admin/kelas mengaktifkan Kelas,
//	// bukan Beranda /admin). Tanpa pengecualian per Href. Satu tabel menu per peran di
//	// menu.go. HANYA halaman yang sudah ada (R-24). Peran lain -> nil.
//	func MenuUntuk(peran auth.Peran, path string) []ItemMenu
//
// Rute (semua POST dilindungi http.CrossOriginProtection yang sudah ada di router):
//   - GET  /{$}     -> portal masuk untuk pengunjung tanpa sesi (G-103). Admin, guru, dan
//     siswa yang sudah masuk tetap diarahkan ke beranda peran masing-masing (G-064).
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
//     Server juga merender atribut `open` pada dialog itu agar form tampil tanpa JS;
//     dasar.js memanggil close() lalu showModal() (agar modal: backdrop, inert, Escape)
//     untuk dialog itu saat DOMContentLoaded dan, saat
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
//   - POST /admin/kelas/{id}/hapus      -> HapusKelasBesertaSiswa (form konfirmasi_nama, G-150); sukses 303 ...?pesan=kelas-dihapus.
//     master.ErrKelasDipakai -> 409, dialog hapus terbuka dengan pesan galat di dalamnya.
//   - {id} bukan bilangan > 0, atau ?ubah/?hapus id tidak ada -> 404 halaman galat.
//   - Validasi bentuk di handler memakai konstanta master (MaksRuneNamaKelas,
//     TingkatMin/Maks) agar galat inline tahu field-nya; master tetap otoritas akhir
//     (ErrInputKelas yang lolos -> galat umum di dialog, 400). ErrNamaKelasDipakai ->
//     galat inline field nama, 409.
//
// Rute MS-02b (G-061; semua auth.WajibPeranHalaman(terlarang, PeranAdmin)). Pola CRUD
// di atas berlaku, dengan perbedaan berikut:
//   - GET /admin/siswa?cari=&kelas=&hal= -> DaftarSiswa (master.UkuranHalaman per
//     halaman). Filter = form GET (input cari, select kelas dari Deps.Kelas.DaftarKelas,
//     tombol "Terapkan"). kelas/hal bukan bilangan, atau hal di luar jumlah halaman ->
//     diperlakukan 0/1 / halaman terakhir (bukan 404). cari > master.MaksRuneCari rune ->
//     galat inline di field cari, daftar tidak dimuat ulang dengan filter itu (400).
//     Kolom: No (urut global: (hal-1)*UkuranHalaman+i+1), NIS, Nama siswa (kiri), Kelas,
//     Status (badge Aktif/Nonaktif), Aksi (Ubah, Reset PIN, Hapus). Paginasi seperti
//     mockup A2 ("Menampilkan 1-50 dari 132 siswa", tombol sebelumnya/berikutnya +
//     nomor halaman sebagai <a>). Kosong tanpa filter -> state kosong + tambah;
//     kosong dengan filter -> "Tidak ada siswa yang cocok" + tautan hapus filter.
//   - Filter dipertahankan lintas aksi: tautan dialog membawa query filter saat ini,
//     form POST membawa hidden input cari/kelas/hal, dan redirect sukses kembali ke
//     /admin/siswa?<filter>&pesan=<kode> (query disusun ulang dari nilai tervalidasi
//     lewat url.Values, bukan disalin mentah).
//   - Dialog: ?tambah=1 (NIS, Nama, Kelas, PIN opsional "Kosongkan agar dibuat otomatis"),
//     ?ubah=<id> (NIS, Nama, Kelas, checkbox Aktif; tanpa PIN), ?reset=<id> (konfirmasi
//     reset PIN), ?hapus=<id> (konfirmasi hapus).
//   - POST /admin/siswa                 -> BuatSiswa. SUKSES TIDAK REDIRECT: 200 merender
//     halaman daftar (filter dari hidden input) dengan dialog "PIN siswa" terbuka berisi
//     nama + NIS + PIN mentah, teks "Catat PIN ini sekarang. PIN tidak bisa dilihat lagi;
//     bila lupa, reset PIN." dan tombol "Selesai" (tautan ke daftar). Header
//     Cache-Control: no-store. PIN tidak pernah masuk URL, log, atau atribut selain teks
//     dialog itu.
//   - POST /admin/siswa/{id}            -> UbahSiswa (aktif = checkbox "aktif" == "1");
//     sukses 303 ?<filter>&pesan=siswa-diubah.
//   - POST /admin/siswa/{id}/reset-pin  -> ResetPIN; sukses seperti BuatSiswa (200 +
//     dialog PIN + no-store). Teks tambahan: "Siswa ini keluar dari perangkat yang sedang
//     login."
//   - POST /admin/siswa/{id}/hapus      -> HapusSiswa; sukses 303 ...&pesan=siswa-dihapus.
//     master.ErrSiswaPunyaSesi -> 409, dialog hapus terbuka: "Siswa ini sudah pernah
//     ujian, jadi tidak bisa dihapus. Nonaktifkan saja lewat Ubah."
//   - Peta pesan: siswa-diubah -> "Data siswa diperbarui", siswa-dihapus -> "Siswa dihapus".
//   - Galat inline (validasi di handler dulu): NIS tidak cocok master.NISSah -> "NIS 1-32
//     karakter: huruf, angka, titik, garis miring, atau tanda hubung."; nama kosong /
//     > master.MaksRuneNamaSiswa -> "Nama wajib diisi, maksimal 150 karakter."; kelas
//     kosong/tidak ada di daftar kelas -> "Pilih kelas."; PIN terisi dan tidak cocok
//     master.PINSah -> "PIN harus 6 angka.". master.ErrNISDipakai -> 409 inline di NIS.
//     ErrInputSiswa yang lolos -> galat umum di dialog, 400.
//   - Tanpa kelas sama sekali: tombol "Tambah siswa" diganti teks "Buat kelas dulu" yang
//     menaut ke /admin/kelas?tambah=1.
//
// Tambahan master (diimplementasikan Gemini di internal/master/siswa.go, MS-02b),
// pembungkus tipis atas pola yang sudah ada, perilaku normalisasiSiswa TIDAK berubah:
//
//	// NISSah melaporkan apakah NIS (sesudah TrimSpace) cocok polaNIS.
//	func NISSah(nis string) bool
//	// PINSah melaporkan apakah PIN cocok polaPIN (6 angka).
//	func PINSah(pin string) bool
//
// Rute MS-06 guru (G-071; semua auth.WajibPeranHalaman(terlarang, PeranAdmin)). Pola
// CRUD dan pola halaman siswa MS-02b berlaku (dialog lewat query, POST + 303 + pesan,
// dialog rahasia sekali tampil + no-store), dengan perbedaan berikut:
//   - GET /admin/guru -> DaftarGuru. Tanpa paginasi dan tanpa filter (jumlah guru satu
//     sekolah kecil). Kolom: No, Nama guru (kiri), Username, Mapel (nama dipisah koma,
//     "-" bila belum ada), Status (badge Aktif/Nonaktif), Aksi (Ubah, Reset sandi, Hapus).
//     Kosong -> state kosong "Belum ada guru" + tombol tambah.
//   - Dialog: ?tambah=1 (Nama, Username, Kata sandi opsional "Kosongkan agar dibuat
//     otomatis", input type=password autocomplete=new-password), ?ubah=<id> (Nama,
//     Username, checkbox Aktif; tanpa sandi; catatan "Menonaktifkan membuat guru ini
//     langsung keluar."), ?reset=<id>, ?hapus=<id>. id tidak ada -> dialog tidak dibuka +
//     pesan galat umum (pola MS-02b), bukan 500.
//   - POST /admin/guru -> BuatGuru. Sukses 200 + dialog "Akun guru" berisi nama,
//     username, sandi mentah; teks "Catat kata sandi ini sekarang. Kata sandi tidak bisa
//     dilihat lagi; bila lupa, reset kata sandi." + tombol "Selesai" (tautan ke daftar).
//     Header Cache-Control: no-store. Sandi tidak pernah masuk URL, log, value input,
//     atau atribut selain teks dialog itu. Sandi yang DIISI admin juga ditampilkan
//     sekali dengan cara yang sama (konfirmasi apa yang tersimpan).
//   - POST /admin/guru/{id} -> UbahGuru (aktif = checkbox "aktif" == "1"); 303
//     ?pesan=guru-diubah.
//   - POST /admin/guru/{id}/reset-sandi -> ResetSandiGuru; sukses seperti BuatGuru +
//     teks "Guru ini keluar dari semua perangkat yang sedang login." Sesudah sukses
//     handler memanggil d.Pembatas.BukaStaf(guru.Username) (bila Pembatas tidak nil).
//   - POST /admin/guru/{id}/hapus -> HapusGuru; 303 ?pesan=guru-dihapus.
//     master.ErrGuruDipakai -> 409, dialog hapus terbuka: "Guru ini sudah dipakai di
//     ujian atau penilaian, jadi tidak bisa dihapus. Nonaktifkan saja lewat Ubah."
//   - Peta pesan: guru-diubah -> "Data guru diperbarui", guru-dihapus -> "Guru dihapus".
//   - Galat inline (validasi di handler dulu): nama kosong / > master.MaksRuneNamaGuru ->
//     "Nama wajib diisi, maksimal 150 karakter."; username tidak master.UsernameSah ->
//     "Username 3-64 karakter: huruf kecil, angka, titik, garis bawah, atau tanda
//     hubung."; sandi terisi dan < master.MinPanjangSandiGuru atau >
//     auth.MaksPanjangSandi byte -> "Kata sandi minimal 8 karakter.";
//     master.ErrUsernameDipakai -> 409 inline di Username "Username sudah dipakai.".
//     Nilai field yang dikirim ulang saat galat: nama dan username saja (sandi TIDAK).
//   - Menu admin: item "Guru" (Href /admin/guru, ikon i-users) sesudah "Siswa".
//
// Rute MS-08b mapel (G-072; semua auth.WajibPeranHalaman(terlarang, PeranAdmin)). Pola
// CRUD MS-01b berlaku PENUH (termasuk 404 untuk ?ubah/?hapus/?guru id tidak ada), dengan:
//   - GET /admin/mapel -> Daftar + PengampuSemua (dua query, tanpa paginasi/filter).
//     Kolom: No, Kode, Nama mapel (kiri), Guru pengampu (nama dipisah koma; guru nonaktif
//     diberi akhiran " (nonaktif)"; "Belum ada" bila kosong), Aksi (Ubah, Atur guru,
//     Hapus). Kosong -> state kosong "Belum ada mapel" + tombol tambah.
//   - Dialog ?tambah=1 / ?ubah=<id>: field Kode (maxlength 20, petunjuk "Huruf besar,
//     angka, atau tanda hubung. Contoh: MTK, B-IND") dan Nama mapel (maxlength 100).
//   - POST /admin/mapel -> Buat; 303 ?pesan=mapel-dibuat. POST /admin/mapel/{id} -> Ubah;
//     303 ?pesan=mapel-diubah. POST /admin/mapel/{id}/hapus -> Hapus; 303
//     ?pesan=mapel-dihapus. master.ErrMapelDipakai -> 409, dialog hapus terbuka: "Mapel
//     ini sudah dipakai ujian, jadi tidak bisa dihapus." Dialog hapus menyebut bahwa
//     penugasan guru ke mapel ini ikut terhapus.
//   - Galat inline: kode tidak master.KodeMapelSah -> "Kode 1-20 karakter: huruf besar,
//     angka, atau tanda hubung."; nama kosong / > master.MaksRuneNamaMapel rune -> "Nama
//     wajib diisi, maksimal 100 karakter."; master.ErrKodeMapelDipakai -> 409 inline di
//     Kode "Kode sudah dipakai mapel lain.".
//   - Dialog ?guru=<id> "Atur guru <nama mapel>": form POST /admin/mapel/{id}/guru berisi
//     fieldset (legend "Guru pengampu") dengan satu checkbox name="guru_id" value=<id> per
//     guru AKTIF dari Deps.Guru.DaftarGuru (urut nama; label nama + username), tercentang
//     bila id ada di GuruMapel. Pengampu nonaktif TIDAK dijadikan checkbox; bila ada,
//     tampil teks "Guru nonaktif berikut akan dilepas saat disimpan: <nama>, ..." (karena
//     AturGuru hanya menerima guru aktif). Tanpa guru aktif sama sekali: teks "Belum ada
//     guru aktif." + tautan ke /admin/guru?tambah=1, tombol simpan tidak dirender.
//     Mengosongkan semua centang SAH (mapel tanpa pengampu).
//   - POST /admin/mapel/{id}/guru -> AturGuru(r.Form["guru_id"]); setiap nilai harus
//     bilangan > 0 (selain itu 400 halaman galat, AturGuru tidak dipanggil); maksimal 500
//     nilai (lebih -> 400). Sukses 303 ?pesan=mapel-guru-diatur. master.ErrBukanGuru
//     (guru dinonaktifkan/dihapus di antara buka dialog dan simpan) -> 409, dialog guru
//     dirender ulang dengan data TERBARU + galat "Daftar guru berubah. Periksa lagi lalu
//     simpan." ErrMapelTidakAda -> 404.
//   - Peta pesan: mapel-dibuat -> "Mapel ditambahkan", mapel-diubah -> "Mapel
//     diperbarui", mapel-dihapus -> "Mapel dihapus", mapel-guru-diatur -> "Guru pengampu
//     disimpan".
//   - Menu admin: item "Mapel" (Href /admin/mapel, ikon i-file-text) sesudah "Guru".
//     Remah: {Label: "Data master", Grup: true}, {Label: "Mapel"}.
//
// Rute MS-03b impor siswa (G-074; semua auth.WajibPeranHalaman(terlarang, PeranAdmin)).
// Layout admin, remah {Label: "Data master", Grup: true}, {Label: "Siswa", Href:
// "/admin/siswa"}, {Label: "Impor"}; menu aktif "Siswa". Tombol "Impor siswa"
// (<a class="tombol"> gaya dasar, ikon i-file-spreadsheet) ditambahkan di bilah-alat /admin/siswa.
//   - GET /admin/siswa/impor -> halaman unggah: langkah singkat (1 unduh template, 2 isi,
//     3 unggah lalu periksa pratinjau), tautan template CSV dan XLSX, keterangan kolom
//     (nis, nama, kelas = nama kelas persis seperti di daftar kelas, pin opsional 6 angka
//     "kosongkan agar dibuat otomatis"), batas "maksimal 2000 siswa, 5 MB", form
//     multipart (input file name="berkas" accept=".csv,.xlsx", required). Tanpa kelas
//     sama sekali: form diganti teks "Buat kelas dulu" + tautan /admin/kelas?tambah=1.
//     ?pesan=pratinjau-kedaluwarsa -> galat "Pratinjau sudah kedaluwarsa atau sudah
//     dipakai. Unggah file lagi." (peta pesan tetap, pola MS-01b).
//   - GET /admin/siswa/impor/template.csv dan /template.xlsx -> master.TulisTemplateImpor;
//     Content-Disposition attachment; filename="template-impor-siswa.csv|.xlsx", tipe
//     text/csv; charset=utf-8 | application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.
//   - POST /admin/siswa/impor -> http.MaxBytesReader(master.MaksUkuranImpor + 1<<20),
//     ParseMultipartForm; format dari ekstensi nama file (.csv/.xlsx, tidak peka huruf;
//     lainnya -> galat "Pilih file .csv atau .xlsx."). Body terlalu besar -> 413 halaman
//     unggah dengan galat "File lebih dari 5 MB.". master.BacaImpor gagal
//     (master.ErrFileImpor) -> 400 halaman unggah dengan galat "File tidak bisa dibaca."
//     + baris rincian = teks galat sesudah awalan ErrFileImpor (di-escape template; detail
//     lengkap juga ke log). Lalu PratinjauImpor -> 200 halaman pratinjau:
//       * ringkasan: nama file, jumlah baris lolos, jumlah galat;
//       * Galat tidak kosong: tabel galat (Baris, Kolom, Pesan) urut baris, teks "Perbaiki
//         file lalu unggah lagi. Tidak ada yang disimpan." + form unggah lagi; TANPA
//         tombol simpan dan TANPA Taruh;
//       * Galat kosong: Taruh -> form POST /admin/siswa/impor/simpan berisi hidden
//         token saja + tombol "Simpan N siswa"; tabel pratinjau (No, NIS, Nama, Kelas,
//         PIN = "Dari file" | "Dibuat otomatis"; PIN dari file TIDAK PERNAH ditampilkan
//         di pratinjau) maksimal 100 baris pertama + teks "dan N baris lainnya" bila lebih.
//   - POST /admin/siswa/impor/simpan -> Ambil(pelaku, token). ok=false -> 303
//     /admin/siswa/impor?pesan=pratinjau-kedaluwarsa. Lalu SimpanImpor:
//       * master.ErrImporBerGalat (data berubah sejak pratinjau, mis. NIS sudah dibuat
//         admin lain) -> 409 halaman pratinjau dengan Galat terbaru, tanpa tombol simpan;
//       * sukses -> 200, Cache-Control: no-store, halaman hasil: "N siswa disimpan",
//         tabel (No, NIS, Nama, Kelas, PIN) SEMUA siswa terimpor dengan PIN mentah (sekali
//         tampil, kelas pin-tampil TIDAK dipakai; PIN di sel tabel biasa dengan kelas
//         .angka yang sudah ada), teks "Catat atau cetak daftar ini sekarang
//         (Ctrl+P). PIN tidak bisa dilihat lagi; bila lupa, reset PIN per siswa." +
//         tautan "Ke daftar siswa". PIN tidak masuk URL, log, atau atribut.
//   - Semua galat lain -> 500 halaman galat + log (tanpa isi file dan tanpa PIN).
//
// Rute MS-09 pengaturan sekolah (G-076; auth.WajibPeranHalaman(terlarang, PeranAdmin)):
//   - GET /admin/pengaturan -> form dalam .kartu (bukan dialog): "Nama sekolah" (input,
//     maxlength 150, required, petunjuk "Tampil di judul halaman, layar login, dan kartu
//     login siswa.") dan "Kop laporan" (textarea .textarea, maxlength 500, rows 4,
//     petunjuk "Opsional. Baris teks di atas laporan nilai, misalnya nama yayasan dan
//     alamat."). Nilai awal dari d.Sekolah.Ambil() (tanpa query).
//   - POST /admin/pengaturan -> validasi di handler dengan konstanta master (galat inline:
//     nama kosong/> 150 rune -> "Nama sekolah wajib diisi, maksimal 150 karakter."; kop >
//     500 rune -> "Kop laporan maksimal 500 karakter."; 400, nilai dipertahankan) lalu
//     UbahPengaturan; sukses -> d.Sekolah.Simpan(hasil) lalu 303
//     /admin/pengaturan?pesan=pengaturan-disimpan -> toast "Pengaturan disimpan".
//     ErrInputPengaturan yang lolos validasi handler -> galat umum 400.
//   - Menu admin: item terakhir "Pengaturan" (Href /admin/pengaturan, ikon i-settings).
//     Remah: {Label: "Pengaturan"}.
//   - Semua literal "CBT Sekolah" di web/templates (layout admin/dasar/siswa: <title> dan
//     nama di sidebar/kepala; login staf dan login siswa: <h1>) diganti {{namaSekolah}}.
//     Remah "CBT Sekolah" di beranda.go dan monitor.go diganti d.Sekolah.Nama() (bila
//     d.Sekolah nil: master.NamaSekolahBawaan). Kop laporan BELUM ditampilkan di mana pun
//     (dipakai LP-01/LP-03).
//
// Rute AU-12b siswa (G-063). Layout "siswa" (web/templates/layout/siswa.html), tanpa
// sidebar; target sentuh 44 px; mockup S1 (masuk) dan S2 (konfirmasi + token).
// Perangkat = sesi.Perangkat{SiswaID: Pelaku.ID, DeviceHash: Pelaku.DeviceHash,
// Jenis: Pelaku.Jenis}.
//   - GET  /siswa/login  -> form NIS + PIN (S1). Sudah login sebagai siswa -> 303 /siswa.
//     Login staf yang masih aktif tidak menghalangi (form tetap tampil).
//   - POST /siswa/login  -> Deps.MasukSiswa (IP = host r.RemoteAddr, UserAgent, TokenLama =
//     cookie lama). Sukses: auth.TulisCookie, 303 /siswa. ErrKredensialSalah/ErrAkunNonaktif
//     -> 401, SATU pesan "NIS atau PIN salah.", NIS diisi ulang, PIN tidak.
//     *auth.GalatTunggu -> 429 + Retry-After (detik ke atas) + "Terlalu banyak percobaan.
//     Coba lagi dalam N detik." Galat lain 500.
//   - POST /logout (sudah ada): pelaku siswa -> 303 /siswa/login; selain itu /login.
//   - GET  /siswa  (WajibPeranHalaman(terlarang, PeranSiswa); belum masuk -> /siswa/login)
//     -> DaftarUjianSiswa. Kartu per ujian: judul, mapel, jam Mulai-Selesai (format
//     "07.30-09.00", tanggal bila bukan hari ini), durasi, jumlah soal, dan satu aksi:
//     terbuka + belum ada sesi/belum_mulai -> "Mulai" (<a> ke /siswa/ujian/{id});
//     sedang_ujian/keluar_paksa -> "Lanjutkan" (<a> ke /siswa/sesi/{sesi_id});
//     selesai -> teks "Jawaban terkirim" tanpa tombol; belum_dibuka -> "Dibuka pukul 07.30"
//     tanpa tombol; ditutup tanpa sesi -> "Sudah ditutup". Kosong -> "Belum ada ujian untuk
//     kelasmu hari ini." Tanpa auto-refresh (G-066: tanpa realtime).
//   - GET  /siswa/ujian/{id} -> AmbilUjianSiswa (ErrBukanPeserta / id rusak -> 404).
//     sedang_ujian/keluar_paksa -> 303 /siswa/sesi/{sesi_id}. selesai -> halaman "Jawaban
//     terkirim" (S6, tanpa nilai: G-030 O-1). Selain itu konfirmasi S2: "{n} soal · {durasi}
//     menit · {mulai}-{selesai}", teks perangkat dari Pelaku.Jenis (hp: "Perangkat
//     terdeteksi: HP. Jangan berpindah aplikasi selama ujian. Pindah aplikasi {batas} kali
//     mengunci ujian sampai pengawas membukanya."; laptop/kosong: "Perangkat terdeteksi:
//     laptop. Ujian berjalan dalam layar penuh. Keluar dari layar penuh atau pindah jendela
//     {batas} kali mengunci ujian sampai pengawas membukanya."), paragraf offline S2, field
//     "Token dari pengawas" HANYA bila PerluToken (autocomplete off, autocapitalize
//     characters), tombol "Mulai ujian" (nonaktif + teks jendela bila bukan terbuka).
//   - POST /siswa/ujian/{id}/mulai (field token) -> Deps.Pemulai.Mulai. Sukses 303
//     /siswa/sesi/{Info.SesiID} (halaman ujian UI-03). Galat -> render ulang S2:
//     ErrTokenUjianSalah 403 inline "Token salah. Tanyakan token ke pengawas ruangan.";
//     *sesi.GalatTunggu 429 + Retry-After + "Terlalu banyak token salah. Coba lagi dalam N
//     detik."; ErrDiLuarJadwal 403 "Ujian ini belum dibuka atau sudah ditutup.";
//     ErrTokenLama 409 halaman "Ujian ini sedang dikerjakan di perangkat lain. Masuk ulang
//     di perangkat ini untuk melanjutkan di sini."; ErrSudahSelesai -> 303 /siswa/ujian/{id};
//     ErrBukanPeserta -> 404; galat lain 500.
//   - /siswa/sesi/{id} BELUM ada di AU-12b (UI-03). Tes memeriksa header Location saja.
//
// Rute UI-03 halaman ujian siswa (G-066; mockup S3 HP, L1 laptop, S4/S5/S6 layar status):
//   - GET  /siswa/sesi/{id} (WajibPeranHalaman siswa, belum masuk -> /siswa/login)
//     -> Deps.SesiSiswa.AmbilSesiSiswa(Pelaku.ID, id). Deps.SesiSiswa diisi
//     layananSesi di main.go. id rusak / ErrBukanPeserta -> 404 HTML.
//     StatusSesi selesai -> 303 /siswa/ujian/{UjianID} (halaman terkirim AU-12b).
//     Selain itu 200 kerangka template "siswa-sesi" + header Cache-Control: no-store:
//     judul, mapel, nama pelaku (NIS ditunda: auth.Pelaku belum membawanya, HO-161),
//     dan elemen akar dengan data-sesi-id,
//     data-ujian-id, data-perangkat (Pelaku.Jenis; "" diperlakukan laptop),
//     data-jeda-sinkron (detik, sesi.JedaSinkronKlien), data-jeda-detak (detik,
//     sesi.JedaDetak). Soal, jawaban, dan timer TIDAK di HTML: dimuat JS lewat
//     GET /api/sesi/{id}/soal (perangkat dicek di sana; 409 -> layar diambil alih).
//     Script: hanya file statis lokal (CSP, tanpa inline). Tanpa layout sidebar.
//
// Rute PW-01 monitor pengawas (G-066 polling, G-069; mockup A3):
//   - GET /admin/ujian/{id}/monitor (WajibPeranHalaman admin) dan
//     GET /guru/ujian/{id}/monitor (WajibPeranHalaman guru): handler yang sama,
//     dibedakan awalan path untuk Menu/Remah (pola tanganiBeranda).
//     -> Deps.Monitor.Monitor(ctx, Pelaku, id). id rusak / galat.ErrTidakDitemukan ->
//     404 HTML; galat.ErrTerlarang (akses.ErrTidakBerwenang) -> 403 HTML; lainnya 500.
//     Sukses -> 200 template "monitor" (layout admin) + header Cache-Control: no-store.
//     Isi server: judul, daftar kelas unik dari Baris (urut nama), batas pelanggaran,
//     token ujian bila ada, jumlah soal; elemen akar dengan data-ujian-id dan
//     data-jeda-monitor (detik, sesi.JedaMonitorKlien); snapshot awal sesi.Monitor
//     lengkap sebagai teks JSON di <div id="data-monitor" hidden> (json.Marshal lalu
//     di-escape html/template; JS membaca textContent). Bukan <script type=
//     "application/json">: httpx TestTanpaInline menolak setiap <script> tanpa src
//     (deviasi HO-170 diterima di HO-172). Kartu
//     siswa dirender JS dari snapshot itu lalu diperbarui lewat polling
//     GET /api/ujian/{id}/monitor (RT-02). Tanpa query DB lain selain Monitor.
//   - Beranda admin dan guru: setiap baris "Ujian berlangsung" diberi tautan
//     "Pantau" ke monitor ujian itu (path sesuai peran). Menu sidebar tidak berubah
//     (R-24: belum ada halaman daftar ujian).
//   - PW-01 TIDAK memuat tombol tambah waktu, tutup ujian, buka kunci, atau ekspor
//     (PW-02/LP; R-24 tanpa kontrol palsu).
//   - PW-02 (G-070) menambah buka kunci, paksa selesai, dan tambah waktu (per siswa
//     dan semua) di template + monitor.js yang sama, memanggil rute aksi apistaf.
//     Handler halaman TIDAK berubah. "Tutup ujian" (paksa selesai semua) dan ekspor
//     tetap tidak ada (belum ada domainnya; R-24).
