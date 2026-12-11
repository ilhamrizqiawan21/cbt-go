package halaman_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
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

type siswaPalsu struct {
	halaman         master.HalamanSiswa
	errDaftar       error
	ambil           map[uint64]master.Siswa
	errAmbil        error
	pinBaru         string
	errBuat         error
	errUbah         error
	pinReset        string
	errReset        error
	errHapus        error
	massalHasil     master.HasilAksiMassal
	errMassal       error
	daftarKelas     []master.Kelas
	daftarFilter    []master.FilterSiswa
	panggilBuat     bool
	panggilUbah     bool
	panggilReset    bool
	panggilHapus    bool
	panggilMassal   bool
	lastPelakuID    uint64
	lastID          uint64
	lastMasukan     master.MasukanSiswa
	lastAktif       bool
	lastMassalIDs   []uint64
	lastMassalAksi  string
	lastMassalKelas uint64
}

func (s *siswaPalsu) DaftarSiswa(_ context.Context, f master.FilterSiswa) (master.HalamanSiswa, error) {
	s.daftarFilter = append(s.daftarFilter, f)
	return s.halaman, s.errDaftar
}

func (s *siswaPalsu) AmbilSiswa(_ context.Context, id uint64) (master.Siswa, error) {
	if s.errAmbil != nil {
		return master.Siswa{}, s.errAmbil
	}
	if v, ok := s.ambil[id]; ok {
		return v, nil
	}
	return master.Siswa{}, master.ErrSiswaTidakAda
}

func (s *siswaPalsu) BuatSiswa(_ context.Context, pelakuID uint64, m master.MasukanSiswa) (master.Siswa, string, error) {
	s.panggilBuat = true
	s.lastPelakuID = pelakuID
	s.lastMasukan = m
	if s.errBuat != nil {
		return master.Siswa{}, "", s.errBuat
	}
	pin := s.pinBaru
	if pin == "" {
		pin = "654321"
	}
	return master.Siswa{ID: 101, NIS: m.NIS, Nama: m.Nama, KelasID: m.KelasID, Aktif: true}, pin, nil
}

func (s *siswaPalsu) UbahSiswa(_ context.Context, pelakuID, id uint64, m master.MasukanSiswa, aktif bool) (master.Siswa, error) {
	s.panggilUbah = true
	s.lastPelakuID = pelakuID
	s.lastID = id
	s.lastMasukan = m
	s.lastAktif = aktif
	if s.errUbah != nil {
		return master.Siswa{}, s.errUbah
	}
	return master.Siswa{ID: id, NIS: m.NIS, Nama: m.Nama, KelasID: m.KelasID, Aktif: aktif}, nil
}

func (s *siswaPalsu) ResetPIN(_ context.Context, pelakuID, id uint64) (string, error) {
	s.panggilReset = true
	s.lastPelakuID = pelakuID
	s.lastID = id
	if s.errReset != nil {
		return "", s.errReset
	}
	if s.pinReset == "" {
		return "987654", nil
	}
	return s.pinReset, nil
}

func (s *siswaPalsu) HapusSiswa(_ context.Context, pelakuID, id uint64) error {
	s.panggilHapus = true
	s.lastPelakuID = pelakuID
	s.lastID = id
	return s.errHapus
}

func (s *siswaPalsu) AksiMassalSiswa(_ context.Context, _ uint64, ids []uint64, aksi string, kelasID uint64) (master.HasilAksiMassal, error) {
	s.panggilMassal = true
	s.lastMassalIDs = append([]uint64(nil), ids...)
	s.lastMassalAksi = aksi
	s.lastMassalKelas = kelasID
	return s.massalHasil, s.errMassal
}

func siapkanRouterSiswa(t *testing.T, sp *siswaPalsu, log *slog.Logger) http.Handler {
	t.Helper()
	daftarKelas := sp.daftarKelas
	if daftarKelas == nil {
		daftarKelas = []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}
	}
	return siapkanRouter(t, halaman.Deps{
		Log: log,
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
				"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
			},
		},
		Kelas: &kelasPalsu{daftar: daftarKelas},
		Siswa: sp,
	})
}

