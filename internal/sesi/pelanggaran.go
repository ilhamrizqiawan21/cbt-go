// Package sesi memegang aturan sesi ujian siswa.
//
// File ini adalah KONTRAK dari perancang (Claude). Implementasi Catat dikerjakan
// eksekutor sesuai docs/eksekusi/03-TODO.md item E1.1, test-first.
package sesi

import (
	"context"
	"errors"
	"time"

	"cbt-go/internal/galat"
)

// Jenis pelanggaran yang diterima server. Nilai lain ditolak (400).
const (
	JenisPindahTab        = "pindah_tab"
	JenisBlur             = "blur"
	JenisKeluarFullscreen = "keluar_fullscreen"
	JenisCopyPaste        = "copy_paste"
)

// JedaDedup: jenis sama dalam rentang ini dari sesi yang sama diabaikan (A5).
// Dihitung dengan jam database, bukan jam server aplikasi.
const JedaDedup = 3 * time.Second

var (
	ErrJenisTidakSah  = errors.New("jenis pelanggaran tidak sah") // HTTP 400
	ErrSesiTidakAktif = galat.ErrSesiTidakAktif                   // HTTP 403 lewat httpx.TulisGalatDomain
	ErrTokenLama      = galat.ErrTokenLama                        // HTTP 409
)

// LaporanPelanggaran adalah masukan dari WebSocket atau POST /api/pelanggaran.
type LaporanPelanggaran struct {
	SesiID      uint64
	DeviceToken string // sesi_login.device_token_hash pelaku (Perangkat.DeviceHash), bukan token mentah
	Jenis       string
}

// HasilPelanggaran dikirim balik ke klien dan dipakai untuk event realtime
// SESUDAH commit.
type HasilPelanggaran struct {
	Diabaikan bool // duplikat dalam JedaDedup, atau fullscreen di HP
	Jumlah    int
	Batas     int
	Terkunci  bool
}

// PencatatPelanggaran: satu-satunya jalur pencatatan pelanggaran (A1, A2, A5).
//
// Kewajiban implementasi, dalam SATU transaksi:
//  1. SELECT status, device_token, device_type ... FOR UPDATE.
//  2. status != 'sedang_ujian' -> ErrSesiTidakAktif; token beda -> ErrTokenLama.
//  3. keluar_fullscreen dari device_type 'hp' -> Diabaikan.
//  4. Jenis sama dalam JedaDedup (NOW(3) database) -> Diabaikan.
//  5. INSERT, hitung, bila >= batas: UPDATE ... SET status='keluar_paksa'
//     WHERE id=? AND status='sedang_ujian'.
//  6. Commit, baru caller mengirim event. Error DB dikembalikan, tidak ditelan.
type PencatatPelanggaran interface {
	Catat(ctx context.Context, l LaporanPelanggaran) (HasilPelanggaran, error)
}

// JenisSah melaporkan apakah jenis termasuk daftar yang diterima.
func JenisSah(j string) bool {
	switch j {
	case JenisPindahTab, JenisBlur, JenisKeluarFullscreen, JenisCopyPaste:
		return true
	}
	return false
}
