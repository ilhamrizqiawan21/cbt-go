package penilaian_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/penilaian"
)

func essayLayanan(f *nilaiFixture) *penilaian.LayananEssay {
	return penilaian.BaruLayananEssay(f.c, akses.Baru(f.c))
}

func (f *nilaiFixture) pengampu(t *testing.T) auth.Pelaku {
	t.Helper()
	var mapel uint64
	if err := f.c.QueryRow("SELECT mapel_id FROM ujian WHERE id=?", f.ujian).Scan(&mapel); err != nil {
		t.Fatal(err)
	}
	nilaiExec(t, f.c, "INSERT INTO guru_mapel(pengguna_id,mapel_id) VALUES (?,?)", f.guru, mapel)
	return auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}
}

func (f *nilaiFixture) guruPengampu() auth.Pelaku {
	return auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}
}

func (f *nilaiFixture) guruLain(t *testing.T) auth.Pelaku {
	t.Helper()
	g := nilaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "guru-lain", "hash-tidak-dipakai", "Guru Lain", "guru")
	return auth.Pelaku{ID: g, Peran: auth.PeranGuru}
}

func skorSeratus(v int) *int { return &v }

func essayKoreksi(t *testing.T, f *nilaiFixture, sesi uint64) (string, int) {
	t.Helper()
	v := nilaiBaca(t, f.c, sesi)
	return v.koreksi, int(v.akhir.Int64)
}

func TestEssay_SimpanSkorMenghitungUlangDanFinal(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	s := f.sesi(t, "selesai")
	pg := f.soal(t, "pg", "2.00", `"A"`)
	e1 := f.soal(t, "essay_kertas", "4.00", nil)
	e2 := f.soal(t, "essay_kertas", "4.00", nil)
	f.jawab(t, s, pg, `"A"`)
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	if k, _ := essayKoreksi(t, f, s); k != "menunggu_essay" {
		t.Fatalf("awal harus menunggu_essay, dapat %s", k)
	}

	l := essayLayanan(f)
	if err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: e1, SkorSeratus: skorSeratus(300)}}); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "menunggu_essay" || n != 50 {
		t.Fatalf("satu essay dinilai: koreksi=%s nilai=%d", k, n)
	}
	if err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: e2, SkorSeratus: skorSeratus(400)}}); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "final" || n != 90 {
		t.Fatalf("semua essay dinilai: koreksi=%s nilai=%d, harap final/90", k, n)
	}
}

func TestEssay_SkorMelebihiBobotDitolakSemua(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	s := f.sesi(t, "selesai")
	e1 := f.soal(t, "essay_kertas", "4.00", nil)
	e2 := f.soal(t, "essay_kertas", "4.00", nil)
	l := essayLayanan(f)
	err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{
		{SesiID: s, SoalID: e1, SkorSeratus: skorSeratus(400)},
		{SesiID: s, SoalID: e2, SkorSeratus: skorSeratus(401)},
	})
	if !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("skor > bobot harus ErrTidakValid, dapat %v", err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM nilai_essay").Scan(&n); err != nil || n != 0 {
		t.Fatalf("simpan harus atomik, baris=%d err=%v", n, err)
	}
	err = l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: e1, SkorSeratus: skorSeratus(-1)}})
	if !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("skor negatif harus ErrTidakValid, dapat %v", err)
	}
}

func TestEssay_GuruLainTerlarang(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	f.pengampu(t)
	s := f.sesi(t, "selesai")
	e := f.soal(t, "essay_kertas", "4.00", nil)
	lain := f.guruLain(t)
	l := essayLayanan(f)
	if err := l.Simpan(context.Background(), lain, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: e, SkorSeratus: skorSeratus(100)}}); !errors.Is(err, galat.ErrTerlarang) {
		t.Fatalf("Simpan guru lain harus ErrTerlarang, dapat %v", err)
	}
	if _, err := l.Papan(context.Background(), lain, f.ujian); !errors.Is(err, galat.ErrTerlarang) {
		t.Fatalf("Papan guru lain harus ErrTerlarang, dapat %v", err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM nilai_essay").Scan(&n); err != nil || n != 0 {
		t.Fatalf("tidak boleh ada baris tersimpan, baris=%d err=%v", n, err)
	}
}

