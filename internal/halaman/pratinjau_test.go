package halaman_test

import (
	"encoding/hex"
	"fmt"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

func TestPratinjauMemori(t *testing.T) {
	sekarang := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	p := halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, 3, func() time.Time { return sekarang })

	baris := []master.BarisImpor{{Baris: 2, NIS: "001", Nama: "Ani", Kelas: "8A", PIN: "123456"}}

	t.Run("taruh ambil sekali pakai dan token 32 hex berbeda", func(t *testing.T) {
		tok1, err := p.Taruh(1, master.FormatCSV, baris)
		if err != nil {
			t.Fatalf("Taruh 1: %v", err)
		}
		tok2, err := p.Taruh(1, master.FormatCSV, baris)
		if err != nil {
			t.Fatalf("Taruh 2: %v", err)
		}
		if len(tok1) != 32 || len(tok2) != 32 || tok1 == tok2 {
			t.Fatalf("token tidak valid: tok1=%q tok2=%q", tok1, tok2)
		}
		if _, err := hex.DecodeString(tok1); err != nil {
			t.Fatalf("token bukan hex: %v", err)
		}

		// Pelaku lain -> false dan entri pemilik tetap ada.
		if _, _, ok := p.Ambil(2, tok1); ok {
			t.Fatalf("pelaku lain tidak boleh bisa mengambil token")
		}
		f, got, ok := p.Ambil(1, tok1)
		if !ok || f != master.FormatCSV || len(got) != 1 || got[0].NIS != "001" {
			t.Fatalf("Ambil pemilik gagal setelah dicoba pelaku lain: ok=%v f=%v got=%+v", ok, f, got)
		}
		// Ambil kedua -> false (sekali pakai).
		if _, _, ok := p.Ambil(1, tok1); ok {
			t.Fatalf("Ambil kedua seharusnya false")
		}
		// Bersihkan tok2.
		_, _, _ = p.Ambil(1, tok2)
	})

	t.Run("kedaluwarsa 15 menit + 1 detik", func(t *testing.T) {
		tok, err := p.Taruh(1, master.FormatXLSX, baris)
		if err != nil {
			t.Fatalf("Taruh: %v", err)
		}
		sekarang = sekarang.Add(halaman.UmurPratinjauImpor + time.Second)
		if _, _, ok := p.Ambil(1, tok); ok {
			t.Fatalf("token kedaluwarsa seharusnya false")
		}
	})

	t.Run("penuh maks+1 membuang entri tertua", func(t *testing.T) {
		t1, _ := p.Taruh(1, master.FormatCSV, []master.BarisImpor{{NIS: "1"}})
		sekarang = sekarang.Add(time.Second)
		t2, _ := p.Taruh(1, master.FormatCSV, []master.BarisImpor{{NIS: "2"}})
		sekarang = sekarang.Add(time.Second)
		t3, _ := p.Taruh(1, master.FormatCSV, []master.BarisImpor{{NIS: "3"}})
		sekarang = sekarang.Add(time.Second)
		t4, _ := p.Taruh(1, master.FormatCSV, []master.BarisImpor{{NIS: "4"}})

		if _, _, ok := p.Ambil(1, t1); ok {
			t.Fatalf("entri tertua t1 seharusnya terbuang saat penuh")
		}
		for _, tok := range []string{t2, t3, t4} {
			if _, _, ok := p.Ambil(1, tok); !ok {
				t.Fatalf("entri %q seharusnya masih ada", tok)
			}
		}
	})

	t.Run("konkuren 20 goroutine", func(t *testing.T) {
		pm := halaman.BaruPratinjauMemori(time.Minute, 50, time.Now)
		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				tok, err := pm.Taruh(uint64(idx+1), master.FormatCSV, []master.BarisImpor{{NIS: fmt.Sprintf("%d", idx)}})
				if err != nil {
					t.Errorf("Taruh goroutine %d: %v", idx, err)
					return
				}
				if _, _, ok := pm.Ambil(uint64(idx+1), tok); !ok {
					t.Errorf("Ambil goroutine %d gagal", idx)
				}
			}(i)
		}
		wg.Wait()
	})
}
