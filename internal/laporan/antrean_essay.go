package laporan

import (
	"context"
	"fmt"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
)

// BarisAntreanEssay adalah satu ujian yang masih punya jawaban essay belum dinilai.
type BarisAntreanEssay struct {
	UjianID  uint64
	Judul    string
	Mapel    string
	Selesai  time.Time
	Menunggu int // sesi selesai berstatus menunggu_essay
	Dikirim  int // seluruh sesi selesai
}

// AntreanEssay membaca ujian yang punya sesi selesai berstatus menunggu_essay, dengan SATU
// query agregat. Admin semua ujian; guru hanya ujian mapel yang diampunya. Ujian dengan
// antrean terbanyak di atas.
func (l *Layanan) AntreanEssay(ctx context.Context, p auth.Pelaku) ([]BarisAntreanEssay, error) {
	if p.Peran != auth.PeranAdmin && p.Peran != auth.PeranGuru {
		return nil, akses.ErrTidakBerwenang
	}
	batas, args := batasUjian(p, "u")
	rs, err := l.conn.QueryContext(ctx, `
SELECT u.id, u.judul, m.nama, u.selesai, SUM(s.status_koreksi = 'menunggu_essay'), COUNT(*)
FROM ujian u
JOIN mapel m ON m.id = u.mapel_id
JOIN sesi_ujian s ON s.ujian_id = u.id AND s.status = 'selesai'
WHERE 1=1`+batas+`
GROUP BY u.id, u.judul, m.nama, u.selesai
HAVING SUM(s.status_koreksi = 'menunggu_essay') > 0
ORDER BY SUM(s.status_koreksi = 'menunggu_essay') DESC, u.selesai DESC, u.id DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("laporan: antrean essay: %w", err)
	}
	defer rs.Close()
	hasil := []BarisAntreanEssay{}
	for rs.Next() {
		var b BarisAntreanEssay
		if err := rs.Scan(&b.UjianID, &b.Judul, &b.Mapel, &b.Selesai, &b.Menunggu, &b.Dikirim); err != nil {
			return nil, fmt.Errorf("laporan: baca antrean essay: %w", err)
		}
		hasil = append(hasil, b)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: antrean essay: %w", err)
	}
	return hasil, nil
}
