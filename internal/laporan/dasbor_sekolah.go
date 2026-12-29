package laporan

import (
	"context"
	"fmt"
)

// RingkasanSekolah adalah agregat cepat populasi siswa aktif dan pelanggaran hari ini
// untuk beranda admin (satu sumber kebenaran dari jam database CURDATE()).
type RingkasanSekolah struct {
	SiswaTotal         int
	SiswaAktif         int
	SiswaLaki          int
	SiswaPerempuan     int
	PelanggaranHariIni int
}

// RingkasanSekolah membaca rincian jumlah siswa aktif (termasuk L/P) dan total
// pelanggaran yang tercatat pada hari ini menurut jam database.
func (l *Layanan) RingkasanSekolah(ctx context.Context) (RingkasanSekolah, error) {
	var out RingkasanSekolah
	if err := l.conn.QueryRowContext(ctx, `SELECT
		COUNT(*),
		COALESCE(SUM(aktif = 1 AND lulus_pada IS NULL), 0),
		COALESCE(SUM(aktif = 1 AND lulus_pada IS NULL AND jenis_kelamin = 'L'), 0),
		COALESCE(SUM(aktif = 1 AND lulus_pada IS NULL AND jenis_kelamin = 'P'), 0)
	FROM siswa`).Scan(&out.SiswaTotal, &out.SiswaAktif, &out.SiswaLaki, &out.SiswaPerempuan); err != nil {
		return RingkasanSekolah{}, fmt.Errorf("laporan: ringkasan siswa sekolah: %w", err)
	}
	if err := l.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pelanggaran WHERE DATE(dicatat_pada) = CURDATE()`).Scan(&out.PelanggaranHariIni); err != nil {
		return RingkasanSekolah{}, fmt.Errorf("laporan: pelanggaran hari ini: %w", err)
	}
	return out, nil
}
