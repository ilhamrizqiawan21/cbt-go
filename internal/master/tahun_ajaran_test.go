package master_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestTahunAjaran_BuatAktifkanHapus(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_ta1", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	for _, salah := range [][2]string{{"2026", "ganjil"}, {"2026/2028", "ganjil"}, {"2026/2027", "tengah"}} {
		if _, err := l.BuatTahunAjaran(ctx, adminID, salah[0], salah[1], false); !errors.Is(err, master.ErrInputTahunAjaran) {
			t.Fatalf("%v: ingin ErrInputTahunAjaran, dapat %v", salah, err)
		}
	}
	if a, err := l.TahunAjaranAktif(ctx); err != nil || a != nil {
		t.Fatalf("belum ada yang aktif: %v %v", a, err)
	}

	ganjil, err := l.BuatTahunAjaran(ctx, adminID, " 2026 / 2027 ", "ganjil", true)
	if err != nil || ganjil.Nama != "2026/2027" || !ganjil.Aktif {
		t.Fatalf("buat ganjil: %+v %v", ganjil, err)
	}
	if _, err := l.BuatTahunAjaran(ctx, adminID, "2026/2027", "ganjil", false); !errors.Is(err, master.ErrTahunAjaranAda) {
		t.Fatalf("duplikat: %v", err)
	}
	genap, err := l.BuatTahunAjaran(ctx, adminID, "2026/2027", "genap", false)
	if err != nil || genap.Aktif {
		t.Fatalf("buat genap: %+v %v", genap, err)
	}

	if _, err := l.AktifkanTahunAjaran(ctx, adminID, genap.ID); err != nil {
		t.Fatalf("aktifkan genap: %v", err)
	}
	a, err := l.TahunAjaranAktif(ctx)
	if err != nil || a == nil || a.ID != genap.ID {
		t.Fatalf("aktif harus genap: %+v %v", a, err)
	}
	var jmlAktif int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM tahun_ajaran WHERE aktif`).Scan(&jmlAktif); err != nil || jmlAktif != 1 {
		t.Fatalf("harus tepat satu aktif: %d %v", jmlAktif, err)
	}
	if _, err := l.AktifkanTahunAjaran(ctx, adminID, 99999); !errors.Is(err, master.ErrTahunAjaranTidakAda) {
		t.Fatalf("aktifkan tak ada: %v", err)
	}

	// Indeks unik menolak dua yang aktif walau layanan dilewati.
	if _, err := conn.Exec(`UPDATE tahun_ajaran SET aktif = TRUE WHERE id = ?`, ganjil.ID); err == nil {
		t.Fatal("dua baris aktif harus ditolak indeks unik")
	}

	// Dirujuk ujian -> tidak bisa dihapus; JumlahUjian terisi.
	resM, _ := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-TA', 'Mapel TA')`)
	mapelID, _ := resM.LastInsertId()
	if _, err := conn.Exec(
		`INSERT INTO ujian (judul, jenis, tahun_ajaran_id, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 VALUES ('PTS', 'PTS', ?, ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`, genap.ID, mapelID, adminID); err != nil {
		t.Fatalf("seed ujian: %v", err)
	}
	if err := l.HapusTahunAjaran(ctx, adminID, genap.ID); !errors.Is(err, master.ErrTahunAjaranDipakai) {
		t.Fatalf("hapus dipakai: %v", err)
	}
	daftar, err := l.DaftarTahunAjaran(ctx)
	if err != nil || len(daftar) != 2 || daftar[0].Semester != "genap" || daftar[0].JumlahUjian != 1 || daftar[1].JumlahUjian != 0 {
		t.Fatalf("daftar: %+v %v", daftar, err)
	}
	if err := l.HapusTahunAjaran(ctx, adminID, ganjil.ID); err != nil {
		t.Fatalf("hapus ganjil: %v", err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi LIKE 'tahun_ajaran.%'`).Scan(&n); err != nil || n != 5 {
		t.Fatalf("audit tahun_ajaran.* harus 5 (buat x2, aktif x2, hapus), dapat %d %v", n, err)
	}
}

func TestPetakanRombel_RantaiTanpaTimpa(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_ta2", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	k7, _ := l.BuatKelas(ctx, adminID, "7A", 7)
	k8, _ := l.BuatKelas(ctx, adminID, "8A", 8)
	k9, _ := l.BuatKelas(ctx, adminID, "9A", 9)
	s7 := seedSiswaKelas(t, conn, "7001", k7.ID)
	s8 := seedSiswaKelas(t, conn, "8001", k8.ID)
	s9 := seedSiswaKelas(t, conn, "9001", k9.ID)
	nonaktif := seedSiswaKelas(t, conn, "8002", k8.ID)
	if _, err := conn.Exec(`UPDATE siswa SET aktif = FALSE WHERE id = ?`, nonaktif); err != nil {
		t.Fatal(err)
	}

	kelasDari := func(id uint64) uint64 {
		var k uint64
		if err := conn.QueryRow(`SELECT kelas_id FROM siswa WHERE id = ?`, id).Scan(&k); err != nil {
			t.Fatal(err)
		}
		return k
	}

	for _, salah := range [][]master.PetaRombel{
		nil,
		{{AsalID: k7.ID, TujuanID: k7.ID}},
		{{AsalID: k7.ID, TujuanID: k8.ID}, {AsalID: k7.ID, TujuanID: k9.ID}},
		{{AsalID: k7.ID, TujuanID: 99999}},
		{{AsalID: 0, TujuanID: k8.ID}},
		{{AsalID: k9.ID, TujuanID: k8.ID, Lulus: true}},
		{{AsalID: k9.ID}},
	} {
		if _, err := l.PetakanRombel(ctx, adminID, salah); !errors.Is(err, master.ErrPetaRombelInput) {
			t.Fatalf("%v: ingin ErrPetaRombelInput, dapat %v", salah, err)
		}
	}

	// Sesi berjalan di kelas asal -> ditolak, tak ada yang pindah.
	resM, _ := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('MP-PR', 'Mapel PR')`)
	mapelID, _ := resM.LastInsertId()
	resU, _ := conn.Exec(`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		VALUES ('U', ?, ?, 60, '2026-12-10 08:00:00', '2026-12-10 10:00:00')`, mapelID, adminID)
	ujianID, _ := resU.LastInsertId()
	resS, err := conn.Exec(`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'sedang_ujian', 1)`, ujianID, s8)
	if err != nil {
		t.Fatalf("seed sesi: %v", err)
	}
	sesiID, _ := resS.LastInsertId()
	rantai := []master.PetaRombel{{AsalID: k7.ID, TujuanID: k8.ID}, {AsalID: k8.ID, TujuanID: k9.ID}}
	if _, err := l.PetakanRombel(ctx, adminID, rantai); !errors.Is(err, master.ErrPetaRombelSedangUjian) {
		t.Fatalf("sedang ujian: %v", err)
	}
	if kelasDari(s7) != k7.ID || kelasDari(s8) != k8.ID {
		t.Fatal("penolakan harus tanpa efek")
	}
	if _, err := conn.Exec(`UPDATE sesi_ujian SET status = 'selesai' WHERE id = ?`, sesiID); err != nil {
		t.Fatal(err)
	}

	n, err := l.PetakanRombel(ctx, adminID, rantai)
	if err != nil || n.Pindah != 2 || n.Lulus != 0 {
		t.Fatalf("petakan rantai: n=%+v err=%v", n, err)
	}
	if kelasDari(s7) != k8.ID || kelasDari(s8) != k9.ID || kelasDari(s9) != k9.ID {
		t.Fatalf("rantai salah: s7=%d s8=%d s9=%d", kelasDari(s7), kelasDari(s8), kelasDari(s9))
	}
	if kelasDari(nonaktif) != k8.ID {
		t.Fatal("siswa nonaktif tidak boleh ikut dipindah")
	}
	var a int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'siswa.peta_rombel'`).Scan(&a); err != nil || a != 1 {
		t.Fatalf("audit siswa.peta_rombel: %d %v", a, err)
	}
}

func TestPetakanRombel_LulusSebelumPindah(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_ta3", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	k8, _ := l.BuatKelas(ctx, adminID, "8A", 8)
	k9, _ := l.BuatKelas(ctx, adminID, "9A", 9)
	s8 := seedSiswaKelas(t, conn, "L8001", k8.ID)
	s9 := seedSiswaKelas(t, conn, "L9001", k9.ID)
	s9b := seedSiswaKelas(t, conn, "L9002", k9.ID)
	if _, err := conn.Exec(`INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES (REPEAT('a', 64), ?, NOW() + INTERVAL 1 HOUR)`, s9); err != nil {
		t.Fatalf("seed sesi login: %v", err)
	}

	if _, err := l.PetakanRombel(ctx, adminID, []master.PetaRombel{{AsalID: k8.ID, Lulus: true}}); !errors.Is(err, master.ErrSiswaLulusTingkat) {
		t.Fatalf("lulus kelas 8 harus ditolak: %v", err)
	}

	h, err := l.PetakanRombel(ctx, adminID, []master.PetaRombel{{AsalID: k9.ID, Lulus: true}, {AsalID: k8.ID, TujuanID: k9.ID}})
	if err != nil || h.Pindah != 1 || h.Lulus != 2 {
		t.Fatalf("lulus + pindah: %+v %v", h, err)
	}
	cek := func(id uint64) (kelas uint64, aktif, lulus bool) {
		if err := conn.QueryRow(`SELECT kelas_id, aktif, lulus_pada IS NOT NULL FROM siswa WHERE id = ?`, id).Scan(&kelas, &aktif, &lulus); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, id := range []uint64{s9, s9b} {
		if k, aktif, lulus := cek(id); k != k9.ID || aktif || !lulus {
			t.Fatalf("siswa 9A harus lulus di kelasnya: kelas=%d aktif=%v lulus=%v", k, aktif, lulus)
		}
	}
	if k, aktif, lulus := cek(s8); k != k9.ID || !aktif || lulus {
		t.Fatalf("siswa 8A harus pindah ke 9A tanpa ikut lulus: kelas=%d aktif=%v lulus=%v", k, aktif, lulus)
	}
	var sesi int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id = ?`, s9).Scan(&sesi); err != nil || sesi != 0 {
		t.Fatalf("sesi login lulusan harus dihapus: %d %v", sesi, err)
	}
}
