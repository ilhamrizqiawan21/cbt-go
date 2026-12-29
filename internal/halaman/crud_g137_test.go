package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/sesi"
)

// indukPalsu memenuhi pengelola tahun ajaran dan akun admin yang dipasang lewat Deps.Pengaturan.
type indukPalsu struct {
	pengaturanPalsu
	tahun     []master.TahunAjaran
	admin     []master.Admin
	err       error
	dipanggil string
	id        uint64
}

func (p *indukPalsu) DaftarTahunAjaran(context.Context) ([]master.TahunAjaran, error) {
	return p.tahun, nil
}
func (p *indukPalsu) BuatTahunAjaran(context.Context, uint64, string, string, bool) (master.TahunAjaran, error) {
	p.dipanggil = "buat"
	return master.TahunAjaran{}, p.err
}
func (p *indukPalsu) UbahTahunAjaran(_ context.Context, _, id uint64, _, _ string) (master.TahunAjaran, error) {
	p.dipanggil, p.id = "ubah", id
	return master.TahunAjaran{}, p.err
}
func (p *indukPalsu) HapusTahunAjaran(_ context.Context, _, id uint64) error {
	p.dipanggil, p.id = "hapus", id
	return p.err
}
func (p *indukPalsu) AktifkanTahunAjaran(context.Context, uint64, uint64) (master.TahunAjaran, error) {
	return master.TahunAjaran{}, p.err
}
func (p *indukPalsu) PetakanRombel(context.Context, uint64, []master.PetaRombel) (master.HasilPetaRombel, error) {
	return master.HasilPetaRombel{}, p.err
}
func (p *indukPalsu) DaftarAdmin(context.Context) ([]master.Admin, error) { return p.admin, nil }
func (p *indukPalsu) BuatAdmin(context.Context, uint64, master.MasukanAdmin) (master.Admin, string, error) {
	return master.Admin{}, "", p.err
}
func (p *indukPalsu) UbahAdmin(context.Context, uint64, uint64, master.MasukanAdmin) error {
	return p.err
}
func (p *indukPalsu) AturAktifAdmin(context.Context, uint64, uint64, bool) error { return p.err }
func (p *indukPalsu) ResetSandiAdmin(context.Context, uint64, uint64) (string, error) {
	return "", p.err
}

func depsStaf() halaman.Deps {
	return halaman.Deps{Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
		"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
		"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
	}}}
}

func kirimAdmin(h http.Handler, tuju string, isi url.Values) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, tuju, isi.Encode()))
	return rec
}

// cekGalatForm memastikan jawaban 4xx berupa halaman yang sama dengan pesan dan isian dipertahankan.
func cekGalatForm(t *testing.T, rec *httptest.ResponseRecorder, status int, memuat ...string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status=%d, harap %d", rec.Code, status)
	}
	for _, s := range memuat {
		if !strings.Contains(rec.Body.String(), s) {
			t.Errorf("body tidak memuat %q", s)
		}
	}
}

