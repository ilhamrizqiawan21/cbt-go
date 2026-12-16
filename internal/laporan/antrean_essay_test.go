package laporan_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
)

func TestAntreanEssay_HanyaMenungguDanCakupanGuru(t *testing.T) {
	t.Parallel()
	c := testdb.Baru(t)
	f := fixtureBaru(t, c)
	ctx := context.Background()
	l := layanan(c)

	mapelLain := exec(t, c, "INSERT INTO mapel(kode,nama) VALUES ('BIO','Biologi')")
	ujianLain := exec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Ujian lain',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", mapelLain, f.guru)
	s1, s2, s3 := f.siswa(t, "Ani", f.kelasA), f.siswa(t, "Budi", f.kelasA), f.siswa(t, "Cici", f.kelasB)
	a := f.sesi(t, s1, "selesai")
	b := f.sesi(t, s2, "selesai")
	f.sesi(t, s3, "sedang_ujian") // belum selesai: tidak dihitung
	exec(t, c, "UPDATE sesi_ujian SET status_koreksi='menunggu_essay' WHERE id=?", a)
	exec(t, c, "UPDATE sesi_ujian SET status_koreksi='final' WHERE id=?", b)
	lain := exec(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,status_koreksi,seed_acak) VALUES (?,?,'selesai','menunggu_essay',1)", ujianLain, s1)
	_ = lain

	guru := auth.Pelaku{ID: f.guru, Peran: auth.PeranGuru}
	hasil, err := l.AntreanEssay(ctx, guru)
	if err != nil || len(hasil) != 1 || hasil[0].UjianID != f.ujian || hasil[0].Menunggu != 1 || hasil[0].Dikirim != 2 {
		t.Fatalf("guru hanya mapelnya, menunggu 1 dari 2 selesai: %+v, %v", hasil, err)
	}
	semua, err := l.AntreanEssay(ctx, admin)
	if err != nil || len(semua) != 2 {
		t.Fatalf("admin melihat semua ujian: %+v, %v", semua, err)
	}
	exec(t, c, "UPDATE sesi_ujian SET status_koreksi='final' WHERE id=?", a)
	if hasil, _ := l.AntreanEssay(ctx, guru); len(hasil) != 0 {
		t.Errorf("setelah final, antrean kosong: %+v", hasil)
	}
	if _, err := l.AntreanEssay(ctx, auth.Pelaku{ID: 1, Peran: auth.PeranSiswa}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Errorf("siswa: %v", err)
	}
}
