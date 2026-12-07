package master_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func seedSiswaKelas(t *testing.T, conn *sql.DB, nis string, kelasID uint64) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO siswa (nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, 'x', TRUE)`,
		nis, "Siswa "+nis, kelasID,
	)
	if err != nil {
		t.Fatalf("seed siswa %s: %v", nis, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id siswa %s: %v", nis, err)
	}
	return uint64(id)
}

func seedUjianKelas(t *testing.T, conn *sql.DB, adminID, kelasID uint64) {
	t.Helper()
	resM, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-KLS', 'Mapel Kelas')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapelID, _ := resM.LastInsertId()
	resU, err := conn.Exec(
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 VALUES ('Ujian Kelas', ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`,
		mapelID, adminID,
	)
	if err != nil {
		t.Fatalf("seed ujian: %v", err)
	}
	ujianID, _ := resU.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO ujian_kelas (ujian_id, kelas_id) VALUES (?, ?)`, ujianID, kelasID); err != nil {
		t.Fatalf("seed ujian_kelas: %v", err)
	}
}

func TestKelas_BuatDanDaftar(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k1", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k8b, err := layanan.BuatKelas(ctx, adminID, " 8B ", 8)
	if err != nil {
		t.Fatalf("BuatKelas 8B: %v", err)
	}
	if k8b.ID == 0 || k8b.Nama != "8B" || k8b.Tingkat != 8 {
		t.Fatalf("hasil BuatKelas tidak sesuai: %+v", k8b)
	}

	k7a, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatalf("BuatKelas 7A: %v", err)
	}
	k7b, err := layanan.BuatKelas(ctx, adminID, "7B", 7)
	if err != nil {
		t.Fatalf("BuatKelas 7B: %v", err)
	}

	seedSiswaKelas(t, conn, "K1-001", k7a.ID)
	seedSiswaKelas(t, conn, "K1-002", k7a.ID)

	diambil, err := layanan.AmbilKelas(ctx, k7a.ID)
	if err != nil {
		t.Fatalf("AmbilKelas: %v", err)
	}
	if diambil.ID != k7a.ID || diambil.Nama != "7A" || diambil.Tingkat != 7 {
		t.Fatalf("AmbilKelas = %+v, harap %+v", diambil, k7a)
	}

	daftar, err := layanan.DaftarKelas(ctx)
	if err != nil {
		t.Fatalf("DaftarKelas: %v", err)
	}
	if len(daftar) != 3 {
		t.Fatalf("len(DaftarKelas) = %d, harap 3", len(daftar))
	}
	if daftar[0].ID != k7a.ID || daftar[0].JumlahSiswa != 2 ||
		daftar[1].ID != k7b.ID || daftar[1].JumlahSiswa != 0 ||
		daftar[2].ID != k8b.ID || daftar[2].JumlahSiswa != 0 {
		t.Fatalf("urutan/jumlah DaftarKelas = %+v, harap [7A(2), 7B(0), 8B(0)]", daftar)
	}
}

func TestKelas_NamaDipakai(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k2", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
		t.Fatalf("BuatKelas pertama: %v", err)
	}
	if _, err := layanan.BuatKelas(ctx, adminID, "7a", 7); !errors.Is(err, master.ErrNamaKelasDipakai) {
		t.Fatalf("BuatKelas duplikat beda huruf = %v, harap ErrNamaKelasDipakai", err)
	}

	k2, err := layanan.BuatKelas(ctx, adminID, "7B", 7)
	if err != nil {
		t.Fatalf("BuatKelas kedua: %v", err)
	}
	if _, err := layanan.UbahKelas(ctx, adminID, k2.ID, "7a", 7); !errors.Is(err, master.ErrNamaKelasDipakai) {
		t.Fatalf("UbahKelas ke nama terpakai = %v, harap ErrNamaKelasDipakai", err)
	}
}

func TestKelas_InputTidakSah(t *testing.T) {
	layanan := master.BaruLayanan(nil)
	ctx := context.Background()

	kasus := []struct {
		namaTest, nama string
		tingkat        int
	}{
		{"nama kosong", "", 7},
		{"nama spasi", "   ", 8},
		{"nama 51 rune", strings.Repeat("A", 51), 9},
		{"tingkat 6", "6A", 6},
		{"tingkat 10", "10A", 10},
	}

	for _, tc := range kasus {
		t.Run(tc.namaTest, func(t *testing.T) {
			if _, err := layanan.BuatKelas(ctx, 1, tc.nama, tc.tingkat); !errors.Is(err, master.ErrInputKelas) {
				t.Fatalf("BuatKelas(%s) = %v, harap ErrInputKelas", tc.namaTest, err)
			}
			if _, err := layanan.UbahKelas(ctx, 1, 1, tc.nama, tc.tingkat); !errors.Is(err, master.ErrInputKelas) {
				t.Fatalf("UbahKelas(%s) = %v, harap ErrInputKelas", tc.namaTest, err)
			}
		})
	}
}

func TestKelas_UbahTidakAda(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k3", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := layanan.UbahKelas(ctx, adminID, 99999, "9A", 9); !errors.Is(err, master.ErrKelasTidakAda) {
		t.Fatalf("UbahKelas tidak ada = %v, harap ErrKelasTidakAda", err)
	}
	if _, err := layanan.AmbilKelas(ctx, 99999); !errors.Is(err, master.ErrKelasTidakAda) {
		t.Fatalf("AmbilKelas tidak ada = %v, harap ErrKelasTidakAda", err)
	}
}

func TestKelas_HapusBerisiSiswa(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k4", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "8A", 8)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	seedSiswaKelas(t, conn, "K4-001", k.ID)

	if err := layanan.HapusKelas(ctx, adminID, k.ID); !errors.Is(err, master.ErrKelasDipakai) {
		t.Fatalf("HapusKelas berisi siswa = %v, harap ErrKelasDipakai", err)
	}
	if _, err := layanan.AmbilKelas(ctx, k.ID); err != nil {
		t.Fatalf("kelas hilang setelah gagal hapus: %v", err)
	}
}

func TestKelas_HapusDitugaskanUjian(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k5", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "9A", 9)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	seedUjianKelas(t, conn, adminID, k.ID)

	if err := layanan.HapusKelas(ctx, adminID, k.ID); !errors.Is(err, master.ErrKelasDipakai) {
		t.Fatalf("HapusKelas ditugaskan ujian = %v, harap ErrKelasDipakai", err)
	}
	if _, err := layanan.AmbilKelas(ctx, k.ID); err != nil {
		t.Fatalf("kelas hilang setelah gagal hapus: %v", err)
	}
}

func TestKelas_HapusKosong(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k6", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "9B", 9)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	if err := layanan.HapusKelas(ctx, adminID, k.ID); err != nil {
		t.Fatalf("HapusKelas kosong: %v", err)
	}
	if _, err := layanan.AmbilKelas(ctx, k.ID); !errors.Is(err, master.ErrKelasTidakAda) {
		t.Fatalf("AmbilKelas pasca hapus = %v, harap ErrKelasTidakAda", err)
	}
}

func TestKelas_AuditDitulis(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_k7", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "7C", 7)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	if _, err := layanan.UbahKelas(ctx, adminID, k.ID, "8C", 8); err != nil {
		t.Fatalf("UbahKelas: %v", err)
	}
	if err := layanan.HapusKelas(ctx, adminID, k.ID); err != nil {
		t.Fatalf("HapusKelas: %v", err)
	}

	rows, err := conn.Query(`SELECT aksi FROM log_aktivitas WHERE objek='kelas' AND objek_id=? ORDER BY id ASC`, k.ID)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	defer rows.Close()

	var aksi []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			t.Fatalf("scan aksi: %v", err)
		}
		aksi = append(aksi, a)
	}
	harap := []string{
		string(audit.AksiKelasBuat),
		string(audit.AksiKelasUbah),
		string(audit.AksiKelasHapus),
	}
	if len(aksi) != len(harap) {
		t.Fatalf("jumlah audit = %d (%v), harap %d (%v)", len(aksi), aksi, len(harap), harap)
	}
	for i := range harap {
		if aksi[i] != harap[i] {
			t.Fatalf("audit[%d] = %q, harap %q", i, aksi[i], harap[i])
		}
	}
}
