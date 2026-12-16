package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
)

// Pengumuman pengawas ke siswa (G-103, G-107). Siswa mengambil lewat polling
// PengumumanBaru (dipanggil klien bersama detak); tidak ada push.
const (
	MaksPesanPengumuman = 300 // rune, sesuai pengumuman.pesan
	MaksPengumumanBaca  = 20  // paling banyak dikembalikan per panggilan
)

// Pengumuman adalah satu pesan untuk siswa.
type Pengumuman struct {
	ID    uint64    `json:"id"`
	Pesan string    `json:"pesan"`
	Pada  time.Time `json:"pada"`
}

// Umumkan menyimpan pesan untuk peserta satu ujian (ujianID > 0, pelaku berwenang atas ujian itu)
// atau semua ujian (ujianID 0, admin saja). Mengembalikan id pengumuman.
func (l *LayananDB) Umumkan(ctx context.Context, oleh auth.Pelaku, ujianID uint64, pesan string) (uint64, error) {
	pesan = strings.TrimSpace(pesan)
	if n := utf8.RuneCountInString(pesan); n == 0 || n > MaksPesanPengumuman {
		return 0, ErrInputTidakSah
	}
	var ujian any
	if ujianID == 0 {
		if oleh.Peran != auth.PeranAdmin {
			return 0, akses.ErrTidakBerwenang
		}
	} else {
		if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
			return 0, err
		}
		ujian = ujianID
	}
	tx, err := l.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("sesi: umumkan: %w", err)
	}
	defer tx.Rollback()
	r, err := tx.ExecContext(ctx, "INSERT INTO pengumuman(ujian_id,pesan,dibuat_oleh) VALUES (?,?,?)", ujian, pesan, oleh.ID)
	if err != nil {
		return 0, fmt.Errorf("sesi: umumkan: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("sesi: umumkan: %w", err)
	}
	if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiPengumumanKirim, Objek: "ujian", ObjekID: int64(ujianID),
		Detail: map[string]any{"pengumuman_id": id, "panjang": utf8.RuneCountInString(pesan)}}); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("sesi: umumkan: %w", err)
	}
	return uint64(id), nil
}

// PengumumanBaru mengembalikan pengumuman dengan id > sejakID untuk sesi sedang_ujian milik siswa itu:
// yang ditujukan ke ujian sesi ini atau ke semua ujian, dan dibuat sejak sesi dimulai, paling lama
// MaksPengumumanBaca, terurut id. sejakID 0 = dari awal sesi. Perangkat harus perangkat sesi (ErrTokenLama bila beda).
func (l *LayananDB) PengumumanBaru(ctx context.Context, p Perangkat, sesiID, sejakID uint64) ([]Pengumuman, error) {
	if p.DeviceHash == "" {
		return nil, ErrInputTidakSah
	}
	var ujianID, siswaID uint64
	var status Status
	var device sql.NullString
	var mulai sql.NullTime
	if err := l.conn.QueryRowContext(ctx, "SELECT ujian_id,siswa_id,status,device_token,mulai_pada FROM sesi_ujian WHERE id=?", sesiID).Scan(&ujianID, &siswaID, &status, &device, &mulai); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSesiTidakAda
		}
		return nil, fmt.Errorf("sesi: pengumuman: %w", err)
	}
	if siswaID != p.SiswaID {
		return nil, ErrSesiTidakAda
	}
	if !device.Valid || device.String != p.DeviceHash {
		return nil, ErrTokenLama
	}
	if status != StatusSedangUjian && status != StatusKeluarPaksa {
		return nil, ErrSesiTidakAktif
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT id,pesan,dibuat_pada FROM pengumuman
 WHERE id>? AND (ujian_id=? OR ujian_id IS NULL) AND dibuat_pada>=? ORDER BY id LIMIT ?`, sejakID, ujianID, mulai.Time, MaksPengumumanBaca)
	if err != nil {
		return nil, fmt.Errorf("sesi: pengumuman: %w", err)
	}
	defer rows.Close()
	out := []Pengumuman{}
	for rows.Next() {
		var v Pengumuman
		if err := rows.Scan(&v.ID, &v.Pesan, &v.Pada); err != nil {
			return nil, fmt.Errorf("sesi: pengumuman: %w", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: pengumuman: %w", err)
	}
	return out, nil
}
