package halaman_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"cbt-go/internal/master"
)

func guruContoh() []master.Guru {
	return []master.Guru{
		{ID: 1, Username: "budi.s", Nama: "Budi Santoso", Aktif: true, Mapel: []string{"Matematika"}},
		{ID: 2, Username: "citra", Nama: "Citra Dewi", Aktif: true},
		{ID: 3, Username: "andi.p", Nama: "Andi <b>Pratama</b>", Aktif: false},
		{ID: 4, Username: "dina", Nama: "100% Dina", Aktif: true},
	}
}

func ambilGuru(t *testing.T, gp *guruPalsu, target string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	siapkanRouterGuru(t, gp, nil).ServeHTTP(rec, reqAdmin(http.MethodGet, target, ""))
	return rec.Code, rec.Body.String()
}

// urutanNama mengembalikan urutan kemunculan nama pada body (untuk menguji urutan baris).
func urutanTeks(body string, teks ...string) []string {
	type pos struct {
		i int
		s string
	}
	var ada []pos
	for _, s := range teks {
		if i := strings.Index(body, s); i >= 0 {
			ada = append(ada, pos{i, s})
		}
	}
	for a := 0; a < len(ada); a++ {
		for b := a + 1; b < len(ada); b++ {
			if ada[b].i < ada[a].i {
				ada[a], ada[b] = ada[b], ada[a]
			}
		}
	}
	var out []string
	for _, p := range ada {
		out = append(out, p.s)
	}
	return out
}

func TestGuruTabel_CariFilterUrut(t *testing.T) {
	gp := &guruPalsu{daftar: guruContoh()}

	t.Run("bawaan urut nama naik, semua tampil", func(t *testing.T) {
		kode, b := ambilGuru(t, gp, "/admin/guru")
		if kode != 200 {
			t.Fatalf("status %d", kode)
		}
		got := urutanTeks(b, "Andi &lt;b&gt;Pratama", "Budi Santoso", "Citra Dewi", "100% Dina")
		want := []string{"100% Dina", "Andi &lt;b&gt;Pratama", "Budi Santoso", "Citra Dewi"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("urutan = %v, harap %v", got, want)
		}
		if !strings.Contains(b, `aria-sort="ascending"`) {
			t.Error("kolom Nama harus aria-sort=ascending")
		}
	})

	t.Run("cari nama atau username, tanpa beda huruf, HTML di-escape", func(t *testing.T) {
		_, b := ambilGuru(t, gp, "/admin/guru?cari=BUDI")
		if !strings.Contains(b, "Budi Santoso") || strings.Contains(b, "Citra Dewi") {
			t.Fatalf("cari nama gagal")
		}
		_, b = ambilGuru(t, gp, "/admin/guru?cari=andi.p")
		if !strings.Contains(b, "Andi &lt;b&gt;Pratama") || strings.Contains(b, "<b>Pratama</b>") {
			t.Fatalf("cari username / escape gagal")
		}
		if !strings.Contains(b, `value="andi.p"`) {
			t.Error("kata kunci harus tetap di kolom cari")
		}
	})

	t.Run("persen dan garis bawah literal", func(t *testing.T) {
		_, b := ambilGuru(t, gp, "/admin/guru?cari=%25")
		if !strings.Contains(b, "100% Dina") || strings.Contains(b, "Citra Dewi") {
			t.Fatalf("persen harus literal")
		}
		_, b = ambilGuru(t, gp, "/admin/guru?cari=_")
		if strings.Contains(b, "Citra Dewi") || !strings.Contains(b, "Tidak ada guru yang cocok") {
			t.Fatalf("_ harus literal, bukan wildcard")
		}
	})

	t.Run("filter status", func(t *testing.T) {
		_, b := ambilGuru(t, gp, "/admin/guru?status=nonaktif")
		if !strings.Contains(b, "Andi &lt;b&gt;Pratama") || strings.Contains(b, "Budi Santoso") {
			t.Fatalf("filter nonaktif salah")
		}
		_, b = ambilGuru(t, gp, "/admin/guru?status=aktif")
		if strings.Contains(b, "Andi &lt;b&gt;Pratama") || !strings.Contains(b, "Budi Santoso") {
			t.Fatalf("filter aktif salah")
		}
		if !strings.Contains(b, `<option value="aktif" selected>`) {
			t.Error("pilihan status harus terpilih")
		}
	})

	t.Run("urut username turun", func(t *testing.T) {
		_, b := ambilGuru(t, gp, "/admin/guru?urut=username&arah=turun")
		got := urutanTeks(b, "budi.s", "citra", "andi.p", "dina")
		want := []string{"dina", "citra", "budi.s", "andi.p"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("urutan = %v, harap %v", got, want)
		}
		if !strings.Contains(b, `aria-sort="descending"`) {
			t.Error("harus aria-sort=descending")
		}
	})

	t.Run("filter dan urut dipertahankan di tautan header dan Hapus filter ada", func(t *testing.T) {
		_, b := ambilGuru(t, gp, "/admin/guru?status=aktif&cari=a")
		if !regexp.MustCompile(`href="/admin/guru\?[^"]*status=aktif[^"]*urut=username|href="/admin/guru\?[^"]*urut=username[^"]*status=aktif`).MatchString(b) {
			t.Errorf("header Username harus mempertahankan status:\n%s", b)
		}
		if !strings.Contains(b, "Hapus filter") {
			t.Error("harus ada Hapus filter")
		}
	})
}

