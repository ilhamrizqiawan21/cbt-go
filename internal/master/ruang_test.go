package master_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

type ruangFixture struct {
	conn    *sql.DB
	l       *master.Layanan
	admin   uint64
	kelas   map[int]uint64
	siswa   map[int][]uint64
	ctx     context.Context
	urutNIS int
}

// ruangBaru menyiapkan satu kelas per jenjang 7/8/9 dengan jumlah siswa aktif yang diminta.
func ruangBaru(t *testing.T, jumlah map[int]int) *ruangFixture {
	t.Helper()
	conn := testdb.Baru(t)
	f := &ruangFixture{conn: conn, l: master.BaruLayanan(conn), admin: seedPengguna(t, conn, "admin_ruang", "admin", true),
		kelas: map[int]uint64{}, siswa: map[int][]uint64{}, ctx: context.Background()}
	for _, tg := range []int{7, 8, 9} {
		k, err := f.l.BuatKelas(f.ctx, f.admin, fmt.Sprintf("%d-A", tg), tg)
		if err != nil {
			t.Fatal(err)
		}
		f.kelas[tg] = k.ID
		for i := 0; i < jumlah[tg]; i++ {
			f.tambahSiswa(t, tg)
		}
	}
	return f
}

func (f *ruangFixture) tambahSiswa(t *testing.T, tingkat int) uint64 {
	t.Helper()
	f.urutNIS++
	id := seedSiswaKelas(t, f.conn, fmt.Sprintf("R%04d", f.urutNIS), f.kelas[tingkat])
	f.siswa[tingkat] = append(f.siswa[tingkat], id)
	return id
}

func (f *ruangFixture) ruang(t *testing.T, nama string, bangku int) master.Ruang {
	t.Helper()
	r, err := f.l.BuatRuang(f.ctx, f.admin, nama, bangku, 0, 0)
	if err != nil {
		t.Fatalf("buat ruang %s: %v", nama, err)
	}
	return r
}

