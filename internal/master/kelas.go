package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

var (
	ErrKelasTidakAda    = fmt.Errorf("master: kelas tidak ada: %w", galat.ErrTidakDitemukan)             // 404
	ErrNamaKelasDipakai = fmt.Errorf("master: nama kelas sudah dipakai: %w", galat.ErrKonflik)           // 409
	ErrKelasDipakai     = fmt.Errorf("master: kelas masih punya siswa atau ujian: %w", galat.ErrKonflik) // 409
	ErrInputKelas       = fmt.Errorf("master: input kelas tidak sah: %w", galat.ErrTidakValid)           // 400
)

const (
	MaksRuneNamaKelas = 50
	TingkatMin        = 7 // SMP: 7, 8, 9
	TingkatMaks       = 9
	objekKelas        = "kelas"
)

// Sebab penolakan hapus kelas; semuanya membungkus ErrKelasDipakai (G-137).
var (
	ErrKelasPunyaSiswa   = fmt.Errorf("master: kelas masih punya siswa: %w", ErrKelasDipakai)
	ErrKelasDipakaiUjian = fmt.Errorf("master: kelas masih menjadi peserta ujian: %w", ErrKelasDipakai)
	ErrKelasPunyaRiwayat = fmt.Errorf("master: kelas tercatat di riwayat peserta ujian: %w", ErrKelasDipakai)
	ErrKelasDipakaiGuru  = fmt.Errorf("master: kelas masih menjadi cakupan guru mapel: %w", ErrKelasDipakai)
	// ErrSiswaKelasPernahUjian: ada siswa kelas yang sudah punya sesi ujian (nilai), jadi
	// HapusKelasBesertaSiswa menolak agar riwayat nilai tidak hilang (G-150).
	ErrSiswaKelasPernahUjian = fmt.Errorf("master: siswa kelas sudah pernah ujian: %w", ErrKelasDipakai)
	// ErrKonfirmasiNamaKelas: nama yang diketik admin tidak sama dengan nama kelas (G-150).
	ErrKonfirmasiNamaKelas = fmt.Errorf("master: konfirmasi nama kelas tidak cocok: %w", galat.ErrTidakValid)
)

// Kelas adalah baris tabel kelas.
type Kelas struct {
	ID          uint64
	Nama        string // TrimSpace, 1..50 rune; unik (collation tidak peka huruf)
	Tingkat     int    // TingkatMin..TingkatMaks
	JumlahSiswa int    // hanya diisi DaftarKelas
	JumlahAktif int    // siswa aktif; hanya diisi DaftarKelas
}

func normalisasiKelas(nama string, tingkat int) (string, error) {
	nama = strings.TrimSpace(nama)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaKelas {
		return "", fmt.Errorf("%w: nama kelas harus 1..%d karakter", ErrInputKelas, MaksRuneNamaKelas)
	}
	if tingkat < TingkatMin || tingkat > TingkatMaks {
		return "", fmt.Errorf("%w: tingkat kelas harus %d..%d", ErrInputKelas, TingkatMin, TingkatMaks)
	}
	return nama, nil
}

func kunciKelas(ctx context.Context, tx *sql.Tx, id uint64) (Kelas, error) {
	var k Kelas
	err := tx.QueryRowContext(ctx, `SELECT id, nama, tingkat FROM kelas WHERE id = ? FOR UPDATE`, id).
		Scan(&k.ID, &k.Nama, &k.Tingkat)
	if errors.Is(err, sql.ErrNoRows) {
		return Kelas{}, ErrKelasTidakAda
	}
	if err != nil {
		return Kelas{}, fmt.Errorf("master: kunci kelas: %w", err)
	}
	return k, nil
}

func catatKelas(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, kelasID uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekKelas,
		ObjekID:    int64(kelasID),
		Detail:     detail,
	}); err != nil {
		return fmt.Errorf("master: catat audit %s: %w", aksi, err)
	}
	return nil
}

