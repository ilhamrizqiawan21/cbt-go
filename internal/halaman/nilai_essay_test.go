package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/halaman"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/ujian"
)

type essayPalsu struct {
	papan      penilaian.PapanEssay
	errPapan   error
	errSimpan  error
	masukan    []penilaian.MasukanSkor
	hasilImpor penilaian.HasilImporEssay
	errImpor   error
	barisImpor []penilaian.BarisImporEssay
	pelaku     auth.Pelaku
	ujianID    uint64
	simpan     int
}

func (e *essayPalsu) Papan(_ context.Context, p auth.Pelaku, id uint64) (penilaian.PapanEssay, error) {
	e.pelaku, e.ujianID = p, id
	return e.papan, e.errPapan
}

func (e *essayPalsu) Simpan(_ context.Context, p auth.Pelaku, id uint64, m []penilaian.MasukanSkor) error {
	e.pelaku, e.ujianID, e.masukan = p, id, m
	e.simpan++
	return e.errSimpan
}

func papanContoh() penilaian.PapanEssay {
	dua := 250
	return penilaian.PapanEssay{
		UjianID: 7, Judul: "Ujian <b>",
		Soal: []penilaian.SoalEssay{
			{ID: 11, Urutan: 3, Pertanyaan: "Jelaskan <script>x</script>", BobotSeratus: 400},
			{ID: 12, Urutan: 4, Pertanyaan: "Uraikan", BobotSeratus: 300},
		},
		Baris: []penilaian.BarisEssay{
			{SesiID: 21, NIS: "1001", NomorPeserta: "1001", Nama: "Ani <i>", Kelas: "8A", StatusKoreksi: "menunggu_essay", Skor: map[uint64]*int{11: &dua}},
			{SesiID: 22, NIS: "1002", Nama: "Budi", Kelas: "8A", StatusKoreksi: "final", Skor: map[uint64]*int{}},
		},
	}
}

func routerEssay(t *testing.T, ep *essayPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{7: {ID: 7, Judul: "Ujian <b>"}}},
		Essay:       ep,
	})
}

