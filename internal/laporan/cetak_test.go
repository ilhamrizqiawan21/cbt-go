package laporan_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

func TestLeger_MatriksDanRata(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	exec(t, c, "UPDATE mapel SET kkm=75")
	m2 := exec(t, c, "INSERT INTO mapel(kode,nama,kkm) VALUES ('BIN','Bahasa Indonesia',70)")
	u2 := exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai,jenis) VALUES ('PAS',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR,'PAS')", m2, f.guru)
	exec(t, c, "INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?)", u2, f.kelasA)
	a := f.siswa(t, "Ayu", f.kelasA)
	b := f.siswa(t, "Budi", f.kelasA)
	f.siswa(t, "Citra B", f.kelasB)
	sa := f.sesi(t, a, "selesai")
	f.nilai(t, sa, "70", "0", 70, "final", "siswa")
	exec(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak,nilai_akhir) VALUES (?,?,'selesai',1,81)", u2, a)
	f.sesi(t, b, "sedang_ujian")

	l := layanan(c)
	got, err := l.Leger(context.Background(), admin, laporan.FilterLeger{KelasID: f.kelasA})
	if err != nil || len(got.Kolom) != 2 || len(got.Baris) != 2 || got.Kelas != "X-A" {
		t.Fatalf("got %+v err %v", got, err)
	}
	ayu, budi := got.Baris[0], got.Baris[1]
	if ayu.Nama != "Ayu" || ayu.Rata == nil || *ayu.Rata != 75.5 || *ayu.Nilai[f.ujian] != 70 || *ayu.Nilai[u2] != 81 {
		t.Fatalf("ayu %+v", ayu)
	}
	if budi.Rata != nil || len(budi.Nilai) != 0 {
		t.Fatalf("budi belum selesai tidak boleh bernilai: %+v", budi)
	}
	if got.Kolom[0].KKM != 75 || got.Kolom[1].KKM != 70 {
		t.Fatalf("kkm %+v", got.Kolom)
	}
	// Filter jenis.
	pas, err := l.Leger(context.Background(), admin, laporan.FilterLeger{KelasID: f.kelasA, Jenis: "PAS"})
	if err != nil || len(pas.Kolom) != 1 || pas.Kolom[0].UjianID != u2 {
		t.Fatalf("pas %+v err %v", pas, err)
	}
	// Tanpa ujian yang cocok: daftar siswa tetap tampil tanpa kolom nilai (QA-07).
	kosong, err := l.Leger(context.Background(), admin, laporan.FilterLeger{KelasID: f.kelasA, Jenis: "PTS"})
	if err != nil || len(kosong.Kolom) != 0 || len(kosong.Baris) != 2 {
		t.Fatalf("leger tanpa ujian %+v err %v", kosong, err)
	}
	// Guru yang tidak mengampu mapel kedua hanya melihat ujian mapelnya.
	g, err := l.Leger(context.Background(), auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}, laporan.FilterLeger{KelasID: f.kelasA})
	if err != nil || len(g.Kolom) != 1 || g.Kolom[0].UjianID != f.ujian {
		t.Fatalf("guru %+v err %v", g, err)
	}
	if _, err := l.Leger(context.Background(), admin, laporan.FilterLeger{KelasID: 999999}); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("kelas tak ada: %v", err)
	}
	if _, err := l.Leger(context.Background(), admin, laporan.FilterLeger{}); !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("tanpa kelas: %v", err)
	}
}

func TestRekapUjian_StatusDanMenungguEssay(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	a, b := f.siswa(t, "Ayu", f.kelasA), f.siswa(t, "Eka", f.kelasB)
	f.nilai(t, f.sesi(t, a, "selesai"), "80", "0", 80, "final", "siswa")
	f.nilai(t, f.sesi(t, b, "selesai"), "50", "0", 50, "menunggu_essay", "siswa")
	l := layanan(c)
	semua, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{})
	if err != nil || len(semua) != 1 || semua[0].MenungguEssay != 1 || semua[0].Status != "berlangsung" {
		t.Fatalf("semua: %+v %v", semua, err)
	}
	kelasA, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{KelasID: f.kelasA})
	if err != nil || len(kelasA) != 1 || kelasA[0].MenungguEssay != 0 {
		t.Fatalf("kelas A: %+v %v", kelasA, err)
	}
}