// BuatKelas menambah kelas baru dan mencatat audit kelas.buat dalam satu transaksi.
func (l *Layanan) BuatKelas(ctx context.Context, pelakuID uint64, nama string, tingkat int) (Kelas, error) {
	nama, err := normalisasiKelas(nama, tingkat)
	if err != nil {
		return Kelas{}, err
	}

	var k Kelas
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO kelas (nama, tingkat) VALUES (?, ?)`, nama, tingkat)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrNamaKelasDipakai
		}
		if err != nil {
			return fmt.Errorf("master: simpan kelas: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: id kelas: %w", err)
		}
		k = Kelas{ID: uint64(id), Nama: nama, Tingkat: tingkat}
		return catatKelas(ctx, tx, pelakuID, audit.AksiKelasBuat, k.ID, map[string]any{
			"nama":    nama,
			"tingkat": tingkat,
		})
	})
	if err != nil {
		return Kelas{}, err
	}
	return k, nil
}

// UbahKelas mengganti nama dan tingkat kelas; tidak ada -> ErrKelasTidakAda.
func (l *Layanan) UbahKelas(ctx context.Context, pelakuID, id uint64, nama string, tingkat int) (Kelas, error) {
	nama, err := normalisasiKelas(nama, tingkat)
	if err != nil {
		return Kelas{}, err
	}

	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciKelas(ctx, tx, id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE kelas SET nama = ?, tingkat = ? WHERE id = ?`, nama, tingkat, id)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrNamaKelasDipakai
		}
		if err != nil {
			return fmt.Errorf("master: ubah kelas: %w", err)
		}
		return catatKelas(ctx, tx, pelakuID, audit.AksiKelasUbah, id, map[string]any{
			"nama_lama":    lama.Nama,
			"tingkat_lama": lama.Tingkat,
			"nama":         nama,
			"tingkat":      tingkat,
		})
	})
	if err != nil {
		return Kelas{}, err
	}
	return Kelas{ID: id, Nama: nama, Tingkat: tingkat}, nil
}

// HapusKelas menghapus kelas bila belum memiliki siswa dan belum ditugaskan ke ujian.
func (l *Layanan) HapusKelas(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		k, err := kunciKelas(ctx, tx, id)
		if err != nil {
			return err
		}

		var siswa, ujian, guru, riwayat bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM siswa WHERE kelas_id = ?), EXISTS(SELECT 1 FROM ujian_kelas WHERE kelas_id = ?),
			        EXISTS(SELECT 1 FROM guru_mapel_kelas WHERE kelas_id = ?), EXISTS(SELECT 1 FROM riwayat_peserta_ujian WHERE kelas_id = ?)`,
			id, id, id, id,
		).Scan(&siswa, &ujian, &guru, &riwayat); err != nil {
			return fmt.Errorf("master: cek pemakaian kelas: %w", err)
		}
		switch {
		case siswa:
			return ErrKelasPunyaSiswa
		case ujian:
			return ErrKelasDipakaiUjian
		case riwayat:
			return ErrKelasPunyaRiwayat
		case guru:
			return ErrKelasDipakaiGuru
		}

		_, err = tx.ExecContext(ctx, `DELETE FROM kelas WHERE id = ?`, id)
		if nomorMySQL(err) == kodeFKDirujuk {
			return ErrKelasDipakai
		}
		if err != nil {
			return fmt.Errorf("master: hapus kelas: %w", err)
		}
		return catatKelas(ctx, tx, pelakuID, audit.AksiKelasHapus, id, map[string]any{
			"nama":    k.Nama,
			"tingkat": k.Tingkat,
		})
	})
}

// HapusKelasBesertaSiswa menghapus kelas sekaligus siswanya (G-150). Admin wajib mengetik nama
// kelas persis. Ditolak bila ada siswa kelas itu yang sudah punya sesi ujian atau kelas tercatat
// di riwayat peserta, agar nilai tidak hilang. Penugasan kelas ke ujian dan ke guru mapel ikut
// dilepas; guru yang hanya dibatasi ke kelas ini dilepas dari mapelnya agar aksesnya tidak meluas
// ke semua rombel. Sesi login, penempatan ruang, dan riwayat siswa terhapus lewat ON DELETE CASCADE.
func (l *Layanan) HapusKelasBesertaSiswa(ctx context.Context, pelakuID, id uint64, konfirmasiNama string) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		k, err := kunciKelas(ctx, tx, id)
		if err != nil {
			return err
		}
		if strings.TrimSpace(konfirmasiNama) != k.Nama {
			return ErrKonfirmasiNamaKelas
		}
		// Kunci baris siswa lebih dulu: sesi ujian baru (FK ke siswa) harus menunggu transaksi ini.
		var jumlahSiswa int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT id FROM siswa WHERE kelas_id = ? FOR UPDATE) s`, id).Scan(&jumlahSiswa); err != nil {
			return fmt.Errorf("master: hitung siswa kelas: %w", err)
		}
		var pernahUjian, riwayat bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM sesi_ujian su JOIN siswa s ON s.id = su.siswa_id WHERE s.kelas_id = ?),
			        EXISTS(SELECT 1 FROM riwayat_peserta_ujian WHERE kelas_id = ?)`,
			id, id,
		).Scan(&pernahUjian, &riwayat); err != nil {
			return fmt.Errorf("master: cek riwayat ujian kelas: %w", err)
		}
		if pernahUjian || riwayat {
			return ErrSiswaKelasPernahUjian
		}
		// Guru tanpa baris guru_mapel_kelas dianggap mengampu semua rombel mapelnya (akses.SyaratRombel).
		// Bila kelas ini rombel terakhir guru di suatu mapel, lepaskan guru dari mapel itu juga; kalau
		// tidak, menghapus barisnya justru memperluas akses guru ke seluruh rombel.
		guruDilepas, err := lepasGuruRombelTerakhir(ctx, tx, id)
		if err != nil {
			return err
		}
		for _, q := range []string{
			`DELETE FROM ujian_kelas WHERE kelas_id = ?`,
			`DELETE FROM guru_mapel_kelas WHERE kelas_id = ?`,
			`DELETE FROM siswa WHERE kelas_id = ?`,
			`DELETE FROM kelas WHERE id = ?`,
		} {
			_, err := tx.ExecContext(ctx, q, id)
			if nomorMySQL(err) == kodeFKDirujuk {
				return ErrKelasDipakai
			}
			if err != nil {
				return fmt.Errorf("master: hapus kelas beserta siswa: %w", err)
			}
		}
		return catatKelas(ctx, tx, pelakuID, audit.AksiKelasHapus, id, map[string]any{
			"nama":         k.Nama,
			"tingkat":      k.Tingkat,
			"jumlah_siswa": jumlahSiswa,
			"guru_dilepas": guruDilepas,
		})
	})
}

// guruMapelDilepas mencatat penugasan guru_mapel yang dihapus bersama kelas.
type guruMapelDilepas struct {
	GuruID  uint64 `json:"guru_id"`
	MapelID uint64 `json:"mapel_id"`
}

// lepasGuruRombelTerakhir menghapus guru_mapel yang pembatasan rombelnya hanya tersisa kelas id.
func lepasGuruRombelTerakhir(ctx context.Context, tx *sql.Tx, kelasID uint64) ([]guruMapelDilepas, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT gmk.pengguna_id, gmk.mapel_id FROM guru_mapel_kelas gmk
		 WHERE gmk.kelas_id = ? AND NOT EXISTS (
		   SELECT 1 FROM guru_mapel_kelas lain
		   WHERE lain.pengguna_id = gmk.pengguna_id AND lain.mapel_id = gmk.mapel_id AND lain.kelas_id <> gmk.kelas_id
		 )
		 ORDER BY gmk.pengguna_id, gmk.mapel_id
		 FOR UPDATE`, kelasID)
	if err != nil {
		return nil, fmt.Errorf("master: cari guru rombel terakhir: %w", err)
	}
	dilepas := []guruMapelDilepas{}
	for rows.Next() {
		var g guruMapelDilepas
		if err := rows.Scan(&g.GuruID, &g.MapelID); err != nil {
			rows.Close()
			return nil, fmt.Errorf("master: baca guru rombel terakhir: %w", err)
		}
		dilepas = append(dilepas, g)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("master: tutup guru rombel terakhir: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: guru rombel terakhir: %w", err)
	}
	for _, g := range dilepas {
		if _, err := tx.ExecContext(ctx, `DELETE FROM guru_mapel WHERE pengguna_id = ? AND mapel_id = ?`, g.GuruID, g.MapelID); err != nil {
			return nil, fmt.Errorf("master: lepas guru mapel: %w", err)
		}
	}
	return dilepas, nil
}

