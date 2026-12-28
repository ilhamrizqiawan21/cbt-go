package halaman_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

type pinMapelPalsu struct{ baris []master.BarisPINMapel }

func (p pinMapelPalsu) DaftarPINMapel(context.Context) ([]master.BarisPINMapel, error) {
	return p.baris, nil
}
func (p pinMapelPalsu) BangkitkanPINMapel(context.Context, uint64, uint64, int) (string, error) {
	return "654321", nil
}

func TestEksporMenu_PDFDanExcel(t *testing.T) {
	k := &kelasPalsu{daftar: []master.Kelas{{ID: 1, Nama: "VII-A", Tingkat: 7, JumlahSiswa: 24}}}
	g := &guruPalsu{daftar: []master.Guru{{ID: 2, NIP: "19850101", Nama: "Budi Santoso", Username: "budi", Aktif: true}}}
	m := &mapelPalsu{
		daftar:        []master.Mapel{{ID: 3, Kode: "MAT", Nama: "Matematika", KKM: 75}},
		pengampuSemua: map[uint64][]master.Pengampu{3: {{ID: 2, Nama: "Budi Santoso"}}},
	}
	rg := &ruangPalsu{
		daftar: []master.Ruang{{ID: 4, Nama: "Ruang 1", JumlahBangku: 10, Terisi: 2}},
		denah: master.Denah{
			Ruang: master.Ruang{ID: 4, Nama: "Ruang 1", JumlahBangku: 10, Terisi: 2},
			Bangku: []master.Bangku{{
				Nomor: 1,
				Kiri:  &master.SiswaKursi{SiswaID: 10, NIS: "001", Nama: "Ani", Kelas: "VII-A", Tingkat: 7, RuangID: 4, Kursi: 1},
				Kanan: &master.SiswaKursi{SiswaID: 11, NIS: "002", Nama: "Bima", Kelas: "VIII-A", Tingkat: 8, RuangID: 4, Kursi: 2},
			}},
		},
	}
	sw := &siswaPalsu{
		halaman: master.HalamanSiswa{
			Siswa: []master.Siswa{{ID: 10, NIS: "001", Nama: "Ani", KelasID: 1, NamaKelas: "VII-A", Aktif: true}},
			Total: 1,
		},
	}
	uj := &kelolaUjianPalsu{
		daftar: []ujian.Ujian{{
			ID: 7, Judul: "UH Matematika", Jenis: "UH", MapelID: 3, DurasiMenit: 60,
			Mulai: time.Date(2026, 12, 19, 8, 0, 0, 0, time.UTC), Selesai: time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC),
		}},
		peta: map[uint64][]uint64{7: {1}},
	}
	pin := pinMapelPalsu{baris: []master.BarisPINMapel{{
		Mapel: master.Mapel{ID: 3, Kode: "MAT", Nama: "Matematika"},
		PIN:   [3]master.PINMapel{{PIN: "741072"}, {PIN: "741082"}, {PIN: "741092"}},
	}}}
	la := &logPalsu{
		hasil: laporan.HalamanLog{
			Baris: []laporan.BarisLog{{
				Waktu: time.Date(2026, 12, 19, 1, 0, 0, 0, time.UTC), NamaPengguna: "Admin", Aksi: "ujian.buat", Objek: "ujian", ObjekID: 7,
			}},
			Total: 1, Halaman: 1, JumlahHalaman: 1,
		},
	}

	handler := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		Kelas:        k,
		Guru:         g,
		Mapel:        m,
		Ruang:        rg,
		Siswa:        sw,
		KelolaUjian:  uj,
		PINMapel:     pin,
		LogAktivitas: la,
		Essay:        &essayPalsu{papan: papanContoh()},
	})

	rute := []struct {
		path string
		tok  string
		pdf  bool
	}{
		{"/admin/siswa/ekspor.xlsx", "tok-admin", false},
		{"/admin/siswa/ekspor.pdf", "tok-admin", true},
		{"/admin/pin-ujian/ekspor.xlsx", "tok-admin", false},
		{"/admin/pin-ujian/ekspor.pdf", "tok-admin", true},
		{"/admin/log/ekspor.xlsx", "tok-admin", false},
		{"/admin/log/ekspor.pdf", "tok-admin", true},
		{"/admin/ujian/ekspor.xlsx", "tok-admin", false},
		{"/admin/ujian/ekspor.pdf", "tok-admin", true},
		{"/guru/ujian/ekspor.xlsx", "tok-guru", false},
		{"/guru/ujian/ekspor.pdf", "tok-guru", true},
		{"/admin/ujian/7/nilai-essay/ekspor.xlsx", "tok-admin", false},
		{"/admin/ujian/7/nilai-essay/ekspor.pdf", "tok-admin", true},
		{"/admin/ruang/ekspor.xlsx", "tok-admin", false},
		{"/admin/ruang/ekspor.pdf", "tok-admin", true},
		{"/admin/ruang/4/ekspor.xlsx", "tok-admin", false},
		{"/admin/ruang/4/ekspor.pdf", "tok-admin", true},
		{"/admin/kelas/ekspor.xlsx", "tok-admin", false},
		{"/admin/kelas/ekspor.pdf", "tok-admin", true},
		{"/admin/guru/ekspor.xlsx", "tok-admin", false},
		{"/admin/guru/ekspor.pdf", "tok-admin", true},
		{"/admin/mapel/ekspor.xlsx", "tok-admin", false},
		{"/admin/mapel/ekspor.pdf", "tok-admin", true},
	}

	for _, tc := range rute {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, reqToken("GET", tc.path, "", tc.tok))
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d mau 200", rec.Code)
			}
			cd := rec.Header().Get("Content-Disposition")
			if !strings.HasPrefix(cd, "attachment; filename=") {
				t.Errorf("Content-Disposition=%q bukan attachment", cd)
			}
			body := rec.Body.Bytes()
			if tc.pdf {
				if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
					t.Errorf("Content-Type=%q mau application/pdf", ct)
				}
				if !bytes.HasPrefix(body, []byte("%PDF-")) {
					t.Errorf("body bukan PDF valid")
				}
				// G-131: daftar ujian (9 kolom) lanskap, ekspor lain di sini paling banyak 8 kolom.
				lanskap := strings.Contains(tc.path, "/ujian/ekspor.pdf")
				if got := bytes.Contains(body, []byte("0 0 841.89 595.28")); got != lanskap {
					t.Errorf("lanskap=%v mau %v", got, lanskap)
				}
			} else {
				if ct := rec.Header().Get("Content-Type"); ct != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
					t.Errorf("Content-Type=%q bukan XLSX", ct)
				}
				if !bytes.HasPrefix(body, []byte("PK")) {
					t.Errorf("body bukan XLSX valid")
				}
			}
		})
	}

	// Otorisasi: guru tidak boleh mengakses ekspor admin.
	for _, path := range []string{
		"/admin/pin-ujian/ekspor.pdf",
		"/admin/log/ekspor.xlsx",
		"/admin/kelas/ekspor.pdf",
		"/admin/guru/ekspor.xlsx",
		"/admin/mapel/ekspor.pdf",
		"/admin/ruang/ekspor.xlsx",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, reqToken("GET", path, "", "tok-guru"))
		if rec.Code != http.StatusForbidden {
			t.Errorf("guru akses %s: status=%d mau 403", path, rec.Code)
		}
	}
}
