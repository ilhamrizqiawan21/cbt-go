package ujian_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
	"cbt-go/internal/ujian"
)

var wib = time.FixedZone("WIB", 7*3600)

func waktuWIB(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, wib)
}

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

func seedKelasDanSiswa(t *testing.T, conn *sql.DB, nis string) uint64 {
	t.Helper()
	resK, err := conn.Exec(`INSERT INTO kelas (nama, tingkat) VALUES (?, 10)`, "K-"+nis)
	if err != nil {
		t.Fatalf("seed kelas: %v", err)
	}
	kelasID, _ := resK.LastInsertId()
	resS, err := conn.Exec(
		`INSERT INTO siswa (nis, nama, kelas_id, aktif) VALUES (?, ?, ?, TRUE)`,
		nis, "Siswa "+nis, kelasID,
	)
	if err != nil {
		t.Fatalf("seed siswa: %v", err)
	}
	siswaID, _ := resS.LastInsertId()
	return uint64(siswaID)
}

func seedSesiUjian(t *testing.T, conn *sql.DB, ujianID, siswaID uint64, status string) {
	t.Helper()
	_, err := conn.Exec(
		`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, ?, 12345)`,
		ujianID, siswaID, status,
	)
	if err != nil {
		t.Fatalf("seed sesi_ujian: %v", err)
	}
}

