package master_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestAksiMassalSiswa_SemuaAksiAtomik(t *testing.T) {
	conn, hitung := testdb.BaruHitung(t)
	adminID := seedPengguna(t, conn, "admin_massal", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	k1, err := l.BuatKelas(ctx, adminID, "M1", 7)
	if err != nil {
		t.Fatalf("BuatKelas 1: %v", err)
	}
	k2, err := l.BuatKelas(ctx, adminID, "M2", 8)
	if err != nil {
		t.Fatalf("BuatKelas 2: %v", err)
	}
	s1, _, err := l.BuatSiswa(ctx, adminID, master.MasukanSiswa{NIS: "M-01", Nama: "Satu", KelasID: k1.ID, PIN: "111111"})
	if err != nil {
		t.Fatalf("BuatSiswa 1: %v", err)
	}
	s2, _, err := l.BuatSiswa(ctx, adminID, master.MasukanSiswa{NIS: "M-02", Nama: "Dua", KelasID: k1.ID, PIN: "222222"})
	if err != nil {
		t.Fatalf("BuatSiswa 2: %v", err)
	}

	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID, s2.ID}, master.AksiSiswaNonaktifkan, 0); err != nil {
		t.Fatalf("nonaktifkan: %v", err)
	}
	var aktif int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa WHERE id IN (?,?) AND aktif=1`, s1.ID, s2.ID).Scan(&aktif); err != nil {
		t.Fatalf("cek nonaktif: %v", err)
	}
	if aktif != 0 {
		t.Fatalf("siswa masih aktif: %d", aktif)
	}
	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID, s2.ID}, master.AksiSiswaAktifkan, 0); err != nil {
		t.Fatalf("aktifkan: %v", err)
	}

	if _, err := conn.Exec(`INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES (?, ?, NOW() + INTERVAL 1 HOUR), (?, ?, NOW() + INTERVAL 1 HOUR)`, "massal-token-1", s1.ID, "massal-token-2", s2.ID); err != nil {
		t.Fatalf("seed sesi login: %v", err)
	}
	awal := hitung.Jumlah()
	hasil, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s2.ID, s1.ID}, master.AksiSiswaResetPIN, 0)
	if err != nil {
		t.Fatalf("reset PIN: %v", err)
	}
	if got := hitung.Jumlah() - awal; got != 4 {
		t.Fatalf("statement reset PIN=%d, harap 4 (tanpa N+1)", got)
	}
	if len(hasil.Siswa) != 2 {
		t.Fatalf("hasil PIN=%d, harap 2", len(hasil.Siswa))
	}
	for _, s := range hasil.Siswa {
		var hash string
		if err := conn.QueryRow(`SELECT pin_hash FROM siswa WHERE id=?`, s.ID).Scan(&hash); err != nil {
			t.Fatalf("baca hash %d: %v", s.ID, err)
		}
		if cocok, err := auth.Cocok(hash, s.PIN); err != nil || !cocok {
			t.Fatalf("PIN %d tidak cocok: %v %v", s.ID, cocok, err)
		}
	}
	var sesi int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id IN (?,?)`, s1.ID, s2.ID).Scan(&sesi); err != nil {
		t.Fatalf("cek sesi login: %v", err)
	}
	if sesi != 0 {
		t.Fatalf("sesi login tidak dihapus: %d", sesi)
	}

	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID}, master.AksiSiswaPindahKelas, k2.ID); err != nil {
		t.Fatalf("pindah kelas: %v", err)
	}
	var kelasID uint64
	if err := conn.QueryRow(`SELECT kelas_id FROM siswa WHERE id=?`, s1.ID).Scan(&kelasID); err != nil || kelasID != k2.ID {
		t.Fatalf("kelas siswa=%d err=%v, harap %d", kelasID, err, k2.ID)
	}
	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID}, master.AksiSiswaPindahKelas, 999999999); !errors.Is(err, master.ErrKelasTidakAda) {
		t.Fatalf("kelas tujuan asing err=%v, harap ErrKelasTidakAda", err)
	}
	var sebelumRollback bool
	if err := conn.QueryRow(`SELECT aktif FROM siswa WHERE id=?`, s1.ID).Scan(&sebelumRollback); err != nil || !sebelumRollback {
		t.Fatalf("siswa awal rollback aktif=%v err=%v", sebelumRollback, err)
	}
	if _, err := l.AksiMassalSiswa(ctx, 999999999, []uint64{s1.ID}, master.AksiSiswaNonaktifkan, 0); err == nil {
		t.Fatal("audit dengan pelaku asing harus gagal")
	}
	var sesudahRollback bool
	if err := conn.QueryRow(`SELECT aktif FROM siswa WHERE id=?`, s1.ID).Scan(&sesudahRollback); err != nil || !sesudahRollback {
		t.Fatalf("mutasi tidak di-rollback: aktif=%v err=%v", sesudahRollback, err)
	}

	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID, 999999999}, master.AksiSiswaNonaktifkan, 0); !errors.Is(err, master.ErrSiswaTidakAda) {
		t.Fatalf("ID asing err=%v, harap ErrSiswaTidakAda", err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa WHERE id=? AND aktif=1`, s1.ID).Scan(&aktif); err != nil || aktif != 1 {
		t.Fatalf("ID asing mengubah siswa: aktif=%d err=%v", aktif, err)
	}
	if _, err := l.AksiMassalSiswa(ctx, adminID, make([]uint64, 51), master.AksiSiswaAktifkan, 0); !errors.Is(err, master.ErrAksiMassalBatas) {
		t.Fatalf("batas 50 err=%v, harap ErrAksiMassalBatas", err)
	}

	res, err := conn.Exec(`INSERT INTO mapel (kode,nama) VALUES ('MASSAL','Massal')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapelID, _ := res.LastInsertId()
	res, err = conn.Exec(`INSERT INTO ujian (judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Massal',?,?,60,?,?)`, mapelID, adminID, "2026-12-10 08:00:00", "2026-12-10 10:00:00")
	if err != nil {
		t.Fatalf("seed ujian: %v", err)
	}
	ujianID, _ := res.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO sesi_ujian (ujian_id,siswa_id,status,seed_acak) VALUES (?,?, 'sedang_ujian', 1)`, ujianID, s2.ID); err != nil {
		t.Fatalf("seed sesi ujian: %v", err)
	}
	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID, s2.ID}, master.AksiSiswaNonaktifkan, 0); !errors.Is(err, master.ErrSiswaMassalSedangUjian) || !strings.Contains(err.Error(), "Dua") {
		t.Fatalf("nonaktif saat ujian err=%v, harap konflik dengan nama", err)
	}
	if _, err := conn.Exec(`DELETE FROM sesi_ujian WHERE ujian_id=? AND siswa_id=?`, ujianID, s2.ID); err != nil {
		t.Fatalf("hapus sesi sedang ujian: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO sesi_ujian (ujian_id,siswa_id,status,seed_acak) VALUES (?,?, 'keluar_paksa', 1)`, ujianID, s2.ID); err != nil {
		t.Fatalf("seed sesi keluar paksa: %v", err)
	}
	if _, err := l.AksiMassalSiswa(ctx, adminID, []uint64{s1.ID, s2.ID}, master.AksiSiswaNonaktifkan, 0); !errors.Is(err, master.ErrSiswaMassalSedangUjian) || !strings.Contains(err.Error(), "Dua") {
		t.Fatalf("nonaktif saat keluar paksa err=%v, harap konflik dengan nama", err)
	}

	var auditCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi=?`, "siswa.massal").Scan(&auditCount); err != nil {
		t.Fatalf("cek audit: %v", err)
	}
	if auditCount != 4 {
		t.Fatalf("jumlah audit=%d, harap 4 aksi sukses", auditCount)
	}
}

func TestAksiMassalSiswa_LuluskanKelasSembilan(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_lulus", "admin", true)
	l := master.BaruLayanan(conn)
	var siswa []uint64
	for _, tingkat := range []int{9, 8} {
		nama := map[int]string{9: "IX", 8: "VIII"}[tingkat]
		kelas, err := l.BuatKelas(ctx, admin, nama, tingkat)
		if err != nil {
			t.Fatal(err)
		}
		s, _, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: nama, Nama: nama, KelasID: kelas.ID, PIN: "111111"})
		if err != nil {
			t.Fatal(err)
		}
		siswa = append(siswa, s.ID)
	}
	if _, err := conn.Exec("INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES (?, ?, NOW() + INTERVAL 1 HOUR)", "token-lulus", siswa[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := l.AksiMassalSiswa(ctx, admin, siswa, master.AksiSiswaLuluskan, 0); !errors.Is(err, master.ErrSiswaLulusTingkat) {
		t.Fatalf("pilihan lintas tingkat: %v", err)
	}
	var aktif bool
	if err := conn.QueryRow("SELECT aktif FROM siswa WHERE id = ?", siswa[0]).Scan(&aktif); err != nil || !aktif {
		t.Fatalf("siswa berubah setelah pilihan ditolak: aktif=%v err=%v", aktif, err)
	}
	if _, err := l.AksiMassalSiswa(ctx, admin, siswa[:1], master.AksiSiswaLuluskan, 0); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow("SELECT aktif FROM siswa WHERE id = ?", siswa[0]).Scan(&aktif); err != nil || aktif {
		t.Fatalf("siswa masih aktif: aktif=%v err=%v", aktif, err)
	}
	var sesi int
	if err := conn.QueryRow("SELECT COUNT(*) FROM sesi_login WHERE siswa_id = ?", siswa[0]).Scan(&sesi); err != nil || sesi != 0 {
		t.Fatalf("sesi login belum dicabut: sesi=%d err=%v", sesi, err)
	}
}
