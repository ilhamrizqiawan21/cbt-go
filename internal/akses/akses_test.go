package akses_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

var _ sesi.PemeriksaAkses = (*akses.Pemeriksa)(nil)

func seedPengguna(t *testing.T, conn *sql.DB, username, peran string) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, 'x', ?, ?, TRUE)`,
		username, username, peran,
	)
	if err != nil {
		t.Fatalf("seed pengguna %s: %v", username, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("last insert id pengguna %s: %v", username, err)
	}
	return uint64(id)
}

func seedUjian(t *testing.T, conn *sql.DB, judul string, mapelID, guruID uint64) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 VALUES (?, ?, ?, 60, '2026-12-08 08:00:00', '2026-12-08 10:00:00')`,
		judul, mapelID, guruID,
	)
	if err != nil {
		t.Fatalf("seed ujian %s: %v", judul, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("last insert id ujian %s: %v", judul, err)
	}
	return uint64(id)
}

func TestBolehKelolaMapel(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminID := seedPengguna(t, conn, "admin_ak1", "admin")
	guru1ID := seedPengguna(t, conn, "guru_ak1", "guru")
	guru2ID := seedPengguna(t, conn, "guru_ak2", "guru")

	layanan := master.BaruLayanan(conn)
	mapel1, err := layanan.Buat(ctx, adminID, "MTK-AK1", "Matematika")
	if err != nil {
		t.Fatalf("Buat mapel1: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, mapel1.ID, []uint64{guru1ID}); err != nil {
		t.Fatalf("AturGuru mapel1: %v", err)
	}

	pemeriksa := akses.Baru(conn)
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guru1 := auth.Pelaku{ID: guru1ID, Peran: auth.PeranGuru}
	guru2 := auth.Pelaku{ID: guru2ID, Peran: auth.PeranGuru}
	siswa := auth.Pelaku{ID: 99, Peran: auth.PeranSiswa}
	asing := auth.Pelaku{ID: 100, Peran: auth.Peran("tamu")}

	if err := pemeriksa.BolehKelolaMapel(ctx, admin, mapel1.ID); err != nil {
		t.Fatalf("admin mapel1 = %v, harap nil", err)
	}
	if err := pemeriksa.BolehKelolaMapel(ctx, admin, 999999); err != nil {
		t.Fatalf("admin mapel tidak ada = %v, harap nil", err)
	}
	if err := pemeriksa.BolehKelolaMapel(ctx, guru1, mapel1.ID); err != nil {
		t.Fatalf("guru pengampu = %v, harap nil", err)
	}

	for _, tc := range []struct {
		nama    string
		pelaku  auth.Pelaku
		mapelID uint64
	}{
		{"guru lain", guru2, mapel1.ID},
		{"siswa", siswa, mapel1.ID},
		{"peran asing", asing, mapel1.ID},
		{"mapel tidak ada untuk guru", guru1, 999999},
	} {
		err := pemeriksa.BolehKelolaMapel(ctx, tc.pelaku, tc.mapelID)
		if !errors.Is(err, akses.ErrTidakBerwenang) {
			t.Fatalf("%s: err = %v, harap ErrTidakBerwenang", tc.nama, err)
		}
		if !errors.Is(err, galat.ErrTerlarang) {
			t.Fatalf("%s: err = %v, harap membungkus galat.ErrTerlarang", tc.nama, err)
		}
	}
}

func TestBolehKelolaUjian_IDOR(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminID := seedPengguna(t, conn, "admin_ak2", "admin")
	guruAID := seedPengguna(t, conn, "guru_a_idor", "guru")
	guruBID := seedPengguna(t, conn, "guru_b_idor", "guru")

	layanan := master.BaruLayanan(conn)
	mapelA, err := layanan.Buat(ctx, adminID, "IPA-IDOR", "IPA")
	if err != nil {
		t.Fatalf("Buat mapelA: %v", err)
	}
	mapelB, err := layanan.Buat(ctx, adminID, "IPS-IDOR", "IPS")
	if err != nil {
		t.Fatalf("Buat mapelB: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, mapelA.ID, []uint64{guruAID}); err != nil {
		t.Fatalf("AturGuru mapelA: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, mapelB.ID, []uint64{guruBID}); err != nil {
		t.Fatalf("AturGuru mapelB: %v", err)
	}

	ujianA := seedUjian(t, conn, "Ujian IPA", mapelA.ID, guruAID)
	ujianB := seedUjian(t, conn, "Ujian IPS", mapelB.ID, guruBID)

	pemeriksa := akses.Baru(conn)
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	siswa := auth.Pelaku{ID: 77, Peran: auth.PeranSiswa}

	if err := pemeriksa.BolehKelolaUjian(ctx, admin, ujianB); err != nil {
		t.Fatalf("admin ujianB = %v, harap nil", err)
	}
	if err := pemeriksa.BolehKelolaUjian(ctx, guruA, ujianA); err != nil {
		t.Fatalf("guruA ujianA = %v, harap nil", err)
	}
	if err := pemeriksa.BolehKelolaUjian(ctx, guruA, ujianB); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruA ujianB = %v, harap ErrTidakBerwenang", err)
	}
	if err := pemeriksa.BolehKelolaUjian(ctx, siswa, ujianA); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("siswa ujianA = %v, harap ErrTidakBerwenang", err)
	}

	// Lepas guruA dari mapelA: ujian lama mapelA (meski ujian.guru_id masih guruA) harus ditolak.
	if err := layanan.AturGuru(ctx, adminID, mapelA.ID, nil); err != nil {
		t.Fatalf("AturGuru lepas guruA: %v", err)
	}
	if err := pemeriksa.BolehKelolaUjian(ctx, guruA, ujianA); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruA setelah dilepas dari mapelA = %v, harap ErrTidakBerwenang", err)
	}
}
