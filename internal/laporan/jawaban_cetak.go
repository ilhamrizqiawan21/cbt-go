package laporan

import (
	"context"
	"fmt"

	"cbt-go/internal/auth"
)

type BarisJawabanCetak struct {
	Urutan    int
	Soal      string
	Jawaban   string
	SkorEssay string
}

func (l *Layanan) JawabanCetak(ctx context.Context, p auth.Pelaku, ujianID, sesiID uint64) ([]BarisJawabanCetak, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT so.urutan, so.pertanyaan, COALESCE(NULLIF(JSON_UNQUOTE(j.isi),'null'),''),
		COALESCE(CAST(LEAST(ne.skor,so.bobot) AS CHAR),'')
		FROM sesi_ujian su
		JOIN soal so ON so.ujian_id=su.ujian_id
		LEFT JOIN jawaban j ON j.sesi_id=su.id AND j.soal_id=so.id
		LEFT JOIN nilai_essay ne ON ne.sesi_id=su.id AND ne.soal_id=so.id AND so.tipe IN ('essay_kertas','essay_ketik')
		WHERE su.ujian_id=? AND su.id=? AND su.status='selesai'
		ORDER BY so.urutan, so.id`, ujianID, sesiID)
	if err != nil {
		return nil, fmt.Errorf("laporan: muat rincian jawaban: %w", err)
	}
	defer rs.Close()
	var hasil []BarisJawabanCetak
	for rs.Next() {
		var b BarisJawabanCetak
		if err := rs.Scan(&b.Urutan, &b.Soal, &b.Jawaban, &b.SkorEssay); err != nil {
			return nil, fmt.Errorf("laporan: baca rincian jawaban: %w", err)
		}
		hasil = append(hasil, b)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: iterasi rincian jawaban: %w", err)
	}
	return hasil, nil
}
