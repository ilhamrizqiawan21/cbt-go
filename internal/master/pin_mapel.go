package master

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// ErrPINMapelSedangUjian: ada siswa tingkat itu yang sedang mengerjakan ujian mapel tersebut. 409.
var ErrPINMapelSedangUjian = fmt.Errorf("master: ada siswa yang sedang ujian mapel ini: %w", galat.ErrKonflik)

// PINMapel adalah PIN login siswa untuk satu mapel pada satu tingkat. Siswa masuk dengan
// NIS + PIN ini, dan sesi loginnya hanya melihat ujian mapel tersebut. PIN unik per tingkat
// sehingga PIN saja sudah menentukan mapelnya. Disimpan apa adanya (seperti token ujian)
// agar admin dan TU dapat melihat ulang untuk dicetak.
type PINMapel struct {
	PIN         string
	DigantiPada time.Time
}

// BarisPINMapel adalah satu mapel beserta PIN-nya per tingkat (indeks tingkat - TingkatMin).
type BarisPINMapel struct {
	Mapel
	PIN [TingkatMaks - TingkatMin + 1]PINMapel
}

// DaftarPINMapel membuat PIN acak untuk pasangan mapel dan tingkat yang belum punya, lalu
// mengembalikan semua mapel urut kode dengan PIN per tingkat.
func (l *Layanan) DaftarPINMapel(ctx context.Context) ([]BarisPINMapel, error) {
	if err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error { return lengkapiPINMapel(ctx, tx) }); err != nil {
		return nil, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT m.id, m.kode, m.nama, m.kkm, p.tingkat, p.pin, p.diganti_pada
FROM mapel m JOIN pin_mapel p ON p.mapel_id = m.id ORDER BY m.kode, m.id, p.tingkat`)
	if err != nil {
		return nil, fmt.Errorf("master: daftar PIN mapel: %w", err)
	}
	defer rows.Close()
	var out []BarisPINMapel
	for rows.Next() {
		var m Mapel
		var tingkat int
		var p PINMapel
		if err := rows.Scan(&m.ID, &m.Kode, &m.Nama, &m.KKM, &tingkat, &p.PIN, &p.DigantiPada); err != nil {
			return nil, fmt.Errorf("master: baca PIN mapel: %w", err)
		}
		if tingkat < TingkatMin || tingkat > TingkatMaks {
			continue
		}
		if len(out) == 0 || out[len(out)-1].ID != m.ID {
			out = append(out, BarisPINMapel{Mapel: m})
		}
		out[len(out)-1].PIN[tingkat-TingkatMin] = p
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar PIN mapel: %w", err)
	}
	return out, nil
}

// BangkitkanPINMapel mengganti PIN satu mapel pada satu tingkat dengan PIN acak baru dan
// mencabut sesi login siswa tingkat itu yang masuk dengan PIN lama. Ditolak bila ada siswa
// tingkat itu yang sedang ujian mapel tersebut.
func (l *Layanan) BangkitkanPINMapel(ctx context.Context, pelakuID, mapelID uint64, tingkat int) (string, error) {
	if tingkat < TingkatMin || tingkat > TingkatMaks {
		return "", fmt.Errorf("master: tingkat %d tidak sah: %w", tingkat, galat.ErrTidakValid)
	}
	var pinBaru string
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM mapel WHERE id = ? FOR UPDATE`, mapelID).Scan(&ada); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMapelTidakAda
			}
			return fmt.Errorf("master: kunci mapel: %w", err)
		}
		if err := lengkapiPINMapel(ctx, tx); err != nil {
			return err
		}
		var berjalan int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sesi_ujian su
