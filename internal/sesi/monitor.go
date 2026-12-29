package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/auth"
)

// KueriMonitor adalah jumlah statement SQL pada Monitor untuk admin (1 kepala + 1 baris).
const KueriMonitor = 2

const kueriBarisMonitor = `
SELECT
	p.id,
	p.nis,
 p.nomor_peserta,
	p.nama,
	k.nama,
	COALESCE(su.id, 0),
	COALESCE(su.status, 'belum_mulai'),
	COALESCE(su.cara_selesai, ''),
	COALESCE(su.device_type, ''),
	COALESCE(jw.jml, 0),
	CASE
		WHEN su.id IS NULL OR su.status IN ('belum_mulai', 'selesai') THEN 0
		ELSE GREATEST(0, TIMESTAMPDIFF(SECOND, NOW(), su.batas_waktu))
	END AS sisa_detik,
	COALESCE(pl.jml, 0),
	CASE
		WHEN su.status IN ('sedang_ujian', 'keluar_paksa')
			AND su.terakhir_aktif > NOW() - INTERVAL ? SECOND THEN TRUE
		ELSE FALSE
	END AS online,
	CASE
		WHEN su.terakhir_aktif IS NULL THEN -1
		ELSE GREATEST(0, TIMESTAMPDIFF(SECOND, su.terakhir_aktif, NOW()))
	END AS detik_tak_aktif,
	COALESCE(su.pindah_perangkat, 0),
	COALESCE(su.putus_jumlah, 0),
	COALESCE(su.putus_terlama_detik, 0)
FROM (
	SELECT s.id, s.nis, s.nomor_peserta, s.nama, s.kelas_id
	FROM siswa s
	JOIN ujian_kelas uk ON uk.kelas_id = s.kelas_id AND uk.ujian_id = ?
	WHERE s.aktif = TRUE
	UNION
	SELECT s.id, s.nis, s.nomor_peserta, s.nama, s.kelas_id
	FROM siswa s
	JOIN sesi_ujian su0 ON su0.siswa_id = s.id AND su0.ujian_id = ?
) p
JOIN kelas k ON k.id = p.kelas_id
LEFT JOIN sesi_ujian su ON su.ujian_id = ? AND su.siswa_id = p.id
LEFT JOIN (
	SELECT j.sesi_id, COUNT(*) AS jml
	FROM jawaban j
	JOIN sesi_ujian su2 ON su2.id = j.sesi_id AND su2.ujian_id = ?
	WHERE j.isi IS NOT NULL AND JSON_TYPE(j.isi) <> 'NULL'
	GROUP BY j.sesi_id
) jw ON jw.sesi_id = su.id
LEFT JOIN (
	SELECT p2.sesi_id, COUNT(*) AS jml
	FROM pelanggaran p2
	JOIN sesi_ujian su3 ON su3.id = p2.sesi_id AND su3.ujian_id = ?
	LEFT JOIN (
		SELECT b.sesi_id, MAX(b.dibuka_pada) AS maks_buka
		FROM buka_kunci b
		JOIN sesi_ujian su4 ON su4.id = b.sesi_id AND su4.ujian_id = ?
		GROUP BY b.sesi_id
	) bk ON bk.sesi_id = p2.sesi_id
	WHERE p2.dicatat_pada > COALESCE(bk.maks_buka, '1000-01-01')
	GROUP BY p2.sesi_id
) pl ON pl.sesi_id = su.id
ORDER BY k.nama ASC, p.nama ASC, p.id ASC
LIMIT ?`

// Monitor membaca keadaan semua peserta satu ujian untuk pengawas (baca-saja, tanpa kunci).
func (l *LayananDB) Monitor(ctx context.Context, oleh auth.Pelaku, ujianID uint64) (Monitor, error) {
	if ujianID == 0 {
		return Monitor{}, ErrInputTidakSah
	}
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return Monitor{}, err
	}

	var mon Monitor
	err := l.conn.QueryRowContext(ctx, `
SELECT
	u.id,
	u.judul,
	COALESCE(u.token_ujian, ''),
	(SELECT COUNT(*) FROM soal WHERE ujian_id = u.id),
	u.batas_pelanggaran,
	NOW(),
	u.selesai
FROM ujian u
WHERE u.id = ?`, ujianID).Scan(
		&mon.UjianID,
		&mon.Judul,
		&mon.TokenUjian,
		&mon.JumlahSoal,
		&mon.BatasPelanggaran,
		&mon.Kini,
		&mon.Selesai,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Monitor{}, ErrUjianTidakAda
	}
	if err != nil {
		return Monitor{}, fmt.Errorf("sesi: kepala monitor: %w", err)
	}

	batasOnline := 3 * int(JedaDetak.Seconds())
	rows, err := l.conn.QueryContext(
		ctx,
		kueriBarisMonitor,
		batasOnline,
		ujianID,
		ujianID,
		ujianID,
		ujianID,
		ujianID,
		ujianID,
		MaksBarisMonitor+1,
	)
	if err != nil {
		return Monitor{}, fmt.Errorf("sesi: baris monitor: %w", err)
	}
	defer rows.Close()

	baris := make([]BarisMonitor, 0)
	for rows.Next() {
		var b BarisMonitor
		var statusRaw, caraRaw string
		if err := rows.Scan(
			&b.SiswaID,
			&b.NIS,
			&b.NomorPeserta,
			&b.Nama,
			&b.Kelas,
			&b.SesiID,
			&statusRaw,
			&caraRaw,
			&b.Perangkat,
			&b.Dijawab,
			&b.SisaDetik,
			&b.Pelanggaran,
			&b.Online,
			&b.DetikTakAktif,
			&b.PindahPerangkat,
			&b.PutusJumlah,
			&b.PutusTerlamaDetik,
		); err != nil {
			return Monitor{}, fmt.Errorf("sesi: scan baris monitor: %w", err)
		}
		b.Status = Status(statusRaw)
		b.CaraSelesai = CaraSelesai(caraRaw)
		baris = append(baris, b)
		if len(baris) > MaksBarisMonitor {
			return Monitor{}, ErrInputTidakSah
		}
	}
	if err := rows.Err(); err != nil {
		return Monitor{}, fmt.Errorf("sesi: iterasi baris monitor: %w", err)
	}

	mon.Baris = baris
	return mon, nil
}
