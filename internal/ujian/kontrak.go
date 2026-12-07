// Package ujian memegang jadwal ujian, penugasan kelas, dan token ujian.
//
// File ini adalah KONTRAK dari perancang (Claude, UJ-01a). Implementasi di
// ujian.go sesuai docs/tiket/UJ-01a.md. Halaman ada di UJ-01b setelah GV-02.
package ujian

import (
	"fmt"
	"time"

	"cbt-go/internal/galat"
)

// Batas validasi (TODO UJ-01, G-030). Diubah hanya lewat tiket baru.
const (
	MaksRuneJudul          = 200
	MinDurasiMenit         = 1
	MaksDurasiMenit        = 480
	MinBatasPelanggaran    = 1
	MaksBatasPelanggaran   = 20
	BawaanBatasPelanggaran = 3 // G-030 O-2
	PanjangToken           = 6
	AlfabetToken           = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // tanpa I, O, 0, 1 (G-041)
)

var (
	ErrUjianTidakAda = fmt.Errorf("ujian: ujian tidak ada: %w", galat.ErrTidakDitemukan)       // 404
	ErrInputUjian    = fmt.Errorf("ujian: input tidak sah: %w", galat.ErrTidakValid)           // 400
	ErrUjianBerjalan = fmt.Errorf("ujian: ujian punya sesi berjalan: %w", galat.ErrKonflik)    // 409
	ErrUjianDipakai  = fmt.Errorf("ujian: ujian sudah punya sesi siswa: %w", galat.ErrKonflik) // 409
)

// Ujian adalah baris tabel ujian. Waktu dalam zona Asia/Jakarta (DSN loc).
type Ujian struct {
	ID               uint64
	Judul            string
	MapelID          uint64
	GuruID           uint64 // pembuat; hak kelola tetap dari guru_mapel (G-039)
	DurasiMenit      int
	Mulai            time.Time
	Selesai          time.Time
	BatasPelanggaran int
	AcakSoal         bool
	AcakOpsi         bool
	Token            string // "" bila tanpa token
}

// Masukan adalah isian Buat/Ubah. Token tidak di sini: diatur lewat AturToken.
type Masukan struct {
	Judul            string // TrimSpace, 1..MaksRuneJudul rune
	MapelID          uint64
	DurasiMenit      int // MinDurasiMenit..MaksDurasiMenit
	Mulai            time.Time
	Selesai          time.Time // wajib setelah Mulai
	BatasPelanggaran int       // 0 -> BawaanBatasPelanggaran; selain itu Min..Maks
	AcakSoal         bool
	AcakOpsi         bool
}