func TestRekapUjian(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	exec(t, c, "UPDATE mapel SET kkm=75")
	a, b, d := f.siswa(t, "Ayu", f.kelasA), f.siswa(t, "Budi", f.kelasA), f.siswa(t, "Dani", f.kelasB)
	f.nilai(t, f.sesi(t, a, "selesai"), "80", "0", 80, "final", "siswa")
	f.nilai(t, f.sesi(t, b, "selesai"), "60", "0", 61, "final", "siswa")
	f.sesi(t, d, "sedang_ujian")
	var hari time.Time
	if err := c.QueryRow("SELECT CURDATE()").Scan(&hari); err != nil {
		t.Fatal(err)
	}
	l := layanan(c)
	got, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{Dari: hari, Sampai: hari})
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v err %v", got, err)
	}
	r := got[0]
	if r.Peserta != 3 || r.Selesai != 2 || r.Rata == nil || *r.Rata != 70.5 || *r.Terendah != 61 || *r.Tertinggi != 80 || r.Tuntas != 1 || r.KKM != 75 {
		t.Fatalf("r %+v", r)
	}
	kosong, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{Dari: hari.AddDate(0, 0, 2), Sampai: hari.AddDate(0, 0, 3)})
	if err != nil || len(kosong) != 0 {
		t.Fatalf("kosong %+v %v", kosong, err)
	}
	if _, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{Dari: hari, Sampai: hari.AddDate(0, 0, -1)}); !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("terbalik: %v", err)
	}
	// Tanpa filter: semua ujian. Filter kelas: peserta dan nilai hanya kelas itu.
	semua, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{})
	if err != nil || len(semua) != 1 {
		t.Fatalf("tanpa filter %+v %v", semua, err)
	}
	perKelas, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{KelasID: f.kelasA})
	if err != nil || len(perKelas) != 1 || perKelas[0].Peserta != 2 || perKelas[0].Selesai != 2 {
		t.Fatalf("kelas A %+v %v", perKelas, err)
	}
	kelasB, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{KelasID: f.kelasB})
	if err != nil || len(kelasB) != 1 || kelasB[0].Peserta != 1 || kelasB[0].Selesai != 0 || kelasB[0].Rata != nil {
		t.Fatalf("kelas B %+v %v", kelasB, err)
	}
	kelasLain := exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('X-Z',10)")
	if g, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{KelasID: kelasLain}); err != nil || len(g) != 0 {
		t.Fatalf("kelas non-peserta %+v %v", g, err)
	}
	if g, err := l.RekapUjian(context.Background(), admin, laporan.FilterRekapUjian{Jenis: "PAT"}); err != nil || len(g) != 0 {
		t.Fatalf("jenis lain %+v %v", g, err)
	}
	lain := exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-lain','x','Lain','guru')")
	if g, err := l.RekapUjian(context.Background(), auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, laporan.FilterRekapUjian{Dari: hari, Sampai: hari}); err != nil || len(g) != 0 {
		t.Fatalf("guru tanpa mapel: %+v %v", g, err)
	}
}

func TestBeritaAcara(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	a, b, d, e := f.siswa(t, "Ayu", f.kelasA), f.siswa(t, "Budi", f.kelasA), f.siswa(t, "Citra", f.kelasA), f.siswa(t, "Dani", f.kelasB)
	sa := f.sesi(t, a, "selesai")
	sb := f.sesi(t, b, "keluar_paksa")
	f.sesi(t, e, "belum_mulai")
	_ = d
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur'),(?,'blur'),(?,'tab')", sb, sb, sa)
	l := layanan(c)
	got, err := l.BeritaAcara(context.Background(), admin, f.ujian, 0, 0)
	if err != nil || got.Peserta != 4 || got.Hadir != 2 || got.TidakHadir != 2 || got.SesiSelesai != 1 || got.Terkunci != 1 || got.Pelanggaran != 3 || len(got.Bermasalah) != 2 || got.Bermasalah[0].Nama != "Budi" || got.Mapel != "Matematika" {
		t.Fatalf("got %+v err %v", got, err)
	}
	// PW-04b: per ruang hanya menghitung peserta ujian yang duduk di ruang itu.
	r1 := exec(t, c, "INSERT INTO ruang(nama,jumlah_bangku) VALUES ('Ruang 1',10)")
	r2 := exec(t, c, "INSERT INTO ruang(nama,jumlah_bangku) VALUES ('Ruang 2',10)")
	exec(t, c, "INSERT INTO penempatan_ruang(siswa_id,ruang_id,kursi) VALUES (?,?,1),(?,?,2),(?,?,1),(?,?,2)", a, r1, d, r1, b, r2, e, r2)
	perRuang, err := l.BeritaAcara(context.Background(), admin, f.ujian, 0, r1)
	if err != nil || perRuang.Peserta != 2 || perRuang.Hadir != 1 || perRuang.TidakHadir != 1 || perRuang.SesiSelesai != 1 || perRuang.Terkunci != 0 || perRuang.Pelanggaran != 1 {
		t.Fatalf("ruang 1 %+v err %v", perRuang, err)
	}
	perRuang, err = l.BeritaAcara(context.Background(), admin, f.ujian, 0, r2)
	if err != nil || perRuang.Peserta != 2 || perRuang.Hadir != 1 || perRuang.Terkunci != 1 || len(perRuang.Bermasalah) != 1 || perRuang.Bermasalah[0].Nama != "Budi" {
		t.Fatalf("ruang 2 %+v err %v", perRuang, err)
	}
	if _, err := l.BeritaAcara(context.Background(), admin, f.ujian, 0, 999); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("ruang tidak ada: %v", err)
	}
	perKelas, err := l.BeritaAcara(context.Background(), admin, f.ujian, f.kelasB, 0)
	if err != nil || perKelas.Peserta != 1 || perKelas.Hadir != 0 || perKelas.TidakHadir != 1 {
		t.Fatalf("kelas B %+v err %v", perKelas, err)
	}
	kelasLain := exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('X-Z',10)")
	if _, err := l.BeritaAcara(context.Background(), admin, f.ujian, kelasLain, 0); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("kelas bukan peserta: %v", err)
	}
	lain := exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-lain2','x','Lain','guru')")
	if _, err := l.BeritaAcara(context.Background(), auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, f.ujian, 0, 0); err == nil {
		t.Fatal("guru bukan pengampu harus ditolak")
	}
}
