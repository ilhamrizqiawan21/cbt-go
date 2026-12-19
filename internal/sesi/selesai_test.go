package sesi_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
)

func selesaiSeed(t *testing.T, f *mulaiFixture, id uint64) {
	t.Helper()
	f.hapusSoalFixture(t)
	q := mulaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,kunci,bobot) VALUES (?,1,'pg',? ,?,2)", f.u, "Soal uji", `"A"`)
	mulaiExec(t, f.c, "INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)", id, q, `"A"`)
}
func selesaiBaca(t *testing.T, f *mulaiFixture, id uint64) {
	t.Helper()
	var status, cara string
	var waktu sql.NullTime
	var nilai sql.NullInt64
	if err := f.c.QueryRow("SELECT status,cara_selesai,selesai_pada,nilai_akhir FROM sesi_ujian WHERE id=?", id).Scan(&status, &cara, &waktu, &nilai); err != nil {
		t.Fatal(err)
	}
	if status != "selesai" || cara != "siswa" || !waktu.Valid || !nilai.Valid || nilai.Int64 != 100 {
		t.Fatalf("tersimpan %s %s %v %v", status, cara, waktu, nilai)
	}
}
func TestSelesai_Sukses(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	selesaiSeed(t, f, v.SesiID)
	out, err := f.l.Selesai(context.Background(), f.p, v.SesiID)
	if err != nil || out.Status != sesi.StatusSelesai || out.CaraSelesai != sesi.CaraSiswa {
		t.Fatalf("%+v %v", out, err)
	}
	selesaiBaca(t, f, v.SesiID)
}
func TestSelesai_ParalelSatuPemenang(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	selesaiSeed(t, f, v.SesiID)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	start := make(chan struct{})
	ready := make(chan struct{}, 10)
	out := make(chan error, 10)
	for range 10 {
		go func() { ready <- struct{}{}; <-start; _, err := f.l.Selesai(ctx, f.p, v.SesiID); out <- err }()
	}
	for range 10 {
		<-ready
	}
	close(start)
	menang := 0
	for range 10 {
		err := <-out
		if err == nil {
			menang++
		} else if !errors.Is(err, sesi.ErrSudahSelesai) {
			t.Fatal(err)
		}
	}
	if menang != 1 {
		t.Fatalf("pemenang %d", menang)
	}
	selesaiBaca(t, f, v.SesiID)
}
func TestSelesai_ParalelDenganMulai(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for range 20 {
		v := f.mulai(t)
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		a, b := make(chan error, 1), make(chan error, 1)
		go func() { ready <- struct{}{}; <-start; _, err := f.l.Selesai(ctx, f.p, v.SesiID); a <- err }()
		go func() { ready <- struct{}{}; <-start; _, err := f.l.Mulai(ctx, f.p, f.u, ""); b <- err }()
		<-ready
		<-ready
		close(start)
		ea, eb := <-a, <-b
		if ea != nil || (eb != nil && !errors.Is(eb, sesi.ErrSudahSelesai)) {
			t.Fatalf("selesai %v mulai %v", ea, eb)
		}
		if _, err := f.l.Mulai(ctx, f.p, f.u, ""); !errors.Is(err, sesi.ErrSudahSelesai) {
			t.Fatal(err)
		}
		mulaiExec(t, f.c, "DELETE FROM sesi_ujian WHERE id=?", v.SesiID)
	}
}
func TestSelesai_Penolakan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama, ubah   string
		lain, hilang bool
		want, domain error
	}{
		{"TokenLama", "UPDATE sesi_ujian SET device_token=NULL WHERE id=?", false, false, sesi.ErrTokenLama, galat.ErrTokenLama},
		{"SiswaLain", "", true, false, sesi.ErrSesiTidakAda, galat.ErrTidakDitemukan},
		{"TidakAda", "", false, true, sesi.ErrSesiTidakAda, galat.ErrTidakDitemukan},
		{"KeluarPaksa", "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", false, false, sesi.ErrSesiTidakAktif, galat.ErrSesiTidakAktif},
		{"BelumMulai", "UPDATE sesi_ujian SET status='belum_mulai' WHERE id=?", false, false, sesi.ErrSesiTidakAktif, galat.ErrSesiTidakAktif},
		{"SudahSelesai", "UPDATE sesi_ujian SET status='selesai',device_token=NULL WHERE id=?", false, false, sesi.ErrSudahSelesai, galat.ErrKonflik},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			f := mulaiBaru(t)
			v := f.mulai(t)
			if tc.ubah != "" {
				mulaiExec(t, f.c, tc.ubah, v.SesiID)
			}
			p := f.p
			if tc.lain {
				p.SiswaID++
			}
			id := v.SesiID
			if tc.hilang {
				id++
			}
			out, err := f.l.Selesai(context.Background(), p, id)
			if !errors.Is(err, tc.want) || !errors.Is(err, tc.domain) || out != (sesi.Info{}) {
				t.Fatalf("%+v %v", out, err)
			}
			var selesai sql.NullTime
			if err := f.c.QueryRow("SELECT selesai_pada FROM sesi_ujian WHERE id=?", v.SesiID).Scan(&selesai); err != nil || selesai.Valid {
				t.Fatalf("berubah %v %v", selesai, err)
			}
		})
	}
}
func TestSelesai_SetelahBatasWaktu(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 1 SECOND WHERE id=?", v.SesiID)
	out, err := f.l.Selesai(context.Background(), f.p, v.SesiID)
	if err != nil || out.CaraSelesai != sesi.CaraWaktuHabis || out.SisaDetik != 0 {
		t.Fatalf("%+v %v", out, err)
	}
}
func TestSelesai_HashKosong(t *testing.T) {
	_, err := sesi.BaruLayananDB(nil, nil).Selesai(context.Background(), sesi.Perangkat{}, 1)
	if !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}

