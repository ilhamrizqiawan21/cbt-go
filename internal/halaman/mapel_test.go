package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

type mapelPalsu struct {
	daftar        []master.Mapel
	errDaftar     error
	ambil         map[uint64]master.Mapel
	errAmbil      error
	pengampuSemua map[uint64][]master.Pengampu
	errPengampu   error
	guruMapel     map[uint64][]uint64
	mapelGuru     map[uint64][]uint64
	errGuruMapel  error
	errBuat       error
	errUbah       error
	errHapus      error
	errAturGuru   error
	panggilBuat   bool
	panggilUbah   bool
	panggilHapus  bool
	panggilAtur   bool
	lastPelakuID  uint64
	lastID        uint64
	lastKode      string
	lastNama      string
	lastGuruIDs   []uint64
	panggilanAtur int
}

func (m *mapelPalsu) Daftar(_ context.Context) ([]master.Mapel, error) {
	return m.daftar, m.errDaftar
}

func (m *mapelPalsu) Ambil(_ context.Context, id uint64) (master.Mapel, error) {
	if m.errAmbil != nil {
		return master.Mapel{}, m.errAmbil
	}
	if v, ok := m.ambil[id]; ok {
		return v, nil
	}
	return master.Mapel{}, master.ErrMapelTidakAda
}

func (m *mapelPalsu) Buat(_ context.Context, pelakuID uint64, kode, nama string) (master.Mapel, error) {
	m.panggilBuat = true
	m.lastPelakuID = pelakuID
	m.lastKode = kode
	m.lastNama = nama
	if m.errBuat != nil {
		return master.Mapel{}, m.errBuat
	}
	return master.Mapel{ID: 50, Kode: strings.ToUpper(strings.TrimSpace(kode)), Nama: strings.TrimSpace(nama)}, nil
}

func (m *mapelPalsu) Ubah(_ context.Context, pelakuID, id uint64, kode, nama string) (master.Mapel, error) {
	m.panggilUbah = true
	m.lastPelakuID = pelakuID
	m.lastID = id
	m.lastKode = kode
	m.lastNama = nama
	if m.errUbah != nil {
		return master.Mapel{}, m.errUbah
	}
	return master.Mapel{ID: id, Kode: strings.ToUpper(strings.TrimSpace(kode)), Nama: strings.TrimSpace(nama)}, nil
}

func (m *mapelPalsu) Hapus(_ context.Context, pelakuID, id uint64) error {
	m.panggilHapus = true
	m.lastPelakuID = pelakuID
	m.lastID = id
	return m.errHapus
}

func (m *mapelPalsu) AturGuru(_ context.Context, pelakuID, mapelID uint64, guruIDs []uint64) error {
	m.panggilAtur = true
	m.panggilanAtur++
	m.lastPelakuID = pelakuID
	m.lastID = mapelID
	m.lastGuruIDs = slices.Clone(guruIDs)
	return m.errAturGuru
}

func (m *mapelPalsu) GuruMapel(_ context.Context, mapelID uint64) ([]uint64, error) {
	if m.errGuruMapel != nil {
		return nil, m.errGuruMapel
	}
	if ids, ok := m.guruMapel[mapelID]; ok {
		return ids, nil
	}
	return []uint64{}, nil
}

func (m *mapelPalsu) PengampuSemua(_ context.Context) (map[uint64][]master.Pengampu, error) {
	if m.errPengampu != nil {
		return nil, m.errPengampu
	}
	if m.pengampuSemua == nil {
		return map[uint64][]master.Pengampu{}, nil
	}
	return m.pengampuSemua, nil
}

func siapkanRouterMapel(t *testing.T, mp *mapelPalsu, gp *guruPalsu) http.Handler {
	t.Helper()
	if gp == nil {
		gp = &guruPalsu{}
	}
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
				"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
				"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			},
		},
		Mapel: mp,
		Guru:  gp,
	})
}

