// Package auth memegang login, sesi cookie, dan identitas pelaku request.
//
// File ini adalah KONTRAK dari perancang (Claude, AU-01). Implementasi ada di
// file lain paket ini sesuai tiket AU-02 (hash) dan AU-03 (sesi login).
package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cbt-go/internal/galat"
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
	ErrKredensialSalah        = errors.New("auth: kredensial salah")                                     // 401, pesan tunggal ke pengguna
	ErrAkunNonaktif           = errors.New("auth: akun nonaktif")                                        // 401, pesan SAMA dengan kredensial salah
	ErrSesiKedaluwarsa        = errors.New("auth: sesi tidak ada atau kedaluwarsa")                      // 401
	ErrTerlaluBanyakPercobaan = fmt.Errorf("auth: terlalu banyak percobaan: %w", galat.ErrTerlaluBanyak) // 429 lewat httpx
	// ErrSesiAktifDiPerangkatLain: login siswa ditolak karena sesi ujiannya masih aktif (detak segar)
	// di perangkat lain. Mencegah teman yang tahu NIS dan PIN mapel merebut ujian yang sedang berjalan.
	// Bila perangkat itu bermasalah (detak berhenti), login ulang boleh setelah MasaAktifSesiUjian.
	ErrSesiAktifDiPerangkatLain = errors.New("auth: ujian sedang aktif di perangkat lain") // 409

	// Penanda internal agar penghitung tebakan bisa membedakan NIS tak dikenal dari PIN salah.
	// Keduanya membungkus ErrKredensialSalah, jadi pesan ke pengguna tetap tunggal.
	errNISTidakAda = fmt.Errorf("nis tidak ada: %w", ErrKredensialSalah)
	errPINSalah    = fmt.Errorf("pin salah: %w", ErrKredensialSalah)
)

// MasaAktifSesiUjian: sesi_ujian berstatus sedang_ujian/keluar_paksa dengan detak
// (COALESCE(terakhir_aktif, mulai_pada)) lebih baru dari ini dianggap masih dipakai perangkatnya,
// dan login baru tidak boleh mengambil alihnya. Sama dengan ambang "online" monitor, 3*sesi.JedaDetak.
// Perangkat yang mati atau terputus tetap bisa diganti setelah masa ini lewat.
const MasaAktifSesiUjian = 45 * time.Second

// Pembatasan login (AU-08a, G-048; kunci akun diubah AU-13, G-068), di memori proses lewat paket batas:
//
//   - Per (akun, IP): MaksGagalAkun kegagalan dalam JedaGagalAkun sejak kegagalan pertama
//     mengunci pasangan itu JedaGagalAkun. Kunci "siswa:"+lower(trim(NIS))+"|"+IP dan
//     "staf:"+lower(trim(username))+"|"+IP. Login sukses menghapus hitungan pasangan itu.
//     Alasan G-068: kunci per akun saja bisa dipakai siswa lain untuk mengunci akun korban.
//
//   - Pemulihan (AU-13): reset PIN oleh admin memanggil (*PembatasMasuk).BukaSiswa(nis),
//     yang menghapus hitungan NIS itu dari SEMUA IP (perlu bila banyak siswa satu IP NAT):
//
//     func (b *PembatasMasuk) BukaSiswa(nis string)
//
//   - Per IP: lebih dari MaksPercobaanIP percobaan (sukses maupun gagal) dalam satu
//     JendelaIP ditolak sampai jendela berganti. Ambang tinggi karena ±450 siswa
//     berbagi satu IP NAT sekolah.
//
// Keduanya ditolak dengan ErrTerlaluBanyakPercobaan (429) tanpa menyentuh DB.
//
// Khusus login siswa (laju per IP diganti karena satu siswa yang membanjiri IP NAT sekolah
// bisa mengunci ±450 siswa lain, dan kunci per (NIS, IP) lolos bila NIS diganti-ganti):
//
//   - Banjir: lebih dari MaksPercobaanSiswaIP percobaan per JendelaIP per IP ditolak. Ambang
//     jauh di atas pemakaian sah, hanya menahan banjir permintaan.
//   - Tebakan: per IP, jumlah PIN BERBEDA yang salah (untuk NIS yang ada) dan jumlah NIS
//     BERBEDA yang tak dikenal dalam JendelaTebakan dibatasi MaksTebakanPIN / MaksTebakanNIS;
//     lewat dari itu IP dikunci JedaTebakan. PIN salah yang sama dari banyak siswa (guru salah
//     umumkan PIN) dihitung SATU, sehingga kelas yang salah ketik tidak terkunci.
const (
	MaksGagalAkun   = 5
	JedaGagalAkun   = 5 * time.Minute
	MaksPercobaanIP = 600
	JendelaIP       = time.Minute

	MaksPercobaanSiswaIP = 3000
	MaksTebakanPIN       = 100
	MaksTebakanNIS       = 100
	JendelaTebakan       = 10 * time.Minute
	JedaTebakan          = 10 * time.Minute
)