func TestSiswa_AksesDanEscape(t *testing.T) {
	sp := &siswaPalsu{
		halaman: master.HalamanSiswa{
			Total: 1,
			Siswa: []master.Siswa{{ID: 1, NIS: "<b>01</b>", Nama: "<script>Nabila</script>", KelasID: 3, NamaKelas: "8A", Aktif: true}},
		},
	}
	h := siapkanRouterSiswa(t, sp, nil)

	t.Run("tanpa login 303", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/siswa", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("guru 403 HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/siswa", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("status=%d ct=%q", rec.Code, rec.Header().Get("Content-Type"))
		}
	})

	t.Run("admin 200 dengan escape", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "<script>Nabila</script>") || strings.Contains(body, "<b>01</b>") {
			t.Fatal("XSS tidak di-escape")
		}
		if !strings.Contains(body, "&lt;script&gt;Nabila&lt;/script&gt;") || !strings.Contains(body, "&lt;b&gt;01&lt;/b&gt;") {
			t.Fatal("teks ter-escape tidak ditemukan")
		}
	})
}

func TestSiswa_AksiMassalDanPINSekaliTampil(t *testing.T) {
	sp := &siswaPalsu{
		halaman: master.HalamanSiswa{
			Total: 2,
			Siswa: []master.Siswa{
				{ID: 11, NIS: "N11", Nama: "Satu", KelasID: 3, NamaKelas: "8A", Aktif: true},
				{ID: 12, NIS: "N12", Nama: "Dua", KelasID: 3, NamaKelas: "8A", Aktif: true},
			},
		},
		massalHasil: master.HasilAksiMassal{Siswa: []master.SiswaTerimpor{
			{ID: 11, NIS: "N11", Nama: "Satu", NamaKelas: "8A", PIN: "123456"},
			{ID: 12, NIS: "N12", Nama: "Dua", NamaKelas: "8A", PIN: "654321"},
		}},
	}
	h := siapkanRouterSiswa(t, sp, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status=%d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"data-aksi-massal-semua", "data-aksi-massal-pilih", "Pindah kelas", "dlg-siswa-massal", "/js/siswa.js"} {
		if !strings.Contains(body, want) {
			t.Fatalf("GET tidak memuat %q", want)
		}
	}

	form := url.Values{
		"siswa_id": {"11", "12"},
		"aksi":     {master.AksiSiswaResetPIN},
		"f_hal":    {"1"},
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/massal", form.Encode()))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("POST reset status=%d cache=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if !sp.panggilMassal || sp.lastMassalAksi != master.AksiSiswaResetPIN || len(sp.lastMassalIDs) != 2 {
		t.Fatalf("panggilan massal tidak sesuai: called=%v ids=%v aksi=%q", sp.panggilMassal, sp.lastMassalIDs, sp.lastMassalAksi)
	}
	body = rec.Body.String()
	if !strings.Contains(body, "123456") || !strings.Contains(body, "654321") {
		t.Fatal("PIN hasil reset tidak tampil")
	}
	if strings.Count(body, `class="kartu-login"`) != 2 || !strings.Contains(body, `js/kartu.js`) {
		t.Fatal("hasil reset belum memakai komponen kartu login")
	}
	if strings.Contains(rec.Header().Get("Location"), "123456") {
		t.Fatal("PIN bocor ke Location")
	}
}

func TestSiswa_AksiMassalMemetakanGalatDanMempertahankanPilihan(t *testing.T) {
	kasus := []struct {
		nama   string
		err    error
		status int
		pesan  string
	}{
		{"input", master.ErrAksiMassalInput, http.StatusBadRequest, "Periksa pilihan dan aksi siswa."},
		{"kelas tidak ada", master.ErrKelasTidakAda, http.StatusNotFound, "Kelas tujuan tidak ditemukan."},
		{"sesi siswa", &master.SiswaMassalSedangUjianError{Nama: "Dua"}, http.StatusConflict, "Dua sedang ujian. Selesaikan ujiannya dulu."},
	}
	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			sp := &siswaPalsu{
				halaman: master.HalamanSiswa{Total: 2, Siswa: []master.Siswa{
					{ID: 11, NIS: "N11", Nama: "Satu", KelasID: 3, NamaKelas: "8A", Aktif: true},
					{ID: 12, NIS: "N12", Nama: "Dua", KelasID: 3, NamaKelas: "8A", Aktif: true},
				}},
				errMassal: tc.err,
			}
			h := siapkanRouterSiswa(t, sp, nil)
			form := url.Values{"siswa_id": {"11", "12"}, "aksi": {master.AksiSiswaNonaktifkan}, "f_hal": {"1"}}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/massal", form.Encode()))
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.pesan) {
				t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
			}
			if tc.nama == "sesi siswa" && strings.Contains(rec.Body.String(), "master:") {
				t.Fatal("detail galat domain bocor ke halaman")
			}
			if !strings.Contains(rec.Body.String(), `value="11"`) || !strings.Contains(rec.Body.String(), `value="12"`) {
				t.Fatal("pilihan siswa hilang setelah galat")
			}
		})
	}
}

