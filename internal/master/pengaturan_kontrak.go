package master

// File ini KONTRAK MS-09 dari perancang (Claude, G-076). Implementasi di pengaturan.go
// oleh eksekutor. Logo dikelola terpisah oleh MS-09b.

import (
	"fmt"

	"cbt-go/internal/galat"
)

// Kunci baris tabel pengaturan yang dikelola MS-09 dan profil sekolah beranda admin.
const (
	KunciNamaSekolah   = "nama_sekolah"
	KunciKopLaporan    = "kop_laporan"
	KunciWarnaDasar    = "warna_dasar"
	KunciNPSN          = "npsn"
	KunciAlamatSekolah = "alamat_sekolah"
	KunciKepalaSekolah = "kepala_sekolah"
	KunciAkreditasi    = "akreditasi"

	WarnaDasarBawaan      = "indigo"
	NamaSekolahBawaan     = "CBT Sekolah" // dipakai bila baris nama_sekolah belum ada
	MaksRuneNamaSekolah   = 150
	MaksRuneKopLaporan    = 500
	MaksRuneNPSN          = 30
	MaksRuneAlamatSekolah = 300
	MaksRuneKepalaSekolah = 150
	MaksRuneAkreditasi    = 30
)

// DaftarWarnaDasar adalah nilai warna_dasar yang sah. Tiap nilai punya blok token
// di web/static/css/token.css; tambah di kedua tempat sekaligus.
var DaftarWarnaDasar = []string{WarnaDasarBawaan, "biru", "biru-cerah", "teal", "hijau", "jingga", "beri"}

// ErrInputPengaturan: nama kosong/terlalu panjang atau isian profil melebihi batas. 400.
var ErrInputPengaturan = fmt.Errorf("master: input pengaturan tidak sah: %w", galat.ErrTidakValid)

// Pengaturan adalah identitas sekolah untuk tampilan, kartu login (MS-05), beranda, dan laporan.
type Pengaturan struct {
	NamaSekolah   string
	WarnaDasar    string
	KopLaporan    string // boleh kosong; baris baru disimpan sebagai "\n" (CRLF dinormalisasi)
	NPSN          string // opsional
	Alamat        string // opsional; baris baru dinormalisasi ke "\n"
	KepalaSekolah string // opsional
	Akreditasi    string // opsional (mis. A, B, C, Unggul)
}

// AmbilPengaturan hanya membaca nilai tersimpan dan memakai nilai bawaan untuk
// kunci yang belum ada. UbahPengaturan memvalidasi dan menyimpan identitas
// serta warna dasar bersama audit dalam satu transaksi.
