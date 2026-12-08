package sesi

import (
	"context"
	"database/sql"
	"fmt"
)

// LayananDB dilengkapi bertahap sesuai tiket implementasi setiap method Layanan.
type LayananDB struct {
	conn  *sql.DB
	akses PemeriksaAkses
}

func BaruLayananDB(conn *sql.DB, a PemeriksaAkses) *LayananDB {
	return &LayananDB{conn: conn, akses: a}
}

type pembacaInfo interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func bacaInfo(ctx context.Context, q pembacaInfo, sesiID uint64) (Info, error) {
	var out Info
	var cara sql.NullString
	err := q.QueryRowContext(ctx, `SELECT s.id,s.ujian_id,s.status,s.cara_selesai,s.batas_waktu,
 GREATEST(0,TIMESTAMPDIFF(SECOND,NOW(),s.batas_waktu)),
 `+hitungPelanggaranSQL+`,
 u.batas_pelanggaran
 FROM sesi_ujian s JOIN ujian u ON u.id=s.ujian_id WHERE s.id=?`, sesiID).Scan(&out.SesiID, &out.UjianID, &out.Status, &cara, &out.BatasWaktu, &out.SisaDetik, &out.Pelanggaran, &out.BatasPelanggaran)
	if err != nil {
		return Info{}, fmt.Errorf("sesi: baca info: %w", err)
	}
	out.CaraSelesai = CaraSelesai(cara.String)
	return out, nil
}

const hitungPelanggaranSQL = `(SELECT COUNT(*) FROM pelanggaran p WHERE p.sesi_id=s.id
 AND p.dicatat_pada>COALESCE((SELECT MAX(b.dibuka_pada) FROM buka_kunci b WHERE b.sesi_id=s.id),'1000-01-01'))`
