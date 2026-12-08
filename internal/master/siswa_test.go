package master_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func seedSesiUntukSiswa(t *testing.T, conn *sql.DB, adminID, siswaID uint64) {
	t.Helper()
	resM, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-SW', 'Mapel Siswa')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapelID, _ := resM.LastInsertId()
	resU, err := conn.Exec(
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 VALUES ('Ujian Siswa', ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`,
		mapelID, adminID,
	)
	if err != nil {
		t.Fatalf("seed ujian: %v", err)
	}
	ujianID, _ := resU.LastInsertId()
	if _, err := conn.Exec(
		`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'selesai', 123)`,
		ujianID, siswaID,
	); err != nil {
		t.Fatalf("seed sesi_ujian: %v", err)
	}
}

func TestSiswa_BuatPINDibangkitkan(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s1", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}

	s, pin, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS:     " 2026001 ",
		Nama:    "  Budi Santoso  ",
		KelasID: k.ID,
	})
	if err != nil {
		t.Fatalf("BuatSiswa: %v", err)
	}
	if s.ID == 0 || s.NIS != "2026001" || s.Nama != "Budi Santoso" || s.KelasID != k.ID || s.NamaKelas != "7A" || !s.Aktif {
		t.Fatalf("hasil BuatSiswa tidak sesuai: %+v", s)
	}
	if len(pin) != 6 {
		t.Fatalf("panjang PIN tidak 6 digit (got %d)", len(pin))
	}
	for _, c := range pin {
		if c < '0' || c > '9' {
			t.Fatal("PIN mengandung karakter non-digit")
		}
	}

	var pinHash string
	if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id = ?`, s.ID).Scan(&pinHash); err != nil {
		t.Fatalf("baca pin_hash: %v", err)
	}
	if pinHash == pin {
		t.Fatal("kolom pin_hash menyimpan PIN mentah")
	}
	cocok, err := auth.Cocok(pinHash, pin)
	if err != nil || !cocok {
		t.Fatalf("auth.Cocok(pinHash, pin) = %v, %v; harap true, nil", cocok, err)
	}
}

