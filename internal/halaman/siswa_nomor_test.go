package halaman_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

// siswaNomorPalsu menambah jalur isi nomor massal (MS-10) pada siswaPalsu.
type siswaNomorPalsu struct {
	*siswaPalsu
	pratinjau  master.HasilIsiNomor
	barisMasuk []master.BarisIsiNomor
	simpanIsi  map[uint64]string
	errSimpan  error
}

func (s *siswaNomorPalsu) TulisDaftarTanpaNomor(_ context.Context, w io.Writer, f master.FormatImpor) error {
	_, err := io.WriteString(w, "nis,nama,kelas,nomor_peserta\nN-1,Ani,7A,\n")
	return err
}

func (s *siswaNomorPalsu) PratinjauIsiNomor(_ context.Context, baris []master.BarisIsiNomor) (master.HasilIsiNomor, error) {
	s.barisMasuk = baris
	return s.pratinjau, nil
}

func (s *siswaNomorPalsu) SimpanIsiNomor(_ context.Context, _ uint64, isi map[uint64]string) (int, error) {
	s.simpanIsi = isi
	return len(isi), s.errSimpan
}

func TestSiswa_SaringTanpaNomorDanPeringatan(t *testing.T) {
	sp := &siswaPalsu{halaman: master.HalamanSiswa{Total: 1, TanpaNomor: 389,
		Siswa: []master.Siswa{{ID: 1, NIS: "N-1", Nama: "Ani", KelasID: 3, NamaKelas: "8A", Aktif: true}}}}
	h := siapkanRouterSiswa(t, sp, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?nomor=kosong&status=aktif", ""))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if f := sp.daftarFilter[len(sp.daftarFilter)-1]; !f.TanpaNomor || f.Status != master.StatusSiswaAktif {
		t.Fatalf("filter: %+v", f)
	}
	for _, w := range []string{`value="kosong" selected`, "389</span> siswa aktif belum punya nomor peserta", "Hapus filter", `ekspor.xlsx?nomor=kosong&amp;status=aktif`} {
		if !strings.Contains(b, w) {
			t.Fatalf("halaman tersaring tanpa %q", w)
		}
	}
	if strings.Contains(b, `href="/admin/siswa/nomor"`) {
		t.Fatal("tanpa pengisi nomor, tombol isi massal tidak boleh tampil")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?nomor=xyz", ""))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Filter tidak dikenal.") {
		t.Fatal("nilai saringan nomor yang tidak dikenal harus ditolak")
	}

	sp.halaman.TanpaNomor = 0
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
	if strings.Contains(rec.Body.String(), "belum punya nomor peserta") {
		t.Fatal("bilah peringatan tampil padahal semua bernomor")
	}
}

func TestSiswaNomor_UnggahPratinjauSimpan(t *testing.T) {
	sn := &siswaNomorPalsu{
		siswaPalsu: &siswaPalsu{halaman: master.HalamanSiswa{TanpaNomor: 2}},
		pratinjau: master.HasilIsiNomor{Kosong: 1, Perubahan: []master.PerubahanNomor{
			{Baris: 2, SiswaID: 11, NIS: "N-1", Nama: "<b>Ani</b>", Kelas: "7A", Nomor: "P-001"},
		}},
	}
	h := siapkanRouterSiswaNomor(t, sn)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
	if !strings.Contains(rec.Body.String(), `href="/admin/siswa/nomor"`) {
		t.Fatal("bilah peringatan tanpa tombol Isi nomor peserta")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/siswa/nomor", "", "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru membuka isi nomor: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/nomor/daftar.csv", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Disposition"), "siswa-tanpa-nomor.csv") || !strings.HasPrefix(rec.Body.String(), "nis,nama,kelas,nomor_peserta") {
		t.Fatalf("unduh daftar: %d %q", rec.Code, rec.Header().Get("Content-Disposition"))
	}

	req := reqAdminMultipart("nomor.csv", []byte("nis,nomor_peserta\nN-1,P-001\nN-2,\n"), "tok-admin", t)
	req.URL.Path = "/admin/siswa/nomor"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	b := rec.Body.String()
	if rec.Code != http.StatusOK || len(sn.barisMasuk) != 2 || sn.barisMasuk[0].Nomor != "P-001" {
		t.Fatalf("pratinjau: %d %+v", rec.Code, sn.barisMasuk)
	}
	if strings.Contains(b, "<b>Ani</b>") || !strings.Contains(b, `name="nomor_11" value="P-001"`) || !strings.Contains(b, "1 baris kosong dilewati") {
		t.Fatalf("isi pratinjau salah atau tidak di-escape")
	}

	req = reqAdminMultipart("nomor.pdf", []byte("x"), "tok-admin", t)
	req.URL.Path = "/admin/siswa/nomor"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pilih file .xlsx atau .csv.") {
		t.Fatalf("file salah jenis: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/nomor/simpan", "nomor_11=P-001&nomor_12=P-002"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/siswa?pesan=nomor-terisi" || sn.simpanIsi[11] != "P-001" || sn.simpanIsi[12] != "P-002" {
		t.Fatalf("simpan: %d %q %+v", rec.Code, rec.Header().Get("Location"), sn.simpanIsi)
	}

	sn.errSimpan = master.ErrIsiNomorBerubah
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/nomor/simpan", "nomor_11=P-001"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/siswa/nomor?pesan=pratinjau-berubah" {
		t.Fatalf("data berubah: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/nomor?pesan=pratinjau-berubah", ""))
	if !strings.Contains(rec.Body.String(), "Data siswa berubah sejak pratinjau") {
		t.Fatal("pesan data berubah tidak tampil")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/nomor/simpan", "nomor_x=P-001"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("id rusak: %d", rec.Code)
	}
}

// siapkanRouterSiswaNomor memasang router dengan Deps.Siswa yang juga pengisi nomor.
func siapkanRouterSiswaNomor(t *testing.T, sn *siswaNomorPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		}},
		Kelas: &kelasPalsu{daftar: []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}},
		Siswa: sn,
	})
}
