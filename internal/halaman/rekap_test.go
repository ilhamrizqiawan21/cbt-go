package halaman_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
)

type rekapPalsu struct {
	rekap   laporan.Rekap
	err     error
	pelaku  auth.Pelaku
	ujianID uint64
	kelasID uint64
	panggil int
}

func (r *rekapPalsu) Rekap(_ context.Context, p auth.Pelaku, ujianID, kelasID uint64) (laporan.Rekap, error) {
	r.pelaku, r.ujianID, r.kelasID = p, ujianID, kelasID
	r.panggil++
	return r.rekap, r.err
}

func rekapContoh() laporan.Rekap {
	sesi := uint64(21)
	pg, essay, akhir := 1250, 400, 83
	return laporan.Rekap{
		UjianID: 7, Judul: "PTS <b>", Mapel: "Matematika",
		Kelas: []laporan.KelasOpsi{{ID: 3, Nama: "X-A"}, {ID: 4, Nama: "X-B"}},
		Baris: []laporan.BarisRekap{
			{SesiID: &sesi, SiswaID: 1, NIS: "1001", NomorPeserta: "0007", Nama: "Ani <i>", Kelas: "X-A", Status: laporan.StatusSelesai, SkorPGSeratus: &pg, SkorEssaySeratus: &essay, NilaiAkhir: &akhir, StatusKoreksi: "final", CaraSelesai: "waktu_habis", Pelanggaran: 2},
			{SiswaID: 2, NIS: "1002", Nama: "Budi", Kelas: "X-B", Status: laporan.StatusBelumIkut},
			{SesiID: &sesi, SiswaID: 3, NIS: "1003", Nama: "Citra", Kelas: "X-B", Status: laporan.StatusKeluarPaksa, Pelanggaran: 3},
		},
	}
}

func routerRekap(t *testing.T, rp *rekapPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		Rekap: rp,
	})
}

func TestRekap_AksesPeran(t *testing.T) {
	rp := &rekapPalsu{rekap: rekapContoh()}
	h := routerRekap(t, rp)
	kasus := []struct {
		url, tok string
		kode     int
	}{
		{"/admin/ujian/7/rekap", "", http.StatusSeeOther},
		{"/admin/ujian/7/rekap", "tok-siswa", http.StatusForbidden},
		{"/admin/ujian/7/rekap", "tok-guru", http.StatusForbidden},
		{"/guru/ujian/7/rekap", "tok-guru", http.StatusOK},
		{"/admin/ujian/7/rekap", "tok-admin", http.StatusOK},
	}
	for _, k := range kasus {
		if rec := jalankanEssay(h, reqToken("GET", k.url, "", k.tok)); rec.Code != k.kode {
			t.Errorf("%s %s: harap %d, dapat %d", k.url, k.tok, k.kode, rec.Code)
		}
	}
}

func TestRekap_GalatDomainDanParameter(t *testing.T) {
	kasus := []struct {
		nama, url string
		err       error
		kode      int
		panggil   bool
	}{
		{"guru lain", "/guru/ujian/7/rekap", akses.ErrTidakBerwenang, http.StatusForbidden, true},
		{"kelas asing", "/guru/ujian/7/rekap?kelas=99", galat.ErrTidakDitemukan, http.StatusNotFound, true},
		{"id bukan angka", "/guru/ujian/abc/rekap", nil, http.StatusNotFound, false},
		{"kelas bukan angka", "/guru/ujian/7/rekap?kelas=x", nil, http.StatusNotFound, false},
	}
	for _, k := range kasus {
		rp := &rekapPalsu{rekap: rekapContoh(), err: k.err}
		rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", k.url, "", "tok-guru"))
		if rec.Code != k.kode || (rp.panggil > 0) != k.panggil {
			t.Errorf("%s: kode %d panggil %d", k.nama, rec.Code, rp.panggil)
		}
	}
}

func TestRekap_FilterKelasDiteruskan(t *testing.T) {
	rp := &rekapPalsu{rekap: rekapContoh()}
	rp.rekap.KelasID = 4
	rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", "/guru/ujian/7/rekap?kelas=4", "", "tok-guru"))
	if rec.Code != http.StatusOK || rp.ujianID != 7 || rp.kelasID != 4 || rp.pelaku.ID != 8 {
		t.Fatalf("kode %d ujian %d kelas %d pelaku %d", rec.Code, rp.ujianID, rp.kelasID, rp.pelaku.ID)
	}
	if !strings.Contains(rec.Body.String(), `<option value="4" selected>X-B</option>`) {
		t.Error("kelas terpilih tidak ditandai")
	}
	rp2 := &rekapPalsu{rekap: rekapContoh()}
	jalankanEssay(routerRekap(t, rp2), reqToken("GET", "/guru/ujian/7/rekap?kelas=", "", "tok-guru"))
	if rp2.kelasID != 0 {
		t.Fatalf("kelas kosong harus 0, dapat %d", rp2.kelasID)
	}
}

func TestRekap_RenderKolomDanLabel(t *testing.T) {
	rp := &rekapPalsu{rekap: rekapContoh()}
	rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", "/admin/ujian/7/rekap", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q", cc)
	}
	b := rec.Body.String()
	for _, mau := range []string{
		"Rekap nilai", "PTS &lt;b&gt;", "Matematika",
		"Nomor peserta", ">0007<", "Skor PG", "Skor essay", "Nilai akhir", ">Status<", "Cara selesai", "Pelanggaran",
		"12,50", "4,00", "83,00", "Final", "Waktu habis",
		"Belum ikut", "Terkunci", "Ani &lt;i&gt;",
		"<dt>Peserta</dt><dd>3</dd>", "<dt>Selesai</dt><dd>1</dd>", "<dt>Belum ikut</dt><dd>1</dd>",
	} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if strings.Contains(b, "<i>") || strings.Contains(b, "PTS <b>") {
		t.Error("teks tidak ter-escape")
	}
}