func seedSoal(t *testing.T, conn *sql.DB, ujianID uint64) {
	t.Helper()
	_, err := conn.Exec(
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, opsi, kunci)
		 VALUES (?, 1, 'pg', '1+1=?', '{"A":"1","B":"2"}', '{"jawaban":"B"}')`,
		ujianID,
	)
	if err != nil {
		t.Fatalf("seed soal: %v", err)
	}
}

func setupLayanan(t *testing.T) (*sql.DB, *ujian.Layanan, *master.Layanan, uint64, uint64, uint64, uint64, uint64) {
	t.Helper()
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminID := seedPengguna(t, conn, "admin_uj", "admin")
	guruAID := seedPengguna(t, conn, "guru_a_uj", "guru")
	guruBID := seedPengguna(t, conn, "guru_b_uj", "guru")

	ml := master.BaruLayanan(conn)
	mA, err := ml.Buat(ctx, adminID, "MTK-UJ", "Matematika")
	if err != nil {
		t.Fatalf("Buat mapel A: %v", err)
	}
	mB, err := ml.Buat(ctx, adminID, "BIN-UJ", "Bahasa Indonesia")
	if err != nil {
		t.Fatalf("Buat mapel B: %v", err)
	}
	if err := ml.AturGuru(ctx, adminID, mA.ID, []uint64{guruAID}); err != nil {
		t.Fatalf("AturGuru A: %v", err)
	}
	if err := ml.AturGuru(ctx, adminID, mB.ID, []uint64{guruBID}); err != nil {
		t.Fatalf("AturGuru B: %v", err)
	}

	ul := ujian.BaruLayanan(conn, akses.Baru(conn))
	return conn, ul, ml, adminID, guruAID, guruBID, mA.ID, mB.ID
}

func TestUjian_BuatDanAmbil(t *testing.T) {
	conn, ul, _, adminID, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	dibuat, err := ul.Buat(ctx, pengelola, ujian.Masukan{
		Judul:            "  Ujian Tengah Semester  ",
		MapelID:          mapelAID,
		DurasiMenit:      90,
		Mulai:            mulai,
		Selesai:          selesai,
		BatasPelanggaran: 0,
		AcakSoal:         true,
		AcakOpsi:         false,
		HurufOpsi:        true,
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if dibuat.ID == 0 || dibuat.Judul != "Ujian Tengah Semester" || dibuat.GuruID != adminID {
		t.Fatalf("hasil Buat tidak sesuai: %+v", dibuat)
	}
	if dibuat.BatasPelanggaran != ujian.BawaanBatasPelanggaran {
		t.Fatalf("BatasPelanggaran = %d, harap %d", dibuat.BatasPelanggaran, ujian.BawaanBatasPelanggaran)
	}
	if dibuat.Token != "" {
		t.Fatalf("Token awal = %q, harap kosong", dibuat.Token)
	}
	if !dibuat.Mulai.Equal(mulai) || !dibuat.Selesai.Equal(selesai) {
		t.Fatalf("waktu Buat berubah: %v..%v, harap %v..%v", dibuat.Mulai, dibuat.Selesai, mulai, selesai)
	}

	diambil, err := ul.Ambil(ctx, pengelola, dibuat.ID)
	if err != nil {
		t.Fatalf("Ambil: %v", err)
	}
	if diambil.ID != dibuat.ID || diambil.Judul != dibuat.Judul || diambil.GuruID != adminID ||
		diambil.DurasiMenit != 90 || diambil.BatasPelanggaran != ujian.BawaanBatasPelanggaran ||
		!diambil.AcakSoal || diambil.AcakOpsi || !diambil.HurufOpsi || diambil.Token != "" {
		t.Fatalf("Ambil = %+v, harap %+v", diambil, dibuat)
	}
	if !diambil.Mulai.Equal(mulai) || !diambil.Selesai.Equal(selesai) {
		t.Fatalf("waktu Ambil = %v..%v, harap %v..%v", diambil.Mulai, diambil.Selesai, mulai, selesai)
	}
}

func TestUjian_InputTidakSah(t *testing.T) {
	conn := testdb.Baru(t)
	ul := ujian.BaruLayanan(conn, akses.Baru(conn))
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}
	ctx := context.Background()

	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	kasus := []struct {
		nama string
		m    ujian.Masukan
	}{
		{"judul kosong", ujian.Masukan{Judul: "", MapelID: 1, DurasiMenit: 60, Mulai: mulai, Selesai: selesai}},
		{"judul spasi", ujian.Masukan{Judul: "   ", MapelID: 1, DurasiMenit: 60, Mulai: mulai, Selesai: selesai}},
		{"judul 201 rune", ujian.Masukan{Judul: strings.Repeat("a", 201), MapelID: 1, DurasiMenit: 60, Mulai: mulai, Selesai: selesai}},
		{"durasi 0", ujian.Masukan{Judul: "U1", MapelID: 1, DurasiMenit: 0, Mulai: mulai, Selesai: selesai}},
		{"durasi 481", ujian.Masukan{Judul: "U1", MapelID: 1, DurasiMenit: 481, Mulai: mulai, Selesai: selesai}},
		{"batas 21", ujian.Masukan{Judul: "U1", MapelID: 1, DurasiMenit: 60, Mulai: mulai, Selesai: selesai, BatasPelanggaran: 21}},
		{"selesai sama dengan mulai", ujian.Masukan{Judul: "U1", MapelID: 1, DurasiMenit: 60, Mulai: mulai, Selesai: mulai}},
		{"selesai sebelum mulai", ujian.Masukan{Judul: "U1", MapelID: 1, DurasiMenit: 60, Mulai: selesai, Selesai: mulai}},
		{"mapel 0", ujian.Masukan{Judul: "U1", MapelID: 0, DurasiMenit: 60, Mulai: mulai, Selesai: selesai}},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			if _, err := ul.Buat(ctx, admin, tc.m); !errors.Is(err, ujian.ErrInputUjian) {
				t.Fatalf("Buat(%s) = %v, harap ErrInputUjian", tc.nama, err)
			}
		})
	}
}

func TestUjian_IDOR(t *testing.T) {
	conn, ul, _, _, guruAID, guruBID, mapelAID, mapelBID := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	uA, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian A", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat uA: %v", err)
	}

	// guru B buat di mapel A -> ErrTidakBerwenang
	if _, err := ul.Buat(ctx, guruB, ujian.Masukan{
		Judul: "Ujian Ilegal", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Buat di mapelA = %v, harap ErrTidakBerwenang", err)
	}

	// guru B Ubah/Hapus/Ambil/AturToken ujian guru A -> ErrTidakBerwenang
	if _, err := ul.Ubah(ctx, guruB, uA.ID, ujian.Masukan{
		Judul: "Ubah", MapelID: mapelBID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Ubah uA = %v, harap ErrTidakBerwenang", err)
	}
	if err := ul.Hapus(ctx, guruB, uA.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Hapus uA = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ul.Ambil(ctx, guruB, uA.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Ambil uA = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ul.AturToken(ctx, guruB, uA.ID, true); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB AturToken uA = %v, harap ErrTidakBerwenang", err)
	}

	// guru A memindahkan ujian miliknya ke mapel B yang tidak diampu -> ErrTidakBerwenang
	if _, err := ul.Ubah(ctx, guruA, uA.ID, ujian.Masukan{
		Judul: "Pindah Mapel", MapelID: mapelBID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruA pindah ke mapelB = %v, harap ErrTidakBerwenang", err)
	}
}

func TestUjian_Daftar(t *testing.T) {
	conn, ul, _, adminID, guruAID, guruBID, mapelAID, mapelBID := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	siswa := auth.Pelaku{ID: 99, Peran: auth.PeranSiswa}

	uA, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian A", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat uA: %v", err)
	}
	uB, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian B", MapelID: mapelBID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 11, 8, 0), Selesai: waktuWIB(2026, 12, 11, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat uB: %v", err)
	}

	semua, err := ul.Daftar(ctx, admin)
	if err != nil {
		t.Fatalf("Daftar admin: %v", err)
	}
	if len(semua) != 2 || semua[0].ID != uB.ID || semua[1].ID != uA.ID {
		t.Fatalf("Daftar admin = %+v, harap [uB, uA]", semua)
	}

	milikA, err := ul.Daftar(ctx, guruA)
	if err != nil {
		t.Fatalf("Daftar guruA: %v", err)
	}
	if len(milikA) != 1 || milikA[0].ID != uA.ID {
		t.Fatalf("Daftar guruA = %+v, harap [uA]", milikA)
	}

	if milikB, err := ul.Daftar(ctx, guruB); err != nil || len(milikB) != 1 || milikB[0].ID != uB.ID {
		t.Fatalf("Daftar guruB = %+v, %v, harap [uB]", milikB, err)
	}

	if _, err := ul.Daftar(ctx, siswa); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("Daftar siswa = %v, harap ErrTidakBerwenang", err)
	}
}

func TestUjian_UbahSaatBerjalan(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	u1, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Berjalan", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: mulai, Selesai: selesai, BatasPelanggaran: 3, AcakSoal: true, AcakOpsi: true,
	})
	if err != nil {
		t.Fatalf("Buat u1: %v", err)
	}
	siswa1 := seedKelasDanSiswa(t, conn, "S-UBAH-1")
	seedSesiUjian(t, conn, u1.ID, siswa1, "sedang_ujian")

	// Ubah durasi saat sedang_ujian -> ErrUjianBerjalan
	if _, err := ul.Ubah(ctx, pengelola, u1.ID, ujian.Masukan{
		Judul: "Ujian Berjalan", MapelID: mapelAID, DurasiMenit: 90,
		Mulai: mulai, Selesai: selesai, BatasPelanggaran: 3, AcakSoal: true, AcakOpsi: true,
	}); !errors.Is(err, ujian.ErrUjianBerjalan) {
		t.Fatalf("Ubah durasi saat sedang_ujian = %v, harap ErrUjianBerjalan", err)
	}
	tetap, _ := ul.Ambil(ctx, pengelola, u1.ID)
	if tetap.DurasiMenit != 60 {
		t.Fatalf("durasi berubah menjadi %d padahal ditolak", tetap.DurasiMenit)
	}

	// Ubah judul saja saat sedang_ujian -> sukses
	diubah, err := ul.Ubah(ctx, pengelola, u1.ID, ujian.Masukan{
		Judul: "Ujian Berjalan Revisi", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: mulai, Selesai: selesai, BatasPelanggaran: 3, AcakSoal: true, AcakOpsi: true,
	})
	if err != nil {
		t.Fatalf("Ubah judul saja saat sedang_ujian: %v", err)
	}
	if diubah.Judul != "Ujian Berjalan Revisi" {
		t.Fatalf("judul = %q", diubah.Judul)
	}

	// Sesi selesai saja -> ubah durasi sukses
	u2, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Selesai", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat u2: %v", err)
	}
	siswa2 := seedKelasDanSiswa(t, conn, "S-UBAH-2")
	seedSesiUjian(t, conn, u2.ID, siswa2, "selesai")

	u2Baru, err := ul.Ubah(ctx, pengelola, u2.ID, ujian.Masukan{
		Judul: "Ujian Selesai", MapelID: mapelAID, DurasiMenit: 75,
		Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Ubah durasi saat sesi selesai saja: %v", err)
	}
	if u2Baru.DurasiMenit != 75 {
		t.Fatalf("durasi u2Baru = %d, harap 75", u2Baru.DurasiMenit)
	}
}

func TestUjian_HapusPunyaSesiDanTanpaSesi(t *testing.T) {
	conn, ul, _, adminID, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	u1, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Punya Sesi", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat u1: %v", err)
	}
	siswa1 := seedKelasDanSiswa(t, conn, "S-HPS-1")
	seedSesiUjian(t, conn, u1.ID, siswa1, "selesai")

	if err := ul.Hapus(ctx, pengelola, u1.ID); !errors.Is(err, ujian.ErrUjianDipakai) {
		t.Fatalf("Hapus punya sesi = %v, harap ErrUjianDipakai", err)
	}
	if _, err := ul.Ambil(ctx, pengelola, u1.ID); err != nil {
		t.Fatalf("u1 hilang setelah gagal hapus: %v", err)
	}

	u2, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Tanpa Sesi", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat u2: %v", err)
	}
	seedSoal(t, conn, u2.ID)

	if err := ul.Hapus(ctx, pengelola, u2.ID); err != nil {
		t.Fatalf("Hapus tanpa sesi: %v", err)
	}
	if _, err := ul.Ambil(ctx, admin, u2.ID); !errors.Is(err, ujian.ErrUjianTidakAda) {
		t.Fatalf("Ambil u2 pasca hapus = %v, harap ErrUjianTidakAda", err)
	}
	var jmlSoal int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM soal WHERE ujian_id = ?`, u2.ID).Scan(&jmlSoal); err != nil {
		t.Fatalf("hitung soal: %v", err)
	}
	if jmlSoal != 0 {
		t.Fatalf("soal u2 tersisa %d, harap 0 (CASCADE)", jmlSoal)
	}
}

