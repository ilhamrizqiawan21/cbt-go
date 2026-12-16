package sesi

// File ini KONTRAK SE-05 dari perancang (Claude, G-057). Implementasi di
// autofinalize.go. Isolasi data kunci rusak ditambahkan pada perbaikan temuan backend.

import "time"

const (
	// JedaAutofinalize: jarak antar putaran pekerja.
	JedaAutofinalize = 30 * time.Second
	// BatchAutofinalize: sesi maksimum per transaksi.
	BatchAutofinalize = 100
)

// Kontrak (diimplementasikan eksekutor di autofinalize.go):
//
//	// Autofinalize menjalankan SATU batch: menyelesaikan maks `maks` sesi yang
//	// waktunya habis, dalam satu transaksi, lalu mengembalikan Info sesi yang berubah
//	// (dibaca SESUDAH commit). Jika kunci rusak, batch dibagi untuk melanjutkan
//	// sesi sehat sampai maks dan hasil parsial boleh disertai galat.
//	func (l *LayananDB) Autofinalize(ctx context.Context, maks int) ([]Info, error)
//
//	// JalankanAutofinalize memanggil Autofinalize setiap `jeda` sampai ctx selesai.
//	// Dalam satu putaran, batch diulang selama hasilnya == maks (habiskan antrean),
//	// lalu menunggu jeda berikutnya. Galat dicatat ke log (Warn) dan TIDAK
//	// menghentikan pekerja. sesudah (boleh nil) dipanggil per batch yang tidak kosong,
//	// di luar transaksi. Kembali tanpa galat saat ctx selesai; tx yang sedang jalan
//	// dibatalkan lewat ctx (rollback), tidak ada sesi setengah selesai.
//	func JalankanAutofinalize(ctx context.Context, l *LayananDB, jeda time.Duration, maks int, log *slog.Logger, sesudah func([]Info))
//
// Aturan Autofinalize (G-057, pola kunci G-052):
//  1. maks < 1 -> ErrInputTidakSah.
//  2. Kandidat TANPA kunci, di luar tx, lewat idx_sesi_batas:
//     `SELECT id FROM sesi_ujian WHERE status IN ('sedang_ujian','keluar_paksa')
//     AND batas_waktu < NOW() - INTERVAL 30 SECOND AND id > ? ORDER BY id LIMIT ?`.
//     Jeda 30 detik (>= MasaTenggangSinkron, kini 0): batch jawaban terakhir yang sah tidak boleh
//     ditolak ErrSudahSelesai karena autofinalize lebih cepat. Kosong -> []Info{}.
//  3. db.DalamTx. Kunci lewat PK urut id, MELEWATI baris yang sedang dikunci
//     (Selesai, Sinkron, TambahWaktu, PaksaSelesai, Catat pelanggaran):
//     `SELECT id FROM sesi_ujian FORCE INDEX (PRIMARY) WHERE id IN (...) AND
//     status IN ('sedang_ujian','keluar_paksa') AND batas_waktu < NOW() - INTERVAL 30 SECOND
//     ORDER BY id FOR UPDATE SKIP LOCKED`. Syarat diulang karena keadaan bisa berubah
//     sejak langkah 2 (mis. TambahWaktu memundurkan batas_waktu). Yang terlewati
//     diambil putaran berikutnya. Kosong -> commit tanpa tulis, []Info{}.
//  4. SATU UPDATE untuk semua id terkunci:
//     `UPDATE sesi_ujian FORCE INDEX (PRIMARY) SET cara_selesai = IF(status = ?, ?, ?),
//     status = ?, selesai_pada = NOW() WHERE id IN (...) AND status IN (?, ?)`
//     dengan argumen dari konstanta Go: StatusKeluarPaksa, CaraAutofinalizeKunci,
//     CaraWaktuHabis, StatusSelesai, StatusSedangUjian, StatusKeluarPaksa (tanpa string
//     status/cara lepas di SQL). cara_selesai WAJIB ditulis sebelum status (MySQL
//     mengevaluasi dari kiri). RowsAffected harus sama dengan jumlah terkunci; selain
//     itu galat (tx rollback). Tes memastikan pasangan itu lolos
//     CaraSah(StatusSedangUjian, CaraWaktuHabis) dan CaraSah(StatusKeluarPaksa, CaraAutofinalizeKunci).
//  5. penilaian.HitungBanyak(ctx, tx, ids) di tx yang sama (nilai ikut commit).
//  6. Tanpa log_aktivitas (aksi sistem, tidak ada pelaku). Tidak menyentuh device_token.
//  7. Sesudah commit: bacaInfoBanyak(ctx, l.conn, ids).
//  8. Jumlah statement tidak bergantung jumlah sesi kecuali penulisan nilai per sesi
//     di HitungBanyak (pola NL-02, prepared statement): kandidat 1 + kunci 1 +
//     update 1 + HitungBanyak (4 + n) + Info 1.
