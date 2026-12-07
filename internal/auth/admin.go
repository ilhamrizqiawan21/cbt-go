package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
)

var (
	// ErrUsernameDipakai dikembalikan bila username sudah terdaftar di tabel pengguna.
	ErrUsernameDipakai = errors.New("auth: username sudah dipakai")
	// ErrInputAdmin dikembalikan bila data admin baru tidak memenuhi aturan validasi.
	ErrInputAdmin = errors.New("auth: input admin tidak sah")
)

var polaUsernameAdmin = regexp.MustCompile(`^[a-z0-9._-]{3,64}$`)

// AdminBaru adalah masukan untuk membuat akun admin pertama atau admin tambahan lewat CLI.
type AdminBaru struct {
	Username string // ^[a-z0-9._-]{3,64}$ setelah TrimSpace
	Nama     string // 1..150 rune setelah TrimSpace; kosong -> sama dengan Username
	Password string // minimal 12 karakter, maksimal 128
}

// BuatAdmin memvalidasi masukan, lalu dalam satu transaksi menyisipkan pengguna ber-peran admin
// dan mencatat log_aktivitas admin.dibuat tanpa menyertakan password.
func BuatAdmin(ctx context.Context, conn *sql.DB, a AdminBaru) (uint64, error) {
	username := strings.TrimSpace(a.Username)
	if !polaUsernameAdmin.MatchString(username) {
		return 0, fmt.Errorf("%w: username harus 3..64 karakter [a-z0-9._-]", ErrInputAdmin)
	}

	nama := strings.TrimSpace(a.Nama)
	if nama == "" {
		nama = username
	}
	if n := utf8.RuneCountInString(nama); n < 1 || n > 150 {
		return 0, fmt.Errorf("%w: nama harus 1..150 karakter", ErrInputAdmin)
	}

	panjangSandi := utf8.RuneCountInString(a.Password)
	if panjangSandi < 12 || panjangSandi > 128 {
		return 0, fmt.Errorf("%w: kata sandi harus 12..128 karakter", ErrInputAdmin)
	}

	hash, err := Hash(a.Password)
	if err != nil {
		return 0, fmt.Errorf("auth: hash kata sandi admin: %w", err)
	}

	var idBaru uint64
	err = db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, ?, ?, ?, ?)`,
			username, hash, nama, string(PeranAdmin), true,
		)
		if err != nil {
			var myErr *mysql.MySQLError
			if errors.As(err, &myErr) && myErr.Number == 1062 {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("auth: simpan admin: %w", err)
		}

		lastID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("auth: ambil id admin: %w", err)
		}
		idBaru = uint64(lastID)

		if err := audit.Catat(ctx, tx, audit.Entri{
			Aksi:    audit.AksiAdminDibuat,
			Objek:   "pengguna",
			ObjekID: int64(idBaru),
			Detail:  map[string]any{"username": username},
		}); err != nil {
			return fmt.Errorf("auth: catat audit admin: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return idBaru, nil
}
