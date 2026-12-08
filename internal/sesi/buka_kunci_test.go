package sesi_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

func bukaSiap(t *testing.T) (*pelFixture, *sesi.LayananDB, auth.Pelaku) {
	t.Helper()
	f := pelBaru(t)
	l, p := tambahanLayanan(t, f.mulaiFixture)
	f.l = l
	pelBatas(t, f, 3)
	for _, j := range []string{sesi.JenisBlur, sesi.JenisCopyPaste, sesi.JenisKeluarFullscreen} {
		pelCatat(t, f, j)
	}
	return f, l, p
}
func bukaJumlah(t *testing.T, f *pelFixture, n int) {
	t.Helper()
	for _, tabel := range []string{"buka_kunci", "log_aktivitas"} {
		var jumlah int
		// Nama tabel berasal dari daftar tetap fixture, bukan masukan aplikasi.
		if err := f.c.QueryRow("SELECT COUNT(*) FROM " + tabel).Scan(&jumlah); err != nil {
			t.Fatal(err)
		}
		if jumlah != n {
			t.Fatalf("%s=%d ingin %d", tabel, jumlah, n)
		}
	}
}

type bukaTetap struct {
	token string
	batas time.Time
	menit int
	aktif sql.NullTime
}

func bukaBacaTetap(t *testing.T, f *pelFixture) bukaTetap {
	t.Helper()
	var v bukaTetap
	if err := f.c.QueryRow("SELECT device_token,batas_waktu,tambahan_menit,terakhir_aktif FROM sesi_ujian WHERE id=?", f.id).Scan(&v.token, &v.batas, &v.menit, &v.aktif); err != nil {
		t.Fatal(err)
	}
	return v
}
func TestBukaKunci_Berhasil(t *testing.T) {
	t.Parallel()
	f, l, p := bukaSiap(t)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET tambahan_menit=7,terakhir_aktif=NOW()-INTERVAL 2 MINUTE WHERE id=?", f.id)
	before := bukaBacaTetap(t, f)
	alasan := "Periksa perangkat"
	out, err := l.BukaKunci(context.Background(), p, f.id, " \t"+alasan+" \n")
	if err != nil || out.Status != sesi.StatusSedangUjian || out.Pelanggaran != 0 || out.SesiID != f.id {
		t.Fatalf("%+v %v", out, err)
	}
	if after := bukaBacaTetap(t, f); after != before {
		t.Fatalf("kolom berubah %+v -> %+v", before, after)
	}
	bukaJumlah(t, f, 1)
	pelJumlah(t, f, 3)
	var sid, oleh uint64
	var text string
	var waktu time.Time
	if err := f.c.QueryRow("SELECT sesi_id,oleh,alasan,dibuka_pada FROM buka_kunci").Scan(&sid, &oleh, &text, &waktu); err != nil {
		t.Fatal(err)
	}
	if sid != f.id || oleh != p.ID || text != alasan || waktu.IsZero() {
		t.Fatalf("%d %d %q %v", sid, oleh, text, waktu)
	}
	var actor, objekID uint64
	var aksi, objek string
	var raw []byte
	if err := f.c.QueryRow("SELECT pengguna_id,aksi,objek,objek_id,detail FROM log_aktivitas").Scan(&actor, &aksi, &objek, &objekID, &raw); err != nil {
		t.Fatal(err)
	}
	var detail map[string]any
	if err := json.Unmarshal(raw, &detail); err != nil {
		t.Fatal(err)
	}
	if actor != p.ID || aksi != "sesi.buka_kunci" || objek != "sesi" || objekID != f.id || len(detail) != 2 || detail["ujian_id"] != float64(f.u) || detail["alasan"] != alasan {
		t.Fatalf("audit %d %s %s %d %s", actor, aksi, objek, objekID, raw)
	}
}
func TestBukaKunci_Penolakan(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	l := sesi.BaruLayananDB(c, nil)
	for _, tc := range []struct {
		id     uint64
		alasan string
	}{{0, ""}, {1, strings.Repeat("é", 256)}} {
		var err error
		got := h.Ukur(func() { _, err = l.BukaKunci(context.Background(), auth.Pelaku{}, tc.id, tc.alasan) })
		if got != 0 || !errors.Is(err, sesi.ErrInputTidakSah) {
			t.Fatalf("%d %v", got, err)
		}
	}
	f := pelBaru(t)
	l, p := tambahanLayanan(t, f.mulaiFixture)
	f.l = l
	for _, tc := range []struct {
		nama, status  string
		hilang, habis bool
		want          error
	}{{"tidak_ada", "sedang_ujian", true, false, sesi.ErrSesiTidakAda}, {"aktif", "sedang_ujian", false, false, sesi.ErrTidakTerkunci}, {"belum", "belum_mulai", false, false, sesi.ErrTidakTerkunci}, {"selesai", "selesai", false, false, sesi.ErrSudahSelesai}, {"habis", "keluar_paksa", false, true, sesi.ErrWaktuHabis}} {
		t.Run(tc.nama, func(t *testing.T) {
			mulaiExec(t, f.c, "UPDATE sesi_ujian SET status=?,batas_waktu=NOW()+INTERVAL 1 HOUR WHERE id=?", tc.status, f.id)
			if tc.habis {
				mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 1 SECOND WHERE id=?", f.id)
			}
			before := autoBaca(t, f.mulaiFixture, f.id)
			id := f.id
			if tc.hilang {
				id += 999
			}
			out, err := l.BukaKunci(context.Background(), p, id, "")
			if err != tc.want || out != (sesi.Info{}) {
				t.Fatalf("%+v %v ingin %v", out, err, tc.want)
			}
			if tc.want == sesi.ErrTidakTerkunci && !errors.Is(err, galat.ErrKonflik) {
				t.Fatal(err)
			}
			if got := autoBaca(t, f.mulaiFixture, f.id); got != before {
				t.Fatalf("sesi berubah %+v", got)
			}
			bukaJumlah(t, f, 0)
		})
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa',batas_waktu=NOW()+INTERVAL 1 HOUR WHERE id=?", f.id)
	if _, err := l.BukaKunci(context.Background(), p, f.id, strings.Repeat("é", 255)); err != nil {
		t.Fatal(err)
	}
	var runeLen, byteLen int
	if err := f.c.QueryRow("SELECT CHAR_LENGTH(alasan),LENGTH(alasan) FROM buka_kunci").Scan(&runeLen, &byteLen); err != nil {
		t.Fatal(err)
	}
	if runeLen != 255 || byteLen != 510 {
		t.Fatalf("rune=%d byte=%d", runeLen, byteLen)
	}
}
func TestBukaKunci_Akses(t *testing.T) {
	t.Parallel()
	f, l, p := bukaSiap(t)
	lain := mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "guru-lain-bk", "x", "Guru Lain", "guru")
	before := autoBaca(t, f.mulaiFixture, f.id)
	if _, err := l.BukaKunci(context.Background(), auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, f.id, "cek"); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatal(err)
	}
	if got := autoBaca(t, f.mulaiFixture, f.id); got != before {
		t.Fatal("akses ditolak tapi sesi berubah")
	}
	bukaJumlah(t, f, 0)
	if _, err := l.BukaKunci(context.Background(), p, f.id, ""); err != nil {
		t.Fatal(err)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", f.id)
	if _, err := l.BukaKunci(context.Background(), auth.Pelaku{ID: f.g, Peran: auth.PeranAdmin}, f.id, ""); err != nil {
		t.Fatal(err)
	}
	bukaJumlah(t, f, 2)
}
func pelSetelahBukaKunciDomain(t *testing.T) {
	f, l, p := bukaSiap(t)
	// Lewatkan cooldown lama lewat SQL agar tes mengukur reset hitungan, bukan dedup A5.
	mulaiExec(t, f.c, "UPDATE pelanggaran SET dicatat_pada=NOW(3)-INTERVAL 4 SECOND WHERE sesi_id=?", f.id)
	if out, err := l.BukaKunci(context.Background(), p, f.id, ""); err != nil || out.Pelanggaran != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	for i, j := range []string{sesi.JenisBlur, sesi.JenisCopyPaste, sesi.JenisKeluarFullscreen} {
		out := pelCatat(t, f, j)
		want := sesi.StatusSedangUjian
		if i == 2 {
			want = sesi.StatusKeluarPaksa
		}
		if out.Diabaikan || out.Pelanggaran != i+1 || out.Status != want {
			t.Fatalf("catat %d: %+v", i, out)
		}
	}
	pelJumlah(t, f, 6)
}
func TestBukaKunci_ParalelDenganAutofinalize(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 1)[0]
	l, p := tambahanLayanan(t, f)
	ff := &pelFixture{f, a.id}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for range 20 {
		mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa',cara_selesai=NULL,selesai_pada=NULL,skor_otomatis=NULL,nilai_akhir=NULL WHERE id=?", a.id)
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		be := make(chan error, 1)
		ae := make(chan error, 1)
		go func() { ready <- struct{}{}; <-start; _, err := l.BukaKunci(ctx, p, a.id, ""); be <- err }()
		go func() { ready <- struct{}{}; <-start; _, err := l.Autofinalize(ctx, 10); ae <- err }()
		<-ready
		<-ready
		close(start)
		eb, ea := <-be, <-ae
		if ea != nil || (!errors.Is(eb, sesi.ErrWaktuHabis) && !errors.Is(eb, sesi.ErrSudahSelesai)) {
			t.Fatalf("buka=%v auto=%v", eb, ea)
		}
		// SKIP LOCKED boleh melewati sesi yang sebentar dipegang BukaKunci; putaran berikut mengambilnya.
		if _, err := l.Autofinalize(ctx, 10); err != nil {
			t.Fatal(err)
		}
		autoSah(t, f, a.id, sesi.CaraAutofinalizeKunci)
		bukaJumlah(t, ff, 0)
	}
}
func TestBukaKunci_DuaPengawasParalel(t *testing.T) {
	t.Parallel()
	f := pelBaru(t)
	l, p := tambahanLayanan(t, f.mulaiFixture)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for iter := 0; iter < 20; iter++ {
		mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", f.id)
		mulaiExec(t, f.c, "DELETE FROM buka_kunci")
		mulaiExec(t, f.c, "DELETE FROM log_aktivitas")
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		errs := make(chan error, 2)
		for range 2 {
			go func() { ready <- struct{}{}; <-start; _, err := l.BukaKunci(ctx, p, f.id, ""); errs <- err }()
		}
		<-ready
		<-ready
		close(start)
		sukses, ditolak := 0, 0
		for range 2 {
			err := <-errs
			if err == nil {
				sukses++
			} else if err == sesi.ErrTidakTerkunci {
				ditolak++
			} else {
				t.Fatalf("putaran %d: %v", iter, err)
			}
		}
		if sukses != 1 || ditolak != 1 {
			t.Fatalf("%d sukses %d ditolak", sukses, ditolak)
		}
		bukaJumlah(t, f, 1)
	}
}
func TestBukaKunci_Kueri(t *testing.T) {
	const statementGuru int64 = 7
	t.Parallel()
	for _, n := range []int{0, 30} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			c, h := testdb.BaruHitung(t)
			f := pelDari(t, mulaiBaruDari(t, c))
			l, p := tambahanLayanan(t, f.mulaiFixture)
			mulaiExec(t, c, "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", f.id)
			for range n {
				mulaiExec(t, c, "INSERT INTO pelanggaran(sesi_id,jenis,dicatat_pada) VALUES (?,?,NOW(3)-INTERVAL 1 MINUTE)", f.id, sesi.JenisBlur)
			}
			var out sesi.Info
			var err error
			got := h.Ukur(func() { out, err = l.BukaKunci(context.Background(), p, f.id, "") })
			if err != nil || out.Pelanggaran != 0 || got != statementGuru {
				t.Fatalf("n=%d statement=%d %+v %v", n, got, out, err)
			}
			t.Logf("lama=%d buka kunci guru=%d", n, got)
		})
	}
}
