package halaman_test

import (
	"bytes"
	"context"
	"net/http"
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

func (laporanPalsu) RekapRentang(context.Context, auth.Pelaku, time.Time, time.Time) ([]laporan.BarisRentang, error) {
	rata := 81.5
	return []laporan.BarisRentang{{Judul: "PTS Matematika", Mapel: "Matematika", Jenis: "PTS",
		Mulai: time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC), KKM: 75, Peserta: 30, Selesai: 28, Tuntas: 20, Rata: &rata}}, nil
}

func (laporanPalsu) BeritaAcara(context.Context, auth.Pelaku, uint64, uint64) (laporan.BeritaAcara, error) {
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

func TestLaporan_IndeksTigaPanel(t *testing.T) {
	rec := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/laporan", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	for _, mau := range []string{"Laporan per ujian", "Leger nilai", "Rekap ujian per tanggal", `<option value="7">PTS Matematika</option>`, "Berita acara", "Daftar hadir"} {
		if !strings.Contains(b, mau) {
			t.Errorf("indeks tidak memuat %q", mau)
		}
	}
}

func TestLaporan_PerUjianMengalihkan(t *testing.T) {
	h := routerLaporan(t)
	kasus := map[string]string{
		"/admin/laporan?jenis=ujian&ujian=7&laporan=hadir&kelas_ujian=3":       "/admin/ujian/7/cetak/hadir?kelas=3",
		"/admin/laporan?jenis=ujian&ujian=7&laporan=pelanggaran&kelas_ujian=3": "/admin/ujian/7/cetak/pelanggaran",
		"/admin/laporan?jenis=ujian&ujian=7&laporan=hasil":                     "/admin/ujian/7/cetak/hasil",
	}
	for url, tujuan := range kasus {
		rec := jalankanEssay(h, reqToken("GET", url, "", "tok-admin"))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != tujuan {
			t.Errorf("%s: kode %d lokasi %q, harap %q", url, rec.Code, rec.Header().Get("Location"), tujuan)
		}
	}
	for _, url := range []string{"/admin/laporan?jenis=ujian&laporan=hasil", "/admin/laporan?jenis=ujian&ujian=7&laporan=../x", "/admin/laporan?jenis=ujian&ujian=x&laporan=hasil"} {
		rec := jalankanEssay(h, reqToken("GET", url, "", "tok-admin"))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pilih ujian dan jenis laporannya.") {
			t.Errorf("%s: kode %d", url, rec.Code)
		}
	}
}

func TestLaporan_ExcelRentangBerkop(t *testing.T) {
	rec := jalankanEssay(routerLaporan(t), reqToken("GET", "/admin/laporan?jenis=rentang&dari=2026-12-01&sampai=2026-12-31&format=xlsx", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="rekap-ujian-per-tanggal-`) || !strings.HasSuffix(cd, `.xlsx"`) {
		t.Errorf("nama berkas %q", cd)
	}
	xf, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = xf.Close() }()
	rows, _ := xf.GetRows(xf.GetSheetName(0))
	if rows[0][0] != "SMP Uji Nusantara" || rows[1][0] != "Jl. Contoh No. 1" || rows[2][0] != "Rekap ujian per tanggal" {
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
	if len(data) < 9 || data[3] != "08/12/2026" || data[8] != "81.50" {
		t.Errorf("baris data: %q", data)
	}
}