func TestMapel_AksesDanDaftar(t *testing.T) {
	mp := &mapelPalsu{}
	h := siapkanRouterMapel(t, mp, nil)

	t.Run("tanpa login 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/mapel", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	for _, tc := range []struct {
		nama, token string
	}{
		{"guru 403", "tok-guru"},
		{"siswa 403", "tok-siswa"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/mapel", nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.token})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status=%d, harap 403", rec.Code)
			}
		})
	}

	t.Run("daftar kosong 200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{"Belum ada mapel", "Tambah mapel", "Data master"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})

	t.Run("daftar dengan pengampu, nonaktif, dan belum ada", func(t *testing.T) {
		mp.daftar = []master.Mapel{
			{ID: 1, Kode: "MTK", Nama: "Matematika"},
			{ID: 2, Kode: "BIO", Nama: "Biologi"},
		}
		mp.pengampuSemua = map[uint64][]master.Pengampu{
			1: {
				{ID: 10, Nama: "Ani", Aktif: true},
				{ID: 11, Nama: "Budi", Aktif: false},
			},
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{"Kode", "Nama mapel", "Guru pengampu", "Ani, Budi (nonaktif)", "Belum ada"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})
}

func TestMapel_BuatUbahHapus(t *testing.T) {
	mp := &mapelPalsu{
		ambil: map[uint64]master.Mapel{
			5: {ID: 5, Kode: "MTK", Nama: "Matematika"},
		},
	}
	h := siapkanRouterMapel(t, mp, nil)

	t.Run("buat sukses 303 pesan=mapel-dibuat", func(t *testing.T) {
		form := url.Values{}
		form.Set("kode", "B-IND")
		form.Set("nama", "Bahasa Indonesia")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel", form.Encode()))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/mapel?pesan=mapel-dibuat" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("galat inline buat dengan nilai dipertahankan", func(t *testing.T) {
		kasus := []struct {
			kode, nama, harap string
		}{
			{"MT K", "Matematika", "Kode 1-20 karakter: huruf besar, angka, atau tanda hubung."},
			{"MTK", "", "Nama wajib diisi, maksimal 100 karakter."},
		}
		for _, tc := range kasus {
			form := url.Values{}
			form.Set("kode", tc.kode)
			form.Set("nama", tc.nama)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel", form.Encode()))
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status=%d, harap 422", rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tc.harap) {
				t.Fatalf("body tidak memuat %q", tc.harap)
			}
			if tc.kode != "" && !strings.Contains(body, tc.kode) {
				t.Fatalf("nilai kode %q harus dipertahankan", tc.kode)
			}
		}

		mp.errBuat = master.ErrKodeMapelDipakai
		form := url.Values{}
		form.Set("kode", "MTK")
		form.Set("nama", "Matematika")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel", form.Encode()))
		mp.errBuat = nil
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Kode sudah dipakai mapel lain.") {
			t.Fatalf("pesan konflik kode tidak tampil")
		}
	})

	t.Run("ubah sukses 303 pesan=mapel-diubah", func(t *testing.T) {
		form := url.Values{}
		form.Set("kode", "MTK2")
		form.Set("nama", "Matematika Lanjut")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5", form.Encode()))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/mapel?pesan=mapel-diubah" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("hapus dipakai -> 409 dan hapus sukses -> 303", func(t *testing.T) {
		mp.errHapus = master.ErrMapelDipakai
		rec409 := httptest.NewRecorder()
		h.ServeHTTP(rec409, reqAdmin(http.MethodPost, "/admin/mapel/5/hapus", ""))
		if rec409.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec409.Code)
		}
		if !strings.Contains(rec409.Body.String(), "Mapel ini sudah dipakai ujian, jadi tidak bisa dihapus.") {
			t.Fatalf("pesan 409 tidak sesuai")
		}

		mp.errHapus = nil
		rec303 := httptest.NewRecorder()
		h.ServeHTTP(rec303, reqAdmin(http.MethodPost, "/admin/mapel/5/hapus", ""))
		if rec303.Code != http.StatusSeeOther || rec303.Header().Get("Location") != "/admin/mapel?pesan=mapel-dihapus" {
			t.Fatalf("status=%d loc=%q", rec303.Code, rec303.Header().Get("Location"))
		}
	})
}

func TestMapel_DialogGuru(t *testing.T) {
	mp := &mapelPalsu{
		ambil: map[uint64]master.Mapel{
			5: {ID: 5, Kode: "MTK", Nama: "Matematika"},
		},
		guruMapel: map[uint64][]uint64{
			5: {10, 12},
		},
		pengampuSemua: map[uint64][]master.Pengampu{
			5: {
				{ID: 10, Nama: "Ani", Aktif: true},
				{ID: 12, Nama: "Budi Nonaktif", Aktif: false},
			},
		},
	}
	gp := &guruPalsu{
		daftar: []master.Guru{
			{ID: 10, Username: "ani", Nama: "Ani", Aktif: true},
			{ID: 11, Username: "citra", Nama: "Citra", Aktif: true},
			{ID: 12, Username: "budi", Nama: "Budi Nonaktif", Aktif: false},
		},
	}
	h := siapkanRouterMapel(t, mp, gp)

	t.Run("hanya guru aktif jadi checkbox, centang sesuai, teks nonaktif", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel?guru=5", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{
			"Atur guru Matematika",
			`value="10"`,
			`value="11"`,
			"Guru nonaktif berikut akan dilepas saat disimpan: Budi Nonaktif",
			"Simpan pengampu",
		} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
		if strings.Contains(body, `name="guru_id" value="12"`) {
			t.Fatalf("guru nonaktif tidak boleh jadi checkbox")
		}
	})

	t.Run("tanpa guru aktif -> tautan tambah guru tanpa tombol simpan", func(t *testing.T) {
		gpKosong := &guruPalsu{daftar: []master.Guru{{ID: 12, Username: "budi", Nama: "Budi Nonaktif", Aktif: false}}}
		h2 := siapkanRouterMapel(t, mp, gpKosong)
		rec := httptest.NewRecorder()
		h2.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel?guru=5", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Belum ada guru aktif.") || !strings.Contains(body, "/admin/guru?tambah=1") {
			t.Fatalf("body tidak memuat ajakan tambah guru")
		}
		if strings.Contains(body, "Simpan pengampu") {
			t.Fatalf("tombol simpan tidak boleh dirender saat tidak ada guru aktif")
		}
	})

	t.Run("?guru= id tidak ada -> 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel?guru=999", ""))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d, harap 404", rec.Code)
		}
	})
}

