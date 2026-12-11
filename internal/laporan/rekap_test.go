package laporan_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

type fixture struct {
	c      *sql.DB
	guru   uint64
	ujian  uint64
	kelasA uint64
	kelasB uint64
	next   int
}

func exec(t *testing.T, c *sql.DB, q string, args ...any) uint64 {
	t.Helper()
	r, err := c.Exec(q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return uint64(id)
}

func fixtureBaru(t *testing.T, c *sql.DB) *fixture {
	t.Helper()
	f := &fixture{c: c}
	f.guru = exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-rekap','x','Guru Rekap','guru')")
	m := exec(t, c, "INSERT INTO mapel(kode,nama) VALUES ('MTK','Matematika')")
	exec(t, c, "INSERT INTO guru_mapel(pengguna_id,mapel_id) VALUES (?,?)", f.guru, m)
	f.kelasA = exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('X-A',10)")
	f.kelasB = exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('X-B',10)")
	f.ujian = exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('PTS Ganjil',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", m, f.guru)
	exec(t, c, "INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?),(?,?)", f.ujian, f.kelasA, f.ujian, f.kelasB)
	return f
}

func (f *fixture) siswa(t *testing.T, nama string, kelas uint64) uint64 {
	t.Helper()
	f.next++
	return exec(t, f.c, "INSERT INTO siswa(nis,nama,kelas_id,pin_hash) VALUES (?,?,?,'x')", fmt.Sprintf("%04d", f.next), nama, kelas)
}

func (f *fixture) sesi(t *testing.T, siswa uint64, status string) uint64 {
	t.Helper()
	return exec(t, f.c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,?,1)", f.ujian, siswa, status)
}

func (f *fixture) nilai(t *testing.T, sesi uint64, pg, essay string, akhir int, koreksi, cara string) {
	t.Helper()
	exec(t, f.c, "UPDATE sesi_ujian SET skor_otomatis=?,skor_essay=?,nilai_akhir=?,status_koreksi=?,cara_selesai=? WHERE id=?", pg, essay, akhir, koreksi, cara, sesi)
}

func layanan(c *sql.DB) *laporan.Layanan { return laporan.Baru(c, akses.Baru(c)) }

var admin = auth.Pelaku{ID: 999, Peran: auth.PeranAdmin}

func cariBaris(t *testing.T, r laporan.Rekap, nama string) laporan.BarisRekap {
	t.Helper()
	for _, b := range r.Baris {
		if b.Nama == nama {
			return b
		}
	}
	t.Fatalf("baris %q tidak ada", nama)
	return laporan.BarisRekap{}
}

func angka(p *int) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}

func TestRekap_Akses(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	l := layanan(c)
	ctx := context.Background()

	lain := exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-lain','x','Guru Lain','guru')")
	if _, err := l.Rekap(ctx, auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, f.ujian, 0); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru bukan pengampu: harap ErrTidakBerwenang, dapat %v", err)
	}
	if _, err := l.Rekap(ctx, auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}, f.ujian, 0); err != nil {
		t.Fatalf("guru pengampu: %v", err)
	}
	r, err := l.Rekap(ctx, admin, f.ujian, 0)
	if err != nil {
		t.Fatalf("admin: %v", err)
	}
	if r.Judul != "PTS Ganjil" || r.Mapel != "Matematika" || len(r.Kelas) != 2 || r.Kelas[0].Nama != "X-A" {
		t.Fatalf("kepala rekap salah: %+v", r)
	}
	if _, err := l.Rekap(ctx, admin, f.ujian+100, 0); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("ujian tidak ada: harap ErrTidakDitemukan, dapat %v", err)
	}
}

func TestRekap_StatusDanNilaiHanyaUntukSelesai(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)

	final := f.sesi(t, f.siswa(t, "Ahmad", f.kelasA), "selesai")
	f.nilai(t, final, "12.50", "4.00", 83, "final", "siswa")
	tunggu := f.sesi(t, f.siswa(t, "Budi", f.kelasA), "selesai")
	exec(t, c, "UPDATE sesi_ujian SET skor_otomatis='10.00',nilai_akhir=50,status_koreksi='menunggu_essay',cara_selesai='waktu_habis' WHERE id=?", tunggu)
	f.sesi(t, f.siswa(t, "Citra", f.kelasA), "sedang_ujian")
	kunci := f.sesi(t, f.siswa(t, "Dewi", f.kelasB), "keluar_paksa")
	exec(t, c, "UPDATE sesi_ujian SET skor_otomatis='9.00',nilai_akhir=40 WHERE id=?", kunci) // sisa data tidak boleh tampil
	f.siswa(t, "Eko", f.kelasB)
	nonaktif := f.siswa(t, "Fajar", f.kelasB)
	exec(t, c, "UPDATE siswa SET aktif=FALSE WHERE id=?", nonaktif)

	r, err := layanan(c).Rekap(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Baris) != 5 {
		t.Fatalf("harap 5 baris (siswa nonaktif tanpa sesi tidak ikut), dapat %d", len(r.Baris))
	}
	urut := []string{"Ahmad", "Budi", "Citra", "Dewi", "Eko"}
	for i, n := range urut {
		if r.Baris[i].Nama != n {
			t.Fatalf("urutan baris %d: harap %s, dapat %s", i, n, r.Baris[i].Nama)
		}
	}

	a := cariBaris(t, r, "Ahmad")
	if a.Status != laporan.StatusSelesai || angka(a.SkorPGSeratus) != "1250" || angka(a.SkorEssaySeratus) != "400" || angka(a.NilaiAkhir) != "83" || a.StatusKoreksi != "final" || a.CaraSelesai != "siswa" || a.Kelas != "X-A" || a.SesiID == nil {
		t.Fatalf("Ahmad salah: %+v pg=%s essay=%s akhir=%s", a, angka(a.SkorPGSeratus), angka(a.SkorEssaySeratus), angka(a.NilaiAkhir))
	}
	b := cariBaris(t, r, "Budi")
	if b.StatusKoreksi != "menunggu_essay" || angka(b.SkorEssaySeratus) != "nil" || angka(b.NilaiAkhir) != "50" || b.CaraSelesai != "waktu_habis" {
		t.Fatalf("Budi salah: %+v", b)
	}
	for _, n := range []string{"Citra", "Dewi", "Eko"} {
		x := cariBaris(t, r, n)
		if x.SkorPGSeratus != nil || x.SkorEssaySeratus != nil || x.NilaiAkhir != nil || x.StatusKoreksi != "" || x.CaraSelesai != "" {
			t.Fatalf("%s bukan selesai, nilai harus kosong: %+v", n, x)
		}
	}
	if cariBaris(t, r, "Citra").Status != laporan.StatusSedangUjian || cariBaris(t, r, "Dewi").Status != laporan.StatusKeluarPaksa {
		t.Fatal("status sesi salah")
	}
	if e := cariBaris(t, r, "Eko"); e.Status != laporan.StatusBelumIkut || e.SesiID != nil || e.Pelanggaran != 0 {
		t.Fatalf("Eko harus belum ikut: %+v", e)
	}
}

