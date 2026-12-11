package bank_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/gambar"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
	"cbt-go/internal/ujian"
	"fmt"
)

func buatUjianMapelSama(t *testing.T, conn *sql.DB, guruID, ujianAsalID uint64, judul string) uint64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var mapelID uint64
	if err := conn.QueryRowContext(ctx, `SELECT mapel_id FROM ujian WHERE id = ?`, ujianAsalID).Scan(&mapelID); err != nil {
		t.Fatalf("ambil mapel ujian asal: %v", err)
	}

	ax := akses.Baru(conn)
	ul := ujian.BaruLayanan(conn, ax)
	u, err := ul.Buat(ctx, auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}, ujian.Masukan{
		Judul: judul, MapelID: mapelID, DurasiMenit: 60,
		Mulai:   time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
		Selesai: time.Date(2026, 12, 11, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
	})
	if err != nil {
		t.Fatalf("Buat ujian tujuan: %v", err)
	}
	return u.ID
}

func TestSalin_Sukses(t *testing.T) {
	conn, ls, _, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")

	// Tujuan sudah punya 2 soal.
	for _, pert := range []string{"Tujuan 1", "Tujuan 2"} {
		if _, err := ls.Buat(ctx, guruA, tujuanID, bank.MasukanSoal{
			Tipe: bank.TipePG, Pertanyaan: pert, Opsi: opsiPGSah, Kunci: kunciPGSah,
		}); err != nil {
			t.Fatalf("seed soal tujuan: %v", err)
		}
	}

	// Asal punya 3 soal berbeda tipe, bobot, arah_teks, dan gambar.
	s1, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Soal PG Asal", ArahTeks: "rtl",
		Opsi: opsiPGSah, Kunci: kunciPGSah, BobotSeratus: 150,
	})
	if err != nil {
		t.Fatalf("Buat s1: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `UPDATE soal SET gambar = ? WHERE id = ?`, "img/soal1.png", s1.ID); err != nil {
		t.Fatalf("set gambar s1: %v", err)
	}
	s2, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeMenjodohkan, Pertanyaan: "Soal Jodoh Asal",
		Opsi: opsiJodohSah, Kunci: kunciJodohSah, BobotSeratus: 325,
	})
	if err != nil {
		t.Fatalf("Buat s2: %v", err)
	}
	s3, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Soal Essay Asal", BobotSeratus: 500,
	})
	if err != nil {
		t.Fatalf("Buat s3: %v", err)
	}

	// Argumen soalID sengaja diacak untuk membuktikan urutan hasil mengikuti urutan ASAL.
	salinan, err := ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{s3.ID, s1.ID, s2.ID})
	if err != nil {
		t.Fatalf("Salin: %v", err)
	}
	if len(salinan) != 3 {
		t.Fatalf("len(salinan) = %d, harap 3", len(salinan))
	}

	harapan := []struct {
		asal   bank.Soal
		urutan int
		gambar string
	}{
		{asal: s1, urutan: 3, gambar: "img/soal1.png"},
		{asal: s2, urutan: 4, gambar: ""},
		{asal: s3, urutan: 5, gambar: ""},
	}
	for i, h := range harapan {
		got := salinan[i]
		if got.ID == 0 || got.ID == h.asal.ID {
			t.Fatalf("salinan[%d].ID = %d (asal %d)", i, got.ID, h.asal.ID)
		}
		if got.UjianID != tujuanID || got.Urutan != h.urutan {
			t.Fatalf("salinan[%d] ujian=%d urutan=%d, harap ujian=%d urutan=%d", i, got.UjianID, got.Urutan, tujuanID, h.urutan)
		}
		if got.Tipe != h.asal.Tipe || got.Pertanyaan != h.asal.Pertanyaan || got.ArahTeks != h.asal.ArahTeks ||
			got.Gambar != h.gambar || got.BobotSeratus != h.asal.BobotSeratus {
			t.Fatalf("salinan[%d] tidak sama dengan asal: got=%+v asal=%+v", i, got, h.asal)
		}
		if !samaJSON(t, got.Opsi, h.asal.Opsi) || !samaJSON(t, got.Kunci, h.asal.Kunci) {
			t.Fatalf("salinan[%d] opsi/kunci berbeda: got=(%s,%s) asal=(%s,%s)",
				i, string(got.Opsi), string(got.Kunci), string(h.asal.Opsi), string(h.asal.Kunci))
		}
	}

	// Pastikan opsi/kunci NULL di DB tetap NULL untuk essay_kertas, dan gambar NULL tetap NULL.
	var opsiNull, kunciNull, gambarNull sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT gambar, opsi, kunci FROM soal WHERE id = ?`, salinan[2].ID).
		Scan(&gambarNull, &opsiNull, &kunciNull); err != nil {
		t.Fatalf("cek NULL essay: %v", err)
	}
	if gambarNull.Valid || opsiNull.Valid || kunciNull.Valid {
		t.Fatalf("kolom NULL harus tetap NULL: gambar=%v opsi=%v kunci=%v", gambarNull, opsiNull, kunciNull)
	}

	// Pastikan soal asal tidak berubah.
	daftarAsal, err := ls.Daftar(ctx, guruA, asalID)
	if err != nil || len(daftarAsal) != 3 {
		t.Fatalf("daftarAsal len=%d err=%v", len(daftarAsal), err)
	}

	// Pastikan satu baris log_aktivitas soal.salin tanpa pertanyaan/kunci.
	var jmlLog int
	var objek string
	var objekID int64
	var detailRaw string
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, audit.AksiSoalSalin,
	).Scan(&jmlLog); err != nil {
		t.Fatalf("hitung log: %v", err)
	}
	if jmlLog != 1 {
		t.Fatalf("jumlah log soal.salin = %d, harap 1", jmlLog)
	}
	if err := conn.QueryRowContext(ctx,
		`SELECT objek, objek_id, detail FROM log_aktivitas WHERE aksi = ?`, audit.AksiSoalSalin,
	).Scan(&objek, &objekID, &detailRaw); err != nil {
		t.Fatalf("ambil log: %v", err)
	}
	if objek != "ujian" || uint64(objekID) != tujuanID {
		t.Fatalf("log objek=%q objek_id=%d, harap ujian/%d", objek, objekID, tujuanID)
	}
	if strings.Contains(detailRaw, "Soal PG Asal") || strings.Contains(detailRaw, "Jakarta") {
		t.Fatalf("log membocorkan pertanyaan/kunci: %s", detailRaw)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(detailRaw), &detail); err != nil {
		t.Fatalf("unmarshal detail log: %v", err)
	}
	if detail["asal_id"] != float64(asalID) || detail["jumlah"] != float64(3) {
		t.Fatalf("detail log = %v", detail)
	}
}

func TestSalin_HitungUlangTujuan(t *testing.T) {
	conn, dasar, _, guruAID, _, asalID := setupBank(t)
	ls := dasar.DenganPenghitungUlang(penghitungPenilaian())
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan Nilai")
	soalTujuan, err := ls.Buat(ctx, guru, tujuanID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Tujuan", Opsi: opsiPGSah, Kunci: kunciPGSah})
	if err != nil {
		t.Fatal(err)
	}
	sesiID := seedSesiBank(t, conn, tujuanID, "BS-SALIN-NILAI", "selesai")
	if _, err := conn.Exec(`INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)`, sesiID, soalTujuan.ID, `"B"`); err != nil {
		t.Fatal(err)
	}
	soalAsal, err := ls.Buat(ctx, guru, asalID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Asal"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Salin(ctx, guru, asalID, tujuanID, []uint64{soalAsal.ID}); err != nil {
		t.Fatalf("Salin: %v", err)
	}
	var otomatis string
	if err := conn.QueryRow(`SELECT skor_otomatis FROM sesi_ujian WHERE id=?`, sesiID).Scan(&otomatis); err != nil {
		t.Fatal(err)
	}
	if otomatis != "2.00" {
		t.Fatalf("nilai tujuan sesudah salin = %s, harap 2.00", otomatis)
	}
}

func TestSalin_BedaMapel(t *testing.T) {
	conn, ls, adminID, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	ml := master.BaruLayanan(conn)
	mB, err := ml.Buat(ctx, adminID, "BIN-BS", "Bahasa Indonesia")
	if err != nil {
		t.Fatalf("Buat mapel B: %v", err)
	}
	if err := ml.AturGuru(ctx, adminID, mB.ID, []uint64{guruAID}); err != nil {
		t.Fatalf("AturGuru B: %v", err)
	}
	ul := ujian.BaruLayanan(conn, akses.Baru(conn))
	uTujuan, err := ul.Buat(ctx, guruA, ujian.Masukan{
		Judul: "Ujian Beda Mapel", MapelID: mB.ID, DurasiMenit: 60,
		Mulai:   time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
		Selesai: time.Date(2026, 12, 11, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
	})
	if err != nil {
		t.Fatalf("Buat ujian beda mapel: %v", err)
	}

	s1, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Soal 1", Opsi: opsiPGSah, Kunci: kunciPGSah,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = ls.Salin(ctx, guruA, asalID, uTujuan.ID, []uint64{s1.ID})
	if !errors.Is(err, bank.ErrSalinBedaMapel) {
		t.Fatalf("got %v, harap ErrSalinBedaMapel", err)
	}

	var jml int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM soal WHERE ujian_id = ?`, uTujuan.ID).Scan(&jml); err != nil {
		t.Fatal(err)
	}
	if jml != 0 {
		t.Fatalf("soal baru tercipta = %d, harap 0", jml)
	}
}

