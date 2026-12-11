package laporan_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

type fixtureLog struct {
	c           *sql.DB
	guru, admin uint64
}

func logBaru(t *testing.T) (*laporan.Layanan, *fixtureLog) {
	t.Helper()
	return logDengan(t, testdb.Baru(t))
}

func logDengan(t *testing.T, c *sql.DB) (*laporan.Layanan, *fixtureLog) {
	t.Helper()
	f := &fixtureLog{c: c}
	f.guru = exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-log','x','Guru Log','guru')")
	f.admin = exec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('admin-log','x','Admin Log','admin')")
	return laporan.Baru(c, akses.Baru(c)), f
}

// log menyisipkan satu baris dengan waktu eksplisit agar urutan dan filter tanggal deterministik.
func (f *fixtureLog) log(t *testing.T, pengguna uint64, aksi, waktu, detail string) uint64 {
	t.Helper()
	var pid any
	if pengguna != 0 {
		pid = pengguna
	}
	var det any
	if detail != "" {
		det = detail
	}
	return exec(t, f.c, "INSERT INTO log_aktivitas(pengguna_id,aksi,objek,objek_id,detail,ip,dibuat_pada) VALUES (?,?,?,?,?,?,?)",
		pid, aksi, "ujian", 5, det, "10.0.0.1", waktu)
}

var adminLog = auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

func TestLog_HanyaAdmin(t *testing.T) {
	l, f := logBaru(t)
	for _, p := range []auth.Pelaku{
		{ID: f.guru, Peran: auth.PeranGuru},
		{ID: 3, Peran: auth.PeranSiswa},
	} {
		if _, err := l.DaftarLog(context.Background(), p, laporan.FilterLog{}); !errors.Is(err, akses.ErrTidakBerwenang) {
			t.Fatalf("peran %s: err = %v, harap ErrTidakBerwenang", p.Peran, err)
		}
		if _, err := l.PelakuLog(context.Background(), p); !errors.Is(err, akses.ErrTidakBerwenang) {
			t.Fatalf("PelakuLog peran %s: err = %v", p.Peran, err)
		}
	}
	if _, err := l.DaftarLog(context.Background(), adminLog, laporan.FilterLog{}); err != nil {
		t.Fatal(err)
	}
}

func TestLog_Filter(t *testing.T) {
	l, f := logBaru(t)
	f.log(t, f.guru, "soal.buat", "2026-12-01 08:00:00", `{"jumlah":1}`)
	f.log(t, f.admin, "siswa.impor", "2026-12-02 23:59:30", "")
	f.log(t, f.admin, "siswa.hapus", "2026-12-03 09:00:00", "")
	f.log(t, 0, "login.gagal", "2026-12-03 10:00:00", `{"peran":"staf"}`)
	f.log(t, 0, "logout", "2026-12-03 11:00:00", "")
	ctx := context.Background()

	hitung := func(fl laporan.FilterLog) int {
		t.Helper()
		h, err := l.DaftarLog(ctx, adminLog, fl)
		if err != nil {
			t.Fatal(err)
		}
		return h.Total
	}
	if n := hitung(laporan.FilterLog{}); n != 5 {
		t.Fatalf("tanpa filter = %d", n)
	}
	if n := hitung(laporan.FilterLog{PenggunaID: f.admin}); n != 2 {
		t.Fatalf("pelaku admin = %d, harap 2", n)
	}
	if n := hitung(laporan.FilterLog{Kelompok: "siswa"}); n != 2 {
		t.Fatalf("kelompok siswa = %d, harap 2", n)
	}
	if n := hitung(laporan.FilterLog{Kelompok: "login"}); n != 1 {
		t.Fatalf("kelompok login = %d, harap 1", n)
	}
	if n := hitung(laporan.FilterLog{Kelompok: "logout"}); n != 1 {
		t.Fatalf("kelompok logout = %d, harap 1", n)
	}
	// tanggal akhir ikut: 2 Desember 23:59:30 harus masuk bila Sampai = 2026-12-02
	if n := hitung(laporan.FilterLog{Dari: "2026-12-02", Sampai: "2026-12-02"}); n != 1 {
		t.Fatalf("hari 2 Des = %d, harap 1 (hari terakhir ikut)", n)
	}
	if n := hitung(laporan.FilterLog{Dari: "2026-12-03"}); n != 3 {
		t.Fatalf("mulai 3 Des = %d, harap 3", n)
	}
	for _, buruk := range []laporan.FilterLog{
		{Kelompok: "x'; DROP TABLE log_aktivitas;--"},
		{Kelompok: "tidakada"},
		{Dari: "kemarin"},
		{Dari: "2026-12-05", Sampai: "2026-12-01"},
	} {
		if _, err := l.DaftarLog(ctx, adminLog, buruk); !errors.Is(err, galat.ErrTidakValid) {
			t.Fatalf("filter %+v: err = %v, harap ErrTidakValid", buruk, err)
		}
	}
}