func TestSelesai_PenilaianGagalRollback(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := f.mulai(t).SesiID
	f.hapusSoalFixture(t)
	mulaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,kunci,bobot) VALUES (?,1,'pg',?,?,2)", f.u, "Soal rusak", `{}`)
	out, err := f.l.Selesai(context.Background(), f.p, id)
	if err == nil || out != (sesi.Info{}) {
		t.Fatalf("%+v %v", out, err)
	}
	var status string
	var selesai sql.NullTime
	var nilai sql.NullInt64
	if err := f.c.QueryRow("SELECT status,selesai_pada,nilai_akhir FROM sesi_ujian WHERE id=?", id).Scan(&status, &selesai, &nilai); err != nil {
		t.Fatal(err)
	}
	if status != "sedang_ujian" || selesai.Valid || nilai.Valid {
		t.Fatalf("rollback gagal %s %v %v", status, selesai, nilai)
	}
}

// HO-359 #1: pengumpulan otomatis klien tidak boleh mengakhiri sesi yang batas
// waktunya sudah diperpanjang pengawas; server mengembalikan sisa waktu terbaru.
func TestSelesaiOtomatis_BelumHabisMengembalikanSisa(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()+INTERVAL 300 SECOND WHERE id=?", v.SesiID)
	out, err := f.l.SelesaiOtomatis(context.Background(), f.p, v.SesiID)
	if err != nil || out.Status != sesi.StatusSedangUjian || out.SisaDetik < 290 {
		t.Fatalf("%+v %v", out, err)
	}
	var status string
	var selesai sql.NullTime
	if err := f.c.QueryRow("SELECT status,selesai_pada FROM sesi_ujian WHERE id=?", v.SesiID).Scan(&status, &selesai); err != nil || status != "sedang_ujian" || selesai.Valid {
		t.Fatalf("berubah %s %v %v", status, selesai, err)
	}
}

func TestSelesaiOtomatis_SudahHabisMenyelesaikan(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 1 SECOND WHERE id=?", v.SesiID)
	out, err := f.l.SelesaiOtomatis(context.Background(), f.p, v.SesiID)
	if err != nil || out.Status != sesi.StatusSelesai || out.CaraSelesai != sesi.CaraWaktuHabis {
		t.Fatalf("%+v %v", out, err)
	}
}
