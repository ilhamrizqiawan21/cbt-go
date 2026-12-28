// Package sesi memegang aturan sesi ujian siswa.
//
// File ini adalah KONTRAK dari perancang (Claude, AC-00, revisi G-059). Implementasi
// Catat dikerjakan eksekutor di pelanggaran_catat.go (tiket AC-01), test-first.
package sesi

import (
	"context"
	"fmt"
	"time"

	"cbt-go/internal/galat"
)

// Jenis pelanggaran yang diterima server. Nilai lain ditolak (400).
const (
	JenisPindahTab        = "pindah_tab"
	JenisBlur             = "blur"
	JenisKeluarFullscreen = "keluar_fullscreen"
	JenisCopyPaste        = "copy_paste"
	// JenisLepasSematan: APK ujian melaporkan sematan layar dilepas saat ujian (EB-06,
	// G-124). Satu kali langsung mengunci sesi tanpa menunggu batas_pelanggaran.
	JenisLepasSematan = "lepas_sematan"
)

// JedaDedup: jenis sama dalam rentang ini dari sesi yang sama diabaikan (A5).
// Dihitung dengan jam database, bukan jam server aplikasi.
const JedaDedup = 3 * time.Second

var (
	ErrJenisTidakSah  = fmt.Errorf("sesi: jenis pelanggaran tidak sah: %w", galat.ErrTidakValid) // HTTP 400
	ErrSesiTidakAktif = galat.ErrSesiTidakAktif                                                  // HTTP 403 lewat httpx.TulisGalatDomain
	ErrTokenLama      = galat.ErrTokenLama                                                       // HTTP 409
)

// HasilPelanggaran dikembalikan Catat. Info dibaca di transaksi yang sama sesudah
// penulisan; pemanggil (AC-02 / RT) mengirim respons dan event SESUDAH commit.
// Terkunci = Info.Status == StatusKeluarPaksa.
type HasilPelanggaran struct {
	Diabaikan bool `json:"diabaikan"` // tidak ada baris baru (lihat aturan 4-6)
	Info
}

// PencatatPelanggaran: satu-satunya jalur pencatatan pelanggaran (G-005, A1, A2, A5).
// Diimplementasikan *LayananDB (AC-01, file pelanggaran_catat.go). Revisi kontrak G-059.
//
// Aturan Catat:
//  1. sesiID 0 atau p.DeviceHash "" -> ErrInputTidakSah; !JenisSah(jenis) -> ErrJenisTidakSah.
//     Keduanya tanpa statement.
//  2. db.DalamTx. Kunci HANYA baris sesi (jangan JOIN ujian di query FOR UPDATE: itu
//     mengunci baris ujian dan menyerialkan seluruh peserta):
//     `SELECT siswa_id, status, device_token, device_type, batas_waktu <= NOW()
//     FROM sesi_ujian WHERE id=? FOR UPDATE`.
//  3. Tidak ada / siswa_id != p.SiswaID -> ErrSesiTidakAda; device_token != p.DeviceHash
//     -> ErrTokenLama; status != sedang_ujian -> ErrSesiTidakAktif (termasuk selesai dan
//     keluar_paksa). Urutan cek persis seperti ini (sama dengan Detak).
//  4. Waktu habis (batas_waktu <= NOW(), termasuk masa grace) -> Diabaikan. Pelanggaran
//     sesudah waktu habis tidak boleh mengubah cara selesai menjadi autofinalize_kunci.
//  5. keluar_fullscreen dihitung untuk semua perangkat (hp, laptop, NULL); skema HP longgar
//     G-024 dibatalkan (G-116). device_type hanya dicatat pada baris pelanggaran.
//  6. Dedup A5: ada baris jenis sama untuk sesi ini dengan
//     `dicatat_pada > NOW(3) - INTERVAL 3 SECOND` (JedaDedup, jam DB) -> Diabaikan.
//     Aman paralel karena baris sesi terkunci (langkah 2).
//  7. INSERT pelanggaran(sesi_id, jenis, device_type, dicatat_pada) dengan
//     dicatat_pada = GREATEST(NOW(3), COALESCE((SELECT MAX(dibuka_pada) FROM buka_kunci
//     WHERE sesi_id=?) + INTERVAL 1000 MICROSECOND, NOW(3))), yaitu paling cepat 1 ms
//     SESUDAH buka kunci terakhir. Alasan: hitungan memakai `dicatat_pada > MAX(dibuka_pada)`
//     (bacaInfo) pada kolom DATETIME(3); tanpa ini pelanggaran pada milidetik yang sama
//     dengan buka kunci tidak terhitung. Monoton karena pelanggaran dan buka_kunci hanya
//     ditulis di bawah kunci baris sesi.
//  8. Hitung pelanggaran sejak buka kunci terakhir dengan ekspresi YANG SAMA dengan
//     bacaInfo (ekstrak ke satu konstanta/helper tidak diekspor, dipakai keduanya).
//     Hitungan >= ujian.batas_pelanggaran (baca tanpa kunci), atau jenis lepas_sematan
//     (EB-06), -> TransisiSah(sedang_ujian,
//     keluar_paksa) lalu `UPDATE sesi_ujian SET status=? WHERE id=? AND status=?`
//     (konstanta Go sebagai argumen), RowsAffected harus 1.
//  9. Info lewat bacaInfo(tx) untuk semua hasil sukses (Diabaikan juga).
//  10. Tanpa log_aktivitas (tabel pelanggaran adalah catatannya). Galat DB dikembalikan
//     terbungkus %w, tidak ditelan.
//  11. Statement tetap per panggilan (tidak bergantung jumlah pelanggaran lama).
type PencatatPelanggaran interface {
	Catat(ctx context.Context, p Perangkat, sesiID uint64, jenis string) (HasilPelanggaran, error)
}

// JenisSah melaporkan apakah jenis termasuk daftar yang diterima.
func JenisSah(j string) bool {
	switch j {
	case JenisPindahTab, JenisBlur, JenisKeluarFullscreen, JenisCopyPaste, JenisLepasSematan:
		return true
	}
	return false
}
