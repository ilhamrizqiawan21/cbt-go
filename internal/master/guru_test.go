package master_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func seedUjianUntukGuru(t *testing.T, conn *sql.DB, guruID uint64) {
	t.Helper()
	resM, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-GR', 'Mapel Guru')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapelID, _ := resM.LastInsertId()
	if _, err := conn.Exec(
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 VALUES ('Ujian Guru', ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`,
		mapelID, guruID,
	); err != nil {
		t.Fatalf("seed ujian: %v", err)
	}
}

func seedSesiLogin(t *testing.T, conn *sql.DB, token string, penggunaID uint64) {
	t.Helper()
	hash := token + strings.Repeat("0", 64)
	hash = hash[:64]
	if _, err := conn.Exec(
		`INSERT INTO sesi_login (token_hash, pengguna_id, kedaluwarsa) VALUES (?, ?, DATE_ADD(NOW(), INTERVAL 1 HOUR))`,
		hash, penggunaID,
	); err != nil {
		t.Fatalf("seed sesi_login: %v", err)
	}
}

func hitungSesiLogin(t *testing.T, conn *sql.DB, penggunaID uint64) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE pengguna_id = ?`, penggunaID).Scan(&n); err != nil {
		t.Fatalf("hitung sesi_login: %v", err)
	}
	return n
}

func TestGuru_BuatSandiDibangkitkan(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g1", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	g, sandi, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{
		Username: "guru.satu",
		Nama:     "Guru Satu",
	})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	if len(sandi) != master.PanjangSandiBangkit {
		t.Fatalf("len(sandi) = %d, harap %d", len(sandi), master.PanjangSandiBangkit)
	}
	for _, r := range sandi {
		if !strings.ContainsRune(master.AbjadSandi, r) {
			t.Fatalf("sandi %q mengandung karakter di luar AbjadSandi %q", sandi, master.AbjadSandi)
		}
	}
	if !g.Aktif || g.Username != "guru.satu" || g.Nama != "Guru Satu" {
		t.Fatalf("guru = %+v", g)
	}

	var hash, peran string
	var aktif bool
	if err := conn.QueryRow(`SELECT password_hash, peran, aktif FROM pengguna WHERE id = ?`, g.ID).Scan(&hash, &peran, &aktif); err != nil {
		t.Fatalf("baca pengguna: %v", err)
	}
	if hash == sandi || !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash tidak valid: %q", hash)
	}
	if ok, err := auth.Cocok(hash, sandi); err != nil || !ok {
		t.Fatalf("auth.Cocok gagal untuk sandi yang dibangkitkan: %v", err)
	}
	if peran != "guru" || !aktif {
		t.Fatalf("peran=%q aktif=%v, harap guru/true", peran, aktif)
	}
}

func TestGuru_BuatSandiDiisi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g2", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	sandiInput := "SandiManual#2026"
	g, sandi, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{
		Username: "guru.dua",
		Nama:     "Guru Dua",
		Sandi:    sandiInput,
	})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	if sandi != sandiInput {
		t.Fatalf("sandi = %q, harap %q", sandi, sandiInput)
	}
	var hash string
	if err := conn.QueryRow(`SELECT password_hash FROM pengguna WHERE id = ?`, g.ID).Scan(&hash); err != nil {
		t.Fatalf("baca hash: %v", err)
	}
	if ok, err := auth.Cocok(hash, sandiInput); err != nil || !ok {
		t.Fatalf("auth.Cocok gagal untuk sandi manual: %v", err)
	}
}

