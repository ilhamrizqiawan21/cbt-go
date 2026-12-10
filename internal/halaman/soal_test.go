package halaman_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
	"cbt-go/web"
)

type soalPalsu struct {
	daftar       []bank.Soal
	errDaftar    error
	errTulis     error
	masukan      bank.MasukanSoal
	pelaku       auth.Pelaku
	panggilan    []string
	urutan       []uint64
	idDipakai    uint64
	ujianDipakai uint64
}

func (s *soalPalsu) Daftar(_ context.Context, _ auth.Pelaku, _ uint64) ([]bank.Soal, error) {
	return s.daftar, s.errDaftar
}
func (s *soalPalsu) Buat(_ context.Context, p auth.Pelaku, uid uint64, m bank.MasukanSoal) (bank.Soal, error) {
	s.panggilan, s.pelaku, s.masukan, s.ujianDipakai = append(s.panggilan, "buat"), p, m, uid
	return bank.Soal{ID: 1}, s.errTulis
}
func (s *soalPalsu) Ubah(_ context.Context, p auth.Pelaku, id uint64, m bank.MasukanSoal) (bank.Soal, error) {
	s.panggilan, s.pelaku, s.masukan, s.idDipakai = append(s.panggilan, "ubah"), p, m, id
	return bank.Soal{ID: id}, s.errTulis
}
func (s *soalPalsu) Hapus(_ context.Context, _ auth.Pelaku, id uint64) error {
	s.panggilan, s.idDipakai = append(s.panggilan, "hapus"), id
	return s.errTulis
}
func (s *soalPalsu) AturUrutan(_ context.Context, _ auth.Pelaku, _ uint64, u []uint64) error {
	s.panggilan, s.urutan = append(s.panggilan, "urutan"), u
	return s.errTulis
}

func soalPG(id uint64, urut int, tanya string) bank.Soal {
	return bank.Soal{
		ID: id, UjianID: 3, Urutan: urut, Tipe: bank.TipePG, Pertanyaan: tanya, ArahTeks: "ltr",
		Opsi:         json.RawMessage(`[{"id":"A","teks":"satu"},{"id":"B","teks":"dua"},{"id":"C","teks":"tiga"},{"id":"D","teks":"empat"}]`),
		Kunci:        json.RawMessage(`"B"`),
		BobotSeratus: 250,
	}
}

func routerSoal(t *testing.T, s *soalPalsu) http.Handler {
	t.Helper()
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	ku := &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{
		3: {ID: 3, Judul: "UTS <b>Mat</b>", MapelID: 1, Mulai: wib(2026, 12, 10, 8, 0), Selesai: wib(2026, 12, 10, 10, 0)},
	}}
	return siapkanRouter(t, halaman.Deps{
		Renderer: r,
		Jam:      func() time.Time { return wib(2026, 12, 9, 8, 0) },
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: ku,
		Soal:        s,
		Mapel:       &mapelPalsu{daftar: []master.Mapel{{ID: 1, Nama: "Matematika"}}},
		Kelas:       &kelasPalsu{},
	})
}

