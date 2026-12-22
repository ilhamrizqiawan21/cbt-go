package master

// File ini KONTRAK MS-06 dari perancang (Claude, G-071). Implementasi di guru.go oleh
// eksekutor, test-first. Jangan ubah file ini.
//
// Akun guru = baris tabel pengguna dengan peran 'guru'. Akun admin TIDAK dikelola di
// sini (dibuat lewat CLI `cbt-go admin buat`, AU-09): setiap fungsi di bawah hanya
// melihat peran 'guru', sehingga id milik admin diperlakukan seperti tidak ada.

import (
	"fmt"
	"regexp"

	"cbt-go/internal/galat"
)

var (
	ErrGuruTidakAda    = fmt.Errorf("master: guru tidak ada: %w", galat.ErrTidakDitemukan)         // 404 (juga id milik admin)
	ErrUsernameDipakai = fmt.Errorf("master: username sudah dipakai: %w", galat.ErrKonflik)        // 409 (admin atau guru lain)
	ErrGuruDipakai     = fmt.Errorf("master: guru masih dirujuk data ujian: %w", galat.ErrKonflik) // 409, hapus ditolak
	ErrInputGuru       = fmt.Errorf("master: input guru tidak sah: %w", galat.ErrTidakValid)       // 400
)

const (
	MaksRuneNamaGuru = 150
	MaksPanjangNIP   = 32
	// Kata sandi yang diisi admin: 8..auth.MaksPanjangSandi byte, tanpa aturan lain.
	MinPanjangSandiGuru = 8
	// Kata sandi yang dibangkitkan: PanjangSandiBangkit karakter dari AbjadSandi
	// (huruf kecil + angka tanpa karakter mirip: i l o 0 1), crypto/rand, tanpa bias
	// modulo (pakai rand.Int dengan batas len(AbjadSandi)).
	PanjangSandiBangkit = 10
	AbjadSandi          = "abcdefghjkmnpqrstuvwxyz23456789"
)

// polaUsername berlaku sesudah strings.ToLower(strings.TrimSpace(u)). Username disimpan
// dalam bentuk huruf kecil itu (login staf membandingkan tanpa peka huruf, AU-04).
var polaUsername = regexp.MustCompile(`^[a-z0-9._-]{3,64}$`)

// Fungsi paket (diimplementasikan eksekutor di guru.go, pola NISSah/PINSah):
//
//	// UsernameSah melaporkan apakah u, SESUDAH ToLower(TrimSpace), cocok polaUsername.
//	// Dipakai handler untuk galat inline sebelum memanggil domain.
//	func UsernameSah(u string) bool

// Guru adalah akun guru untuk halaman admin.
type Guru struct {
	ID       uint64
	Username string
	Nama     string
	// NIP: NIP/NUPTK/NPK yang diisi guru sendiri; kosong bila belum diisi.
	NIP   string
	Aktif bool
	// Mapel: nama mapel yang diampu (guru_mapel JOIN mapel), urut nama. Hanya dibaca;
	// penugasan diatur di halaman mapel (MS-08b, master.AturGuru).
	Mapel []string
}

// MasukanGuru adalah masukan BuatGuru/UbahGuru.
type MasukanGuru struct {
	Username string // dinormalisasi ToLower(TrimSpace); wajib UsernameSah
	Nama     string // TrimSpace, 1..MaksRuneNamaGuru rune
	// Sandi hanya dipakai BuatGuru: "" -> dibangkitkan; selain itu
	// MinPanjangSandiGuru..auth.MaksPanjangSandi byte (tidak di-trim). UbahGuru
	// mengabaikannya (ganti sandi hanya lewat ResetSandiGuru).
	Sandi string
	// NIP: NIP/NUPTK/NPK (G-137). nil = tidak diubah; "" = dikosongkan; selain itu NormalisasiNIP.
	NIP *string
}

// Kontrak method *Layanan (diimplementasikan eksekutor di guru.go):
//
//	// DaftarGuru: semua guru urut nama lalu id, Mapel terisi. Maksimal DUA query
//	// (guru, lalu guru_mapel JOIN mapel untuk id-id itu) atau satu query GROUP_CONCAT;
//	// tidak boleh satu query per guru.
//	func (l *Layanan) DaftarGuru(ctx context.Context) ([]Guru, error)
//	func (l *Layanan) AmbilGuru(ctx context.Context, id uint64) (Guru, error)
//
//	// BuatGuru menyimpan hash (auth.Hash, dihitung SEBELUM transaksi) dan
//	// mengembalikan sandi mentah SEKALI. Peran selalu 'guru', aktif true.
//	func (l *Layanan) BuatGuru(ctx context.Context, pelakuID uint64, m MasukanGuru) (Guru, string, error)
//
//	// UbahGuru mengubah username, nama, aktif. aktif true -> false menghapus semua
//	// sesi_login guru itu di transaksi yang sama (guru langsung keluar).
//	func (l *Layanan) UbahGuru(ctx context.Context, pelakuID, id uint64, m MasukanGuru, aktif bool) (Guru, error)
//
//	// ResetSandiGuru membangkitkan sandi baru, menyimpan hash, menghapus semua
//	// sesi_login guru itu di transaksi yang sama, lalu mengembalikan Guru (sesudah
//	// reset) dan sandi mentah SEKALI. Handler memakai Guru.Username untuk
//	// auth.PembatasMasuk.BukaStaf.
//	func (l *Layanan) ResetSandiGuru(ctx context.Context, pelakuID, id uint64) (Guru, string, error)
//
//	// HapusGuru: kunci baris (FOR UPDATE, peran guru), lalu DELETE. Dirujuk ujian,
//	// nilai_essay, atau buka_kunci (MySQL 1451) -> ErrGuruDipakai (pakai nonaktif).
//	// guru_mapel dan sesi_login ikut terhapus (ON DELETE CASCADE).
//	func (l *Layanan) HapusGuru(ctx context.Context, pelakuID, id uint64) error
//
// Aturan:
//  1. Semua mutasi: db.DalamTx + audit.Catat di tx yang sama, Objek "pengguna",
//     aksi audit.AksiGuruBuat/Ubah/ResetSandi/Hapus. Detail memuat username, nama,
//     aktif seperlunya; TIDAK PERNAH sandi mentah maupun hash.
//  2. Setiap query baca/ubah memakai `peran = 'guru'`; id admin -> ErrGuruTidakAda
//     tanpa mengubah apa pun.
//  3. Duplikat username (MySQL 1062, termasuk bentrok dengan admin) ->
//     ErrUsernameDipakai. Masukan tidak sah -> ErrInputGuru tanpa query.
//  4. Sandi tidak pernah di-log, tidak masuk galat, tidak masuk audit.
