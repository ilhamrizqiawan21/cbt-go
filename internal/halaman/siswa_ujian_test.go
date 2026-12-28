package halaman_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/perangkat"
	"cbt-go/internal/sesi"
)

type ujianSiswaPalsu struct {
	daftar    []sesi.UjianSiswa
	errDaftar error
	ambil     map[uint64]sesi.UjianSiswa
	errAmbil  error
}

func (u *ujianSiswaPalsu) DaftarUjianSiswa(_ context.Context, _ uint64) ([]sesi.UjianSiswa, error) {
	return u.daftar, u.errDaftar
}

func (u *ujianSiswaPalsu) AmbilUjianSiswa(_ context.Context, _, ujianID uint64) (sesi.UjianSiswa, error) {
	if u.errAmbil != nil {
		return sesi.UjianSiswa{}, u.errAmbil
	}
	if v, ok := u.ambil[ujianID]; ok {
		return v, nil
	}
	return sesi.UjianSiswa{}, sesi.ErrBukanPeserta
}

type pemulaiPalsu struct {
	info      sesi.Info
	err       error
	lastPer   sesi.Perangkat
	lastUjian uint64
	lastToken string
}

func (p *pemulaiPalsu) Mulai(_ context.Context, per sesi.Perangkat, ujianID uint64, token string) (sesi.Info, error) {
	p.lastPer = per
	p.lastUjian = ujianID
	p.lastToken = token
	return p.info, p.err
}

func siapkanRouterSiswaUjian(t *testing.T, us halaman.PembacaUjianSiswa, pm sesi.Pemulai, jenis string) http.Handler {
	t.Helper()
	wib := time.FixedZone("WIB", 7*3600)
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-siswa": pelakuSiswaTes(jenis),
				"tok-admin": {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
			},
		},
		UjianSiswa: us,
		Pemulai:    pm,
		Jam:        func() time.Time { return time.Date(2026, 12, 8, 8, 0, 0, 0, wib) },
	})
}

// pelakuSiswaTes: "hp" = HP lewat APK sekolah (EB-03), "hp-browser" = HP tanpa APK,
// selain itu Jenis apa adanya.
func pelakuSiswaTes(jenis string) auth.Pelaku {
	p := auth.Pelaku{ID: 10, Nama: "Nabila", Peran: auth.PeranSiswa, DeviceHash: "hash-dev", Jenis: jenis}
	switch jenis {
	case "hp":
		p.Aplikasi = perangkat.VersiAPKMinimal
	case "hp-browser":
		p.Jenis = "hp"
	}
	return p
}

func reqSiswa(method, target, body string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
	return req
}