func jalankan(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func formPG() string {
	return url.Values{
		"pertanyaan": {"  1 + 1 = ?  "}, "arah_teks": {"ltr"}, "bobot": {"2,5"},
		"opsi_A": {"1"}, "opsi_B": {"2"}, "opsi_C": {"3"}, "opsi_D": {"4"}, "kunci": {"B"},
	}.Encode()
}

func TestSoal_Akses(t *testing.T) {
	h := routerSoal(t, &soalPalsu{})
	for _, c := range []struct {
		metode, path, tok string
		want              int
	}{
		{"GET", "/admin/ujian/3/soal", "", 303},
		{"GET", "/admin/ujian/3/soal", "tok-siswa", 403},
		{"GET", "/admin/ujian/3/soal", "tok-guru", 403},
		{"GET", "/guru/ujian/3/soal", "tok-admin", 403},
		{"POST", "/guru/ujian/3/soal", "tok-siswa", 403},
		{"POST", "/admin/ujian/3/soal/1/hapus", "", 303},
		{"GET", "/admin/ujian/3/soal", "tok-admin", 200},
		{"GET", "/guru/ujian/3/soal", "tok-guru", 200},
	} {
		if got := jalankan(h, reqToken(c.metode, c.path, "", c.tok)).Code; got != c.want {
			t.Errorf("%s %s [%s] = %d, mau %d", c.metode, c.path, c.tok, got, c.want)
		}
	}
}

func TestSoal_DaftarDanEscape(t *testing.T) {
	s := &soalPalsu{daftar: []bank.Soal{
		soalPG(10, 1, "Apa <script>x</script>?"),
		{ID: 11, UjianID: 3, Urutan: 2, Tipe: bank.TipeMenjodohkan, Pertanyaan: "Jodohkan", BobotSeratus: 200},
	}}
	rr := jalankan(routerSoal(t, s), reqToken("GET", "/admin/ujian/3/soal", "", "tok-admin"))
	b := rr.Body.String()
	if strings.Contains(b, "<script>x") || !strings.Contains(b, "&lt;script&gt;") {
		t.Error("pertanyaan tidak di-escape")
	}
	if strings.Contains(b, "<b>Mat</b>") {
		t.Error("judul ujian tidak di-escape")
	}
	for _, w := range []string{"satu", "empat", "2,5", "Jodohkan", "/admin/ujian/3/soal?ubah=10"} {
		if !strings.Contains(b, w) {
			t.Errorf("tidak memuat %q", w)
		}
	}
	if strings.Contains(b, "/admin/ujian/3/soal?ubah=11") {
		t.Error("soal non-PG tidak boleh punya tautan ubah di BS-02b")
	}
}

func TestSoal_Kosong(t *testing.T) {
	rr := jalankan(routerSoal(t, &soalPalsu{}), reqToken("GET", "/admin/ujian/3/soal", "", "tok-admin"))
	if !strings.Contains(rr.Body.String(), "Belum ada soal") {
		t.Error("state kosong hilang")
	}
}

func TestSoal_GalatDaftar500_UjianTakAda404(t *testing.T) {
	h := routerSoal(t, &soalPalsu{errDaftar: errors.New("db mati")})
	if got := jalankan(h, reqToken("GET", "/admin/ujian/3/soal", "", "tok-admin")).Code; got != 500 {
		t.Errorf("galat daftar = %d", got)
	}
	h = routerSoal(t, &soalPalsu{})
	for _, p := range []string{"/admin/ujian/99/soal", "/admin/ujian/abc/soal"} {
		if got := jalankan(h, reqToken("GET", p, "", "tok-admin")).Code; got != 404 {
			t.Errorf("%s = %d", p, got)
		}
	}
}

func TestSoal_Buat(t *testing.T) {
	s := &soalPalsu{}
	rr := jalankan(routerSoal(t, s), reqToken("POST", "/guru/ujian/3/soal", formPG(), "tok-guru"))
	if rr.Code != 303 || !strings.Contains(rr.Header().Get("Location"), "/guru/ujian/3/soal?pesan=soal-dibuat") {
		t.Fatalf("kode %d loc %q", rr.Code, rr.Header().Get("Location"))
	}
	m := s.masukan
	if s.pelaku.ID != 88 || s.ujianDipakai != 3 || m.Tipe != bank.TipePG || m.Pertanyaan != "1 + 1 = ?" || m.BobotSeratus != 250 {
		t.Errorf("masukan salah: %+v pelaku %d", m, s.pelaku.ID)
	}
	if string(m.Kunci) != `"B"` || !strings.Contains(string(m.Opsi), `{"id":"B","teks":"2"}`) {
		t.Errorf("opsi/kunci: %s %s", m.Opsi, m.Kunci)
	}
	if err := bank.Validasi(m.Tipe, m.Opsi, m.Kunci); err != nil {
		t.Errorf("tidak lolos validator: %v", err)
	}
}

func TestSoal_BuatGalatForm(t *testing.T) {
	for nama, f := range map[string]url.Values{
		"pertanyaan kosong":   {"pertanyaan": {" "}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"2"}},
		"opsi kosong":         {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {""}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"2"}},
		"kunci kosong":        {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "bobot": {"2"}},
		"kunci asing":         {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"E"}, "bobot": {"2"}},
		"bobot nol":           {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"0"}},
		"bobot huruf":         {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"abc"}},
		"bobot 3 desimal":     {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"1,234"}},
		"bobot terlalu besar": {"pertanyaan": {"x"}, "opsi_A": {"a"}, "opsi_B": {"b"}, "opsi_C": {"c"}, "opsi_D": {"d"}, "kunci": {"A"}, "bobot": {"101"}},
	} {
		s := &soalPalsu{}
		rr := jalankan(routerSoal(t, s), reqToken("POST", "/admin/ujian/3/soal", f.Encode(), "tok-admin"))
		if rr.Code != 400 || len(s.panggilan) != 0 {
			t.Errorf("%s: kode %d, panggilan %v", nama, rr.Code, s.panggilan)
		}
		if !strings.Contains(rr.Body.String(), `data-buka-otomatis`) {
			t.Errorf("%s: dialog tidak terbuka", nama)
		}
	}
}

func TestSoal_BuatPertahankanIsian(t *testing.T) {
	f := url.Values{"pertanyaan": {"Teks penting"}, "opsi_A": {"aa"}, "opsi_B": {""}, "opsi_C": {"cc"}, "opsi_D": {"dd"}, "kunci": {"C"}, "bobot": {"2"}}
	rr := jalankan(routerSoal(t, &soalPalsu{}), reqToken("POST", "/admin/ujian/3/soal", f.Encode(), "tok-admin"))
	for _, w := range []string{"Teks penting", `value="aa"`, `value="dd"`} {
		if !strings.Contains(rr.Body.String(), w) {
			t.Errorf("isian %q hilang", w)
		}
	}
}

