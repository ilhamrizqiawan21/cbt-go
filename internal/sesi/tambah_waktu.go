package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

func (l *LayananDB) TambahWaktu(ctx context.Context, oleh auth.Pelaku, t Tambahan) ([]Info, error) {
	if t.UjianID == 0 || t.Menit < MinTambahMenit || t.Menit > MaksTambahMenit {
		return nil, ErrInputTidakSah
	}
	if err := l.akses.BolehKelolaUjian(ctx, oleh, t.UjianID); err != nil {
		return nil, err
	}
	query := "SELECT id FROM sesi_ujian WHERE ujian_id=? AND status IN ('sedang_ujian','keluar_paksa')"
	args := []any{t.UjianID}
	if t.SesiID != 0 {
		query += " AND id=?"
		args = append(args, t.SesiID)
	}
	kandidat, err := bacaIDSesi(ctx, l.conn, query, args...)
	if err != nil {
		return nil, fmt.Errorf("sesi: tambah waktu: %w", err)
	}
	if len(kandidat) == 0 {
		if t.SesiID != 0 {
			return nil, galatSE10("sesi: tambah waktu", sesiTidakAktif(ctx, l.conn, t.UjianID, t.SesiID))
		}
		return []Info{}, nil
	}
	out := []Info{}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		// PK lebih dulu, sama dengan Selesai; indeks status tidak boleh menjadi jalur kunci.
		terkunci, err := bacaIDSesi(ctx, tx, "SELECT id FROM sesi_ujian FORCE INDEX (PRIMARY) WHERE id IN ("+tandaIDSesi(kandidat)+") AND status IN ('sedang_ujian','keluar_paksa') ORDER BY id FOR UPDATE", argIDSesi(kandidat)...)
		if err != nil {
			return err
		}
		if len(terkunci) == 0 {
			if t.SesiID != 0 {
				return sesiTidakAktif(ctx, tx, t.UjianID, t.SesiID)
			}
			return nil
		}
		args := append([]any{t.Menit, t.Menit}, argIDSesi(terkunci)...)
		r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian FORCE INDEX (PRIMARY) SET tambahan_menit=tambahan_menit+?,batas_waktu=GREATEST(batas_waktu,NOW())+INTERVAL ? MINUTE WHERE id IN ("+tandaIDSesi(terkunci)+") AND status IN ('sedang_ujian','keluar_paksa')", args...)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n != int64(len(terkunci)) {
			return fmt.Errorf("jumlah sesi diperbarui %d, ingin %d", n, len(terkunci))
		}
		if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiTambahWaktu, Objek: "ujian", ObjekID: int64(t.UjianID), Detail: map[string]any{"sesi_id": t.SesiID, "menit": t.Menit, "jumlah": n}}); err != nil {
			return err
		}
		out, err = bacaInfoBanyak(ctx, tx, terkunci)
		return err
	})
	if err != nil {
		return nil, galatSE10("sesi: tambah waktu", err)
	}
	return out, nil
}

func sesiTidakAktif(ctx context.Context, q pembacaInfo, ujianID, sesiID uint64) error {
	var ujian uint64
	var status Status
	if err := q.QueryRowContext(ctx, "SELECT ujian_id,status FROM sesi_ujian WHERE id=?", sesiID).Scan(&ujian, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSesiTidakAda
		}
		return err
	}
	if ujian != ujianID {
		return ErrSesiTidakAda
	}
	if status == StatusSelesai {
		return ErrSudahSelesai
	}
	return ErrSesiTidakAktif
}

func galatSE10(konteks string, err error) error {
	for _, sentinel := range []error{ErrSesiTidakAda, ErrSudahSelesai, ErrSesiTidakAktif, ErrTidakTerkunci, ErrWaktuHabis} {
		if errors.Is(err, sentinel) {
			return sentinel
		}
	}
	return fmt.Errorf("%s: %w", konteks, err)
}

func tandaIDSesi(ids []uint64) string { return strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") }
func argIDSesi(ids []uint64) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

func bacaIDSesi(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, query string, args ...any) ([]uint64, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return ids, nil
}

func bacaInfoBanyak(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, sesiID []uint64) ([]Info, error) {
	out := []Info{}
	if len(sesiID) == 0 {
		return out, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT s.id,s.ujian_id,s.status,s.cara_selesai,s.batas_waktu,
 GREATEST(0,TIMESTAMPDIFF(SECOND,NOW(),s.batas_waktu)),
 (SELECT COUNT(*) FROM pelanggaran p WHERE p.sesi_id=s.id
 AND p.dicatat_pada>COALESCE((SELECT MAX(b.dibuka_pada) FROM buka_kunci b WHERE b.sesi_id=s.id),'1000-01-01')),
 u.batas_pelanggaran
 FROM sesi_ujian s JOIN ujian u ON u.id=s.ujian_id WHERE s.id IN (`+tandaIDSesi(sesiID)+`) ORDER BY s.id`, argIDSesi(sesiID)...)
	if err != nil {
		return nil, fmt.Errorf("sesi: baca info banyak: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v Info
		var cara sql.NullString
		if err := rows.Scan(&v.SesiID, &v.UjianID, &v.Status, &cara, &v.BatasWaktu, &v.SisaDetik, &v.Pelanggaran, &v.BatasPelanggaran); err != nil {
			return nil, fmt.Errorf("sesi: baca info banyak: %w", err)
		}
		v.CaraSelesai = CaraSelesai(cara.String)
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: baca info banyak: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("sesi: baca info banyak: %w", err)
	}
	return out, nil
}
