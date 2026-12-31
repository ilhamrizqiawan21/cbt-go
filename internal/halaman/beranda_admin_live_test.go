package halaman_test

import (
	"context"
	"encoding/json"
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

type ruangPengawasPalsu struct {
	ruangPalsu
	tugas     []master.PengawasRuang
	komposisi map[uint64][]master.JumlahKelas
	errDaftar error
	errSimpan error
}

func (r *ruangPengawasPalsu) KomposisiKelasRuang(context.Context) (map[uint64][]master.JumlahKelas, error) {
	return r.komposisi, nil
}

func (r *ruangPengawasPalsu) DaftarPengawasTanggal(_ context.Context, tanggal string) ([]master.PengawasRuang, error) {
	if r.errDaftar != nil {
		return nil, r.errDaftar
	}
	var out []master.PengawasRuang
	for _, t := range r.tugas {
		if t.Tanggal == tanggal {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *ruangPengawasPalsu) SimpanPengawasSlot(_ context.Context, _ uint64, tanggal, jamMulai, jamSelesai string, penugasan map[uint64]uint64) error {
	if r.errSimpan != nil {
		return r.errSimpan
	}
	jm, js, err := master.NormalisasiJamSlot(jamMulai, jamSelesai)
	if err != nil {
		return err
	}
	var sisa []master.PengawasRuang
	for _, t := range r.tugas {
		if t.Tanggal == tanggal && t.JamMulai == jm && t.JamSelesai == js {
			continue
		}
		sisa = append(sisa, t)
	}
	namaGuru := map[uint64]string{2: "Ibu Rina", 3: "Pak Dedi"}
	for ruangID, guruID := range penugasan {
		if guruID == 0 {
			continue
		}
		sisa = append(sisa, master.PengawasRuang{
			Tanggal:    tanggal,
			JamMulai:   jm,
			JamSelesai: js,
			RuangID:    ruangID,
			GuruID:     guruID,
			NamaGuru:   namaGuru[guruID],
		})
	}
	r.tugas = sisa
	return nil
}

type dasborSekolahPalsu struct {
	dasborPalsu
	ringkas laporan.RingkasanSekolah
}

func (d *dasborSekolahPalsu) RingkasanSekolah(context.Context) (laporan.RingkasanSekolah, error) {
	return d.ringkas, nil
}

func TestBerandaAdmin_ProfilLiveDanMatriksPengawas(t *testing.T) {
	kini := time.Date(2026, 12, 29, 8, 30, 0, 0, time.FixedZone("WIB", 7*3600))
	rp := &ruangPengawasPalsu{
		ruangPalsu: ruangPalsu{
			daftar: []master.Ruang{
				{ID: 1, Nama: "Ruang 01", JumlahBangku: 16, Terisi: 30},
				{ID: 2, Nama: "Ruang 02", JumlahBangku: 16, Terisi: 28},
			},
		},
		tugas: []master.PengawasRuang{
			{ID: 1, Tanggal: "2026-12-29", JamMulai: "07:30", JamSelesai: "09:00", RuangID: 1, GuruID: 2, NamaGuru: "Ibu Rina"},
		},
		komposisi: map[uint64][]master.JumlahKelas{
			1: {{KelasID: 10, Nama: "VII A", Tingkat: 7, Jumlah: 15}, {KelasID: 11, Nama: "VIII B", Tingkat: 8, Jumlah: 15}},
			2: {{KelasID: 10, Nama: "VII A", Tingkat: 7, Jumlah: 28}},
		},
	}
	dasbor := &dasborSekolahPalsu{
		dasborPalsu: dasborPalsu{
			status: map[uint64]laporan.StatusUjian{
				1: {Peserta: 60, Mengerjakan: 18, Terkunci: 1, Selesai: 40, BelumMulai: 1, Online: 19, Pelanggaran: 4, JumlahSoal: 30, JumlahKelas: 2, NamaKelas: "VII A, VII B"},
				2: {Peserta: 60, JumlahSoal: 25, JumlahKelas: 2},
			},
			kelas: map[uint64][]laporan.StatusKelas{
				1: {
					{KelasID: 10, NamaKelas: "VII A", Peserta: 30, Selesai: 30},
					{KelasID: 11, NamaKelas: "VII B", Peserta: 30, Selesai: 10, Mengerjakan: 18, Terkunci: 1, BelumMulai: 1},
				},
			},
		},
		ringkas: laporan.RingkasanSekolah{SiswaTotal: 120, SiswaAktif: 120, SiswaLaki: 62, SiswaPerempuan: 58, PelanggaranHariIni: 4},
	}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{
		NamaSekolah:   "MTs Al-Ihsan",
		NPSN:          "20278901",
		Akreditasi:    "A",
		KepalaSekolah: "H. Ridwan, S.Ag.",
		Alamat:        "Jl. Raya Batujajar No. 12",
	})
	deps := halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 2, Nama: "Ibu Rina", Peran: auth.PeranGuru},
		}},
		Sekolah: sek,
		Ujian: &ujianPalsu{daftar: []ujian.Ujian{
			{ID: 1, Judul: "PAS Matematika", MapelID: 1, Mulai: kini.Add(-time.Hour), Selesai: kini.Add(30 * time.Minute)},
			{ID: 2, Judul: "PAS Bahasa Indonesia", MapelID: 2, Mulai: kini.Add(time.Hour), Selesai: kini.Add(2*time.Hour + 30*time.Minute)},
		}},
		Mapel:  &mapelPalsu{daftar: []master.Mapel{{ID: 1, Nama: "Matematika"}, {ID: 2, Nama: "Bahasa Indonesia"}}},
		Kelas:  &kelasPalsu{daftar: []master.Kelas{{ID: 10, Nama: "VII A", Tingkat: 7, JumlahSiswa: 30}, {ID: 11, Nama: "VII B", Tingkat: 7, JumlahSiswa: 30}}},
		Guru:   &guruPalsu{daftar: []master.Guru{{ID: 2, Nama: "Ibu Rina", Aktif: true}, {ID: 3, Nama: "Pak Dedi", Aktif: true}}},
		Siswa:  &siswaPalsu{halaman: master.HalamanSiswa{Total: 120}},
		Ruang:  rp,
		Dasbor: dasbor,
		Jam:    func() time.Time { return kini },
	}
	h := siapkanRouter(t, deps)

	t.Run("HTML beranda admin memuat 7 permintaan lengkap", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		body := rec.Body.String()
		for _, harap := range []string{
			"MTs Al-Ihsan", "20278901", "Akreditasi A", "H. Ridwan, S.Ag.", "Jl. Raya Batujajar No. 12",
			"62 L · 58 P", "58/64 kursi terisi",
			"Perlu tindakan", "1 siswa terkunci",
			"PAS Matematika", "PAS Bahasa Indonesia", "Akan datang hari ini",
			"VII B: 10 dari 30 selesai", "Selesai semua",
			`data-pantau="pelanggaran">4<`,
			"Pengawas ruangan hari ini", "Ruang 01", "Ruang 02", "VII A (15), VIII B (15)", `href="/admin/ruang/1"`, "Ibu Rina", "07.30–09.00", "09.30–11.00",
			`data-url-live="/admin/beranda/data"`,
		} {
			if !strings.Contains(body, harap) {
				t.Fatalf("beranda admin kurang %q", harap)
			}
		}
	})

	t.Run("endpoint live JSON mengembalikan data dinamis dan menolak non-admin", func(t *testing.T) {
		reqGuru := httptest.NewRequest(http.MethodGet, "/admin/beranda/data", nil)
		reqGuru.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		recGuru := httptest.NewRecorder()
		h.ServeHTTP(recGuru, reqGuru)
		if recGuru.Code != http.StatusForbidden {
			t.Fatalf("guru harus 403, dapat %d", recGuru.Code)
		}

		req := httptest.NewRequest(http.MethodGet, "/admin/beranda/data", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control=%q, harap no-store", rec.Header().Get("Cache-Control"))
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("json tidak valid: %v", err)
		}
		if int(out["detik_segar"].(float64)) != 5 {
			t.Fatalf("detik_segar=%v, harap 5 saat ujian berlangsung", out["detik_segar"])
		}
	})

	t.Run("simpan pengawas lewat POST JSON langsung memperbarui matriks dan mendeteksi ganda", func(t *testing.T) {
		payload := `{"tanggal":"2026-12-29","jam_mulai":"07:30","jam_selesai":"09:00","penugasan":{"1":2,"2":2}}`
		req := httptest.NewRequest(http.MethodPost, "/admin/beranda/pengawas", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("simpan pengawas status=%d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"bentrok":true`) {
			t.Fatalf("guru ganda di dua ruang pada slot sama harus ditandai bentrok:\n%s", rec.Body.String())
		}

		// Jam selesai lebih awal ditolak 400.
		reqSalah := httptest.NewRequest(http.MethodPost, "/admin/beranda/pengawas", strings.NewReader(`{"tanggal":"2026-12-29","jam_mulai":"11:00","jam_selesai":"09:00","penugasan":{"1":2}}`))
		reqSalah.Header.Set("Content-Type", "application/json")
		reqSalah.Header.Set("Accept", "application/json")
		reqSalah.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		recSalah := httptest.NewRecorder()
		h.ServeHTTP(recSalah, reqSalah)
		if recSalah.Code != http.StatusBadRequest {
			t.Fatalf("jam terbalik harus 400, dapat %d", recSalah.Code)
		}
	})
}