func TestSiswa_BuatPINDiset(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s2", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "7B", 7)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}

	const pinTetap = "123456"
	s, pin, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS:     "2026002",
		Nama:    "Siti Aminah",
		KelasID: k.ID,
		PIN:     pinTetap,
	})
	if err != nil {
		t.Fatalf("BuatSiswa: %v", err)
	}
	if pin != pinTetap {
		t.Fatal("PIN kembalian tidak sesuai masukan")
	}

	var pinHash string
	if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id = ?`, s.ID).Scan(&pinHash); err != nil {
		t.Fatalf("baca pin_hash: %v", err)
	}
	cocok, err := auth.Cocok(pinHash, pinTetap)
	if err != nil || !cocok {
		t.Fatalf("auth.Cocok = %v, %v; harap true, nil", cocok, err)
	}
}

func TestSiswa_InputTidakSah(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s3", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "8A", 8)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}

	kasus := []struct {
		namaTest string
		m        master.MasukanSiswa
	}{
		{"NIS kosong", master.MasukanSiswa{NIS: "", Nama: "Budi", KelasID: k.ID}},
		{"NIS 33 karakter", master.MasukanSiswa{NIS: strings.Repeat("1", 33), Nama: "Budi", KelasID: k.ID}},
		{"NIS ada spasi di tengah", master.MasukanSiswa{NIS: "2026 001", Nama: "Budi", KelasID: k.ID}},
		{"nama kosong", master.MasukanSiswa{NIS: "2026003", Nama: "   ", KelasID: k.ID}},
		{"nama 151 rune", master.MasukanSiswa{NIS: "2026003", Nama: strings.Repeat("a", 151), KelasID: k.ID}},
		{"PIN 5 digit", master.MasukanSiswa{NIS: "2026003", Nama: "Budi", KelasID: k.ID, PIN: "12345"}},
		{"PIN huruf", master.MasukanSiswa{NIS: "2026003", Nama: "Budi", KelasID: k.ID, PIN: "12345a"}},
		{"kelas nol", master.MasukanSiswa{NIS: "2026003", Nama: "Budi", KelasID: 0}},
		{"kelas tidak ada", master.MasukanSiswa{NIS: "2026003", Nama: "Budi", KelasID: 999999}},
	}

	for _, tc := range kasus {
		t.Run(tc.namaTest, func(t *testing.T) {
			if _, _, err := layanan.BuatSiswa(ctx, adminID, tc.m); !errors.Is(err, master.ErrInputSiswa) {
				t.Fatalf("BuatSiswa(%s) = %v, harap ErrInputSiswa", tc.namaTest, err)
			}
		})
	}
}

func TestSiswa_NISDipakai(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s4", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "8B", 8)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	if _, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "NIS-01", Nama: "Siswa Satu", KelasID: k.ID,
	}); err != nil {
		t.Fatalf("BuatSiswa 1: %v", err)
	}
	if _, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "NIS-01", Nama: "Siswa Dua", KelasID: k.ID,
	}); !errors.Is(err, master.ErrNISDipakai) {
		t.Fatalf("BuatSiswa NIS duplikat = %v, harap ErrNISDipakai", err)
	}

	s2, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "NIS-02", Nama: "Siswa Dua", KelasID: k.ID,
	})
	if err != nil {
		t.Fatalf("BuatSiswa 2: %v", err)
	}
	if _, err := layanan.UbahSiswa(ctx, adminID, s2.ID, master.MasukanSiswa{
		NIS: "NIS-01", Nama: "Siswa Dua", KelasID: k.ID,
	}, true); !errors.Is(err, master.ErrNISDipakai) {
		t.Fatalf("UbahSiswa NIS duplikat = %v, harap ErrNISDipakai", err)
	}
}

func TestSiswa_ResetPIN(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s5", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "9A", 9)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	const pinLama = "654321"
	s, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "NIS-RST", Nama: "Siswa Reset", KelasID: k.ID, PIN: pinLama,
	})
	if err != nil {
		t.Fatalf("BuatSiswa: %v", err)
	}

	if _, err := conn.Exec(
		`INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES ('tok-hash-siswa', ?, DATE_ADD(NOW(), INTERVAL 1 HOUR))`,
		s.ID,
	); err != nil {
		t.Fatalf("seed sesi_login: %v", err)
	}

	pinBaru, err := layanan.ResetPIN(ctx, adminID, s.ID)
	if err != nil {
		t.Fatalf("ResetPIN: %v", err)
	}
	if len(pinBaru) != 6 {
		t.Fatalf("panjang PIN baru = %d, harap 6", len(pinBaru))
	}

	var hashBaru string
	if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id = ?`, s.ID).Scan(&hashBaru); err != nil {
		t.Fatalf("baca pin_hash baru: %v", err)
	}
	if cocok, _ := auth.Cocok(hashBaru, pinLama); cocok && pinBaru != pinLama {
		t.Fatal("PIN lama masih cocok setelah ResetPIN")
	}
	if cocok, err := auth.Cocok(hashBaru, pinBaru); err != nil || !cocok {
		t.Fatalf("PIN baru tidak cocok: %v, %v", cocok, err)
	}

	var jmlSesi int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id = ?`, s.ID).Scan(&jmlSesi); err != nil {
		t.Fatalf("hitung sesi_login: %v", err)
	}
	if jmlSesi != 0 {
		t.Fatalf("sesi_login siswa masih tersisa %d setelah ResetPIN", jmlSesi)
	}

	var detail sql.NullString
	if err := conn.QueryRow(
		`SELECT detail FROM log_aktivitas WHERE objek='siswa' AND objek_id=? AND aksi=?`,
		s.ID, string(audit.AksiSiswaResetPIN),
	).Scan(&detail); err != nil {
		t.Fatalf("baca log reset pin: %v", err)
	}
	if detail.Valid && (strings.Contains(detail.String, pinBaru) || strings.Contains(detail.String, hashBaru)) {
		t.Fatal("log_aktivitas reset_pin membocorkan PIN atau hash")
	}
}

func TestSiswa_HapusPunyaSesiDanTanpaSesi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s6", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "9B", 9)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	s1, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "HPS-01", Nama: "Punya Sesi", KelasID: k.ID,
	})
	if err != nil {
		t.Fatalf("BuatSiswa s1: %v", err)
	}
	seedSesiUntukSiswa(t, conn, adminID, s1.ID)

	if err := layanan.HapusSiswa(ctx, adminID, s1.ID); !errors.Is(err, master.ErrSiswaPunyaSesi) {
		t.Fatalf("HapusSiswa punya sesi = %v, harap ErrSiswaPunyaSesi", err)
	}
	if _, err := layanan.AmbilSiswa(ctx, s1.ID); err != nil {
		t.Fatalf("s1 hilang setelah gagal hapus: %v", err)
	}

	s2, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "HPS-02", Nama: "Tanpa Sesi", KelasID: k.ID,
	})
	if err != nil {
		t.Fatalf("BuatSiswa s2: %v", err)
	}
	if err := layanan.HapusSiswa(ctx, adminID, s2.ID); err != nil {
		t.Fatalf("HapusSiswa tanpa sesi: %v", err)
	}
	if _, err := layanan.AmbilSiswa(ctx, s2.ID); !errors.Is(err, master.ErrSiswaTidakAda) {
		t.Fatalf("AmbilSiswa s2 pasca hapus = %v, harap ErrSiswaTidakAda", err)
	}
}

func TestSiswa_Daftar(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s7", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	k7, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatalf("BuatKelas 7A: %v", err)
	}
	k8, err := layanan.BuatKelas(ctx, adminID, "8A", 8)
	if err != nil {
		t.Fatalf("BuatKelas 8A: %v", err)
	}

	// Seed 120 siswa cepat lewat SQL (118 di k7, 2 khusus karakter % dan _ di k8).
	for i := 1; i <= 118; i++ {
		if _, err := conn.Exec(
			`INSERT INTO siswa (nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, 'x', TRUE)`,
			fmt.Sprintf("D-%03d", i), fmt.Sprintf("Murid %03d", i), k7.ID,
		); err != nil {
			t.Fatalf("seed siswa %d: %v", i, err)
		}
	}
	if _, err := conn.Exec(
		`INSERT INTO siswa (nis, nama, kelas_id, pin_hash, aktif) VALUES
		 ('KHUSUS-PCT', 'Nilai 100% Asli', ?, 'x', TRUE),
		 ('KHUSUS_UND', 'Nama_Garis_Bawah', ?, 'x', TRUE)`,
		k8.ID, k8.ID,
	); err != nil {
		t.Fatalf("seed siswa khusus: %v", err)
	}

	// Halaman 2 dari 120 siswa harus berisi 50 dan Total=120.
	hal2, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{Halaman: 2})
	if err != nil {
		t.Fatalf("DaftarSiswa hal 2: %v", err)
	}
	if hal2.Total != 120 || len(hal2.Siswa) != master.UkuranHalaman {
		t.Fatalf("hal2 Total=%d len=%d, harap Total=120 len=%d", hal2.Total, len(hal2.Siswa), master.UkuranHalaman)
	}

	// Filter kelas k8
	fk8, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{KelasID: k8.ID})
	if err != nil {
		t.Fatalf("DaftarSiswa kelas k8: %v", err)
	}
	if fk8.Total != 2 || len(fk8.Siswa) != 2 {
		t.Fatalf("fk8 Total=%d len=%d, harap 2", fk8.Total, len(fk8.Siswa))
	}

	// Cari nama sebagian
	cariNama, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{Cari: "Murid 055"})
	if err != nil {
		t.Fatalf("DaftarSiswa cari nama: %v", err)
	}
	if cariNama.Total != 1 || cariNama.Siswa[0].NIS != "D-055" {
		t.Fatalf("cariNama = %+v, harap D-055", cariNama)
	}

	// Cari NIS
	cariNIS, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{Cari: "D-118"})
	if err != nil {
		t.Fatalf("DaftarSiswa cari NIS: %v", err)
	}
	if cariNIS.Total != 1 || cariNIS.Siswa[0].Nama != "Murid 118" {
		t.Fatalf("cariNIS = %+v, harap Murid 118", cariNIS)
	}

	// Cari '%' dan '_' harus harfiah, bukan wildcard (tidak boleh mengembalikan 120 siswa).
	cariPct, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{Cari: "%"})
	if err != nil {
		t.Fatalf("DaftarSiswa cari %%: %v", err)
	}
	if cariPct.Total != 1 || cariPct.Siswa[0].NIS != "KHUSUS-PCT" {
		t.Fatalf("cariPct = %+v, harap hanya KHUSUS-PCT", cariPct)
	}

	cariUnd, err := layanan.DaftarSiswa(ctx, master.FilterSiswa{Cari: "_"})
	if err != nil {
		t.Fatalf("DaftarSiswa cari _: %v", err)
	}
	if cariUnd.Total != 1 || cariUnd.Siswa[0].NIS != "KHUSUS_UND" {
		t.Fatalf("cariUnd = %+v, harap hanya KHUSUS_UND", cariUnd)
	}
}

func TestSiswa_AuditTanpaPIN(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_s8", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	k, err := layanan.BuatKelas(ctx, adminID, "9C", 9)
	if err != nil {
		t.Fatalf("BuatKelas: %v", err)
	}
	const pinAwal = "778899"
	s, _, err := layanan.BuatSiswa(ctx, adminID, master.MasukanSiswa{
		NIS: "AUD-01", Nama: "Siswa Audit", KelasID: k.ID, PIN: pinAwal,
	})
	if err != nil {
		t.Fatalf("BuatSiswa: %v", err)
	}
	if _, err := layanan.UbahSiswa(ctx, adminID, s.ID, master.MasukanSiswa{
		NIS: "AUD-01", Nama: "Siswa Audit 2", KelasID: k.ID, PIN: "999999",
	}, false); err != nil {
		t.Fatalf("UbahSiswa: %v", err)
	}
	pinReset, err := layanan.ResetPIN(ctx, adminID, s.ID)
	if err != nil {
		t.Fatalf("ResetPIN: %v", err)
	}
	if err := layanan.HapusSiswa(ctx, adminID, s.ID); err != nil {
		t.Fatalf("HapusSiswa: %v", err)
	}

	rows, err := conn.Query(`SELECT aksi, detail FROM log_aktivitas WHERE objek='siswa' AND objek_id=? ORDER BY id ASC`, s.ID)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	defer rows.Close()

	var aksi []string
	for rows.Next() {
		var a string
		var detail sql.NullString
		if err := rows.Scan(&a, &detail); err != nil {
			t.Fatalf("scan audit: %v", err)
		}
		aksi = append(aksi, a)
		if detail.Valid {
			if strings.Contains(detail.String, pinAwal) ||
				strings.Contains(detail.String, pinReset) ||
				strings.Contains(detail.String, "$argon2id$") {
				t.Fatal("log_aktivitas mengandung PIN mentah atau hash argon2id")
			}
		}
	}
	harap := []string{
		string(audit.AksiSiswaBuat),
		string(audit.AksiSiswaUbah),
		string(audit.AksiSiswaResetPIN),
		string(audit.AksiSiswaHapus),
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

func TestNISSah(t *testing.T) {
	kasus := []struct {
		in   string
		want bool
	}{
		{"20260001", true},
		{"  2026.01/A-1  ", true},
		{"12345678901234567890123456789012", true},   // 32 karakter
		{"123456789012345678901234567890123", false}, // 33 karakter
		{"", false},
		{"   ", false},
		{"a b", false},
		{"nis@1", false},
	}
	for _, tc := range kasus {
		if got := master.NISSah(tc.in); got != tc.want {
			t.Errorf("NISSah(%q) = %v, harap %v", tc.in, got, tc.want)
		}
	}
}

func TestPINSah(t *testing.T) {
	kasus := []struct {
		in   string
		want bool
	}{
		{"123456", true},
		{"000000", true},
		{"12345", false},
		{"1234567", false},
		{"12a456", false},
		{" 123456", false},
		{"", false},
	}
	for _, tc := range kasus {
		if got := master.PINSah(tc.in); got != tc.want {
			t.Errorf("PINSah(%q) = %v, harap %v", tc.in, got, tc.want)
		}
	}
}
