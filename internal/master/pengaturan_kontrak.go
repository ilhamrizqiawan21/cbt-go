package master

// File ini KONTRAK MS-09 dari perancang (Claude, G-076). Implementasi di pengaturan.go
// oleh eksekutor, test-first. Jangan ubah file ini. Logo = MS-09b (P1), bukan di sini.

import (
	"fmt"

	"cbt-go/internal/galat"
)

// Kunci baris tabel pengaturan yang dikelola MS-09. Kunci lain tidak dibaca/ditulis.
const (
	KunciNamaSekolah = "nama_sekolah"
	KunciKopLaporan  = "kop_laporan"

	NamaSekolahBawaan   = "CBT Sekolah" // dipakai bila baris nama_sekolah belum ada
	MaksRuneNamaSekolah = 150
	MaksRuneKopLaporan  = 500
)

// ErrInputPengaturan: nama kosong/terlalu panjang atau kop terlalu panjang. 400.
var ErrInputPengaturan = fmt.Errorf("master: input pengaturan tidak sah: %w", galat.ErrTidakValid)

// Pengaturan adalah identitas sekolah untuk tampilan, kartu login (MS-05), dan laporan.
type Pengaturan struct {
	NamaSekolah string
	KopLaporan  string // boleh kosong; baris baru disimpan sebagai "\n" (CRLF dinormalisasi)
}

// Kontrak method *Layanan (diimplementasikan eksekutor di pengaturan.go):
//
//	// AmbilPengaturan: SATU query `SELECT kunci, nilai FROM pengaturan WHERE kunci IN (?, ?)`.
//	// Baris yang belum ada -> nilai bawaan (NamaSekolahBawaan, kop ""). Tidak menulis apa pun.
//	func (l *Layanan) AmbilPengaturan(ctx context.Context) (Pengaturan, error)
//
//	// UbahPengaturan menormalisasi (TrimSpace keduanya; kop: "\r\n" dan "\r" -> "\n"),
//	// memvalidasi (nama 1..MaksRuneNamaSekolah rune, kop 0..MaksRuneKopLaporan rune; selain
//	// itu ErrInputPengaturan tanpa query), lalu dalam SATU db.DalamTx menulis kedua kunci
//	// dengan `INSERT ... ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)` (atau alias baris
//	// MySQL 8) dan audit.AksiPengaturanUbah, Objek "pengaturan", Detail {nama_sekolah,
//	// panjang_kop}. Mengembalikan nilai sesudah normalisasi.
//	func (l *Layanan) UbahPengaturan(ctx context.Context, pelakuID uint64, p Pengaturan) (Pengaturan, error)
