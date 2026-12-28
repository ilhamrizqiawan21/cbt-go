package sesi_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

func paksaDari(t *testing.T, status string) {
	t.Helper()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	v := tambahanSeed(t, f, status)
	selesaiSeed(t, f, v.id)
	out, err := l.PaksaSelesai(context.Background(), oleh, v.id)
	if err != nil || out.Status != sesi.StatusSelesai || out.CaraSelesai != sesi.CaraPaksaPengawas {
		t.Fatalf("%+v %v", out, err)
	}
	got := tambahanBaca(t, f, v.id)
	if got.status != "selesai" || !got.selesai.Valid || !got.nilai.Valid || got.nilai.Int64 != 100 {
		t.Fatalf("%+v", got)
	}
	tambahanLog(t, f, "sesi.paksa_selesai", "sesi", v.id, map[string]any{"ujian_id": f.u, "status_asal": status})
}
func TestPaksaSelesai_DariSedangUjian(t *testing.T) { t.Parallel(); paksaDari(t, "sedang_ujian") }
func TestPaksaSelesai_DariKeluarPaksa(t *testing.T) { t.Parallel(); paksaDari(t, "keluar_paksa") }
func TestPaksaSelesai_Penolakan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama, status     string
		hilang, guruLain bool
		want             error
	}{
		{nama: "selesai", status: "selesai", want: sesi.ErrSudahSelesai}, {nama: "belumMulai", status: "belum_mulai", want: sesi.ErrSesiTidakAktif},
		{nama: "tidakAda", hilang: true, want: sesi.ErrSesiTidakAda}, {nama: "guruLain", guruLain: true, want: akses.ErrTidakBerwenang},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			t.Parallel()
			f := mulaiBaru(t)
			l, oleh := tambahanLayanan(t, f)
			status := tc.status
			if status == "" {
				status = "sedang_ujian"
			}
			v := tambahanSeed(t, f, status)
			before := tambahanBaca(t, f, v.id)
			id := v.id
			if tc.hilang {
				id += 1000
			}
			if tc.guruLain {
				oleh.ID += 1000
			}
			out, err := l.PaksaSelesai(context.Background(), oleh, id)
			if !errors.Is(err, tc.want) || out != (sesi.Info{}) {
				t.Fatalf("%+v %v", out, err)
			}
			if tambahanBaca(t, f, v.id) != before {
				t.Fatal("sesi berubah")
			}
			tambahanTanpaLog(t, f)
		})
	}
	if _, err := sesi.BaruLayananDB(nil, nil).PaksaSelesai(context.Background(), auth.Pelaku{}, 0); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestPaksaSelesai_ParalelDenganSelesaiSiswa(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for putaran := range 20 {
		v := tambahanSeed(t, f, "sedang_ujian")
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		type hasil struct {
			info sesi.Info
			err  error
			cara sesi.CaraSelesai
		}
		out := make(chan hasil, 2)
		go func() {
			ready <- struct{}{}
			<-start
			info, err := l.PaksaSelesai(ctx, oleh, v.id)
			out <- hasil{info, err, sesi.CaraPaksaPengawas}
		}()
		go func() {
			ready <- struct{}{}
			<-start
			info, err := l.Selesai(ctx, v.p, v.id)
			out <- hasil{info, err, sesi.CaraSiswa}
		}()
		<-ready
		<-ready
		close(start)
		a, b := <-out, <-out
		if a.err != nil {
			a, b = b, a
		}
		if a.err != nil || !errors.Is(b.err, sesi.ErrSudahSelesai) || a.info.CaraSelesai != a.cara {
			t.Fatalf("putaran %d: %+v %+v", putaran, a, b)
		}
		var cara string
		var logs int
		if err := f.c.QueryRow("SELECT cara_selesai FROM sesi_ujian WHERE id=?", v.id).Scan(&cara); err != nil {
			t.Fatal(err)
		}
		if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='sesi.paksa_selesai' AND objek_id=?", v.id).Scan(&logs); err != nil {
			t.Fatal(err)
		}
		wantLogs := 0
		if a.cara == sesi.CaraPaksaPengawas {
			wantLogs = 1
		}
		if cara != string(a.cara) || logs != wantLogs || !tambahanBaca(t, f, v.id).nilai.Valid {
			t.Fatalf("cara %s, log %d", cara, logs)
		}
	}
}
func TestPaksaSelesai_PenilaianGagalRollback(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	v := tambahanSeed(t, f, "keluar_paksa")
	before := tambahanBaca(t, f, v.id)
	f.hapusSoalFixture(t)
	mulaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,kunci,bobot) VALUES (?,1,'pg',?,?,2)", f.u, "Soal rusak", `{}`)
	out, err := l.PaksaSelesai(context.Background(), oleh, v.id)
	if err == nil || out != (sesi.Info{}) {
		t.Fatalf("%+v %v", out, err)
	}
	if tambahanBaca(t, f, v.id) != before {
		t.Fatal("rollback gagal")
	}
	tambahanTanpaLog(t, f)
}
func TestPaksaSelesai_AuditGagalRollback(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := tambahanLayanan(t, f)
	v := tambahanSeed(t, f, "sedang_ujian")
	before := tambahanBaca(t, f, v.id)
	out, err := l.PaksaSelesai(context.Background(), auth.Pelaku{ID: f.g + 1000, Peran: auth.PeranAdmin}, v.id)
	if err == nil || out != (sesi.Info{}) {
		t.Fatalf("%+v %v", out, err)
	}
	if tambahanBaca(t, f, v.id) != before {
		t.Fatal("rollback gagal")
	}
	tambahanTanpaLog(t, f)
}
