package bank

import (
	"context"
	"database/sql"
	"fmt"
)

// G-143: mode BOBOT_SOAL=admin. Bobot soal ujian disalin dari kolom bobot_* mapel ujiannya,
// guru tidak mengisinya. Ujian yang punya sesi sedang_ujian, keluar_paksa, atau selesai
// tidak disentuh agar nilai yang sudah keluar tidak bergeser.

// bobotMapelSQL memilih kolom bobot mapel (alias m) untuk tipe soal (alias s).
const bobotMapelSQL = `CASE s.tipe WHEN 'pg' THEN m.bobot_pg WHEN 'menjodohkan' THEN m.bobot_jodoh
	WHEN 'benar_salah' THEN m.bobot_bs ELSE m.bobot_essay END`

// ujianBelumJalanSQL benar bila ujian u belum punya sesi yang dimulai atau selesai.
const ujianBelumJalanSQL = `NOT EXISTS (SELECT 1 FROM sesi_ujian x WHERE x.ujian_id = u.id
	AND x.status IN ('sedang_ujian', 'keluar_paksa', 'selesai'))`

// PakaiBobotMapel menyalakan mode bobot dari mapel (BOBOT_SOAL=admin). Dipanggil sekali saat start.
func (l *LayananSoal) PakaiBobotMapel() { l.bobotMapel = true }

// BobotDariMapel melaporkan apakah bobot soal ditentukan admin per mapel.
func (l *LayananSoal) BobotDariMapel() bool { return l.bobotMapel }

// selaraskanBobotUjian menjalankan SelaraskanBobotUjian bila mode admin aktif.
func (l *LayananSoal) selaraskanBobotUjian(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
	if !l.bobotMapel {
		return nil
	}
	return SelaraskanBobotUjian(ctx, tx, ujianID)
}

// SelaraskanBobotUjian menyalin bobot mapel ke seluruh soal ujianID bila ujian belum
// berjalan. Dipanggil di transaksi yang sudah mengunci baris ujian; pemanggil yang
// memeriksa mode BOBOT_SOAL.
func SelaraskanBobotUjian(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
	if _, err := tx.ExecContext(ctx, `UPDATE soal s JOIN ujian u ON u.id = s.ujian_id JOIN mapel m ON m.id = u.mapel_id
		SET s.bobot = `+bobotMapelSQL+` WHERE s.ujian_id = ? AND `+ujianBelumJalanSQL, ujianID); err != nil {
		return fmt.Errorf("bank: selaraskan bobot mapel ujian %d: %w", ujianID, err)
	}
	return nil
}

// bobotMapelUntuk membaca bobot mapel ujianID untuk tipe, satuan seratusan.
func bobotMapelUntuk(ctx context.Context, tx *sql.Tx, ujianID uint64, tipe Tipe) (int, error) {
	var bobot int
	err := tx.QueryRowContext(ctx, `SELECT CAST(ROUND((CASE ? WHEN 'pg' THEN m.bobot_pg WHEN 'menjodohkan' THEN m.bobot_jodoh
		WHEN 'benar_salah' THEN m.bobot_bs ELSE m.bobot_essay END) * 100) AS UNSIGNED)
		FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE u.id = ?`, string(tipe), ujianID).Scan(&bobot)
	if err != nil {
		return 0, fmt.Errorf("bank: baca bobot mapel ujian %d: %w", ujianID, err)
	}
	return bobot, nil
}

// SelaraskanBobotMapel menyalin bobot mapelID ke soal semua ujian mapel itu yang belum
// berjalan. Dipanggil master saat admin mengubah bobot mapel, di dalam transaksinya.
// Mengembalikan jumlah soal yang berubah.
func SelaraskanBobotMapel(ctx context.Context, tx *sql.Tx, mapelID uint64) (int64, error) {
	res, err := tx.ExecContext(ctx, `UPDATE soal s JOIN ujian u ON u.id = s.ujian_id JOIN mapel m ON m.id = u.mapel_id
		SET s.bobot = `+bobotMapelSQL+` WHERE u.mapel_id = ? AND `+ujianBelumJalanSQL, mapelID)
	if err != nil {
		return 0, fmt.Errorf("bank: selaraskan bobot mapel %d: %w", mapelID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("bank: jumlah soal diselaraskan: %w", err)
	}
	return n, nil
}
