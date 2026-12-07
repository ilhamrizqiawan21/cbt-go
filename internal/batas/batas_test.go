package batas

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type jamPalsu struct {
	mu  sync.Mutex
	now time.Time
}

func baruJamPalsu() *jamPalsu {
	return &jamPalsu{now: time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)}
}

func (j *jamPalsu) Now() time.Time {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.now
}

func (j *jamPalsu) Maju(d time.Duration) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.now = j.now.Add(d)
}

func TestPembatas_KunciSetelahMaks(t *testing.T) {
	j := baruJamPalsu()
	p := Baru(5, time.Minute, j.Now)

	for i := 1; i <= 4; i++ {
		if sisa := p.Gagal("1:10"); sisa != 0 {
			t.Fatalf("Gagal ke-%d = %v, harap 0", i, sisa)
		}
	}
	if sisa := p.Gagal("1:10"); sisa != time.Minute {
		t.Fatalf("Gagal ke-5 = %v, harap 1m", sisa)
	}
	if sisa := p.Sisa("1:10"); sisa != time.Minute {
		t.Fatalf("Sisa tepat setelah terkunci = %v, harap 1m", sisa)
	}

	j.Maju(59 * time.Second)
	if sisa := p.Sisa("1:10"); sisa != time.Second {
		t.Fatalf("Sisa setelah 59 dtk = %v, harap 1s", sisa)
	}

	j.Maju(time.Second)
	if sisa := p.Sisa("1:10"); sisa != 0 {
		t.Fatalf("Sisa setelah 60 dtk = %v, harap 0", sisa)
	}
	if sisa := p.Gagal("1:10"); sisa != 0 {
		t.Fatalf("Gagal pertama setelah jeda berakhir = %v, harap 0", sisa)
	}
}

func TestPembatas_JendelaLewat(t *testing.T) {
	j := baruJamPalsu()
	p := Baru(5, time.Minute, j.Now)

	for i := 0; i < 4; i++ {
		if sisa := p.Gagal("1:10"); sisa != 0 {
			t.Fatalf("Gagal ke-%d = %v, harap 0", i+1, sisa)
		}
	}
	j.Maju(time.Minute + time.Second)
	if sisa := p.Gagal("1:10"); sisa != 0 {
		t.Fatalf("Gagal setelah jendela lewat = %v, harap 0", sisa)
	}
	// Butuh 4 kegagalan lagi (total 5 di jendela baru) untuk terkunci.
	for i := 0; i < 3; i++ {
		if sisa := p.Gagal("1:10"); sisa != 0 {
			t.Fatalf("Gagal lanjutan ke-%d = %v, harap 0", i+2, sisa)
		}
	}
	if sisa := p.Gagal("1:10"); sisa != time.Minute {
		t.Fatalf("Gagal ke-5 di jendela baru = %v, harap 1m", sisa)
	}
}

func TestPembatas_KunciTerpisahDanLupakan(t *testing.T) {
	j := baruJamPalsu()
	p := Baru(5, time.Minute, j.Now)

	for i := 0; i < 4; i++ {
		p.Gagal("1:10")
	}
	if sisa := p.Gagal("1:11"); sisa != 0 {
		t.Fatalf("kunci lain terpengaruh: %v", sisa)
	}
	p.Lupakan("1:10")
	for i := 0; i < 4; i++ {
		if sisa := p.Gagal("1:10"); sisa != 0 {
			t.Fatalf("setelah Lupakan, Gagal ke-%d = %v, harap 0", i+1, sisa)
		}
	}
}

func TestPembatas_SapuanMembersihkan(t *testing.T) {
	j := baruJamPalsu()
	p := Baru(5, time.Minute, j.Now)

	for i := 0; i < 1000; i++ {
		p.Gagal(fmt.Sprintf("kunci-%d", i))
	}
	j.Maju(2*time.Minute + time.Second)
	p.Gagal("kunci-baru")

	p.mu.Lock()
	n := len(p.data)
	p.mu.Unlock()
	if n != 1 {
		t.Fatalf("len(p.data) setelah sapuan = %d, harap 1", n)
	}
}

func TestPembatas_Paralel(t *testing.T) {
	j := baruJamPalsu()
	p := Baru(5, time.Minute, j.Now)

	const goroutine = 50
	var nol atomic.Int32
	var wg sync.WaitGroup
	wg.Add(goroutine)
	for i := 0; i < goroutine; i++ {
		go func() {
			defer wg.Done()
			if p.Gagal("bersama") == 0 {
				nol.Add(1)
			}
		}()
	}
	wg.Wait()

	if p.Sisa("bersama") <= 0 {
		t.Fatal("Sisa harus > 0 setelah 50 Gagal paralel")
	}
	if got := nol.Load(); got != 4 {
		t.Fatalf("jumlah Gagal yang mengembalikan 0 = %d, harap 4", got)
	}
}

func TestBaru_PanikKonfigurasiSalah(t *testing.T) {
	for _, tc := range []struct {
		nama string
		maks int
		jeda time.Duration
	}{
		{"maks 0", 0, time.Minute},
		{"jeda 0", 5, 0},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("harap panic untuk %s", tc.nama)
				}
			}()
			_ = Baru(tc.maks, tc.jeda, time.Now)
		})
	}
}