func TestRekap_SiswaPindahKelasTetapMuncul(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	luar := exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('XI-A',11)")
	s := f.siswa(t, "Gita", f.kelasA)
	f.sesi(t, s, "selesai")
	exec(t, c, "UPDATE siswa SET kelas_id=?, aktif=FALSE WHERE id=?", luar, s)

	r, err := layanan(c).Rekap(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if g := cariBaris(t, r, "Gita"); g.Kelas != "XI-A" || g.Status != laporan.StatusSelesai {
		t.Fatalf("siswa pindah kelas: %+v", g)
	}
}

func TestRekap_FilterKelas(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	f.sesi(t, f.siswa(t, "Hana", f.kelasA), "selesai")
	f.siswa(t, "Irfan", f.kelasB)
	l := layanan(c)

	r, err := l.Rekap(context.Background(), admin, f.ujian, f.kelasB)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Baris) != 1 || r.Baris[0].Nama != "Irfan" || r.KelasID != f.kelasB {
		t.Fatalf("filter X-B: %+v", r.Baris)
	}
	luar := exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('XII-A',12)")
	if _, err := l.Rekap(context.Background(), admin, f.ujian, luar); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("kelas di luar ujian: harap ErrTidakDitemukan, dapat %v", err)
	}
}

func TestRekap_PelanggaranTotalTermasukSebelumBukaKunci(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s := f.sesi(t, f.siswa(t, "Joko", f.kelasA), "sedang_ujian")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis,dicatat_pada) VALUES (?,'pindah_tab',NOW(3)-INTERVAL 10 MINUTE),(?,'blur',NOW(3)-INTERVAL 9 MINUTE)", s, s)
	exec(t, c, "INSERT INTO buka_kunci(sesi_id,oleh,alasan) VALUES (?,?,'uji')", s, f.guru)
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'copy_paste')", s)
	lain := f.sesi(t, f.siswa(t, "Kiki", f.kelasA), "selesai")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur')", lain)

	r, err := layanan(c).Rekap(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n := cariBaris(t, r, "Joko").Pelanggaran; n != 3 {
		t.Fatalf("Joko: harap 3 pelanggaran, dapat %d", n)
	}
	if n := cariBaris(t, r, "Kiki").Pelanggaran; n != 1 {
		t.Fatalf("Kiki: harap 1 pelanggaran, dapat %d", n)
	}
}

func TestRekap_StatementTetapTanpaNPlus1(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	f := fixtureBaru(t, c)
	l := layanan(c)
	ukur := func() int64 {
		return h.Ukur(func() {
			if _, err := l.Rekap(context.Background(), admin, f.ujian, 0); err != nil {
				t.Fatal(err)
			}
		})
	}
	s := f.sesi(t, f.siswa(t, "Siswa 0", f.kelasA), "selesai")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur')", s)
	satu := ukur()
	for i := 1; i < 50; i++ {
		s := f.sesi(t, f.siswa(t, fmt.Sprintf("Siswa %d", i), f.kelasB), "selesai")
		exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur')", s)
	}
	limapuluh := ukur()
	if satu != limapuluh {
		t.Fatalf("statement 1 siswa=%d, 50 siswa=%d: ada query per baris", satu, limapuluh)
	}
}

func TestRekapPelanggaranPerSiswaDanJenis(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s := f.sesi(t, f.siswa(t, "Joko", f.kelasA), "sedang_ujian")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id, jenis) VALUES (?,'blur'), (?,'blur'), (?,'copy_paste')", s, s, s)
	r, err := layanan(c).RekapPelanggaran(context.Background(), admin, f.ujian)
	if err != nil {
		t.Fatal(err)
	}
	if len(r) != 2 || r[0].Nama != "Joko" || r[0].Jenis != "blur" || r[0].Jumlah != 2 ||
		r[1].Jenis != "copy_paste" || r[1].Jumlah != 1 {
		t.Fatalf("rekap pelanggaran: %+v", r)
	}
}
