package auth

import (
	"sync"
	"time"
)

type catatanTebakan struct {
	nilai          map[string]struct{}
	awal           time.Time
	terkunciSampai time.Time
}

// tebakanBeda menghitung nilai BERBEDA yang gagal per kunci (IP) dalam satu jendela. Nilai yang
// sama berulang dihitung satu, jadi banyak siswa yang salah ketik PIN yang sama tidak mengunci
// IP, sedangkan penebak yang mencoba banyak PIN atau banyak NIS terkunci. Aman dipakai
// banyak goroutine.
type tebakanBeda struct {
	mu      sync.Mutex
	maks    int
	jendela time.Duration
	jeda    time.Duration
	jam     func() time.Time
	data    map[string]*catatanTebakan
	sapuan  time.Time
}

func baruTebakanBeda(maks int, jendela, jeda time.Duration, jam func() time.Time) *tebakanBeda {
	if jam == nil {
		jam = time.Now
	}
	return &tebakanBeda{maks: maks, jendela: jendela, jeda: jeda, jam: jam, data: map[string]*catatanTebakan{}, sapuan: jam()}
}

func (t *tebakanBeda) kedaluwarsa(c *catatanTebakan, now time.Time) bool {
	if !c.terkunciSampai.IsZero() {
		return !now.Before(c.terkunciSampai)
	}
	return now.Sub(c.awal) >= t.jendela
}

// Sisa mengembalikan sisa waktu kunci untuk kunci, 0 bila tidak terkunci.
func (t *tebakanBeda) Sisa(kunci string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.jam()
	c, ok := t.data[kunci]
	if !ok {
		return 0
	}
	if t.kedaluwarsa(c, now) {
		delete(t.data, kunci)
		return 0
	}
	if !c.terkunciSampai.IsZero() {
		return c.terkunciSampai.Sub(now)
	}
	return 0
}

// Catat mencatat satu kegagalan dengan nilai itu dan mengembalikan sisa kunci sesudahnya.
func (t *tebakanBeda) Catat(kunci, nilai string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.jam()
	if now.Sub(t.sapuan) >= t.jendela {
		for k, c := range t.data {
			if t.kedaluwarsa(c, now) {
				delete(t.data, k)
			}
		}
		t.sapuan = now
	}
	c, ok := t.data[kunci]
	if ok && t.kedaluwarsa(c, now) {
		delete(t.data, kunci)
		ok = false
	}
	if ok && !c.terkunciSampai.IsZero() {
		return c.terkunciSampai.Sub(now)
	}
	if !ok {
		c = &catatanTebakan{nilai: map[string]struct{}{}, awal: now}
		t.data[kunci] = c
	}
	c.nilai[nilai] = struct{}{}
	if len(c.nilai) >= t.maks {
		c.terkunciSampai = now.Add(t.jeda)
		c.nilai = nil
		return t.jeda
	}
	return 0
}
