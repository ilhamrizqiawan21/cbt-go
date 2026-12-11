package bank

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func raw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func pg() []OpsiPG {
	return []OpsiPG{{ID: "A", Teks: "Satu"}, {ID: "B", Teks: "Dua"}, {ID: "C", Teks: "Tiga"}, {ID: "D", Teks: "Empat"}}
}
func jodoh() OpsiJodoh {
	return OpsiJodoh{Kiri: []ItemJodoh{{"k1", "Kiri satu"}, {"k2", "Kiri dua"}}, Kanan: []ItemJodoh{{"n1", "Kanan satu"}, {"n2", "Kanan dua"}}}
}
func cekErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error=%v, ingin %v", err, want)
	}
}
func TestValidasi_PG(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func([]OpsiPG) []OpsiPG
		k    string
		want error
	}{
		{name: "sah", k: `"B"`},
		{"tiga", func(p []OpsiPG) []OpsiPG { return p[:3] }, `"A"`, ErrOpsiTidakSah},
		{"lima sah", func(p []OpsiPG) []OpsiPG { return append(p, OpsiPG{ID: "E", Teks: "Lima"}) }, `"E"`, nil},
		{"enam", func(p []OpsiPG) []OpsiPG {
			return append(p, OpsiPG{ID: "E", Teks: "Lima"}, OpsiPG{ID: "F", Teks: "Enam"})
		}, `"A"`, ErrOpsiTidakSah},
		{"gambar tanpa teks", func(p []OpsiPG) []OpsiPG {
			p[0].Teks = ""
			p[0].Gambar = "0123456789abcdef0123456789abcdef.png"
			return p
		}, `"A"`, nil},
		{"gambar nama liar", func(p []OpsiPG) []OpsiPG { p[0].Gambar = "../etc/passwd"; return p }, `"A"`, ErrOpsiTidakSah},
		{"urutan", func(p []OpsiPG) []OpsiPG { p[0], p[1] = p[1], p[0]; return p }, `"A"`, ErrOpsiTidakSah},
		{"duplikat", func(p []OpsiPG) []OpsiPG { p[1].ID = "A"; return p }, `"A"`, ErrOpsiTidakSah},
		{"kosong", func(p []OpsiPG) []OpsiPG { p[0].Teks = ""; return p }, `"A"`, ErrOpsiTidakSah},
		{"spasi", func(p []OpsiPG) []OpsiPG { p[0].Teks = " \t\n"; return p }, `"A"`, ErrOpsiTidakSah},
		{"terlalu panjang", func(p []OpsiPG) []OpsiPG { p[0].Teks = strings.Repeat("ع", MaksTeksOpsiPG+1); return p }, `"A"`, ErrOpsiTidakSah},
		{"batas rune", func(p []OpsiPG) []OpsiPG { p[0].Teks = " " + strings.Repeat("ع", MaksTeksOpsiPG) + " "; return p }, `"D"`, nil},
		{name: "kunci E", k: `"E"`, want: ErrKunciTidakSah}, {name: "angka", k: `1`, want: ErrKunciTidakSah}, {name: "null", k: `null`, want: ErrKunciTidakSah},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := pg()
			if tc.edit != nil {
				p = tc.edit(p)
			}
			cekErr(t, Validasi(TipePG, raw(p), json.RawMessage(tc.k)), tc.want)
		})
	}
	for _, o := range []string{`null`, `{}`, `[`, strings.Replace(string(raw(pg())), `"teks":"Satu"`, `"teks":"Satu","asing":1`, 1)} {
		cekErr(t, Validasi(TipePG, json.RawMessage(o), raw("A")), ErrOpsiTidakSah)
	}
	for _, o := range []json.RawMessage{nil, {}, json.RawMessage(" ")} {
		cekErr(t, Validasi(TipePG, o, raw("A")), ErrOpsiTidakSah)
	}
}
func TestValidasi_Menjodohkan(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*OpsiJodoh)
		k    string
		want error
	}{
		{name: "sah", k: `{"k1":"n1","k2":"n2"}`},
		{"kiri kosong", func(o *OpsiJodoh) { o.Kiri = nil }, `{}`, ErrOpsiTidakSah},
		{"kanan kosong", func(o *OpsiJodoh) { o.Kanan = nil }, `{}`, ErrOpsiTidakSah},
		{"kanan 51", func(o *OpsiJodoh) {
			for range 49 {
				o.Kanan = append(o.Kanan, ItemJodoh{"x", "X"})
			}
		}, `{}`, ErrOpsiTidakSah},
		{"kiri 51", func(o *OpsiJodoh) {
			for range 49 {
				o.Kiri = append(o.Kiri, ItemJodoh{"x", "X"})
			}
		}, `{}`, ErrOpsiTidakSah},
		{"id ilegal", func(o *OpsiJodoh) { o.Kiri[0].ID = "K!" }, `{}`, ErrOpsiTidakSah},
		{"id panjang", func(o *OpsiJodoh) { o.Kiri[0].ID = "123456789" }, `{}`, ErrOpsiTidakSah},
		{"id kosong", func(o *OpsiJodoh) { o.Kiri[0].ID = "" }, `{}`, ErrOpsiTidakSah},
		{"duplikat lintas", func(o *OpsiJodoh) { o.Kanan[0].ID = "k1" }, `{}`, ErrOpsiTidakSah},
		{"duplikat sisi", func(o *OpsiJodoh) { o.Kiri[1].ID = "k1" }, `{}`, ErrOpsiTidakSah},
		{"teks kosong", func(o *OpsiJodoh) { o.Kanan[0].Teks = " \t" }, `{}`, ErrOpsiTidakSah},
		{"Arab lebih 500", func(o *OpsiJodoh) { o.Kiri[0].Teks = strings.Repeat("ع", 501) }, `{}`, ErrOpsiTidakSah},
		{"Arab batas", func(o *OpsiJodoh) { o.Kiri[0].Teks = " " + strings.Repeat("ع", 500) + " " }, `{"k1":"n1","k2":"n2"}`, nil},
		{name: "kunci kurang", k: `{"k1":"n1"}`, want: ErrKunciTidakSah},
		{name: "kunci asing", k: `{"k1":"n1","k2":"n2","x":"n1"}`, want: ErrKunciTidakSah},
		{name: "kanan asing", k: `{"k1":"n9","k2":"n2"}`, want: ErrKunciTidakSah},
		{name: "kanan sama", k: `{"k1":"n1","k2":"n1"}`},
		{name: "kunci berulang", k: `{"k1":"n1","k1":"n2","k2":"n1"}`, want: ErrKunciTidakSah},
		{name: "kunci null", k: `null`, want: ErrKunciTidakSah},
		{name: "nilai null", k: `{"k1":null,"k2":"n1"}`, want: ErrKunciTidakSah},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := jodoh()
			if tc.edit != nil {
				tc.edit(&o)
			}
			cekErr(t, Validasi(TipeMenjodohkan, raw(o), json.RawMessage(tc.k)), tc.want)
		})
	}
	for _, o := range []string{`null`, `[]`, `{"kiri":[],"kanan":[],"asing":1}`, strings.Replace(string(raw(jodoh())), `"id":"k1"`, `"id":"k1","asing":0`, 1)} {
		cekErr(t, Validasi(TipeMenjodohkan, json.RawMessage(o), raw(KunciJodoh{})), ErrOpsiTidakSah)
	}
}
func TestValidasi_EssayKertas(t *testing.T) {
	for _, v := range []json.RawMessage{nil, {}, json.RawMessage(" \n"), json.RawMessage(" null ")} {
		cekErr(t, Validasi(TipeEssayKertas, v, v), nil)
	}
	cekErr(t, Validasi(TipeEssayKertas, raw([]int{}), nil), ErrOpsiTidakSah)
	cekErr(t, Validasi(TipeEssayKertas, nil, raw("jawab")), ErrKunciTidakSah)
}
func TestValidasi_TipeTidakDikenal(t *testing.T) {
	cekErr(t, Validasi("asing", nil, nil), ErrTipeTidakDikenal)
}
func TestValidasi_JSONTrailing(t *testing.T) {
	cekErr(t, Validasi(TipePG, append(raw(pg()), []byte(`{}`)...), raw("A")), ErrOpsiTidakSah)
	cekErr(t, Validasi(TipePG, raw(pg()), json.RawMessage(`"A"{}`)), ErrKunciTidakSah)
	cekErr(t, Validasi(TipeMenjodohkan, raw(jodoh()), json.RawMessage(`{"a":1}{}`)), ErrKunciTidakSah)
	cekErr(t, Validasi(TipeEssayKertas, nil, json.RawMessage(`null{}`)), ErrKunciTidakSah)
}
func TestValidasiJawaban(t *testing.T) {
	for _, tc := range []struct {
		tipe Tipe
		isi  string
		want error
	}{
		{TipePG, `"A"`, nil}, {TipePG, `"D"`, nil}, {TipePG, `null`, nil}, {TipePG, ``, nil}, {TipePG, `{}`, ErrJawabanTidakSah}, {TipePG, `1`, ErrJawabanTidakSah}, {TipePG, `"E"`, ErrJawabanTidakSah}, {TipePG, `"A" {}`, ErrJawabanTidakSah},
		{TipeMenjodohkan, `null`, nil}, {TipeMenjodohkan, `{}`, nil}, {TipeMenjodohkan, `{"k1":"n1"}`, nil}, {TipeMenjodohkan, `{"k1":"n1","k2":"n1"}`, nil}, {TipeMenjodohkan, `{"x":"n1"}`, ErrJawabanTidakSah}, {TipeMenjodohkan, `{"k1":"x"}`, ErrJawabanTidakSah}, {TipeMenjodohkan, `[]`, ErrJawabanTidakSah}, {TipeMenjodohkan, `{"k1":null}`, ErrJawabanTidakSah}, {TipeMenjodohkan, `{"k1":"n1","k1":"n2"}`, ErrJawabanTidakSah},
		{TipeEssayKertas, `null`, nil}, {TipeEssayKertas, `{}`, ErrJawabanTidakSah}, {TipeEssayKertas, `"teks"`, ErrJawabanTidakSah}, {"asing", `null`, ErrJawabanTidakSah},
	} {
		t.Run(string(tc.tipe)+tc.isi, func(t *testing.T) {
			o := raw(pg())
			if tc.tipe == TipeMenjodohkan {
				o = raw(jodoh())
			}
			cekErr(t, ValidasiJawaban(tc.tipe, o, json.RawMessage(tc.isi)), tc.want)
		})
	}
}
func TestTanpaKunci(t *testing.T) {
	s := Soal{ID: 7, UjianID: 88, Urutan: 3, Tipe: TipeMenjodohkan, Pertanyaan: "Pertanyaan", ArahTeks: "rtl", Opsi: raw(jodoh()), Kunci: raw("RAHASIA_KUNCI"), BobotSeratus: 200}
	v := TanpaKunci(s)
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"kunci", "RAHASIA_KUNCI", "bobot", "ujian", "gambar"} {
		if strings.Contains(string(b), bad) {
			t.Fatalf("bocor field %s", bad)
		}
	}
	if v.ID != s.ID || v.Urutan != s.Urutan || v.Tipe != s.Tipe || v.Pertanyaan != s.Pertanyaan || v.ArahTeks != s.ArahTeks || string(v.Opsi) != string(s.Opsi) {
		t.Fatal("field aman salah")
	}
	v.Opsi[0] = ' '
	if s.Opsi[0] != '{' {
		t.Fatal("buffer opsi berbagi")
	}
	s.Gambar = "soal/gambar.png"
	if TanpaKunci(s).Gambar != s.Gambar {
		t.Fatal("gambar hilang")
	}
	if _, err := json.Marshal(TanpaKunci(Soal{Tipe: TipeEssayKertas})); err != nil {
		t.Fatal(err)
	}
}
func TestTanpaKunci_OpsiApaAdanya(t *testing.T) {
	s := Soal{Tipe: TipeEssayKertas, Opsi: json.RawMessage(" null ")}
	if string(TanpaKunci(s).Opsi) != string(s.Opsi) {
		t.Fatal("byte opsi berubah")
	}
}

