package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// AU-15 (G-103, G-107): akun admin ganda. Admin pertama tetap dibuat lewat CLI (AU-09); admin
// tambahan dikelola di sini. Aturan keselamatan: admin tidak boleh menonaktifkan atau mereset sandi
// dirinya sendiri lewat jalur ini (ganti sandi sendiri ada di AU-12), dan admin aktif terakhir tidak
// boleh dinonaktifkan.
var (
	ErrAdminTidakAda    = fmt.Errorf("master: admin tidak ada: %w", galat.ErrTidakDitemukan)                         // 404 (juga id milik guru)
	ErrInputAdmin       = fmt.Errorf("master: input admin tidak sah: %w", galat.ErrTidakValid)                       // 400
	ErrAdminDiriSendiri = fmt.Errorf("master: aksi ini tidak boleh pada akun sendiri: %w", galat.ErrKonflik)         // 409
	ErrAdminTerakhir    = fmt.Errorf("master: admin aktif terakhir tidak boleh dinonaktifkan: %w", galat.ErrKonflik) // 409
)

// Admin adalah satu akun admin.
type Admin struct {
	ID         uint64
	Username   string
	Nama       string
	Aktif      bool
	DibuatPada time.Time
}

// MasukanAdmin: Sandi kosong = dibangkitkan (lihat bangkitkanSandi); diisi = MinPanjangSandiAdmin..auth.MaksPanjangSandi.
type MasukanAdmin struct {
	Username string
	Nama     string
	Sandi    string
}

// MinPanjangSandiAdmin lebih ketat dari guru karena admin mengubah semua data.
const MinPanjangSandiAdmin = 12

func (l *Layanan) DaftarAdmin(ctx context.Context) ([]Admin, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT id,username,nama,aktif,dibuat_pada FROM pengguna WHERE peran='admin' ORDER BY nama,id`)
	if err != nil {
		return nil, fmt.Errorf("master: daftar admin: %w", err)
	}
	defer rows.Close()
	out := []Admin{}
	for rows.Next() {
		var a Admin
		if err := rows.Scan(&a.ID, &a.Username, &a.Nama, &a.Aktif, &a.DibuatPada); err != nil {
			return nil, fmt.Errorf("master: daftar admin: %w", err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar admin: %w", err)
	}
	return out, nil
}

// BuatAdmin membuat admin baru dan mengembalikan sandi mentah sekali (diisi atau dibangkitkan).
func (l *Layanan) BuatAdmin(ctx context.Context, pelakuID uint64, m MasukanAdmin) (Admin, string, error) {
	username := strings.ToLower(strings.TrimSpace(m.Username))
	nama := strings.TrimSpace(m.Nama)
	if !polaUsername.MatchString(username) || utf8.RuneCountInString(nama) < 1 || utf8.RuneCountInString(nama) > MaksRuneNamaGuru {
		return Admin{}, "", ErrInputAdmin
	}
	if m.Sandi != "" && (utf8.RuneCountInString(m.Sandi) < MinPanjangSandiAdmin || len(m.Sandi) > auth.MaksPanjangSandi) {
		return Admin{}, "", ErrInputAdmin
	}
	sandi := m.Sandi
	if sandi == "" {
		var err error
		if sandi, err = bangkitkanSandiPanjang(MinPanjangSandiAdmin); err != nil {
			return Admin{}, "", err
		}
	}
	hash, err := auth.Hash(sandi)
	if err != nil {
		return Admin{}, "", fmt.Errorf("master: hash sandi admin: %w", err)
	}
	var id uint64
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, ?, ?, 'admin', 1)`, username, hash, nama)
		if err != nil {
			if nomorMySQL(err) == kodeDuplikat {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("master: insert admin: %w", err)
		}
		last, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: ambil id admin: %w", err)
		}
		id = uint64(last)
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(pelakuID), Aksi: audit.AksiAdminBuat, Objek: objekPengguna, ObjekID: int64(id),
			Detail: map[string]any{"username": username, "nama": nama}})
	})
	if err != nil {
		return Admin{}, "", err
	}
	return Admin{ID: id, Username: username, Nama: nama, Aktif: true}, sandi, nil
}