func TestRekap_KeadaanKosong(t *testing.T) {
	rp := &rekapPalsu{rekap: laporan.Rekap{UjianID: 7, Judul: "U", Mapel: "M"}}
	rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", "/admin/ujian/7/rekap", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada peserta") {
		t.Fatalf("keadaan kosong: %d", rec.Code)
	}
}

func TestRekapEkspor_FormatDanHeader(t *testing.T) {
	kasus := []struct {
		url, tipe, ext string
		awal           []byte
	}{
		{"/guru/ujian/7/rekap/ekspor.csv?kelas=4", "text/csv; charset=utf-8", "csv", []byte("\xEF\xBB\xBFNo,Nomor peserta")},
		{"/guru/ujian/7/rekap/ekspor.xlsx?kelas=4", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "xlsx", []byte("PK")},
	}
	for _, k := range kasus {
		rp := &rekapPalsu{rekap: rekapContoh()}
		rp.rekap.KelasID = 4
		rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", k.url, "", "tok-guru"))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: kode %d", k.url, rec.Code)
		}
		if rp.ujianID != 7 || rp.kelasID != 4 || rp.pelaku.ID != 8 {
			t.Errorf("%s: ujian %d kelas %d pelaku %d", k.url, rp.ujianID, rp.kelasID, rp.pelaku.ID)
		}
		h := rec.Header()
		if h.Get("Content-Type") != k.tipe || h.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: header %v", k.url, h)
		}
		cd := h.Get("Content-Disposition")
		if !strings.HasPrefix(cd, `attachment; filename="nilai-pts-b-x-b-`) || !strings.HasSuffix(cd, "."+k.ext+`"`) {
			t.Errorf("%s: disposition %q", k.url, cd)
		}
		if !strings.HasPrefix(rec.Body.String(), string(k.awal)) {
			t.Errorf("%s: isi berkas tidak sesuai format", k.url)
		}
	}
}

func TestRekapEkspor_Galat(t *testing.T) {
	kasus := []struct {
		nama, url, tok string
		err            error
		kode           int
		panggil        bool
	}{
		{"siswa", "/guru/ujian/7/rekap/ekspor.csv", "tok-siswa", nil, http.StatusForbidden, false},
		{"guru di rute admin", "/admin/ujian/7/rekap/ekspor.csv", "tok-guru", nil, http.StatusForbidden, false},
		{"guru lain", "/guru/ujian/7/rekap/ekspor.xlsx", "tok-guru", akses.ErrTidakBerwenang, http.StatusForbidden, true},
		{"kelas asing", "/guru/ujian/7/rekap/ekspor.csv?kelas=99", "tok-guru", galat.ErrTidakDitemukan, http.StatusNotFound, true},
		{"id bukan angka", "/guru/ujian/x/rekap/ekspor.csv", "tok-guru", nil, http.StatusNotFound, false},
		{"kelas bukan angka", "/guru/ujian/7/rekap/ekspor.xlsx?kelas=x", "tok-guru", nil, http.StatusNotFound, false},
		{"format lain", "/guru/ujian/7/rekap/ekspor.pdf", "tok-guru", nil, http.StatusNotFound, false},
	}
	for _, k := range kasus {
		rp := &rekapPalsu{rekap: rekapContoh(), err: k.err}
		rec := jalankanEssay(routerRekap(t, rp), reqToken("GET", k.url, "", k.tok))
		if rec.Code != k.kode || (rp.panggil > 0) != k.panggil {
			t.Errorf("%s: kode %d panggil %d", k.nama, rec.Code, rp.panggil)
		}
		if strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: galat tidak boleh berupa unduhan", k.nama)
		}
	}
}

func TestRekap_TautanUnduh(t *testing.T) {
	rp := &rekapPalsu{rekap: rekapContoh()}
	rp.rekap.KelasID = 4
	b := jalankanEssay(routerRekap(t, rp), reqToken("GET", "/guru/ujian/7/rekap?kelas=4", "", "tok-guru")).Body.String()
	for _, mau := range []string{`href="/guru/ujian/7/rekap/ekspor.xlsx?kelas=4"`, `aria-label="Ekspor Excel"`} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if strings.Contains(b, "Unduh CSV") {
		t.Error("tombol Unduh CSV seharusnya tidak tampil karena sudah ada Ekspor Excel")
	}
	rp2 := &rekapPalsu{rekap: rekapContoh()}
	b = jalankanEssay(routerRekap(t, rp2), reqToken("GET", "/guru/ujian/7/rekap", "", "tok-guru")).Body.String()
	if !strings.Contains(b, `href="/guru/ujian/7/rekap/ekspor.xlsx"`) {
		t.Error("tanpa filter, tautan tidak boleh membawa ?kelas")
	}
	rp3 := &rekapPalsu{rekap: rekapContoh()}
	rp3.rekap.Baris = nil
	b = jalankanEssay(routerRekap(t, rp3), reqToken("GET", "/guru/ujian/7/rekap", "", "tok-guru")).Body.String()
	if strings.Contains(b, "ekspor.xlsx") {
		t.Error("tanpa peserta, tautan unduh harus disembunyikan")
	}
}
