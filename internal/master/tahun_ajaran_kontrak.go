package master

// KONTRAK TA-01/TA-02 (G-103, G-104): tahun ajaran + semester aktif, jenis ujian,
// pemetaan ulang rombel massal. Pengganti kenaikan kelas (dikecualikan G-103):
// tidak ada logika naik/tinggal tingkat, admin memilih kelas tujuan per kelas asal.

import (
	"fmt"

	"cbt-go/internal/galat"
)

var (
	ErrTahunAjaranTidakAda   = fmt.Errorf("master: tahun ajaran tidak ada: %w", galat.ErrTidakDitemukan)  // 404
	ErrTahunAjaranDipakai    = fmt.Errorf("master: tahun ajaran sudah punya ujian: %w", galat.ErrKonflik) // 409
	ErrTahunAjaranAda        = fmt.Errorf("master: tahun ajaran dan semester itu sudah ada: %w", galat.ErrKonflik)
	ErrTahunAjaranAktif      = fmt.Errorf("master: tahun ajaran aktif tidak boleh dihapus: %w", galat.ErrKonflik)
	ErrInputTahunAjaran      = fmt.Errorf("master: input tahun ajaran tidak sah: %w", galat.ErrTidakValid) // 400
	ErrPetaRombelInput       = fmt.Errorf("master: pemetaan rombel tidak sah: %w", galat.ErrTidakValid)    // 400
	ErrPetaRombelSedangUjian = fmt.Errorf("master: ada siswa kelas asal yang sedang ujian: %w", galat.ErrKonflik)
)

// Semester tahun ajaran.
const (
	SemesterGanjil = "ganjil"
	SemesterGenap  = "genap"
)

// JenisUjian: kode yang disimpan di ujian.jenis dan labelnya untuk UI/cetak.
type JenisUjian struct{ Kode, Label string }

// DaftarJenisUjian berurutan tetap; "UH" adalah bawaan.
var DaftarJenisUjian = []JenisUjian{
	{"UH", "Ulangan harian"}, {"PTS", "Penilaian tengah semester"}, {"PAS", "Penilaian akhir semester"},
	{"PAT", "Penilaian akhir tahun"}, {"KUIS", "Kuis"}, {"TO", "Try out"}, {"LAIN", "Lainnya"},
}

// Kontrak (tahun_ajaran.go):
//
//	type TahunAjaran struct { ID uint64; Nama, Semester string; Aktif bool; JumlahUjian int }
//	type PetaRombel struct { AsalID, TujuanID uint64; Lulus bool }
//	type HasilPetaRombel struct { Pindah, Lulus int }
//
//	// Nama "2026/2027" (tahun kedua = pertama + 1; spasi sekitar "/" dibuang), semester ganjil|genap.
//	// jadikanAktif: aktifkan dalam transaksi yang sama. Audit tahun_ajaran.buat (+ .aktif).
//	BuatTahunAjaran(ctx, pelakuID, nama, semester string, jadikanAktif bool) (TahunAjaran, error)
//	// AktifkanTahunAjaran menonaktifkan yang lama dan mengaktifkan id dalam satu tx. Audit tahun_ajaran.aktif.
//	AktifkanTahunAjaran(ctx, pelakuID, id uint64) (TahunAjaran, error)
//	// UbahTahunAjaran memperbaiki nama/semester; ujian yang merujuknya ikut memakai nama baru (G-137).
//	UbahTahunAjaran(ctx, pelakuID, id uint64, nama, semester string) (TahunAjaran, error)
//	// HapusTahunAjaran: ditolak ErrTahunAjaranAktif bila sedang aktif, dan ErrTahunAjaranDipakai bila ada ujian yang merujuknya.
//	HapusTahunAjaran(ctx, pelakuID, id uint64) error
//	// Daftar urut nama DESC, semester genap dulu; JumlahUjian terisi.
//	DaftarTahunAjaran(ctx) ([]TahunAjaran, error)
//	// Nil, nil bila belum ada yang aktif.
//	TahunAjaranAktif(ctx) (*TahunAjaran, error)
//	// PetakanRombel memindahkan siswa AKTIF tiap kelas asal ke kelas tujuan dalam satu tx.
//	// Semua pasangan dibaca dari keadaan awal (satu UPDATE CASE), jadi rantai 7A->8A, 8A->9A
//	// tidak saling menimpa. Pasangan asal==tujuan dibuang; asal ganda, kelas tak dikenal,
//	// atau daftar kosong -> ErrPetaRombelInput; siswa asal yang sedang_ujian/keluar_paksa ->
//	// ErrPetaRombelSedangUjian. Lulus (G-111, TujuanID 0, hanya kelas TingkatMaks, selain itu
//	// ErrSiswaLulusTingkat): siswa aktif kelas itu diluluskan (aktif=FALSE, lulus_pada=NOW(),
//	// sesi login dihapus) SEBELUM pindahan diterapkan, jadi 9A lulus + 8A->9A tidak tercampur.
//	// Mengembalikan jumlah pindah dan lulus. Audit siswa.peta_rombel (tanpa NIS/nama).
//	PetakanRombel(ctx, pelakuID uint64, peta []PetaRombel) (HasilPetaRombel, error)
