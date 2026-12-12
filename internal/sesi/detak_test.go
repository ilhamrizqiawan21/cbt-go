package sesi_test

import (
	"cbt-go/internal/sesi"
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func detakBaca(t *testing.T, f *mulaiFixture, id uint64) sql.NullTime {
	t.Helper()
	var v sql.NullTime
	if err := f.c.QueryRow("SELECT terakhir_aktif FROM sesi_ujian WHERE id=?", id).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}
func TestDetak_MenulisLaluDibatasi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := f.mulai(t).SesiID
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NULL WHERE id=?", id)
	if err := f.l.Detak(context.Background(), f.p, id); err != nil {
		t.Fatal(err)
	}
	if !detakBaca(t, f, id).Valid {
		t.Fatal("detak kosong")
	}
	for _, detik := range []int{5, 20} {
		mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL ? SECOND WHERE id=?", detik, id)
		before := detakBaca(t, f, id)
		if err := f.l.Detak(context.Background(), f.p, id); err != nil {
			t.Fatal(err)
		}
		after := detakBaca(t, f, id)
		if (detik == 5 && before != after) || (detik == 20 && !after.Time.After(before.Time)) {
			t.Fatalf("%d: %v -> %v", detik, before, after)
		}
	}
}
func TestDetak_Penolakan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama, ubah   string
		lain, hilang bool
		want         error
	}{
		{"TokenLama", "UPDATE sesi_ujian SET device_token=NULL WHERE id=?", false, false, sesi.ErrTokenLama},
		{"SiswaLain", "", true, false, sesi.ErrSesiTidakAda},
		{"TidakAda", "", false, true, sesi.ErrSesiTidakAda},
		{"SesiSelesai", "UPDATE sesi_ujian SET status='selesai' WHERE id=?", false, false, sesi.ErrSesiTidakAktif},
		{"KeluarPaksa", "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", false, false, sesi.ErrSesiTidakAktif},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			f := mulaiBaru(t)
			id := f.mulai(t).SesiID
			if tc.ubah != "" {
				mulaiExec(t, f.c, tc.ubah, id)
			}
			before := detakBaca(t, f, id)
			p := f.p
			target := id
			if tc.lain {
				p.SiswaID++
			}
			if tc.hilang {
				target++
			}
			if err := f.l.Detak(context.Background(), p, target); !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if detakBaca(t, f, id) != before {
				t.Fatal("detak penolakan ditulis")
			}
		})
	}
}
func TestDetak_HashKosong(t *testing.T) {
	if err := sesi.BaruLayananDB(nil, nil).Detak(context.Background(), sesi.Perangkat{}, 1); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestDetak_Paralel(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := f.mulai(t).SesiID
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	start := make(chan struct{})
	ready := make(chan struct{}, 20)
	out := make(chan error, 20)
	for range 20 {
		go func() { ready <- struct{}{}; <-start; out <- f.l.Detak(ctx, f.p, id) }()
	}
	for range 20 {
		<-ready
	}
	close(start)
	for range 20 {
		if err := <-out; err != nil {
			t.Fatal(err)
		}
	}
	if !detakBaca(t, f, id).Valid {
		t.Fatal("detak kosong")
	}
}

func jejakBaca(t *testing.T, f *mulaiFixture, id uint64) (jumlah, terlama int) {
	t.Helper()
	if err := f.c.QueryRow("SELECT putus_jumlah,putus_terlama_detik FROM sesi_ujian WHERE id=?", id).Scan(&jumlah, &terlama); err != nil {
		t.Fatal(err)
	}
	return
}

// Detak sesudah jeda lebih dari 3*JedaDetak dicatat sebagai putus; jeda normal tidak.
func TestDetak_CatatPutus(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := f.mulai(t).SesiID
	ctx := context.Background()

	mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NULL WHERE id=?", id)
	if err := f.l.Detak(ctx, f.p, id); err != nil {
		t.Fatal(err)
	}
	if n, _ := jejakBaca(t, f, id); n != 0 {
		t.Fatalf("detak pertama dihitung putus: %d", n)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 30 SECOND WHERE id=?", id)
	if err := f.l.Detak(ctx, f.p, id); err != nil {
		t.Fatal(err)
	}
	if n, _ := jejakBaca(t, f, id); n != 0 {
		t.Fatalf("jeda 30 detik dihitung putus: %d", n)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 200 SECOND WHERE id=?", id)
	if err := f.l.Detak(ctx, f.p, id); err != nil {
		t.Fatal(err)
	}
	n, lama := jejakBaca(t, f, id)
	if n != 1 || lama < 199 || lama > 205 {
		t.Fatalf("putus=%d terlama=%d, ingin 1 dan sekitar 200", n, lama)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 90 SECOND WHERE id=?", id)
	if err := f.l.Detak(ctx, f.p, id); err != nil {
		t.Fatal(err)
	}
	n, lama = jejakBaca(t, f, id)
	if n != 2 || lama < 199 || lama > 205 {
		t.Fatalf("putus=%d terlama=%d, ingin 2 dan terlama tetap sekitar 200", n, lama)
	}
}