func TestSiswa_FilterDanPaginasi(t *testing.T) {
	t.Run("filter diteruskan dan dinormalisasi", func(t *testing.T) {
		sp := &siswaPalsu{halaman: master.HalamanSiswa{Total: 132}}
		h := siapkanRouterSiswa(t, sp, nil)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?cari=nab&kelas=3&hal=2", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		if len(sp.daftarFilter) == 0 || sp.daftarFilter[0] != (master.FilterSiswa{KelasID: 3, Cari: "nab", Halaman: 2}) {
			t.Fatalf("filter tidak sesuai: %+v", sp.daftarFilter)
		}

		sp.daftarFilter = nil
		rec2 := httptest.NewRecorder()
		h.ServeHTTP(rec2, reqAdmin(http.MethodGet, "/admin/siswa?kelas=x&hal=-1", ""))
		if rec2.Code != http.StatusOK {
			t.Fatalf("status=%d", rec2.Code)
		}
		if sp.daftarFilter[0] != (master.FilterSiswa{KelasID: 0, Cari: "", Halaman: 1}) {
			t.Fatalf("normalisasi kelas=x/hal=-1 gagal: %+v", sp.daftarFilter[0])
		}
	})

	t.Run("hal melebihi jumlah halaman mundur ke halaman terakhir", func(t *testing.T) {
		sp := &siswaPalsu{halaman: master.HalamanSiswa{Total: 132}}
		h := siapkanRouterSiswa(t, sp, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?hal=99", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		terakhir := sp.daftarFilter[len(sp.daftarFilter)-1]
		if terakhir.Halaman != 3 {
			t.Fatalf("halaman terakhir = %d, harap 3", terakhir.Halaman)
		}
	})

	t.Run("cari 101 rune -> 400 tanpa meneruskan cari", func(t *testing.T) {
		sp := &siswaPalsu{}
		h := siapkanRouterSiswa(t, sp, nil)
		cari101 := strings.Repeat("a", 101)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?cari="+cari101, ""))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status=%d, harap 400", rec.Code)
		}
		for _, f := range sp.daftarFilter {
			if f.Cari == cari101 {
				t.Fatal("DaftarSiswa tidak boleh menerima cari > 100 rune")
			}
		}
	})

	t.Run("nomor urut global dan aria paginasi", func(t *testing.T) {
		baris := make([]master.Siswa, 50)
		for i := range baris {
			baris[i] = master.Siswa{ID: uint64(51 + i), NIS: fmt.Sprintf("2026%03d", 51+i), Nama: fmt.Sprintf("Siswa %d", 51+i), NamaKelas: "8A", Aktif: true}
		}
		sp := &siswaPalsu{halaman: master.HalamanSiswa{Total: 132, Siswa: baris}}
		h := siapkanRouterSiswa(t, sp, nil)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?hal=2", ""))
		body := rec.Body.String()
		if !strings.Contains(body, `data-label="No">51</td>`) || !strings.Contains(body, "Menampilkan 51-100 dari 132 siswa") {
			t.Fatalf("penomoran atau ringkasan paginasi salah")
		}
		if !strings.Contains(body, `aria-label="Halaman"`) || !strings.Contains(body, `aria-current="page"`) {
			t.Fatalf("atribut aria paginasi hilang")
		}

		// Halaman pertama -> sebelumnya aria-disabled
		rec1 := httptest.NewRecorder()
		h.ServeHTTP(rec1, reqAdmin(http.MethodGet, "/admin/siswa?hal=1", ""))
		if !strings.Contains(rec1.Body.String(), `aria-label="Halaman sebelumnya" aria-disabled="true"`) {
			t.Fatalf("tombol sebelumnya harus aria-disabled di halaman 1")
		}
	})
}

