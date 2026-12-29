package laporan

import (
	"context"
	"fmt"

	"cbt-go/internal/auth"
)

type BarisRekapPelanggaran struct {
	NIS    string
	Nama   string
	Kelas  string
	Jenis  string
	Jumlah int
}

func (l *Layanan) RekapPelanggaran(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]BarisRekapPelanggaran, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT sw.nomor_peserta, sw.nama, k.nama, pl.jenis, COUNT(*)
		FROM sesi_ujian su
		JOIN pelanggaran pl ON pl.sesi_id = su.id
		JOIN siswa sw ON sw.id = su.siswa_id
		LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = su.ujian_id AND r.siswa_id = su.siswa_id
		JOIN kelas k ON k.id = COALESCE(r.kelas_id, sw.kelas_id)
		WHERE su.ujian_id = ?
		GROUP BY sw.nomor_peserta, sw.nama, k.nama, pl.jenis
		ORDER BY k.nama, sw.nama, sw.nomor_peserta, pl.jenis`, ujianID)
	if err != nil {
		return nil, fmt.Errorf("laporan: muat rekap pelanggaran: %w", err)
	}
	defer rs.Close()
	var hasil []BarisRekapPelanggaran
	for rs.Next() {
		var b BarisRekapPelanggaran
		if err := rs.Scan(&b.NIS, &b.Nama, &b.Kelas, &b.Jenis, &b.Jumlah); err != nil {
			return nil, fmt.Errorf("laporan: baca rekap pelanggaran: %w", err)
		}
		hasil = append(hasil, b)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: iterasi rekap pelanggaran: %w", err)
	}
	return hasil, nil
}
