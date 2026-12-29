package bank_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

func bobotSoal(t *testing.T, conn *sql.DB, soalID uint64) string {
	t.Helper()
	var b string
	if err := conn.QueryRow(`SELECT bobot FROM soal WHERE id = ?`, soalID).Scan(&b); err != nil {
		t.Fatalf("baca bobot soal %d: %v", soalID, err)
	}
	return b
}

// G-143: BOBOT_SOAL=admin. Bobot soal mengikuti mapel; ujian yang sudah selesai tidak berubah.
func TestSoal_BobotDariMapel(t *testing.T) {
	conn, ls, adminID, guruAID, _, ujianID := setupBank(t)
	ls.PakaiBobotMapel()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	var mapelID uint64
	if err := conn.QueryRow(`SELECT mapel_id FROM ujian WHERE id = ?`, ujianID).Scan(&mapelID); err != nil {
		t.Fatalf("mapel ujian: %v", err)
	}
	ml := master.BaruLayanan(conn)
	if err := ml.AturBobot(ctx, adminID, mapelID, master.BobotMapel{PG: 100, Jodoh: 300, BS: 100, Essay: 500}); err != nil {
		t.Fatalf("AturBobot: %v", err)
	}

	// Bobot isian guru diabaikan; soal baru memakai bobot mapel per tipe.
	pg, err := ls.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "1+1?", Opsi: opsiPGSah, Kunci: kunciPGSah, BobotSeratus: 900})
	if err != nil {
		t.Fatalf("Buat PG: %v", err)
	}
	essay, err := ls.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan.", BobotSeratus: 900})
	if err != nil {
		t.Fatalf("Buat essay: %v", err)
	}
	if pg.BobotSeratus != 100 || bobotSoal(t, conn, pg.ID) != "1.00" || bobotSoal(t, conn, essay.ID) != "5.00" {
		t.Fatalf("bobot awal pg=%d/%s essay=%s, ingin 1.00 dan 5.00", pg.BobotSeratus, bobotSoal(t, conn, pg.ID), bobotSoal(t, conn, essay.ID))
	}
	if _, err := ls.Ubah(ctx, guru, pg.ID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "2+2?", Opsi: opsiPGSah, Kunci: kunciPGSah, BobotSeratus: 900}); err != nil {
		t.Fatalf("Ubah PG: %v", err)
	}
	if b := bobotSoal(t, conn, pg.ID); b != "1.00" {
		t.Fatalf("Ubah mengubah bobot menjadi %s, ingin tetap 1.00", b)
	}

	// Ujian kedua mapel sama, sudah punya sesi selesai: tidak boleh ikut bobot baru.
	ul := ujian.BaruLayanan(conn, akses.Baru(conn))
	u2, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Lama", MapelID: mapelID, DurasiMenit: 60,
		Mulai:   time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		Selesai: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Buat ujian 2: %v", err)
	}
	pgLama, err := ls.Buat(ctx, guru, u2.ID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "3+3?", Opsi: opsiPGSah, Kunci: kunciPGSah})
	if err != nil {
		t.Fatalf("Buat PG ujian 2: %v", err)
	}
	seedSesiBank(t, conn, u2.ID, "BOBOT-1", "selesai")

	if err := ml.AturBobot(ctx, adminID, mapelID, master.BobotMapel{PG: 250, Jodoh: 300, BS: 100, Essay: 400}); err != nil {
		t.Fatalf("AturBobot kedua: %v", err)
	}
	if b := bobotSoal(t, conn, pg.ID); b != "2.50" {
		t.Fatalf("ujian belum jalan: bobot PG %s, ingin 2.50", b)
	}
	if b := bobotSoal(t, conn, essay.ID); b != "4.00" {
		t.Fatalf("ujian belum jalan: bobot essay %s, ingin 4.00", b)
	}
	if b := bobotSoal(t, conn, pgLama.ID); b != "1.00" {
		t.Fatalf("ujian selesai ikut berubah: bobot %s, ingin tetap 1.00", b)
	}

	var audit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'mapel.atur_bobot'`).Scan(&audit); err != nil || audit != 2 {
		t.Fatalf("audit mapel.atur_bobot = %d err=%v, ingin 2", audit, err)
	}
}

func TestMapel_AturBobotTidakSah(t *testing.T) {
	conn, _, adminID, _, _, ujianID := setupBank(t)
	var mapelID uint64
	if err := conn.QueryRow(`SELECT mapel_id FROM ujian WHERE id = ?`, ujianID).Scan(&mapelID); err != nil {
		t.Fatalf("mapel ujian: %v", err)
	}
	ml := master.BaruLayanan(conn)
	for _, b := range []master.BobotMapel{
		{PG: 0, Jodoh: 100, BS: 100, Essay: 100},
		{PG: 100, Jodoh: 100, BS: 100, Essay: bank.MaksBobotSeratus + 1},
	} {
		if err := ml.AturBobot(context.Background(), adminID, mapelID, b); err == nil {
			t.Fatalf("AturBobot(%+v) harus ditolak", b)
		}
	}
	m, err := ml.Ambil(context.Background(), mapelID)
	if err != nil || m.Bobot != (master.BobotMapel{PG: 200, Jodoh: 200, BS: 200, Essay: 200}) {
		t.Fatalf("bobot bawaan = %+v err=%v, ingin semua 200", m.Bobot, err)
	}
}
