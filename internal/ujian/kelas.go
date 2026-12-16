package ujian

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/peserta"
)

// MaksKelasPerUjian membatasi jumlah kelas yang dapat ditugaskan ke satu ujian.
const MaksKelasPerUjian = 100

func placeholderIN(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func appendUint64Args(dst []any, ids []uint64) []any {
	for _, id := range ids {
		dst = append(dst, id)
	}
	return dst
}

func selisihID(lama, baru []uint64) (dicabut, ditambah []uint64) {
	adaBaru := make(map[uint64]struct{}, len(baru))
	for _, id := range baru {
		adaBaru[id] = struct{}{}
	}
	adaLama := make(map[uint64]struct{}, len(lama))
	for _, id := range lama {
		adaLama[id] = struct{}{}
		if _, ok := adaBaru[id]; !ok {
			dicabut = append(dicabut, id)
		}
	}
	for _, id := range baru {
		if _, ok := adaLama[id]; !ok {
			ditambah = append(ditambah, id)
		}
	}
	return dicabut, ditambah
}

// AturKelas mengganti seluruh kelas peserta ujian dengan kelasIDs (duplikat diabaikan).
func (l *Layanan) AturKelas(ctx context.Context, p auth.Pelaku, ujianID uint64, kelasIDs []uint64) error {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return err
	}

	ids := slices.Clone(kelasIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > MaksKelasPerUjian {
		return fmt.Errorf("%w: maksimal %d kelas per ujian", ErrInputUjian, MaksKelasPerUjian)
	}

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada uint64
		err := tx.QueryRowContext(ctx, `SELECT id FROM ujian WHERE id = ? FOR UPDATE`, ujianID).Scan(&ada)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUjianTidakAda
		}
		if err != nil {
			return fmt.Errorf("ujian: kunci untuk atur kelas: %w", err)
		}

		if len(ids) > 0 {
			var cocok int
			if err := tx.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM (SELECT id FROM kelas WHERE id IN (`+placeholderIN(len(ids))+`) FOR SHARE) k`,
				appendUint64Args(make([]any, 0, len(ids)), ids)...,
			).Scan(&cocok); err != nil {
				return fmt.Errorf("ujian: cek kelas: %w", err)
			}
			if cocok != len(ids) {
				return fmt.Errorf("%w: ada kelas yang tidak ditemukan", ErrInputUjian)
			}
			if p.Peran == auth.PeranGuru {
				args := append(appendUint64Args(nil, ids), ujianID, p.ID)
				if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ujian u
                    JOIN guru_mapel gm ON gm.mapel_id = u.mapel_id
                    JOIN kelas k ON k.id IN (`+placeholderIN(len(ids))+`)
                    WHERE u.id = ? AND gm.pengguna_id = ? AND `+akses.SyaratRombel("k.id"),
					args...).Scan(&cocok); err != nil {
					return fmt.Errorf("ujian: cek cakupan kelas baru: %w", err)
				}
				if cocok != len(ids) {
					return akses.ErrTidakBerwenang
				}
			}
		}

		rows, err := tx.QueryContext(ctx, `SELECT kelas_id FROM ujian_kelas WHERE ujian_id = ?`, ujianID)
		if err != nil {
			return fmt.Errorf("ujian: baca kelas lama: %w", err)
		}
		var lama []uint64
		for rows.Next() {
			var kid uint64
			if err := rows.Scan(&kid); err != nil {
				rows.Close()
				return fmt.Errorf("ujian: pindai kelas lama: %w", err)
			}
			lama = append(lama, kid)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("ujian: iterasi kelas lama: %w", err)
		}
		rows.Close()

		dicabut, ditambah := selisihID(lama, ids)
		if len(dicabut) > 0 {
			if err := peserta.BekukanUjian(ctx, tx, ujianID); err != nil {
				return err
			}
			argsCek := appendUint64Args([]any{ujianID}, dicabut)
			var kelasDipakai uint64
			err := tx.QueryRowContext(ctx,
				`SELECT COALESCE(r.kelas_id, s.kelas_id)
				 FROM sesi_ujian su
				 JOIN siswa s ON s.id = su.siswa_id
				 LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = su.ujian_id AND r.siswa_id = su.siswa_id
				 WHERE su.ujian_id = ? AND COALESCE(r.kelas_id, s.kelas_id) IN (`+placeholderIN(len(dicabut))+`)
				 ORDER BY COALESCE(r.kelas_id, s.kelas_id)
				 LIMIT 1`,
				argsCek...,
			).Scan(&kelasDipakai)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("ujian: cek sesi kelas dicabut: %w", err)
			}
			if err == nil {
				return fmt.Errorf("%w: kelas %d sudah punya sesi", ErrUjianDipakai, kelasDipakai)
			}

			if _, err := tx.ExecContext(ctx,
				`DELETE FROM ujian_kelas WHERE ujian_id = ? AND kelas_id IN (`+placeholderIN(len(dicabut))+`)`,
				argsCek...,
			); err != nil {
				return fmt.Errorf("ujian: hapus kelas dicabut: %w", err)
			}
		}

		if len(ditambah) > 0 {
			ph := strings.TrimSuffix(strings.Repeat("(?,?),", len(ditambah)), ",")
			args := make([]any, 0, 2*len(ditambah))
			for _, kid := range ditambah {
				args = append(args, ujianID, kid)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO ujian_kelas (ujian_id, kelas_id) VALUES `+ph,
				args...,
			); err != nil {
				return fmt.Errorf("ujian: simpan kelas baru: %w", err)
			}
		}

		return catat(ctx, tx, p.ID, audit.AksiUjianAturKelas, ujianID, map[string]any{
			"kelas_ids": ids,
		})
	})
}

// KelasUjian mengembalikan daftar ID kelas peserta ujian urut id.
func (l *Layanan) KelasUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]uint64, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}

	rows, err := l.conn.QueryContext(ctx,
		`SELECT kelas_id FROM ujian_kelas WHERE ujian_id = ? ORDER BY kelas_id`,
		ujianID,
	)
	if err != nil {
		return nil, fmt.Errorf("ujian: daftar kelas ujian: %w", err)
	}
	defer rows.Close()

	var out []uint64
	for rows.Next() {
		var kid uint64
		if err := rows.Scan(&kid); err != nil {
			return nil, fmt.Errorf("ujian: pindai kelas ujian: %w", err)
		}
		out = append(out, kid)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ujian: iterasi kelas ujian: %w", err)
	}
	return out, nil
}

// DaftarKelasUjian mengembalikan peta ujian -> ID kelas (urut id) untuk semua ujian yang
// boleh dilihat pelaku: admin semua, guru hanya ujian mapel ampuannya. Satu query,
// dipakai halaman daftar ujian agar tidak memanggil KelasUjian per baris.
func (l *Layanan) DaftarKelasUjian(ctx context.Context, p auth.Pelaku) (map[uint64][]uint64, error) {
	var rows *sql.Rows
	var err error
	switch p.Peran {
	case auth.PeranAdmin:
		rows, err = l.conn.QueryContext(ctx,
			`SELECT ujian_id, kelas_id FROM ujian_kelas ORDER BY ujian_id, kelas_id`)
	case auth.PeranGuru:
		rows, err = l.conn.QueryContext(ctx,
			`SELECT uk.ujian_id, uk.kelas_id
			 FROM ujian_kelas uk
			 JOIN ujian u ON u.id = uk.ujian_id
			 JOIN guru_mapel gm ON gm.mapel_id = u.mapel_id
			 WHERE gm.pengguna_id = ? AND `+akses.SyaratRombelUjian("u")+`
			 ORDER BY uk.ujian_id, uk.kelas_id`, p.ID)
	default:
		return nil, akses.ErrTidakBerwenang
	}
	if err != nil {
		return nil, fmt.Errorf("ujian: daftar kelas semua ujian: %w", err)
	}
	defer rows.Close()

	out := map[uint64][]uint64{}
	for rows.Next() {
		var uid, kid uint64
		if err := rows.Scan(&uid, &kid); err != nil {
			return nil, fmt.Errorf("ujian: pindai kelas semua ujian: %w", err)
		}
		out[uid] = append(out[uid], kid)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ujian: iterasi kelas semua ujian: %w", err)
	}
	return out, nil
}
