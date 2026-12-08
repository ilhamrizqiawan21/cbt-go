// Package batas menghitung kegagalan per kunci di memori proses (G-044).
// Aman dipakai banyak goroutine (sync.Mutex). Bukan untuk keputusan bisnis:
// hanya penahan tebak-tebakan, hilang saat restart dan itu disengaja.
package batas

import (
	"strings"
	"sync"
	"time"
)

type catatan struct {
	jumlah         int
	awal           time.Time
	terkunciSampai time.Time
}

// Pembatas mengunci kunci selama jeda setelah maks kegagalan dalam satu jendela jeda.
type Pembatas struct {
	mu             sync.Mutex
	maks           int
	jeda           time.Duration
	jam            func() time.Time
	data           map[string]*catatan
	sapuanTerakhir time.Time
}

// Baru membuat Pembatas. Panik bila maks < 1 atau jeda <= 0.
func Baru(maks int, jeda time.Duration, jam func() time.Time) *Pembatas {
	if maks < 1 || jeda <= 0 {
		panic("batas: maks harus >= 1 dan jeda harus > 0")
	}
	if jam == nil {
		jam = time.Now
	}
	return &Pembatas{
		maks:           maks,
		jeda:           jeda,
		jam:            jam,
		data:           make(map[string]*catatan),
		sapuanTerakhir: jam(),
	}
}

func (p *Pembatas) kedaluwarsa(c *catatan, now time.Time) bool {
	if !c.terkunciSampai.IsZero() {
		return !now.Before(c.terkunciSampai)
	}
	return now.Sub(c.awal) >= p.jeda
}

// Sisa mengembalikan sisa waktu terkunci untuk kunci, 0 bila tidak terkunci.
func (p *Pembatas) Sisa(kunci string) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.jam()
	c, ok := p.data[kunci]
	if !ok {
		return 0
	}
	if p.kedaluwarsa(c, now) {
		delete(p.data, kunci)
		return 0
	}
	if !c.terkunciSampai.IsZero() {
		return c.terkunciSampai.Sub(now)
	}
	return 0
}

// Gagal mencatat satu kegagalan dan mengembalikan sisa waktu terkunci sesudah pencatatan.
func (p *Pembatas) Gagal(kunci string) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.jam()
	if now.Sub(p.sapuanTerakhir) >= p.jeda {
		for k, c := range p.data {
			if p.kedaluwarsa(c, now) {
				delete(p.data, k)
			}
		}
		p.sapuanTerakhir = now
	}

	c, ok := p.data[kunci]
	if ok && p.kedaluwarsa(c, now) {
		delete(p.data, kunci)
		ok = false
	}
	if ok && !c.terkunciSampai.IsZero() {
		return c.terkunciSampai.Sub(now)
	}
	if !ok {
		c = &catatan{awal: now}
		p.data[kunci] = c
	}

	c.jumlah++
	if c.jumlah >= p.maks {
		c.terkunciSampai = now.Add(p.jeda)
		return p.jeda
	}
	return 0
}

// Lupakan menghapus catatan kunci (dipanggil saat percobaan berhasil).
func (p *Pembatas) Lupakan(kunci string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.data, kunci)
}

// LupakanAwalan menghapus semua catatan yang kuncinya diawali awalan. Aman paralel.
func (p *Pembatas) LupakanAwalan(awalan string) {
	if awalan == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for k := range p.data {
		if strings.HasPrefix(k, awalan) {
			delete(p.data, k)
		}
	}
}