// Pelaku adalah identitas request yang sudah lolos middleware sesi.
type Pelaku struct {
	ID     uint64 // pengguna.id untuk admin/guru, siswa.id untuk siswa
	Peran  Peran
	Nama   string
	SesiID uint64 // sesi_login.id
	// DeviceHash: sesi_login.device_token_hash, hanya siswa (G-026, AU-06). Dipakai
	// sesi.Perangkat untuk dibandingkan dengan sesi_ujian.device_token.
	DeviceHash string
	// MapelID: sesi_login.mapel_id, hanya siswa; 0 = tanpa pembatas.
	MapelID uint64
	// Jenis: perangkat.Jenis(sesi_login.user_agent), hanya siswa (AU-07, G-046); kosong
	// untuk staf. Diteruskan ke sesi.Perangkat.Jenis.
	Jenis string
	// Aplikasi: perangkat.Aplikasi(sesi_login.user_agent), versi APK ujian sekolah, hanya
	// siswa (EB-03, G-123); kosong bila login bukan dari APK.
	Aplikasi string
	// AplikasiTerverifikasi: sesi_login.aplikasi_terverifikasi_pada terisi, yaitu sesi ini
	// lolos bukti APK asli (key attestation, EB-07, G-127). Hanya siswa.
	AplikasiTerverifikasi bool
}

// SesiBaru adalah masukan Penyimpan.Buat. Tepat satu dari PenggunaID/SiswaID terisi;
// selain itu Buat mengembalikan error tanpa menulis apa pun.
type SesiBaru struct {
	PenggunaID uint64
	SiswaID    uint64
	// MapelID: hanya sesi siswa. Mapel dari PIN login (pin_mapel); sesi hanya boleh
	// melihat dan memulai ujian mapel ini. 0 = tanpa pembatas (tidak dipakai login siswa).
	MapelID   uint64
	UserAgent string // dipotong 255 karakter
	IP        string
	// TokenLama: token cookie yang dibawa browser saat login (boleh kosong).
	// Barisnya dihapus dalam transaksi yang sama (rotasi, cegah fixation).
	TokenLama string
}

// SesiTerbit dikembalikan Buat. Token mentah tidak pernah disimpan; DB hanya
// menyimpan SHA-256 hex-nya.
type SesiTerbit struct {
	SesiID      uint64
	AkunID      uint64    // pengguna.id (staf) atau siswa.id; dipakai pencatat aktivitas login (AU-14)
	Token       string    // nilai cookie, 32 byte crypto/rand, base64url tanpa padding
	DeviceToken string    // hanya siswa (AU-06, G-026); kosong untuk staf
	Kedaluwarsa time.Time // dari DB, untuk atribut Expires cookie
	// DiambilAlih: sesi_ujian.id siswa yang device_token-nya diganti login ini
	// (status sedang_ujian/keluar_paksa). Pemanggil mengirim event diambil_alih
	// SESUDAH commit (RT-02). Kosong untuk staf.
	DiambilAlih []uint64
}

// Penyimpan menyimpan sesi_login. Semua perbandingan waktu memakai NOW() DB.
type Penyimpan interface {
	// Buat menerbitkan sesi baru. Untuk siswa (AU-06, G-038), dalam transaksi yang sama:
	// kunci baris siswa FOR UPDATE, simpan device_token_hash baru, lalu
	// UPDATE sesi_ujian SET device_token=<hash baru>, device_type=perangkat.Jenis(UserAgent
	// yang sudah dipotong 255) untuk sesi sedang_ujian/keluar_paksa siswa itu (AU-07).
	// Baris sesi_login lama TIDAK dihapus, sehingga perangkat lama tetap masuk tetapi setiap aksi ujian ditolak sesi.ErrTokenLama (409).
	Buat(ctx context.Context, s SesiBaru) (SesiTerbit, error)
	// Cari memetakan token cookie ke Pelaku. Tidak ada, kedaluwarsa, atau akun
	// nonaktif -> ErrSesiKedaluwarsa. Untuk siswa, Pelaku.DeviceHash (AU-06) dan
	// Pelaku.Jenis (AU-07) diisi.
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