func TestSiswaBeranda(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	mulai := time.Date(2026, 12, 8, 7, 30, 0, 0, wib)
	selesai := time.Date(2026, 12, 8, 9, 0, 0, 0, wib)

	t.Run("akses", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{}, &pemulaiPalsu{}, "hp")
		recAnon := httptest.NewRecorder()
		h.ServeHTTP(recAnon, httptest.NewRequest(http.MethodGet, "/siswa", nil))
		if recAnon.Code != http.StatusSeeOther || recAnon.Header().Get("Location") != "/siswa/login" {
			t.Fatalf("anon status=%d loc=%q", recAnon.Code, recAnon.Header().Get("Location"))
		}

		reqStaf := httptest.NewRequest(http.MethodGet, "/siswa", nil)
		reqStaf.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		recStaf := httptest.NewRecorder()
		h.ServeHTTP(recStaf, reqStaf)
		if recStaf.Code != http.StatusForbidden || !strings.Contains(recStaf.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("staf status=%d", recStaf.Code)
		}
	})

	t.Run("aksi per status dan jendela + escape", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{
			daftar: []sesi.UjianSiswa{
				{UjianID: 1, Judul: "<script>U1</script>", Mapel: "MTK", JumlahSoal: 40, DurasiMenit: 90, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaTerbuka},
				{UjianID: 2, Judul: "U2", Mapel: "IPA", JumlahSoal: 20, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaTerbuka, SesiID: 55, StatusSesi: sesi.StatusSedangUjian},
				{UjianID: 3, Judul: "U3", Mapel: "IPS", JumlahSoal: 20, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaDitutup, SesiID: 56, StatusSesi: sesi.StatusSelesai},
				{UjianID: 4, Judul: "U4", Mapel: "BIN", JumlahSoal: 20, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaBelumDibuka},
				{UjianID: 5, Judul: "U5", Mapel: "BIG", JumlahSoal: 20, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaDitutup},
			},
		}, &pemulaiPalsu{}, "hp")

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "<script>U1</script>") || !strings.Contains(body, "&lt;script&gt;U1&lt;/script&gt;") {
			t.Fatal("judul ujian tidak di-escape")
		}
		for _, want := range []string{
			`href="/siswa/ujian/1"`, "Buka ujian",
			`href="/siswa/sesi/55"`, "Lanjutkan",
			"Jawaban terkirim",
			"Dibuka pukul 07.30",
			"Sudah ditutup",
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("beranda tidak memuat %q", want)
			}
		}
	})

	t.Run("ujian hari lain dipisah dan menyebut harinya", func(t *testing.T) {
		buat := func(id uint64, tambahHari int) sesi.UjianSiswa {
			return sesi.UjianSiswa{UjianID: id, Judul: fmt.Sprintf("U%d", id), Mapel: "MTK", JumlahSoal: 5, DurasiMenit: 60,
				Mulai: mulai.AddDate(0, 0, tambahHari), Selesai: selesai.AddDate(0, 0, tambahHari), Jendela: sesi.JendelaBelumDibuka}
		}
		ambil := func(daftar ...sesi.UjianSiswa) string {
			h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{daftar: daftar}, &pemulaiPalsu{}, "hp")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa", ""))
			return rec.Body.String()
		}
		body := ambil(buat(1, 0), buat(2, 1), buat(3, 3))
		for _, mau := range []string{"Ujian hari ini", "Ujian berikutnya", "Dibuka pukul 07.30", "Dibuka besok pukul 07.30", "Dibuka Jumat pukul 07.30", "Rabu, 9 Des 2026 · 07.30–09.00"} {
			if !strings.Contains(body, mau) {
				t.Errorf("beranda tanpa %q", mau)
			}
		}
		if i := strings.Index(body, "Ujian berikutnya"); i < strings.Index(body, ">U1<") || i > strings.Index(body, ">U2<") {
			t.Error("ujian besok tidak berada di bawah judul Ujian berikutnya")
		}
		if strings.Contains(ambil(buat(1, 0)), "Ujian berikutnya") {
			t.Error("judul Ujian berikutnya tampil tanpa isi")
		}
		if b := ambil(buat(2, 1)); !strings.Contains(b, "Tidak ada ujian hari ini.") {
			t.Error("hari tanpa ujian tidak dijelaskan")
		}
	})

	t.Run("kosong", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{}, &pemulaiPalsu{}, "hp")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa", ""))
		if !strings.Contains(rec.Body.String(), "Belum ada ujian untuk mapel ini di kelasmu hari ini.") {
			t.Fatal("teks kosong tidak ditemukan")
		}
	})
}