// AturAktifAdmin mengaktifkan atau menonaktifkan admin lain. Menonaktifkan menghapus semua sesi_login admin itu.
func (l *Layanan) AturAktifAdmin(ctx context.Context, pelakuID, id uint64, aktif bool) error {
	if id == pelakuID {
		return ErrAdminDiriSendiri
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var username string
		var sekarang bool
		// Kunci semua admin aktif (urut id) agar dua penonaktifan bersamaan tidak sama-sama lolos.
		rows, err := tx.QueryContext(ctx, `SELECT id,username,aktif FROM pengguna WHERE peran='admin' AND (aktif=TRUE OR id=?) ORDER BY id FOR UPDATE`, id)
		if err != nil {
			return fmt.Errorf("master: kunci admin: %w", err)
		}
		defer rows.Close()
		ditemukan, aktifLain := false, 0
		for rows.Next() {
			var rid uint64
			var uname string
			var a bool
			if err := rows.Scan(&rid, &uname, &a); err != nil {
				return fmt.Errorf("master: kunci admin: %w", err)
			}
			if rid == id {
				ditemukan, username, sekarang = true, uname, a
			} else if a {
				aktifLain++
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: kunci admin: %w", err)
		}
		if err := rows.Close(); err != nil {
			return fmt.Errorf("master: kunci admin: %w", err)
		}
		if !ditemukan {
			return ErrAdminTidakAda
		}
		if !aktif && sekarang && aktifLain == 0 {
			return ErrAdminTerakhir
		}
		if sekarang == aktif {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pengguna SET aktif=? WHERE id=? AND peran='admin'`, aktif, id); err != nil {
			return fmt.Errorf("master: ubah aktif admin: %w", err)
		}
		if !aktif {
			if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE pengguna_id=?`, id); err != nil {
				return fmt.Errorf("master: hapus sesi_login admin: %w", err)
			}
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(pelakuID), Aksi: audit.AksiAdminAturAktif, Objek: objekPengguna, ObjekID: int64(id),
			Detail: map[string]any{"username": username, "aktif": aktif}})
	})
}

// ResetSandiAdmin membangkitkan sandi baru untuk admin lain, mengakhiri sesi loginnya, dan mengembalikan sandi sekali.
func (l *Layanan) ResetSandiAdmin(ctx context.Context, pelakuID, id uint64) (string, error) {
	if id == pelakuID {
		return "", ErrAdminDiriSendiri
	}
	sandi, err := bangkitkanSandiPanjang(MinPanjangSandiAdmin)
	if err != nil {
		return "", err
	}
	hash, err := auth.Hash(sandi)
	if err != nil {
		return "", fmt.Errorf("master: hash reset sandi admin: %w", err)
	}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var username string
		if err := tx.QueryRowContext(ctx, `SELECT username FROM pengguna WHERE id=? AND peran='admin' FOR UPDATE`, id).Scan(&username); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAdminTidakAda
			}
			return fmt.Errorf("master: kunci admin reset: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pengguna SET password_hash=? WHERE id=? AND peran='admin'`, hash, id); err != nil {
			return fmt.Errorf("master: update sandi admin: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE pengguna_id=?`, id); err != nil {
			return fmt.Errorf("master: hapus sesi_login reset admin: %w", err)
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(pelakuID), Aksi: audit.AksiAdminResetSandi, Objek: objekPengguna, ObjekID: int64(id),
			Detail: map[string]any{"username": username}})
	})
	if err != nil {
		return "", err
	}
	return sandi, nil
}

func (l *Layanan) UbahAdmin(ctx context.Context, pelakuID, id uint64, m MasukanAdmin) error {
	username := strings.ToLower(strings.TrimSpace(m.Username))
	nama := strings.TrimSpace(m.Nama)
	if !polaUsername.MatchString(username) || utf8.RuneCountInString(nama) < 1 || utf8.RuneCountInString(nama) > MaksRuneNamaGuru || m.Sandi != "" {
		return ErrInputAdmin
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var lamaUsername, lamaNama string
		err := tx.QueryRowContext(ctx, "SELECT username, nama FROM pengguna WHERE id = ? AND peran = 'admin' FOR UPDATE", id).Scan(&lamaUsername, &lamaNama)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAdminTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kunci admin untuk diubah: %w", err)
		}
		if lamaUsername == username && lamaNama == nama {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE pengguna SET username = ?, nama = ? WHERE id = ?", username, nama, id); err != nil {
			if nomorMySQL(err) == kodeDuplikat {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("master: ubah admin: %w", err)
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID), Aksi: audit.AksiAdminUbah, Objek: objekPengguna, ObjekID: int64(id),
			Detail: map[string]any{"username": username, "nama": nama},
		}); err != nil {
			return fmt.Errorf("master: audit perubahan admin: %w", err)
		}
		return nil
	})
}