func TestLog_PaginasiDanUrutan(t *testing.T) {
	l, f := logBaru(t)
	for i := 0; i < 120; i++ {
		// 10 baris pertama berwaktu sama persis: urutan harus stabil lewat id menurun
		w := fmt.Sprintf("2026-12-01 08:%02d:00", i/2%60)
		f.log(t, f.admin, "kelas.buat", w, "")
	}
	ctx := context.Background()
	lihat := map[uint64]bool{}
	var urutan []uint64
	for hal := 1; hal <= 3; hal++ {
		h, err := l.DaftarLog(ctx, adminLog, laporan.FilterLog{Halaman: hal})
		if err != nil {
			t.Fatal(err)
		}
		if h.Total != 120 || h.JumlahHalaman != 3 || h.Halaman != hal {
			t.Fatalf("hal %d: total=%d jumlah=%d halaman=%d", hal, h.Total, h.JumlahHalaman, h.Halaman)
		}
		want := 50
		if hal == 3 {
			want = 20
		}
		if len(h.Baris) != want {
			t.Fatalf("hal %d: %d baris, harap %d", hal, len(h.Baris), want)
		}
		for _, b := range h.Baris {
			if lihat[b.ID] {
				t.Fatalf("baris %d muncul dua kali", b.ID)
			}
			lihat[b.ID] = true
			urutan = append(urutan, b.ID)
		}
	}
	for i := 1; i < len(urutan); i++ {
		a, b := urutan[i-1], urutan[i]
		if a == b {
			t.Fatal("duplikat")
		}
	}
	// halaman di luar jangkauan dijepit ke halaman terakhir
	h, err := l.DaftarLog(ctx, adminLog, laporan.FilterLog{Halaman: 99})
	if err != nil || h.Halaman != 3 {
		t.Fatalf("halaman 99: %v halaman=%d", err, h.Halaman)
	}
}

func TestLog_PelakuTerhapusDanDetailAman(t *testing.T) {
	l, f := logBaru(t)
	hantu := exec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('hantu','x','Guru Hantu','guru')")
	f.log(t, hantu, "soal.buat", "2026-12-01 08:00:00", "")
	exec(t, f.c, "DELETE FROM pengguna WHERE id = ?", hantu)
	f.log(t, f.admin, "ujian.buat", "2026-12-01 09:00:00",
		`{"judul":"<script>alert(1)</script>","password":"rahasia1","pin_baru":"123456","token":"tkn","jumlah":3}`)
	h, err := l.DaftarLog(context.Background(), adminLog, laporan.FilterLog{})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Baris) != 2 {
		t.Fatalf("baris = %d", len(h.Baris))
	}
	ujian, soal := h.Baris[0], h.Baris[1]
	if soal.NamaPengguna != "" || soal.Aksi != "soal.buat" {
		t.Fatalf("pelaku terhapus harus tetap tampil dengan nama kosong: %+v", soal)
	}
	for _, rahasia := range []string{"rahasia1", "123456", "tkn"} {
		if strings.Contains(ujian.Ringkasan, rahasia) {
			t.Fatalf("ringkasan memuat %q: %q", rahasia, ujian.Ringkasan)
		}
	}
	if !strings.Contains(ujian.Ringkasan, "jumlah: 3") || !strings.Contains(ujian.Ringkasan, "<script>") {
		t.Fatalf("ringkasan = %q (escape adalah tugas template, teks mentah harus utuh)", ujian.Ringkasan)
	}
	if len([]rune(ujian.Ringkasan)) > 120 {
		t.Fatalf("ringkasan > 120 karakter: %d", len([]rune(ujian.Ringkasan)))
	}
}

