package master

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
)

type siswaKartu struct {
	id        uint64
	nis, nama string
}

// BangkitkanPINKelas membangkitkan PIN baru untuk semua siswa aktif kelas (cetak ulang kartu).
func (l *Layanan) BangkitkanPINKelas(ctx context.Context, pelakuID, kelasID uint64) ([]SiswaTerimpor, error) {
	var namaKelas string
	err := l.conn.QueryRowContext(ctx, `SELECT nama FROM kelas WHERE id = ?`, kelasID).Scan(&namaKelas)
	if err == sql.ErrNoRows {
		return nil, ErrKelasTidakAda
	}
	if err != nil {
		return nil, fmt.Errorf("master: baca kelas kartu: %w", err)
	}

	// Daftar awal hanya untuk menghitung PIN dan hash di luar tx; daftar yang dipakai
	// ditulis tetap dibaca ulang dengan kunci di dalam tx.
	awal, err := l.siswaAktifKelas(ctx, l.conn, kelasID, false)
	if err != nil {
		return nil, err
	}
	if len(awal) == 0 {
		return nil, ErrKelasTanpaSiswa
	}
	n := len(awal)
	pin := make([]string, n)
	for i := range pin {
		if pin[i], err = bangkitkanPIN(); err != nil {
			return nil, err
		}
	}
	hash, err := hashPINParalel(ctx, pin)
	if err != nil {
		return nil, err
	}

	var hasil []SiswaTerimpor
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		daftar, err := l.siswaAktifKelas(ctx, tx, kelasID, true)
		if err != nil {
			return err
		}
		if len(daftar) != n {
			return fmt.Errorf("master: daftar siswa kelas berubah saat cetak ulang, ulangi")
		}
		ids := make([]any, n)
		ph := strings.TrimSuffix(strings.Repeat("?,", n), ",")
		for i, s := range daftar {
			ids[i] = s.id
		}

		var berjalan int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sesi_ujian WHERE status IN ('sedang_ujian','keluar_paksa') AND siswa_id IN (`+ph+`)`,
			ids...).Scan(&berjalan); err != nil {
			return fmt.Errorf("master: cek sesi kelas: %w", err)
		}
		if berjalan > 0 {
			return fmt.Errorf("%w (%d siswa)", ErrPINKelasSedangUjian, berjalan)
		}

		args := make([]any, 0, 3*n)
		var kasus strings.Builder
		kasus.WriteString("CASE id")
		for i, s := range daftar {
			kasus.WriteString(" WHEN ? THEN ?")
			args = append(args, s.id, hash[i])
		}
		kasus.WriteString(" END")
		args = append(args, ids...)
		if _, err := tx.ExecContext(ctx, `UPDATE siswa SET pin_hash = `+kasus.String()+` WHERE id IN (`+ph+`)`, args...); err != nil {
			return fmt.Errorf("master: simpan PIN kelas: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE siswa_id IN (`+ph+`)`, ids...); err != nil {
			return fmt.Errorf("master: hapus sesi login kelas: %w", err)
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiSiswaKartuUlang,
			Objek:      "kelas",
			ObjekID:    int64(kelasID),
			Detail:     map[string]any{"jumlah": n},
		}); err != nil {
			return fmt.Errorf("master: catat audit %s: %w", audit.AksiSiswaKartuUlang, err)
		}
		hasil = make([]SiswaTerimpor, n)
		for i, s := range daftar {
			hasil[i] = SiswaTerimpor{ID: s.id, NIS: s.nis, Nama: s.nama, NamaKelas: namaKelas, PIN: pin[i]}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return hasil, nil
}

type pembacaKueri interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// siswaAktifKelas membaca siswa aktif kelas urut nama lalu NIS; kunci=true menambah FOR UPDATE.
func (l *Layanan) siswaAktifKelas(ctx context.Context, q pembacaKueri, kelasID uint64, kunci bool) ([]siswaKartu, error) {
	sqlText := `SELECT id, nis, nama FROM siswa WHERE kelas_id = ? AND aktif = 1 ORDER BY nama, nis`
	if kunci {
		sqlText += ` FOR UPDATE`
	}
	rows, err := q.QueryContext(ctx, sqlText, kelasID)
	if err != nil {
		return nil, fmt.Errorf("master: daftar siswa kelas: %w", err)
	}
	defer rows.Close()
	var out []siswaKartu
	for rows.Next() {
		var s siswaKartu
		if err := rows.Scan(&s.id, &s.nis, &s.nama); err != nil {
			return nil, fmt.Errorf("master: baca siswa kelas: %w", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar siswa kelas: %w", err)
	}
	return out, nil
}
