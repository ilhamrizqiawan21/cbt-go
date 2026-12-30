package master_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

// [DB] G-150: kelas beserta siswa bisa dihapus bila belum pernah ujian, wajib ketik nama kelas.
func TestHapusKelasBesertaSiswa(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_g150", "admin", true)
	guru := seedPengguna(t, conn, "guru_g150", "guru", true)
	l := master.BaruLayanan(conn)
	jalankan := func(q string, args ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := r.LastInsertId()
		return uint64(id)
	}
	hitung := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := conn.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	buatKelas := func(nama string, nisAwal string, jumlah int) uint64 {
		t.Helper()
		k, err := l.BuatKelas(ctx, admin, nama, 7)
		if err != nil {
			t.Fatal(err)
		}
		for i := range jumlah {
			if _, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: nisAwal + string(rune('a'+i)), Nama: "S", KelasID: k.ID}); err != nil {
				t.Fatal(err)
			}
		}
		return k.ID
	}
	mapel, err := l.Buat(ctx, admin, "G150", "Mapel G150")
	if err != nil {
		t.Fatal(err)
	}
	ujian := jalankan(`INSERT INTO ujian (judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('U',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)`, mapel.ID, guru)
	jalankan(`INSERT INTO guru_mapel (pengguna_id,mapel_id) VALUES (?,?)`, guru, mapel.ID)

	bersih := buatKelas("VII-A", "BR-", 2)
	jalankan(`INSERT INTO ujian_kelas (ujian_id,kelas_id) VALUES (?,?)`, ujian, bersih)
	jalankan(`INSERT INTO guru_mapel_kelas (pengguna_id,mapel_id,kelas_id) VALUES (?,?,?)`, guru, mapel.ID, bersih)

	t.Run("nama salah ditolak, data utuh", func(t *testing.T) {
		for _, salah := range []string{"", "vii-a", "VII-B"} {
			if err := l.HapusKelasBesertaSiswa(ctx, admin, bersih, salah); !errors.Is(err, master.ErrKonfirmasiNamaKelas) {
				t.Fatalf("konfirmasi %q: err=%v, harap ErrKonfirmasiNamaKelas", salah, err)
			}
		}
		if n := hitung(`SELECT COUNT(*) FROM siswa WHERE kelas_id=?`, bersih); n != 2 {
			t.Fatalf("siswa tersisa=%d, harap 2", n)
		}
	})

	t.Run("siswa pernah ujian ditolak", func(t *testing.T) {
		pernah := buatKelas("VII-B", "PU-", 2)
		var siswaID uint64
		if err := conn.QueryRow(`SELECT id FROM siswa WHERE kelas_id=? LIMIT 1`, pernah).Scan(&siswaID); err != nil {
			t.Fatal(err)
		}
		jalankan(`INSERT INTO sesi_ujian (ujian_id,siswa_id,status,seed_acak) VALUES (?,?,'selesai',1)`, ujian, siswaID)
		err := l.HapusKelasBesertaSiswa(ctx, admin, pernah, "VII-B")
		if !errors.Is(err, master.ErrSiswaKelasPernahUjian) || !errors.Is(err, master.ErrKelasDipakai) {
			t.Fatalf("err=%v, harap ErrSiswaKelasPernahUjian", err)
		}
		if n := hitung(`SELECT COUNT(*) FROM siswa WHERE kelas_id=?`, pernah); n != 2 {
			t.Fatalf("siswa tersisa=%d, harap 2", n)
		}
	})

	t.Run("riwayat peserta ditolak", func(t *testing.T) {
		riwayat := buatKelas("VII-C", "RW-", 1)
		var siswaID uint64
		if err := conn.QueryRow(`SELECT id FROM siswa WHERE kelas_id=?`, riwayat).Scan(&siswaID); err != nil {
			t.Fatal(err)
		}
		jalankan(`INSERT INTO riwayat_peserta_ujian (ujian_id,siswa_id,kelas_id) VALUES (?,?,?)`, ujian, siswaID, riwayat)
		if err := l.HapusKelasBesertaSiswa(ctx, admin, riwayat, "VII-C"); !errors.Is(err, master.ErrSiswaKelasPernahUjian) {
			t.Fatalf("err=%v, harap ErrSiswaKelasPernahUjian", err)
		}
	})

	t.Run("kelas tanpa riwayat terhapus beserta siswa", func(t *testing.T) {
		if err := l.HapusKelasBesertaSiswa(ctx, admin, bersih, "  VII-A "); err != nil {
			t.Fatalf("hapus: %v", err)
		}
		for q, harap := range map[string]int{
			`SELECT COUNT(*) FROM kelas WHERE id=?`:                  0,
			`SELECT COUNT(*) FROM siswa WHERE kelas_id=?`:            0,
			`SELECT COUNT(*) FROM ujian_kelas WHERE kelas_id=?`:      0,
			`SELECT COUNT(*) FROM guru_mapel_kelas WHERE kelas_id=?`: 0,
		} {
			if n := hitung(q, bersih); n != harap {
				t.Errorf("%s = %d, harap %d", q, n, harap)
			}
		}
		if n := hitung(`SELECT COUNT(*) FROM ujian WHERE id=?`, ujian); n != 1 {
			t.Errorf("ujian ikut terhapus")
		}
		if n := hitung(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi='kelas.hapus' AND objek_id=? AND JSON_EXTRACT(detail, '$.jumlah_siswa') = 2`, bersih); n != 1 {
			t.Errorf("audit hapus kelas beserta siswa=%d, harap 1", n)
		}
	})

	t.Run("kelas kosong tetap bisa dihapus", func(t *testing.T) {
		kosong := buatKelas("VII-D", "KS-", 0)
		if err := l.HapusKelasBesertaSiswa(ctx, admin, kosong, "VII-D"); err != nil {
			t.Fatalf("hapus kosong: %v", err)
		}
	})
}
