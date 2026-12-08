package sesi_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

type tambahanSesi struct {
	id uint64
	p  sesi.Perangkat
}

func tambahanLayanan(t *testing.T, f *mulaiFixture) (*sesi.LayananDB, auth.Pelaku) {
	t.Helper()
	mulaiExec(t, f.c, "INSERT INTO guru_mapel(pengguna_id,mapel_id) SELECT ?,mapel_id FROM ujian WHERE id=?", f.g, f.u)
	return sesi.BaruLayananDB(f.c, akses.Baru(f.c)), auth.Pelaku{ID: f.g, Peran: auth.PeranGuru}
}

func tambahanSeed(t *testing.T, f *mulaiFixture, status string) tambahanSesi {
	t.Helper()
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM siswa").Scan(&n); err != nil {
		t.Fatal(err)
	}
	sid := mulaiExec(t, f.c, "INSERT INTO siswa(nis,nama,kelas_id,pin_hash) VALUES (?,?,?,?)", fmt.Sprintf("tambahan-%d", n), "Siswa Uji", f.k, "tidak-dipakai")
	p := sesi.Perangkat{SiswaID: sid, DeviceHash: mulaiHash(fmt.Sprintf("tambahan-%d", sid))}
	id := mulaiExec(t, f.c, `INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,seed_acak,mulai_pada,batas_waktu)
 VALUES (?,?,?,?,1,NOW(),NOW()+INTERVAL 30 MINUTE)`, f.u, sid, status, p.DeviceHash)
	return tambahanSesi{id, p}
}

type tambahanSimpan struct {
	batas   time.Time
	menit   int
	status  string
	selesai sql.NullTime
	nilai   sql.NullInt64
}

func tambahanBaca(t *testing.T, f *mulaiFixture, id uint64) tambahanSimpan {
	t.Helper()
	var v tambahanSimpan
	if err := f.c.QueryRow("SELECT batas_waktu,tambahan_menit,status,selesai_pada,nilai_akhir FROM sesi_ujian WHERE id=?", id).Scan(&v.batas, &v.menit, &v.status, &v.selesai, &v.nilai); err != nil {
		t.Fatal(err)
	}
	return v
}
func tambahanLog(t *testing.T, f *mulaiFixture, aksi string, objek string, id uint64, want map[string]any) {
	t.Helper()
	var jumlah int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas").Scan(&jumlah); err != nil {
		t.Fatal(err)
	}
	if jumlah != 1 {
		t.Fatalf("log = %d, ingin 1", jumlah)
	}
	var actor uint64
	var gotObjek string
	var gotID uint64
	var raw []byte
	if err := f.c.QueryRow("SELECT pengguna_id,objek,objek_id,detail FROM log_aktivitas WHERE aksi=?", aksi).Scan(&actor, &gotObjek, &gotID, &raw); err != nil {
		t.Fatal(err)
	}
	if actor != f.g || gotObjek != objek || gotID != id {
		t.Fatalf("audit %d %s %d", actor, gotObjek, gotID)
	}
	var detail map[string]any
	if err := json.Unmarshal(raw, &detail); err != nil {
		t.Fatal(err)
	}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var normalized map[string]any
	if err := json.Unmarshal(expected, &normalized); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(detail) != fmt.Sprint(normalized) {
		t.Fatalf("detail %s, ingin %s", raw, expected)
	}
}
func tambahanTanpaLog(t *testing.T, f *mulaiFixture) {
	t.Helper()
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("log = %d", n)
	}
}

