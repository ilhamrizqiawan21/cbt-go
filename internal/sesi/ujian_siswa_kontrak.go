package sesi

// File ini KONTRAK AU-12b (Claude, G-063): bacaan ujian untuk beranda dan halaman
// konfirmasi siswa. Implementasi di ujian_siswa.go oleh eksekutor, test-first.
// Jangan ubah file ini.

import "time"

// Jendela ujian relatif terhadap NOW() database.
type Jendela string

const (
	JendelaBelumDibuka Jendela = "belum_dibuka"
	JendelaTerbuka     Jendela = "terbuka"
	JendelaDitutup     Jendela = "ditutup"
)

// MaksUjianSiswa: batas baris DaftarUjianSiswa.
const MaksUjianSiswa = 50

// UjianSiswa adalah satu ujian di beranda/konfirmasi siswa. Tanpa token ujian,
// kunci, atau data siswa lain.
type UjianSiswa struct {
	UjianID          uint64
	Judul            string
	Mapel            string // mapel.nama
	JumlahSoal       int
	DurasiMenit      int
	Mulai            time.Time // jendela efektif: COALESCE(sesi.susulan_mulai, ujian.mulai)
	Selesai          time.Time // COALESCE(sesi.susulan_selesai, ujian.selesai)
	Jendela          Jendela   // dari NOW() DB terhadap Mulai/Selesai efektif, [Mulai, Selesai)
	PerluToken       bool      // ujian.token_ujian IS NOT NULL
	BatasPelanggaran int
	SesiID           uint64 // 0 bila belum ada baris sesi_ujian
	StatusSesi       Status // "" bila belum ada
}

// Kontrak (method *LayananDB, diimplementasikan eksekutor di ujian_siswa.go):
//
//	// DaftarUjianSiswa: ujian yang ditugaskan ke kelas siswa (ujian_kelas JOIN
//	// siswa.kelas_id) dengan Selesai efektif >= CURDATE() (belum lewat hari
//	// sebelumnya), ATAU yang punya sesi sedang_ujian/keluar_paksa. Urutan: Jendela
//	// terbuka dulu, lalu belum_dibuka, lalu ditutup; di dalamnya Mulai naik, lalu id.
//	// Maks MaksUjianSiswa baris. Siswa tidak ada / nonaktif -> []UjianSiswa{} tanpa galat
//	// (middleware sudah menolak login nonaktif). SATU query (JumlahSoal lewat subquery
//	// atau LEFT JOIN agregat), tanpa N+1; jumlah statement tetap untuk 1 vs 30 ujian.
//	func (l *LayananDB) DaftarUjianSiswa(ctx context.Context, siswaID uint64) ([]UjianSiswa, error)
//
//	// AmbilUjianSiswa: satu baris dengan aturan yang sama untuk ujianID tertentu, TANPA
//	// filter tanggal. Ujian tidak ditugaskan ke kelas siswa atau tidak ada ->
//	// ErrBukanPeserta (404). Satu query.
//	func (l *LayananDB) AmbilUjianSiswa(ctx context.Context, siswaID, ujianID uint64) (UjianSiswa, error)
//
//	// AmbilSesiSiswa (UI-03, G-066): baris yang sama dengan AmbilUjianSiswa, dicari
//	// lewat sesi_ujian.id milik siswa itu, untuk kepala halaman /siswa/sesi/{id}.
//	// sesiID 0, sesi tidak ada, atau milik siswa lain -> ErrBukanPeserta (404). TANPA
//	// cek device token: halaman kerangka tidak memuat soal/jawaban; Muat (API) yang
//	// memeriksa perangkat. Satu query.
//	func (l *LayananDB) AmbilSesiSiswa(ctx context.Context, siswaID, sesiID uint64) (UjianSiswa, error)
//
// Ketiganya baca-saja, tanpa transaksi dan tanpa kunci; keputusan bisnis (boleh mulai,
// token) tetap di Mulai. Waktu dari NOW()/CURDATE() DB (+07:00), bukan time.Now().
