package master_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestPengawasRuang_SimpanDaftarDanAudit(t *testing.T) {
	conn := testdb.Baru(t)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	adminID := seedPengguna(t, conn, "admin_pr", "admin", true)
	guruA := seedPengguna(t, conn, "guru_pr_a", "guru", true)
	guruB := seedPengguna(t, conn, "guru_pr_b", "guru", true)
	guruOff := seedPengguna(t, conn, "guru_pr_off", "guru", false)

	r1, err := l.BuatRuang(ctx, adminID, "Ruang 1", 10, 0, 0)
	if err != nil {
		t.Fatalf("BuatRuang 1: %v", err)
	}
	r2, err := l.BuatRuang(ctx, adminID, "Ruang 2", 12, 0, 0)
	if err != nil {
		t.Fatalf("BuatRuang 2: %v", err)
	}

	tgl := "2026-12-29"
	if err := l.SimpanPengawasSlot(ctx, adminID, tgl, "07.30", "09.00", map[uint64]uint64{
		r1.ID: guruA,
		r2.ID: guruB,
	}); err != nil {
		t.Fatalf("SimpanPengawasSlot awal: %v", err)
	}

	daftar, err := l.DaftarPengawasTanggal(ctx, tgl)
	if err != nil {
		t.Fatalf("DaftarPengawasTanggal: %v", err)
	}
	if len(daftar) != 2 {
		t.Fatalf("len=%d, harap 2: %+v", len(daftar), daftar)
	}
	if daftar[0].JamMulai != "07:30" || daftar[0].JamSelesai != "09:00" || daftar[0].RuangID != r1.ID || daftar[0].GuruID != guruA {
		t.Fatalf("baris 0 salah: %+v", daftar[0])
	}
	if daftar[1].RuangID != r2.ID || daftar[1].GuruID != guruB {
		t.Fatalf("baris 1 salah: %+v", daftar[1])
	}

	// Ubah slot: kosongkan ruang 2 dan ganti ruang 1 ke guruB.
	if err := l.SimpanPengawasSlot(ctx, adminID, tgl, "07:30", "09:00", map[uint64]uint64{
		r1.ID: guruB,
		r2.ID: 0,
	}); err != nil {
		t.Fatalf("SimpanPengawasSlot ubah: %v", err)
	}
	daftar, err = l.DaftarPengawasTanggal(ctx, tgl)
	if err != nil {
		t.Fatalf("DaftarPengawasTanggal kedua: %v", err)
	}
	if len(daftar) != 1 || daftar[0].RuangID != r1.ID || daftar[0].GuruID != guruB {
		t.Fatalf("hasil ubah salah: %+v", daftar)
	}

	// Cek audit tercatat.
	var jmlAudit int
	var detail string
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(detail), '') FROM log_aktivitas WHERE aksi = 'pengawas.atur'`).Scan(&jmlAudit, &detail); err != nil {
		t.Fatalf("cek audit: %v", err)
	}
	if jmlAudit != 2 || !strings.Contains(detail, "jam_mulai") || !strings.Contains(detail, "07:30") {
		t.Fatalf("audit tidak sesuai: n=%d detail=%s", jmlAudit, detail)
	}

	// Tolak input tidak sah: jam terbalik, guru nonaktif, ruang tidak ada, tanggal rusak.
	kasusTolak := []struct {
		nama  string
		tgl   string
		mulai string
		seles string
		tugas map[uint64]uint64
	}{
		{"tanggal salah", "29-12-2026", "07:30", "09:00", map[uint64]uint64{r1.ID: guruA}},
		{"jam terbalik", tgl, "09:00", "07:30", map[uint64]uint64{r1.ID: guruA}},
		{"jam format salah", tgl, "25:00", "26:00", map[uint64]uint64{r1.ID: guruA}},
		{"guru nonaktif", tgl, "10:00", "11:00", map[uint64]uint64{r1.ID: guruOff}},
		{"ruang tidak ada", tgl, "10:00", "11:00", map[uint64]uint64{999999: guruA}},
	}
	for _, k := range kasusTolak {
		err := l.SimpanPengawasSlot(ctx, adminID, k.tgl, k.mulai, k.seles, k.tugas)
		if !errors.Is(err, master.ErrInputPengawas) || !errors.Is(err, galat.ErrTidakValid) {
			t.Errorf("%s: err=%v, harap ErrInputPengawas", k.nama, err)
		}
	}
}