func (f *ruangFixture) jumlahAudit(t *testing.T, aksi string) int {
	t.Helper()
	var n int
	if err := f.conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, aksi).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRuang_CRUD(t *testing.T) {
	f := ruangBaru(t, nil)
	r := f.ruang(t, "  Ruang 1 ", 20)
	if r.Nama != "Ruang 1" || r.Kursi() != 40 {
		t.Fatalf("ruang %+v", r)
	}
	if _, err := f.l.BuatRuang(f.ctx, f.admin, "ruang 1", 10, 0, 0); !errors.Is(err, master.ErrNamaRuangDipakai) {
		t.Fatalf("nama dobel: %v", err)
	}
	for _, c := range []struct {
		nama   string
		bangku int
	}{{"", 10}, {"Ruang X", 0}, {"Ruang X", 101}} {
		if _, err := f.l.BuatRuang(f.ctx, f.admin, c.nama, c.bangku, 0, 0); !errors.Is(err, master.ErrInputRuang) {
			t.Fatalf("%+v: %v", c, err)
		}
	}
	f.ruang(t, "Ruang 10", 5)
	f.ruang(t, "Ruang 2", 5)
	if n, err := f.l.JumlahRuang(f.ctx); err != nil || n != 3 {
		t.Fatalf("jumlah ruang = %d, ingin 3, galat %v", n, err)
	}
	daftar, err := f.l.DaftarRuang(f.ctx)
	if err != nil || len(daftar) != 3 || daftar[0].Nama != "Ruang 1" || daftar[1].Nama != "Ruang 2" || daftar[2].Nama != "Ruang 10" {
		t.Fatalf("urutan nama alami: %+v %v", daftar, err)
	}
	if _, err := f.l.UbahRuang(f.ctx, f.admin, r.ID, "Lab Komputer", 18, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.UbahRuang(f.ctx, f.admin, 9999, "X", 5, 0, 0); !errors.Is(err, master.ErrRuangTidakAda) {
		t.Fatalf("ubah tak ada: %v", err)
	}
	if err := f.l.HapusRuang(f.ctx, f.admin, r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.AmbilRuang(f.ctx, r.ID); !errors.Is(err, master.ErrRuangTidakAda) {
		t.Fatalf("ruang terhapus masih ada: %v", err)
	}
	if f.jumlahAudit(t, "ruang.buat") != 3 || f.jumlahAudit(t, "ruang.ubah") != 1 || f.jumlahAudit(t, "ruang.hapus") != 1 {
		t.Fatal("audit ruang tidak lengkap")
	}
}

func TestRuang_TempatkanOtomatisCampurJenjang(t *testing.T) {
	f := ruangBaru(t, map[int]int{7: 12, 8: 10, 9: 14})
	nonaktif := f.tambahSiswa(t, 9)
	if _, err := f.conn.Exec(`UPDATE siswa SET aktif = FALSE WHERE id = ?`, nonaktif); err != nil {
		t.Fatal(err)
	}
	r1 := f.ruang(t, "Ruang 1", 10)
	r2 := f.ruang(t, "Ruang 2", 10)

	hasil, err := f.l.TempatkanOtomatis(f.ctx, f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if hasil.Siswa != 36 || hasil.Ruang != 2 || hasil.Sejenjang != 0 {
		t.Fatalf("hasil %+v", hasil)
	}
	for _, r := range []master.Ruang{r1, r2} {
		d, err := f.l.DenahRuang(f.ctx, r.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Bangku) != 10 {
			t.Fatalf("bangku %d", len(d.Bangku))
		}
		for _, b := range d.Bangku {
			if b.Sejenjang {
				t.Fatalf("%s bangku %d sejenjang: %+v %+v", r.Nama, b.Nomor, b.Kiri, b.Kanan)
			}
		}
	}
	ring, err := f.l.Ringkasan(f.ctx)
	if err != nil || ring.SiswaAktif != 36 || ring.Ditempatkan != 36 || len(ring.Belum) != 0 || ring.Kursi != 40 || ring.JumlahRuang != 2 {
		t.Fatalf("ringkasan %+v %v", ring, err)
	}
	daftar, _ := f.l.DaftarRuang(f.ctx)
	if daftar[0].Terisi+daftar[1].Terisi != 36 || len(daftar[0].Komposisi) < 2 {
		t.Fatalf("daftar %+v", daftar)
	}

	// Siswa baru belum punya kursi sampai penempatan diulang.
	baru := f.tambahSiswa(t, 8)
	ring, _ = f.l.Ringkasan(f.ctx)
	if len(ring.Belum) != 1 || ring.Belum[0].SiswaID != baru {
		t.Fatalf("belum ditempatkan %+v", ring.Belum)
	}
	if f.jumlahAudit(t, "ruang.tempatkan") != 1 {
		t.Fatal("audit penempatan")
	}
}

func TestRuang_TempatkanDitolak(t *testing.T) {
	f := ruangBaru(t, map[int]int{7: 3, 9: 3})
	f.ruang(t, "Ruang 1", 2)
	if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); !errors.Is(err, master.ErrKapasitasRuang) {
		t.Fatalf("kapasitas kurang: %v", err)
	}
	r := f.ruang(t, "Ruang 2", 5)
	if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); err != nil {
		t.Fatal(err)
	}

	// Sesi berjalan membekukan penempatan otomatis.
	res, err := f.conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('RU', 'Mapel Ruang')`)
	if err != nil {
		t.Fatal(err)
	}
	mapel, _ := res.LastInsertId()
	res, err = f.conn.Exec(`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai) VALUES ('U', ?, ?, 60, NOW(), NOW() + INTERVAL 1 HOUR)`, mapel, f.admin)
	if err != nil {
		t.Fatal(err)
	}
	ujian, _ := res.LastInsertId()
	if _, err := f.conn.Exec(`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'sedang_ujian', 1)`, ujian, f.siswa[7][0]); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); !errors.Is(err, master.ErrPenempatanSaatUjian) {
		t.Fatalf("saat ujian: %v", err)
	}

	// Mengurangi bangku di bawah kursi terisi ditolak; pindah manual tetap boleh.
	if err := f.l.PindahKursi(f.ctx, f.admin, f.siswa[9][0], r.ID, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.UbahRuang(f.ctx, f.admin, r.ID, "Ruang 2", 4, 0, 0); !errors.Is(err, master.ErrRuangTerisi) {
		t.Fatalf("perkecil ruang terisi: %v", err)
	}
	if _, err := f.l.UbahRuang(f.ctx, f.admin, r.ID, "Ruang 2", 5, 0, 0); err != nil {
		t.Fatalf("ubah tanpa memotong kursi terisi: %v", err)
	}
}

func TestRuang_PindahKursi(t *testing.T) {
	f := ruangBaru(t, map[int]int{7: 2, 8: 2})
	r := f.ruang(t, "Ruang 1", 3)
	if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); err != nil {
		t.Fatal(err)
	}
	kursiSiswa := func(id uint64) (uint64, int) {
		var rid uint64
		var k int
		if err := f.conn.QueryRow(`SELECT ruang_id, kursi FROM penempatan_ruang WHERE siswa_id = ?`, id).Scan(&rid, &k); err != nil {
			t.Fatalf("kursi siswa %d: %v", id, err)
		}
		return rid, k
	}
	a, b := f.siswa[7][0], f.siswa[8][0]
	_, ka := kursiSiswa(a)
	_, kb := kursiSiswa(b)

	// Tukar dua siswa yang sudah punya kursi.
	if err := f.l.PindahKursi(f.ctx, f.admin, a, r.ID, kb); err != nil {
		t.Fatal(err)
	}
	if _, k := kursiSiswa(a); k != kb {
		t.Fatalf("a di kursi %d, harap %d", k, kb)
	}
	if _, k := kursiSiswa(b); k != ka {
		t.Fatalf("b di kursi %d, harap %d", k, ka)
	}
	// Ke kursi kosong.
	if err := f.l.PindahKursi(f.ctx, f.admin, a, r.ID, 6); err != nil {
		t.Fatal(err)
	}
	if _, k := kursiSiswa(a); k != 6 {
		t.Fatalf("a di kursi %d, harap 6", k)
	}
	// Siswa baru tanpa kursi hanya boleh ke kursi kosong.
	baru := f.tambahSiswa(t, 9)
	if err := f.l.PindahKursi(f.ctx, f.admin, baru, r.ID, 6); !errors.Is(err, master.ErrKursiTerisi) {
		t.Fatalf("kursi terisi: %v", err)
	}
	if err := f.l.PindahKursi(f.ctx, f.admin, baru, r.ID, kb); err != nil {
		t.Fatalf("kursi bekas a kosong: %v", err)
	}
	if err := f.l.PindahKursi(f.ctx, f.admin, baru, r.ID, 7); !errors.Is(err, master.ErrKursiTidakSah) {
		t.Fatalf("kursi di luar ruang: %v", err)
	}
	if _, err := f.conn.Exec(`UPDATE siswa SET aktif = FALSE WHERE id = ?`, b); err != nil {
		t.Fatal(err)
	}
	if err := f.l.PindahKursi(f.ctx, f.admin, b, r.ID, 5); !errors.Is(err, master.ErrSiswaTidakAktifUji) {
		t.Fatalf("siswa nonaktif: %v", err)
	}
	if f.jumlahAudit(t, "ruang.pindah") != 3 {
		t.Fatal("audit pindah")
	}
	// Hapus ruang melepas semua kursinya.
	if err := f.l.HapusRuang(f.ctx, f.admin, r.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.conn.QueryRow(`SELECT COUNT(*) FROM penempatan_ruang`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("penempatan tersisa %d %v", n, err)
	}
}

func TestRuang_KosongkanKursi(t *testing.T) {
	f := ruangBaru(t, map[int]int{7: 2, 8: 2})
	f.ruang(t, "R1", 5)
	if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); err != nil {
		t.Fatal(err)
	}
	a := f.siswa[7][0]
	if err := f.l.LepasKursi(f.ctx, f.admin, a); err != nil {
		t.Fatal(err)
	}
	if err := f.l.LepasKursi(f.ctx, f.admin, a); !errors.Is(err, master.ErrSiswaTanpaKursi) {
		t.Fatalf("lepas dua kali: %v", err)
	}
	r, err := f.l.Ringkasan(f.ctx)
	if err != nil || r.Ditempatkan != 3 || len(r.Belum) != 1 || r.Belum[0].SiswaID != a {
		t.Fatalf("ringkasan %+v %v", r, err)
	}

	// Selama ada sesi berjalan, daftar ruang pengawas tidak boleh hilang seluruhnya.
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := f.conn.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	m := exec(`INSERT INTO mapel (kode, nama) VALUES ('KS', 'Kosong')`)
	u := exec(`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai) VALUES ('U', ?, ?, 60, NOW(), NOW() + INTERVAL 2 HOUR)`, m, f.admin)
	exec(`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'sedang_ujian', 1)`, u, a)
	if _, err := f.l.KosongkanPenempatan(f.ctx, f.admin); !errors.Is(err, master.ErrPenempatanSaatUjian) {
		t.Fatalf("saat ujian: %v", err)
	}
	exec(`UPDATE sesi_ujian SET status = 'selesai' WHERE ujian_id = ?`, u)
	if n, err := f.l.KosongkanPenempatan(f.ctx, f.admin); err != nil || n != 3 {
		t.Fatalf("kosongkan: %d %v", n, err)
	}
	if n := f.jumlahAudit(t, "ruang.lepas") + 10*f.jumlahAudit(t, "ruang.kosongkan"); n != 11 {
		t.Errorf("audit %d", n)
	}
}
