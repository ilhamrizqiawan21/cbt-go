package master

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
)

func seedAdminImpor(t *testing.T, conn *sql.DB, username string) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, 'hash', 'Admin Uji', 'admin', TRUE)`,
		username,
	)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	id, _ := res.LastInsertId()
	return uint64(id)
}

func TestImpor_NISDuplikatDiFile(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_dup_file")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
		t.Fatal(err)
	}

	hasil, err := layanan.PratinjauImpor(ctx, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "7A"},
		{Baris: 3, NIS: " 2026001 ", Nama: "Siti", Kelas: "7A"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor: %v", err)
	}
	if len(hasil.Galat) != 1 {
		t.Fatalf("jumlah galat = %d, harap 1: %+v", len(hasil.Galat), hasil.Galat)
	}
	g := hasil.Galat[0]
	if g.Baris != 3 || g.Kolom != "nis" || !strings.Contains(g.Pesan, "2") {
		t.Fatalf("galat tidak sesuai: %+v", g)
	}
}

func TestImpor_NISSudahAdaDiDB(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_dup_db")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	k, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := layanan.BuatSiswa(ctx, adminID, MasukanSiswa{
		NIS: "2026001", Nama: "Sudah Ada", KelasID: k.ID, PIN: "123456",
	}); err != nil {
		t.Fatal(err)
	}

	hasil, err := layanan.PratinjauImpor(ctx, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Baru", Kelas: "7A"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor: %v", err)
	}
	if len(hasil.Galat) != 1 || hasil.Galat[0].Kolom != "nis" || hasil.Galat[0].Pesan != "NIS sudah terdaftar" {
		t.Fatalf("galat = %+v", hasil.Galat)
	}

	hasilGanda, err := layanan.PratinjauImpor(ctx, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Baru", Kelas: "9Z"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor ganda: %v", err)
	}
	if len(hasilGanda.Galat) != 2 ||
		hasilGanda.Galat[0].Baris != 2 || hasilGanda.Galat[0].Kolom != "nis" || hasilGanda.Galat[0].Pesan != "NIS sudah terdaftar" ||
		hasilGanda.Galat[1].Baris != 2 || hasilGanda.Galat[1].Kolom != "kelas" {
		t.Fatalf("galat ganda = %+v, harap 2 galat (nis, kelas)", hasilGanda.Galat)
	}
}

func TestImpor_KelasTidakAda(t *testing.T) {
	conn := testdb.Baru(t)
	layanan := BaruLayanan(conn)

	hasil, err := layanan.PratinjauImpor(context.Background(), []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "9Z"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor: %v", err)
	}
	if len(hasil.Galat) != 1 || hasil.Galat[0].Baris != 2 || hasil.Galat[0].Kolom != "kelas" {
		t.Fatalf("galat = %+v", hasil.Galat)
	}
}

func TestImpor_PINTidakSah(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_pin")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
		t.Fatal(err)
	}

	hasil, err := layanan.PratinjauImpor(ctx, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "7A", PIN: "12345"},
		{Baris: 3, NIS: "2026002", Nama: "Siti", Kelas: "7A", PIN: "abcdef"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor: %v", err)
	}
	if len(hasil.Galat) != 2 {
		t.Fatalf("jumlah galat = %d, harap 2: %+v", len(hasil.Galat), hasil.Galat)
	}
	for _, g := range hasil.Galat {
		if g.Kolom != "pin" {
			t.Fatalf("kolom salah: %+v", g)
		}
		if strings.Contains(g.Pesan, "12345") || strings.Contains(g.Pesan, "abcdef") {
			t.Fatalf("pesan galat membocorkan PIN: %q", g.Pesan)
		}
	}
}

func TestImpor_PratinjauTidakMenulis(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_preview")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	k, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}

	hasil, err := layanan.PratinjauImpor(ctx, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: " Budi ", Kelas: " 7a ", PIN: "123456"},
	})
	if err != nil {
		t.Fatalf("PratinjauImpor: %v", err)
	}
	if len(hasil.Galat) != 0 || len(hasil.Valid) != 1 || hasil.Valid[0].KelasID != k.ID {
		t.Fatalf("hasil pratinjau salah: %+v", hasil)
	}

	var jmlSiswa, jmlLog int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&jmlSiswa); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, audit.AksiSiswaImpor).Scan(&jmlLog); err != nil {
		t.Fatal(err)
	}
	if jmlSiswa != 0 || jmlLog != 0 {
		t.Fatalf("pratinjau menulis DB: siswa=%d log=%d", jmlSiswa, jmlLog)
	}
}

func TestImpor_SimpanSemuaAtauTidak(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_all_or_nothing")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
		t.Fatal(err)
	}

	terimpor, hasil, err := layanan.SimpanImpor(ctx, adminID, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "7A", PIN: "123456"},
		{Baris: 3, NIS: "2026002", Nama: "Siti", Kelas: "TIDAK-ADA"},
	}, FormatCSV)
	if !errors.Is(err, ErrImporBerGalat) {
		t.Fatalf("got err=%v, harap ErrImporBerGalat", err)
	}
	if len(terimpor) != 0 || len(hasil.Galat) != 1 {
		t.Fatalf("terimpor=%d galat=%+v", len(terimpor), hasil.Galat)
	}

	var jml int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&jml); err != nil {
		t.Fatal(err)
	}
	if jml != 0 {
		t.Fatalf("siswa tersimpan sebagian: %d", jml)
	}
}

func TestImpor_SimpanSukses(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_ok")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
		t.Fatal(err)
	}

	terimpor, hasil, err := layanan.SimpanImpor(ctx, adminID, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "7a", PIN: "654321"},
		{Baris: 3, NIS: "2026002", Nama: "Siti", Kelas: "7A", PIN: ""},
	}, FormatXLSX)
	if err != nil {
		t.Fatalf("SimpanImpor: %v", err)
	}
	if len(hasil.Galat) != 0 || len(terimpor) != 2 {
		t.Fatalf("terimpor=%d galat=%+v", len(terimpor), hasil.Galat)
	}
	if terimpor[0].NIS != "2026001" || terimpor[0].PIN != "654321" || terimpor[0].NamaKelas != "7A" || terimpor[0].ID == 0 {
		t.Fatalf("terimpor[0] = %+v", terimpor[0])
	}
	if terimpor[1].NIS != "2026002" || !polaPIN.MatchString(terimpor[1].PIN) || terimpor[1].ID == 0 {
		t.Fatalf("terimpor[1] = %+v", terimpor[1])
	}

	for _, s := range terimpor {
		var hash string
		if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id = ?`, s.ID).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		ok, err := auth.Cocok(hash, s.PIN)
		if err != nil || !ok {
			t.Fatalf("hash PIN tidak cocok untuk %s: ok=%v err=%v", s.NIS, ok, err)
		}
	}

	var jmlLog int
	var aksi, objek, detailJSON string
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, audit.AksiSiswaImpor).Scan(&jmlLog); err != nil {
		t.Fatal(err)
	}
	if jmlLog != 1 {
		t.Fatalf("jumlah log impor = %d, harap 1", jmlLog)
	}
	if err := conn.QueryRow(`SELECT aksi, objek, CAST(detail AS CHAR) FROM log_aktivitas WHERE aksi = ?`, audit.AksiSiswaImpor).Scan(&aksi, &objek, &detailJSON); err != nil {
		t.Fatal(err)
	}
	if objek != "siswa" {
		t.Fatalf("objek = %q, harap siswa", objek)
	}
	if strings.Contains(detailJSON, "2026001") || strings.Contains(detailJSON, "654321") || strings.Contains(detailJSON, terimpor[1].PIN) {
		t.Fatalf("detail audit membocorkan NIS/PIN: %s", detailJSON)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(detailJSON), &detail); err != nil {
		t.Fatal(err)
	}
	if detail["jumlah"] != float64(2) || detail["format"] != "xlsx" {
		t.Fatalf("detail audit = %v", detail)
	}
}

