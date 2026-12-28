package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// MaksRiwayatPengumuman membatasi riwayat di halaman monitor.
const MaksRiwayatPengumuman = 50

// ErrPengumumanTidakAda: sudah ditarik atau bukan milik ujian ini. 404.
var ErrPengumumanTidakAda = fmt.Errorf("sesi: pengumuman tidak ada: %w", galat.ErrTidakDitemukan)

// PengumumanTerkirim adalah satu baris riwayat untuk pengawas.
type PengumumanTerkirim struct {
	ID    uint64
	Pesan string
	Oleh  string // kosong bila akun pengirim sudah dihapus
	Semua bool   // ditujukan ke semua ujian
	Pada  time.Time
}

// RiwayatPengumuman mengembalikan pengumuman ujian ini dan pengumuman semua ujian sejak ujian
// dibuka, terbaru dulu, paling banyak MaksRiwayatPengumuman.
func (l *LayananDB) RiwayatPengumuman(ctx context.Context, oleh auth.Pelaku, ujianID uint64) ([]PengumumanTerkirim, error) {
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return nil, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT p.id, p.pesan, COALESCE(g.nama, ''), p.ujian_id IS NULL, p.dibuat_pada
FROM pengumuman p JOIN ujian u ON u.id = ? LEFT JOIN pengguna g ON g.id = p.dibuat_oleh
WHERE p.ujian_id = u.id OR (p.ujian_id IS NULL AND p.dibuat_pada >= u.mulai)
ORDER BY p.id DESC LIMIT ?`, ujianID, MaksRiwayatPengumuman)
	if err != nil {
		return nil, fmt.Errorf("sesi: riwayat pengumuman: %w", err)
	}
	defer rows.Close()
	var out []PengumumanTerkirim
	for rows.Next() {
		var p PengumumanTerkirim
		if err := rows.Scan(&p.ID, &p.Pesan, &p.Oleh, &p.Semua, &p.Pada); err != nil {
			return nil, fmt.Errorf("sesi: baca riwayat pengumuman: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: riwayat pengumuman: %w", err)
	}
	return out, nil
}

// TarikPengumuman menghapus pengumuman sehingga hilang dari layar siswa pada polling berikutnya.
// Pengumuman semua ujian hanya boleh ditarik admin.
func (l *LayananDB) TarikPengumuman(ctx context.Context, oleh auth.Pelaku, ujianID, id uint64) error {
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return err
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var tujuan sql.NullInt64
		err := tx.QueryRowContext(ctx, `SELECT ujian_id FROM pengumuman WHERE id = ? AND (ujian_id = ? OR ujian_id IS NULL) FOR UPDATE`, id, ujianID).Scan(&tujuan)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPengumumanTidakAda
		}
		if err != nil {
			return fmt.Errorf("sesi: kunci pengumuman: %w", err)
		}
		if !tujuan.Valid && oleh.Peran != auth.PeranAdmin {
			return akses.ErrTidakBerwenang
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM pengumuman WHERE id = ?`, id); err != nil {
			return fmt.Errorf("sesi: tarik pengumuman: %w", err)
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiPengumumanTarik, Objek: "ujian", ObjekID: tujuan.Int64,
			Detail: map[string]any{"pengumuman_id": id}})
	})
}