func TestMapel_PostGuru(t *testing.T) {
	mp := &mapelPalsu{
		ambil: map[uint64]master.Mapel{
			5: {ID: 5, Kode: "MTK", Nama: "Matematika"},
		},
	}
	gp := &guruPalsu{
		daftar: []master.Guru{
			{ID: 10, Username: "ani", Nama: "Ani", Aktif: true},
			{ID: 11, Username: "citra", Nama: "Citra", Aktif: true},
		},
	}
	h := siapkanRouterMapel(t, mp, gp)

	t.Run("id dikirim sampai ke AturGuru + 303", func(t *testing.T) {
		form := url.Values{}
		form.Add("guru_id", "10")
		form.Add("guru_id", "11")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5/guru", form.Encode()))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/mapel?pesan=mapel-guru-diatur" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
		if !slices.Equal(mp.lastGuruIDs, []uint64{10, 11}) {
			t.Fatalf("guruIDs = %v, harap [10 11]", mp.lastGuruIDs)
		}
	})

	t.Run("nol centang -> AturGuru irisan kosong", func(t *testing.T) {
		mp.lastGuruIDs = []uint64{99}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5/guru", ""))
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status=%d, harap 303", rec.Code)
		}
		if len(mp.lastGuruIDs) != 0 {
			t.Fatalf("guruIDs = %v, harap kosong", mp.lastGuruIDs)
		}
	})

	t.Run("guru_id tidak sah / > 500 -> 400 tanpa memanggil AturGuru", func(t *testing.T) {
		for _, val := range []string{"abc", "0"} {
			sebelum := mp.panggilanAtur
			form := url.Values{}
			form.Add("guru_id", "10")
			form.Add("guru_id", val)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5/guru", form.Encode()))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("guru_id=%q status=%d, harap 400", val, rec.Code)
			}
			if mp.panggilanAtur != sebelum {
				t.Fatalf("AturGuru tidak boleh dipanggil pada guru_id=%q", val)
			}
		}

		sebelum := mp.panggilanAtur
		form := url.Values{}
		for i := 1; i <= 501; i++ {
			form.Add("guru_id", strconv.Itoa(i))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5/guru", form.Encode()))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("501 nilai status=%d, harap 400", rec.Code)
		}
		if mp.panggilanAtur != sebelum {
			t.Fatalf("AturGuru tidak boleh dipanggil pada 501 nilai")
		}
	})

	t.Run("ErrBukanGuru -> 409 + galat + dialog dengan data terbaru", func(t *testing.T) {
		mp.errAturGuru = master.ErrBukanGuru
		form := url.Values{}
		form.Add("guru_id", "10")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/5/guru", form.Encode()))
		mp.errAturGuru = nil
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Daftar guru berubah. Periksa lagi lalu simpan.") || !strings.Contains(body, "Atur guru Matematika") {
			t.Fatalf("galat 409 dialog guru tidak tampil")
		}
	})
}

