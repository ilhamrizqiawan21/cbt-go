package halaman_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

type pengimporPalsu struct {
	hasilPratinjau  master.HasilImpor
	errPratinjau    error
	hasilSimpan     []master.SiswaTerimpor
	hasilSimpanErr  master.HasilImpor
	errSimpan       error
	panggilSimpan   bool
	lastPelakuID    uint64
	lastBarisSimpan []master.BarisImpor
	lastFormat      master.FormatImpor
}

func (p *pengimporPalsu) PratinjauImpor(_ context.Context, baris []master.BarisImpor) (master.HasilImpor, error) {
	if p.errPratinjau != nil {
		return master.HasilImpor{}, p.errPratinjau
	}
	if len(p.hasilPratinjau.Valid) > 0 || len(p.hasilPratinjau.Galat) > 0 {
		return p.hasilPratinjau, nil
	}
	valid := make([]master.SiswaImpor, len(baris))
	for i, b := range baris {
		valid[i] = master.SiswaImpor{
			Baris:     b.Baris,
			NIS:       b.NIS,
			Nama:      b.Nama,
			KelasID:   3,
			NamaKelas: b.Kelas,
			PIN:       b.PIN,
		}
	}
	return master.HasilImpor{Valid: valid}, nil
}

func (p *pengimporPalsu) SimpanImpor(_ context.Context, pelakuID uint64, baris []master.BarisImpor, f master.FormatImpor) ([]master.SiswaTerimpor, master.HasilImpor, error) {
	p.panggilSimpan = true
	p.lastPelakuID = pelakuID
	p.lastBarisSimpan = baris
	p.lastFormat = f
	if p.errSimpan != nil {
		return nil, p.hasilSimpanErr, p.errSimpan
	}
	if len(p.hasilSimpan) > 0 {
		return p.hasilSimpan, master.HasilImpor{}, nil
	}
	out := make([]master.SiswaTerimpor, len(baris))
	for i, b := range baris {
		pin := b.PIN
		if pin == "" {
			pin = "888999"
		}
		out[i] = master.SiswaTerimpor{
			ID:        uint64(i + 1),
			NIS:       b.NIS,
			Nama:      b.Nama,
			NamaKelas: b.Kelas,
			PIN:       pin,
		}
	}
	return out, master.HasilImpor{}, nil
}

func siapkanRouterImpor(t *testing.T, ip *pengimporPalsu, pratinjau halaman.PenyimpanPratinjau, daftarKelas []master.Kelas, sp *siswaPalsu) http.Handler {
	t.Helper()
	if pratinjau == nil {
		pratinjau = halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, time.Now)
	}
	if sp == nil {
		sp = &siswaPalsu{}
	}
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin":  {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
				"tok-admin2": {ID: 78, Nama: "Admin Dua", Peran: auth.PeranAdmin},
				"tok-guru":   {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
				"tok-siswa":  {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			},
		},
		Kelas:     &kelasPalsu{daftar: daftarKelas},
		Siswa:     sp,
		Impor:     ip,
		Pratinjau: pratinjau,
	})
}

func buatMultipartUpload(t *testing.T, namaFile string, isi []byte) (string, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("berkas", namaFile)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(isi); err != nil {
		t.Fatalf("Write file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("Close multipart: %v", err)
	}
	return mw.FormDataContentType(), &buf
}

func reqAdminMultipart(namaFile string, isi []byte, token string, t *testing.T) *http.Request {
	t.Helper()
	ct, buf := buatMultipartUpload(t, namaFile, isi)
	req := httptest.NewRequest(http.MethodPost, "/admin/siswa/impor", buf)
	req.Header.Set("Content-Type", ct)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: token})
	return req
}

