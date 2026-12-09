package master

// KONTRAK MS-05 (G-079): cetak ulang kartu login per kelas.

import (
	"fmt"

	"cbt-go/internal/galat"
)

var (
	// ErrKelasTanpaSiswa: kelas ada tetapi tidak punya siswa aktif. 400.
	ErrKelasTanpaSiswa = fmt.Errorf("master: kelas tidak punya siswa aktif: %w", galat.ErrTidakValid)
	// ErrPINKelasSedangUjian: ada siswa aktif kelas itu yang sesinya sedang_ujian atau
	// keluar_paksa; PIN tidak boleh diganti sekarang. 409.
	ErrPINKelasSedangUjian = fmt.Errorf("master: ada siswa kelas ini yang sedang ujian: %w", galat.ErrKonflik)
)

// Kontrak method *Layanan (kartu.go):
//
//	// BangkitkanPINKelas membangkitkan PIN baru untuk SEMUA siswa aktif kelas, mengembalikan
//	// daftar (urut nama, lalu NIS) untuk dicetak. Hash dihitung paralel sebelum tx; satu
//	// db.DalamTx: kunci kelas dan siswa, tolak bila ada sesi_ujian sedang_ujian/keluar_paksa,
//	// UPDATE pin_hash, hapus sesi_login siswa itu, satu audit siswa.kartu_ulang
//	// (objek "kelas", detail {jumlah}; tanpa PIN/NIS). Pemanggil menjalankan
//	// PembatasMasuk.BukaSiswa per NIS sesudah commit.
//	func (l *Layanan) BangkitkanPINKelas(ctx context.Context, pelakuID, kelasID uint64) ([]SiswaTerimpor, error)