func jalankanEssay(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestNilaiEssay_AksesPeran(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	h := routerEssay(t, ep)
	if rec := jalankanEssay(h, reqToken("GET", "/admin/ujian/7/nilai-essay", "", "")); rec.Code != http.StatusSeeOther {
		t.Fatalf("anonim: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/ujian/7/nilai-essay", "", "tok-siswa")); rec.Code != http.StatusForbidden {
		t.Fatalf("siswa: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/ujian/7/nilai-essay", "", "tok-guru")); rec.Code != http.StatusForbidden {
		t.Fatalf("guru di rute admin: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/guru/ujian/7/nilai-essay", "", "tok-guru")); rec.Code != http.StatusOK {
		t.Fatalf("guru: %d", rec.Code)
	}
}

func TestNilaiEssay_GETMenampilkanPapanTerEscape(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	rec := jalankanEssay(routerEssay(t, ep), reqToken("GET", "/admin/ujian/7/nilai-essay", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	for _, mau := range []string{`name="skor_21_11"`, `name="skor_21_12"`, `name="skor_22_11"`, `value="2,50"`, "Ani &lt;i&gt;", "Maks 4,00", "Maks 3,00", "Menunggu essay", "Final", `data-form-essay`, `data-hanya-belum`, `data-isi-maks="4.00"`, `js/nilai-essay.js`, `bar-simpan-essay`, `st-menunggu`, `st-selesai`} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if strings.Contains(b, "<script>x</script>") || strings.Contains(b, "<i>") {
		t.Error("teks tidak ter-escape")
	}
}

func TestNilaiEssay_GETKosongTanpaEssayAtauSiswa(t *testing.T) {
	ep := &essayPalsu{papan: penilaian.PapanEssay{UjianID: 7, Judul: "U"}}
	rec := jalankanEssay(routerEssay(t, ep), reqToken("GET", "/admin/ujian/7/nilai-essay", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada soal essay kertas") {
		t.Fatalf("keadaan kosong: %d", rec.Code)
	}
}

func TestNilaiEssay_GETGalatDomain(t *testing.T) {
	ep := &essayPalsu{errPapan: akses.ErrTidakBerwenang}
	if rec := jalankanEssay(routerEssay(t, ep), reqToken("GET", "/guru/ujian/7/nilai-essay", "", "tok-guru")); rec.Code != http.StatusForbidden {
		t.Fatalf("guru lain harus 403, dapat %d", rec.Code)
	}
}

func formNilaiEssay(v url.Values) string { return v.Encode() }

func TestNilaiEssay_POSTHanyaMengirimSelYangBerubah(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	body := formNilaiEssay(url.Values{
		"awal_21_11": {"2.50"}, "skor_21_11": {"2.50"}, // tidak berubah
		"awal_21_12": {""}, "skor_21_12": {"3,00"}, // baru, koma desimal
		"awal_22_11": {""}, "skor_22_11": {""}, // tetap kosong
		"awal_22_12": {"1.00"}, "skor_22_12": {""}, // dikosongkan
	})
	rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/admin/ujian/7/nilai-essay", body, "tok-admin"))
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "/admin/ujian/7/nilai-essay?pesan=") {
		t.Fatalf("harap redirect, dapat %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if ep.simpan != 1 || len(ep.masukan) != 2 {
		t.Fatalf("harap 1 simpan berisi 2 sel, dapat %d simpan, %+v", ep.simpan, ep.masukan)
	}
	var baru, kosong bool
	for _, m := range ep.masukan {
		switch {
		case m.SesiID == 21 && m.SoalID == 12 && m.SkorSeratus != nil && *m.SkorSeratus == 300:
			baru = true
		case m.SesiID == 22 && m.SoalID == 12 && m.SkorSeratus == nil:
			kosong = true
		}
	}
	if !baru || !kosong {
		t.Fatalf("masukan salah: %+v", ep.masukan)
	}
}

func TestNilaiEssay_POSTSkorTidakSahTampilkanGalatTanpaMenyimpan(t *testing.T) {
	for nama, nilai := range map[string]string{"huruf": "abc", "negatif": "-1", "tiga desimal": "1.234", "terlalu besar": "100.01"} {
		ep := &essayPalsu{papan: papanContoh()}
		body := formNilaiEssay(url.Values{"awal_22_11": {""}, "skor_22_11": {nilai}, "awal_22_12": {""}, "skor_22_12": {"1"}})
		rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/admin/ujian/7/nilai-essay", body, "tok-admin"))
		if rec.Code != http.StatusBadRequest || ep.simpan != 0 {
			t.Fatalf("%s: kode %d simpan %d", nama, rec.Code, ep.simpan)
		}
		b := rec.Body.String()
		if !strings.Contains(b, "Skor harus angka 0 sampai") || !strings.Contains(b, `value="`+nilai+`"`) {
			t.Errorf("%s: galat inline atau isian tidak dipertahankan", nama)
		}
		if !strings.Contains(b, `name="skor_22_12"`) || !strings.Contains(b, `value="1"`) {
			t.Errorf("%s: isian sel lain hilang", nama)
		}
	}
}

func TestNilaiEssay_POSTGalatDomain(t *testing.T) {
	kasus := map[string]struct {
		err  error
		kode int
	}{
		"skor melebihi bobot": {penilaian.ErrInputEssay, http.StatusBadRequest},
		"guru lain":           {akses.ErrTidakBerwenang, http.StatusForbidden},
	}
	for nama, k := range kasus {
		ep := &essayPalsu{papan: papanContoh(), errSimpan: k.err}
		body := formNilaiEssay(url.Values{"awal_22_11": {""}, "skor_22_11": {"1"}})
		rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/guru/ujian/7/nilai-essay", body, "tok-guru"))
		if rec.Code != k.kode {
			t.Errorf("%s: harap %d, dapat %d", nama, k.kode, rec.Code)
		}
	}
}

func TestNilaiEssay_POSTTanpaPerubahanTidakMemanggilDomain(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	body := formNilaiEssay(url.Values{"awal_21_11": {"2.50"}, "skor_21_11": {"2.50"}})
	rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/admin/ujian/7/nilai-essay", body, "tok-admin"))
	if rec.Code != http.StatusSeeOther || ep.simpan != 0 {
		t.Fatalf("kode %d simpan %d", rec.Code, ep.simpan)
	}
}

func TestNilaiEssay_POSTSiswaDitolak(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/admin/ujian/7/nilai-essay", "skor_22_11=1", "tok-siswa"))
	if rec.Code != http.StatusForbidden || ep.simpan != 0 {
		t.Fatalf("kode %d simpan %d", rec.Code, ep.simpan)
	}
}

func (e *essayPalsu) PratinjauImpor(_ context.Context, p auth.Pelaku, id uint64, b []penilaian.BarisImporEssay) (penilaian.HasilImporEssay, error) {
	e.pelaku, e.ujianID, e.barisImpor = p, id, b
	return e.hasilImpor, e.errImpor
}

// HO-359 #2: render ulang setelah 400 harus mempertahankan nilai asal DB di kolom
// awal_*, bukan isian guru; bila tidak, sel yang belum tersimpan terlewat saat simpan ulang.
func TestNilaiEssay_POSTGalatMempertahankanNilaiAsal(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	body := formNilaiEssay(url.Values{"awal_22_11": {""}, "skor_22_11": {"0003"}, "awal_22_12": {""}, "skor_22_12": {"1"}, "awal_21_11": {"2.50"}, "skor_21_11": {"2.50"}})
	rec := jalankanEssay(routerEssay(t, ep), reqToken("POST", "/admin/ujian/7/nilai-essay", body, "tok-admin"))
	if rec.Code != http.StatusBadRequest || ep.simpan != 0 {
		t.Fatalf("kode %d simpan %d", rec.Code, ep.simpan)
	}
	b := rec.Body.String()
	for _, ingin := range []string{`name="awal_22_12" value=""`, `name="awal_22_11" value=""`, `name="awal_21_11" value="2,50"`, `name="skor_22_12" inputmode`} {
		if !strings.Contains(b, ingin) {
			t.Errorf("tidak ada %q", ingin)
		}
	}
}

// GV-07 a: guru membaca jawaban essay ketik di papan nilai yang sama; essay kertas tanpa tautan.
func TestNilaiEssay_GETMenampilkanJawabanEssayKetik(t *testing.T) {
	p := papanContoh()
	p.Soal[1].Tipe = bank.TipeEssayKetik
	p.Soal[0].Tipe = bank.TipeEssayKertas
	p.Baris[0].Jawaban = map[uint64]string{12: "Sapi <b>makan</b> rumput"}
	rec := jalankanEssay(routerEssay(t, &essayPalsu{papan: p}), reqToken("GET", "/admin/ujian/7/nilai-essay", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	for _, mau := range []string{"Lihat jawaban", "Sapi &lt;b&gt;makan&lt;/b&gt; rumput", "Tidak menjawab"} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if n := strings.Count(b, "Lihat jawaban"); n != 1 {
		t.Errorf("tautan Lihat jawaban = %d, mau 1 (hanya sel essay ketik yang dijawab)", n)
	}
	if strings.Contains(b, "soal essay kertas") {
		t.Error("ringkasan masih menyebut semua soal sebagai essay kertas")
	}
	if strings.Contains(b, "<b>makan</b>") {
		t.Error("jawaban tidak ter-escape")
	}
}