func TestSiswaKonfirmasi(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	mulai := time.Date(2026, 12, 8, 7, 30, 0, 0, wib)
	selesai := time.Date(2026, 12, 8, 9, 0, 0, 0, wib)

	t.Run("sedang_ujian redirect ke /siswa/sesi/{sesi}", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{
			ambil: map[uint64]sesi.UjianSiswa{
				1: {UjianID: 1, SesiID: 77, StatusSesi: sesi.StatusSedangUjian},
			},
		}, &pemulaiPalsu{}, "hp")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/sesi/77" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("selesai -> halaman terkirim tanpa nilai", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, &ujianSiswaPalsu{
			ambil: map[uint64]sesi.UjianSiswa{
				1: {UjianID: 1, Judul: "PAS", SesiID: 77, StatusSesi: sesi.StatusSelesai},
			},
		}, &pemulaiPalsu{}, "hp")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Jawaban terkirim") || strings.Contains(body, "nilai_akhir") || strings.Contains(body, "Nilai:") {
			t.Fatalf("halaman terkirim salah atau memuat nilai: %s", body)
		}
	})

	t.Run("teks perangkat hp vs laptop + token + belum_dibuka disabled", func(t *testing.T) {
		us := &ujianSiswaPalsu{
			ambil: map[uint64]sesi.UjianSiswa{
				1: {UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaTerbuka, PerluToken: true, BatasPelanggaran: 3},
				2: {UjianID: 2, Judul: "PAS 2", JumlahSoal: 20, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, Jendela: sesi.JendelaBelumDibuka, PerluToken: false, BatasPelanggaran: 5},
			},
		}
		hHP := siapkanRouterSiswaUjian(t, us, &pemulaiPalsu{}, "hp")
		recHP := httptest.NewRecorder()
		hHP.ServeHTTP(recHP, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		bHP := recHP.Body.String()
		if !strings.Contains(bHP, "Perangkat terdeteksi: HP dengan aplikasi ujian sekolah.") || !strings.Contains(bHP, "3 kali mengunci ujian") || !strings.Contains(bHP, "PIN keluar") || !strings.Contains(bHP, "Token dari pengawas") {
			t.Fatalf("konfirmasi HP tidak sesuai: %s", bHP)
		}

		hLap := siapkanRouterSiswaUjian(t, us, &pemulaiPalsu{}, "laptop")
		recLap := httptest.NewRecorder()
		hLap.ServeHTTP(recLap, reqSiswa(http.MethodGet, "/siswa/ujian/2", ""))
		bLap := recLap.Body.String()
		if !strings.Contains(bLap, "Perangkat terdeteksi: laptop.") || !strings.Contains(bLap, "5 kali") || strings.Contains(bLap, "Token dari pengawas") || !strings.Contains(bLap, "disabled") {
			t.Fatalf("konfirmasi laptop/belum_dibuka tidak sesuai: %s", bLap)
		}
	})
}

