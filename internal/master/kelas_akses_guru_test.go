package master_test

import (
	"context"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

// Guru tanpa baris guru_mapel_kelas mengampu semua rombel. Menghapus rombel terakhir guru
// tidak boleh membuatnya mengampu semua rombel mapel itu.
func TestHapusKelasBesertaSiswa_TidakMelebarkanAksesGuru(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_i", "admin", true)
	guru := seedPengguna(t, conn, "guru_i", "guru", true)
	lain := seedPengguna(t, conn, "guru_j", "guru", true)
	l := master.BaruLayanan(conn)
	x := func(q string, a ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, a...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return uint64(id)
	}
	ka, err := l.BuatKelas(ctx, admin, "VII-A", 7)
	if err != nil {
		t.Fatal(err)
	}
	kb, err := l.BuatKelas(ctx, admin, "VII-B", 7)
	if err != nil {
		t.Fatal(err)
	}
	m, err := l.Buat(ctx, admin, "INS", "Mapel")
	if err != nil {
		t.Fatal(err)
	}
	x(`INSERT INTO guru_mapel (pengguna_id,mapel_id) VALUES (?,?),(?,?)`, guru, m.ID, lain, m.ID)
	x(`INSERT INTO guru_mapel_kelas (pengguna_id,mapel_id,kelas_id) VALUES (?,?,?),(?,?,?)`, guru, m.ID, ka.ID, lain, m.ID, kb.ID)
	u := x(`INSERT INTO ujian (judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('U B',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)`, m.ID, lain)
	x(`INSERT INTO ujian_kelas (ujian_id,kelas_id) VALUES (?,?)`, u, kb.ID)
	p := auth.Pelaku{ID: guru, Peran: auth.PeranGuru}
	sebelum := akses.Baru(conn).BolehKelolaUjian(ctx, p, u)
	if err := l.HapusKelasBesertaSiswa(ctx, admin, ka.ID, "VII-A"); err != nil {
		t.Fatal(err)
	}
	sesudah := akses.Baru(conn).BolehKelolaUjian(ctx, p, u)
	if sebelum == nil {
		t.Fatal("skenario salah: akses sudah ada sebelum hapus")
	}
	if sesudah == nil {
		t.Fatal("hapus kelas melebarkan akses guru ke semua rombel")
	}
	var guruMapel, lainMapel, lainRombel int
	if err := conn.QueryRow(`SELECT
		(SELECT COUNT(*) FROM guru_mapel WHERE pengguna_id = ?),
		(SELECT COUNT(*) FROM guru_mapel WHERE pengguna_id = ?),
		(SELECT COUNT(*) FROM guru_mapel_kelas WHERE pengguna_id = ?)`, guru, lain, lain).Scan(&guruMapel, &lainMapel, &lainRombel); err != nil {
		t.Fatal(err)
	}
	if guruMapel != 0 || lainMapel != 1 || lainRombel != 1 {
		t.Fatalf("guru_mapel guru=%d lain=%d, rombel lain=%d; mau 0, 1, 1", guruMapel, lainMapel, lainRombel)
	}
	if err := akses.Baru(conn).BolehKelolaUjian(ctx, auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, u); err != nil {
		t.Fatalf("guru VII-B kehilangan akses: %v", err)
	}
}

// Guru yang masih punya rombel lain tetap dibatasi ke rombel itu, tidak dilepas dari mapel.
func TestHapusKelasBesertaSiswa_GuruDenganRombelLainTetapDibatasi(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_k", "admin", true)
	guru := seedPengguna(t, conn, "guru_k", "guru", true)
	l := master.BaruLayanan(conn)
	ka, err := l.BuatKelas(ctx, admin, "VIII-A", 8)
	if err != nil {
		t.Fatal(err)
	}
	kb, err := l.BuatKelas(ctx, admin, "VIII-B", 8)
	if err != nil {
		t.Fatal(err)
	}
	m, err := l.Buat(ctx, admin, "INK", "Mapel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO guru_mapel (pengguna_id,mapel_id) VALUES (?,?)`, guru, m.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO guru_mapel_kelas (pengguna_id,mapel_id,kelas_id) VALUES (?,?,?),(?,?,?)`, guru, m.ID, ka.ID, guru, m.ID, kb.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.HapusKelasBesertaSiswa(ctx, admin, ka.ID, "VIII-A"); err != nil {
		t.Fatal(err)
	}
	var gm, rombel int
	if err := conn.QueryRow(`SELECT (SELECT COUNT(*) FROM guru_mapel WHERE pengguna_id = ?),
		(SELECT COUNT(*) FROM guru_mapel_kelas WHERE pengguna_id = ? AND kelas_id = ?)`, guru, guru, kb.ID).Scan(&gm, &rombel); err != nil {
		t.Fatal(err)
	}
	if gm != 1 || rombel != 1 {
		t.Fatalf("guru_mapel=%d rombel VIII-B=%d; mau 1, 1", gm, rombel)
	}
}
