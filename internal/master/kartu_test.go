package master_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func seedSiswaPIN(t *testing.T, l *master.Layanan, adminID, kelasID uint64, nis, pin string) master.Siswa {
	t.Helper()
	s, _, err := l.BuatSiswa(context.Background(), adminID, master.MasukanSiswa{NIS: nis, Nama: "Siswa " + nis, KelasID: kelasID, PIN: pin})
	if err != nil {
		t.Fatalf("BuatSiswa %s: %v", nis, err)
	}
	return s
}

func seedSesiStatus(t *testing.T, conn *sql.DB, adminID, siswaID uint64, status string) {
	t.Helper()
	kode := fmt.Sprintf("MP%d", siswaID)
	resM, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES (?, 'Mapel')`, kode)
	if err != nil {
		t.Fatal(err)
	}
	mapelID, _ := resM.LastInsertId()
	resU, err := conn.Exec(`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		VALUES ('U', ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`, mapelID, adminID)
	if err != nil {
		t.Fatal(err)
	}
	ujianID, _ := resU.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, ?, 1)`, ujianID, siswaID, status); err != nil {
		t.Fatal(err)
	}
}

func hashSiswa(t *testing.T, conn *sql.DB, id uint64) string {
	t.Helper()
	var h string
	if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id = ?`, id).Scan(&h); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestKartu_BangkitkanPINKelas(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k1", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	k, _ := l.BuatKelas(ctx, adminID, "7A", 7)
	lain, _ := l.BuatKelas(ctx, adminID, "7B", 7)
	s1 := seedSiswaPIN(t, l, adminID, k.ID, "K-001", "111111")
	s2 := seedSiswaPIN(t, l, adminID, k.ID, "K-002", "222222")
	nonaktif := seedSiswaPIN(t, l, adminID, k.ID, "K-003", "333333")
	if _, err := l.UbahSiswa(ctx, adminID, nonaktif.ID, master.MasukanSiswa{NIS: "K-003", Nama: "Siswa K-003", KelasID: k.ID}, false); err != nil {
		t.Fatal(err)
	}
	orang := seedSiswaPIN(t, l, adminID, lain.ID, "L-001", "444444")
	hNon, hOrang := hashSiswa(t, conn, nonaktif.ID), hashSiswa(t, conn, orang.ID)
	for _, id := range []uint64{s1.ID, s2.ID, nonaktif.ID} {
		if _, err := conn.Exec(`INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES (?, ?, DATE_ADD(NOW(), INTERVAL 1 HOUR))`, fmt.Sprintf("tok-%d", id), id); err != nil {
			t.Fatal(err)
		}
	}

	hasil, err := l.BangkitkanPINKelas(ctx, adminID, k.ID)
	if err != nil {
		t.Fatalf("BangkitkanPINKelas: %v", err)
	}
	if len(hasil) != 2 || hasil[0].NIS != "K-001" || hasil[1].NIS != "K-002" {
		t.Fatalf("hasil: %+v", hasil)
	}
	for _, h := range hasil {
		if len(h.PIN) != 6 || h.NamaKelas != "7A" {
			t.Fatalf("baris: %+v", h)
		}
		ok, err := auth.Cocok(hashSiswa(t, conn, h.ID), h.PIN)
		if err != nil || !ok {
			t.Fatalf("PIN baru %s tidak cocok dengan hash: %v", h.NIS, err)
		}
	}
	if ok, _ := auth.Cocok(hashSiswa(t, conn, s1.ID), "111111"); ok {
		t.Fatal("PIN lama masih berlaku")
	}
	if hashSiswa(t, conn, nonaktif.ID) != hNon || hashSiswa(t, conn, orang.ID) != hOrang {
		t.Fatal("siswa nonaktif atau kelas lain ikut berubah")
	}
	var sisa int
	conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id IN (?, ?)`, s1.ID, s2.ID).Scan(&sisa)
	if sisa != 0 {
		t.Fatalf("sesi_login siswa aktif tersisa %d", sisa)
	}

	var n int
	var detail, objek string
	if err := conn.QueryRow(`SELECT COUNT(*), COALESCE(MAX(detail),''), COALESCE(MAX(objek),'') FROM log_aktivitas WHERE aksi = 'siswa.kartu_ulang'`).Scan(&n, &detail, &objek); err != nil {
		t.Fatal(err)
	}
	if n != 1 || objek != "kelas" || !strings.Contains(detail, "jumlah") {
		t.Fatalf("audit: n=%d objek=%q detail=%s", n, objek, detail)
	}
	for _, h := range hasil {
		if strings.Contains(detail, h.PIN) || strings.Contains(detail, h.NIS) {
			t.Fatalf("audit memuat PIN/NIS: %s", detail)
		}
	}
}

