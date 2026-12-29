package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

type ruangPalsu struct {
	daftar    []master.Ruang
	ringkas   master.RingkasanRuang
	denah     master.Denah
	errBuat   error
	errUbah   error
	errTempat error
	errPindah error
	hasil     master.HasilPenempatan

	panggilBuat, panggilTempat, panggilHapus int
	pindah                                   [3]uint64
	kursi                                    int
	nama                                     string
	bangku                                   int
	kiri, kanan                              int
	peta                                     map[uint64][]master.KursiTerisi
	hasilIsi                                 master.HasilIsiKelas
	errIsi                                   error
	isi                                      [3]uint64
	sisiIsi                                  string
	panggilAturSisi                          int
}

func (r *ruangPalsu) JumlahRuang(context.Context) (int, error)            { return len(r.daftar), nil }
func (r *ruangPalsu) DaftarRuang(context.Context) ([]master.Ruang, error) { return r.daftar, nil }
func (r *ruangPalsu) AmbilRuang(_ context.Context, id uint64) (master.Ruang, error) {
	for _, ru := range r.daftar {
		if ru.ID == id {
			return ru, nil
		}
	}
	return master.Ruang{}, master.ErrRuangTidakAda
}
func (r *ruangPalsu) BuatRuang(_ context.Context, _ uint64, nama string, bangku, kiri, kanan int) (master.Ruang, error) {
	r.panggilBuat++
	r.nama, r.bangku, r.kiri, r.kanan = nama, bangku, kiri, kanan
	return master.Ruang{ID: 5, Nama: nama, JumlahBangku: bangku}, r.errBuat
}
func (r *ruangPalsu) UbahRuang(_ context.Context, _, id uint64, nama string, bangku, kiri, kanan int) (master.Ruang, error) {
	r.kiri, r.kanan = kiri, kanan
	return master.Ruang{ID: id, Nama: nama, JumlahBangku: bangku}, r.errUbah
}
func (r *ruangPalsu) HapusRuang(context.Context, uint64, uint64) error { r.panggilHapus++; return nil }
func (r *ruangPalsu) DenahRuang(_ context.Context, id uint64) (master.Denah, error) {
	if r.denah.Ruang.ID != id {
		return master.Denah{}, master.ErrRuangTidakAda
	}
	return r.denah, nil
}
func (r *ruangPalsu) Ringkasan(context.Context) (master.RingkasanRuang, error) { return r.ringkas, nil }
func (r *ruangPalsu) TempatkanOtomatis(context.Context, uint64) (master.HasilPenempatan, error) {
	r.panggilTempat++
	return r.hasil, r.errTempat
}
func (r *ruangPalsu) PindahKursi(_ context.Context, pelaku, siswa, ruang uint64, kursi int) error {
	r.pindah, r.kursi = [3]uint64{pelaku, siswa, ruang}, kursi
	return r.errPindah
}

func routerRuang(t *testing.T, rp halaman.PengelolaRuang) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		}},
		Ruang: rp,
	})
}

func ruangIsi() *ruangPalsu {
	siswa := &master.SiswaKursi{SiswaID: 9, NIS: "2612-001", Nama: "Aditya <b>", Kelas: "VII-A", Tingkat: 7, RuangID: 1, Kursi: 1}
	teman := &master.SiswaKursi{SiswaID: 10, NIS: "2612-002", Nama: "Bagas", Kelas: "IX-A", Tingkat: 9, RuangID: 1, Kursi: 2}
	return &ruangPalsu{
		daftar:  []master.Ruang{{ID: 1, Nama: "Ruang 1", JumlahBangku: 2, Terisi: 2, Komposisi: []master.JumlahTingkat{{Tingkat: 7, Jumlah: 1}, {Tingkat: 9, Jumlah: 1}}}},
		ringkas: master.RingkasanRuang{JumlahRuang: 1, Kursi: 4, SiswaAktif: 3, Ditempatkan: 2, Belum: []master.SiswaKursi{{SiswaID: 11, NIS: "2612-003", Nama: "Cantika", Kelas: "VIII-A", Tingkat: 8}}},
		denah:   master.Denah{Ruang: master.Ruang{ID: 1, Nama: "Ruang 1", JumlahBangku: 2, Terisi: 2}, Bangku: []master.Bangku{{Nomor: 1, Kiri: siswa, Kanan: teman}, {Nomor: 2}}},
	}
}

func TestRuang_DaftarDanAkses(t *testing.T) {
	rp := ruangIsi()
	h := routerRuang(t, rp)
	req := httptest.NewRequest(http.MethodGet, "/admin/ruang", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru: %d, harap 403", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?pesan=ditempatkan.327.2", ""))
	b := rec.Body.String()
	for _, w := range []string{"Ruang 1", "Kelas 7:", "Kelas 9:", "Belum punya kursi", "Cantika", `data-isi-siswa_id="11"`, "Tempatkan siswa otomatis", "327 siswa ditempatkan. 2 bangku"} {
		if !strings.Contains(b, w) {
			t.Fatalf("daftar tanpa %q", w)
		}
	}
	// Kursi kurang tampil sebagai peringatan.
	rp.ringkas.SiswaAktif = 9
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang", ""))
	if !strings.Contains(rec.Body.String(), "Kursi kurang <strong>5</strong>") {
		t.Fatal("peringatan kursi kurang tidak tampil")
	}
	// Tanpa ruang: keadaan kosong dengan aksi tambah.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang", ""))
	kosong := routerRuang(t, &ruangPalsu{})
	rec = httptest.NewRecorder()
	kosong.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang", ""))
	if b := rec.Body.String(); !strings.Contains(b, "Belum ada ruang ujian") || strings.Contains(b, "Tempatkan sekarang\"") {
		t.Fatal("keadaan kosong")
	}
}