func TestImpor_BalapanNIS(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedAdminImpor(t, conn, "imp_race_nis")
	layanan := BaruLayanan(conn)
	ctx := context.Background()

	k, err := layanan.BuatKelas(ctx, adminID, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}

	sebelumTxImpor = func() {
		_, err := conn.Exec(
			`INSERT INTO siswa (nis, nama, kelas_id, pin_hash) VALUES ('2026002', 'Pendahulu', ?, 'hash')`,
			k.ID,
		)
		if err != nil {
			t.Fatalf("sisip balapan NIS: %v", err)
		}
	}
	defer func() { sebelumTxImpor = nil }()

	_, _, err = layanan.SimpanImpor(ctx, adminID, []BarisImpor{
		{Baris: 2, NIS: "2026001", Nama: "Budi", Kelas: "7A", PIN: "123456"},
		{Baris: 3, NIS: "2026002", Nama: "Siti", Kelas: "7A", PIN: "123456"},
	}, FormatCSV)
	if !errors.Is(err, ErrNISDipakai) {
		t.Fatalf("got %v, harap ErrNISDipakai", err)
	}

	var jml int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&jml); err != nil {
		t.Fatal(err)
	}
	if jml != 1 {
		t.Fatalf("transaksi tidak rollback penuh: siswa=%d", jml)
	}
}

func TestImpor_KueriTidakNPlusSatu(t *testing.T) {
	const kueriSimpanImpor int64 = 5

	jalankan := func(n int, prefix string) int64 {
		conn, h := testdb.BaruHitung(t)
		adminID := seedAdminImpor(t, conn, prefix)
		layanan := BaruLayanan(conn)
		ctx := context.Background()

		if _, err := layanan.BuatKelas(ctx, adminID, "7A", 7); err != nil {
			t.Fatal(err)
		}

		baris := make([]BarisImpor, n)
		for i := 0; i < n; i++ {
			baris[i] = BarisImpor{
				Baris: i + 2,
				NIS:   fmt.Sprintf("2026%04d", i+1),
				Nama:  fmt.Sprintf("Siswa %d", i+1),
				Kelas: "7A",
				PIN:   "123456",
			}
		}

		var terimpor []SiswaTerimpor
		var err error
		jumlah := h.Ukur(func() {
			terimpor, _, err = layanan.SimpanImpor(ctx, adminID, baris, FormatCSV)
		})
		if err != nil {
			t.Fatalf("SimpanImpor %d baris: %v", n, err)
		}
		if len(terimpor) != n {
			t.Fatalf("len(terimpor) = %d, harap %d", len(terimpor), n)
		}
		return jumlah
	}

	kecil := jalankan(10, "imp_10")
	besar := jalankan(500, "imp_500")
	t.Logf("SimpanImpor statement: 10 baris=%d, 500 baris=%d", kecil, besar)
	if kecil != besar {
		t.Fatalf("jumlah statement tidak tetap: 10 baris=%d != 500 baris=%d", kecil, besar)
	}
	if kecil != kueriSimpanImpor {
		t.Fatalf("jumlah statement = %d, harap %d", kecil, kueriSimpanImpor)
	}
}