func TestSoal_GalatDomain(t *testing.T) {
	for nama, c := range map[string]struct {
		err  error
		want int
	}{
		"terkunci": {bank.ErrSoalTerkunci, 409},
		"input":    {bank.ErrInputSoal, 400},
	} {
		rr := jalankan(routerSoal(t, &soalPalsu{errTulis: c.err}), reqToken("POST", "/admin/ujian/3/soal", formPG(), "tok-admin"))
		if rr.Code != c.want {
			t.Errorf("%s: %d", nama, rr.Code)
		}
	}
	rr := jalankan(routerSoal(t, &soalPalsu{errTulis: bank.ErrSoalTerkunci}), reqToken("POST", "/admin/ujian/3/soal", formPG(), "tok-admin"))
	if !strings.Contains(rr.Body.String(), "sedang mengerjakan") {
		t.Error("pesan terkunci tidak tampil")
	}
	rr = jalankan(routerSoal(t, &soalPalsu{errTulis: bank.ErrSoalTidakAda}), reqToken("POST", "/admin/ujian/3/soal/5/hapus", "", "tok-admin"))
	if rr.Code != 404 {
		t.Errorf("hapus tak ada = %d", rr.Code)
	}
	rr = jalankan(routerSoal(t, &soalPalsu{errTulis: errors.New("x")}), reqToken("POST", "/admin/ujian/3/soal", formPG(), "tok-admin"))
	if rr.Code != 500 {
		t.Errorf("galat tak dikenal = %d", rr.Code)
	}
}

func TestSoal_UbahDanDialog(t *testing.T) {
	s := &soalPalsu{daftar: []bank.Soal{soalPG(10, 1, "Tanya")}}
	h := routerSoal(t, s)
	rr := jalankan(h, reqToken("GET", "/admin/ujian/3/soal?ubah=10", "", "tok-admin"))
	b := rr.Body.String()
	if rr.Code != 200 || !strings.Contains(b, "data-buka-otomatis") || !strings.Contains(b, `value="dua"`) || !strings.Contains(b, `action="/admin/ujian/3/soal/10"`) {
		t.Errorf("dialog ubah: %d", rr.Code)
	}
	if !strings.Contains(b, `value="B" checked`) {
		t.Error("kunci terpilih tidak dicentang")
	}
	if got := jalankan(h, reqToken("GET", "/admin/ujian/3/soal?ubah=999", "", "tok-admin")).Code; got != 404 {
		t.Errorf("ubah tak ada = %d", got)
	}
	rr = jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10", formPG(), "tok-admin"))
	if rr.Code != 303 || s.idDipakai != 10 || s.panggilan[len(s.panggilan)-1] != "ubah" {
		t.Errorf("ubah: %d %v", rr.Code, s.panggilan)
	}
}

func TestSoal_Hapus(t *testing.T) {
	s := &soalPalsu{daftar: []bank.Soal{soalPG(10, 1, "Tanya")}}
	h := routerSoal(t, s)
	rr := jalankan(h, reqToken("GET", "/admin/ujian/3/soal?hapus=10", "", "tok-admin"))
	if !strings.Contains(rr.Body.String(), "data-buka-otomatis") {
		t.Error("dialog hapus tidak terbuka")
	}
	rr = jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10/hapus", "", "tok-admin"))
	if rr.Code != 303 || s.idDipakai != 10 {
		t.Errorf("hapus: %d", rr.Code)
	}
	s.errTulis = bank.ErrSoalTerkunci
	if got := jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10/hapus", "", "tok-admin")).Code; got != 409 {
		t.Errorf("hapus terkunci = %d", got)
	}
}

func TestSoal_Urutan(t *testing.T) {
	s := &soalPalsu{daftar: []bank.Soal{soalPG(10, 1, "a"), soalPG(11, 2, "b"), soalPG(12, 3, "c")}}
	h := routerSoal(t, s)
	rr := jalankan(h, reqToken("POST", "/admin/ujian/3/soal/12/urutan", "arah=naik", "tok-admin"))
	if rr.Code != 303 || len(s.urutan) != 3 || s.urutan[0] != 10 || s.urutan[1] != 12 || s.urutan[2] != 11 {
		t.Fatalf("naik: %d %v", rr.Code, s.urutan)
	}
	jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10/urutan", "arah=turun", "tok-admin"))
	if s.urutan[0] != 11 || s.urutan[1] != 10 {
		t.Errorf("turun: %v", s.urutan)
	}
	s.panggilan = nil
	jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10/urutan", "arah=naik", "tok-admin"))
	if len(s.panggilan) != 0 {
		t.Error("naik dari paling atas harus no-op")
	}
	if got := jalankan(h, reqToken("POST", "/admin/ujian/3/soal/10/urutan", "arah=miring", "tok-admin")).Code; got != 400 {
		t.Errorf("arah asing = %d", got)
	}
	if got := jalankan(h, reqToken("POST", "/admin/ujian/3/soal/999/urutan", "arah=naik", "tok-admin")).Code; got != 404 {
		t.Errorf("soal tak ada = %d", got)
	}
	s.errTulis = bank.ErrSoalTerkunci
	if got := jalankan(h, reqToken("POST", "/admin/ujian/3/soal/12/urutan", "arah=naik", "tok-admin")).Code; got != 409 {
		t.Errorf("terkunci = %d", got)
	}
}