func TestLog_StatementKonstan(t *testing.T) {
	c, h := testdb.BaruHitung(t)
	l, f := logDengan(t, c)
	ctx := context.Background()
	ukur := func() int64 {
		return h.Ukur(func() {
			if _, err := l.DaftarLog(ctx, adminLog, laporan.FilterLog{}); err != nil {
				t.Fatal(err)
			}
		})
	}
	f.log(t, f.admin, "kelas.buat", "2026-12-01 08:00:00", "")
	sedikit := ukur()
	for i := 0; i < 49; i++ {
		f.log(t, f.admin, "kelas.buat", "2026-12-01 08:00:00", `{"a":1}`)
	}
	banyak := ukur()
	if sedikit != banyak || banyak > 3 {
		t.Fatalf("statement 1 baris = %d, 50 baris = %d; harap sama dan <= 3 (tanpa N+1)", sedikit, banyak)
	}
}

func TestLog_KelompokDanAksi(t *testing.T) {
	if got := laporan.LabelAksi("login.berhasil"); got != "masuk" {
		t.Fatalf("label login.berhasil = %q", got)
	}
	if got := laporan.LabelAksi("aksi.baru.entah"); got != "aksi.baru.entah" {
		t.Fatalf("aksi tak dikenal harus apa adanya, got %q", got)
	}
	if len(laporan.KelompokLog()) < 10 {
		t.Fatalf("KelompokLog terlalu sedikit: %v", laporan.KelompokLog())
	}
}

func TestAktivitasTerbaru_TanpaLoginDanLogout(t *testing.T) {
	l, f := logBaru(t)
	f.log(t, f.admin, "kelas.buat", "2026-12-01 08:00:00", "")
	f.log(t, 0, "login.berhasil", "2026-12-01 09:00:00", "")
	f.log(t, 0, "login.gagal", "2026-12-01 09:01:00", "")
	f.log(t, 0, "logout", "2026-12-01 09:02:00", "")
	got, err := l.AktivitasTerbaru(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Aksi != "kelas.buat" {
		t.Fatalf("beranda tidak boleh dibanjiri kejadian login: %+v", got)
	}
}

func TestLog_RingkasanPerKelompok(t *testing.T) {
	l, f := logBaru(t)
	ctx := context.Background()
	f.log(t, f.admin, "kelas.buat", "2026-12-01 08:00:00", "")
	f.log(t, f.admin, "kelas.ubah", "2026-12-02 08:00:00", "")
	f.log(t, f.admin, "kelas.hapus", "2026-12-03 08:00:00", "")
	f.log(t, f.admin, "login.berhasil", "2026-12-03 09:00:00", "")
	f.log(t, 0, "logout", "2026-12-03 10:00:00", "")
	f.log(t, f.admin, "aksi.asing", "2026-12-03 11:00:00", "")

	got, err := l.RingkasanLog(ctx, adminLog, laporan.FilterLog{Kelompok: "login"})
	if err != nil {
		t.Fatal(err)
	}
	want := []laporan.RingkasKelompok{{Kelompok: "kelas", Jumlah: 3}, {Kelompok: "login", Jumlah: 1}, {Kelompok: "logout", Jumlah: 1}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ringkasan = %v, harap %v (kelompok filter diabaikan, aksi asing dibuang)", got, want)
	}
	got, err = l.RingkasanLog(ctx, adminLog, laporan.FilterLog{Dari: "2026-12-03"})
	if err != nil || len(got) != 3 || got[0].Jumlah != 1 {
		t.Fatalf("filter tanggal: %v, %v", got, err)
	}
	if _, err := l.RingkasanLog(ctx, adminLog, laporan.FilterLog{Kelompok: "x"}); !errors.Is(err, galat.ErrTidakValid) {
		t.Fatalf("kelompok tak dikenal harus ErrTidakValid, got %v", err)
	}
	if _, err := l.RingkasanLog(ctx, auth.Pelaku{ID: 2, Peran: auth.PeranGuru}, laporan.FilterLog{}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru harus ditolak, got %v", err)
	}
}
