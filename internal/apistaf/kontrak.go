// Package apistaf memegang handler JSON untuk halaman staf (admin/guru) yang perlu
// pembaruan tanpa muat ulang halaman. v1: hanya monitor ujian (RT-02, G-066).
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

// Deps dirakit di cmd/server/main.go (composition root, G-056).
type Deps struct {
	Log     *slog.Logger
	Monitor PembacaMonitor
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
