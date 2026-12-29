package tampilan_test

import (
	"io/fs"
	"strings"
	"testing"

	"cbt-go/internal/bank"
	"cbt-go/web"
)

// TestLayarSiswa_SemuaTipeSoalDigambar menjaga agar setiap tipe soal yang diterima bank punya
// cabang gambar di layar ujian siswa (BS-18, GV-07 a). Tanpa cabang, siswa melihat soal tanpa
// isian dan penghitung "belum dijawab" tidak pernah habis.
func TestLayarSiswa_SemuaTipeSoalDigambar(t *testing.T) {
	isi, err := fs.ReadFile(web.Static(), "js/ujian.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(isi)
	mulai := strings.Index(js, "function renderSoal()")
	akhir := strings.Index(js, "function bangunGridNomor()")
	if mulai < 0 || akhir < mulai {
		t.Fatal("renderSoal tidak ditemukan di ujian.js")
	}
	render := js[mulai:akhir]
	if len(bank.SemuaTipe) == 0 {
		t.Fatal("bank.SemuaTipe kosong")
	}
	// Penanda isian tiap tipe: menyebut nama tipe saja tidak cukup, cabangnya harus menggambar isian.
	isian := map[bank.Tipe]string{
		bank.TipePG:          `radio.type = "radio"`,
		bank.TipeMenjodohkan: `createElement("select")`,
		bank.TipeEssayKertas: "lembar jawaban kertas",
		bank.TipeBenarSalah:  `{ id: "benar", teks: "Benar" }, { id: "salah", teks: "Salah" }`,
		bank.TipeEssayKetik:  `createElement("textarea")`,
	}
	for _, tp := range bank.SemuaTipe {
		if !strings.Contains(render, `tipe === "`+string(tp)+`"`) {
			t.Errorf("renderSoal di ujian.js tidak punya cabang untuk tipe %q", tp)
		}
		mau, ada := isian[tp]
		if !ada {
			t.Errorf("tipe %q belum punya penanda isian di tes ini", tp)
			continue
		}
		if !strings.Contains(render, mau) {
			t.Errorf("renderSoal tidak menggambar isian tipe %q (mencari %q)", tp, mau)
		}
	}
}