func TestTahunAjaran_GalatDiFormulir(t *testing.T) {
	p := &indukPalsu{tahun: []master.TahunAjaran{{ID: 4, Nama: "2026/2027", Semester: "ganjil", Aktif: true}, {ID: 5, Nama: "2027/2028", Semester: "genap"}}}
	d := depsStaf()
	d.Pengaturan, d.Kelas = p, &kelasPalsu{}
	h := siapkanRouter(t, d)

	p.err = master.ErrTahunAjaranAda
	cekGalatForm(t, kirimAdmin(h, "/admin/tahun-ajaran", url.Values{"aksi": {"buat"}, "nama": {"2029/2030"}, "semester": {"genap"}, "aktif": {"1"}}),
		http.StatusConflict, "sudah ada", `value="2029/2030"`, `value="genap" selected`, "data-buka-otomatis")
	p.err = master.ErrInputTahunAjaran
	cekGalatForm(t, kirimAdmin(h, "/admin/tahun-ajaran", url.Values{"aksi": {"buat"}, "nama": {"2030/2035"}, "semester": {"ganjil"}}),
		http.StatusBadRequest, "2026/2027", `value="2030/2035"`, `aria-invalid="true"`)
	p.err = master.ErrTahunAjaranAda
	cekGalatForm(t, kirimAdmin(h, "/admin/tahun-ajaran/5", url.Values{"nama": {"2026/2027"}, "semester": {"ganjil"}}),
		http.StatusConflict, "Ubah tahun ajaran", `action="/admin/tahun-ajaran/5"`)
	p.err = master.ErrTahunAjaranDipakai
	cekGalatForm(t, kirimAdmin(h, "/admin/tahun-ajaran/5/hapus", nil), http.StatusConflict, "sudah dipakai ujian", "2027/2028")
	p.err = master.ErrTahunAjaranAktif
	cekGalatForm(t, kirimAdmin(h, "/admin/tahun-ajaran/4/hapus", nil), http.StatusConflict, "sedang aktif")
	p.err = master.ErrTahunAjaranTidakAda
	if rec := kirimAdmin(h, "/admin/tahun-ajaran/9/hapus", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("hapus asing=%d", rec.Code)
	}
	p.err = nil
	if rec := kirimAdmin(h, "/admin/tahun-ajaran/5/hapus", nil); rec.Code != http.StatusSeeOther || p.dipanggil != "hapus" || p.id != 5 {
		t.Fatalf("hapus sukses=%d %s %d", rec.Code, p.dipanggil, p.id)
	}
	if rec := kirimAdmin(h, "/admin/tahun-ajaran/5", url.Values{"nama": {"2027/2028"}, "semester": {"ganjil"}}); rec.Code != http.StatusSeeOther || p.dipanggil != "ubah" {
		t.Fatalf("ubah sukses=%d %s", rec.Code, p.dipanggil)
	}
}

func TestAkunAdmin_GalatDiFormulir(t *testing.T) {
	p := &indukPalsu{admin: []master.Admin{{ID: 77, Nama: "Admin Uji", Username: "admin", Aktif: true}, {ID: 78, Nama: "Kedua", Username: "kedua", Aktif: true}}}
	d := depsStaf()
	d.Pengaturan = p
	h := siapkanRouter(t, d)

	p.err = master.ErrUsernameDipakai
	cekGalatForm(t, kirimAdmin(h, "/admin/akun", url.Values{"aksi": {"buat"}, "nama": {"Baru"}, "username": {"kedua"}}),
		http.StatusConflict, "Nama pengguna sudah dipakai", `value="Baru"`, "data-buka-otomatis")
	cekGalatForm(t, kirimAdmin(h, "/admin/akun", url.Values{"aksi": {"ubah"}, "admin_id": {"78"}, "nama": {"Kedua X"}, "username": {"admin"}}),
		http.StatusConflict, "Nama pengguna sudah dipakai", `value="Kedua X"`, `id="dlg-admin-ubah-78" open data-buka-otomatis`)
	p.err = master.ErrInputAdmin
	cekGalatForm(t, kirimAdmin(h, "/admin/akun", url.Values{"aksi": {"buat"}, "nama": {"Baru"}, "username": {"A B"}}),
		http.StatusBadRequest, "3-64 karakter", `value="A B"`)
	p.err = master.ErrAdminTerakhir
	cekGalatForm(t, kirimAdmin(h, "/admin/akun", url.Values{"aksi": {"nonaktif"}, "admin_id": {"78"}}), http.StatusConflict, "admin aktif terakhir", `role="alert"`)
	p.err = master.ErrAdminDiriSendiri
	cekGalatForm(t, kirimAdmin(h, "/admin/akun", url.Values{"aksi": {"reset"}, "admin_id": {"77"}}), http.StatusConflict, "akun Anda sendiri")
}

type monitorLengkapPalsu struct {
	monitorHalamanPalsu
	errAksi error
	susulan []sesi.Susulan
}