// DaftarKelas mengembalikan semua kelas urut tingkat lalu nama, beserta jumlah siswa per kelas.
func (l *Layanan) DaftarKelas(ctx context.Context) ([]Kelas, error) {
	rows, err := l.conn.QueryContext(ctx,
		`SELECT k.id, k.nama, k.tingkat, COUNT(s.id), COUNT(CASE WHEN s.aktif THEN 1 END)
		 FROM kelas k
		 LEFT JOIN siswa s ON s.kelas_id = k.id
		 GROUP BY k.id, k.nama, k.tingkat
		 ORDER BY k.tingkat, k.nama`,
	)
	if err != nil {
		return nil, fmt.Errorf("master: daftar kelas: %w", err)
	}
	defer rows.Close()

	var out []Kelas
	for rows.Next() {
		var k Kelas
		if err := rows.Scan(&k.ID, &k.Nama, &k.Tingkat, &k.JumlahSiswa, &k.JumlahAktif); err != nil {
			return nil, fmt.Errorf("master: baca kelas: %w", err)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar kelas: %w", err)
	}
	return out, nil
}

// AmbilKelas mengembalikan satu kelas; tidak ada -> ErrKelasTidakAda.
func (l *Layanan) AmbilKelas(ctx context.Context, id uint64) (Kelas, error) {
	var k Kelas
	err := l.conn.QueryRowContext(ctx, `SELECT id, nama, tingkat FROM kelas WHERE id = ?`, id).
		Scan(&k.ID, &k.Nama, &k.Tingkat)
	if errors.Is(err, sql.ErrNoRows) {
		return Kelas{}, ErrKelasTidakAda
	}
	if err != nil {
		return Kelas{}, fmt.Errorf("master: ambil kelas: %w", err)
	}
	return k, nil
}