func TestSiswa_StateKosongDanTanpaKelas(t *testing.T) {
	t.Run("kosong tanpa filter dengan kelas", func(t *testing.T) {
		h := siapkanRouterSiswa(t, &siswaPalsu{}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		if !strings.Contains(rec.Body.String(), "Belum ada siswa.") {
			t.Fatalf("teks kosong tanpa filter tidak ditemukan")
		}
	})

	t.Run("kosong dengan filter", func(t *testing.T) {
		h := siapkanRouterSiswa(t, &siswaPalsu{}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?cari=zzz", ""))
		body := rec.Body.String()
		if !strings.Contains(body, "Tidak ada siswa yang cocok") {
			t.Fatalf("teks kosong dengan filter tidak ditemukan")
		}
	})

	t.Run("tanpa kelas -> Buat kelas dulu", func(t *testing.T) {
		h := siapkanRouterSiswa(t, &siswaPalsu{daftarKelas: []master.Kelas{}}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		body := rec.Body.String()
		if !strings.Contains(body, "Buat kelas dulu") || !strings.Contains(body, `/admin/kelas?tambah=1`) {
			t.Fatalf("tautan Buat kelas dulu tidak ditemukan")
		}
	})
}

func TestSiswa_TambahSuksesDanDialogPIN(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, nil))
	sp := &siswaPalsu{pinBaru: "482910"}
	h := siapkanRouterSiswa(t, sp, log)

	form := url.Values{
		"nis": {"2026001"}, "nama": {"Nabila"}, "kelas_id": {"3"}, "pin": {""},
		"f_cari": {"nab"}, "f_kelas": {"3"}, "f_hal": {"2"},
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa", form.Encode()))

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, harap 200", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control=%q, harap no-store", rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("Location") != "" {
		t.Fatalf("tidak boleh redirect: Location=%q", rec.Header().Get("Location"))
	}
	if sp.lastMasukan.PIN != "" {
		t.Fatalf("PIN kosong harus diteruskan kosong, dapat %q", sp.lastMasukan.PIN)
	}
	body := rec.Body.String()
	if strings.Count(body, "482910") != 1 {
		t.Fatalf("PIN tiruan harus muncul tepat 1x di body, muncul %d kali", strings.Count(body, "482910"))
	}
	if !strings.Contains(body, `name="f_cari" value="nab"`) {
		t.Fatalf("filter hidden tidak dipertahankan di render")
	}
	if strings.Contains(logBuf.String(), "482910") {
		t.Fatal("PIN bocor ke log")
	}
}

func TestSiswa_TambahValidasiDanKonflik(t *testing.T) {
	for _, tc := range []struct {
		nama, nis, namaSiswa, kelasID, pin, wantErr string
	}{
		{"NIS spasi", "a b", "Nabila", "3", "", "NIS 1-32 karakter"},
		{"Nama 151 rune", "202601", strings.Repeat("é", 151), "3", "", "Nama wajib diisi, maksimal 150 karakter."},
		{"Kelas kosong", "202601", "Nabila", "", "", "Pilih kelas."},
		{"Kelas tak ada", "202601", "Nabila", "999", "", "Pilih kelas."},
		{"PIN huruf", "202601", "Nabila", "3", "12a456", "PIN harus 6 angka."},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			sp := &siswaPalsu{}
			h := siapkanRouterSiswa(t, sp, nil)
			form := url.Values{"nis": {tc.nis}, "nama": {tc.namaSiswa}, "kelas_id": {tc.kelasID}, "pin": {tc.pin}}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa", form.Encode()))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d, harap 400", rec.Code)
			}
			if sp.panggilBuat {
				t.Fatal("BuatSiswa tidak boleh dipanggil")
			}
			if !strings.Contains(rec.Body.String(), tc.wantErr) {
				t.Fatalf("galat %q tidak ditemukan", tc.wantErr)
			}
		})
	}

	t.Run("ErrNISDipakai -> 409", func(t *testing.T) {
		sp := &siswaPalsu{errBuat: master.ErrNISDipakai}
		h := siapkanRouterSiswa(t, sp, nil)
		form := url.Values{"nis": {"202601"}, "nama": {"Nabila"}, "kelas_id": {"3"}}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa", form.Encode()))
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
	})
}