func (m *monitorLengkapPalsu) DaftarSusulan(context.Context, auth.Pelaku, uint64) ([]sesi.Susulan, error) {
	return m.susulan, nil
}
func (m *monitorLengkapPalsu) Jadwalkan(context.Context, auth.Pelaku, sesi.JadwalSusulan) (int, error) {
	return 0, m.errAksi
}
func (m *monitorLengkapPalsu) BatalkanSusulan(context.Context, auth.Pelaku, uint64, uint64) error {
	return m.errAksi
}
func (m *monitorLengkapPalsu) ResetSesi(context.Context, auth.Pelaku, uint64, uint64) (sesi.ResetHasil, error) {
	return sesi.ResetHasil{}, m.errAksi
}
func (m *monitorLengkapPalsu) Umumkan(context.Context, auth.Pelaku, uint64, string) (uint64, error) {
	return 0, m.errAksi
}

func TestSusulan_GalatDiFormulir(t *testing.T) {
	jam := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	m := &monitorLengkapPalsu{susulan: []sesi.Susulan{{SiswaID: 6, Nama: "Nadia", NIS: "1", Kelas: "7A", Mulai: &jam, Selesai: &jam}}}
	m.out = sesi.Monitor{UjianID: 3, Judul: "Ujian IPA"}
	d := depsStaf()
	d.Monitor = m
	h := siapkanRouter(t, d)
	isi := url.Values{"aksi": {"jadwal"}, "siswa_id": {"6"}, "mulai": {"2026-12-21T10:00"}, "selesai": {"2026-12-21T09:00"}, "catatan": {"Sakit"}}

	m.errAksi = sesi.ErrJendelaSusulan
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/3/susulan", isi), http.StatusBadRequest,
		"durasi ujian", `value="6" selected`, `value="2026-12-21T10:00"`, `value="2026-12-21T09:00"`, `value="Sakit"`)
	m.errAksi = sesi.ErrSusulanTidakBisa
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/3/susulan", isi), http.StatusConflict, "sedang mengerjakan", `value="Sakit"`)
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/3/susulan", url.Values{"aksi": {"jadwal"}}), http.StatusBadRequest, "Pilih siswa")
	m.errAksi = sesi.ErrSesiTidakAda
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/3/susulan", url.Values{"aksi": {"batal"}, "siswa_id": {"6"}}), http.StatusConflict, "sudah tidak ada")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ujian/3/susulan", ""))
	if !strings.Contains(rec.Body.String(), `data-buka-dialog="dlg-batal-susulan"`) {
		t.Error("batalkan susulan harus lewat dialog konfirmasi")
	}
	if !strings.Contains(rec.Body.String(), `id="dlg-reset-sesi"`) {
		t.Error("admin harus melihat dialog reset sesi")
	}

	// SE-07 (QA-07 HO-403): halaman susulan guru baca saja, tanpa tombol atau dialog reset.
	m.out.Baris = []sesi.BarisMonitor{{SesiID: 9, SiswaID: 6, Nama: "Nadia", NIS: "1", Kelas: "7A"}}
	req := httptest.NewRequest(http.MethodGet, "/guru/ujian/3/susulan", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("guru GET susulan=%d", rec.Code)
	}
	if body := rec.Body.String(); strings.Contains(body, "dlg-reset-sesi") || strings.Contains(body, "Reset sesi") {
		t.Error("guru tidak boleh melihat kontrol reset sesi")
	}
}

func TestPengumuman_GalatDiFormulir(t *testing.T) {
	m := &monitorLengkapPalsu{errAksi: sesi.ErrInputTidakSah}
	m.out = sesi.Monitor{UjianID: 3, Judul: "Ujian IPA"}
	d := depsStaf()
	d.Monitor = m
	h := siapkanRouter(t, d)
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/3/pengumuman", url.Values{"pesan": {"   "}, "cakupan": {"semua"}}), http.StatusBadRequest,
		"Isi pengumuman 1 sampai 300 karakter", `id="dlg-pengumuman" open data-buka-otomatis`, `value="semua" selected`)
}

type mapelKKMPalsu struct {
	mapelPalsu
	kkm int
}

func (m *mapelKKMPalsu) AturKKM(_ context.Context, _, _ uint64, kkm int) error {
	m.kkm = kkm
	return nil
}

