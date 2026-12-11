package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// kueriUjianSiswaDasar membatasi ujian pada mapel dari login siswa terbaru (sesi_login.mapel_id,
// diisi PIN mapel). Dua placeholder pertama keduanya siswa.id. Login tanpa mapel tidak dibatasi.
const kueriUjianSiswaDasar = `
SELECT
	u.id,
	u.judul,
	m.nama,
	COALESCE(js.jml, 0),
	u.durasi_menit,
	COALESCE(su.susulan_mulai, u.mulai) AS mulai_efektif,
	COALESCE(su.susulan_selesai, u.selesai) AS selesai_efektif,
	CASE
		WHEN NOW() < COALESCE(su.susulan_mulai, u.mulai) THEN 'belum_dibuka'
		WHEN NOW() < COALESCE(su.susulan_selesai, u.selesai) THEN 'terbuka'
		ELSE 'ditutup'
	END AS jendela,
	u.token_ujian IS NOT NULL AS perlu_token,
	u.batas_pelanggaran,
	COALESCE(su.id, 0),
	COALESCE(su.status, '')
FROM ujian u
JOIN siswa s ON s.id = ? AND s.aktif = TRUE
JOIN ujian_kelas uk ON uk.ujian_id = u.id AND uk.kelas_id = s.kelas_id
LEFT JOIN (SELECT mapel_id FROM sesi_login WHERE siswa_id = ? AND kedaluwarsa > NOW() ORDER BY id DESC LIMIT 1) lg ON TRUE
JOIN mapel m ON m.id = u.mapel_id AND (lg.mapel_id IS NULL OR lg.mapel_id = u.mapel_id)
LEFT JOIN sesi_ujian su ON su.ujian_id = u.id AND su.siswa_id = s.id
LEFT JOIN (SELECT ujian_id, COUNT(*) AS jml FROM soal GROUP BY ujian_id) js ON js.ujian_id = u.id`

func scanUjianSiswa(scan func(...any) error) (UjianSiswa, error) {
	var u UjianSiswa
	var jendelaRaw, statusRaw string
	if err := scan(
		&u.UjianID,
		&u.Judul,
		&u.Mapel,
		&u.JumlahSoal,
		&u.DurasiMenit,
		&u.Mulai,
		&u.Selesai,
		&jendelaRaw,
		&u.PerluToken,
		&u.BatasPelanggaran,
		&u.SesiID,
		&statusRaw,
	); err != nil {
		return UjianSiswa{}, err
	}
	u.Jendela = Jendela(jendelaRaw)
	u.StatusSesi = Status(statusRaw)
	return u, nil
}

// DaftarUjianSiswa mengembalikan daftar ujian untuk kelas siswa yang masih relevan hari ini atau sedang aktif.
func (l *LayananDB) DaftarUjianSiswa(ctx context.Context, siswaID uint64) ([]UjianSiswa, error) {
	rows, err := l.conn.QueryContext(ctx, kueriUjianSiswaDasar+`
WHERE (COALESCE(su.susulan_selesai, u.selesai) >= CURDATE() OR su.status IN ('sedang_ujian', 'keluar_paksa'))
ORDER BY
	CASE
		WHEN NOW() >= COALESCE(su.susulan_mulai, u.mulai) AND NOW() < COALESCE(su.susulan_selesai, u.selesai) THEN 0
		WHEN NOW() < COALESCE(su.susulan_mulai, u.mulai) THEN 1
		ELSE 2
	END ASC,
	mulai_efektif ASC,
	u.id ASC
LIMIT ?`, siswaID, siswaID, MaksUjianSiswa)
	if err != nil {
		return nil, fmt.Errorf("sesi: daftar ujian siswa: %w", err)
	}
	defer rows.Close()

	hasil := []UjianSiswa{}
	for rows.Next() {
		u, err := scanUjianSiswa(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("sesi: scan ujian siswa: %w", err)
		}
		hasil = append(hasil, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: iterasi ujian siswa: %w", err)
	}
	return hasil, nil
}

// AmbilUjianSiswa mengembalikan satu ujian yang ditugaskan ke kelas siswa tanpa filter tanggal.
func (l *LayananDB) AmbilUjianSiswa(ctx context.Context, siswaID, ujianID uint64) (UjianSiswa, error) {
	u, err := scanUjianSiswa(l.conn.QueryRowContext(ctx, kueriUjianSiswaDasar+`
WHERE u.id = ?`, siswaID, siswaID, ujianID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return UjianSiswa{}, ErrBukanPeserta
	}
	if err != nil {
		return UjianSiswa{}, fmt.Errorf("sesi: ambil ujian siswa: %w", err)
	}
	return u, nil
}

// AmbilSesiSiswa mengembalikan satu baris ujian berdasarkan sesi_ujian.id milik siswa.
func (l *LayananDB) AmbilSesiSiswa(ctx context.Context, siswaID, sesiID uint64) (UjianSiswa, error) {
	if sesiID == 0 {
		return UjianSiswa{}, ErrBukanPeserta
	}
	u, err := scanUjianSiswa(l.conn.QueryRowContext(ctx, kueriUjianSiswaDasar+`
WHERE su.id = ?`, siswaID, siswaID, sesiID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return UjianSiswa{}, ErrBukanPeserta
	}
	if err != nil {
		return UjianSiswa{}, fmt.Errorf("sesi: ambil sesi siswa: %w", err)
	}
	return u, nil
}