func FuzzValidasi(f *testing.F) {
	f.Add(string(TipePG), string(raw(pg())), `"A"`)
	f.Add(string(TipeMenjodohkan), string(raw(jodoh())), `{"k1":"n1","k2":"n2"}`)
	f.Add(string(TipeEssayKertas), `null`, `null`)
	f.Fuzz(func(t *testing.T, tipe, opsi, kunci string) {
		_ = Validasi(Tipe(tipe), json.RawMessage(opsi), json.RawMessage(kunci))
		_ = ValidasiJawaban(Tipe(tipe), json.RawMessage(opsi), json.RawMessage(kunci))
	})
}

func TestValidasi_NamaPropertiHurufKecil(t *testing.T) {
	for _, tc := range []struct {
		name        string
		tipe        Tipe
		opsi, kunci json.RawMessage
		jawaban     bool
		want        error
	}{
		{name: "PG uppercase", tipe: TipePG, opsi: json.RawMessage(strings.Replace(string(raw(pg())), `{"id":"A","teks":"Satu"}`, `{"ID":"A","TEKS":"a"}`, 1)), kunci: raw("A"), want: ErrOpsiTidakSah},
		{name: "PG campuran duplikat", tipe: TipePG, opsi: json.RawMessage(strings.Replace(string(raw(pg())), `{"id":"A","teks":"Satu"}`, `{"Id":"Z","id":"A","teks":"a"}`, 1)), kunci: raw("A"), want: ErrOpsiTidakSah},
		{name: "menjodohkan KIRI", tipe: TipeMenjodohkan, opsi: json.RawMessage(strings.Replace(string(raw(jodoh())), `"kiri"`, `"KIRI"`, 1)), kunci: json.RawMessage(`{"k1":"n1","k2":"n2"}`), want: ErrOpsiTidakSah},
		{name: "jawaban K1", tipe: TipeMenjodohkan, opsi: raw(jodoh()), kunci: json.RawMessage(`{"K1":"n1"}`), jawaban: true, want: ErrJawabanTidakSah},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.jawaban {
				err = ValidasiJawaban(tc.tipe, tc.opsi, tc.kunci)
			} else {
				err = Validasi(tc.tipe, tc.opsi, tc.kunci)
			}
			cekErr(t, err, tc.want)
		})
	}
}