func TestMapel_KKMDiLuarBatasTetapDiFormulir(t *testing.T) {
	mp := &mapelKKMPalsu{}
	mp.daftar = []master.Mapel{{ID: 1, Kode: "MTK", Nama: "Matematika", KKM: 75}}
	mp.ambil = map[uint64]master.Mapel{1: mp.daftar[0]}
	d := depsStaf()
	d.Mapel, d.Guru = mp, &guruPalsu{}
	h := siapkanRouter(t, d)
	for _, v := range []string{"101", "-1", "abc", ""} {
		cekGalatForm(t, kirimAdmin(h, "/admin/mapel/1/kkm", url.Values{"kkm": {v}}), http.StatusBadRequest,
			"KKM 0 sampai 100", `action="/admin/mapel/1/kkm"`, "KKM Matematika", `id="dlg-mapel-kkm" open data-buka-otomatis`)
	}
	if rec := kirimAdmin(h, "/admin/mapel/9/kkm", url.Values{"kkm": {"200"}}); rec.Code != http.StatusNotFound {
		t.Fatalf("mapel asing=%d", rec.Code)
	}
	if rec := kirimAdmin(h, "/admin/mapel/1/kkm", url.Values{"kkm": {"80"}}); rec.Code != http.StatusSeeOther || mp.kkm != 80 {
		t.Fatalf("simpan=%d kkm=%d", rec.Code, mp.kkm)
	}
}

func TestSiswaLulusDanSedangUjian_PesanJelas(t *testing.T) {
	sp := &siswaPalsu{ambil: map[uint64]master.Siswa{5: {ID: 5, NIS: "05", Nama: "Lina", KelasID: 3, Lulus: true}}}
	h := siapkanRouterSiswa(t, sp, nil)
	isi := url.Values{"nis": {"05"}, "nama": {"Lina B"}, "kelas_id": {"3"}, "aktif": {"1"}}
	sp.errUbah = master.ErrSiswaSudahLulus
	cekGalatForm(t, kirimAdmin(h, "/admin/siswa/5", isi), http.StatusConflict, "sudah lulus", "Batalkan kelulusan", `value="Lina B"`)
	sp.errUbah = &master.SiswaMassalSedangUjianError{Nama: "Lina"}
	cekGalatForm(t, kirimAdmin(h, "/admin/siswa/5", isi), http.StatusConflict, "Lina sedang ujian", `value="Lina B"`)
	sp.errHapus = master.ErrSiswaSudahLulus
	cekGalatForm(t, kirimAdmin(h, "/admin/siswa/5/hapus", nil), http.StatusConflict, "sudah lulus", "Hapus siswa Lina?")
	sp.errMassal = master.ErrSiswaBelumLulus
	cekGalatForm(t, kirimAdmin(h, "/admin/siswa/massal", url.Values{"siswa_id": {"5"}, "aksi": {"batal_lulus"}}), http.StatusConflict, "belum lulus")
	sp.errMassal = nil
	rec := kirimAdmin(h, "/admin/siswa/massal", url.Values{"siswa_id": {"5"}, "aksi": {"batal_lulus"}})
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "pesan=siswa-batal-lulus") {
		t.Fatalf("batal lulus=%d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestHapusKelasMapel_PesanSesuaiSebab(t *testing.T) {
	kp := &kelasPalsu{}
	d := depsStaf()
	mp := &mapelPalsu{}
	d.Kelas, d.Mapel, d.Guru = kp, mp, &guruPalsu{}
	h := siapkanRouter(t, d)
	for err, pesan := range map[error]string{
		master.ErrKelasPunyaSiswa: "masih punya siswa", master.ErrKelasDipakaiUjian: "peserta ujian",
		master.ErrKelasDipakaiGuru: "Atur guru", master.ErrKelasPunyaRiwayat: "riwayat ujian",
	} {
		kp.errHapus = err
		cekGalatForm(t, kirimAdmin(h, "/admin/kelas/3/hapus", nil), http.StatusConflict, pesan)
	}
	mp.errHapus = master.ErrMapelPunyaBankSoal
	cekGalatForm(t, kirimAdmin(h, "/admin/mapel/3/hapus", nil), http.StatusConflict, "bank soal")
	mp.errHapus = master.ErrMapelDipakai
	cekGalatForm(t, kirimAdmin(h, "/admin/mapel/3/hapus", nil), http.StatusConflict, "dipakai ujian")
}

func ambilAdmin(h http.Handler, tuju string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, tuju, ""))
	return rec
}

