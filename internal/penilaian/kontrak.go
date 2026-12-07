// Package penilaian memegang aturan skor PRD §5 (G-018).
//
// File ini adalah KONTRAK dari perancang (Claude, NL-01). Fungsi Hitung dan
// NilaiAkhir diimplementasikan di skor.go sesuai docs/tiket/NL-01.md. Paket ini
// murni: tanpa database, tanpa jam, tanpa goroutine.
package penilaian

import (
	"encoding/json"
	"errors"
	"fmt"

	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
)

// ErrKunciRusak: kunci soal tidak bisa dibaca. Ini data guru yang rusak, jadi
// penilaian gagal keras alih-alih memberi nol diam-diam.
var ErrKunciRusak = errors.New("penilaian: kunci soal rusak")

// ErrSesiBelumSelesai: HitungSesi dipanggil untuk sesi yang statusnya bukan
// selesai. Pemanggil wajib mengubah status lebih dulu di transaksi yang sama (NL-02).
var ErrSesiBelumSelesai = fmt.Errorf("penilaian: sesi belum selesai: %w", galat.ErrKonflik)

// Butir adalah satu soal ujian beserta jawaban siswa pada sesi itu.
// Semua poin dalam satuan seratusan (bobot 2.00 -> 200) agar aritmetika eksak.
type Butir struct {
	SoalID       uint64
	Tipe         bank.Tipe
	Kunci        json.RawMessage // pg: "A"; menjodohkan: {"k1":"n1"}; essay_kertas: nil, kosong/spasi, atau null (setara, seperti bank; kolom soal.kunci boleh SQL NULL)
	BobotSeratus int
	Jawaban      json.RawMessage // nil atau null bila tidak dijawab
}

// Hasil adalah keluaran Hitung untuk satu sesi.
type Hasil struct {
	SkorOtomatisSeratus int  // total poin PG + menjodohkan
	MaksSeratus         int  // total bobot SEMUA soal, termasuk essay_kertas
	AdaEssay            bool // ada soal essay_kertas: status_koreksi menunggu_essay sampai dinilai
}
