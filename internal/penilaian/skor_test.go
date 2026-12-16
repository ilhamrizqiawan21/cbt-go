package penilaian

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"cbt-go/internal/bank"
)

func cekSkor(t *testing.T, tipe bank.Tipe, kunci, jawaban string, want int, rusak bool) {
	t.Helper()
	b := Butir{SoalID: 71, Tipe: tipe, Kunci: json.RawMessage(kunci), Jawaban: json.RawMessage(jawaban), BobotSeratus: 250}
	before := string(b.Kunci) + "|" + string(b.Jawaban)
	got, err := Hitung([]Butir{b})
	if rusak {
		if !errors.Is(err, ErrKunciRusak) || !strings.Contains(err.Error(), "soal 71:") {
			t.Fatalf("kunci rusak: %v", err)
		}
		return
	}
	if err != nil || got != (Hasil{SkorOtomatisSeratus: want, MaksSeratus: 250}) {
		t.Fatalf("got %+v err %v want skor %d", got, err, want)
	}
	if string(b.Kunci)+"|"+string(b.Jawaban) != before {
		t.Fatal("input dimutasi")
	}
}
func TestHitung_PG(t *testing.T) {
	for _, tc := range []struct {
		nama, kunci, jawaban string
		skor                 int
		rusak                bool
	}{
		{"benar", `"A"`, `"A"`, 250, false}, {"salah", `"A"`, `"B"`, 0, false}, {"nil", `"A"`, "", 0, false}, {"null", `"A"`, `null`, 0, false}, {"huruf kecil", `"A"`, `"a"`, 0, false}, {"angka", `"A"`, `5`, 0, false}, {"objek", `"A"`, `{}`, 0, false}, {"jawaban rusak", `"A"`, `"`, 0, false}, {"jawaban berlebih", `"A"`, `"A" "A"`, 0, false}, {"kunci angka", `5`, `"A"`, 0, true}, {"kunci rusak", `"`, `"A"`, 0, true}, {"kunci null", `null`, `null`, 0, true}, {"kunci nil", "", `"A"`, 0, true},
	} {
		t.Run(tc.nama, func(t *testing.T) { cekSkor(t, bank.TipePG, tc.kunci, tc.jawaban, tc.skor, tc.rusak) })
	}
}
func TestHitung_Menjodohkan(t *testing.T) {
	k := `{"k1":"n1","k2":"n2"}`
	for _, tc := range []struct {
		nama, kunci, jawaban string
		skor                 int
		rusak                bool
	}{
		{"benar", k, `{"k2":"n2","k1":"n1"}`, 250, false}, {"satu salah", k, `{"k1":"n1","k2":"n1"}`, 0, false}, {"sebagian", k, `{"k1":"n1"}`, 0, false}, {"kosong", k, `{}`, 0, false}, {"tambahan", k, `{"k1":"n1","k2":"n2","k3":"n3"}`, 0, false}, {"kanan sama", `{"k1":"n1","k2":"n1"}`, `{"k1":"n1","k2":"n1"}`, 250, false}, {"nil", k, "", 0, false}, {"null", k, `null`, 0, false}, {"array", k, `[]`, 0, false}, {"nilai angka", k, `{"k1":1,"k2":"n2"}`, 0, false}, {"nilai null", k, `{"k1":null,"k2":"n2"}`, 0, false}, {"rusak", k, `{`, 0, false}, {"kunci rusak", `{`, "", 0, true}, {"kunci angka", `5`, "", 0, true}, {"kunci nilai angka", `{"k1":5}`, "", 0, true}, {"kunci nilai null", `{"k1":null}`, "", 0, true}, {"kunci null", `null`, "", 0, true},
	} {
		t.Run(tc.nama, func(t *testing.T) { cekSkor(t, bank.TipeMenjodohkan, tc.kunci, tc.jawaban, tc.skor, tc.rusak) })
	}
}
func TestHitung_Essay(t *testing.T) {
	for _, tc := range []struct {
		nama  string
		kunci json.RawMessage
	}{
		{"nil", nil},
		{"kosong", json.RawMessage("")},
		{"spasi", json.RawMessage(" \n\t ")},
		{"null", json.RawMessage("null")},
		{"null dengan spasi", json.RawMessage(" \nnull\t")},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			got, err := Hitung([]Butir{{SoalID: 1, Tipe: bank.TipeEssayKertas, Kunci: tc.kunci, Jawaban: json.RawMessage(`"tulisan"`), BobotSeratus: 400}})
			if err != nil || got != (Hasil{MaksSeratus: 400, AdaEssay: true}) {
				t.Fatalf("got %+v err %v", got, err)
			}
		})
	}
	for _, k := range []string{`{}`, `"null"`, `0`} {
		t.Run(k, func(t *testing.T) { cekSkor(t, bank.TipeEssayKertas, k, "", 0, true) })
	}
}
func TestHitung_Campuran(t *testing.T) {
	var butir []Butir
	for i := range 20 {
		jawaban := `"A"`
		if i >= 15 {
			jawaban = `"B"`
		}
		butir = append(butir, Butir{SoalID: uint64(i + 1), Tipe: bank.TipePG, Kunci: json.RawMessage(`"A"`), Jawaban: json.RawMessage(jawaban), BobotSeratus: 200})
	}
	for i := range 5 {
		butir = append(butir, Butir{SoalID: uint64(i + 21), Tipe: bank.TipeEssayKertas, Kunci: json.RawMessage(`null`), BobotSeratus: 400})
	}
	got, err := Hitung(butir)
	if err != nil || got != (Hasil{SkorOtomatisSeratus: 3000, MaksSeratus: 6000, AdaEssay: true}) {
		t.Fatalf("got %+v err %v", got, err)
	}
	for _, in := range [][]Butir{nil, {}} {
		got, err := Hitung(in)
		if err != nil || got != (Hasil{}) {
			t.Fatalf("kosong: %+v %v", got, err)
		}
	}
}
func TestHitung_InputRusak(t *testing.T) {
	for _, b := range []Butir{{SoalID: 9, Tipe: "asing"}, {SoalID: 9, Tipe: bank.TipePG, Kunci: json.RawMessage(`"A"`), BobotSeratus: -1}} {
		_, err := Hitung([]Butir{b})
		if !errors.Is(err, ErrKunciRusak) || !strings.Contains(err.Error(), "soal 9:") {
			t.Fatal(err)
		}
	}
	max := int(^uint(0) >> 1)
	_, err := Hitung([]Butir{{SoalID: 1, Tipe: bank.TipePG, Kunci: json.RawMessage(`"A"`), BobotSeratus: max}, {SoalID: 2, Tipe: bank.TipePG, Kunci: json.RawMessage(`"B"`), BobotSeratus: 1}})
	if !errors.Is(err, ErrKunciRusak) {
		t.Fatalf("overflow bobot: %v", err)
	}
}
func TestNilaiAkhir(t *testing.T) {
	max := int(^uint(0) >> 1)
	for _, tc := range []struct{ total, maks, want int }{{0, 0, 0}, {1, 3, 33}, {2, 3, 67}, {1, 8, 13}, {1, 200, 1}, {3, 800, 0}, {10, 10, 100}, {11, 10, 100}, {-1, 10, 0}, {1, -1, 0}, {0, 10, 0}, {max - 1, max, 100}, {max / 2, max, 50}, {1, max, 0}} {
		if got := NilaiAkhir(tc.total, tc.maks); got != tc.want {
			t.Errorf("NilaiAkhir(%d,%d)=%d want %d", tc.total, tc.maks, got, tc.want)
		}
	}
}
func FuzzHitung(f *testing.F) {
	f.Add(uint8(0), []byte(`"A"`), []byte(`"A"`), 200)
	f.Add(uint8(1), []byte(`{"k1":"n1"}`), []byte(`{"k1":"n1"}`), 400)
	f.Add(uint8(2), []byte(`null`), []byte(nil), 400)
	f.Fuzz(func(t *testing.T, jenis uint8, kunci, jawaban []byte, bobot int) {
		tipe := []bank.Tipe{bank.TipePG, bank.TipeMenjodohkan, bank.TipeEssayKertas, "asing"}[jenis%4]
		b := []Butir{{SoalID: 1, Tipe: tipe, Kunci: kunci, Jawaban: jawaban, BobotSeratus: bobot}}
		a, err := Hitung(b)
		again, err2 := Hitung(b)
		if !reflect.DeepEqual(a, again) || (err == nil) != (err2 == nil) {
			t.Fatal("hasil tidak deterministik")
		}
		if err != nil {
			if !errors.Is(err, ErrKunciRusak) {
				t.Fatal(err)
			}
			return
		}
		if a.MaksSeratus != bobot || a.SkorOtomatisSeratus < 0 || a.SkorOtomatisSeratus > a.MaksSeratus {
			t.Fatalf("hasil tidak valid: %+v", a)
		}
		if n := NilaiAkhir(a.SkorOtomatisSeratus, a.MaksSeratus); n < 0 || n > 100 {
			t.Fatal(n)
		}
	})
}

