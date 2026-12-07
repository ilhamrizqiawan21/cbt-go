package batas

import (
	"sync"
	"time"
)

type jendelaLaju struct {
	jumlah   int
	berakhir time.Time
}

// Laju menghitung semua percobaan per kunci dalam jendela tetap (G-048).
// Aman dipakai banyak goroutine (sync.Mutex). Catatan yang jendelanya lewat
// disapu paling sering sekali per jendela, O(n), tanpa goroutine.
type Laju struct {
	mu             sync.Mutex
	maks           int
	jendela        time.Duration
	jam            func() time.Time
	data           map[string]*jendelaLaju
	sapuanTerakhir time.Time
}

// BaruLaju membuat Laju. Panik bila maks < 1 atau jendela <= 0; jam nil memakai time.Now.
func BaruLaju(maks int, jendela time.Duration, jam func() time.Time) *Laju {
	if maks < 1 || jendela <= 0 {
		panic("batas: maks harus >= 1 dan jendela harus > 0")
	}
	if jam == nil {
		jam = time.Now
	}
	return &Laju{
		maks:           maks,
		jendela:        jendela,
		jam:            jam,
		data:           make(map[string]*jendelaLaju),
		sapuanTerakhir: jam(),
	}
}

// Ambil mencatat satu percobaan. Mengembalikan 0 bila percobaan ini ke-1..maks
// dalam jendela berjalan; selain itu mengembalikan sisa waktu sampai jendela
// berganti (> 0) tanpa menghitung ulang atau memperpanjang jendela.
func (l *Laju) Ambil(kunci string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.jam()
	if now.Sub(l.sapuanTerakhir) >= l.jendela {
		for k, j := range l.data {
			if !now.Before(j.berakhir) {
				delete(l.data, k)
			}
		}
		l.sapuanTerakhir = now
	}

	j, ok := l.data[kunci]
	if !ok || !now.Before(j.berakhir) {
		l.data[kunci] = &jendelaLaju{
			jumlah:   1,
			berakhir: now.Add(l.jendela),
		}
		return 0
	}
	if j.jumlah >= l.maks {
		return j.berakhir.Sub(now)
	}
	j.jumlah++
	return 0
}
