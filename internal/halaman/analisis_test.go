package halaman_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/analisis"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
)

type analisisPalsu struct {
	rekapPalsu
	a       laporan.AnalisisUjian
	err     error
	ujianID uint64
	kelasID uint64
	panggil int
}

func (p *analisisPalsu) AnalisisButir(_ context.Context, _ auth.Pelaku, ujianID, kelasID uint64) (laporan.AnalisisUjian, error) {
	p.ujianID, p.kelasID = ujianID, kelasID
	p.panggil++
	return p.a, p.err
}

func analisisContoh(t *testing.T, selesai int) laporan.AnalisisUjian {
	t.Helper()
	opsi := []analisis.Opsi{{ID: "A", Teks: "a <b>"}, {ID: "B", Teks: "b"}, {ID: "C", Teks: "c"}}
	butir := []analisis.Butir{
		{SoalID: 1, Nomor: 1, Teks: "Soal <i>satu</i>", Kunci: "A", Opsi: opsi},
		{SoalID: 2, Nomor: 3, Teks: "Soal tiga", Kunci: "B", Opsi: opsi},
	}
	rows := []string{"AB", "AB", "AC", "BB", "CC", "AB"}
	var ps []analisis.Peserta
	for i := 0; i < selesai; i++ {
		r := rows[i%len(rows)]
		ps = append(ps, analisis.Peserta{Jawaban: []string{string(r[0]), string(r[1])}})
	}
	a := laporan.AnalisisUjian{UjianID: 7, Judul: "PTS <b>", Mapel: "Matematika", Kelas: []laporan.KelasOpsi{{ID: 3, Nama: "X-A"}},
		JumlahSoal: 4, JumlahButir: 2, Selesai: selesai}
	if selesai >= analisis.MinPeserta {
		h, err := analisis.Hitung(butir, ps)
		if err != nil {
			t.Fatal(err)
		}
		a.Hasil, a.Cukup = h, true
	}
	return a
}

func routerAnalisis(t *testing.T, p *analisisPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		Rekap: p,
	})
}

func TestAnalisis_AksesPeranDanGalat(t *testing.T) {
	kasus := []struct {
		url, tok string
		err      error
		kode     int
		panggil  bool
	}{
		{"/admin/ujian/7/analisis", "", nil, http.StatusSeeOther, false},
		{"/admin/ujian/7/analisis", "tok-siswa", nil, http.StatusForbidden, false},
		{"/admin/ujian/7/analisis", "tok-guru", nil, http.StatusForbidden, false},
		{"/guru/ujian/7/analisis", "tok-guru", nil, http.StatusOK, true},
		{"/admin/ujian/7/analisis", "tok-admin", nil, http.StatusOK, true},
		{"/guru/ujian/7/analisis", "tok-guru", akses.ErrTidakBerwenang, http.StatusForbidden, true},
		{"/guru/ujian/7/analisis?kelas=99", "tok-guru", galat.ErrTidakDitemukan, http.StatusNotFound, true},
		{"/guru/ujian/abc/analisis", "tok-guru", nil, http.StatusNotFound, false},
		{"/guru/ujian/7/analisis?kelas=x", "tok-guru", nil, http.StatusNotFound, false},
	}
	for _, k := range kasus {
		p := &analisisPalsu{a: analisisContoh(t, 6), err: k.err}
		rec := jalankanEssay(routerAnalisis(t, p), reqToken("GET", k.url, "", k.tok))
		if rec.Code != k.kode || (p.panggil > 0) != k.panggil {
			t.Errorf("%s [%s]: kode %d panggil %d", k.url, k.tok, rec.Code, p.panggil)
		}
	}
}

func TestAnalisis_RenderTabelDanEscape(t *testing.T) {
	p := &analisisPalsu{a: analisisContoh(t, 6)}
	rec := jalankanEssay(routerAnalisis(t, p), reqToken("GET", "/admin/ujian/7/analisis?kelas=3", "", "tok-admin"))
	if rec.Code != http.StatusOK || p.ujianID != 7 || p.kelasID != 3 {
		t.Fatalf("kode %d ujian %d kelas %d", rec.Code, p.ujianID, p.kelasID)
	}
	b := rec.Body.String()
	for _, mau := range []string{"PTS &lt;b&gt;", "Peserta dianalisis", "Reliabilitas (KR-20)", "Hasil per butir", "Soal &lt;i&gt;satu&lt;/i&gt;",
		"Cara membaca tabel", "format=xlsx", "format=pdf", `id="rincian-3"`, "Baru 6 siswa", "Daya pembeda"} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if strings.Contains(b, "PTS <b>") || strings.Contains(b, "Soal <i>") {
		t.Error("teks tidak ter-escape")
	}
}

func TestAnalisis_KeadaanKosong(t *testing.T) {
	kurang := &analisisPalsu{a: analisisContoh(t, 3)}
	rec := jalankanEssay(routerAnalisis(t, kurang), reqToken("GET", "/admin/ujian/7/analisis", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, "baru 3 siswa") || strings.Contains(b, "Hasil per butir") || strings.Contains(b, "format=xlsx") {
		t.Errorf("kurang peserta: kode %d", rec.Code)
	}
	tanpa := &analisisPalsu{a: laporan.AnalisisUjian{UjianID: 7, Judul: "PTS", JumlahSoal: 2}}
	rec = jalankanEssay(routerAnalisis(t, tanpa), reqToken("GET", "/admin/ujian/7/analisis", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Analisis butir hanya untuk soal pilihan ganda") {
		t.Errorf("tanpa butir: kode %d", rec.Code)
	}
}

func TestAnalisis_UnduhTanpaDataDitolakDanXLSXSah(t *testing.T) {
	kurang := &analisisPalsu{a: analisisContoh(t, 3)}
	rec := jalankanEssay(routerAnalisis(t, kurang), reqToken("GET", "/admin/ujian/7/analisis?format=xlsx", "", "tok-admin"))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("kurang peserta harus 400, dapat %d", rec.Code)
	}
	cukup := &analisisPalsu{a: analisisContoh(t, 6)}
	rec = jalankanEssay(routerAnalisis(t, cukup), reqToken("GET", "/admin/ujian/7/analisis?format=xlsx", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "spreadsheetml") || !strings.HasPrefix(rec.Body.String(), "PK") {
		t.Errorf("xlsx: kode %d type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	rec = jalankanEssay(routerAnalisis(t, cukup), reqToken("GET", "/admin/ujian/7/analisis?format=pdf", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "%PDF") {
		t.Errorf("pdf: kode %d", rec.Code)
	}
}