func TestGuruTabel_NilaiTidakSahDitolak(t *testing.T) {
	gp := &guruPalsu{daftar: guruContoh()}
	for _, target := range []string{
		"/admin/guru?urut=password_hash",
		"/admin/guru?urut=nama%3BDROP",
		"/admin/guru?arah=samping",
		"/admin/guru?status=hantu",
		"/admin/guru?cari=" + strings.Repeat("a", 101),
	} {
		kode, b := ambilGuru(t, gp, target)
		if kode != http.StatusBadRequest {
			t.Errorf("%s: status %d, harap 400", target, kode)
		}
		if !strings.Contains(b, "Budi Santoso") {
			t.Errorf("%s: daftar bawaan tetap harus tampil", target)
		}
		if !strings.Contains(b, `role="alert"`) {
			t.Errorf("%s: pesan galat harus tampil", target)
		}
	}
}

func TestGuruTabel_PaginasiDanKosong(t *testing.T) {
	var banyak []master.Guru
	for i := 1; i <= 60; i++ {
		banyak = append(banyak, master.Guru{ID: uint64(i), Username: fmt.Sprintf("g%02d", i), Nama: fmt.Sprintf("Guru %02d", i), Aktif: true})
	}
	gp := &guruPalsu{daftar: banyak}
	_, b := ambilGuru(t, gp, "/admin/guru?hal=2&cari=guru")
	if !strings.Contains(b, "Menampilkan 51-60 dari 60 guru") || !strings.Contains(b, "Guru 60") || strings.Contains(b, ">Guru 01<") {
		t.Fatalf("halaman 2 salah")
	}
	if !strings.Contains(b, "cari=guru") {
		t.Error("paginasi harus mempertahankan pencarian")
	}
	if _, b = ambilGuru(t, &guruPalsu{daftar: guruContoh()}, "/admin/guru"); strings.Contains(b, "Menampilkan") {
		t.Error("satu halaman tidak boleh menampilkan paginasi")
	}

	_, b = ambilGuru(t, &guruPalsu{}, "/admin/guru")
	if !strings.Contains(b, "Belum ada guru") || strings.Contains(b, "Tidak ada guru yang cocok") {
		t.Error("tanpa data: 'Belum ada guru'")
	}
	_, b = ambilGuru(t, gp, "/admin/guru?cari=tidak-ada")
	if !strings.Contains(b, "Tidak ada guru yang cocok") || strings.Contains(b, "Belum ada guru") {
		t.Error("filter tanpa hasil: 'Tidak ada guru yang cocok'")
	}
	if !strings.Contains(b, `href="/admin/guru"`) || !strings.Contains(b, "Hapus filter") {
		t.Error("state tidak ada hasil harus punya Hapus filter")
	}
}
