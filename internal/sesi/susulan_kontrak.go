package sesi

import (
	"fmt"
	"time"

	"cbt-go/internal/galat"
)

// KONTRAK UJ-05 (susulan per siswa) dan UJ-09 (reset ujian), G-103/G-107.
//
// Susulan = jendela pengerjaan khusus satu siswa untuk satu ujian, disimpan di
// sesi_ujian.susulan_mulai/susulan_selesai. Mulai, ujian_siswa, dan batas_waktu sudah memakai
// COALESCE(susulan_*, ujian.*), jadi jadwal susulan tidak butuh jalur baca baru.

var (
	// ErrSusulanTidakBisa: sesi siswa sudah berjalan (sedang_ujian/keluar_paksa), 409.
	ErrSusulanTidakBisa = fmt.Errorf("sesi: siswa sedang atau sudah mengerjakan, susulan tidak bisa dijadwalkan: %w", galat.ErrKonflik)
	// ErrJendelaSusulan: selesai <= mulai atau jendela lebih pendek dari durasi ujian, 400.
	ErrJendelaSusulan = fmt.Errorf("sesi: jendela susulan tidak sah: %w", galat.ErrTidakValid)
)

const (
	MaksCatatanSusulan = 255 // rune, sesuai sesi_ujian.susulan_catatan
	MaksSiswaSusulan   = 500 // siswa per panggilan Jadwalkan
)

// Susulan: satu peserta ujian yang belum mulai mengerjakan beserta jadwal susulannya (bila ada).
// Siswa yang sedang atau sudah mengerjakan tidak dimuat.
type Susulan struct {
	SiswaID uint64
	NIS     string
	Nama    string
	Kelas   string
	Mulai   *time.Time // nil = belum dijadwalkan
	Selesai *time.Time
	Catatan string
	SesiAda bool // sudah ada baris sesi belum_mulai
}

// JadwalSusulan adalah masukan Jadwalkan. Mulai/Selesai waktu dinding sekolah (+07:00).
type JadwalSusulan struct {
	UjianID  uint64
	SiswaIDs []uint64 // 1..MaksSiswaSusulan, tanpa duplikat bermakna; semua harus peserta aktif
	Mulai    time.Time
	Selesai  time.Time
	Catatan  string
}

// ResetHasil: jumlah sesi yang dihapus oleh ResetSesi.
type ResetHasil struct {
	Jumlah int64
}
