package halaman_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// laporanPalsu memenuhi pembacaLaporanCetak; hanya rentang tanggal yang berisi data.
type laporanPalsu struct{ rekapPalsu }

func (laporanPalsu) Leger(context.Context, auth.Pelaku, laporan.FilterLeger) (laporan.Leger, error) {
	return laporan.Leger{}, nil
}

func (laporanPalsu) LegerUjian(context.Context, auth.Pelaku, uint64, uint64) (laporan.LegerUjian, error) {
	pg, jodoh, essay, final := 90.0, 80.0, 70.0, 80.0
	return laporan.LegerUjian{
		UjianID: 7, Judul: "PTS Matematika", Mapel: "Matematika",
		AdaPG: true, AdaJodoh: true, AdaEssay: true,
		Baris: []laporan.BarisLegerUjian{{NomorPeserta: "NP-01", Nama: "Ani", Kelas: "X-A", Status: laporan.StatusSelesai, StatusKoreksi: "final", NilaiPG: &pg, NilaiJodoh: &jodoh, NilaiEssay: &essay, NilaiFinal: &final}},
	}, nil
}

func (laporanPalsu) RekapUjian(context.Context, auth.Pelaku, laporan.FilterRekapUjian) ([]laporan.BarisRentang, error) {
	rata := 81.5
	return []laporan.BarisRentang{{UjianID: 7, Judul: "PTS Matematika", Mapel: "Matematika", Jenis: "PTS",
		Mulai: time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC), KKM: 75, Peserta: 30, Selesai: 28, Tuntas: 20, Rata: &rata}}, nil
}

func (laporanPalsu) BeritaAcara(context.Context, auth.Pelaku, uint64, uint64, uint64) (laporan.BeritaAcara, error) {
	return laporan.BeritaAcara{}, nil
}

func (laporanPalsu) RekapPelanggaran(context.Context, auth.Pelaku, uint64) ([]laporan.BarisRekapPelanggaran, error) {
	return nil, nil
}

func (laporanPalsu) JawabanCetak(context.Context, auth.Pelaku, uint64, uint64) ([]laporan.BarisJawabanCetak, error) {
	return nil, nil
}

func routerLaporan(t *testing.T) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
		}},
		Rekap:   &laporanPalsu{rekapPalsu{rekap: rekapContoh()}},
		Kelas:   &kelasPalsu{daftar: []master.Kelas{{ID: 3, Nama: "X-A"}}},
		Ujian:   &ujianPalsu{daftar: []ujian.Ujian{{ID: 7, Judul: "PTS Matematika"}}},
		Sekolah: halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP Uji Nusantara", KopLaporan: "Jl. Contoh No. 1"}),
	})
}

func TestLaporan_IndeksLangsungTampilkanData(t *testing.T) {
	rec := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/laporan", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	for _, mau := range []string{"PTS Matematika", `href="/admin/ujian/7/rekap"`, `href="/admin/ujian/7/cetak/leger?format=xlsx"`, `href="/admin/ujian/7/cetak/leger?format=pdf"`, "Semua ujian", `<option value="3">X-A</option>`, "Tampilkan"} {
		if !strings.Contains(b, mau) {
			t.Errorf("indeks tidak memuat %q", mau)
		}
	}
	for _, tidak := range []string{"Laporan per ujian", "Rekap ujian per tanggal", `id="pl-leger"`, `id="rk-tipe"`} {
		if strings.Contains(b, tidak) {
			t.Errorf("indeks masih memuat %q", tidak)
		}
	}
}

func TestLaporan_SaringanRekapTidakSah(t *testing.T) {
	h := routerLaporan(t)
	for _, url := range []string{"/admin/laporan?dari=2026-12-31&sampai=2026-12-01", "/admin/laporan?dari=bukan", "/admin/laporan?tipe=XYZ"} {
		rec := jalankanEssay(h, reqToken("GET", url, "", "tok-admin"))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: kode %d", url, rec.Code)
		}
	}
}