func TestTambahWaktu_PerSesi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	a, b := tambahanSeed(t, f, "sedang_ujian"), tambahanSeed(t, f, "sedang_ujian")
	before, other := tambahanBaca(t, f, a.id), tambahanBaca(t, f, b.id)
	out, err := l.TambahWaktu(context.Background(), oleh, sesi.Tambahan{UjianID: f.u, SesiID: a.id, Menit: 10})
	if err != nil || len(out) != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	after := tambahanBaca(t, f, a.id)
	if after.batas.Sub(before.batas) != 10*time.Minute || after.menit != 10 || out[0].SesiID != a.id || !out[0].BatasWaktu.Equal(after.batas) {
		t.Fatalf("%+v -> %+v, info %+v", before, after, out)
	}
	if got := tambahanBaca(t, f, b.id); got != other {
		t.Fatalf("sesi lain berubah: %+v", got)
	}
	tambahanLog(t, f, "sesi.tambah_waktu", "ujian", f.u, map[string]any{"sesi_id": a.id, "menit": 10, "jumlah": 1})
}
func TestTambahWaktu_SemuaSesi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	var all []tambahanSesi
	var before []tambahanSimpan
	for _, status := range []string{"sedang_ujian", "sedang_ujian", "sedang_ujian", "keluar_paksa", "belum_mulai", "selesai"} {
		v := tambahanSeed(t, f, status)
		all = append(all, v)
		before = append(before, tambahanBaca(t, f, v.id))
	}
	out, err := l.TambahWaktu(context.Background(), oleh, sesi.Tambahan{UjianID: f.u, Menit: 120})
	if err != nil || len(out) != 4 {
		t.Fatalf("%+v %v", out, err)
	}
	for i, v := range all {
		after := tambahanBaca(t, f, v.id)
		if i < 4 {
			if after.batas.Sub(before[i].batas) != 120*time.Minute || after.menit != 120 || out[i].SesiID != v.id || out[i].Status != sesi.Status(before[i].status) {
				t.Fatalf("sesi %d: %+v, %+v", v.id, after, out)
			}
		} else if after != before[i] {
			t.Fatalf("sesi inaktif berubah: %+v", after)
		}
	}
	tambahanLog(t, f, "sesi.tambah_waktu", "ujian", f.u, map[string]any{"sesi_id": 0, "menit": 120, "jumlah": 4})
}
func TestTambahWaktu_SudahLewatBatas(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	v := tambahanSeed(t, f, "sedang_ujian")
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 5 MINUTE WHERE id=?", v.id)
	out, err := l.TambahWaktu(context.Background(), oleh, sesi.Tambahan{UjianID: f.u, SesiID: v.id, Menit: 10})
	if err != nil || len(out) != 1 || out[0].SisaDetik <= 0 {
		t.Fatalf("%+v %v", out, err)
	}
	var sisa int
	if err := f.c.QueryRow("SELECT TIMESTAMPDIFF(SECOND,NOW(),batas_waktu) FROM sesi_ujian WHERE id=?", v.id).Scan(&sisa); err != nil {
		t.Fatal(err)
	}
	if sisa < 595 || sisa > 600 {
		t.Fatalf("sisa %d", sisa)
	}
}
func TestTambahWaktu_Penolakan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama, status                             string
		menit                                    int
		ujianKosong, ujianLain, hilang, guruLain bool
		want                                     error
	}{
		{nama: "menit0", menit: 0, want: sesi.ErrInputTidakSah}, {nama: "menit121", menit: 121, want: sesi.ErrInputTidakSah},
		{nama: "ujian0", menit: 1, ujianKosong: true, want: sesi.ErrInputTidakSah}, {nama: "ujianLain", menit: 1, ujianLain: true, want: sesi.ErrSesiTidakAda},
		{nama: "tidakAda", menit: 1, hilang: true, want: sesi.ErrSesiTidakAda}, {nama: "selesai", menit: 1, status: "selesai", want: sesi.ErrSudahSelesai},
		{nama: "belumMulai", menit: 1, status: "belum_mulai", want: sesi.ErrSesiTidakAktif}, {nama: "guruLain", menit: 1, guruLain: true, want: akses.ErrTidakBerwenang},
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
			p := sesi.Tambahan{UjianID: f.u, SesiID: v.id, Menit: tc.menit}
			if tc.ujianKosong {
				p.UjianID = 0
			}
			if tc.ujianLain {
				p.UjianID = mulaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) SELECT ?,mapel_id,guru_id,durasi_menit,mulai,selesai FROM ujian WHERE id=?", "Ujian Lain", f.u)
				oleh.Peran = auth.PeranAdmin
			}
			if tc.hilang {
				p.SesiID = v.id + 1000
			}
			if tc.guruLain {
				oleh.ID = f.g + 1000
			}
			out, err := l.TambahWaktu(context.Background(), oleh, p)
			if !errors.Is(err, tc.want) || out != nil {
				t.Fatalf("%+v %v, ingin %v", out, err, tc.want)
			}
			if tambahanBaca(t, f, v.id) != before {
				t.Fatal("sesi berubah")
			}
			tambahanTanpaLog(t, f)
		})
	}
	for _, p := range []sesi.Tambahan{{Menit: 1}, {UjianID: 1, Menit: 0}, {UjianID: 1, Menit: 121}} {
		if _, err := sesi.BaruLayananDB(nil, nil).TambahWaktu(context.Background(), auth.Pelaku{}, p); !errors.Is(err, sesi.ErrInputTidakSah) {
			t.Fatal(err)
		}
	}
}
func TestTambahWaktu_KosongTanpaLog(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	out, err := l.TambahWaktu(context.Background(), oleh, sesi.Tambahan{UjianID: f.u, Menit: 1})
	if err != nil || out == nil || len(out) != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	tambahanTanpaLog(t, f)
}
func TestTambahWaktu_ParalelDenganSelesai(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, oleh := tambahanLayanan(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	for putaran := range 20 {
		var all []tambahanSesi
		for range 10 {
			all = append(all, tambahanSeed(t, f, "sedang_ujian"))
		}
		start := make(chan struct{})
		ready := make(chan struct{}, 11)
		type hasil struct {
			info sesi.Info
			err  error
		}
		out := make(chan hasil, 10)
		added := make(chan error, 1)
		go func() {
			ready <- struct{}{}
			<-start
			_, err := l.TambahWaktu(ctx, oleh, sesi.Tambahan{UjianID: f.u, Menit: 1})
			added <- err
		}()
		for _, v := range all {
			go func() { ready <- struct{}{}; <-start; info, err := l.Selesai(ctx, v.p, v.id); out <- hasil{info, err} }()
		}
		for range 11 {
			<-ready
		}
		close(start)
		errTambah := <-added
		results := make([]hasil, 0, 10)
		for range 10 {
			results = append(results, <-out)
		}
		if errTambah != nil {
			t.Fatalf("putaran %d: %v", putaran, errTambah)
		}
		for _, r := range results {
			if r.err != nil {
				t.Fatalf("putaran %d: %v", putaran, r.err)
			}
			v := tambahanBaca(t, f, r.info.SesiID)
			if v.status != "selesai" || !v.selesai.Valid || !v.batas.Equal(r.info.BatasWaktu) {
				t.Fatalf("berubah setelah selesai: info %+v, db %+v", r.info, v)
			}
		}
	}
}
func TestTambahWaktu_AuditGagalRollback(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := tambahanLayanan(t, f)
	v := tambahanSeed(t, f, "sedang_ujian")
	before := tambahanBaca(t, f, v.id)
	out, err := l.TambahWaktu(context.Background(), auth.Pelaku{ID: f.g + 1000, Peran: auth.PeranAdmin}, sesi.Tambahan{UjianID: f.u, Menit: 1})
	if err == nil || out != nil {
		t.Fatalf("%+v %v", out, err)
	}
	if tambahanBaca(t, f, v.id) != before {
		t.Fatal("rollback gagal")
	}
	tambahanTanpaLog(t, f)
}

func TestTambahWaktu_KueriTetap(t *testing.T) {
	const (
		kueriTambahAdmin int64 = 5
		kueriTambahGuru  int64 = 6
	)
	ctx := context.Background()

	jalankan := func(pakaiAdmin bool, n int) int64 {
		t.Helper()
		c, h := testdb.BaruHitung(t)
		f := mulaiBaruDari(t, c)
		l, guru := tambahanLayanan(t, f)
		pelaku := guru
		if pakaiAdmin {
			adminID := mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "admin-tw-q", "tidak-dipakai", "Admin TW", "admin")
			pelaku = auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
		}
		for range n {
			tambahanSeed(t, f, "sedang_ujian")
		}

		var out []sesi.Info
		var err error
		jumlah := h.Ukur(func() {
			out, err = l.TambahWaktu(ctx, pelaku, sesi.Tambahan{UjianID: f.u, Menit: 10})
		})
		if err != nil {
			t.Fatalf("TambahWaktu (admin=%v, n=%d): %v", pakaiAdmin, n, err)
		}
		if len(out) != n {
			t.Fatalf("len(out) = %d, harap %d", len(out), n)
		}
		return jumlah
	}

	admin1 := jalankan(true, 1)
	admin30 := jalankan(true, 30)
	t.Logf("TambahWaktu admin statement: 1 sesi=%d, 30 sesi=%d", admin1, admin30)
	if admin1 != admin30 {
		t.Fatalf("admin statement tidak tetap: 1 sesi=%d != 30 sesi=%d", admin1, admin30)
	}
	if admin1 != kueriTambahAdmin {
		t.Fatalf("admin statement = %d, harap %d", admin1, kueriTambahAdmin)
	}

	guru1 := jalankan(false, 1)
	guru30 := jalankan(false, 30)
	t.Logf("TambahWaktu guru statement: 1 sesi=%d, 30 sesi=%d", guru1, guru30)
	if guru1 != guru30 {
		t.Fatalf("guru statement tidak tetap: 1 sesi=%d != 30 sesi=%d", guru1, guru30)
	}
	if guru1 != kueriTambahGuru {
		t.Fatalf("guru statement = %d, harap %d", guru1, kueriTambahGuru)
	}
}