JOIN ujian u ON u.id = su.ujian_id
JOIN siswa s ON s.id = su.siswa_id
JOIN kelas k ON k.id = s.kelas_id
WHERE u.mapel_id = ? AND k.tingkat = ? AND su.status IN ('sedang_ujian','keluar_paksa')`, mapelID, tingkat).Scan(&berjalan); err != nil {
			return fmt.Errorf("master: cek sesi mapel: %w", err)
		}
		if berjalan > 0 {
			return fmt.Errorf("%w (%d siswa)", ErrPINMapelSedangUjian, berjalan)
		}
		pakai, err := pinTerpakai(ctx, tx, tingkat)
		if err != nil {
			return err
		}
		if pinBaru, err = pinUnik(pakai); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pin_mapel SET pin = ?, diganti_pada = NOW() WHERE mapel_id = ? AND tingkat = ?`, pinBaru, mapelID, tingkat); err != nil {
			return fmt.Errorf("master: simpan PIN mapel: %w", err)
		}
		hasil, err := tx.ExecContext(ctx, `DELETE sl FROM sesi_login sl
JOIN siswa s ON s.id = sl.siswa_id JOIN kelas k ON k.id = s.kelas_id
WHERE sl.mapel_id = ? AND k.tingkat = ?`, mapelID, tingkat)
		if err != nil {
			return fmt.Errorf("master: cabut sesi login mapel: %w", err)
		}
		dicabut, _ := hasil.RowsAffected()
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPINMapelGanti,
			Objek:      "mapel",
			ObjekID:    int64(mapelID),
			Detail:     map[string]any{"tingkat": tingkat, "sesi_dicabut": dicabut},
		}); err != nil {
			return fmt.Errorf("master: catat audit %s: %w", audit.AksiPINMapelGanti, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return pinBaru, nil
}

func pinTerpakai(ctx context.Context, tx *sql.Tx, tingkat int) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT pin FROM pin_mapel WHERE tingkat = ? FOR UPDATE`, tingkat)
	if err != nil {
		return nil, fmt.Errorf("master: baca PIN terpakai: %w", err)
	}
	defer rows.Close()
	pakai := map[string]bool{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("master: baca PIN terpakai: %w", err)
		}
		pakai[p] = true
	}
	return pakai, rows.Err()
}

// pinUnik membangkitkan PIN yang belum ada di pakai, lalu menandainya terpakai.
func pinUnik(pakai map[string]bool) (string, error) {
	for range 50 {
		p, err := bangkitkanPIN()
		if err != nil {
			return "", err
		}
		if !pakai[p] {
			pakai[p] = true
			return p, nil
		}
	}
	return "", errors.New("master: gagal membangkitkan PIN unik")
}

// lengkapiPINMapel mengisi PIN untuk pasangan mapel dan tingkat yang belum punya.
func lengkapiPINMapel(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT m.id, t.tingkat FROM mapel m
JOIN (SELECT 7 AS tingkat UNION ALL SELECT 8 UNION ALL SELECT 9) t
LEFT JOIN pin_mapel p ON p.mapel_id = m.id AND p.tingkat = t.tingkat
WHERE p.mapel_id IS NULL ORDER BY m.id, t.tingkat`)
	if err != nil {
		return fmt.Errorf("master: cari PIN mapel kosong: %w", err)
	}
	type pasangan struct {
		mapel   uint64
		tingkat int
	}
	var kosong []pasangan
	for rows.Next() {
		var p pasangan
		if err := rows.Scan(&p.mapel, &p.tingkat); err != nil {
			rows.Close()
			return fmt.Errorf("master: baca PIN mapel kosong: %w", err)
		}
		kosong = append(kosong, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("master: cari PIN mapel kosong: %w", err)
	}
	if len(kosong) == 0 {
		return nil
	}
	pakai := map[int]map[string]bool{}
	for _, p := range kosong {
		if pakai[p.tingkat] == nil {
			m, err := pinTerpakai(ctx, tx, p.tingkat)
			if err != nil {
				return err
			}
			pakai[p.tingkat] = m
		}
		pin, err := pinUnik(pakai[p.tingkat])
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO pin_mapel (mapel_id, tingkat, pin) VALUES (?, ?, ?)`, p.mapel, p.tingkat, pin); err != nil {
			return fmt.Errorf("master: isi PIN mapel: %w", err)
		}
	}
	return nil
}

func bangkitkanPIN() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("master: bangkitkan PIN: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
