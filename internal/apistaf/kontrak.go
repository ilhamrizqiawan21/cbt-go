// Package apistaf memegang handler JSON untuk halaman staf (admin/guru) yang perlu
// pembaruan tanpa muat ulang halaman: monitor ujian (RT-02, G-066) dan aksi pengawas
// (PW-02, G-070).
//
// File ini KONTRAK RT-01 dari perancang (Claude, G-066). Implementasi di file lain
// paket ini oleh eksekutor, test-first. Jangan ubah file ini.
package apistaf

import (
	"context"
	"log/slog"

	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

// PembacaMonitor adalah bagian *sesi.LayananDB; tes memakai tiruan.
type PembacaMonitor interface {
	Monitor(ctx context.Context, oleh auth.Pelaku, ujianID uint64) (sesi.Monitor, error)
}

// PengelolaSesi adalah bagian *sesi.LayananDB untuk aksi pengawas (PW-02). Domain
// sudah memeriksa akses (akses.BolehKelolaUjian), mengunci baris, dan menulis
// log_aktivitas; handler tidak menambah log apa pun.
type PengelolaSesi interface {
	BukaKunci(ctx context.Context, oleh auth.Pelaku, sesiID uint64, alasan string) (sesi.Info, error)
	PaksaSelesai(ctx context.Context, oleh auth.Pelaku, sesiID uint64) (sesi.Info, error)
	TambahWaktu(ctx context.Context, oleh auth.Pelaku, t sesi.Tambahan) ([]sesi.Info, error)
}

// Deps dirakit di cmd/server/main.go (composition root, G-056).
type Deps struct {
	Log     *slog.Logger
	Monitor PembacaMonitor
	// PW-02: diisi layananSesi yang sama dengan Monitor.
	Sesi PengelolaSesi
}

// BatasBodyAksi: batas body JSON ketiga rute aksi (alasan maks 255 rune UTF-8).
const BatasBodyAksi = 2 << 10

// MasukanBukaKunci adalah body POST /api/staf/sesi/{id}/buka-kunci.
// Alasan boleh kosong; panjang dicek domain (sesi.MaksAlasanBukaKunci -> 400).
type MasukanBukaKunci struct {
	Alasan string `json:"alasan"`
}

// MasukanTambahWaktu adalah body POST /api/ujian/{id}/tambah-waktu.
// SesiID 0 (atau tidak dikirim) = semua sesi sedang_ujian/keluar_paksa ujian itu.
// Menit dicek domain (sesi.MinTambahMenit..sesi.MaksTambahMenit -> 400).
type MasukanTambahWaktu struct {
	Menit  int    `json:"menit"`
	SesiID uint64 `json:"sesi_id"`
}

// HasilTambahWaktu adalah respons 200 tambah-waktu. Jumlah = len(Sesi); 0 berarti
// tidak ada sesi aktif (bukan galat).
type HasilTambahWaktu struct {
	Jumlah int         `json:"jumlah"`
	Sesi   []sesi.Info `json:"sesi"`
}

// Kontrak fungsi (diimplementasikan eksekutor):
//
//	// Pasang mendaftarkan rute API staf ke mux. main.go memanggilnya di dalam
//	// httpx.Deps.Rute bersama halaman.Pasang dan apisiswa.Pasang.
//	func Pasang(mux *http.ServeMux, d Deps)
//
// Rute:
//   - GET /api/ujian/{id}/monitor -> auth.WajibPeran(PeranAdmin, PeranGuru) ->
//     d.Monitor.Monitor(ctx, pelaku, id) -> 200 sesi.Monitor (JSON, docs/API.md).
//
// Aturan:
//  1. Header Cache-Control: no-store dipasang SEBELUM otorisasi (pola apisiswa), jadi
//     401/403 juga tidak disimpan.
//  2. Belum masuk -> 401 JSON belum_masuk; siswa -> 403 JSON terlarang (perilaku
//     WajibPeran untuk /api/).
//  3. {id} bukan bilangan > 0 -> 404 tidak_ditemukan tanpa memanggil domain.
//  4. Galat domain lewat httpx.TulisGalatDomain (403 akses, 404 ErrUjianTidakAda,
//     400 ErrInputTidakSah, lainnya 500 generik tanpa detail SQL).
//  5. Hanya GET; metode lain 405 dari ServeMux. Tanpa body, tanpa query string.
//  6. Tanpa log_aktivitas (baca-saja) dan tanpa log per request selain middleware
//     yang ada: polling 2 detik dari banyak pengawas tidak boleh membanjiri log.
//
// Rute aksi PW-02 (G-070), semuanya POST, auth.WajibPeran(PeranAdmin, PeranGuru):
//   - POST /api/staf/sesi/{id}/buka-kunci   body MasukanBukaKunci
//     -> d.Sesi.BukaKunci(ctx, pelaku, id, in.Alasan) -> 200 sesi.Info
//   - POST /api/staf/sesi/{id}/paksa-selesai body {} (objek kosong wajib)
//     -> d.Sesi.PaksaSelesai(ctx, pelaku, id) -> 200 sesi.Info
//   - POST /api/ujian/{id}/tambah-waktu      body MasukanTambahWaktu
//     -> d.Sesi.TambahWaktu(ctx, pelaku, sesi.Tambahan{UjianID: id, SesiID: in.SesiID,
//     Menit: in.Menit}) -> 200 HasilTambahWaktu (Sesi tidak pernah null di JSON)
// Prefiks /api/staf/sesi/ dipisah dari /api/sesi/ milik siswa (apisiswa) agar peran
// per prefiks tetap satu. Kepemilikan sesi atas ujian dicek domain (TambahWaktu:
// sesi_id milik ujian lain -> ErrSesiTidakAda 404).
// Aturan aksi:
//  7. no-store sebelum otorisasi (aturan 1). {id} bukan bilangan > 0 -> 404 tanpa
//     memanggil domain dan tanpa membaca body.
//  8. Body lewat httpx.BacaJSON(w, r, &in, BatasBodyAksi): Content-Type wajib
//     application/json (415), field asing 400, lebih dari batas 413, tanpa memanggil
//     domain. JSON wajib juga mencegah form lintas situs tanpa preflight; CSRF utama
//     tetap http.CrossOriginProtection di httpx.NewRouter.
//  9. Galat domain lewat httpx.TulisGalatDomain apa adanya: ErrTidakTerkunci 409
//     konflik, ErrSudahSelesai 409 sudah_selesai, ErrWaktuHabis 403 waktu_habis,
//     ErrSesiTidakAktif 403 sesi_tidak_aktif, ErrSesiTidakAda 404, ErrInputTidakSah
//     400, akses 403 terlarang, lainnya 500 generik. Klien membedakan 403 lewat
//     error.kode, bukan status saja.
// 10. Tidak ada retry atau idempoten di server. TambahWaktu TIDAK idempoten: klien
//     wajib mencegah kirim ganda dan tidak mengulang otomatis saat jaringan gagal.
