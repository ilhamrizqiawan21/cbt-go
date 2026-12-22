package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/ujian"
)

type dasborPalsu struct {
	status    map[uint64]laporan.StatusUjian
	aktivitas []laporan.Aktivitas
	err       error
	errAkt    error
	diminta   []uint64
	batasAkt  int
}

func (d *dasborPalsu) StatusUjian(_ context.Context, ids []uint64) (map[uint64]laporan.StatusUjian, error) {
	d.diminta = append([]uint64(nil), ids...)
	return d.status, d.err
}

func (d *dasborPalsu) AktivitasTerbaru(_ context.Context, batas int) ([]laporan.Aktivitas, error) {
	d.batasAkt = batas
	return d.aktivitas, d.errAkt
}

func TestBeranda_Dasbor(t *testing.T) {
	kini := time.Date(2026, 12, 8, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	penyimpan := &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
		"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin},
		"tok-guru":  {ID: 2, Nama: "Guru Uji", Peran: auth.PeranGuru},
	}}
	daftar := []ujian.Ujian{
		{ID: 1, Judul: "PTS Matematika", Mulai: kini.Add(-30 * time.Minute), Selesai: kini.Add(42 * time.Minute)},
		{ID: 2, Judul: "PTS Bahasa Besok", Mulai: kini.Add(24 * time.Hour), Selesai: kini.Add(26 * time.Hour)},
		{ID: 3, Judul: "PTS IPA Kemarin", Mulai: kini.Add(-26 * time.Hour), Selesai: kini.Add(-24 * time.Hour)},
		{ID: 4, Judul: "PTS Siap Lusa", Mulai: kini.Add(48 * time.Hour), Selesai: kini.Add(49 * time.Hour)},
	}
	dasbor := &dasborPalsu{
		status: map[uint64]laporan.StatusUjian{
			1: {Peserta: 40, Mengerjakan: 20, Terkunci: 2, Selesai: 10, BelumMulai: 8, Online: 21, Pelanggaran: 7, JumlahSoal: 30, JumlahKelas: 2, NamaKelas: "VIII A, VIII B"},
			2: {Peserta: 0, JumlahSoal: 0, JumlahKelas: 0},
			3: {Peserta: 32, Selesai: 30, BelumMulai: 2, MenungguEssay: 5, RataNilai: 78, AdaNilai: true, JumlahSoal: 25, JumlahKelas: 1},
			4: {Peserta: 30, BelumMulai: 30, JumlahSoal: 20, JumlahKelas: 1},
		},
		aktivitas: []laporan.Aktivitas{
			{ID: 9, Aksi: "ujian.buat", NamaPengguna: "Guru Uji", Waktu: kini.Add(-3 * time.Minute)},
			{ID: 8, Aksi: "siswa.impor", Waktu: kini.Add(-2 * time.Hour)},
		},
	}
	deps := halaman.Deps{Penyimpan: penyimpan, Ujian: &ujianPalsu{daftar: daftar}, Jam: func() time.Time { return kini }, Dasbor: dasbor}

	ambil := func(t *testing.T, d halaman.Deps, path, tok string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
		rec := httptest.NewRecorder()
		siapkanRouter(t, d).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200: %s", rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}

	t.Run("admin: kemajuan peserta ujian berlangsung", func(t *testing.T) {
		body := ambil(t, deps, "/admin", "tok-admin")
		if len(dasbor.diminta) != 4 {
			t.Fatalf("status diminta untuk %v, harap semua 4 ujian", dasbor.diminta)
		}
		b := potongBagian(t, body, `id="judul-berlangsung"`)
		for _, harap := range []string{
			"PTS Matematika", "10 selesai · 20 mengerjakan · 2 terkunci · 8 belum mulai", "Kelas VIII A, VIII B · ",
			"42 menit lagi", `/admin/ujian/1/monitor`,
			// Batang bertumpuk: selesai 25%, mengerjakan 50%, terkunci 5% mulai di 75%.
			`class="bagian-selesai" x="0%" width="25%"`, `class="bagian-mengerjakan" x="25%" width="50%"`,
			`class="bagian-terkunci" x="75%" width="5%"`, `class="bagian-belum" x="80%" width="20%"`,
			// Ringkasan lintas ujian berlangsung.
			"20 siswa mengerjakan", "21 online", "7 pelanggaran", `href="/admin/pelanggaran"`,
			`aria-label="10 dari 40 peserta selesai di semua ujian berlangsung"`,
		} {
			if !strings.Contains(b, harap) {
				t.Fatalf("bagian berlangsung tidak memuat %s:\n%s", harap, b)
			}
		}
	})

	t.Run("guru: progres penilaian essay", func(t *testing.T) {
		b := potongBagian(t, ambil(t, deps, "/guru", "tok-guru"), `id="judul-essay-beranda"`)
		// 30 lembar selesai, 5 menunggu: 25 dinilai (83%). Ujian tanpa essay menunggu tidak dihitung.
		for _, harap := range []string{"5 lembar lagi", "25 dari 30 lembar sudah dinilai", `class="bagian-selesai" x="0%" width="83%"`} {
			if !strings.Contains(b, harap) {
				t.Fatalf("kartu essay tidak memuat %s:\n%s", harap, b)
			}
		}
	})

	t.Run("admin: daftar perlu tindakan", func(t *testing.T) {
		body := ambil(t, deps, "/admin", "tok-admin")
		b := potongBagian(t, body, `id="judul-tindakan"`)
		for _, harap := range []string{
			"2 siswa terkunci", `/admin/ujian/1/monitor`,
			"5 essay menunggu nilai", `/admin/ujian/3/nilai-essay`,
			"PTS Bahasa Besok", "Belum ada soal", `/admin/ujian/2/soal`, "Belum ada kelas peserta", ", besok<",
			`data-angka="tindakan">3<`,
		} {
			if !strings.Contains(b, harap) {
				t.Fatalf("perlu tindakan tidak memuat %s:\n%s", harap, b)
			}
		}
		if strings.Contains(b, "PTS Siap Lusa") {
			t.Fatal("ujian yang sudah siap tidak boleh masuk perlu tindakan")
		}
	})

	t.Run("admin: kesiapan jadwal dan hasil ujian selesai", func(t *testing.T) {
		body := ambil(t, deps, "/admin", "tok-admin")
		m := potongBagian(t, body, `id="judul-mendatang"`)
		if !strings.Contains(m, "Siap") || !strings.Contains(m, "Belum ada soal") {
			t.Fatalf("kesiapan jadwal tidak tampil:\n%s", m)
		}
		s := potongBagian(t, body, `id="judul-selesai"`)
		if !strings.Contains(s, "Rata-rata 78 · 30 dari 32 selesai") || !strings.Contains(s, "5 essay menunggu") {
			t.Fatalf("hasil ujian selesai tidak tampil:\n%s", s)
		}
	})

	t.Run("admin: aktivitas terbaru", func(t *testing.T) {
		b := potongBagian(t, ambil(t, deps, "/admin", "tok-admin"), `id="judul-aktivitas"`)
		for _, harap := range []string{"Guru Uji", "Membuat ujian", "3 menit lalu", "Sistem", "Mengimpor siswa", "2 jam lalu"} {
			if !strings.Contains(b, harap) {
				t.Fatalf("aktivitas tidak memuat %s:\n%s", harap, b)
			}
		}
	})

	t.Run("guru: perlu tindakan tanpa aktivitas admin", func(t *testing.T) {
		body := ambil(t, deps, "/guru", "tok-guru")
		if strings.Contains(body, `id="judul-aktivitas"`) {
			t.Fatal("guru tidak boleh melihat log aktivitas")
		}
		for _, larang := range []string{"Tambah ujian", "Jadwalkan ujian", "Atur kelas", "Belum ada kelas peserta", `class="cari-menu"`} {
			if strings.Contains(body, larang) {
				t.Fatalf("beranda guru tidak boleh memuat %q", larang)
			}
		}
		for _, harap := range []string{`href="/guru/perlu-dinilai"`, `href="/guru/profil"`} {
			if !strings.Contains(body, harap) {
				t.Fatalf("beranda guru kurang %q", harap)
			}
		}
		if !strings.Contains(potongBagian(t, body, `id="judul-tindakan"`), `/guru/ujian/3/nilai-essay`) {
			t.Fatal("tindakan guru harus memakai awalan /guru")
		}
	})

	t.Run("semua beres menampilkan state kosong", func(t *testing.T) {
		d := deps
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{daftar[3]}}
		b := potongBagian(t, ambil(t, d, "/admin", "tok-admin"), `id="judul-tindakan"`)
		if !strings.Contains(b, "Tidak ada yang perlu ditindaklanjuti") {
			t.Fatalf("state kosong tindakan tidak tampil:\n%s", b)
		}
	})

	t.Run("galat dasbor tidak menjatuhkan beranda", func(t *testing.T) {
		d := deps
		d.Dasbor = &dasborPalsu{err: errors.New("db putus"), errAkt: errors.New("db putus")}
		body := ambil(t, d, "/admin", "tok-admin")
		if !strings.Contains(body, "PTS Matematika") {
			t.Fatal("ujian berlangsung tetap harus tampil")
		}
		if !strings.Contains(potongBagian(t, body, `id="judul-tindakan"`), "Status peserta gagal dimuat") {
			t.Fatal("galat dasbor harus diberitahukan")
		}
		if !strings.Contains(potongBagian(t, body, `id="judul-aktivitas"`), "Aktivitas gagal dimuat") {
			t.Fatal("galat aktivitas harus diberitahukan")
		}
	})
}