func TestUjian_AturToken(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Token", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}

	tok1, err := ul.AturToken(ctx, pengelola, u.ID, true)
	if err != nil {
		t.Fatalf("AturToken 1: %v", err)
	}
	if len(tok1) != ujian.PanjangToken {
		t.Fatalf("panjang tok1 = %d, harap %d", len(tok1), ujian.PanjangToken)
	}
	for _, c := range tok1 {
		if !strings.ContainsRune(ujian.AlfabetToken, c) {
			t.Fatalf("karakter token %q di luar AlfabetToken", c)
		}
	}

	tok2, err := ul.AturToken(ctx, pengelola, u.ID, true)
	if err != nil {
		t.Fatalf("AturToken 2: %v", err)
	}
	if tok2 == tok1 {
		t.Fatalf("tok2 sama dengan tok1 (%q)", tok1)
	}

	kosong, err := ul.AturToken(ctx, pengelola, u.ID, false)
	if err != nil {
		t.Fatalf("AturToken off: %v", err)
	}
	if kosong != "" {
		t.Fatalf("AturToken false = %q, harap kosong", kosong)
	}
	diambil, err := ul.Ambil(ctx, pengelola, u.ID)
	if err != nil {
		t.Fatalf("Ambil: %v", err)
	}
	if diambil.Token != "" {
		t.Fatalf("diambil.Token = %q, harap kosong", diambil.Token)
	}

	// log_aktivitas tidak boleh memuat nilai token.
	rows, err := conn.Query(`SELECT detail FROM log_aktivitas WHERE objek='ujian' AND objek_id=? AND aksi=?`, u.ID, string(audit.AksiUjianAturToken))
	if err != nil {
		t.Fatalf("query log_aktivitas: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var detail string
		if err := rows.Scan(&detail); err != nil {
			t.Fatalf("scan detail: %v", err)
		}
		if strings.Contains(detail, tok1) || strings.Contains(detail, tok2) {
			t.Fatalf("log_aktivitas membocorkan token: %s", detail)
		}
	}
}

func TestUjian_AuditDitulis(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Audit 1", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := ul.Ubah(ctx, pengelola, u.ID, ujian.Masukan{
		Judul: "Audit 2", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	}); err != nil {
		t.Fatalf("Ubah: %v", err)
	}
	if _, err := ul.AturToken(ctx, pengelola, u.ID, true); err != nil {
		t.Fatalf("AturToken: %v", err)
	}
	if err := ul.Hapus(ctx, pengelola, u.ID); err != nil {
		t.Fatalf("Hapus: %v", err)
	}

	rows, err := conn.Query(`SELECT aksi FROM log_aktivitas WHERE objek='ujian' AND objek_id=? ORDER BY id ASC`, u.ID)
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
		string(audit.AksiUjianBuat),
		string(audit.AksiUjianUbah),
		string(audit.AksiUjianAturToken),
		string(audit.AksiUjianHapus),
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

