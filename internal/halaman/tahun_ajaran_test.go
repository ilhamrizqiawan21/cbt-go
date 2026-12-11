package halaman

import (
	"net/url"
	"sort"
	"testing"

	"cbt-go/internal/master"
)

func TestNamaNaikKelas(t *testing.T) {
	for _, c := range []struct {
		tingkat     int
		nama, ingin string
		ok          bool
	}{
		{7, "7A", "8A", true},
		{8, "8 B", "9 B", true},
		{7, "VII-C", "VIII-C", true},
		{8, "viii a", "IX a", true},
		{7, "70A", "", false},
		{7, "Unggulan", "", false},
	} {
		got, ok := namaNaikKelas(c.tingkat, c.nama)
		if ok != c.ok || got != c.ingin {
			t.Fatalf("namaNaikKelas(%d, %q) = %q, %v; ingin %q, %v", c.tingkat, c.nama, got, ok, c.ingin, c.ok)
		}
	}
}

func TestSusunRombel_SaranDanPilihan(t *testing.T) {
	kelas := []master.Kelas{
		{ID: 1, Nama: "7A", Tingkat: 7, JumlahAktif: 30},
		{ID: 2, Nama: "7B", Tingkat: 7, JumlahAktif: 28},
		{ID: 3, Nama: "8a", Tingkat: 8, JumlahAktif: 31},
		{ID: 4, Nama: "9A", Tingkat: 9, JumlahAktif: 29},
	}
	g := susunRombel(kelas, url.Values{"tujuan_2": {"3"}})
	if len(g) != 3 || g[0].Tingkat != 7 || g[0].JumlahAktif != 58 || len(g[0].Baris) != 2 {
		t.Fatalf("kelompok tingkat salah: %+v", g)
	}
	if g[0].Baris[0].Saran != "3" {
		t.Fatalf("saran 7A harus 8a (id 3), dapat %q", g[0].Baris[0].Saran)
	}
	if g[0].Baris[1].Saran != "" || g[0].Baris[1].Pilihan != "3" {
		t.Fatalf("7B: saran kosong (tak ada 8B) dan pilihan dipertahankan: %+v", g[0].Baris[1])
	}
	if g[1].Baris[0].Saran != "4" || g[2].Baris[0].Saran != nilaiLulus || !g[2].Baris[0].Puncak {
		t.Fatalf("saran 8a->9A dan 9A->lulus: %+v %+v", g[1].Baris[0], g[2].Baris[0])
	}
}

func TestBacaPetaRombel(t *testing.T) {
	peta, ok := bacaPetaRombel(url.Values{"aksi": {"petakan"}, "tujuan_1": {"3"}, "tujuan_2": {""}, "tujuan_4": {"lulus"}})
	if !ok || len(peta) != 2 {
		t.Fatalf("peta = %+v ok=%v", peta, ok)
	}
	sort.Slice(peta, func(i, j int) bool { return peta[i].AsalID < peta[j].AsalID })
	if peta[0] != (master.PetaRombel{AsalID: 1, TujuanID: 3}) || peta[1] != (master.PetaRombel{AsalID: 4, Lulus: true}) {
		t.Fatalf("peta salah: %+v", peta)
	}
	for _, salah := range []url.Values{{"tujuan_x": {"3"}}, {"tujuan_1": {"abc"}}, {"tujuan_1": {"0"}}} {
		if _, ok := bacaPetaRombel(salah); ok {
			t.Fatalf("%v harus ditolak", salah)
		}
	}
}

func TestPesanPetaRombel(t *testing.T) {
	if got := pesanPetaRombel(60, 30); got != "Pemetaan rombel selesai: 60 siswa pindah kelas dan 30 siswa diluluskan." {
		t.Fatal(got)
	}
	if got := pesanPetaRombel(0, 30); got != "Pemetaan rombel selesai: 30 siswa diluluskan." {
		t.Fatal(got)
	}
}