func TestSiswa_UbahDanFilterRedirect(t *testing.T) {
	sp := &siswaPalsu{}
	h := siapkanRouterSiswa(t, sp, nil)

	// Checkbox aktif hilang -> false
	form := url.Values{
		"nis": {"202601"}, "nama": {"Nabila"}, "kelas_id": {"3"},
		"f_cari": {"nab"}, "f_kelas": {"3"}, "f_hal": {"2"},
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/5", form.Encode()))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status=%d, harap 303", rec.Code)
	}
	if sp.lastAktif {
		t.Fatal("aktif harus false bila checkbox tidak dikirim")
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "cari=nab") || !strings.Contains(loc, "kelas=3") || !strings.Contains(loc, "hal=2") || !strings.Contains(loc, "pesan=siswa-diubah") {
		t.Fatalf("Location tidak mempertahankan filter: %q", loc)
	}

	// Checkbox aktif=1 -> true, filter liar dibersihkan
	form2 := url.Values{
		"nis": {"202601"}, "nama": {"Nabila"}, "kelas_id": {"3"}, "aktif": {"1"},
		"f_kelas": {"<script>"}, "f_hal": {"-5"},
	}
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, reqAdmin(http.MethodPost, "/admin/siswa/5", form2.Encode()))
	if !sp.lastAktif {
		t.Fatal("aktif harus true bila aktif=1")
	}
	loc2 := rec2.Header().Get("Location")
	if strings.Contains(loc2, "script") {
		t.Fatalf("filter liar terbawa ke Location: %q", loc2)
	}
}

func TestSiswa_ResetPIN(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, nil))
	sp := &siswaPalsu{
		ambil:    map[uint64]master.Siswa{5: {ID: 5, NIS: "202605", Nama: "Rafi", KelasID: 3}},
		pinReset: "778899",
	}
	h := siapkanRouterSiswa(t, sp, log)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/5/reset-pin", ""))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d cc=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	body := rec.Body.String()
	if !strings.Contains(body, "778899") || !strings.Contains(body, "keluar dari perangkat") {
		t.Fatalf("isi dialog reset PIN tidak lengkap")
	}
	if strings.Contains(logBuf.String(), "778899") {
		t.Fatal("PIN reset bocor ke log")
	}

	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, reqAdmin(http.MethodPost, "/admin/siswa/999/reset-pin", ""))
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("id tidak ada status=%d, harap 404", rec404.Code)
	}
}

