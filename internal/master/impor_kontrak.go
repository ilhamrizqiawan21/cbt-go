package master

// File ini KONTRAK MS-03a dari perancang (Claude, G-049). Implementasi di impor.go
// dan impor_baca.go oleh eksekutor, test-first. Jangan ubah file ini.

import (
	"fmt"

	"cbt-go/internal/galat"
)

// Batas impor siswa (TODO MS-03).
const (
	MaksBarisImpor  = 2000    // baris data, tanpa header dan tanpa baris kosong
	MaksUkuranImpor = 5 << 20 // byte file mentah
	// Batas unzip XLSX (melawan zip bomb). Diteruskan ke excelize.Options
	// UnzipSizeLimit dan UnzipXMLSizeLimit; bawaan excelize ±16 GB, terlalu longgar.
	MaksUnzipImpor = 32 << 20
)

var (
	// ErrFileImpor: file tidak bisa dibaca sebagai tabel impor (rusak, format tidak
	// dikenal, header salah, terlalu besar, lebih dari MaksBarisImpor). 400.
	ErrFileImpor = fmt.Errorf("master: file impor tidak sah: %w", galat.ErrTidakValid)
	// ErrImporBerGalat: SimpanImpor menolak karena ada galat per baris; tidak ada
	// yang disimpan. Galat per baris ada di HasilImpor yang dikembalikan. 400.
	ErrImporBerGalat = fmt.Errorf("master: impor memiliki galat per baris: %w", galat.ErrTidakValid)
)

// FormatImpor adalah jenis file impor.
type FormatImpor string

const (
	FormatCSV  FormatImpor = "csv"
	FormatXLSX FormatImpor = "xlsx"
)

// KolomImpor adalah header wajib baris pertama, urutan bebas, tidak peka huruf
// besar/kecil, spasi di tepi diabaikan. Kolom lain yang tidak dikenal -> ErrFileImpor,
// kecuali "pin" dari template lama: diterima tetapi nilainya diabaikan (login siswa
// memakai PIN mapel, bukan PIN per siswa).
var KolomImpor = []string{"nomor_peserta", "nama", "kelas"}

// BarisImpor adalah satu baris data file, belum divalidasi.
// Baris = nomor baris di file (header = 1), untuk laporan galat.
type BarisImpor struct {
	Baris        int
	NIS          string
	Nama         string
	Kelas        string // nama kelas (kelas.nama), dicocokkan tidak peka huruf
	JenisKelamin string // opsional: "", "L", "P"
}

// GalatBaris adalah satu masalah pada satu baris. Pesan berbahasa Indonesia,
// siap tampil, TIDAK PERNAH memuat PIN.
type GalatBaris struct {
	Baris int
	Kolom string // "nis" | "nama" | "kelas" | "jenis_kelamin"
	Pesan string
}

// HasilImpor adalah keluaran pratinjau. Valid berisi baris yang lolos (sudah
// dinormalisasi, KelasID terisi). Impor hanya boleh disimpan bila Galat kosong.
type HasilImpor struct {
	Valid []SiswaImpor
	Galat []GalatBaris
}

// SiswaImpor adalah baris yang lolos validasi.
type SiswaImpor struct {
	Baris        int
	NIS          string
	Nama         string
	JenisKelamin string
	KelasID      uint64
	NamaKelas    string
}

// SiswaTerimpor dikembalikan SimpanImpor untuk ditampilkan di hasil impor.
type SiswaTerimpor struct {
	ID        uint64
	NIS       string
	Nama      string
	NamaKelas string
}

// Kontrak fungsi (diimplementasikan eksekutor):
//
//	// impor_baca.go — fungsi murni tanpa DB.
//	func BacaImpor(r io.Reader, f FormatImpor) ([]BarisImpor, error)
//	func TulisTemplateImpor(w io.Writer, f FormatImpor) error
//
//	// impor.go
//	func (l *Layanan) PratinjauImpor(ctx context.Context, baris []BarisImpor) (HasilImpor, error)
//	func (l *Layanan) SimpanImpor(ctx context.Context, pelakuID uint64, baris []BarisImpor, f FormatImpor) ([]SiswaTerimpor, HasilImpor, error)
