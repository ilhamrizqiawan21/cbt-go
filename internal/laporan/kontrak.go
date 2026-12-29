// Package laporan membaca hasil ujian untuk rekap (LP-01), ekspor (LP-02), dan
// cetak (LP-03). Paket ini hanya membaca; aturan skor tetap di penilaian (G-089).
package laporan

import (
	"database/sql"

	"cbt-go/internal/akses"
)

// Status peserta di rekap. StatusBelumIkut berarti siswa tidak punya sesi;
// status lain sama dengan kolom sesi_ujian.status.
const (
	StatusBelumIkut   = "belum_ikut"
	StatusBelumMulai  = "belum_mulai"
	StatusSedangUjian = "sedang_ujian"
	StatusKeluarPaksa = "keluar_paksa"
	StatusSelesai     = "selesai"
)

// KelasOpsi adalah satu kelas peserta ujian (ujian_kelas), untuk filter.
type KelasOpsi struct {
	ID   uint64
	Nama string
}

// BarisRekap adalah satu siswa. Skor dalam satuan seratusan (12.50 -> 1250).
// SkorPGSeratus, SkorEssaySeratus, NilaiAkhir, StatusKoreksi, dan CaraSelesai
// hanya diisi bila Status selesai; selain itu nil/kosong.
type BarisRekap struct {
	SiswaID          uint64
	SesiID           *uint64 // nil bila belum ikut
	NIS              string
	NomorPeserta     string
	Nama             string
	Kelas            string
	Status           string
	SkorPGSeratus    *int
	SkorEssaySeratus *int
	NilaiAkhir       *int
	StatusKoreksi    string // belum | menunggu_essay | final
	CaraSelesai      string // siswa | waktu_habis | paksa_pengawas | autofinalize_kunci
	Pelanggaran      int    // semua baris pelanggaran sesi, termasuk sebelum buka kunci
}

// Rekap adalah rekap nilai satu ujian, opsional disaring satu kelas.
type Rekap struct {
	UjianID uint64
	Judul   string
	Mapel   string
	KelasID uint64 // 0 = semua kelas
	Kelas   []KelasOpsi
	Baris   []BarisRekap
}

// Layanan membaca rekap nilai.
//
// Kontrak Rekap(ctx, p, ujianID, kelasID) (Rekap, error), aturan (G-089):
//  1. akses.BolehKelolaUjian: admin semua, guru hanya ujian mapel yang diampu.
//  2. Ujian tidak ada -> galat.ErrTidakDitemukan. kelasID != 0 dan bukan kelas di
//     ujian_kelas ujian itu -> galat.ErrTidakDitemukan.
//  3. Peserta = siswa aktif di kelas ujian_kelas DIGABUNG siswa mana pun yang punya
//     sesi di ujian itu. Filter kelas memakai kelas siswa saat ini.
//  4. Baris dibaca dengan satu query (agregat pelanggaran di-LEFT JOIN); query lain
//     hanya ujian dan daftar kelas. Urut kelas, nama, NIS.
type Layanan struct {
	conn  *sql.DB
	akses *akses.Pemeriksa
}

// Baru membuat Layanan.
func Baru(conn *sql.DB, a *akses.Pemeriksa) *Layanan {
	return &Layanan{conn: conn, akses: a}
}