func TestSiswa_SaringStatusUrutDanKembali(t *testing.T) {
	sp := &siswaPalsu{halaman: master.HalamanSiswa{Total: 1, Siswa: []master.Siswa{{ID: 5, NIS: "05", Nama: "Lina", KelasID: 3, NamaKelas: "8A", Aktif: true}}}}
	h := siapkanRouterSiswa(t, sp, nil)
	rec := ambilAdmin(h, "/admin/siswa?status=lulus&urut=nama&arah=turun&kelas=3")
	if rec.Code != http.StatusOK || sp.daftarFilter[0] != (master.FilterSiswa{KelasID: 3, Halaman: 1, Status: "lulus", Urut: "nama", Turun: true}) {
		t.Fatalf("status=%d filter=%+v", rec.Code, sp.daftarFilter)
	}
	for _, s := range []string{`<option value="lulus" selected>Lulus</option>`, `aria-sort="descending"`, `name="f_status" value="lulus"`, `name="f_urut" value="nama"`, `name="f_arah" value="turun"`,
		`/admin/siswa/ekspor.xlsx?arah=turun&amp;kelas=3&amp;status=lulus&amp;urut=nama`} {
		if !strings.Contains(rec.Body.String(), s) {
			t.Errorf("body tidak memuat %q", s)
		}
	}
	for _, q := range []string{"status=x", "urut=x", "arah=x"} {
		if rec := ambilAdmin(h, "/admin/siswa?"+q); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d, harap 400", q, rec.Code)
		}
	}
	rec = kirimAdmin(h, "/admin/siswa/5/hapus", url.Values{"f_status": {"nonaktif"}, "f_urut": {"nis"}, "f_kelas": {"3"}})
	if loc := rec.Header().Get("Location"); loc != "/admin/siswa?kelas=3&pesan=siswa-dihapus&status=nonaktif&urut=nis" {
		t.Fatalf("kembali ke %q", loc)
	}
}

func TestGuru_NIPDiFormulir(t *testing.T) {
	gp := &guruPalsu{}
	d := depsStaf()
	d.Guru = gp
	h := siapkanRouter(t, d)
	isi := url.Values{"nama": {"Guru A"}, "username": {"guru.a"}, "nip": {"x!"}}
	cekGalatForm(t, kirimAdmin(h, "/admin/guru", isi), http.StatusUnprocessableEntity, "5 sampai 32 karakter", `value="x!"`)
	isi.Set("nip", "198701 2")
	kirimAdmin(h, "/admin/guru", isi)
	if gp.lastMasukan.NIP == nil || *gp.lastMasukan.NIP != "198701 2" {
		t.Fatalf("NIP tidak diteruskan: %+v", gp.lastMasukan)
	}
}

func TestDialogTambahUbah_KolomSesuaiMode(t *testing.T) {
	d := depsStaf()
	d.Guru, d.Siswa, d.Kelas = &guruPalsu{}, &siswaPalsu{}, &kelasPalsu{daftar: []master.Kelas{{ID: 3, Nama: "8A", Tingkat: 8}}}
	h := siapkanRouter(t, d)
	// Dialog dipakai bergantian oleh tombol Tambah dan Ubah, jadi kedua kelompok kolom selalu ada
	// di halaman dan JS menampilkan yang sesuai mode.
	for _, tuju := range []string{"/admin/guru", "/admin/guru?tambah=1"} {
		body := ambilAdmin(h, tuju).Body.String()
		for _, s := range []string{`data-hanya="tambah"`, `data-hanya="ubah"`, `name="sandi"`, `name="aktif"`} {
			if !strings.Contains(body, s) {
				t.Errorf("%s tidak memuat %q", tuju, s)
			}
		}
	}
	if body := ambilAdmin(h, "/admin/siswa?tambah=1").Body.String(); !strings.Contains(body, `data-hanya="ubah" hidden`) || !strings.Contains(body, `name="aktif"`) {
		t.Error("kolom aktif siswa harus tersembunyi pada mode tambah")
	}
}