func TestLaporan_LegerButuhUjianDanUnduhPDF(t *testing.T) {
	h := routerLaporan(t)
	if rec := jalankanEssay(h, reqToken("GET", "/admin/laporan?jenis=leger", "", "tok-admin")); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pilih ujian terlebih dahulu untuk leger nilai.") {
		t.Errorf("tanpa ujian: kode %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/laporan?jenis=leger&ujian=7", "", "tok-admin")); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Nilai PG") || !strings.Contains(rec.Body.String(), "Menjodohkan") || !strings.Contains(rec.Body.String(), "Essay") || !strings.Contains(rec.Body.String(), "Nilai final") {
		t.Errorf("leger layar: kode %d", rec.Code)
	}
	for _, url := range []string{"/admin/laporan?format=pdf", "/admin/laporan?dari=2026-12-01&format=pdf", "/admin/ujian/7/cetak/hasil?format=pdf", "/admin/ujian/7/cetak/leger?format=pdf"} {
		rec := jalankanEssay(h, reqToken("GET", url, "", "tok-admin"))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(rec.Body.String(), "%PDF-") {
			t.Errorf("%s: kode %d tipe %q", url, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	if cd := jalankanEssay(h, reqToken("GET", "/admin/laporan?format=pdf", "", "tok-admin")).Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="rekap-ujian-`) || !strings.HasSuffix(cd, `.pdf"`) {
		t.Errorf("nama berkas %q", cd)
	}
}

func TestLaporan_ExcelRentangBerkop(t *testing.T) {
	rec := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/laporan?dari=2026-12-01&sampai=2026-12-31&format=xlsx", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="rekap-ujian-`) || !strings.HasSuffix(cd, `.xlsx"`) {
		t.Errorf("nama berkas %q", cd)
	}
	xf, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = xf.Close() }()
	rows, _ := xf.GetRows(xf.GetSheetName(0))
	if rows[0][0] != "SMP Uji Nusantara" || rows[1][0] != "Jl. Contoh No. 1" || rows[2][0] != "Rekap ujian" {
		t.Fatalf("blok judul: %q", rows[:3])
	}
	if rows[3][0] != "Periode 01/12/2026 sampai 31/12/2026" {
		t.Errorf("periode: %q", rows[3][0])
	}
	var data []string
	for _, r := range rows {
		if len(r) > 0 && r[0] == "PTS Matematika" {
			data = r
		}
	}
	if len(data) < 9 || data[2] != "08/12/2026" || data[3] != "Selesai" || data[8] != "81.50" {
		t.Errorf("baris data: %q", data)
	}
}

// PW-04b: daftar hadir per ruang hanya memuat peserta ruang itu, urut nomor kursi.
func TestLaporan_DaftarHadirPerRuang(t *testing.T) {
	ruang := ruangIsi()
	ruang.denah.Bangku[0].Kiri = &master.SiswaKursi{SiswaID: 3, NIS: "1003", Nama: "Citra", Kelas: "X-B", Tingkat: 8, RuangID: 1, Kursi: 1}
	ruang.denah.Bangku[0].Kanan = &master.SiswaKursi{SiswaID: 1, NIS: "1001", Nama: "Ani", Kelas: "X-A", Tingkat: 7, RuangID: 1, Kursi: 2}
	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin}}},
		Rekap:     &laporanPalsu{rekapPalsu{rekap: rekapContoh()}},
		Ruang:     ruang,
		Kelas:     &kelasPalsu{daftar: []master.Kelas{{ID: 3, Nama: "X-A"}}},
		Ujian:     &ujianPalsu{daftar: []ujian.Ujian{{ID: 7, Judul: "PTS Matematika"}}},
		Sekolah:   halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP Uji Nusantara"}),
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/cetak/hadir?ruang=1", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	iCitra, iAni := strings.Index(b, "Citra"), strings.Index(b, "Ani &lt;i&gt;")
	if iCitra < 0 || iAni < 0 || iCitra > iAni || strings.Contains(b, "Budi") {
		t.Fatalf("isi atau urutan kursi salah: citra=%d ani=%d", iCitra, iAni)
	}
	for _, w := range []string{"<th scope=\"col\">Kursi</th>", "PTS &lt;b&gt; · Ruang 1", `<option value="1" selected>Ruang 1</option>`, "cetak/berita-acara?ruang=1"} {
		if !strings.Contains(b, w) {
			t.Fatalf("hadir per ruang tanpa %q", w)
		}
	}
	// Hasil ujian tidak disaring ruang dan tidak menampilkan pemilih ruang.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/cetak/hasil?ruang=1", "", "tok-admin"))
	if b := rec.Body.String(); !strings.Contains(b, "Budi") || strings.Contains(b, `id="pilih-ruang"`) {
		t.Fatal("hasil ujian ikut tersaring ruang")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/cetak/hadir?ruang=99", "", "tok-admin"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("ruang tidak ada: %d", rec.Code)
	}
}

// Kolom itu berisi jumlah siswa selesai, termasuk yang essay-nya belum dinilai.
func TestLaporan_KolomJumlahSelesaiTidakDisebutDinilai(t *testing.T) {
	b := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/laporan", "", "tok-admin")).Body.String()
	if !strings.Contains(b, `<th scope="col">Selesai</th>`) || strings.Contains(b, `<th scope="col">Dinilai</th>`) {
		t.Error("kolom jumlah siswa selesai salah nama")
	}
}

func TestLaporan_CetakUjianMenyebutNamaUjian(t *testing.T) {
	b := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/ujian/7/cetak/hasil", "", "tok-admin")).Body.String()
	if !strings.Contains(b, "Nomor peserta") || !strings.Contains(b, ">0007<") {
		t.Fatal("cetak hasil tidak menampilkan nomor peserta")
	}
	for _, mau := range []string{
		`<p class="meta">PTS &lt;b&gt;</p>`,
		`href="/admin/laporan"`,
		`href="/admin/ujian/7"`,
	} {
		_, kepala, _ := strings.Cut(b, "<main")
		kepala, _, _ = strings.Cut(kepala, `class="tab-hub"`)
		if !strings.Contains(kepala, mau) {
			t.Errorf("kepala halaman cetak tanpa %q", mau)
		}
	}
}
