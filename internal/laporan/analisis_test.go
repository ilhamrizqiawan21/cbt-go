package laporan_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/testdb"
)

const opsiABCD = `[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`

// soalAnalisis memasukkan soal; kunci sudah berupa JSON mentah.
func (f *fixture) soalAnalisis(t *testing.T, urutan int, tipe, opsi, kunci string) uint64 {
	t.Helper()
	var o any
	if opsi != "" {
		o = opsi
	}
	return exec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,opsi,kunci) VALUES (?,?,?,?,?,?)", f.ujian, urutan, tipe, fmt.Sprintf("Soal %d", urutan), o, kunci)
}

func (f *fixture) jawab(t *testing.T, sesi, soal uint64, isi string) {
	t.Helper()
	exec(t, f.c, "INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)", sesi, soal, isi)
}

// Ujian: no1 PG (kunci A), no2 essay, no3 benar/salah (kunci "benar"), no4 PG (kunci B).
// Enam siswa selesai (tiga di X-A, tiga di X-B), satu masih mengerjakan.
func analisisFixture(t *testing.T) (*fixture, [4]uint64) {
	t.Helper()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	var s [4]uint64
	s[0] = f.soalAnalisis(t, 1, "pg", opsiABCD, `"A"`)
	s[1] = f.soalAnalisis(t, 2, "essay_ketik", "", "null")
	s[2] = f.soalAnalisis(t, 3, "benar_salah", "", `"benar"`)
	s[3] = f.soalAnalisis(t, 4, "pg", opsiABCD, `"B"`)
	// jawaban per siswa: no1, no3, no4 ("" = tidak dijawab)
	data := []struct {
		kelas      uint64
		a, bs, pg4 string
	}{
		{f.kelasA, "A", "benar", "B"},
		{f.kelasA, "A", "benar", "C"},
		{f.kelasA, "B", "salah", "B"},
		{f.kelasB, "A", "benar", "B"},
		{f.kelasB, "C", "salah", "A"},
		{f.kelasB, "", "", "Z"}, // kosong dan opsi tak dikenal: dihitung salah
	}
	for i, d := range data {
		sw := f.siswa(t, fmt.Sprintf("Siswa %d", i+1), d.kelas)
		ses := f.sesi(t, sw, "selesai")
		if d.a != "" {
			f.jawab(t, ses, s[0], fmt.Sprintf("%q", d.a))
		}
		f.jawab(t, ses, s[1], `"jawaban uraian"`)
		if d.bs != "" {
			f.jawab(t, ses, s[2], fmt.Sprintf("%q", d.bs))
		}
		f.jawab(t, ses, s[3], fmt.Sprintf("%q", d.pg4))
	}
	berjalan := f.sesi(t, f.siswa(t, "Masih ujian", f.kelasA), "sedang_ujian")
	f.jawab(t, berjalan, s[0], `"A"`)
	return f, s
}