func TestSiswaMulai(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	us := &ujianSiswaPalsu{
		ambil: map[uint64]sesi.UjianSiswa{
			1: {
				UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90,
				Mulai: time.Date(2026, 12, 8, 7, 30, 0, 0, wib), Selesai: time.Date(2026, 12, 8, 9, 0, 0, 0, wib),
				Jendela: sesi.JendelaTerbuka, PerluToken: true, BatasPelanggaran: 3,
			},
		},
	}

	t.Run("sukses 303 + Perangkat dari pelaku + token ter-trim", func(t *testing.T) {
		pm := &pemulaiPalsu{info: sesi.Info{SesiID: 88}}
		h := siapkanRouterSiswaUjian(t, us, pm, "hp")
		form := url.Values{"token": {"  KX7Q2  "}, "siswa_id": {"999"}}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", form.Encode()))

		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/sesi/88" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
		if pm.lastPer.SiswaID != 10 || pm.lastPer.DeviceHash != "hash-dev" || pm.lastPer.Jenis != "hp" || pm.lastToken != "KX7Q2" {
			t.Fatalf("argumen Mulai salah: per=%+v token=%q", pm.lastPer, pm.lastToken)
		}
	})

	for _, tc := range []struct {
		nama   string
		err    error
		status int
		teks   string
		retry  string
	}{
		{"ErrTokenUjianSalah", sesi.ErrTokenUjianSalah, http.StatusForbidden, "Token salah. Tanyakan token ke pengawas ruangan.", ""},
		{"GalatTunggu", &sesi.GalatTunggu{Sisa: 59*time.Second + 10*time.Millisecond}, http.StatusTooManyRequests, "Terlalu banyak token salah. Coba lagi dalam 60 detik.", "60"},
		{"ErrDiLuarJadwal", sesi.ErrDiLuarJadwal, http.StatusForbidden, "Ujian ini belum dibuka atau sudah ditutup.", ""},
		{"ErrBelumAdaSoal", sesi.ErrBelumAdaSoal, http.StatusConflict, "Soal ujian ini belum siap. Beri tahu pengawas ruangan.", ""},
		{"ErrTokenLama", sesi.ErrTokenLama, http.StatusConflict, "Ujian ini sedang dikerjakan di perangkat lain. Masuk ulang di perangkat ini untuk melanjutkan di sini.", ""},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			pm := &pemulaiPalsu{err: tc.err}
			h := siapkanRouterSiswaUjian(t, us, pm, "hp")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token=SALAH99"))
			if rec.Code != tc.status {
				t.Fatalf("status=%d, harap %d", rec.Code, tc.status)
			}
			if tc.retry != "" && rec.Header().Get("Retry-After") != tc.retry {
				t.Fatalf("Retry-After=%q, harap %q", rec.Header().Get("Retry-After"), tc.retry)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tc.teks) {
				t.Fatalf("teks %q tidak ditemukan di HTML", tc.teks)
			}
			if strings.Contains(body, "SALAH99") {
				t.Fatal("token salah tidak boleh diisi ulang di HTML")
			}
		})
	}

	t.Run("ErrSudahSelesai -> 303 /siswa/ujian/1", func(t *testing.T) {
		pm := &pemulaiPalsu{err: sesi.ErrSudahSelesai}
		h := siapkanRouterSiswaUjian(t, us, pm, "hp")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", ""))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/ujian/1" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("ErrBukanPeserta -> 404", func(t *testing.T) {
		pm := &pemulaiPalsu{err: sesi.ErrBukanPeserta}
		h := siapkanRouterSiswaUjian(t, us, pm, "hp")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", ""))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d, harap 404", rec.Code)
		}
	})

	t.Run("CSRF cross-site mulai -> 403", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, us, &pemulaiPalsu{}, "hp")
		req := reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token=ABC")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
	})
}

// EB-03 (G-123): HP wajib APK sekolah. HP tanpa penanda ditolak di konfirmasi, mulai, dan
// halaman sesi; laptop tidak terpengaruh.
func TestSiswa_HPWajibAplikasi(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	us := &ujianSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{
		1: {UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90, Mulai: time.Date(2026, 12, 8, 7, 30, 0, 0, wib), Selesai: time.Date(2026, 12, 8, 9, 0, 0, 0, wib), Jendela: sesi.JendelaTerbuka, BatasPelanggaran: 3},
	}}

	t.Run("konfirmasi HP browser -> 403 halaman wajib aplikasi", func(t *testing.T) {
		h := siapkanRouterSiswaUjian(t, us, &pemulaiPalsu{}, "hp-browser")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		b := rec.Body.String()
		if rec.Code != http.StatusForbidden || !strings.Contains(b, "Gunakan aplikasi ujian sekolah") || !strings.Contains(b, `href="/unduh/aplikasi"`) || strings.Contains(b, "/siswa/ujian/1/mulai") {
			t.Fatalf("status=%d body=%s", rec.Code, b)
		}
	})

	t.Run("mulai HP browser -> 403 tanpa memanggil Mulai", func(t *testing.T) {
		pm := &pemulaiPalsu{}
		h := siapkanRouterSiswaUjian(t, us, pm, "hp-browser")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token="))
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Gunakan aplikasi ujian sekolah") {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		if pm.lastUjian != 0 {
			t.Fatal("Mulai dipanggil untuk HP tanpa aplikasi")
		}
	})

	t.Run("laptop dan HP lewat aplikasi tetap boleh", func(t *testing.T) {
		for _, jenis := range []string{"laptop", "hp"} {
			h := siapkanRouterSiswaUjian(t, us, &pemulaiPalsu{}, jenis)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/siswa/ujian/1/mulai") {
				t.Fatalf("%s: status=%d", jenis, rec.Code)
			}
		}
	})
}

