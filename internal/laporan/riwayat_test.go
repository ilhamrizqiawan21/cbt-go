package laporan_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

func TestRekapSetelahPemetaanRombel(t *testing.T) {
	ctx := context.Background()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	tujuan := exec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('XI-A',11)")
	s := f.siswa(t, "Siswa sintetis", f.kelasA)
	f.nilai(t, f.sesi(t, s, "selesai"), "80", "0", 80, "final", "siswa")
	f.siswa(t, "Belum mengikuti", f.kelasA)
	l := layanan(c)
	before, err := l.Rekap(ctx, admin, f.ujian, f.kelasA)
	if err != nil || len(before.Baris) != 2 {
		t.Fatalf("rekap awal: %v, %v", before.Baris, err)
	}
	hasil, err := master.BaruLayanan(c).PetakanRombel(ctx, f.guru, []master.PetaRombel{{AsalID: f.kelasA, TujuanID: tujuan}})
	if err != nil || hasil.Pindah != 2 {
		t.Fatalf("peta: %+v, %v", hasil, err)
	}
	baru, err := master.BaruLayanan(c).BuatSiswa(ctx, f.guru, master.MasukanSiswa{NIS: "BARU01", Nama: "Siswa baru", KelasID: f.kelasA})
	if err != nil {
		t.Fatal(err)
	}
	lama, err := l.Rekap(ctx, admin, f.ujian, f.kelasA)
	if err != nil {
		t.Fatal(err)
	}
	semua, err := l.Rekap(ctx, admin, f.ujian, 0)
	if err != nil || len(semua.Baris) != 2 {
		t.Fatalf("rekap semua: %v, %v", semua.Baris, err)
	}
	_, errBaru := l.Rekap(ctx, admin, f.ujian, tujuan)
	ringkas, err := l.RekapUjian(ctx, admin, laporan.FilterRekapUjian{})
	if err != nil || len(ringkas) != 1 {
		t.Fatalf("ringkasan: %v, %v", ringkas, err)
	}
	if len(lama.Baris) != 2 || semua.Baris[0].Kelas != "X-A" || !errors.Is(errBaru, galat.ErrTidakDitemukan) || ringkas[0].Peserta != 2 || ringkas[0].Selesai != 1 {
		t.Fatalf("baris kelas lama %d -> %d, kelas di rekap semua %s, rekap kelas baru %v, peserta ringkasan %d, selesai %d", len(before.Baris), len(lama.Baris), semua.Baris[0].Kelas, errBaru, ringkas[0].Peserta, ringkas[0].Selesai)
	}
	if b := cariBaris(t, lama, "Siswa sintetis"); b.NilaiAkhir == nil || *b.NilaiAkhir != 80 {
		t.Fatalf("nilai lama: %+v", b)
	}
	if b := cariBaris(t, lama, "Belum mengikuti"); b.Status != laporan.StatusBelumIkut {
		t.Fatalf("peserta tanpa sesi: %+v", b)
	}
	leger, err := l.Leger(ctx, admin, laporan.FilterLeger{KelasID: f.kelasA})
	if err != nil || len(leger.Baris) != 2 || leger.Baris[1].Nilai[f.ujian] == nil || *leger.Baris[1].Nilai[f.ujian] != 80 {
		t.Fatalf("leger historis: %+v, %v", leger.Baris, err)
	}
	berita, err := l.BeritaAcara(ctx, admin, f.ujian, f.kelasA, 0)
	if err != nil || berita.Peserta != 2 || berita.Hadir != 1 || berita.TidakHadir != 1 {
		t.Fatalf("berita acara historis: %+v, %v", berita, err)
	}
	login := auth.BaruPenyimpanDB(c)
	kuki, err := login.Buat(ctx, auth.SesiBaru{SiswaID: baru.ID, IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	pelaku, err := login.Cari(ctx, kuki.Token)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, c, `INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,opsi,kunci,bobot) VALUES (?,1,'pg','Soal riwayat','[{"id":"A","teks":"A"},{"id":"B","teks":"B"}]','"A"',2)`, f.ujian)
	if _, err := sesi.BaruLayananDB(c, akses.Baru(c)).Mulai(ctx, sesi.Perangkat{SiswaID: pelaku.ID, DeviceHash: pelaku.DeviceHash}, f.ujian, ""); err != nil {
		t.Fatal(err)
	}
	setelah, err := l.Rekap(ctx, admin, f.ujian, f.kelasA)
	if err != nil || len(setelah.Baris) != 3 || cariBaris(t, setelah, "Siswa baru").Status != string(sesi.StatusSedangUjian) {
		t.Fatalf("peserta setelah mulai: %+v, %v", setelah.Baris, err)
	}
}

func TestRekapRombelTunggalSaatUpgrade(t *testing.T) {
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s := f.siswa(t, "Siswa lama", f.kelasA)
	f.sesi(t, s, "selesai")
	exec(t, c, `DELETE FROM ujian_kelas WHERE ujian_id = ? AND kelas_id = ?`, f.ujian, f.kelasB)
	exec(t, c, `UPDATE siswa SET kelas_id = ? WHERE id = ?`, f.kelasB, s)
	exec(t, c, `DROP TABLE riwayat_peserta_ujian`)
	exec(t, c, `ALTER TABLE ujian DROP COLUMN peserta_beku`)
	exec(t, c, `DELETE FROM schema_migrations WHERE versi = ?`, "00015_riwayat_peserta_ujian.sql")
	ctx := context.Background()
	if err := db.Migrate(ctx, c); err != nil {
		t.Fatal(err)
	}
	r, err := layanan(c).Rekap(ctx, admin, f.ujian, f.kelasA)
	if err != nil || len(r.Baris) != 1 || r.Baris[0].Nama != "Siswa lama" || r.Baris[0].Kelas != "X-A" {
		t.Fatalf("rekap upgrade: %+v, %v", r.Baris, err)
	}
}

func TestRekapSesudahUjianSusulanSebelumJadwalUtama(t *testing.T) {
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	exec(t, c, `UPDATE ujian SET mulai = NOW() + INTERVAL 1 DAY, selesai = NOW() + INTERVAL 2 DAY WHERE id = ?`, f.ujian)
	s := f.siswa(t, "Peserta susulan", f.kelasA)
	f.sesi(t, s, "selesai")
	ctx := context.Background()
	if _, err := master.BaruLayanan(c).PetakanRombel(ctx, f.guru, []master.PetaRombel{{AsalID: f.kelasA, TujuanID: f.kelasB}}); err != nil {
		t.Fatal(err)
	}
	r, err := layanan(c).Rekap(ctx, admin, f.ujian, f.kelasA)
	if err != nil || len(r.Baris) != 1 || r.Baris[0].Nama != "Peserta susulan" {
		t.Fatalf("rekap peserta susulan: %+v, %v", r.Baris, err)
	}
}

func TestRekapRombelHistorisTetapDibatasiGuru(t *testing.T) {
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	s := f.siswa(t, "Siswa riwayat", f.kelasA)
	f.sesi(t, s, "selesai")
	lain := exec(t, c, `INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai)
		SELECT 'Ujian lain',mapel_id,guru_id,durasi_menit,mulai,selesai FROM ujian WHERE id = ?`, f.ujian)
	exec(t, c, `INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?)`, lain, f.kelasA)
	ctx := context.Background()
	if _, err := master.BaruLayanan(c).PetakanRombel(ctx, f.guru, []master.PetaRombel{{AsalID: f.kelasA, TujuanID: f.kelasB}}); err != nil {
		t.Fatal(err)
	}
	exec(t, c, `DELETE FROM ujian_kelas WHERE ujian_id = ? AND kelas_id = ?`, f.ujian, f.kelasA)
	exec(t, c, `INSERT INTO guru_mapel_kelas(pengguna_id,mapel_id,kelas_id)
		SELECT guru_id,mapel_id,? FROM ujian WHERE id = ?`, f.kelasB, f.ujian)
	l := layanan(c)
	guru := auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}
	if _, err := l.Rekap(ctx, guru, f.ujian, f.kelasA); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru tanpa rombel historis: %v", err)
	}
	for _, id := range []uint64{f.ujian, lain} {
		r, err := l.Rekap(ctx, admin, id, f.kelasA)
		if err != nil || len(r.Baris) != 1 || r.Baris[0].Nama != "Siswa riwayat" {
			t.Fatalf("rekap %d: %+v, %v", id, r.Baris, err)
		}
	}
}