func (m *mapelPalsu) MapelGuru(_ context.Context, guruID uint64) ([]uint64, error) {
	return m.mapelGuru[guruID], nil
}

func TestProfilGuru_MapelDiampu(t *testing.T) {
	mp := &mapelPalsu{
		daftar:    []master.Mapel{{ID: 1, Kode: "MTK", Nama: "Matematika <b>", KKM: 75}, {ID: 2, Kode: "IPA", Nama: "IPA", KKM: 70}},
		mapelGuru: map[uint64][]uint64{88: {1}},
	}
	h := siapkanRouterMapel(t, mp, nil)
	rec := jalankanEssay(h, reqToken("GET", "/guru/profil", "", "tok-guru"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	b := rec.Body.String()
	if !strings.Contains(b, "Matematika &lt;b&gt;") || !strings.Contains(b, "KKM 75") || strings.Contains(b, "KKM 70") {
		t.Errorf("hanya mapel yang diampu, ter-escape, dengan KKM")
	}
	mp.mapelGuru = nil
	b = jalankanEssay(h, reqToken("GET", "/guru/profil", "", "tok-guru")).Body.String()
	if !strings.Contains(b, "Belum ada mapel yang ditugaskan") {
		t.Errorf("keadaan kosong tidak tampil")
	}
	mp.errDaftar = errors.New("db mati")
	b = jalankanEssay(h, reqToken("GET", "/guru/profil", "", "tok-guru")).Body.String()
	if !strings.Contains(b, "belum bisa dimuat") {
		t.Errorf("keadaan galat tidak tampil")
	}
}

type profilPalsu struct {
	nama, nip string
	err       error
	dipanggil int
}

func (p *profilPalsu) AmbilGuru(_ context.Context, id uint64) (master.Guru, error) {
	return master.Guru{ID: id, Nama: p.nama, NIP: p.nip}, nil
}

func (p *profilPalsu) UbahProfilGuru(_ context.Context, id uint64, nama, nip string) (master.Guru, error) {
	p.dipanggil++
	if p.err != nil {
		return master.Guru{}, p.err
	}
	p.nama, p.nip = nama, nip
	return master.Guru{ID: id, Nama: nama, NIP: nip}, nil
}

func TestProfilGuru_UbahNamaDanNIP(t *testing.T) {
	pp := &profilPalsu{nama: "Guru Uji", nip: "198506122005012003"}
	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-guru": {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru}}},
		Mapel:     &mapelPalsu{},
		Profil:    pp,
	})
	b := jalankanEssay(h, reqToken("GET", "/guru/profil", "", "tok-guru")).Body.String()
	if !strings.Contains(b, `value="198506122005012003"`) || !strings.Contains(b, "NIP / NUPTK / NPK") {
		t.Errorf("formulir terisi nilai sekarang")
	}

	rec := jalankanEssay(h, reqToken("POST", "/guru/profil", "nama=+Ani+Lestari%2C+S.Pd+&nip=3456+7890", "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/profil?pesan=disimpan" {
		t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if pp.nama != "Ani Lestari, S.Pd" || pp.nip != "3456 7890" {
		t.Errorf("tersimpan nama=%q nip=%q", pp.nama, pp.nip)
	}

	pp.dipanggil = 0
	rec = jalankanEssay(h, reqToken("POST", "/guru/profil", "nama=&nip=12", "tok-guru"))
	b = rec.Body.String()
	if rec.Code != http.StatusBadRequest || pp.dipanggil != 0 || !strings.Contains(b, "Nama wajib diisi") || !strings.Contains(b, "Isi 5 sampai 32 karakter") {
		t.Errorf("galat inline: status=%d dipanggil=%d", rec.Code, pp.dipanggil)
	}

	pp.err = errors.New("db mati")
	rec = jalankanEssay(h, reqToken("POST", "/guru/profil", "nama=Ani&nip=", "tok-guru"))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "belum tersimpan") {
		t.Errorf("galat server: status=%d", rec.Code)
	}
}
