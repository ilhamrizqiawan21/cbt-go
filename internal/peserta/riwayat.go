// Package peserta memelihara daftar peserta dan rombel untuk laporan ujian.
package peserta

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// PetaSQL mengutamakan rombel yang disimpan. Ujian sebelum pembekuan
// tetap membaca daftar kelas saat ini, termasuk siswa lama yang punya sesi.
const PetaSQL = `SELECT r.ujian_id, r.siswa_id, r.kelas_id FROM riwayat_peserta_ujian r
UNION ALL
SELECT uk.ujian_id, sw.id, sw.kelas_id
FROM ujian_kelas uk JOIN ujian u ON u.id = uk.ujian_id
JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif
LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = uk.ujian_id AND r.siswa_id = sw.id
WHERE NOT u.peserta_beku AND r.siswa_id IS NULL
UNION ALL
SELECT su.ujian_id, su.siswa_id, sw.kelas_id
FROM sesi_ujian su JOIN siswa sw ON sw.id = su.siswa_id
JOIN ujian u ON u.id = su.ujian_id
LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = su.ujian_id AND r.siswa_id = su.siswa_id
WHERE r.siswa_id IS NULL AND (
  u.peserta_beku OR NOT sw.aktif OR NOT EXISTS (
    SELECT 1 FROM ujian_kelas uk WHERE uk.ujian_id = su.ujian_id AND uk.kelas_id = sw.kelas_id
  )
)`

const sudahMulaiSQL = `(u.mulai <= NOW() OR EXISTS (
  SELECT 1 FROM sesi_ujian su WHERE su.ujian_id = u.id AND su.status <> 'belum_mulai'
))`

// BekukanKelas menyimpan daftar ujian yang sudah mulai sebelum keanggotaan rombel berubah.
func BekukanKelas(ctx context.Context, tx *sql.Tx, kelas []uint64) error {
	if len(kelas) == 0 {
		return nil
	}
	kelas = slices.Clone(kelas)
	slices.Sort(kelas)
	kelas = slices.Compact(kelas)
	tanda, args := parameterID(kelas)
	rows, err := tx.QueryContext(ctx, `SELECT u.id FROM (
  SELECT DISTINCT ujian_id FROM ujian_kelas WHERE kelas_id IN (`+tanda+`)
) kandidat JOIN ujian u ON u.id = kandidat.ujian_id
WHERE NOT u.peserta_beku AND `+sudahMulaiSQL+` ORDER BY u.id FOR UPDATE`, args...)
	if err != nil {
		return fmt.Errorf("peserta: kunci ujian untuk riwayat: %w", err)
	}
	ids, err := bacaID(rows)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	return simpan(ctx, tx, ids)
}

func bacaID(rows *sql.Rows) ([]uint64, error) {
	defer rows.Close()
	var ids []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("peserta: baca ujian untuk riwayat: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("peserta: iterasi ujian untuk riwayat: %w", err)
	}
	return ids, nil
}

func parameterID(ids []uint64) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?,", len(args)), ","), args
}

func simpan(ctx context.Context, tx *sql.Tx, ujian []uint64) error {
	tanda, args := parameterID(ujian)
	if _, err := tx.ExecContext(ctx, `INSERT INTO riwayat_peserta_ujian (ujian_id, siswa_id, kelas_id)
SELECT uk.ujian_id, sw.id, sw.kelas_id
FROM ujian_kelas uk JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif
WHERE uk.ujian_id IN (`+tanda+`)
ON DUPLICATE KEY UPDATE kelas_id = riwayat_peserta_ujian.kelas_id`, args...); err != nil {
		return fmt.Errorf("peserta: simpan rombel ujian: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO riwayat_peserta_ujian (ujian_id, siswa_id, kelas_id)
SELECT su.ujian_id, su.siswa_id, sw.kelas_id
FROM sesi_ujian su JOIN siswa sw ON sw.id = su.siswa_id WHERE su.ujian_id IN (`+tanda+`)
ON DUPLICATE KEY UPDATE kelas_id = riwayat_peserta_ujian.kelas_id`, args...); err != nil {
		return fmt.Errorf("peserta: lengkapi sesi lama: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE ujian SET peserta_beku = TRUE WHERE id IN (`+tanda+`)`, args...); err != nil {
		return fmt.Errorf("peserta: tandai daftar tersimpan: %w", err)
	}
	return nil
}

// CatatSesi melengkapi daftar yang sudah beku ketika peserta baru memperoleh sesi.
func CatatSesi(ctx context.Context, tx *sql.Tx, ujianID, siswaID uint64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO riwayat_peserta_ujian (ujian_id, siswa_id, kelas_id)
SELECT ?, sw.id, sw.kelas_id FROM siswa sw WHERE sw.id = ?
ON DUPLICATE KEY UPDATE kelas_id = riwayat_peserta_ujian.kelas_id`, ujianID, siswaID)
	if err != nil {
		return fmt.Errorf("peserta: simpan rombel sesi: %w", err)
	}
	return nil
}

// BekukanUjian dipanggil setelah baris ujian dikunci, sebelum kelas peserta diganti.
func BekukanUjian(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
	var perlu bool
	if err := tx.QueryRowContext(ctx, `SELECT NOT u.peserta_beku AND `+sudahMulaiSQL+` FROM ujian u WHERE u.id = ?`, ujianID).Scan(&perlu); err != nil {
		return fmt.Errorf("peserta: cek daftar ujian: %w", err)
	}
	if perlu {
		return simpan(ctx, tx, []uint64{ujianID})
	}
	return nil
}
