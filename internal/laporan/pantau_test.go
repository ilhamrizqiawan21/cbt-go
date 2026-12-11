package laporan_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

func TestPantau_AksesHanyaAdmin(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	l := layanan(c)
	ctx := context.Background()
	guru := auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}
	if _, err := l.Pemantauan(ctx, guru); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Errorf("Pemantauan guru: %v", err)
	}
	if _, err := l.DaftarPelanggaran(ctx, guru, laporan.FilterPelanggaran{}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Errorf("DaftarPelanggaran guru: %v", err)
	}
	if _, err := l.HasilLintas(ctx, guru, 1); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Errorf("HasilLintas guru: %v", err)
	}
}

func TestPantau_HanyaUjianBerlangsungDenganAngkaSesi(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c) // PTS Ganjil: jendela terbuka sekarang
	m := exec(t, c, "INSERT INTO mapel(kode,nama) VALUES ('IPA','IPA')")
	exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Lama',?,?,60,NOW()-INTERVAL 3 DAY,NOW()-INTERVAL 2 DAY)", m, f.guru)
	exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Nanti',?,?,60,NOW()+INTERVAL 2 DAY,NOW()+INTERVAL 3 DAY)", m, f.guru)
	s1 := f.siswa(t, "Ani", f.kelasA)
	s2 := f.siswa(t, "Budi", f.kelasA)
	s3 := f.siswa(t, "Cici", f.kelasB)
	f.siswa(t, "Dedi", f.kelasB) // belum mulai
	a := f.sesi(t, s1, "sedang_ujian")
	exec(t, c, "UPDATE sesi_ujian SET terakhir_aktif = NOW() WHERE id=?", a) // online
	b := f.sesi(t, s2, "keluar_paksa")                                       // terkunci, tak ada detak -> offline
	f.sesi(t, s3, "selesai")
	s5 := f.siswa(t, "Eko", f.kelasA)
	f.sesi(t, s5, "sedang_ujian") // mengerjakan tanpa detak -> offline
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'pindah_tab'),(?,'blur')", b, b)

	hasil, err := layanan(c).Pemantauan(context.Background(), admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(hasil) != 1 || hasil[0].UjianID != f.ujian {
		t.Fatalf("harap hanya PTS Ganjil, dapat %+v", hasil)
	}
	g := hasil[0]
	// Definisi sama dengan monitor per ujian: Mengerjakan = sedang ujian dan terhubung,
	// Offline = sedang ujian tanpa detak, Terkunci terpisah walau tanpa detak.
	if g.Peserta != 5 || g.Mengerjakan != 1 || g.Offline != 1 || g.Terkunci != 1 || g.SelesaiN != 1 || g.BelumMulai != 1 ||
		g.Pelanggaran != 2 {
		t.Errorf("angka salah: %+v", g)
	}
}

func TestPantau_PelanggaranFilterDanRingkasan(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s1 := f.siswa(t, "Ani", f.kelasA)
	s2 := f.siswa(t, "Budi", f.kelasB)
	a := f.sesi(t, s1, "sedang_ujian")
	b := f.sesi(t, s2, "sedang_ujian")
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis,device_type,dicatat_pada) VALUES (?,'pindah_tab','laptop','2026-12-01 08:00:00'),(?,'blur','hp','2026-12-02 08:00:00'),(?,'pindah_tab','laptop','2026-12-03 23:59:59')", a, a, b)
	l := layanan(c)
	ctx := context.Background()

	semua, err := l.DaftarPelanggaran(ctx, admin, laporan.FilterPelanggaran{})
	if err != nil || semua.Total != 3 || len(semua.Baris) != 3 {
		t.Fatalf("semua: %+v err=%v", semua, err)
	}
	if semua.Baris[0].Siswa != "Budi" || semua.Baris[0].Ujian != "PTS Ganjil" {
		t.Errorf("urutan terbaru dulu salah: %+v", semua.Baris[0])
	}
	if semua.Ringkasan[0].Jenis != "pindah_tab" || semua.Ringkasan[0].Jumlah != 2 {
		t.Errorf("ringkasan: %+v", semua.Ringkasan)
	}
	kelas, _ := l.DaftarPelanggaran(ctx, admin, laporan.FilterPelanggaran{KelasID: f.kelasA})
	if kelas.Total != 2 {
		t.Errorf("filter kelas: %d", kelas.Total)
	}
	jenis, _ := l.DaftarPelanggaran(ctx, admin, laporan.FilterPelanggaran{Jenis: "blur"})
	if jenis.Total != 1 {
		t.Errorf("filter jenis: %d", jenis.Total)
	}
	hari, _ := l.DaftarPelanggaran(ctx, admin, laporan.FilterPelanggaran{Dari: "2026-12-03", Sampai: "2026-12-03"})
	if hari.Total != 1 {
		t.Errorf("hari terakhir harus ikut: %d", hari.Total)
	}
	if _, err := l.DaftarPelanggaran(ctx, admin, laporan.FilterPelanggaran{Dari: "2026-12-05", Sampai: "2026-12-01"}); err == nil {
		t.Error("rentang terbalik harus galat")
	}
}

func TestPantau_HasilLintasSamaDenganStatusUjian(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s1 := f.siswa(t, "Ani", f.kelasA)
	a := f.sesi(t, s1, "selesai")
	f.nilai(t, a, "80.00", "0.00", 80, "final", "siswa")
	h, err := layanan(c).HasilLintas(context.Background(), admin, 1)
	if err != nil || h.Total != 1 || len(h.Baris) != 1 {
		t.Fatalf("%+v %v", h, err)
	}
	r := h.Baris[0]
	if r.Status != "berlangsung" || r.Ringkas.Selesai != 1 || !r.Ringkas.AdaNilai || r.Ringkas.RataNilai != 80 {
		t.Errorf("baris: %+v", r)
	}
}

func TestPantauGuruHanyaMapelAmpuan(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	ctx := context.Background()
	l := layanan(c)
	p := auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}

	mapelLain := exec(t, c, "INSERT INTO mapel(kode,nama) VALUES ('BIO','Biologi')")
	ujianLain := exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Ujian lain',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", mapelLain, f.guru)
	siswa := f.siswa(t, "Siswa uji", f.kelasA)
	sesiSendiri := f.sesi(t, siswa, "sedang_ujian")
	sesiLain := exec(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,'sedang_ujian',1)", ujianLain, siswa)
	exec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur'),(?,'pindah_tab')", sesiSendiri, sesiLain)

	hasil, err := l.HasilLintasGuru(ctx, p, 1)
	if err != nil || hasil.Total != 1 || len(hasil.Baris) != 1 || hasil.Baris[0].UjianID != f.ujian {
		t.Fatalf("hasil guru: %+v, %v", hasil, err)
	}
	pelanggaran, err := l.DaftarPelanggaranGuru(ctx, p, laporan.FilterPelanggaran{})
	if err != nil || pelanggaran.Total != 1 || len(pelanggaran.Baris) != 1 || pelanggaran.Baris[0].UjianID != f.ujian {
		t.Fatalf("pelanggaran guru: %+v, %v", pelanggaran, err)
	}
	opsi, _, err := l.OpsiFilterPelanggaranGuru(ctx, p)
	if err != nil || len(opsi) != 1 || opsi[0].ID != f.ujian {
		t.Fatalf("opsi guru: %+v, %v", opsi, err)
	}
}
