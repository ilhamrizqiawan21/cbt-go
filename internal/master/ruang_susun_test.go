package master

import (
	"errors"
	"testing"
)

// pesertaUji membuat peserta urut tingkat dengan jumlah per tingkat yang diminta.
func pesertaUji(jumlah map[int]int) []pesertaSusun {
	var out []pesertaSusun
	id := uint64(1)
	for _, t := range []int{7, 8, 9} {
		for i := 0; i < jumlah[t]; i++ {
			out = append(out, pesertaSusun{SiswaID: id, Tingkat: t})
			id++
		}
	}
	return out
}

// periksaSusun memastikan setiap siswa mendapat tepat satu kursi sah dan mengembalikan
// jumlah bangku berisi dua siswa sejenjang.
func periksaSusun(t *testing.T, ruang []ruangSusun, peserta []pesertaSusun, hasil []kursiSusun) int {
	t.Helper()
	tingkat := map[uint64]int{}
	for _, p := range peserta {
		tingkat[p.SiswaID] = p.Tingkat
	}
	bangku := map[uint64]int{}
	for _, r := range ruang {
		bangku[r.ID] = r.Bangku
	}
	if len(hasil) != len(peserta) {
		t.Fatalf("ditempatkan %d, harap %d", len(hasil), len(peserta))
	}
	dipakai := map[[2]uint64]uint64{}
	sudah := map[uint64]bool{}
	for _, k := range hasil {
		if sudah[k.SiswaID] {
			t.Fatalf("siswa %d ditempatkan dua kali", k.SiswaID)
		}
		sudah[k.SiswaID] = true
		if k.Kursi < 1 || k.Kursi > bangku[k.RuangID]*2 {
			t.Fatalf("kursi %d di luar ruang %d", k.Kursi, k.RuangID)
		}
		kunci := [2]uint64{k.RuangID, uint64(k.Kursi)}
		if _, ada := dipakai[kunci]; ada {
			t.Fatalf("kursi %v dipakai dua siswa", kunci)
		}
		dipakai[kunci] = k.SiswaID
	}
	sejenjang := 0
	for kunci, kiri := range dipakai {
		if kunci[1]%2 == 0 {
			continue
		}
		if kanan, ada := dipakai[[2]uint64{kunci[0], kunci[1] + 1}]; ada && tingkat[kiri] == tingkat[kanan] {
			sejenjang++
		}
	}
	return sejenjang
}

func TestSusunPenempatan_TigaJenjangSeimbang(t *testing.T) {
	ruang := []ruangSusun{{ID: 1, Bangku: 20}, {ID: 2, Bangku: 20}, {ID: 3, Bangku: 20}}
	peserta := pesertaUji(map[int]int{7: 36, 8: 38, 9: 40})
	hasil, ringkas, err := susunPenempatan(ruang, peserta)
	if err != nil {
		t.Fatal(err)
	}
	if n := periksaSusun(t, ruang, peserta, hasil); n != 0 || ringkas.Sejenjang != 0 || ringkas.Sendiri != 0 {
		t.Fatalf("sejenjang %d ringkas %+v, harap semua bangku campur jenjang", n, ringkas)
	}
}

func TestSusunPenempatan_DuaJenjang(t *testing.T) {
	for _, pasangan := range [][2]int{{7, 9}, {8, 9}, {7, 8}} {
		ruang := []ruangSusun{{ID: 1, Bangku: 16}, {ID: 2, Bangku: 16}}
		peserta := pesertaUji(map[int]int{pasangan[0]: 30, pasangan[1]: 30})
		hasil, ringkas, err := susunPenempatan(ruang, peserta)
		if err != nil {
			t.Fatal(err)
		}
		if n := periksaSusun(t, ruang, peserta, hasil); n != 0 || ringkas.Sejenjang != 0 {
			t.Fatalf("%v: sejenjang %d", pasangan, n)
		}
	}
}

// Satu jenjang dominan: sisa jenjang itu duduk sendiri selama kursi cukup.
func TestSusunPenempatan_JenjangDominanDudukSendiri(t *testing.T) {
	ruang := []ruangSusun{{ID: 1, Bangku: 30}}
	peserta := pesertaUji(map[int]int{7: 5, 9: 25})
	hasil, ringkas, err := susunPenempatan(ruang, peserta)
	if err != nil {
		t.Fatal(err)
	}
	if n := periksaSusun(t, ruang, peserta, hasil); n != 0 || ringkas.Sejenjang != 0 || ringkas.Sendiri != 20 {
		t.Fatalf("sejenjang %d ringkas %+v, harap 0 sejenjang dan 20 duduk sendiri", n, ringkas)
	}
}

// Kursi pas-pasan: sisa jenjang dominan terpaksa sebangku dan dilaporkan.
func TestSusunPenempatan_KursiPasDilaporkan(t *testing.T) {
	ruang := []ruangSusun{{ID: 1, Bangku: 15}}
	peserta := pesertaUji(map[int]int{7: 5, 9: 25})
	hasil, ringkas, err := susunPenempatan(ruang, peserta)
	if err != nil {
		t.Fatal(err)
	}
	n := periksaSusun(t, ruang, peserta, hasil)
	if n != 10 || ringkas.Sejenjang != 10 {
		t.Fatalf("sejenjang %d ringkas %+v, harap 10", n, ringkas)
	}
}

func TestSusunPenempatan_KapasitasKurang(t *testing.T) {
	_, _, err := susunPenempatan([]ruangSusun{{ID: 1, Bangku: 2}}, pesertaUji(map[int]int{7: 3, 8: 2}))
	if !errors.Is(err, ErrKapasitasRuang) {
		t.Fatalf("err %v, harap ErrKapasitasRuang", err)
	}
	if _, _, err := susunPenempatan(nil, pesertaUji(map[int]int{7: 1})); !errors.Is(err, ErrKapasitasRuang) {
		t.Fatalf("tanpa ruang: %v", err)
	}
	if hasil, _, err := susunPenempatan(nil, nil); err != nil || len(hasil) != 0 {
		t.Fatalf("tanpa siswa: %v %v", hasil, err)
	}
}

// Urutan dalam satu jenjang dipertahankan (kelas lalu nama dari pemanggil), sehingga
// siswa satu kelas berurutan di denah.
func TestSusunPenempatan_UrutanDalamJenjangTetap(t *testing.T) {
	ruang := []ruangSusun{{ID: 1, Bangku: 10}}
	peserta := pesertaUji(map[int]int{7: 10, 8: 10})
	hasil, _, err := susunPenempatan(ruang, peserta)
	if err != nil {
		t.Fatal(err)
	}
	terakhir := map[int]uint64{}
	tingkat := map[uint64]int{}
	for _, p := range peserta {
		tingkat[p.SiswaID] = p.Tingkat
	}
	for _, k := range hasil {
		tg := tingkat[k.SiswaID]
		if k.SiswaID < terakhir[tg] {
			t.Fatalf("urutan jenjang %d tidak dipertahankan", tg)
		}
		terakhir[tg] = k.SiswaID
	}
}
