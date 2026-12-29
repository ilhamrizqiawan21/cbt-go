package laporan_test

import (
	"context"
	"testing"
	"time"

	"cbt-go/internal/laporan"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

func TestDasbor_BatasOnlineSamaDenganMonitor(t *testing.T) {
	if want := int(3 * sesi.JedaDetak / time.Second); laporan.DetikOnline != want {
		t.Fatalf("DetikOnline=%d, monitor memakai %d", laporan.DetikOnline, want)
	}
}

func TestDasbor_StatusUjian(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	l := layanan(c)
	ctx := context.Background()

	// Kelas A: 3 aktif + 1 nonaktif tanpa sesi; kelas B: 2 aktif. Peserta = 5.
	sA := f.siswa(t, "A1", f.kelasA)
	sB := f.siswa(t, "A2", f.kelasA)
	sC := f.siswa(t, "A3", f.kelasA)
	non := f.siswa(t, "A4", f.kelasA)
	exec(t, c, "UPDATE siswa SET aktif=FALSE WHERE id=?", non)
	sD := f.siswa(t, "B1", f.kelasB)
	f.siswa(t, "B2", f.kelasB)

	jalan := f.sesi(t, sA, "sedang_ujian")
	exec(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW() WHERE id=?", jalan)
	diam := f.sesi(t, sB, "sedang_ujian")
	exec(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 10 MINUTE WHERE id=?", diam)
	kunci := f.sesi(t, sC, "keluar_paksa")
	exec(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW() WHERE id=?", kunci)
	selesai := f.sesi(t, sD, "selesai")
	f.nilai(t, selesai, "10.00", "0", 80, "menunggu_essay", "siswa")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur'),(?,'blur'),(?,'blur')", kunci, kunci, jalan)

	// Soal 2 buah; ujian kedua tanpa soal dan tanpa kelas.
	exec(t, c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan) VALUES (?,1,'pg','a'),(?,2,'essay_kertas','b')", f.ujian, f.ujian)
	kosong := exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) SELECT 'Kosong',mapel_id,guru_id,60,NOW(),NOW()+INTERVAL 1 HOUR FROM ujian WHERE id=?", f.ujian)

	hasil, err := l.StatusUjian(ctx, []uint64{f.ujian, kosong, 987654})
	if err != nil {
		t.Fatal(err)
	}
	s := hasil[f.ujian]
	harap := laporan.StatusUjian{
		Peserta: 5, BelumMulai: 1, Mengerjakan: 2, Terkunci: 1, Selesai: 1, Online: 2, Putus: 1,
		MenungguEssay: 1, Pelanggaran: 3, JumlahSoal: 2, JumlahKelas: 2, NamaKelas: "X-A, X-B", RataNilai: 80, AdaNilai: true,
	}
	if s != harap {
		t.Fatalf("status ujian:\n dapat %+v\n harap %+v", s, harap)
	}
	// Siswa terkunci yang berhenti mengirim detak tidak dihitung dua kali.
	exec(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 10 MINUTE WHERE id=?", kunci)
	ulang, err := l.StatusUjian(ctx, []uint64{f.ujian})
	if err != nil || ulang[f.ujian].Putus != 1 || ulang[f.ujian].Online != 1 {
		t.Fatalf("sesi terkunci tanpa detak: %+v %v", ulang, err)
	}
	if k := hasil[kosong]; k != (laporan.StatusUjian{}) {
		t.Fatalf("ujian tanpa soal/kelas harus nol: %+v", k)
	}
	if _, ada := hasil[987654]; ada {
		t.Fatal("ujian yang tidak ada tidak boleh muncul")
	}

	if h, err := l.StatusUjian(ctx, nil); err != nil || len(h) != 0 {
		t.Fatalf("daftar kosong: %v %v", h, err)
	}
}

func TestDasbor_StatusKelas(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	l := layanan(c)

	// X-A: 3 aktif (1 selesai, 1 mengerjakan, 1 belum) + 1 nonaktif tanpa sesi; X-B: 2 aktif (1 terkunci).
	f.sesi(t, f.siswa(t, "A1", f.kelasA), "selesai")
	f.sesi(t, f.siswa(t, "A2", f.kelasA), "sedang_ujian")
	f.siswa(t, "A3", f.kelasA)
	non := f.siswa(t, "A4", f.kelasA)
	exec(t, c, "UPDATE siswa SET aktif=FALSE WHERE id=?", non)
	f.sesi(t, f.siswa(t, "B1", f.kelasB), "keluar_paksa")
	f.siswa(t, "B2", f.kelasB)

	hasil, err := l.StatusKelas(context.Background(), []uint64{f.ujian, 987654})
	if err != nil {
		t.Fatal(err)
	}
	harap := []laporan.StatusKelas{
		{KelasID: f.kelasA, NamaKelas: "X-A", Peserta: 3, Selesai: 1, Mengerjakan: 1, BelumMulai: 1},
		{KelasID: f.kelasB, NamaKelas: "X-B", Peserta: 2, Terkunci: 1, BelumMulai: 1},
	}
	dapat := hasil[f.ujian]
	if len(dapat) != len(harap) {
		t.Fatalf("jumlah kelas: dapat %+v", dapat)
	}
	for i := range harap {
		if dapat[i] != harap[i] {
			t.Fatalf("kelas %d:\n dapat %+v\n harap %+v", i, dapat[i], harap[i])
		}
	}
	if _, ada := hasil[987654]; ada {
		t.Fatal("ujian yang tidak ada tidak boleh muncul")
	}
	if h, err := l.StatusKelas(context.Background(), nil); err != nil || len(h) != 0 {
		t.Fatalf("daftar kosong: %v %v", h, err)
	}
}

func TestDasbor_RataNilaiHanyaSelesai(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	a := f.sesi(t, f.siswa(t, "A", f.kelasA), "selesai")
	f.nilai(t, a, "1", "0", 70, "final", "siswa")
	b := f.sesi(t, f.siswa(t, "B", f.kelasA), "selesai")
	f.nilai(t, b, "1", "0", 85, "final", "siswa")
	k := f.sesi(t, f.siswa(t, "C", f.kelasA), "keluar_paksa")
	exec(t, c, "UPDATE sesi_ujian SET nilai_akhir=10 WHERE id=?", k)

	hasil, err := layanan(c).StatusUjian(context.Background(), []uint64{f.ujian})
	if err != nil {
		t.Fatal(err)
	}
	if s := hasil[f.ujian]; !s.AdaNilai || s.RataNilai != 78 {
		t.Fatalf("rata nilai selesai (70+85)/2 dibulatkan = 78: %+v", s)
	}
}

func TestDasbor_AktivitasTerbaru(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	exec(t, c, "INSERT INTO log_aktivitas(pengguna_id,aksi,objek,objek_id,dibuat_pada) VALUES (?,'ujian.buat','ujian',?,NOW()-INTERVAL 3 MINUTE)", f.guru, f.ujian)
	exec(t, c, "INSERT INTO log_aktivitas(pengguna_id,aksi,dibuat_pada) VALUES (?,'pengguna.masuk',NOW()-INTERVAL 1 MINUTE)", f.guru)
	exec(t, c, "INSERT INTO log_aktivitas(pengguna_id,aksi,objek,dibuat_pada) VALUES (NULL,'siswa.impor','siswa',NOW()-INTERVAL 2 MINUTE)")
	exec(t, c, "INSERT INTO log_aktivitas(pengguna_id,aksi,dibuat_pada) VALUES (?,'kelas.buat',NOW()-INTERVAL 1 DAY)", f.guru)

	daftar, err := layanan(c).AktivitasTerbaru(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(daftar) != 2 {
		t.Fatalf("harap 2 entri (batas), dapat %d: %+v", len(daftar), daftar)
	}
	// pengguna.masuk disaring; urut terbaru dulu.
	if daftar[0].Aksi != "siswa.impor" || daftar[0].NamaPengguna != "" {
		t.Fatalf("entri pertama: %+v", daftar[0])
	}
	if daftar[1].Aksi != "ujian.buat" || daftar[1].NamaPengguna != "Guru Rekap" || daftar[1].ObjekID != f.ujian {
		t.Fatalf("entri kedua: %+v", daftar[1])
	}
	if daftar[0].Waktu.IsZero() || !daftar[0].Waktu.After(daftar[1].Waktu) {
		t.Fatalf("waktu tidak terbaca atau urutan salah: %+v", daftar)
	}
}

func TestLabelAksi(t *testing.T) {
	if got := laporan.LabelAksi("ujian.buat"); got != "membuat ujian" {
		t.Fatalf("label ujian.buat = %q", got)
	}
	if got := laporan.LabelAksi("aksi.asing"); got != "aksi.asing" {
		t.Fatalf("aksi tanpa label harus tampil apa adanya, dapat %q", got)
	}
}
