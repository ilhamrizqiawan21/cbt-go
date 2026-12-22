// Package apisiswa memegang handler JSON untuk halaman ujian siswa (/api/sesi/...).
// HTML siswa (login, beranda, mulai, halaman ujian) ada di paket halaman.
//
// File ini KONTRAK AU-12a dari perancang (Claude, G-062). Implementasi di file lain
// paket ini oleh eksekutor, test-first. Jangan ubah file ini.
package apisiswa

import (
	"context"
	"log/slog"

	"cbt-go/internal/sesi"
)

// Batas ukuran body request (byte), diperiksa lewat httpx.BacaJSON (413 bila lebih).
const (
	BatasBodyJawaban     = 256 << 10 // JW-04, docs/API.md
	BatasBodyPelanggaran = 1 << 10
)

// LayananSesi adalah bagian *sesi.LayananDB yang dipakai API siswa; tes memakai tiruan.
type LayananSesi interface {
	Muat(ctx context.Context, p sesi.Perangkat, sesiID uint64) (sesi.Muatan, error)
	Sinkron(ctx context.Context, p sesi.Perangkat, sesiID uint64, item []sesi.ItemJawaban) (sesi.HasilSinkron, error)
	Selesai(ctx context.Context, p sesi.Perangkat, sesiID uint64) (sesi.Info, error)
	SelesaiOtomatis(ctx context.Context, p sesi.Perangkat, sesiID uint64) (sesi.Info, error)
	Detak(ctx context.Context, p sesi.Perangkat, sesiID uint64) error
	Catat(ctx context.Context, p sesi.Perangkat, sesiID uint64, jenis string) (sesi.HasilPelanggaran, error)
}

// Deps dirakit di cmd/server/main.go (composition root, G-056).
type Deps struct {
	Log  *slog.Logger
	Sesi LayananSesi
	// Bukti APK asli (EB-07, G-127; ditambahkan di luar kontrak AU-12a). Bukti nil = rute
	// /api/aplikasi/* tidak dipasang dan /api/sesi/* tidak digerbang (tes lama).
	Bukti *Bukti
}

// Kontrak fungsi (diimplementasikan eksekutor):
//
//	// Pasang mendaftarkan semua rute API siswa ke mux. main.go memanggilnya di dalam
//	// httpx.Deps.Rute bersama halaman.Pasang.
//	func Pasang(mux *http.ServeMux, d Deps)
//
// Aturan bersama (G-062):
//  1. Semua rute dibungkus auth.WajibPeran(auth.PeranSiswa): belum masuk -> 401 JSON
//     belum_masuk; staf -> 403 JSON (sudah perilaku WajibPeran untuk /api/).
//  2. Perangkat dari auth.PelakuDari(ctx): sesi.Perangkat{SiswaID: Pelaku.ID,
//     DeviceHash: Pelaku.DeviceHash, Jenis: Pelaku.Jenis}. Tidak ada token/ID siswa dari
//     body atau query.
//  3. {id} bukan bilangan > 0 -> 404 tidak_ditemukan (sama dengan sesi milik orang lain).
//  4. Galat domain lewat httpx.TulisGalatDomain(w, r, d.Log, err); galat baca body lewat
//     *httpx.GalatBaca (status/kode miliknya). Pesan internal tidak bocor (500 generik).
//  5. Semua respons memasang header Cache-Control: no-store.
//  6. Event realtime BELUM di sini (RT-04/RT-05 menambahkan pemanggil sesudah commit).
//
// Rute:
//   - GET  /api/sesi/{id}/soal         -> Muat -> 200 sesi.Muatan.
//   - POST /api/sesi/{id}/jawaban      -> body {"item":[...]} (docs/API.md, G-054),
//     BatasBodyJawaban; "item" wajib ada (null/tiada -> 400); -> Sinkron -> 200
//     {"ack":[...],"sesi":{...}}.
//   - POST /api/sesi/{id}/selesai      -> tanpa body (body apa pun diabaikan) -> Selesai;
//     dengan ?otomatis=1 -> SelesaiOtomatis (200 status sedang_ujian bila waktu belum habis).
//     -> 200 sesi.Info.
//   - POST /api/sesi/{id}/detak        -> tanpa body -> Detak -> 204 tanpa isi.
//   - POST /api/sesi/{id}/pelanggaran  -> body {"jenis":"pindah_tab"},
//     BatasBodyPelanggaran -> Catat -> 200 sesi.HasilPelanggaran
//     ({"diabaikan":false,"sesi_id":..,"status":..,"pelanggaran":..,"batas_pelanggaran":..}).
//     Menggantikan POST /api/pelanggaran Node (G-009): sesi dari path, bukan dari session
//     server; bentuk galat mengikuti httpx (G-062). Perilaku A1/A2/A5 tetap (Catat).
//
// Kode galat yang harus dibedakan klien (httpx.petaGalatDomain, G-062):
//
//	403 sesi_tidak_aktif (terkunci), 403 waktu_habis, 409 token_lama, 409 sudah_selesai,
//	404 tidak_ditemukan, 400 tidak_valid, 401 belum_masuk, 413 terlalu_besar,
//	415 jenis_konten.
