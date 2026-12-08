package testdb

// File ini KONTRAK PL-13 dari perancang (Claude, G-050). Implementasi di hitung.go
// oleh eksekutor, test-first. Jangan ubah file ini.

import "sync/atomic"

// Hitung menghitung statement SQL yang benar-benar dikirim ke server untuk
// dieksekusi lewat satu pool *sql.DB tes. Dipakai tes anti N+1: patok jumlah
// statement, bukan waktu (G-050).
//
// Yang DIHITUNG (masing-masing +1):
//   - conn.QueryContext / conn.ExecContext driver yang TIDAK mengembalikan
//     driver.ErrSkip (query tanpa argumen, dikirim langsung);
//   - stmt.QueryContext / stmt.ExecContext (eksekusi prepared statement,
//     termasuk jalur fallback database/sql sesudah ErrSkip, dan setiap
//     eksekusi ulang satu *sql.Stmt).
//
// Yang TIDAK dihitung: Prepare, BeginTx, Commit, Rollback, Ping, ResetSession,
// IsValid, Close. Panggilan yang gagal tetap dihitung bila sudah sampai ke driver
// (selain ErrSkip).
//
// Jadi satu Query/QueryRow/Exec dari kode Go = tepat 1, baik dengan maupun tanpa
// argumen, di dalam maupun di luar transaksi.
type Hitung struct {
	n atomic.Int64
}

// Kontrak fungsi (diimplementasikan eksekutor di hitung.go):
//
//	// BaruHitung sama dengan Baru (DB sementara, zona waktu, migrasi, cleanup, Skip/Fatal
//	// tanpa DSN), tetapi pool dibuka lewat konektor pembungkus driver MySQL yang
//	// menambah Hitung. Pengaturan pool sama dengan db.Open (lewat db.OpenConnector).
//	// Statement migrasi ikut terhitung; pakai Ukur untuk mengukur selisih.
//	func BaruHitung(t testing.TB) (*sql.DB, *Hitung)
//
//	// Jumlah mengembalikan total statement terhitung sejak pool dibuka.
//	func (h *Hitung) Jumlah() int64
//
//	// Ukur menjalankan fn lalu mengembalikan jumlah statement selama fn.
//	// Menghitung SEMUA goroutine yang memakai pool ini selama fn berjalan,
//	// jadi jangan dipakai bersamaan dengan kerja lain pada pool yang sama.
//	func (h *Hitung) Ukur(fn func()) int64
//
// Pembungkus (tidak diekspor) WAJIB meneruskan semua antarmuka opsional yang
// dimiliki driver MySQL v1.9.3 agar perilaku database/sql tidak berubah:
//	conn: driver.QueryerContext, driver.ExecerContext, driver.ConnPrepareContext,
//	      driver.ConnBeginTx, driver.Pinger, driver.NamedValueChecker,
//	      driver.SessionResetter, driver.Validator
//	stmt: driver.StmtQueryContext, driver.StmtExecContext, driver.NamedValueChecker
// Galat driver diteruskan APA ADANYA (tanpa dibungkus): driver.ErrSkip,
// driver.ErrBadConn, dan *mysql.MySQLError harus tetap dikenali pemanggil.
//
// Tambahan di paket db (internal/db/db.go):
//
//	// OpenConnector sama dengan Open (pool 50/25/30 menit, ping 5 detik) tetapi
//	// memakai sql.OpenDB(c). Open tetap berperilaku sama untuk produksi.
//	func OpenConnector(ctx context.Context, c driver.Connector) (*sql.DB, error)
