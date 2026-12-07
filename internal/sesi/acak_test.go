package sesi

import (
	"cbt-go/internal/bank"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func cekAcak[T comparable](t *testing.T, input []T, panggil func(uint64, uint64, bool) []T) {
	t.Helper()
	asli := slices.Clone(input)
	a, b := panggil(42, 10, true), panggil(42, 10, true)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("seed sama menghasilkan urutan berbeda")
	}
	if reflect.DeepEqual(a, panggil(44, 10, true)) {
		t.Fatal("seed berbeda menghasilkan urutan sama")
	}
	if reflect.DeepEqual(a, panggil(42, 11, true)) {
		t.Fatal("salt berbeda menghasilkan urutan sama")
	}
	counts := map[T]int{}
	for _, v := range input {
		counts[v]++
	}
	for _, v := range a {
		counts[v]--
	}
	for _, n := range counts {
		if n != 0 {
			t.Fatal("bukan permutasi input")
		}
	}
	if len(a) != len(input) {
		t.Fatal("jumlah elemen berubah")
	}
	if !reflect.DeepEqual(input, asli) {
		t.Fatal("input berubah saat diacak")
	}
	c := panggil(42, 10, false)
	if !reflect.DeepEqual(c, input) {
		t.Fatal("acak=false mengubah urutan")
	}
	a[0] = input[1]
	c[0] = input[1]
	if !reflect.DeepEqual(input, asli) {
		t.Fatal("hasil berbagi backing array dengan input")
	}
}
func TestUrutkanSoal(t *testing.T) {
	in := make([]uint64, 30)
	for i := range in {
		in[i] = uint64(i + 1)
	}
	// UrutkanSoal selalu memakai salt nol; pengujian salt milik fungsi opsi.
	asli := slices.Clone(in)
	a := UrutkanSoal(42, in, true)
	if !slices.Equal(a, UrutkanSoal(42, in, true)) || slices.Equal(a, UrutkanSoal(43, in, true)) {
		t.Fatal("seed tidak deterministik/berbeda")
	}
	sorted := slices.Clone(a)
	slices.Sort(sorted)
	if !slices.Equal(sorted, in) {
		t.Fatal("bukan permutasi")
	}
	if !slices.Equal(in, asli) {
		t.Fatal("input dimutasi")
	}
	b := UrutkanSoal(42, in, false)
	if !slices.Equal(b, in) {
		t.Fatal("acak=false")
	}
	a[0] = 99
	b[0] = 99
	if !slices.Equal(in, asli) {
		t.Fatal("hasil berbagi input")
	}
	for _, empty := range [][]uint64{nil, {}} {
		for _, acak := range []bool{false, true} {
			if len(UrutkanSoal(42, empty, acak)) != 0 {
				t.Fatal("input kosong")
			}
		}
	}
}
func TestAcakOpsiPG(t *testing.T) {
	in := []bank.OpsiPG{{ID: "A", Teks: "satu"}, {ID: "B", Teks: "dua"}, {ID: "C", Teks: "tiga"}, {ID: "D", Teks: "empat"}}
	cekAcak(t, in, func(seed, salt uint64, acak bool) []bank.OpsiPG { return AcakOpsiPG(seed, salt, in, acak) })
	for _, in := range [][]bank.OpsiPG{nil, {}} {
		for _, acak := range []bool{false, true} {
			if len(AcakOpsiPG(42, 10, in, acak)) != 0 {
				t.Fatal("input kosong")
			}
		}
	}
}
func TestAcakKanan(t *testing.T) {
	o := bank.OpsiJodoh{Kiri: []bank.ItemJodoh{{ID: "k1", Teks: "kiri"}}}
	for i := range 30 {
		o.Kanan = append(o.Kanan, bank.ItemJodoh{ID: fmt.Sprint(i), Teks: fmt.Sprint("kanan ", i)})
	}
	cekAcak(t, o.Kanan, func(seed, salt uint64, acak bool) []bank.ItemJodoh {
		got := AcakKanan(seed, salt, o, acak)
		if !reflect.DeepEqual(got.Kiri, o.Kiri) {
			t.Fatal("Kiri berubah")
		}
		got.Kiri[0].Teks = "ubah"
		if o.Kiri[0].Teks != "kiri" {
			t.Fatal("Kiri berbagi input")
		}
		return got.Kanan
	})
	for _, o := range []bank.OpsiJodoh{{}, {Kiri: []bank.ItemJodoh{}, Kanan: []bank.ItemJodoh{}}} {
		for _, acak := range []bool{false, true} {
			got := AcakKanan(42, 10, o, acak)
			if len(got.Kiri) != 0 || len(got.Kanan) != 0 {
				t.Fatal("input kosong")
			}
		}
	}
}
func TestAcak_Golden(t *testing.T) {
	got := UrutkanSoal(42, []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, true)
	want := []uint64{4, 3, 6, 7, 5, 2, 1, 8, 10, 9}
	if !slices.Equal(got, want) {
		t.Fatalf("algoritme berubah: got %v, want %v", got, want)
	}
}