// EB-07 (G-127): mode wajib. Setiap siswa butuh sesi login yang lolos bukti APK asli;
// laptop/"situs desktop" dan HP dengan UA APK palsu tertolak. Sesi dari APK yang belum
// terbukti mendapat halaman pemeriksaan (bukti.js), bukan tautan unduh saja.
func TestSiswa_WajibBuktiAplikasi(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	us := &ujianSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{
		1: {UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90, Mulai: time.Date(2026, 12, 8, 7, 30, 0, 0, wib), Selesai: time.Date(2026, 12, 8, 9, 0, 0, 0, wib), Jendela: sesi.JendelaTerbuka, BatasPelanggaran: 3},
	}}
	router := func(p auth.Pelaku, pm sesi.Pemulai) http.Handler {
		return siapkanRouter(t, halaman.Deps{
			Penyimpan:          &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-siswa": p}},
			UjianSiswa:         us,
			Pemulai:            pm,
			Jam:                func() time.Time { return time.Date(2026, 12, 8, 8, 0, 0, 0, wib) },
			WajibBuktiAplikasi: true,
		})
	}
	laptop := pelakuSiswaTes("laptop")
	apkBelum := pelakuSiswaTes("hp")
	apkSudah := pelakuSiswaTes("hp")
	apkSudah.AplikasiTerverifikasi = true

	t.Run("laptop ditolak dengan tautan unduh", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router(laptop, &pemulaiPalsu{}).ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		b := rec.Body.String()
		if rec.Code != http.StatusForbidden || !strings.Contains(b, "Gunakan aplikasi ujian sekolah") || strings.Contains(b, "bukti.js") {
			t.Fatalf("status=%d body=%s", rec.Code, b)
		}
	})

	t.Run("APK belum terbukti -> halaman pemeriksaan, Mulai tidak dipanggil", func(t *testing.T) {
		pm := &pemulaiPalsu{}
		for _, req := range []*http.Request{
			reqSiswa(http.MethodGet, "/siswa/ujian/1", ""),
			reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token="),
			reqSiswa(http.MethodGet, "/siswa/sesi/5", ""),
		} {
			rec := httptest.NewRecorder()
			router(apkBelum, pm).ServeHTTP(rec, req)
			b := rec.Body.String()
			if rec.Code != http.StatusForbidden || !strings.Contains(b, "Memeriksa aplikasi ujian") || !strings.Contains(b, "js/bukti.js") || !strings.Contains(b, "data-bukti") {
				t.Fatalf("%s %s: status=%d body=%s", req.Method, req.URL.Path, rec.Code, b)
			}
		}
		if pm.lastUjian != 0 {
			t.Fatal("Mulai dipanggil untuk sesi belum terbukti")
		}
	})

	t.Run("APK terbukti boleh mulai", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router(apkSudah, &pemulaiPalsu{}).ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/siswa/ujian/1/mulai") {
			t.Fatalf("status=%d", rec.Code)
		}
	})
}

