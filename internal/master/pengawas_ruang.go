package master

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// ErrInputPengawas dikembalikan bila tanggal, jam slot, ruang, atau guru pengawas tidak sah. 400.
var ErrInputPengawas = fmt.Errorf("master: input pengawas ruang tidak sah: %w", galat.ErrTidakValid)

const objekPengawasRuang = "pengawas_ruang"

var polaJamSlot = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// PengawasRuang adalah satu penugasan guru pengawas di satu ruang pada slot jam tertentu.
type PengawasRuang struct {
	ID         uint64
	Tanggal    string // YYYY-MM-DD
	JamMulai   string // HH:MM
	JamSelesai string // HH:MM
	RuangID    uint64
	GuruID     uint64
	NamaGuru   string
}

func validasiTanggalSlot(tanggal string) (string, error) {
	tanggal = strings.TrimSpace(tanggal)
	if _, err := time.Parse("2006-01-02", tanggal); err != nil {
		return "", fmt.Errorf("%w: tanggal harus berformat YYYY-MM-DD", ErrInputPengawas)
	}
	return tanggal, nil
}

// NormalisasiJamSlot memastikan jam mulai dan jam selesai berformat HH:MM (24 jam) dan
// jam mulai lebih awal daripada jam selesai.
func NormalisasiJamSlot(mulai, selesai string) (string, string, error) {
	mulai = strings.ReplaceAll(strings.TrimSpace(mulai), ".", ":")
	selesai = strings.ReplaceAll(strings.TrimSpace(selesai), ".", ":")
	if !polaJamSlot.MatchString(mulai) || !polaJamSlot.MatchString(selesai) {
		return "", "", fmt.Errorf("%w: jam harus berformat HH:MM", ErrInputPengawas)
	}
	if mulai >= selesai {
		return "", "", fmt.Errorf("%w: jam selesai harus setelah jam mulai", ErrInputPengawas)
	}
	return mulai, selesai, nil
}

// DaftarPengawasTanggal mengembalikan seluruh penugasan pengawas pada satu tanggal (WIB),
// urut jam mulai, jam selesai, dan urutan alami ruang.
func (l *Layanan) DaftarPengawasTanggal(ctx context.Context, tanggal string) ([]PengawasRuang, error) {
	tanggal, err := validasiTanggalSlot(tanggal)
	if err != nil {
		return nil, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT pr.id, DATE_FORMAT(pr.tanggal, '%Y-%m-%d'), pr.jam_mulai, pr.jam_selesai,
		pr.ruang_id, pr.guru_id, p.nama
	FROM pengawas_ruang pr
	JOIN ruang r ON r.id = pr.ruang_id
	JOIN pengguna p ON p.id = pr.guru_id
	WHERE pr.tanggal = ?
	ORDER BY pr.jam_mulai, pr.jam_selesai, `+urutRuang, tanggal)
	if err != nil {
		return nil, fmt.Errorf("master: daftar pengawas ruang: %w", err)
	}
	defer rows.Close()
	var out []PengawasRuang
	for rows.Next() {
		var item PengawasRuang
		if err := rows.Scan(&item.ID, &item.Tanggal, &item.JamMulai, &item.JamSelesai, &item.RuangID, &item.GuruID, &item.NamaGuru); err != nil {
			return nil, fmt.Errorf("master: baca pengawas ruang: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar pengawas ruang: %w", err)
	}
	return out, nil
}

// SimpanPengawasSlot mengganti seluruh penugasan pengawas untuk satu slot waktu pada tanggal tertentu.
// Peta penugasan berisi ruang_id -> guru_id (guru_id == 0 mengosongkan ruang tersebut).
func (l *Layanan) SimpanPengawasSlot(ctx context.Context, pelakuID uint64, tanggal, jamMulai, jamSelesai string, penugasan map[uint64]uint64) error {
	tanggal, err := validasiTanggalSlot(tanggal)
	if err != nil {
		return err
	}
	jamMulai, jamSelesai, err = NormalisasiJamSlot(jamMulai, jamSelesai)
	if err != nil {
		return err
	}

	type pasang struct {
		ruangID uint64
		guruID  uint64
	}
	var daftar []pasang
	ruangUnik := map[uint64]bool{}
	guruUnik := map[uint64]bool{}
	for ruangID, guruID := range penugasan {
		if ruangID == 0 {
			return fmt.Errorf("%w: ruang tidak sah", ErrInputPengawas)
		}
		if guruID == 0 {
			continue
		}
		daftar = append(daftar, pasang{ruangID: ruangID, guruID: guruID})
		ruangUnik[ruangID] = true
		guruUnik[guruID] = true
	}
	sort.Slice(daftar, func(i, j int) bool { return daftar[i].ruangID < daftar[j].ruangID })

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if len(ruangUnik) > 0 {
			ids := kunciUrut(ruangUnik)
			tanda, args := buatPlaceholder(ids)
			var cocok int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ruang WHERE id IN (`+tanda+`)`, args...).Scan(&cocok); err != nil {
				return fmt.Errorf("master: cek ruang pengawas: %w", err)
			}
			if cocok != len(ruangUnik) {
				return fmt.Errorf("%w: ada ruang yang tidak ditemukan", ErrInputPengawas)
			}
		}
		if len(guruUnik) > 0 {
			ids := kunciUrut(guruUnik)
			tanda, args := buatPlaceholder(ids)
			var cocok int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pengguna WHERE id IN (`+tanda+`) AND aktif = 1 AND peran IN ('guru', 'admin')`, args...).Scan(&cocok); err != nil {
				return fmt.Errorf("master: cek guru pengawas: %w", err)
			}
			if cocok != len(guruUnik) {
				return fmt.Errorf("%w: ada pengawas yang tidak aktif atau tidak ditemukan", ErrInputPengawas)
			}
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM pengawas_ruang WHERE tanggal = ? AND jam_mulai = ? AND jam_selesai = ?`,
			tanggal, jamMulai, jamSelesai); err != nil {
			return fmt.Errorf("master: bersihkan pengawas slot: %w", err)
		}
		for _, item := range daftar {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO pengawas_ruang (tanggal, jam_mulai, jam_selesai, ruang_id, guru_id) VALUES (?, ?, ?, ?, ?)`,
				tanggal, jamMulai, jamSelesai, item.ruangID, item.guruID); err != nil {
				return fmt.Errorf("master: simpan pengawas ruang: %w", err)
			}
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPengawasAtur,
			Objek:      objekPengawasRuang,
			Detail: map[string]any{
				"tanggal":     tanggal,
				"jam_mulai":   jamMulai,
				"jam_selesai": jamSelesai,
				"jumlah":      len(daftar),
			},
		}); err != nil {
			return fmt.Errorf("master: catat audit %s: %w", audit.AksiPengawasAtur, err)
		}
		return nil
	})
}

func kunciUrut(m map[uint64]bool) []uint64 {
	out := make([]uint64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func buatPlaceholder(ids []uint64) (string, []any) {
	tanda := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return tanda, args
}
