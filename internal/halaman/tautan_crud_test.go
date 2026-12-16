package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// UI-10a: halaman CRUD saling terhubung dan teks panjang dipotong dengan title.
func TestTautanAntarhalaman_Kelas(t *testing.T) {
	kp := &kelasPalsu{daftar: []master.Kelas{{ID: 7, Nama: "8A", Tingkat: 8, JumlahSiswa: 30}}}
	rec := httptest.NewRecorder()
	siapkanRouterKelas(t, kp).ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas", ""))
	b := rec.Body.String()
	if !strings.Contains(b, `href="/admin/siswa?kelas=7"`) {
		t.Fatalf("jumlah siswa harus menaut ke /admin/siswa?kelas=7:\n%s", b)
	}
}

func TestTautanAntarhalaman_MapelDanPotong(t *testing.T) {
	mp := &mapelPalsu{
		daftar:        []master.Mapel{{ID: 3, Kode: "MAT", Nama: "Matematika"}},
		pengampuSemua: map[uint64][]master.Pengampu{3: {{ID: 1, Nama: "Guru Satu", Aktif: true}, {ID: 2, Nama: "Guru Dua", Aktif: true}}},
	}
	rec := httptest.NewRecorder()
	siapkanRouterMapel(t, mp, nil).ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel", ""))
	b := rec.Body.String()
	if !strings.Contains(b, `href="/admin/guru"`) {
		t.Fatalf("guru pengampu harus menaut ke /admin/guru:\n%s", b)
	}
	if !strings.Contains(b, `class="sel-potong"`) || !strings.Contains(b, `title="Guru Satu, Guru Dua"`) {
		t.Fatalf("guru pengampu harus dipotong dengan title penuh:\n%s", b)
	}
}

func TestTautanAntarhalaman_UjianJudul(t *testing.T) {
	data := []ujian.Ujian{{ID: 5, Judul: "Ujian <i>Akhir</i>", MapelID: 1, DurasiMenit: 60,
		Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)}}
	h := routerUjian(t, &kelolaUjianPalsu{daftar: data}, wib(2026, 12, 10, 8, 0))
	for _, c := range []struct{ path, token, awal string }{
		{"/admin/ujian", "tok-admin", "/admin"},
		{"/guru/ujian", "tok-guru", "/guru"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, c.path, "", c.token))
		b := rec.Body.String()
		if !strings.Contains(b, `href="`+c.awal+`/ujian/5"`) || !strings.Contains(b, `class="sel-potong tautan-judul"`) {
			t.Errorf("%s: judul ujian harus menaut ke hub ujian dan dipotong:\n%s", c.path, b)
		}
		if strings.Contains(b, "<i>Akhir</i>") {
			t.Errorf("%s: judul tidak di-escape", c.path)
		}
	}
}