func TestImpor_AksesDanTemplate(t *testing.T) {
	ip := &pengimporPalsu{}
	h := siapkanRouterImpor(t, ip, nil, []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}, nil)

	rute := []struct {
		metode, path string
	}{
		{http.MethodGet, "/admin/siswa/impor"},
		{http.MethodGet, "/admin/siswa/impor/template.csv"},
		{http.MethodGet, "/admin/siswa/impor/template.xlsx"},
		{http.MethodPost, "/admin/siswa/impor"},
		{http.MethodPost, "/admin/siswa/impor/simpan"},
	}

	for _, r := range rute {
		t.Run("anon 303 "+r.metode+" "+r.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(r.metode, r.path, nil))
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
				t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
			}
		})
		for _, tok := range []string{"tok-guru", "tok-siswa"} {
			t.Run(tok+" 403 "+r.metode+" "+r.path, func(t *testing.T) {
				req := httptest.NewRequest(r.metode, r.path, nil)
				req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("status=%d, harap 403", rec.Code)
				}
			})
		}
	}

	t.Run("GET /admin/siswa/impor dialihkan ke panel impor di halaman siswa", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/impor", ""))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/siswa?impor=1#impor" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("pesan kedaluwarsa menampilkan form unggah", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/impor?pesan=impor-kedaluwarsa", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{
			"/admin/siswa/impor/template.csv",
			"/admin/siswa/impor/template.xlsx",
			"Maksimal 2000 siswa, 5 MB",
			"pin",
			`name="berkas"`,
		} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})

	t.Run("halaman siswa memuat panel impor di bawah filter dan terbuka dengan ?impor=1", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		body := rec.Body.String()
		for _, wajib := range []string{`id="impor"`, "/admin/siswa/impor/template.xlsx", "/admin/siswa/impor/template.csv", `name="berkas"`, "Maksimal 2000 siswa, 5 MB"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("halaman siswa tidak memuat %q", wajib)
			}
		}
		if strings.Contains(body, `id="impor" open`) {
			t.Fatalf("panel impor harus tertutup secara bawaan")
		}
		if i, j := strings.Index(body, `aria-label="Saring`), strings.Index(body, `id="impor"`); i < 0 && strings.Index(body, `id="f-cari"`) > j {
			t.Fatalf("panel impor harus di bawah filter")
		}
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?impor=1", ""))
		if !strings.Contains(rec.Body.String(), `id="impor" open`) {
			t.Fatalf("?impor=1 harus membuka panel")
		}
	})

	t.Run("tanpa kelas -> form unggah tidak tampil", func(t *testing.T) {
		hKosong := siapkanRouterImpor(t, ip, nil, nil, nil)
		rec := httptest.NewRecorder()
		hKosong.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		if strings.Contains(rec.Body.String(), `name="berkas"`) {
			t.Fatalf("form unggah tidak boleh tampil tanpa kelas")
		}
	})

	t.Run("template CSV dan XLSX", func(t *testing.T) {
		recCSV := httptest.NewRecorder()
		h.ServeHTTP(recCSV, reqAdmin(http.MethodGet, "/admin/siswa/impor/template.csv", ""))
		if recCSV.Code != http.StatusOK {
			t.Fatalf("CSV status=%d", recCSV.Code)
		}
		if ct := recCSV.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
			t.Fatalf("CSV Content-Type=%q", ct)
		}
		if cd := recCSV.Header().Get("Content-Disposition"); cd != `attachment; filename="template-impor-siswa.csv"` {
			t.Fatalf("CSV Content-Disposition=%q", cd)
		}
		if !strings.Contains(recCSV.Body.String(), "nis,nama,kelas,pin") {
			t.Fatalf("CSV tidak diawali header nis,nama,kelas,pin")
		}

		recXLSX := httptest.NewRecorder()
		h.ServeHTTP(recXLSX, reqAdmin(http.MethodGet, "/admin/siswa/impor/template.xlsx", ""))
		if recXLSX.Code != http.StatusOK {
			t.Fatalf("XLSX status=%d", recXLSX.Code)
		}
		if ct := recXLSX.Header().Get("Content-Type"); ct != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
			t.Fatalf("XLSX Content-Type=%q", ct)
		}
		if cd := recXLSX.Header().Get("Content-Disposition"); cd != `attachment; filename="template-impor-siswa.xlsx"` {
			t.Fatalf("XLSX Content-Disposition=%q", cd)
		}
		baris, err := master.BacaImpor(bytes.NewReader(recXLSX.Body.Bytes()), master.FormatXLSX)
		if err != nil || len(baris) != 0 {
			t.Fatalf("BacaImpor template XLSX: baris=%d err=%v", len(baris), err)
		}
	})
}

func TestImpor_UnggahDanPratinjau(t *testing.T) {
	jam := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	pratinjau := halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, func() time.Time { return jam })
	ip := &pengimporPalsu{}
	h := siapkanRouterImpor(t, ip, pratinjau, []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}, nil)

	t.Run("ekstensi .txt -> 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("siswa.txt", []byte("a,b"), "tok-admin", t))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pilih file .csv atau .xlsx.") {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("ukuran > 5 MB -> 413", func(t *testing.T) {
		besar := bytes.Repeat([]byte("a"), master.MaksUkuranImpor+(1<<20)+100)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("besar.csv", besar, "tok-admin", t))
		if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "File lebih dari 5 MB.") {
			t.Fatalf("status=%d", rec.Code)
		}
	})

	t.Run("CSV header salah -> 400 + rincian", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("rusak.csv", []byte("kolom_aneh,nama\n1,Ani\n"), "tok-admin", t))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status=%d, harap 400", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "File tidak bisa dibaca.") {
			t.Fatalf("pesan file tidak bisa dibaca tidak tampil")
		}
	})

	t.Run("CSV bergalat -> 200 tanpa tombol simpan", func(t *testing.T) {
		ip.hasilPratinjau = master.HasilImpor{
			Galat: []master.GalatBaris{{Baris: 2, Kolom: "nis", Pesan: "NIS sudah terdaftar"}},
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("galat.csv", []byte("nis,nama,kelas,pin\n001,Ani,8A,123456\n"), "tok-admin", t))
		ip.hasilPratinjau = master.HasilImpor{}
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "NIS sudah terdaftar") || !strings.Contains(body, "Perbaiki file lalu unggah lagi.") {
			t.Fatalf("tabel galat tidak tampil")
		}
		if strings.Contains(body, "/admin/siswa/impor/simpan") {
			t.Fatalf("tombol simpan tidak boleh tampil saat ada galat")
		}
	})

	t.Run("CSV bersih 150 baris -> maks 100 baris + dan 50 baris lainnya + tanpa PIN di HTML", func(t *testing.T) {
		var csvBuf strings.Builder
		csvBuf.WriteString("nis,nama,kelas,pin\n")
		pinUnik := "739182"
		for i := 1; i <= 150; i++ {
			pin := ""
			if i == 1 {
				pin = pinUnik
			}
			fmt.Fprintf(&csvBuf, "%03d,Siswa %d,8A,%s\n", i, i, pin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("150.csv", []byte(csvBuf.String()), "tok-admin", t))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{
			"Simpan 150 siswa",
			"dan 50 baris lainnya",
			"Dari file",
			"Dibuat otomatis",
			`action="/admin/siswa/impor/simpan"`,
		} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
		if strings.Contains(body, pinUnik) {
			t.Fatalf("PIN mentah dari file tidak boleh muncul di HTML pratinjau")
		}
	})
}

