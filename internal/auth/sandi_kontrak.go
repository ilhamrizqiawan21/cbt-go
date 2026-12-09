package auth

import (
	"cbt-go/internal/galat"
	"fmt"
)

const MinPanjangSandi = 8

var (
	ErrInputSandi    = fmt.Errorf("auth: sandi harus 8..256 byte: %w", galat.ErrTidakValid)
	ErrSandiBerubah  = fmt.Errorf("auth: sandi telah berubah, ulangi permintaan: %w", galat.ErrKonflik)
	ErrAdminTidakAda = fmt.Errorf("auth: admin lain tidak ditemukan: %w", galat.ErrTidakDitemukan)
)

// Kontrak AU-10, G-081 disetujui owner. Pelaku harus cocok dengan akun aktif dan
// sesi yang belum kedaluwarsa di DB; peran dari masukan tidak menjadi otoritas.
//
// BaruLayananSandi(conn *sql.DB) *LayananSandi
// GantiSandi(ctx context.Context, p Pelaku, lama, baru string) error
// ResetSandiAdmin(ctx context.Context, p Pelaku, username string) (SandiAdmin, error)
//
// Hash dihitung sebelum transaksi. GantiSandi memeriksa ulang hash saat pengguna
// dikunci, mempertahankan hanya sesi p.SesiID; reset menolak diri sendiri dan
// menghapus semua sesi target. Mutasi dan audit tanpa rahasia harus atomik.
// Target reset hanya admin; reset guru tetap MS-06. Sandi tidak di-trim.
// Reset menghasilkan sandi acak 16 karakter dari tokenSesi; tampil sekali no-store.
type SandiAdmin struct {
	Username string
	Sandi    string
}