func TestHitung_BenarSalah(t *testing.T) {
	for _, tc := range []struct {
		nama, kunci, jawaban string
		skor                 int
		rusak                bool
	}{
		{"benar", `"benar"`, `"benar"`, 250, false}, {"salah", `"salah"`, `"salah"`, 250, false}, {"beda", `"benar"`, `"salah"`, 0, false},
		{"kosong", `"benar"`, ``, 0, false}, {"null", `"benar"`, `null`, 0, false}, {"huruf besar", `"benar"`, `"Benar"`, 0, false},
		{"kunci liar", `"A"`, `"A"`, 0, true}, {"kunci null", `null`, `null`, 0, true}, {"kunci nil", ``, `"benar"`, 0, true},
	} {
		t.Run(tc.nama, func(t *testing.T) { cekSkor(t, bank.TipeBenarSalah, tc.kunci, tc.jawaban, tc.skor, tc.rusak) })
	}
}

func TestHitung_EssayKetikMenungguGuru(t *testing.T) {
	b := Butir{SoalID: 9, Tipe: bank.TipeEssayKetik, BobotSeratus: 400, Jawaban: json.RawMessage(`"Jawaban panjang"`)}
	got, err := Hitung([]Butir{b})
	if err != nil || got != (Hasil{MaksSeratus: 400, AdaEssay: true}) {
		t.Fatalf("got %+v err %v", got, err)
	}
	b.Kunci = json.RawMessage(`"x"`)
	if _, err := Hitung([]Butir{b}); !errors.Is(err, ErrKunciRusak) {
		t.Fatalf("kunci tidak null harus rusak: %v", err)
	}
}