func TestValidasi_TipeBaru(t *testing.T) {
	for _, tc := range []struct {
		name          string
		tipe          Tipe
		opsi, kunci   string
		want          error
		wantOpsiGalat bool
	}{
		{"benar", TipeBenarSalah, `null`, `"benar"`, nil, false},
		{"salah", TipeBenarSalah, `null`, `"salah"`, nil, false},
		{"kunci liar", TipeBenarSalah, `null`, `"B"`, ErrKunciTidakSah, false},
		{"kunci kosong", TipeBenarSalah, `null`, `null`, ErrKunciTidakSah, false},
		{"opsi tidak null", TipeBenarSalah, `[]`, `"benar"`, ErrOpsiTidakSah, false},
		{"ketik sah", TipeEssayKetik, `null`, `null`, nil, false},
		{"ketik berkunci", TipeEssayKetik, `null`, `"x"`, ErrKunciTidakSah, false},
		{"ketik beropsi", TipeEssayKetik, `[]`, `null`, ErrOpsiTidakSah, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cekErr(t, Validasi(tc.tipe, json.RawMessage(tc.opsi), json.RawMessage(tc.kunci)), tc.want)
		})
	}
}

func TestValidasiJawaban_TipeBaru(t *testing.T) {
	lima := raw(append(pg(), OpsiPG{ID: "E", Teks: "Lima"}))
	for _, tc := range []struct {
		name string
		tipe Tipe
		opsi json.RawMessage
		isi  string
		want error
	}{
		{"pg E pada lima opsi", TipePG, lima, `"E"`, nil},
		{"pg E pada empat opsi", TipePG, raw(pg()), `"E"`, ErrJawabanTidakSah},
		{"pg F", TipePG, lima, `"F"`, ErrJawabanTidakSah},
		{"benar", TipeBenarSalah, nil, `"benar"`, nil},
		{"salah", TipeBenarSalah, nil, `"salah"`, nil},
		{"benar_salah liar", TipeBenarSalah, nil, `"A"`, ErrJawabanTidakSah},
		{"benar_salah null mengosongkan", TipeBenarSalah, nil, `null`, nil},
		{"ketik teks", TipeEssayKetik, nil, `"Jawaban saya"`, nil},
		{"ketik angka", TipeEssayKetik, nil, `12`, ErrJawabanTidakSah},
		{"ketik terlalu panjang", TipeEssayKetik, nil, `"` + strings.Repeat("a", MaksJawabanEssay+1) + `"`, ErrJawabanTidakSah},
		{"ketik batas", TipeEssayKetik, nil, `"` + strings.Repeat("ع", MaksJawabanEssay) + `"`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cekErr(t, ValidasiJawaban(tc.tipe, tc.opsi, json.RawMessage(tc.isi)), tc.want)
		})
	}
}