func TestSiswa_Hapus(t *testing.T) {
	t.Run("sukses 303", func(t *testing.T) {
		sp := &siswaPalsu{}
		h := siapkanRouterSiswa(t, sp, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/5/hapus", "f_cari=ab&f_kelas=3&f_hal=1"))
		if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "pesan=siswa-dihapus") {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("ErrSiswaPunyaSesi -> 409", func(t *testing.T) {
		sp := &siswaPalsu{
			ambil:    map[uint64]master.Siswa{5: {ID: 5, NIS: "202605", Nama: "Rafi", KelasID: 3}},
			errHapus: master.ErrSiswaPunyaSesi,
		}
		h := siapkanRouterSiswa(t, sp, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/5/hapus", ""))
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Nonaktifkan saja lewat Ubah") {
			t.Fatalf("pesan ErrSiswaPunyaSesi tidak ditemukan")
		}
	})
}

func TestSiswa_Log500DanCSRF(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, nil))
	sp := &siswaPalsu{errDaftar: errors.New("db_rahasia_500")}
	h := siapkanRouterSiswa(t, sp, log)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, harap 500", rec.Code)
	}
	if !strings.Contains(logBuf.String(), "db_rahasia_500") {
		t.Fatal("galat 500 tidak dicatat ke logger")
	}

	reqCSRF := reqAdmin(http.MethodPost, "/admin/siswa", "nis=1&nama=a&kelas_id=3")
	reqCSRF.Header.Set("Sec-Fetch-Site", "cross-site")
	recCSRF := httptest.NewRecorder()
	h.ServeHTTP(recCSRF, reqCSRF)
	if recCSRF.Code != http.StatusForbidden {
		t.Fatalf("CSRF status=%d, harap 403", recCSRF.Code)
	}
}

func TestSiswa_DialogOpenTanpaJS(t *testing.T) {
	h := siapkanRouterSiswa(t, &siswaPalsu{}, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa?tambah=1", ""))
	if !strings.Contains(rec.Body.String(), `open data-buka-otomatis`) {
		t.Fatal("dialog ?tambah=1 siswa harus memiliki atribut open")
	}
}

func TestSiswaResetPIN_MembukaKunciLogin(t *testing.T) {
	pembatas := auth.BaruPembatasMasuk(time.Now)
	sp := &siswaPalsu{
		ambil:    map[uint64]master.Siswa{5: {ID: 5, NIS: "202605", Nama: "Rafi", KelasID: 3}},
		pinReset: "778899",
	}
	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
			},
		},
		Pembatas: pembatas,
		Kelas:    &kelasPalsu{daftar: []master.Kelas{{ID: 3, Nama: "9A", Tingkat: 9}}},
		Siswa:    sp,
	})

	kunciNIS := func(nis string) {
		for i := 0; i < auth.MaksGagalAkun; i++ {
			_, _ = auth.MasukSiswaTerbatas(context.Background(), nil, nil, pembatas, auth.MasukSiswaInput{
				NIS: nis,
				PIN: "salah",
				IP:  "10.0.0.5",
			})
		}
		_, err := auth.MasukSiswaTerbatas(context.Background(), nil, nil, pembatas, auth.MasukSiswaInput{
			NIS: nis,
			PIN: "salah",
			IP:  "10.0.0.5",
		})
		var gt *auth.GalatTunggu
		if !errors.As(err, &gt) {
			t.Fatalf("NIS %s seharusnya terkunci, got %v", nis, err)
		}
	}

	kunciNIS("202605")
	kunciNIS("202606")

	// Reset PIN gagal (siswa tidak ada -> 404) tidak boleh membuka kunci NIS lain.
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, reqAdmin(http.MethodPost, "/admin/siswa/999/reset-pin", ""))
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("status=%d, harap 404", rec404.Code)
	}
	_, err202606 := auth.MasukSiswaTerbatas(context.Background(), nil, nil, pembatas, auth.MasukSiswaInput{
		NIS: "202606",
		PIN: "salah",
		IP:  "10.0.0.5",
	})
	var gt *auth.GalatTunggu
	if !errors.As(err202606, &gt) {
		t.Fatalf("NIS 202606 seharusnya tetap terkunci setelah reset 404")
	}

	// Reset PIN sukses membuka kunci NIS 202605.
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqAdmin(http.MethodPost, "/admin/siswa/5/reset-pin", ""))
	if recOK.Code != http.StatusOK {
		t.Fatalf("reset PIN status=%d, harap 200", recOK.Code)
	}

	_, err202605 := auth.MasukSiswaTerbatas(context.Background(), nil, nil, pembatas, auth.MasukSiswaInput{
		NIS: "202605",
		PIN: "salah",
		IP:  "10.0.0.5",
	})
	if errors.As(err202605, &gt) {
		t.Fatalf("NIS 202605 seharusnya sudah terbuka setelah reset PIN, masih GalatTunggu")
	}
}
