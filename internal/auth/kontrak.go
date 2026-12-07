// Package auth memegang login, sesi cookie, dan identitas pelaku request.
//
// File ini adalah KONTRAK dari perancang (Claude, AU-01). Implementasi ada di
// file lain paket ini sesuai tiket AU-02 (hash) dan AU-03 (sesi login).
package auth

import (
	"context"
	"errors"
	"time"
)

// Peran pelaku. Nilai sama dengan kolom pengguna.peran; siswa berasal dari tabel siswa.
type Peran string

const (
	PeranAdmin Peran = "admin"
	PeranGuru  Peran = "guru"
	PeranSiswa Peran = "siswa"
)

// NamaCookie sesi untuk semua peran. HttpOnly, SameSite=Lax, Path=/, tanpa Domain,
// Secure mengikuti config.
const NamaCookie = "cbt_sesi"

// UmurSesiStaf: admin dan guru. Sesi siswa berlaku sampai 23:59:59 hari login
// (zona +07:00), dihitung DB: TIMESTAMP(CURDATE(), '23:59:59').
const UmurSesiStaf = 12 * time.Hour

var (
	ErrKredensialSalah        = errors.New("auth: kredensial salah")                // 401, pesan tunggal ke pengguna
	ErrAkunNonaktif           = errors.New("auth: akun nonaktif")                   // 401, pesan SAMA dengan kredensial salah
	ErrSesiKedaluwarsa        = errors.New("auth: sesi tidak ada atau kedaluwarsa") // 401
	ErrTerlaluBanyakPercobaan = errors.New("auth: terlalu banyak percobaan")        // 429
)

// Pelaku adalah identitas request yang sudah lolos middleware sesi.
type Pelaku struct {
	ID     uint64 // pengguna.id untuk admin/guru, siswa.id untuk siswa
	Peran  Peran
	Nama   string
	SesiID uint64 // sesi_login.id
}

// SesiBaru adalah masukan Penyimpan.Buat. Tepat satu dari PenggunaID/SiswaID terisi;
// selain itu Buat mengembalikan error tanpa menulis apa pun.
type SesiBaru struct {
	PenggunaID uint64
	SiswaID    uint64
	UserAgent  string // dipotong 255 karakter
	IP         string
	// TokenLama: token cookie yang dibawa browser saat login (boleh kosong).
	// Barisnya dihapus dalam transaksi yang sama (rotasi, cegah fixation).
	TokenLama string
}

// SesiTerbit dikembalikan Buat. Token mentah tidak pernah disimpan; DB hanya
// menyimpan SHA-256 hex-nya.
type SesiTerbit struct {
	SesiID      uint64
	Token       string    // nilai cookie, 32 byte crypto/rand, base64url tanpa padding
	DeviceToken string    // hanya siswa (AU-06, G-026); kosong untuk staf
	Kedaluwarsa time.Time // dari DB, untuk atribut Expires cookie
}

// Penyimpan menyimpan sesi_login. Semua perbandingan waktu memakai NOW() DB.
type Penyimpan interface {
	// Buat menerbitkan sesi baru. Untuk siswa, AU-06 menambah aturan takeover;
	// AU-03 cukup menyimpan device_token_hash bila SiswaID terisi.
	Buat(ctx context.Context, s SesiBaru) (SesiTerbit, error)
	// Cari memetakan token cookie ke Pelaku. Tidak ada, kedaluwarsa, atau akun
	// nonaktif -> ErrSesiKedaluwarsa.
	Cari(ctx context.Context, token string) (Pelaku, error)
	// Hapus menghapus baris sesi milik token. Token tak dikenal bukan error.
	Hapus(ctx context.Context, token string) error
}

type kunciPelaku struct{}

// DenganPelaku menaruh pelaku di context. Hanya middleware sesi yang memanggilnya.
func DenganPelaku(ctx context.Context, p Pelaku) context.Context {
	return context.WithValue(ctx, kunciPelaku{}, p)
}

// PelakuDari membaca pelaku dari context. ok=false berarti request belum login.
func PelakuDari(ctx context.Context) (Pelaku, bool) {
	p, ok := ctx.Value(kunciPelaku{}).(Pelaku)
	return p, ok
}