// G-142: BUKTI_APLIKASI=bebas. Browser apa pun (HP maupun laptop) di alamat biasa boleh
// konfirmasi dan mulai tanpa APK; APK sekolah versi lama tetap diminta memperbarui.
func TestSiswa_BebasAplikasi(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	us := &ujianSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{
		1: {UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90, Mulai: time.Date(2026, 12, 8, 7, 30, 0, 0, wib), Selesai: time.Date(2026, 12, 8, 9, 0, 0, 0, wib), Jendela: sesi.JendelaTerbuka, BatasPelanggaran: 3},
	}}
	router := func(p auth.Pelaku, pm sesi.Pemulai) http.Handler {
		return siapkanRouter(t, halaman.Deps{
			Penyimpan:     &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-siswa": p}},
			UjianSiswa:    us,
			Pemulai:       pm,
			Jam:           func() time.Time { return time.Date(2026, 12, 8, 8, 0, 0, 0, wib) },
			BebasAplikasi: true,
		})
	}
	for _, jenis := range []string{"laptop", "hp-browser", "hp"} {
		rec := httptest.NewRecorder()
		router(pelakuSiswaTes(jenis), &pemulaiPalsu{}).ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/siswa/ujian/1/mulai") {
			t.Fatalf("%s konfirmasi: status=%d", jenis, rec.Code)
		}
		pm := &pemulaiPalsu{}
		router(pelakuSiswaTes(jenis), pm).ServeHTTP(httptest.NewRecorder(), reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token="))
		if pm.lastUjian != 1 {
			t.Fatalf("%s: Mulai tidak dipanggil", jenis)
		}
	}
	lama := pelakuSiswaTes("hp")
	lama.Aplikasi = "0.0.1"
	rec := httptest.NewRecorder()
	router(lama, &pemulaiPalsu{}).ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Perbarui aplikasi ujian") {
		t.Fatalf("APK lama: status=%d", rec.Code)
	}
}

// G-135: di alamat khusus laptop, browser laptop boleh ujian tanpa APK walau mode wajib.
// HP tetap ditolak, dan sesi yang sama ditolak lagi di alamat biasa.
func TestSiswa_AlamatLaptop(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	us := &ujianSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{
		1: {UjianID: 1, Judul: "PAS", JumlahSoal: 40, DurasiMenit: 90, Mulai: time.Date(2026, 12, 8, 7, 30, 0, 0, wib), Selesai: time.Date(2026, 12, 8, 9, 0, 0, 0, wib), Jendela: sesi.JendelaTerbuka, BatasPelanggaran: 3},
	}}
	kirim := func(jenis string, alamatLaptop bool, pm sesi.Pemulai, req *http.Request) *httptest.ResponseRecorder {
		h := siapkanRouter(t, halaman.Deps{
			Penyimpan:          &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-siswa": pelakuSiswaTes(jenis)}},
			UjianSiswa:         us,
			Pemulai:            pm,
			Jam:                func() time.Time { return time.Date(2026, 12, 8, 8, 0, 0, 0, wib) },
			WajibBuktiAplikasi: true,
		})
		if alamatLaptop {
			h = perangkat.TandaiAlamatLaptop(h)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := kirim("laptop", true, &pemulaiPalsu{}, reqSiswa(http.MethodGet, "/siswa/ujian/1", "")); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/siswa/ujian/1/mulai") {
		t.Fatalf("laptop di alamat laptop: status=%d", rec.Code)
	}
	pm := &pemulaiPalsu{}
	if kirim("laptop", true, pm, reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token=")); pm.lastUjian != 1 {
		t.Fatal("Mulai tidak dipanggil untuk laptop di alamat laptop")
	}
	for _, k := range []struct {
		jenis        string
		alamatLaptop bool
	}{{"laptop", false}, {"hp-browser", true}, {"hp-browser", false}, {"hp", true}} {
		for _, req := range []*http.Request{
			reqSiswa(http.MethodGet, "/siswa/ujian/1", ""),
			reqSiswa(http.MethodPost, "/siswa/ujian/1/mulai", "token="),
			reqSiswa(http.MethodGet, "/siswa/sesi/5", ""),
		} {
			pm := &pemulaiPalsu{}
			if rec := kirim(k.jenis, k.alamatLaptop, pm, req); rec.Code != http.StatusForbidden || pm.lastUjian != 0 {
				t.Fatalf("%s alamatLaptop=%v %s %s: status=%d mulai=%d", k.jenis, k.alamatLaptop, req.Method, req.URL.Path, rec.Code, pm.lastUjian)
			}
		}
	}
}
