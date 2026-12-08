package halaman

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"sync"
	"time"

	"cbt-go/internal/master"
)

type entriPratinjau struct {
	token      string
	pelakuID   uint64
	format     master.FormatImpor
	baris      []master.BarisImpor
	dibuatPada time.Time
}

type pratinjauMemori struct {
	mu   sync.Mutex
	umur time.Duration
	maks int
	jam  func() time.Time
	list []entriPratinjau
}

// BaruPratinjauMemori membuat penyimpan pratinjau impor di memori proses (G-074).
func BaruPratinjauMemori(umur time.Duration, maks int, jam func() time.Time) PenyimpanPratinjau {
	if jam == nil {
		jam = time.Now
	}
	if maks < 1 {
		maks = 1
	}
	return &pratinjauMemori{
		umur: umur,
		maks: maks,
		jam:  jam,
	}
}

func (p *pratinjauMemori) buangKedaluwarsaLocked(kini time.Time) {
	batas := kini.Add(-p.umur)
	n := 0
	for _, e := range p.list {
		if e.dibuatPada.After(batas) {
			p.list[n] = e
			n++
		}
	}
	clear(p.list[n:])
	p.list = p.list[:n]
}

func (p *pratinjauMemori) Taruh(pelakuID uint64, f master.FormatImpor, baris []master.BarisImpor) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("halaman: buat token pratinjau: %w", err)
	}
	token := hex.EncodeToString(b)
	salinan := slices.Clone(baris)
	kini := p.jam()

	p.mu.Lock()
	defer p.mu.Unlock()

	p.buangKedaluwarsaLocked(kini)
	if len(p.list) >= p.maks {
		copy(p.list, p.list[1:])
		p.list[len(p.list)-1] = entriPratinjau{}
		p.list = p.list[:len(p.list)-1]
	}
	p.list = append(p.list, entriPratinjau{
		token:      token,
		pelakuID:   pelakuID,
		format:     f,
		baris:      salinan,
		dibuatPada: kini,
	})
	return token, nil
}

func (p *pratinjauMemori) Ambil(pelakuID uint64, token string) (master.FormatImpor, []master.BarisImpor, bool) {
	if token == "" {
		return "", nil, false
	}
	kini := p.jam()

	p.mu.Lock()
	defer p.mu.Unlock()

	p.buangKedaluwarsaLocked(kini)
	for i, e := range p.list {
		if e.token != token {
			continue
		}
		if e.pelakuID != pelakuID {
			return "", nil, false
		}
		p.list = append(p.list[:i], p.list[i+1:]...)
		return e.format, e.baris, true
	}
	return "", nil, false
}
