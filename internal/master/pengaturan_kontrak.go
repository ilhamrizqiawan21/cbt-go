package master

// File ini KONTRAK MS-09 dari perancang (Claude, G-076). Implementasi di pengaturan.go
// oleh eksekutor. Logo dikelola terpisah oleh MS-09b.

import (
	"fmt"

	"cbt-go/internal/galat"
)

// Kunci baris tabel pengaturan yang dikelola MS-09. Kunci lain tidak dibaca/ditulis.
const (
	KunciNamaSekolah = "nama_sekolah"
	KunciKopLaporan  = "kop_laporan"
	KunciWarnaDasar  = "warna_dasar"

	WarnaDasarBawaan    = "indigo"
	NamaSekolahBawaan   = "CBT Sekolah" // dipakai bila baris nama_sekolah belum ada
	MaksRuneNamaSekolah = 150
	MaksRuneKopLaporan  = 500
)

// DaftarWarnaDasar adalah nilai warna_dasar yang sah. Tiap nilai punya blok token
// di web/static/css/token.css; tambah di kedua tempat sekaligus.
var DaftarWarnaDasar = []string{WarnaDasarBawaan, "biru", "biru-cerah", "teal", "hijau", "jingga", "beri"}

// ErrInputPengaturan: nama kosong/terlalu panjang atau kop terlalu panjang. 400.
var ErrInputPengaturan = fmt.Errorf("master: input pengaturan tidak sah: %w", galat.ErrTidakValid)

// Pengaturan adalah identitas sekolah untuk tampilan, kartu login (MS-05), dan laporan.
type Pengaturan struct {
	NamaSekolah string
	WarnaDasar  string
	KopLaporan  string // boleh kosong; baris baru disimpan sebagai "\n" (CRLF dinormalisasi)
}

// AmbilPengaturan hanya membaca nilai tersimpan dan memakai nilai bawaan untuk
// kunci yang belum ada. UbahPengaturan memvalidasi dan menyimpan identitas
// serta warna dasar bersama audit dalam satu transaksi.