func TestEssay_SesiAtauSoalUjianLainDitolak(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	e := f.soal(t, "essay_kertas", "4.00", nil)
	pg := f.soal(t, "pg", "2.00", `"A"`)
	belum := f.sesi(t, "sedang_ujian")
	selesai := f.sesi(t, "selesai")
	var mapel uint64
	if err := f.c.QueryRow("SELECT mapel_id FROM ujian WHERE id=?", f.ujian).Scan(&mapel); err != nil {
		t.Fatal(err)
	}
	ujianLain := nilaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Lain',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", mapel, f.guru)
	soalLain := nilaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,bobot) VALUES (?,1,'essay_kertas','x','4.00')", ujianLain)
	l := essayLayanan(f)
	kasus := map[string]penilaian.MasukanSkor{
		"sesi belum selesai": {SesiID: belum, SoalID: e, SkorSeratus: skorSeratus(100)},
		"soal bukan essay":   {SesiID: selesai, SoalID: pg, SkorSeratus: skorSeratus(100)},
		"soal ujian lain":    {SesiID: selesai, SoalID: soalLain, SkorSeratus: skorSeratus(100)},
	}
	for nama, m := range kasus {
		if err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{m}); !errors.Is(err, galat.ErrTidakValid) {
			t.Errorf("%s: harus ErrTidakValid, dapat %v", nama, err)
		}
	}
}

func TestEssay_NilKosongkanSkorDanAudit(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	s := f.sesi(t, "selesai")
	e := f.soal(t, "essay_kertas", "4.00", nil)
	f.essay(t, s, e, "4.00")
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "final" || n != 100 {
		t.Fatalf("prasyarat: %s/%d", k, n)
	}
	l := essayLayanan(f)
	if err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: e, SkorSeratus: nil}}); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "menunggu_essay" || n != 0 {
		t.Fatalf("skor dikosongkan: %s/%d", k, n)
	}
	var log int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='nilai.essay' AND objek_id=?", f.ujian).Scan(&log); err != nil || log != 1 {
		t.Fatalf("audit nilai.essay: baris=%d err=%v", log, err)
	}
}

func TestEssay_PapanHanyaSesiSelesaiDenganSkorKosongBeda(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	s := f.sesi(t, "selesai")
	f.sesi(t, "sedang_ujian")
	e1 := f.soal(t, "essay_kertas", "4.00", nil)
	e2 := f.soal(t, "essay_kertas", "3.00", nil)
	f.soal(t, "pg", "2.00", `"A"`)
	f.essay(t, s, e1, "2.50")
	p, err := essayLayanan(f).Papan(context.Background(), guru, f.ujian)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Soal) != 2 || len(p.Baris) != 1 {
		t.Fatalf("papan: soal=%d baris=%d, harap 2/1", len(p.Soal), len(p.Baris))
	}
	b := p.Baris[0]
	if b.SesiID != s || b.Skor[e1] == nil || *b.Skor[e1] != 250 {
		t.Fatalf("skor e1 salah: %+v", b.Skor)
	}
	if v, ada := b.Skor[e2]; ada && v != nil {
		t.Fatalf("e2 belum dinilai harus nil, dapat %v", *v)
	}
	if p.Soal[0].BobotSeratus != 400 || p.Soal[1].BobotSeratus != 300 {
		t.Fatalf("bobot soal salah: %+v", p.Soal)
	}
}

func TestEssay_EssayKetikTampilDiPapanDanDinilaiGuru(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	guru := f.pengampu(t)
	s := f.sesi(t, "selesai")
	bs := f.soal(t, "benar_salah", "2.00", `"benar"`)
	ek := f.soal(t, "essay_ketik", "4.00", nil)
	f.jawab(t, s, bs, `"benar"`)
	f.jawab(t, s, ek, `"Fotosintesis mengubah cahaya menjadi energi kimia."`)
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "menunggu_essay" || n != 33 {
		t.Fatalf("awal: koreksi=%s nilai=%d", k, n)
	}
	l := essayLayanan(f)
	p, err := l.Papan(context.Background(), guru, f.ujian)
	if err != nil || len(p.Soal) != 1 || p.Soal[0].ID != ek || p.Soal[0].Tipe != "essay_ketik" || len(p.Baris) != 1 ||
		p.Baris[0].Jawaban[ek] != "Fotosintesis mengubah cahaya menjadi energi kimia." {
		t.Fatalf("papan %+v err %v", p, err)
	}
	if err := l.Simpan(context.Background(), guru, f.ujian, []penilaian.MasukanSkor{{SesiID: s, SoalID: ek, SkorSeratus: skorSeratus(400)}}); err != nil {
		t.Fatal(err)
	}
	if k, n := essayKoreksi(t, f, s); k != "final" || n != 100 {
		t.Fatalf("akhir: koreksi=%s nilai=%d", k, n)
	}
}
