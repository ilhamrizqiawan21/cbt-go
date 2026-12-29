package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/master"
)

// G-151: aturan sisi di form, ringkasan per jenjang, isi kelas, atur sisi, denah, peta kursi.
func TestRuang_SisiDanIsiKelas(t *testing.T) {
	rp := ruangIsi()
	rp.daftar = []master.Ruang{{ID: 1, Nama: "Ruang 1", JumlahBangku: 2, TingkatKiri: 7, TingkatKanan: 9}, {ID: 2, Nama: "Ruang 2", JumlahBangku: 2}}
	rp.peta = map[uint64][]master.KursiTerisi{1: {{Kursi: 1, Tingkat: 7, Nama: "Ahmad"}}}
	rp.ringkas = master.RingkasanRuang{JumlahRuang: 2, Kursi: 8, SiswaAktif: 3, Ditempatkan: 1, KursiBebas: 4,
		PerTingkat: []master.RingkasTingkat{{Tingkat: 7, Siswa: 3, Belum: 2, KursiSisi: 2}, {Tingkat: 9, Siswa: 0, KursiSisi: 2}},
		Belum:      []master.SiswaKursi{{SiswaID: 12, KelasID: 4, NIS: "A2", Nama: "Bunga", Kelas: "VII-A", Tingkat: 7}, {SiswaID: 13, KelasID: 4, NIS: "A3", Nama: "Citra", Kelas: "VII-A", Tingkat: 7}}}
	h := routerRuang(t, rp)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?kelas=VII-A", ""))
	b := rec.Body.String()
	for _, w := range []string{
		"Kiri: kelas 7", "Kanan: kelas 9", `data-isi-kiri="7" data-isi-kanan="9"`, // tabel dan tombol ubah
		"Kurang 1 di sisi sendiri, masih muat di kursi ruang bebas", "4</span> kursi untuk jenjang apa saja", // ringkasan per jenjang
		`action="/admin/ruang/isi-kelas"`, `name="kelas_id" value="4"`, "Ruang 1 · kiri kelas 7, kanan kelas 9 · 1 kursi kosong", "Ruang 2 · bebas · 4 kursi kosong",
		`data-tingkat="7" aria-label="Beri kursi untuk Bunga"`, `id="peta-kursi"`, `&#34;kiri&#34;:7`, `&#34;n&#34;:&#34;Ahmad&#34;`, "js/ruang.js", `action="/admin/ruang/atur-sisi"`,
	} {
		if !strings.Contains(b, w) {
			t.Errorf("halaman ruang tidak memuat %q", w)
		}
	}

	for _, c := range []struct{ kiri, kanan, mau string }{{"7", "", "Isi kedua sisi"}, {"8", "8", "harus jenjang berbeda"}, {"6", "7", "Pilih kelas 7, 8, atau 9"}} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang", url.Values{"nama": {"Ruang 3"}, "bangku": {"10"}, "kiri": {c.kiri}, "kanan": {c.kanan}}.Encode()))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), c.mau) {
			t.Errorf("sisi %s/%s: %d, harap pesan %q", c.kiri, c.kanan, rec.Code, c.mau)
		}
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang", url.Values{"nama": {"Ruang 3"}, "bangku": {"10"}, "kiri": {"8"}, "kanan": {"9"}}.Encode()))
	if rec.Code != http.StatusSeeOther || rp.kiri != 8 || rp.kanan != 9 {
		t.Errorf("simpan sisi: %d kiri=%d kanan=%d", rec.Code, rp.kiri, rp.kanan)
	}

	rp.hasilIsi = master.HasilIsiKelas{Ditempatkan: 1, Sisa: 1}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/isi-kelas", url.Values{"kelas_id": {"4"}, "ruang_id": {"1"}, "sisi": {"kiri"}, "saring_kelas": {"VII-A"}}.Encode()))
	if loc := rec.Header().Get("Location"); loc != "/admin/ruang?pesan=isi.1.1&kelas=VII-A" || rp.isi != [3]uint64{77, 4, 1} || rp.sisiIsi != "kiri" {
		t.Errorf("isi kelas: %q %v %q", loc, rp.isi, rp.sisiIsi)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?pesan=isi.1.1&kelas=VII-A", ""))
	if !strings.Contains(rec.Body.String(), "1 siswa diberi kursi. 1 siswa kelas ini belum kebagian") {
		t.Errorf("pesan isi kelas tidak tampil")
	}
	for err, kode := range map[error]string{master.ErrKursiSalahSisi: "isi-sisi", master.ErrKursiTerisi: "isi-gagal"} {
		rp.errIsi = err
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/isi-kelas", url.Values{"kelas_id": {"4"}, "ruang_id": {"1"}}.Encode()))
		if loc := rec.Header().Get("Location"); loc != "/admin/ruang?galat="+kode {
			t.Errorf("isi kelas %v: %q", err, loc)
		}
	}
	rp.errIsi, rp.hasilIsi = nil, master.HasilIsiKelas{Sisa: 2}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/isi-kelas", url.Values{"kelas_id": {"4"}, "ruang_id": {"1"}}.Encode()))
	if loc := rec.Header().Get("Location"); loc != "/admin/ruang?galat=isi-penuh" {
		t.Errorf("isi kelas tanpa kursi kosong: %q", loc)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/atur-sisi", ""))
	if rec.Header().Get("Location") != "/admin/ruang?pesan=sisi-diatur" || rp.panggilAturSisi != 1 {
		t.Errorf("atur sisi: %q", rec.Header().Get("Location"))
	}

	rp.errPindah = master.ErrKursiSalahSisi
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", "siswa_id=12&ruang_id=1&kursi=2&kembali=%2Fadmin%2Fruang"))
	if rec.Header().Get("Location") != "/admin/ruang?galat=kursi-sisi" {
		t.Errorf("pindah salah sisi: %q", rec.Header().Get("Location"))
	}
}

func TestRuang_DenahLajurDanKursiKosong(t *testing.T) {
	rp := ruangIsi()
	ru := master.Ruang{ID: 1, Nama: "Ruang 1", JumlahBangku: 2, TingkatKiri: 7, TingkatKanan: 9}
	rp.daftar = []master.Ruang{ru}
	rp.denah = master.Denah{Ruang: ru, Bangku: []master.Bangku{
		{Nomor: 1, Kiri: &master.SiswaKursi{SiswaID: 11, Nama: "Ahmad", Kelas: "VII-A", Tingkat: 7, Kursi: 1}, Kanan: &master.SiswaKursi{SiswaID: 21, Nama: "Dewi", Kelas: "VIII-A", Tingkat: 8, Kursi: 2}},
		{Nomor: 2},
	}}
	rp.ringkas.Belum = []master.SiswaKursi{{SiswaID: 12, Nama: "Bunga", Kelas: "VII-A", Tingkat: 7}, {SiswaID: 31, Nama: "Eka", Kelas: "IX-A", Tingkat: 9}}
	h := routerRuang(t, rp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang/1", ""))
	b := rec.Body.String()
	for _, w := range []string{
		"Lajur kiri: kelas 7", "Lajur kanan: kelas 9", "Depan (meja pengawas)",
		"Tidak sesuai sisi (untuk kelas 9)", // Dewi kelas 8 di sisi kelas 9
		`data-buka-dialog="dlg-isi-kursi" data-judul="Isi kursi 3 (kiri)" data-isi-kursi="3" data-tingkat="7"`, // kursi kosong bisa diklik
		`<optgroup label="VII-A" data-tingkat="7">`, `<optgroup label="IX-A" data-tingkat="9">`,
		`data-tingkat="7" data-asal-ruang="1" data-asal-kursi="1"`, `id="peta-kursi"`,
	} {
		if !strings.Contains(b, w) {
			t.Errorf("denah tidak memuat %q", w)
		}
	}
}
