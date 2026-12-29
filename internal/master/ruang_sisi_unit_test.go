package master

import (
	"errors"
	"testing"
)

// G-151: ruang bersisi hanya mengisi kiri dengan tingkat kiri dan kanan dengan tingkat kanan.
func TestSusunPenempatan_IkutSisi(t *testing.T) {
	var peserta []pesertaSusun
	for i := range 5 {
		peserta = append(peserta, pesertaSusun{SiswaID: uint64(100 + i), Tingkat: 7})
	}
	for i := range 3 {
		peserta = append(peserta, pesertaSusun{SiswaID: uint64(200 + i), Tingkat: 9})
	}
	ruang := []ruangSusun{{ID: 1, Bangku: 4, Kiri: 7, Kanan: 9}, {ID: 2, Bangku: 2}}
	hasil, ringkas, err := susunPenempatan(ruang, peserta)
	if err != nil {
		t.Fatal(err)
	}
	if len(hasil) != 8 {
		t.Fatalf("ditempatkan %d, harap 8", len(hasil))
	}
	tingkat := map[uint64]int{}
	for _, p := range peserta {
		tingkat[p.SiswaID] = p.Tingkat
	}
	diRuang2 := 0
	for _, k := range hasil {
		switch k.RuangID {
		case 1:
			harap := 7
			if k.Kursi%2 == 0 {
				harap = 9
			}
			if tingkat[k.SiswaID] != harap {
				t.Errorf("kursi %d berisi kelas %d, harap %d", k.Kursi, tingkat[k.SiswaID], harap)
			}
		case 2:
			diRuang2++
			if tingkat[k.SiswaID] != 7 {
				t.Errorf("ruang bebas berisi kelas %d, harap sisa kelas 7", tingkat[k.SiswaID])
			}
		}
	}
	if diRuang2 != 1 {
		t.Errorf("sisa di ruang bebas %d, harap 1", diRuang2)
	}
	if ringkas.Sendiri != 2 { // bangku 4 ruang 1 (hanya kiri) + satu siswa di ruang 2
		t.Errorf("sendiri %d, harap 2", ringkas.Sendiri)
	}
}

func TestSusunPenempatan_SisiPenuhDitolak(t *testing.T) {
	var peserta []pesertaSusun
	for i := range 5 {
		peserta = append(peserta, pesertaSusun{SiswaID: uint64(i + 1), Tingkat: 8})
	}
	_, _, err := susunPenempatan([]ruangSusun{{ID: 1, Bangku: 4, Kiri: 7, Kanan: 8}}, peserta)
	if !errors.Is(err, ErrKapasitasRuang) {
		t.Fatalf("err=%v, harap ErrKapasitasRuang (kelas 8 hanya punya 4 kursi)", err)
	}
}

func TestPasanganSisi(t *testing.T) {
	got := pasanganSisi([]int{16, 16, 16}, map[int]int{7: 40, 8: 20, 9: 36})
	harap := [][2]int{{7, 9}, {7, 8}, {7, 9}} // kebutuhan 40/20/36: kelas 7 dapat 3 sisi
	for i := range harap {
		if got[i] != harap[i] {
			t.Fatalf("ruang %d = %v, harap %v (semua %v)", i, got[i], harap[i], got)
		}
	}
	if p := pasanganSisi([]int{10}, map[int]int{7: 30}); p[0] != [2]int{} {
		t.Fatalf("satu jenjang harus bebas, dapat %v", p[0])
	}
}

func TestValidasiSisi(t *testing.T) {
	for _, c := range []struct {
		kiri, kanan int
		sah         bool
	}{{0, 0, true}, {7, 9, true}, {9, 7, true}, {7, 7, false}, {7, 0, false}, {6, 8, false}} {
		if err := validasiSisi(c.kiri, c.kanan); (err == nil) != c.sah {
			t.Errorf("sisi %d/%d err=%v", c.kiri, c.kanan, err)
		}
	}
}
