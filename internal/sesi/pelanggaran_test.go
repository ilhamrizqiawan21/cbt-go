package sesi_test

import (
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestJenisSah(t *testing.T) {
	for _, j := range []string{sesi.JenisPindahTab, sesi.JenisBlur, sesi.JenisKeluarFullscreen, sesi.JenisCopyPaste} {
		if !sesi.JenisSah(j) {
			t.Errorf("%q harus sah", j)
		}
	}
	for _, j := range []string{"", "contextmenu", "PINDAH_TAB"} {
		if sesi.JenisSah(j) {
			t.Errorf("%q harus ditolak", j)
		}
	}
}

type pelFixture struct {
	*mulaiFixture
	id uint64
}

func pelBaru(t *testing.T) *pelFixture { t.Helper(); return pelDari(t, mulaiBaru(t)) }
func pelDari(t *testing.T, f *mulaiFixture) *pelFixture {
	t.Helper()
	return &pelFixture{f, f.mulai(t).SesiID}
}
func pelCatat(t *testing.T, f *pelFixture, jenis string) sesi.HasilPelanggaran {
	t.Helper()
	out, err := f.l.Catat(context.Background(), f.p, f.id, jenis)
	if err != nil {
		t.Fatal(err)
	}
	if out.SesiID != f.id || out.UjianID != f.u {
		t.Fatal(out)
	}
	return out
}
func pelJumlah(t *testing.T, f *pelFixture, want int) {
	t.Helper()
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM pelanggaran WHERE sesi_id=?", f.id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Fatalf("pelanggaran=%d ingin %d", n, want)
	}
}
func pelBatas(t *testing.T, f *pelFixture, n int) {
	t.Helper()
	mulaiExec(t, f.c, "UPDATE ujian SET batas_pelanggaran=? WHERE id=?", n, f.u)
}
func TestPelanggaran_Validasi(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	l := sesi.BaruLayananDB(c, nil)
	for _, tc := range []struct {
		id          uint64
		hash, jenis string
		want        error
	}{{0, "x", sesi.JenisBlur, sesi.ErrInputTidakSah}, {1, "", sesi.JenisBlur, sesi.ErrInputTidakSah}, {1, "x", "contextmenu", sesi.ErrJenisTidakSah}} {
		var out sesi.HasilPelanggaran
		var err error
		n := h.Ukur(func() { out, err = l.Catat(context.Background(), sesi.Perangkat{DeviceHash: tc.hash}, tc.id, tc.jenis) })
		if n != 0 || !errors.Is(err, tc.want) || out != (sesi.HasilPelanggaran{}) {
			t.Fatalf("%d %+v %v", n, out, err)
		}
		if tc.want == sesi.ErrJenisTidakSah && !errors.Is(err, galat.ErrTidakValid) {
			t.Fatal(err)
		}
	}
	if _, err := sesi.BaruLayananDB(nil, nil).Catat(context.Background(), sesi.Perangkat{}, 0, ""); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestPelanggaran_SesiSelesaiTidakBerubah(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"selesai", "keluar_paksa", "belum_mulai"} {
		t.Run(status, func(t *testing.T) {
			f := pelBaru(t)
			mulaiExec(t, f.c, "UPDATE sesi_ujian SET status=? WHERE id=?", status, f.id)
			before := autoBaca(t, f.mulaiFixture, f.id)
			out, err := f.l.Catat(context.Background(), f.p, f.id, sesi.JenisBlur)
			if !errors.Is(err, sesi.ErrSesiTidakAktif) || out != (sesi.HasilPelanggaran{}) {
				t.Fatalf("%+v %v", out, err)
			}
			pelJumlah(t, f, 0)
			if got := autoBaca(t, f.mulaiFixture, f.id); got != before {
				t.Fatal("sesi berubah")
			}
		})
	}
}
func TestPelanggaran_TokenLamaDitolak(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	for _, tc := range []struct {
		nama string
		p    sesi.Perangkat
		id   uint64
		want error
	}{{"token", sesi.Perangkat{SiswaID: f.p.SiswaID, DeviceHash: "beda"}, f.id, sesi.ErrTokenLama}, {"siswa", sesi.Perangkat{SiswaID: f.p.SiswaID + 1, DeviceHash: "beda"}, f.id, sesi.ErrSesiTidakAda}, {"hilang", f.p, f.id + 999, sesi.ErrSesiTidakAda}} {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := f.l.Catat(context.Background(), tc.p, tc.id, sesi.JenisBlur)
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			pelJumlah(t, f, 0)
		})
	}
}
func TestPelanggaran_DuplikatDalam3Detik(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	if pelCatat(t, f, sesi.JenisBlur).Diabaikan {
		t.Fatal("pertama diabaikan")
	}
	if !pelCatat(t, f, sesi.JenisBlur).Diabaikan {
		t.Fatal("duplikat tercatat")
	}
	pelJumlah(t, f, 1)
	if pelCatat(t, f, sesi.JenisCopyPaste).Diabaikan {
		t.Fatal("jenis lain diabaikan")
	}
	pelJumlah(t, f, 2)
	mulaiExec(t, f.c, "UPDATE pelanggaran SET dicatat_pada=NOW(3)-INTERVAL 4 SECOND WHERE sesi_id=?", f.id)
	if pelCatat(t, f, sesi.JenisBlur).Diabaikan {
		t.Fatal("sesudah jeda diabaikan")
	}
	pelJumlah(t, f, 3)
}
func TestPelanggaran_BatasMengunci(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	pelBatas(t, f, 3)
	for i, j := range []string{sesi.JenisBlur, sesi.JenisCopyPaste, sesi.JenisKeluarFullscreen} {
		out := pelCatat(t, f, j)
		if out.Diabaikan || out.Pelanggaran != i+1 || out.BatasPelanggaran != 3 {
			t.Fatal(out)
		}
		want := sesi.StatusSedangUjian
		if i == 2 {
			want = sesi.StatusKeluarPaksa
		}
		if out.Status != want {
			t.Fatal(out)
		}
	}
	_, err := f.l.Catat(context.Background(), f.p, f.id, sesi.JenisPindahTab)
	if !errors.Is(err, sesi.ErrSesiTidakAktif) {
		t.Fatal(err)
	}
	pelJumlah(t, f, 3)
	v := autoBaca(t, f.mulaiFixture, f.id)
	if v.cara != "" || v.selesai.Valid {
		t.Fatal(v)
	}
}
func TestPelanggaran_ParalelHanyaSekaliPerJeda(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for iter := 0; iter < 10; iter++ {
		mulaiExec(t, f.c, "DELETE FROM pelanggaran WHERE sesi_id=?", f.id)
		start := make(chan struct{})
		var wg sync.WaitGroup
		out := make(chan sesi.HasilPelanggaran, 20)
		errs := make(chan error, 20)
		for range 20 {
			wg.Go(func() { <-start; v, err := f.l.Catat(ctx, f.p, f.id, sesi.JenisBlur); out <- v; errs <- err })
		}
		close(start)
		wg.Wait()
		close(out)
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
		ignored := 0
		for v := range out {
			if v.Diabaikan {
				ignored++
			}
		}
		if ignored != 19 {
			t.Fatalf("putaran %d diabaikan=%d", iter, ignored)
		}
		pelJumlah(t, f, 1)
	}
	mulaiExec(t, f.c, "DELETE FROM pelanggaran WHERE sesi_id=?", f.id)
	pelBatas(t, f, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	locked := 0
	for i := 0; i < 10; i++ {
		wg.Go(func() {
			<-start
			j := sesi.JenisBlur
			if i%2 == 1 {
				j = sesi.JenisCopyPaste
			}
			v, err := f.l.Catat(ctx, f.p, f.id, j)
			if err != nil && !errors.Is(err, sesi.ErrSesiTidakAktif) {
				t.Error(err)
			}
			if err == nil && !v.Diabaikan && v.Status == sesi.StatusKeluarPaksa {
				mu.Lock()
				locked++
				mu.Unlock()
			}
		})
	}
	close(start)
	wg.Wait()
	if locked != 1 {
		t.Fatalf("terkunci=%d", locked)
	}
	pelJumlah(t, f, 2)
}
func TestPelanggaran_HPAbaikanFullscreen(t *testing.T) {
	t.Parallel()
	for _, kind := range []any{"hp", "laptop", nil} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			f := pelBaru(t)
			mulaiExec(t, f.c, "UPDATE sesi_ujian SET device_type=? WHERE id=?", kind, f.id)
			p := f.p
			p.Jenis = "hp"
			out, err := f.l.Catat(context.Background(), p, f.id, sesi.JenisKeluarFullscreen)
			if err != nil || out.Diabaikan != (kind == "hp") {
				t.Fatalf("%+v %v", out, err)
			}
			n := 1
			if kind == "hp" {
				n = 0
			}
			pelJumlah(t, f, n)
			if kind == "hp" {
				if pelCatat(t, f, sesi.JenisPindahTab).Diabaikan {
					t.Fatal("pindah tab HP diabaikan")
				}
				pelJumlah(t, f, 1)
			}
		})
	}
}
func TestPelanggaran_WaktuHabisDiabaikan(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	pelBatas(t, f, 2)
	pelCatat(t, f, sesi.JenisBlur)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 5 SECOND WHERE id=?", f.id)
	out := pelCatat(t, f, sesi.JenisCopyPaste)
	if !out.Diabaikan || out.Status != sesi.StatusSedangUjian || out.Pelanggaran != 1 {
		t.Fatal(out)
	}
	pelJumlah(t, f, 1)
}
func TestPelanggaran_SetelahBukaKunciHitungUlang(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	f.c.SetMaxOpenConns(1)
	f.c.SetMaxIdleConns(1)
	// Bekukan NOW(3) dari jam DB agar batas milidetik diuji deterministik pada koneksi tes ini.
	mulaiExec(t, f.c, "SET timestamp = UNIX_TIMESTAMP(NOW(3))")
	t.Cleanup(func() {
		if _, err := f.c.Exec("SET timestamp = DEFAULT"); err != nil {
			t.Error(err)
		}
	})
	pelBatas(t, f, 3)
	gagal := 0
	for i := 0; i < 50; i++ {
		a := tambahanSeed(t, f.mulaiFixture, "sedang_ujian")
		ff := &pelFixture{f.mulaiFixture, a.id}
		ff.mulaiFixture = &mulaiFixture{c: f.c, l: f.l, p: a.p, u: f.u, g: f.g, k: f.k}
		pelCatat(t, ff, sesi.JenisBlur)
		pelCatat(t, ff, sesi.JenisCopyPaste)
		mulaiExec(t, f.c, "INSERT INTO buka_kunci(sesi_id,oleh,alasan,dibuka_pada) VALUES (?,?,?,NOW(3))", ff.id, f.g, "Uji titik awal")
		out := pelCatat(t, ff, sesi.JenisKeluarFullscreen)
		if out.Pelanggaran != 1 {
			gagal++
			t.Errorf("putaran %d: jumlah=%d ingin 1", i, out.Pelanggaran)
		}
	}
	t.Logf("gagal %d/50 putaran", gagal)
	t.Run("domain_buka_kunci", pelSetelahBukaKunciDomain)
}
func TestPelanggaran_Kueri(t *testing.T) {
	const statementCatat int64 = 5
	const statementDedup int64 = 3
	t.Parallel()
	for _, n := range []int{0, 30} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			c, h := testdb.BaruHitung(t)
			f := pelDari(t, mulaiBaruDari(t, c))
			pelBatas(t, f, 100)
			for range n {
				mulaiExec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis,dicatat_pada) VALUES (?,?,NOW(3)-INTERVAL 1 MINUTE)", f.id, sesi.JenisBlur)
			}
			var out sesi.HasilPelanggaran
			var err error
			got := h.Ukur(func() { out, err = f.l.Catat(context.Background(), f.p, f.id, sesi.JenisKeluarFullscreen) })
			if err != nil || out.Diabaikan || got != statementCatat {
				t.Fatalf("catat n=%d statements=%d %+v %v", n, got, out, err)
			}
			gotDedup := h.Ukur(func() { out, err = f.l.Catat(context.Background(), f.p, f.id, sesi.JenisKeluarFullscreen) })
			if err != nil || !out.Diabaikan || gotDedup != statementDedup {
				t.Fatalf("dedup %d %+v %v", gotDedup, out, err)
			}
			t.Logf("lama=%d catat=%d dedup=%d", n, got, gotDedup)
		})
	}
}