func TestKartu_TolakSaatUjianBerjalan(t *testing.T) {
	for _, status := range []string{"sedang_ujian", "keluar_paksa"} {
		conn := testdb.Baru(t)
		adminID := seedPengguna(t, conn, "admin_k2", "admin", true)
		l := master.BaruLayanan(conn)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		k, _ := l.BuatKelas(ctx, adminID, "8A", 8)
		a := seedSiswaPIN(t, l, adminID, k.ID, "T-001", "111111")
		b := seedSiswaPIN(t, l, adminID, k.ID, "T-002", "222222")
		seedSesiStatus(t, conn, adminID, b.ID, status)
		ha, hb := hashSiswa(t, conn, a.ID), hashSiswa(t, conn, b.ID)

		_, err := l.BangkitkanPINKelas(ctx, adminID, k.ID)
		if !errors.Is(err, master.ErrPINKelasSedangUjian) || !errors.Is(err, galat.ErrKonflik) {
			t.Fatalf("%s: err = %v", status, err)
		}
		if hashSiswa(t, conn, a.ID) != ha || hashSiswa(t, conn, b.ID) != hb {
			t.Fatalf("%s: DB berubah padahal ditolak", status)
		}
		cancel()
	}

	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k3", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	k, _ := l.BuatKelas(ctx, adminID, "8B", 8)
	a := seedSiswaPIN(t, l, adminID, k.ID, "T-010", "111111")
	seedSesiStatus(t, conn, adminID, a.ID, "selesai")
	if _, err := l.BangkitkanPINKelas(ctx, adminID, k.ID); err != nil {
		t.Fatalf("sesi selesai tidak boleh menghalangi: %v", err)
	}
}

func TestKartu_KelasTidakAdaDanKosong(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k4", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	if _, err := l.BangkitkanPINKelas(ctx, adminID, 9999); !errors.Is(err, master.ErrKelasTidakAda) {
		t.Fatalf("kelas tak ada: %v", err)
	}
	k, _ := l.BuatKelas(ctx, adminID, "9A", 9)
	if _, err := l.BangkitkanPINKelas(ctx, adminID, k.ID); !errors.Is(err, master.ErrKelasTanpaSiswa) || !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("kelas kosong: %v", err)
	}
}

func TestKartu_TanpaNPlusSatu(t *testing.T) {
	ukur := func(jumlah int) int64 {
		conn, h := testdb.BaruHitung(t)
		adminID := seedPengguna(t, conn, "admin_k5", "admin", true)
		l := master.BaruLayanan(conn)
		ctx := context.Background()
		k, _ := l.BuatKelas(ctx, adminID, "7N", 7)
		for i := 0; i < jumlah; i++ {
			seedSiswaPIN(t, l, adminID, k.ID, fmt.Sprintf("N-%03d", i), "123456")
		}
		return h.Ukur(func() {
			if _, err := l.BangkitkanPINKelas(ctx, adminID, k.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
	a, b := ukur(3), ukur(30)
	if a != b {
		t.Fatalf("jumlah query bergantung pada jumlah siswa: %d vs %d", a, b)
	}
}
