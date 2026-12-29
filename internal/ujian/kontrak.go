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
	ErrJenisUjian    = fmt.Errorf("ujian: jenis ujian tidak dikenal: %w", galat.ErrTidakValid) // 400
	ErrUjianDipakai  = fmt.Errorf("ujian: ujian sudah punya sesi siswa: %w", galat.ErrKonflik) // 409
)

// Ujian adalah baris tabel ujian. Waktu dalam zona Asia/Jakarta (DSN loc).
type Ujian struct {
	ID               uint64
	Judul            string
	Jenis            string  // kode UH/PTS/PAS/PAT/KUIS/TO/LAIN
	TahunAjaranID    *uint64 // nil: ujian lama tanpa tahun ajaran
	MapelID          uint64
	GuruID           uint64 // pembuat; hak kelola tetap dari guru_mapel (G-039)
	DurasiMenit      int
	Mulai            time.Time
	Selesai          time.Time
	BatasPelanggaran int
	AcakSoal         bool
	AcakOpsi         bool
	HurufOpsi        bool   // UI-13: tampilkan huruf A-D pada pilihan ganda di layar siswa
	Token            string // "" bila tanpa token

	// Verifikasi soal (G-144). StatusSoal salah satu StatusSoal*; TenggatSoal nil = tanpa tenggat.
	StatusSoal  string
	CatatanSoal string
	TenggatSoal *time.Time
	Target      TargetSoal
}

// TargetSoal adalah jumlah soal yang diminta panitia per tipe; 0 = tanpa target.
// Essay mencakup essay_kertas dan essay_ketik.
type TargetSoal struct {
	PG    int
	Jodoh int
	Essay int
}

// Ada bernilai true bila panitia menetapkan minimal satu target.
func (t TargetSoal) Ada() bool { return t.PG > 0 || t.Jodoh > 0 || t.Essay > 0 }

// Masukan adalah isian Buat/Ubah. Token tidak di sini: diatur lewat AturToken.
type Masukan struct {
	Judul            string // TrimSpace, 1..MaksRuneJudul rune
	Jenis            string // "" -> "UH"; selain itu salah satu kode jenis (UJ-06)
	TahunAjaranID    uint64 // Buat: 0 -> tahun ajaran aktif (NULL bila belum ada); Ubah: 0 -> tidak diubah
	MapelID          uint64
	DurasiMenit      int // MinDurasiMenit..MaksDurasiMenit
	Mulai            time.Time
	Selesai          time.Time // wajib setelah Mulai
	BatasPelanggaran int       // 0 -> BawaanBatasPelanggaran; selain itu Min..Maks
	AcakSoal         bool
	AcakOpsi         bool
	HurufOpsi        bool // false = pilihan ganda tanpa huruf A-D (UI-13)
}

// Filter menyaring Daftar (UJ-06). Nilai nol = tanpa saring.
type Filter struct {
	TahunAjaranID uint64
	Jenis         string
}

var jenisSah = map[string]bool{"UH": true, "PTS": true, "PAS": true, "PAT": true, "KUIS": true, "TO": true, "LAIN": true}
