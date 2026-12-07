package batas

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLaju_MaksLaluTolak(t *testing.T) {
	j := baruJamPalsu()
	l := BaruLaju(3, time.Minute, j.Now)

	for i := 1; i <= 3; i++ {
		if sisa := l.Ambil("192.168.1.10"); sisa != 0 {
			t.Fatalf("Ambil ke-%d = %v, harap 0", i, sisa)
		}
	}
	if sisa := l.Ambil("192.168.1.10"); sisa != time.Minute {
		t.Fatalf("Ambil ke-4 = %v, harap 1m", sisa)
	}
	if sisa := l.Ambil("192.168.1.20"); sisa != 0 {
		t.Fatalf("kunci lain ikut ditolak: %v", sisa)
	}
}

func TestLaju_JendelaBerganti(t *testing.T) {
	j := baruJamPalsu()
	l := BaruLaju(2, time.Minute, j.Now)

	if sisa := l.Ambil("ip-1"); sisa != 0 {
		t.Fatalf("Ambil ke-1 = %v, harap 0", sisa)
	}
	if sisa := l.Ambil("ip-1"); sisa != 0 {
		t.Fatalf("Ambil ke-2 = %v, harap 0", sisa)
	}
	if sisa := l.Ambil("ip-1"); sisa != time.Minute {
		t.Fatalf("Ambil ke-3 = %v, harap 1m", sisa)
	}

	j.Maju(59 * time.Second)
	if sisa := l.Ambil("ip-1"); sisa != time.Second {
		t.Fatalf("Ambil pada detik 59 = %v, harap 1s", sisa)
	}

	j.Maju(time.Second)
	if sisa := l.Ambil("ip-1"); sisa != 0 {
		t.Fatalf("Ambil jendela baru ke-1 = %v, harap 0", sisa)
	}
	if sisa := l.Ambil("ip-1"); sisa != 0 {
		t.Fatalf("Ambil jendela baru ke-2 = %v, harap 0", sisa)
	}
	if sisa := l.Ambil("ip-1"); sisa != time.Minute {
		t.Fatalf("Ambil jendela baru ke-3 = %v, harap 1m", sisa)
	}
}

func TestLaju_TidakMemperpanjang(t *testing.T) {
	j := baruJamPalsu()
	l := BaruLaju(2, time.Minute, j.Now)

	l.Ambil("ip-1")
	l.Ambil("ip-1")

	j.Maju(30 * time.Second)
	if sisa := l.Ambil("ip-1"); sisa != 30*time.Second {
		t.Fatalf("Ambil saat tertolak = %v, harap 30s", sisa)
	}

	j.Maju(29 * time.Second)
	if sisa := l.Ambil("ip-1"); sisa != time.Second {
		t.Fatalf("jendela ikut bergeser: sisa = %v, harap 1s", sisa)
	}

	j.Maju(time.Second)
	if sisa := l.Ambil("ip-1"); sisa != 0 {
		t.Fatalf("Ambil setelah jendela habis = %v, harap 0", sisa)
	}
}

func TestLaju_Sapuan(t *testing.T) {
	j := baruJamPalsu()
	l := BaruLaju(2, time.Minute, j.Now)

	for i := 0; i < 1000; i++ {
		l.Ambil(fmt.Sprintf("ip-%d", i))
	}
	j.Maju(time.Minute + time.Second)
	l.Ambil("ip-baru")

	l.mu.Lock()
	n := len(l.data)
	l.mu.Unlock()
	if n != 1 {
		t.Fatalf("len(l.data) setelah sapuan = %d, harap 1", n)
	}
}

func TestLaju_Paralel(t *testing.T) {
	j := baruJamPalsu()
	const maks = 25
	l := BaruLaju(maks, time.Minute, j.Now)

	const goroutine = 1000
	var lolos atomic.Int32
	var wg sync.WaitGroup
	wg.Add(goroutine)
	for i := 0; i < goroutine; i++ {
		go func() {
			defer wg.Done()
			if l.Ambil("bersama") == 0 {
				lolos.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := lolos.Load(); got != maks {
		t.Fatalf("jumlah percobaan lolos = %d, harap %d", got, maks)
	}
}

func TestBaruLaju_Panik(t *testing.T) {
	for _, tc := range []struct {
		nama    string
		maks    int
		jendela time.Duration
	}{
		{"maks nol", 0, time.Minute},
		{"maks negatif", -1, time.Minute},
		{"jendela nol", 1, 0},
		{"jendela negatif", 1, -time.Second},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("harap panic")
				}
			}()
			BaruLaju(tc.maks, tc.jendela, nil)
		})
	}
	if l := BaruLaju(1, time.Minute, nil); l == nil {
		t.Fatal("BaruLaju dengan jam nil mengembalikan nil")
	}
}