// UJ-07 (G-122): jadwal ujian hanya ditentukan admin. Guru pengampu tetap boleh
// melihat ujian mapelnya, tetapi tidak membuat, mengubah, menghapus, mengatur rombel,
// atau token.
func TestUjian_JadwalHanyaAdmin(t *testing.T) {
	_, ul, _, adminID, guruAID, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	m := ujian.Masukan{Judul: "PAS Matematika", MapelID: mapelAID, DurasiMenit: 90,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0)}

	if _, err := ul.Buat(ctx, guruA, m); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru pengampu Buat = %v, harap ErrTidakBerwenang", err)
	}
	u, err := ul.Buat(ctx, admin, m)
	if err != nil {
		t.Fatalf("admin Buat: %v", err)
	}
	m.DurasiMenit = 60
	if _, err := ul.Ubah(ctx, guruA, u.ID, m); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru Ubah = %v, harap ErrTidakBerwenang", err)
	}
	if err := ul.AturKelas(ctx, guruA, u.ID, nil); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru AturKelas = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ul.AturToken(ctx, guruA, u.ID, true); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru AturToken = %v, harap ErrTidakBerwenang", err)
	}
	if err := ul.Hapus(ctx, guruA, u.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru Hapus = %v, harap ErrTidakBerwenang", err)
	}
	if got, err := ul.Ambil(ctx, guruA, u.ID); err != nil || got.ID != u.ID {
		t.Fatalf("guru Ambil = %+v, %v", got, err)
	}
	if daftar, err := ul.Daftar(ctx, guruA); err != nil || len(daftar) != 1 {
		t.Fatalf("guru Daftar = %d, %v", len(daftar), err)
	}
	if _, err := ul.KelasUjian(ctx, guruA, u.ID); err != nil {
		t.Fatalf("guru KelasUjian: %v", err)
	}
}

// adminUji mengembalikan admin pertama di DB tes (pembuat ujian sejak UJ-07, G-122).
func adminUji(t *testing.T, conn *sql.DB) auth.Pelaku {
	t.Helper()
	var id uint64
	if err := conn.QueryRow(`SELECT id FROM pengguna WHERE peran = 'admin' ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf("cari admin uji: %v", err)
	}
	return auth.Pelaku{ID: id, Peran: auth.PeranAdmin}
}