func TestAnalisisButir_HanyaPGDanBenarSalahDariSesiSelesai(t *testing.T) {
	t.Parallel()
	f, s := analisisFixture(t)
	a, err := layanan(f.c).AnalisisButir(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.Judul != "PTS Ganjil" || a.Mapel != "Matematika" || len(a.Kelas) != 2 {
		t.Fatalf("kepala: %+v", a)
	}
	if a.JumlahSoal != 4 || a.JumlahButir != 3 || a.Selesai != 6 || !a.Cukup || a.Dilewati != 0 {
		t.Fatalf("hitungan: soal=%d butir=%d selesai=%d cukup=%v dilewati=%d", a.JumlahSoal, a.JumlahButir, a.Selesai, a.Cukup, a.Dilewati)
	}
	b := a.Hasil.Butir
	if len(b) != 3 || b[0].Nomor != 1 || b[1].Nomor != 3 || b[2].Nomor != 4 {
		t.Fatalf("nomor harus mengikuti urutan soal ujian (1,3,4): %+v", []int{b[0].Nomor, b[1].Nomor, b[2].Nomor})
	}
	if b[0].SoalID != s[0] || b[0].Benar != 3 || b[0].Kunci != "A" { // sesi berjalan tidak dihitung
		t.Errorf("butir 1: id=%d benar=%d kunci=%s", b[0].SoalID, b[0].Benar, b[0].Kunci)
	}
	if b[1].Benar != 3 || len(b[1].Opsi) != 2 || b[1].Opsi[0].ID != "benar" || b[1].Opsi[0].Jumlah != 3 || b[1].Opsi[1].Jumlah != 2 {
		t.Errorf("benar/salah: benar=%d opsi=%+v", b[1].Benar, b[1].Opsi)
	}
	if b[2].Benar != 3 || b[2].Opsi[1].Jumlah != 3 || b[2].Opsi[2].Jumlah != 1 || b[2].Opsi[0].Jumlah != 1 {
		t.Errorf("butir 4: benar=%d opsi=%+v", b[2].Benar, b[2].Opsi)
	}
	for _, o := range b[2].Opsi {
		if o.ID == "Z" {
			t.Error("opsi tak dikenal tidak boleh muncul")
		}
	}
	if b[0].Peserta != 6 || a.Hasil.Ringkasan.Peserta != 6 || a.Hasil.Ringkasan.JumlahButir != 3 {
		t.Errorf("ringkasan: %+v", a.Hasil.Ringkasan)
	}
}

func TestAnalisisButir_FilterKelasDanMinimumPeserta(t *testing.T) {
	t.Parallel()
	f, _ := analisisFixture(t)
	a, err := layanan(f.c).AnalisisButir(context.Background(), admin, f.ujian, f.kelasA)
	if err != nil {
		t.Fatal(err)
	}
	if a.KelasID != f.kelasA || a.Selesai != 3 || a.Cukup {
		t.Fatalf("3 peserta di bawah minimum: selesai=%d cukup=%v", a.Selesai, a.Cukup)
	}
	if a.JumlahButir != 3 || len(a.Hasil.Butir) != 0 {
		t.Errorf("tanpa hasil bila kurang dari minimum: butir=%d hasil=%d", a.JumlahButir, len(a.Hasil.Butir))
	}
	if _, err := layanan(f.c).AnalisisButir(context.Background(), admin, f.ujian, f.kelasB+1000); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("kelas di luar ujian: harap ErrTidakDitemukan, dapat %v", err)
	}
}

func TestAnalisisButir_Akses(t *testing.T) {
	t.Parallel()
	f, _ := analisisFixture(t)
	l := layanan(f.c)
	ctx := context.Background()
	lain := exec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-lain','x','Guru Lain','guru')")
	if _, err := l.AnalisisButir(ctx, auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, f.ujian, 0); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru bukan pengampu: harap ErrTidakBerwenang, dapat %v", err)
	}
	if _, err := l.AnalisisButir(ctx, auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}, f.ujian, 0); err != nil {
		t.Fatalf("guru pengampu: %v", err)
	}
	if _, err := l.AnalisisButir(ctx, admin, f.ujian+999, 0); !errors.Is(err, galat.ErrTidakDitemukan) {
		t.Fatalf("ujian tidak ada: harap ErrTidakDitemukan, dapat %v", err)
	}
}

func TestAnalisisButir_UjianTanpaPGDanSoalRusak(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	f.soalAnalisis(t, 1, "essay_ketik", "", "null")
	a, err := layanan(c).AnalisisButir(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.JumlahSoal != 1 || a.JumlahButir != 0 || a.Cukup {
		t.Fatalf("hanya essay: %+v", a)
	}
	f.soalAnalisis(t, 2, "pg", opsiABCD, `"Z"`) // kunci di luar opsi
	a, err = layanan(c).AnalisisButir(context.Background(), admin, f.ujian, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.Dilewati != 1 || a.JumlahButir != 0 {
		t.Fatalf("soal dengan kunci rusak harus dilewati: %+v", a)
	}
}