func TestRuang_SimpanValidasi(t *testing.T) {
	rp := ruangIsi()
	h := routerRuang(t, rp)
	for _, c := range []struct{ nama, bangku, mau string }{{"", "20", "Nama ruang wajib"}, {"Ruang 2", "0", "jumlah bangku 1 sampai 100"}, {"Ruang 2", "abc", "jumlah bangku"}} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang", url.Values{"nama": {c.nama}, "bangku": {c.bangku}}.Encode()))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), c.mau) || rp.panggilBuat != 0 {
			t.Fatalf("%+v: %d", c, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang", "nama=Ruang+2&bangku=18"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/ruang?pesan=ruang-dibuat" || rp.nama != "Ruang 2" || rp.bangku != 18 {
		t.Fatalf("buat: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rp.errBuat = master.ErrNamaRuangDipakai
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang", "nama=Ruang+1&bangku=18"))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "sudah dipakai") {
		t.Fatalf("nama dobel: %d", rec.Code)
	}
	rp.errUbah = master.ErrRuangTerisi
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/1", "nama=Ruang+1&bangku=1"))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "masih ditempati siswa") {
		t.Fatalf("perkecil terisi: %d", rec.Code)
	}
}

func TestRuang_TempatkanDanPindah(t *testing.T) {
	rp := ruangIsi()
	rp.hasil = master.HasilPenempatan{Siswa: 3, Sejenjang: 1}
	h := routerRuang(t, rp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/tempatkan", ""))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/ruang?pesan=ditempatkan.3.1" {
		t.Fatalf("tempatkan: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	for err, mau := range map[error]string{master.ErrKapasitasRuang: "Kursi tidak cukup", master.ErrPenempatanSaatUjian: "sedang mengerjakan ujian"} {
		rp.errTempat = err
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/tempatkan", ""))
		if b := rec.Body.String(); rec.Code != http.StatusConflict || !strings.Contains(b, mau) || !strings.Contains(b, `id="dlg-tempatkan" open data-buka-otomatis`) {
			t.Fatalf("%v: %d", err, rec.Code)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", "siswa_id=9&ruang_id=1&kursi=4&kembali=%2Fadmin%2Fruang%2F1"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/ruang/1?pesan=kursi-pindah" || rp.pindah != [3]uint64{77, 9, 1} || rp.kursi != 4 {
		t.Fatalf("pindah: %d %q %v %d", rec.Code, rec.Header().Get("Location"), rp.pindah, rp.kursi)
	}
	// Tujuan kembali di luar halaman ruang tidak diikuti.
	for _, kembali := range []string{"https://contoh.invalid/", "//jahat", "/admin/guru", "/admin/ruang/1/../../guru"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", url.Values{"siswa_id": {"9"}, "ruang_id": {"1"}, "kursi": {"4"}, "kembali": {kembali}}.Encode()))
		if rec.Header().Get("Location") != "/admin/ruang?pesan=kursi-pindah" {
			t.Fatalf("kembali %q diikuti: %q", kembali, rec.Header().Get("Location"))
		}
	}
	rp.errPindah = master.ErrKursiTerisi
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", "siswa_id=11&ruang_id=1&kursi=1&kembali=%2Fadmin%2Fruang"))
	if rec.Header().Get("Location") != "/admin/ruang?galat=kursi-terisi" {
		t.Fatalf("kursi terisi: %q", rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?galat=kursi-terisi", ""))
	if !strings.Contains(rec.Body.String(), "Kursi itu sudah ditempati") {
		t.Fatal("pesan galat pindah tidak tampil")
	}
}

func TestRuang_Denah(t *testing.T) {
	h := routerRuang(t, ruangIsi())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang/1", ""))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for _, w := range []string{"Aditya &lt;b&gt;", "Bangku 1 kiri", "Bangku 1 kanan", `data-tingkat="9"`, "Kosong", "Cetak daftar peserta", "Daftar peserta ruang", `name="kembali" data-bawaan="/admin/ruang/1"`} {
		if !strings.Contains(b, w) {
			t.Fatalf("denah tanpa %q", w)
		}
	}
	if strings.Contains(b, "<b>") {
		t.Fatal("nama tidak di-escape")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang/99", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("ruang tak ada: %d", rec.Code)
	}
}

func (r *ruangPalsu) PetaKursi(context.Context) (map[uint64][]master.KursiTerisi, error) {
	return r.peta, nil
}
func (r *ruangPalsu) AturSisiOtomatis(context.Context, uint64) (int, error) {
	r.panggilAturSisi++
	return len(r.daftar), nil
}
func (r *ruangPalsu) IsiKelasKeRuang(_ context.Context, pelaku, kelas, ruang uint64, sisi string) (master.HasilIsiKelas, error) {
	r.isi, r.sisiIsi = [3]uint64{pelaku, kelas, ruang}, sisi
	return r.hasilIsi, r.errIsi
}