func TestImpor_SimpanDanRuteTidakBentrok(t *testing.T) {
	jam := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	pratinjau := halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, func() time.Time { return jam })
	ip := &pengimporPalsu{}
	sp := &siswaPalsu{}
	h := siapkanRouterImpor(t, ip, pratinjau, []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}, sp)

	t.Run("POST /admin/siswa/impor tidak masuk handler ubah siswa", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdminMultipart("uji.csv", []byte("nis,nama,kelas,pin\n001,Ani,8A,123456\n"), "tok-admin", t))
		if rec.Code != http.StatusOK || sp.panggilUbah {
			t.Fatalf("status=%d panggilUbah=%v", rec.Code, sp.panggilUbah)
		}
	})

	t.Run("simpan sukses no-store, token sekali pakai, dan pelaku lain ditolak", func(t *testing.T) {
		baris := []master.BarisImpor{{Baris: 2, NIS: "001", Nama: "Ani", Kelas: "8A", PIN: "112233"}}
		tok, err := pratinjau.Taruh(77, master.FormatCSV, baris)
		if err != nil {
			t.Fatalf("Taruh: %v", err)
		}

		// Pelaku lain (ID 78) tidak bisa memakai token -> 303 ?pesan=pratinjau-kedaluwarsa, token pemilik tetap ada.
		form := url.Values{}
		form.Set("token", tok)
		reqLain := httptest.NewRequest(http.MethodPost, "/admin/siswa/impor/simpan", strings.NewReader(form.Encode()))
		reqLain.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqLain.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin2"})
		recLain := httptest.NewRecorder()
		h.ServeHTTP(recLain, reqLain)
		if recLain.Code != http.StatusSeeOther || recLain.Header().Get("Location") != "/admin/siswa/impor?pesan=impor-kedaluwarsa" {
			t.Fatalf("pelaku lain status=%d loc=%q", recLain.Code, recLain.Header().Get("Location"))
		}

		// Pemilik (ID 77) simpan -> 200 no-store + PIN tampil di tabel hasil.
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/impor/simpan", form.Encode()))
		if rec.Code != http.StatusOK {
			t.Fatalf("simpan status=%d, harap 200", rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
			t.Fatalf("Cache-Control=%q", cc)
		}
		body := rec.Body.String()
		for _, wajib := range []string{"1 siswa berhasil disimpan", "8A: 1 siswa", "PIN hanya tampil sekali", "001", "Ani", "112233", "Ke daftar siswa"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("hasil tidak memuat %q", wajib)
			}
		}

		// Token dipakai ulang -> 303 ?pesan=pratinjau-kedaluwarsa.
		recUlang := httptest.NewRecorder()
		h.ServeHTTP(recUlang, reqAdmin(http.MethodPost, "/admin/siswa/impor/simpan", form.Encode()))
		if recUlang.Code != http.StatusSeeOther || recUlang.Header().Get("Location") != "/admin/siswa/impor?pesan=impor-kedaluwarsa" {
			t.Fatalf("pakai ulang status=%d loc=%q", recUlang.Code, recUlang.Header().Get("Location"))
		}
	})

	t.Run("ErrImporBerGalat -> 409 dengan galat terbaru tanpa tombol simpan", func(t *testing.T) {
		baris := []master.BarisImpor{{Baris: 2, NIS: "001", Nama: "Ani", Kelas: "8A"}}
		tok, _ := pratinjau.Taruh(77, master.FormatCSV, baris)
		ip.errSimpan = master.ErrImporBerGalat
		ip.hasilSimpanErr = master.HasilImpor{
			Galat: []master.GalatBaris{{Baris: 2, Kolom: "nis", Pesan: "NIS baru saja dipakai"}},
		}

		form := url.Values{}
		form.Set("token", tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/impor/simpan", form.Encode()))
		ip.errSimpan = nil
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "NIS baru saja dipakai") || strings.Contains(body, "/admin/siswa/impor/simpan") {
			t.Fatalf("tampilan 409 tidak sesuai")
		}
	})
}
