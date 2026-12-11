package master_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestPINMapel_DibuatOtomatisDanUnikPerTingkat(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_pin1", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	for _, kode := range []string{"MTK", "IPA", "IND"} {
		if _, err := l.Buat(ctx, adminID, kode, "Mapel "+kode); err != nil {
			t.Fatal(err)
		}
	}
	daftar, err := l.DaftarPINMapel(ctx)
	if err != nil || len(daftar) != 3 {
		t.Fatalf("DaftarPINMapel = %d baris, %v", len(daftar), err)
	}
	for i := range daftar[0].PIN {
		lihat := map[string]bool{}
		for _, b := range daftar {
			p := b.PIN[i].PIN
			if len(p) != 6 || lihat[p] {
				t.Fatalf("tingkat %d: PIN %q kosong/ganda", master.TingkatMin+i, p)
			}
			lihat[p] = true
		}
	}
	lagi, err := l.DaftarPINMapel(ctx)
	if err != nil || lagi[0].PIN != daftar[0].PIN {
		t.Fatalf("PIN berubah saat daftar dipanggil ulang: %v", err)
	}
}

func TestPINMapel_BangkitkanGantiDanCabutSesi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_pin2", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	m, err := l.Buat(ctx, adminID, "MTK", "Matematika")
	if err != nil {
		t.Fatal(err)
	}
	kelas, err := l.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	s := seedSiswaPIN(t, l, adminID, kelas.ID, "PM-001", "123456")
	daftar, _ := l.DaftarPINMapel(ctx)
	lama := daftar[0].PIN[0].PIN
	if _, err := conn.Exec(`INSERT INTO sesi_login(token_hash, siswa_id, mapel_id, kedaluwarsa) VALUES (REPEAT('a',64), ?, ?, NOW() + INTERVAL 1 HOUR)`, s.ID, m.ID); err != nil {
		t.Fatal(err)
	}
	baru, err := l.BangkitkanPINMapel(ctx, adminID, m.ID, 7)
	if err != nil || len(baru) != 6 || baru == lama {
		t.Fatalf("BangkitkanPINMapel = %q, %v (lama %q)", baru, err, lama)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id = ?`, s.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("sesi login lama tidak dicabut: %d %v", n, err)
	}
	if _, err := l.BangkitkanPINMapel(ctx, adminID, m.ID, 6); err == nil {
		t.Fatal("tingkat 6 harus ditolak")
	}
	if _, err := l.BangkitkanPINMapel(ctx, adminID, 999999, 7); !errors.Is(err, master.ErrMapelTidakAda) {
		t.Fatalf("mapel tak ada = %v", err)
	}
}

func TestPINMapel_DitolakSaatSiswaSedangUjianMapelItu(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_pin3", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	m, err := l.Buat(ctx, adminID, "MTK", "Matematika")
	if err != nil {
		t.Fatal(err)
	}
	kelas, err := l.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	s := seedSiswaPIN(t, l, adminID, kelas.ID, "PM-002", "123456")
	res, err := conn.Exec(`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai) VALUES ('U', ?, ?, 60, NOW(), NOW() + INTERVAL 1 HOUR)`, m.ID, adminID)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'sedang_ujian', 1)`, uid, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := l.BangkitkanPINMapel(ctx, adminID, m.ID, 7); !errors.Is(err, master.ErrPINMapelSedangUjian) {
		t.Fatalf("harap ErrPINMapelSedangUjian, dapat %v", err)
	}
	if _, err := l.BangkitkanPINMapel(ctx, adminID, m.ID, 8); err != nil {
		t.Fatalf("tingkat 8 tidak terpengaruh: %v", err)
	}
}

func seedSiswaPIN(t *testing.T, l *master.Layanan, adminID, kelasID uint64, nis, pin string) master.Siswa {
	t.Helper()
	s, _, err := l.BuatSiswa(context.Background(), adminID, master.MasukanSiswa{NIS: nis, Nama: "Siswa " + nis, KelasID: kelasID, PIN: pin})
	if err != nil {
		t.Fatalf("BuatSiswa %s: %v", nis, err)
	}
	return s
}
