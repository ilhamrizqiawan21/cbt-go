package ujian_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

func TestJadwal_SiapkanDanSimpan(t *testing.T) {
	conn, ul, _, adminID, guruAID, _, _, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}

	k7a := seedKelas(t, conn, "7A", 7)
	k7b := seedKelas(t, conn, "7B", 7)
	k8a := seedKelas(t, conn, "8A", 8)
	seedKelas(t, conn, "8 Contoh", 8) // tanpa siswa aktif: tidak ikut
	for i, k := range []uint64{k7a, k7b, k8a} {
		if _, err := conn.Exec(`INSERT INTO siswa (nis, nama, kelas_id, aktif) VALUES (?, 'S', ?, TRUE)`, "J"+string(rune('0'+i)), k); err != nil {
			t.Fatal(err)
		}
	}

	// Tanggal relatif hari ini agar tes tidak kedaluwarsa (jadwal lampau ditolak).
	nanti := time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, 7)
	tgl, tglISO := nanti.Format("02/01/2006"), nanti.Format("2006-01-02")
	teks := "Tanggal\tMulai\tSelesai\tMapel\tJenjang\n" +
		tgl + "\t07.30\t09:00\tMTK-UJ\t7,8\n" +
		"\n" +
		tglISO + "\t09:30\t10:30\tbahasa indonesia\t7\t45\n"
	rencana, gal, err := ul.SiapkanJadwal(ctx, admin, teks, "PAS")
	if err != nil || len(gal) != 0 {
		t.Fatalf("siapkan: %v %+v", err, gal)
	}
	if len(rencana) != 3 {
		t.Fatalf("3 ujian (MTK 7, MTK 8, BIN 7): %+v", rencana)
	}
	r := rencana[0]
	if r.Judul != "PAS Matematika Kelas 7" || r.DurasiMenit != 90 || len(r.KelasIDs) != 2 || r.NamaKelas != "7A, 7B" || r.Mulai.Hour() != 7 || r.Mulai.Minute() != 30 {
		t.Fatalf("rencana MTK 7: %+v", r)
	}
	if rencana[1].Tingkat != 8 || len(rencana[1].KelasIDs) != 1 {
		t.Fatalf("kelas tanpa siswa aktif ikut: %+v", rencana[1])
	}
	if rencana[2].DurasiMenit != 45 || rencana[2].Judul != "PAS Bahasa Indonesia Kelas 7" {
		t.Fatalf("rencana BIN: %+v", rencana[2])
	}

	for _, kode := range []string{"SBK1", "SBK2"} {
		if _, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES (?, 'Seni')`, kode); err != nil {
			t.Fatal(err)
		}
	}
	_, gal, err = ul.SiapkanJadwal(ctx, admin, "31/02/2026\t07:30\t09:00\tMTK-UJ\t7\n"+tgl+"\t09:00\t08:00\tFISIKA\t7\n"+tgl+"\t07:00\t08:00\tMTK-UJ\t10\n"+tgl+" 07:00\n01/01/2020\t07:00\t08:00\tMTK-UJ\t7\n"+tgl+"\t11:00\t12:00\tSeni\t7", "PAS")
	if err != nil || len(gal) < 4 {
		t.Fatalf("galat per baris: %v %+v", err, gal)
	}
	gabung := ""
	for _, g := range gal {
		gabung += g.Pesan + "|"
	}
	for _, w := range []string{"tidak terbaca", "sesudah jam mulai", `"FISIKA" tidak ditemukan`, "kelas 10", "Kolom kurang", "sudah lewat", "lebih dari satu mapel"} {
		if !strings.Contains(gabung, w) {
			t.Fatalf("galat tanpa %q: %s", w, gabung)
		}
	}

	if _, _, err := ul.SiapkanJadwal(ctx, auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}, teks, "PAS"); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru menyiapkan jadwal: %v", err)
	}
	if _, err := ul.SimpanJadwal(ctx, admin, teks+tgl+"\t07:00\t08:00\tFISIKA\t7\n", ujian.PengaturanJadwal{Jenis: "PAS"}); !errors.Is(err, ujian.ErrInputJadwal) {
		t.Fatalf("jadwal bermasalah harus ditolak seluruhnya: %v", err)
	}
	tenggat := time.Date(2026, 12, 23, 15, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	n, err := ul.SimpanJadwal(ctx, admin, teks, ujian.PengaturanJadwal{Jenis: "PAS", Target: ujian.TargetSoal{PG: 30, Jodoh: 10, Essay: 5}, Tenggat: &tenggat})
	if err != nil || n != 3 {
		t.Fatalf("simpan: n=%d err=%v", n, err)
	}
	daftar, err := ul.Daftar(ctx, admin)
	if err != nil || len(daftar) != 3 {
		t.Fatalf("daftar sesudah simpan: %v %d", err, len(daftar))
	}
	for _, u := range daftar {
		if u.Jenis != "PAS" || u.Target.PG != 30 || u.TenggatSoal == nil || !u.AcakSoal || !u.AcakOpsi || u.HurufOpsi || u.StatusSoal != ujian.StatusSoalDraf {
			t.Fatalf("ujian jadwal: %+v", u)
		}
	}
	kelas, err := ul.KelasUjian(ctx, admin, daftar[len(daftar)-1].ID)
	if err != nil || len(kelas) == 0 {
		t.Fatalf("rombel ujian jadwal: %v %v", kelas, err)
	}
	_, gal, err = ul.SiapkanJadwal(ctx, admin, teks, "PAS")
	if err != nil || len(gal) != 3 || !strings.Contains(gal[0].Pesan, "sudah ada di daftar ujian") {
		t.Fatalf("simpan dua kali harus ditandai: %v %+v", err, gal)
	}
}