func TestSalin_SoalBukanMilikAsal(t *testing.T) {
	conn, ls, _, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")
	ujianLainID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Lain")

	sAsal, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Soal Asal", Opsi: opsiPGSah, Kunci: kunciPGSah,
	})
	if err != nil {
		t.Fatal(err)
	}
	sLain, err := ls.Buat(ctx, guruA, ujianLainID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Soal Lain", Opsi: opsiPGSah, Kunci: kunciPGSah,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{sAsal.ID, sLain.ID})
	if !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("got %v, harap ErrInputSoal", err)
	}

	var jml int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM soal WHERE ujian_id = ?`, tujuanID).Scan(&jml); err != nil {
		t.Fatal(err)
	}
	if jml != 0 {
		t.Fatalf("soal tujuan = %d, harap 0", jml)
	}
}

func TestSalin_MasukanTidakSah(t *testing.T) {
	conn, ls, _, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")

	terlaluBanyak := make([]uint64, bank.MaksSoalPerUjian+1)
	for i := range terlaluBanyak {
		terlaluBanyak[i] = uint64(i + 1)
	}

	kasus := []struct {
		nama   string
		asal   uint64
		tujuan uint64
		soalID []uint64
	}{
		{"asal sama dengan tujuan", asalID, asalID, []uint64{1}},
		{"soalID kosong", asalID, tujuanID, nil},
		{"duplikat ID", asalID, tujuanID, []uint64{5, 5}},
		{"melebihi MaksSoalPerUjian", asalID, tujuanID, terlaluBanyak},
	}
	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := ls.Salin(ctx, guruA, tc.asal, tc.tujuan, tc.soalID)
			if !errors.Is(err, bank.ErrInputSoal) {
				t.Fatalf("got %v, harap ErrInputSoal", err)
			}
		})
	}
}

func TestSalin_MelebihiBatasTujuan(t *testing.T) {
	conn, ls, _, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan Penuh")

	// Seed 199 soal langsung di tujuan.
	for i := 1; i <= bank.MaksSoalPerUjian-1; i++ {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, bobot) VALUES (?, ?, 'essay_kertas', 'P', 'ltr', 2.00)`,
			tujuanID, i,
		); err != nil {
			t.Fatalf("seed soal ke-%d: %v", i, err)
		}
	}

	s1, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Asal 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	s2, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Asal 2",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{s1.ID, s2.ID})
	if !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("got %v, harap ErrInputSoal", err)
	}

	var jml int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM soal WHERE ujian_id = ?`, tujuanID).Scan(&jml); err != nil {
		t.Fatal(err)
	}
	if jml != bank.MaksSoalPerUjian-1 {
		t.Fatalf("jumlah soal tujuan berubah menjadi %d, harap tetap %d", jml, bank.MaksSoalPerUjian-1)
	}
}

func TestSalin_TujuanBerjalan(t *testing.T) {
	conn, ls, _, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")

	s1, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Soal Asal",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Sesi berjalan di ASAL tetap boleh dibaca untuk disalin ke tujuan yang belum berjalan.
	seedSesiBank(t, conn, asalID, "2026901", "sedang_ujian")
	salinan, err := ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{s1.ID})
	if err != nil || len(salinan) != 1 {
		t.Fatalf("salin dari asal yang sedang berjalan gagal: len=%d err=%v", len(salinan), err)
	}

	// Sesi berjalan di TUJUAN ditolak ErrSoalTerkunci (409).
	seedSesiBank(t, conn, tujuanID, "2026902", "sedang_ujian")
	_, err = ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{s1.ID})
	if !errors.Is(err, bank.ErrSoalTerkunci) {
		t.Fatalf("got %v, harap ErrSoalTerkunci", err)
	}
}

func TestSalin_Akses(t *testing.T) {
	conn, ls, adminID, guruAID, guruBID, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}

	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")
	s1, err := ls.Buat(ctx, guruA, asalID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Soal 1",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Guru lain ditolak akses.ErrTidakBerwenang.
	if _, err := ls.Salin(ctx, guruB, asalID, tujuanID, []uint64{s1.ID}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru lain got %v, harap ErrTidakBerwenang", err)
	}

	// Guru pengampu mapel boleh.
	if res, err := ls.Salin(ctx, guruA, asalID, tujuanID, []uint64{s1.ID}); err != nil || len(res) != 1 {
		t.Fatalf("guru pengampu got len=%d err=%v", len(res), err)
	}

	// Admin boleh.
	if res, err := ls.Salin(ctx, admin, asalID, tujuanID, []uint64{s1.ID}); err != nil || len(res) != 1 {
		t.Fatalf("admin got len=%d err=%v", len(res), err)
	}
}

func TestSalin_UjianTidakAda(t *testing.T) {
	conn, ls, adminID, guruAID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	tujuanID := buatUjianMapelSama(t, conn, guruAID, asalID, "Ujian Tujuan")

	if _, err := ls.Salin(ctx, admin, 999999, tujuanID, []uint64{1}); !errors.Is(err, bank.ErrSoalTidakAda) {
		t.Fatalf("asal tidak ada got %v, harap ErrSoalTidakAda", err)
	}
	if _, err := ls.Salin(ctx, admin, asalID, 999999, []uint64{1}); !errors.Is(err, bank.ErrSoalTidakAda) {
		t.Fatalf("tujuan tidak ada got %v, harap ErrSoalTidakAda", err)
	}
}

func TestSalin_KueriTetap(t *testing.T) {
	const (
		kueriSalinAdmin int64 = 9  // +1 EXISTS sesi selesai (BS-07)
		kueriSalinGuru  int64 = 11 // +1 EXISTS sesi selesai (BS-07)
	)

	jalankan := func(pakaiAdmin bool, n int) int64 {
		t.Helper()
		conn, h := testdb.BaruHitung(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		adminID := seedPenggunaBank(t, conn, "admin_salin_q", "admin")
		guruID := seedPenggunaBank(t, conn, "guru_salin_q", "guru")
		ml := master.BaruLayanan(conn)
		m, err := ml.Buat(ctx, adminID, "MTK-SQ", "Matematika")
		if err != nil {
			t.Fatalf("Buat mapel: %v", err)
		}
		if err := ml.AturGuru(ctx, adminID, m.ID, []uint64{guruID}); err != nil {
			t.Fatalf("AturGuru: %v", err)
		}
		ax := akses.Baru(conn)
		ul := ujian.BaruLayanan(conn, ax)
		mulai := time.Date(2026, 12, 10, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600))
		selesai := time.Date(2026, 12, 10, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600))
		asal, err := ul.Buat(ctx, auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}, ujian.Masukan{
			Judul: "Asal Q", MapelID: m.ID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
		})
		if err != nil {
			t.Fatalf("Buat asal: %v", err)
		}
		tujuan, err := ul.Buat(ctx, auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}, ujian.Masukan{
			Judul: "Tujuan Q", MapelID: m.ID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
		})
		if err != nil {
			t.Fatalf("Buat tujuan: %v", err)
		}

		ls := bank.BaruLayananSoal(conn, ax)
		pelaku := auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}
		if pakaiAdmin {
			pelaku = auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
		}
		ids := make([]uint64, 0, n)
		for i := 0; i < n; i++ {
			s, err := ls.Buat(ctx, pelaku, asal.ID, bank.MasukanSoal{
				Tipe: bank.TipePG, Pertanyaan: fmt.Sprintf("Soal %d", i+1), Opsi: opsiPGSah, Kunci: kunciPGSah,
			})
			if err != nil {
				t.Fatalf("seed soal %d: %v", i+1, err)
			}
			ids = append(ids, s.ID)
		}

		var res []bank.Soal
		jumlah := h.Ukur(func() {
			res, err = ls.Salin(ctx, pelaku, asal.ID, tujuan.ID, ids)
		})
		if err != nil {
			t.Fatalf("Salin %d soal: %v", n, err)
		}
		if len(res) != n {
			t.Fatalf("len(res) = %d, harap %d", len(res), n)
		}
		return jumlah
	}

	admin1 := jalankan(true, 1)
	admin50 := jalankan(true, 50)
	t.Logf("Salin admin statement: 1 soal=%d, 50 soal=%d", admin1, admin50)
	if admin1 != admin50 {
		t.Fatalf("admin statement tidak tetap: 1 soal=%d != 50 soal=%d", admin1, admin50)
	}
	if admin1 != kueriSalinAdmin {
		t.Fatalf("admin statement = %d, harap %d", admin1, kueriSalinAdmin)
	}

	guru1 := jalankan(false, 1)
	guru50 := jalankan(false, 50)
	t.Logf("Salin guru statement: 1 soal=%d, 50 soal=%d", guru1, guru50)
	if guru1 != guru50 {
		t.Fatalf("guru statement tidak tetap: 1 soal=%d != 50 soal=%d", guru1, guru50)
	}
	if guru1 != kueriSalinGuru {
		t.Fatalf("guru statement = %d, harap %d", guru1, kueriSalinGuru)
	}
}

func samaJSON(t *testing.T, a, b json.RawMessage) bool {
	t.Helper()
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	var ba, bb bytes.Buffer
	if err := json.Compact(&ba, a); err != nil {
		t.Fatalf("compact a: %v", err)
	}
	if err := json.Compact(&bb, b); err != nil {
		t.Fatalf("compact b: %v", err)
	}
	return bytes.Equal(ba.Bytes(), bb.Bytes())
}

func TestSalin_GambarDihapusSesudahRujukanTerakhir(t *testing.T) {
	conn, layanan, _, guruID, _, asalID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	guru := auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}
	tujuan := buatUjianMapelSama(t, conn, guruID, asalID, "Tujuan gambar")
	media := gambar.Baru(t.TempDir())
	layanan = layanan.DenganGambar(media)

	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	nama, err := media.Simpan(ctx, &pngBytes)
	if err != nil {
		t.Fatal(err)
	}
	masukan := bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan gambar.", Gambar: nama}
	asli, err := layanan.Buat(ctx, guru, asalID, masukan)
	if err != nil || asli.Gambar != nama {
		t.Fatalf("buat soal dengan gambar: %v, gambar %q", err, asli.Gambar)
	}
	salinan, err := layanan.Salin(ctx, guru, asalID, tujuan, []uint64{asli.ID})
	if err != nil || len(salinan) != 1 || salinan[0].Gambar != nama {
		t.Fatalf("salin soal dengan gambar: %v, salinan %+v", err, salinan)
	}
	masukan.Gambar = ""
	ubah, err := layanan.Ubah(ctx, guru, asli.ID, masukan)
	if err != nil || ubah.Gambar != nama {
		t.Fatalf("ubah teks harus mempertahankan gambar: %v, gambar %q", err, ubah.Gambar)
	}
	masukan.HapusGambar = true
	ubah, err = layanan.Ubah(ctx, guru, asli.ID, masukan)
	if err != nil || ubah.Gambar != "" {
		t.Fatalf("hapus gambar soal asal: %v, gambar %q", err, ubah.Gambar)
	}
	f, err := media.Buka(nama)
	if err != nil {
		t.Fatalf("gambar masih dirujuk salinan: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := layanan.Hapus(ctx, guru, salinan[0].ID); err != nil {
		t.Fatal(err)
	}
	if f, err := media.Buka(nama); !errors.Is(err, os.ErrNotExist) {
		if f != nil {
			f.Close()
		}
		t.Fatalf("berkas tanpa rujukan harus dihapus: %v", err)
	}
}
