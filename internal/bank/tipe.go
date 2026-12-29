// Package bank memegang soal dan aturan bentuk JSON opsi/kunci/jawaban per tipe.
//
// File ini adalah KONTRAK dari perancang (Claude, BS-01). Fungsi Validasi,
// ValidasiJawaban, dan TanpaKunci diimplementasikan di validasi.go sesuai
// docs/tiket/BS-01.md. Bentuk JSON dijelaskan di docs/SCHEMA.md bagian soal/jawaban.
package bank

import (
	"encoding/json"
	"errors"
)

// Tipe soal v1 (G-027). Nilai sama dengan ENUM soal.tipe.
type Tipe string

const (
	TipePG          Tipe = "pg"
	TipeMenjodohkan Tipe = "menjodohkan"
	TipeEssayKertas Tipe = "essay_kertas"
	// Tipe tambahan G-103/G-107: benar_salah (opsi null, kunci "benar"|"salah") dan essay_ketik
	// (opsi dan kunci null; siswa mengetik jawaban, guru menilai lewat papan nilai essay).
	TipeBenarSalah Tipe = "benar_salah"
	TipeEssayKetik Tipe = "essay_ketik"
)

// SemuaTipe adalah satu-satunya daftar tipe soal yang diterima bank, validator, saringan bank,
// dan layar ujian siswa (BS-18). Menambah tipe berarti menambah cabangnya di ujian.js; tes
// tampilan gagal bila belum.
var SemuaTipe = []Tipe{TipePG, TipeMenjodohkan, TipeEssayKertas, TipeBenarSalah, TipeEssayKetik}

// TipeSah melaporkan apakah t ada di SemuaTipe.
func TipeSah(t Tipe) bool {
	for _, x := range SemuaTipe {
		if x == t {
			return true
		}
	}
	return false
}

// EssayDinilaiGuru: tipe yang tidak punya kunci dan skornya diisi guru (nilai_essay).
func (t Tipe) EssayDinilaiGuru() bool { return t == TipeEssayKertas || t == TipeEssayKetik }

// Batas bentuk soal. Diubah hanya lewat tiket baru.
const (
	MaksPasangan      = 50   // jumlah item kiri, dan jumlah item kanan, pada menjodohkan
	MaksTeksJodoh     = 500  // rune per teks item menjodohkan
	MaksTeksOpsiPG    = 2000 // rune per teks opsi PG
	MaksPanjangIDItem = 8    // id item menjodohkan: ^[a-z0-9]{1,8}$
	MaksJawabanEssay  = 5000 // rune jawaban essay_ketik
)

// IDOpsiPG adalah id empat opsi PG baku (A-D). PG boleh juga berlima: id yang sah ada di IDOpsiPGMaks.
var IDOpsiPG = [4]string{"A", "B", "C", "D"}

// IDOpsiPGMaks: id opsi PG berurutan dari A; PG memakai empat atau lima yang pertama (G-103, opsi E).
var IDOpsiPGMaks = [5]string{"A", "B", "C", "D", "E"}

// Nilai kunci dan jawaban benar_salah.
const (
	KunciBenar = "benar"
	KunciSalah = "salah"
)

var (
	ErrTipeTidakDikenal = errors.New("bank: tipe soal tidak dikenal")
	ErrOpsiTidakSah     = errors.New("bank: opsi tidak sah")
	ErrKunciTidakSah    = errors.New("bank: kunci tidak sah")
	ErrJawabanTidakSah  = errors.New("bank: jawaban tidak sah")
)

// OpsiPG adalah satu elemen array opsi PG: {"id":"A","teks":"..."}.
type OpsiPG struct {
	ID     string `json:"id"`
	Teks   string `json:"teks"`
	Gambar string `json:"gambar,omitempty"` // nama berkas hasil internal/gambar; boleh tanpa teks bila ada gambar
}

// ItemJodoh adalah satu item kiri atau kanan menjodohkan.
type ItemJodoh struct {
	ID   string `json:"id"`
	Teks string `json:"teks"`
}

// OpsiJodoh adalah opsi menjodohkan: {"kiri":[...],"kanan":[...]}.
type OpsiJodoh struct {
	Kiri  []ItemJodoh `json:"kiri"`
	Kanan []ItemJodoh `json:"kanan"`
}

// KunciJodoh memetakan id kiri ke id kanan: {"k1":"n3"}.
type KunciJodoh map[string]string

// Soal adalah baris tabel soal. Kunci tidak pernah boleh keluar ke siswa.
type Soal struct {
	ID         uint64
	UjianID    uint64
	Urutan     int
	Tipe       Tipe
	Pertanyaan string
	ArahTeks   string // "ltr" | "rtl"
	Gambar     string // path relatif, "" bila tidak ada
	Opsi       json.RawMessage
	Kunci      json.RawMessage
	// BobotSeratus = soal.bobot x 100 (DECIMAL(5,2) -> bilangan bulat) agar
	// aritmetika skor (NL-01) eksak tanpa float.
	BobotSeratus int
}

// SoalSiswa adalah bentuk soal yang boleh dikirim ke klien siswa.
// Sengaja tidak punya field Kunci maupun Bobot.
type SoalSiswa struct {
	ID         uint64          `json:"id"`
	Urutan     int             `json:"urutan"`
	Tipe       Tipe            `json:"tipe"`
	Pertanyaan string          `json:"pertanyaan"`
	ArahTeks   string          `json:"arah_teks"`
	Gambar     string          `json:"gambar,omitempty"`
	Opsi       json.RawMessage `json:"opsi"` // null untuk essay_kertas
}
