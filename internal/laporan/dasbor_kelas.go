package laporan

import (
	"context"
	"fmt"
	"strings"
)

// StatusKelas adalah rincian kehadiran satu kelas di satu ujian (UI-15): berapa yang
// sudah selesai dan berapa yang belum. Peserta mengikuti aturan StatusUjian (siswa aktif
// di kelas ujian_kelas digabung siswa mana pun yang punya sesi), dikelompokkan menurut
// kelas siswa saat ini.
type StatusKelas struct {
	KelasID     uint64
	NamaKelas   string
	Peserta     int
	Selesai     int
	Mengerjakan int
	Terkunci    int
	BelumMulai  int
}

// StatusKelas mengembalikan rincian per kelas untuk tiap ujian, urut nama kelas.
func (l *Layanan) StatusKelas(ctx context.Context, ids []uint64) (map[uint64][]StatusKelas, error) {
	hasil := make(map[uint64][]StatusKelas, len(ids))
	if len(ids) == 0 {
		return hasil, nil
	}
	tanda := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	arg := make([]any, 0, 2*len(ids))
	for range 2 {
		for _, id := range ids {
			arg = append(arg, id)
		}
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT x.ujian_id, k.id, k.nama, COUNT(*),
		COALESCE(SUM(s.status = 'selesai'), 0),
		COALESCE(SUM(s.status = 'sedang_ujian'), 0),
		COALESCE(SUM(s.status = 'keluar_paksa'), 0)
	FROM (
		SELECT uk.ujian_id, sw.id AS siswa_id FROM ujian_kelas uk
		JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif
		WHERE uk.ujian_id IN (`+tanda+`)
		UNION
		SELECT ujian_id, siswa_id FROM sesi_ujian WHERE ujian_id IN (`+tanda+`)
	) x
	JOIN siswa sw ON sw.id = x.siswa_id
	JOIN kelas k ON k.id = sw.kelas_id
	LEFT JOIN sesi_ujian s ON s.ujian_id = x.ujian_id AND s.siswa_id = x.siswa_id
	GROUP BY x.ujian_id, k.id, k.nama
	ORDER BY x.ujian_id, k.nama`, arg...)
	if err != nil {
		return nil, fmt.Errorf("laporan: status kelas: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var id uint64
		var k StatusKelas
		if err := rs.Scan(&id, &k.KelasID, &k.NamaKelas, &k.Peserta, &k.Selesai, &k.Mengerjakan, &k.Terkunci); err != nil {
			return nil, fmt.Errorf("laporan: baca status kelas: %w", err)
		}
		k.BelumMulai = max(k.Peserta-k.Selesai-k.Mengerjakan-k.Terkunci, 0)
		hasil[id] = append(hasil[id], k)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: status kelas: %w", err)
	}
	return hasil, nil
}
