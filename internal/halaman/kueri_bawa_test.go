package halaman

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestKueriTabel_BawaDanAksi(t *testing.T) {
	k, _ := bacaKueri(url.Values{"cari": {"bud"}, "urut": {"kode"}, "arah": {"turun"}, "hal": {"3"}, "status": {"aktif"}}, spesUji())

	t.Run("Bawa memuat seluruh kueri tanpa tanda tanya", func(t *testing.T) {
		got, err := url.ParseQuery(k.Bawa())
		if err != nil {
			t.Fatal(err)
		}
		for nama, nilai := range map[string]string{"cari": "bud", "urut": "kode", "arah": "turun", "hal": "3", "status": "aktif"} {
			if got.Get(nama) != nilai {
				t.Errorf("%s = %q, harap %q", nama, got.Get(nama), nilai)
			}
		}
		if strings.HasPrefix(k.Bawa(), "?") {
			t.Error("Bawa tidak boleh diawali ?")
		}
	})

	t.Run("Bawa kosong untuk kueri bawaan", func(t *testing.T) {
		kb, _ := bacaKueri(url.Values{}, spesUji())
		if kb.Bawa() != "" {
			t.Errorf("Bawa = %q, harap kosong", kb.Bawa())
		}
	})

	t.Run("Aksi mempertahankan halaman dan menambah parameter dialog", func(t *testing.T) {
		u, err := url.Parse(k.Aksi("/admin/guru", "ubah", "7"))
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if u.Path != "/admin/guru" || q.Get("ubah") != "7" || q.Get("hal") != "3" || q.Get("cari") != "bud" || q.Get("urut") != "kode" {
			t.Errorf("Aksi = %q", u.String())
		}
	})
}

func TestKueriAsal(t *testing.T) {
	t.Run("GET memakai query URL", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/x?cari=a&hal=2", nil)
		if got := kueriAsal(r); got.Get("cari") != "a" || got.Get("hal") != "2" {
			t.Errorf("got %v", got)
		}
	})
	t.Run("POST memakai field kueri, bukan query URL", func(t *testing.T) {
		body := url.Values{"kueri": {"cari=b&hal=4"}, "nama": {"x"}}.Encode()
		r := httptest.NewRequest(http.MethodPost, "/x?cari=salah", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if got := kueriAsal(r); got.Get("cari") != "b" || got.Get("hal") != "4" {
			t.Errorf("got %v", got)
		}
	})
	t.Run("POST tanpa field -> kosong; field rusak -> kosong", func(t *testing.T) {
		for _, kueri := range []string{"", "%zz"} {
			body := url.Values{"kueri": {kueri}}.Encode()
			r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if got := kueriAsal(r); len(got) != 0 {
				t.Errorf("kueri %q: got %v", kueri, got)
			}
		}
	})
}

func TestUrlSelesai(t *testing.T) {
	post := func(kueri string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(url.Values{"kueri": {kueri}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return r
	}
	t.Run("membawa kueri sah + pesan", func(t *testing.T) {
		got := urlSelesai(post("cari=bud&urut=kode&hal=2"), "/admin/guru", spesUji(), "guru-diubah")
		u, _ := url.Parse(got)
		q := u.Query()
		if u.Path != "/admin/guru" || q.Get("pesan") != "guru-diubah" || q.Get("cari") != "bud" || q.Get("urut") != "kode" || q.Get("hal") != "2" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("tanpa kueri -> hanya pesan", func(t *testing.T) {
		if got := urlSelesai(post(""), "/admin/guru", spesUji(), "guru-dihapus"); got != "/admin/guru?pesan=guru-dihapus" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("kueri tidak sah dibuang, tidak pernah keluar dari dasar", func(t *testing.T) {
		got := urlSelesai(post("urut=drop+table&evil=//x.test"), "/admin/guru", spesUji(), "guru-diubah")
		if got != "/admin/guru?pesan=guru-diubah" {
			t.Errorf("got %q", got)
		}
	})
}