func TestGuru_InputTidakSah(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g3", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	var jumlahSebelum int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM pengguna`).Scan(&jumlahSebelum); err != nil {
		t.Fatalf("hitung awal: %v", err)
	}

	kasus := []struct {
		nama string
		m    master.MasukanGuru
	}{
		{"username kosong", master.MasukanGuru{Username: "  ", Nama: "Guru"}},
		{"username 2 char", master.MasukanGuru{Username: "ab", Nama: "Guru"}},
		{"username 65 char", master.MasukanGuru{Username: strings.Repeat("a", 65), Nama: "Guru"}},
		{"username spasi tengah", master.MasukanGuru{Username: "bu sari", Nama: "Guru"}},
		{"username non ascii", master.MasukanGuru{Username: "guruÖ", Nama: "Guru"}},
		{"nama kosong", master.MasukanGuru{Username: "guru.ok", Nama: "   "}},
		{"nama 151 rune", master.MasukanGuru{Username: "guru.ok", Nama: strings.Repeat("a", master.MaksRuneNamaGuru+1)}},
		{"sandi 7 byte", master.MasukanGuru{Username: "guru.ok", Nama: "Guru", Sandi: "1234567"}},
		{"sandi > MaksPanjangSandi", master.MasukanGuru{Username: "guru.ok", Nama: "Guru", Sandi: strings.Repeat("x", auth.MaksPanjangSandi+1)}},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			if _, _, err := layanan.BuatGuru(ctx, adminID, tc.m); !errors.Is(err, master.ErrInputGuru) {
				t.Fatalf("BuatGuru error = %v, harap ErrInputGuru", err)
			}
		})
	}

	if master.UsernameSah("ab") || master.UsernameSah("bu sari") || master.UsernameSah("guruÖ") {
		t.Fatalf("UsernameSah menerima masukan tidak sah")
	}
	if !master.UsernameSah("  Bu.Sari_1-2 ") {
		t.Fatalf("UsernameSah menolak masukan sah")
	}

	var jumlahSesudah int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM pengguna`).Scan(&jumlahSesudah); err != nil {
		t.Fatalf("hitung akhir: %v", err)
	}
	if jumlahSesudah != jumlahSebelum {
		t.Fatalf("jumlah baris berubah dari %d ke %d", jumlahSebelum, jumlahSesudah)
	}
}

func TestGuru_UsernameNormalisasi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g4", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	g, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{
		Username: "  Bu.Sari ",
		Nama:     "  Ibu Sari  ",
	})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	if g.Username != "bu.sari" || g.Nama != "Ibu Sari" {
		t.Fatalf("got username=%q nama=%q", g.Username, g.Nama)
	}

	diambil, err := layanan.AmbilGuru(ctx, g.ID)
	if err != nil {
		t.Fatalf("AmbilGuru: %v", err)
	}
	if diambil.Username != "bu.sari" || diambil.Nama != "Ibu Sari" {
		t.Fatalf("AmbilGuru = %+v", diambil)
	}
}

func TestGuru_UsernameDipakai(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_unik", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	if _, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{
		Username: "ADMIN_UNIK",
		Nama:     "Bentrok Admin",
	}); !errors.Is(err, master.ErrUsernameDipakai) {
		t.Fatalf("bentrok admin error = %v, harap ErrUsernameDipakai", err)
	}

	g1, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.unik", Nama: "Guru Satu"})
	if err != nil {
		t.Fatalf("BuatGuru 1: %v", err)
	}
	if _, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "GURU.UNIK", Nama: "Guru Dua"}); !errors.Is(err, master.ErrUsernameDipakai) {
		t.Fatalf("bentrok guru error = %v, harap ErrUsernameDipakai", err)
	}

	g2, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.lain", Nama: "Guru Lain"})
	if err != nil {
		t.Fatalf("BuatGuru 2: %v", err)
	}
	if _, err := layanan.UbahGuru(ctx, adminID, g2.ID, master.MasukanGuru{Username: g1.Username, Nama: "Guru Lain"}, true); !errors.Is(err, master.ErrUsernameDipakai) {
		t.Fatalf("ubah bentrok guru error = %v, harap ErrUsernameDipakai", err)
	}
}

func TestGuru_AdminTidakTersentuh(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_kebal", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	var namaSebelum, hashSebelum string
	var aktifSebelum bool
	if err := conn.QueryRow(`SELECT nama, password_hash, aktif FROM pengguna WHERE id = ?`, adminID).Scan(&namaSebelum, &hashSebelum, &aktifSebelum); err != nil {
		t.Fatalf("baca admin awal: %v", err)
	}

	if _, err := layanan.AmbilGuru(ctx, adminID); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Fatalf("AmbilGuru(admin) = %v, harap ErrGuruTidakAda", err)
	}
	if _, err := layanan.UbahGuru(ctx, adminID, adminID, master.MasukanGuru{Username: "diubah", Nama: "Diubah"}, false); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Fatalf("UbahGuru(admin) = %v, harap ErrGuruTidakAda", err)
	}
	if _, _, err := layanan.ResetSandiGuru(ctx, adminID, adminID); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Fatalf("ResetSandiGuru(admin) = %v, harap ErrGuruTidakAda", err)
	}
	if err := layanan.HapusGuru(ctx, adminID, adminID); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Fatalf("HapusGuru(admin) = %v, harap ErrGuruTidakAda", err)
	}

	var namaSesudah, hashSesudah string
	var aktifSesudah bool
	if err := conn.QueryRow(`SELECT nama, password_hash, aktif FROM pengguna WHERE id = ?`, adminID).Scan(&namaSesudah, &hashSesudah, &aktifSesudah); err != nil {
		t.Fatalf("baca admin akhir: %v", err)
	}
	if namaSesudah != namaSebelum || hashSesudah != hashSebelum || aktifSesudah != aktifSebelum {
		t.Fatalf("baris admin ikut berubah")
	}
}

func TestGuru_NonaktifMengeluarkan(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g5", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	g1, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.nonaktif", Nama: "Guru A"})
	if err != nil {
		t.Fatalf("BuatGuru 1: %v", err)
	}
	g2, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.tetap", Nama: "Guru B"})
	if err != nil {
		t.Fatalf("BuatGuru 2: %v", err)
	}

	seedSesiLogin(t, conn, "tok-g1-a", g1.ID)
	seedSesiLogin(t, conn, "tok-g1-b", g1.ID)
	seedSesiLogin(t, conn, "tok-g2-a", g2.ID)

	diubah, err := layanan.UbahGuru(ctx, adminID, g1.ID, master.MasukanGuru{Username: "guru.nonaktif", Nama: "Guru A"}, false)
	if err != nil {
		t.Fatalf("UbahGuru nonaktif: %v", err)
	}
	if diubah.Aktif {
		t.Fatalf("guru seharusnya nonaktif")
	}
	if n := hitungSesiLogin(t, conn, g1.ID); n != 0 {
		t.Fatalf("sesi_login g1 = %d, harap 0", n)
	}
	if n := hitungSesiLogin(t, conn, g2.ID); n != 1 {
		t.Fatalf("sesi_login g2 = %d, harap 1", n)
	}
}

func TestGuru_ResetSandi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g6", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	sandiLama := "SandiLama123"
	g1, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.reset", Nama: "Guru Reset", Sandi: sandiLama})
	if err != nil {
		t.Fatalf("BuatGuru 1: %v", err)
	}
	g2, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.lainreset", Nama: "Guru Lain"})
	if err != nil {
		t.Fatalf("BuatGuru 2: %v", err)
	}

	seedSesiLogin(t, conn, "tok-reset-1", g1.ID)
	seedSesiLogin(t, conn, "tok-reset-2", g2.ID)

	got, sandiBaru, err := layanan.ResetSandiGuru(ctx, adminID, g1.ID)
	if err != nil {
		t.Fatalf("ResetSandiGuru: %v", err)
	}
	if got.Username != "guru.reset" || len(sandiBaru) != master.PanjangSandiBangkit || sandiBaru == sandiLama {
		t.Fatalf("hasil reset tidak valid: got=%+v len=%d", got, len(sandiBaru))
	}

	var hashBaru string
	if err := conn.QueryRow(`SELECT password_hash FROM pengguna WHERE id = ?`, g1.ID).Scan(&hashBaru); err != nil {
		t.Fatalf("baca hash: %v", err)
	}
	if ok, _ := auth.Cocok(hashBaru, sandiLama); ok {
		t.Fatalf("sandi lama masih cocok sesudah reset")
	}
	if ok, err := auth.Cocok(hashBaru, sandiBaru); err != nil || !ok {
		t.Fatalf("sandi baru tidak cocok: %v", err)
	}
	if n := hitungSesiLogin(t, conn, g1.ID); n != 0 {
		t.Fatalf("sesi_login g1 = %d, harap 0", n)
	}
	if n := hitungSesiLogin(t, conn, g2.ID); n != 1 {
		t.Fatalf("sesi_login g2 = %d, harap 1", n)
	}
}

func TestGuru_HapusDipakaiUjian(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g7", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	g, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.ujian", Nama: "Guru Ujian"})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	seedUjianUntukGuru(t, conn, g.ID)

	if err := layanan.HapusGuru(ctx, adminID, g.ID); !errors.Is(err, master.ErrGuruDipakai) {
		t.Fatalf("HapusGuru error = %v, harap ErrGuruDipakai", err)
	}
	if _, err := layanan.AmbilGuru(ctx, g.ID); err != nil {
		t.Fatalf("baris guru seharusnya masih ada: %v", err)
	}
}

func TestGuru_HapusBebas(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g8", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	g, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.bebas", Nama: "Guru Bebas"})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	resM, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-HB', 'Biologi')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapelID, _ := resM.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO guru_mapel (pengguna_id, mapel_id) VALUES (?, ?)`, g.ID, mapelID); err != nil {
		t.Fatalf("seed guru_mapel: %v", err)
	}
	seedSesiLogin(t, conn, "tok-hapus", g.ID)

	if err := layanan.HapusGuru(ctx, adminID, g.ID); err != nil {
		t.Fatalf("HapusGuru: %v", err)
	}
	if _, err := layanan.AmbilGuru(ctx, g.ID); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Fatalf("AmbilGuru sesudah hapus = %v, harap ErrGuruTidakAda", err)
	}
	var gm int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM guru_mapel WHERE pengguna_id = ?`, g.ID).Scan(&gm); err != nil {
		t.Fatalf("hitung guru_mapel: %v", err)
	}
	if gm != 0 {
		t.Fatalf("guru_mapel masih ada: %d", gm)
	}
}

func TestGuru_Daftar(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g9", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	kosong, err := layanan.DaftarGuru(ctx)
	if err != nil {
		t.Fatalf("DaftarGuru kosong: %v", err)
	}
	if len(kosong) != 0 {
		t.Fatalf("DaftarGuru awal = %d, harap 0", len(kosong))
	}

	gZ, _, _ := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.z", Nama: "Zainal"})
	gA, _, _ := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "guru.a", Nama: "Ani"})

	resM1, _ := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-MTK', 'Matematika')`)
	resM2, _ := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-FIS', 'Fisika')`)
	m1, _ := resM1.LastInsertId()
	m2, _ := resM2.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO guru_mapel (pengguna_id, mapel_id) VALUES (?, ?), (?, ?)`, gZ.ID, m1, gZ.ID, m2); err != nil {
		t.Fatalf("seed guru_mapel: %v", err)
	}

	daftar, err := layanan.DaftarGuru(ctx)
	if err != nil {
		t.Fatalf("DaftarGuru: %v", err)
	}
	if len(daftar) != 2 {
		t.Fatalf("len(daftar) = %d, harap 2 (admin tidak boleh muncul)", len(daftar))
	}
	if daftar[0].ID != gA.ID || daftar[1].ID != gZ.ID {
		t.Fatalf("urutan salah: %+v", daftar)
	}
	if daftar[0].Mapel == nil || len(daftar[0].Mapel) != 0 {
		t.Fatalf("guru tanpa mapel harus []string{}, got %#v", daftar[0].Mapel)
	}
	if len(daftar[1].Mapel) != 2 || daftar[1].Mapel[0] != "Fisika" || daftar[1].Mapel[1] != "Matematika" {
		t.Fatalf("mapel gZ = %#v, harap [Fisika Matematika]", daftar[1].Mapel)
	}
}

func TestGuru_AuditTanpaSandi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g10", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	sandiManual := "RahasiaManual99"
	g, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{
		Username: "guru.audit",
		Nama:     "Guru Audit",
		Sandi:    sandiManual,
	})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	if _, err := layanan.UbahGuru(ctx, adminID, g.ID, master.MasukanGuru{Username: "guru.audit2", Nama: "Guru Audit 2"}, false); err != nil {
		t.Fatalf("UbahGuru: %v", err)
	}
	_, sandiReset, err := layanan.ResetSandiGuru(ctx, adminID, g.ID)
	if err != nil {
		t.Fatalf("ResetSandiGuru: %v", err)
	}
	if err := layanan.HapusGuru(ctx, adminID, g.ID); err != nil {
		t.Fatalf("HapusGuru: %v", err)
	}

	rows, err := conn.Query(
		`SELECT aksi, objek, COALESCE(detail, '') FROM log_aktivitas WHERE aksi IN (?, ?, ?, ?) ORDER BY id`,
		string(audit.AksiGuruBuat), string(audit.AksiGuruUbah), string(audit.AksiGuruResetSandi), string(audit.AksiGuruHapus),
	)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	defer rows.Close()

	var jumlah int
	for rows.Next() {
		var aksi, objek, detail string
		if err := rows.Scan(&aksi, &objek, &detail); err != nil {
			t.Fatalf("scan audit: %v", err)
		}
		jumlah++
		if objek != "pengguna" {
			t.Fatalf("objek = %q, harap pengguna", objek)
		}
		if strings.Contains(detail, sandiManual) || strings.Contains(detail, sandiReset) || strings.Contains(detail, "$argon2id$") {
			t.Fatalf("audit %s membocorkan sandi/hash: %s", aksi, detail)
		}
	}
	if jumlah != 4 {
		t.Fatalf("jumlah log audit = %d, harap 4", jumlah)
	}
}

func TestGuru_UbahProfilNamaDanNIP(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_g5", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()
	g, _, err := layanan.BuatGuru(ctx, adminID, master.MasukanGuru{Username: "bu.rina", Nama: "Rina"})
	if err != nil {
		t.Fatalf("BuatGuru: %v", err)
	}
	if g.NIP != "" {
		t.Fatalf("NIP awal = %q, harap kosong", g.NIP)
	}

	u, err := layanan.UbahProfilGuru(ctx, g.ID, "  Rina Maharani, S.Pd ", " 1985 0612 200501 2 003 ")
	if err != nil {
		t.Fatalf("UbahProfilGuru: %v", err)
	}
	if u.Nama != "Rina Maharani, S.Pd" || u.NIP != "1985 0612 200501 2 003" || u.Username != "bu.rina" || !u.Aktif {
		t.Fatalf("hasil = %+v", u)
	}

	u, err = layanan.UbahProfilGuru(ctx, g.ID, "Rina", "")
	if err != nil || u.NIP != "" {
		t.Fatalf("kosongkan NIP: %+v err=%v", u, err)
	}

	for _, nip := range []string{"12", "-12345", "12345!", strings.Repeat("1", 33)} {
		if _, err := layanan.UbahProfilGuru(ctx, g.ID, "Rina", nip); !errors.Is(err, master.ErrInputGuru) {
			t.Errorf("NIP %q = %v, harap ErrInputGuru", nip, err)
		}
	}
	if _, err := layanan.UbahProfilGuru(ctx, g.ID, "   ", ""); !errors.Is(err, master.ErrInputGuru) {
		t.Errorf("nama kosong = %v, harap ErrInputGuru", err)
	}
	if _, err := layanan.UbahProfilGuru(ctx, adminID, "Admin", ""); !errors.Is(err, master.ErrGuruTidakAda) {
		t.Errorf("id admin = %v, harap ErrGuruTidakAda", err)
	}
}
