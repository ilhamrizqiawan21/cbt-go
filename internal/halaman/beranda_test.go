package halaman_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

type dasborPalsu struct {
	status    map[uint64]laporan.StatusUjian
	kelas     map[uint64][]laporan.StatusKelas
	errKelas  error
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

func (d *dasborPalsu) StatusKelas(_ context.Context, _ []uint64) (map[uint64][]laporan.StatusKelas, error) {
	return d.kelas, d.errKelas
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

	t.Run("ujian aktif tetap dihitung saat ada 300 jadwal berikutnya", func(t *testing.T) {
		d := deps
		semua := []ujian.Ujian{daftar[0]}
		for i := 0; i < 300; i++ {
			u := daftar[1]
			u.ID = uint64(20 + i)
			semua = append(semua, u)
		}
		pembaca := &dasborPalsu{}
		d.Dasbor = pembaca
		d.Ujian = &ujianPalsu{daftar: semua}
		ambil(t, d, "/admin", "tok-admin")
		for _, id := range pembaca.diminta {
			if id == daftar[0].ID {
				return
			}
		}
		t.Fatal("ujian aktif hilang dari permintaan status")
	})

	t.Run("nama mapel aktif unik walau dua ujian bersamaan", func(t *testing.T) {
		d := deps
		d.Mapel = &mapelPalsu{daftar: []master.Mapel{{ID: 7, Nama: "Matematika"}, {ID: 8, Nama: "IPA"}}}
		a, b, c := daftar[0], daftar[0], daftar[1]
		a.MapelID, b.MapelID, c.MapelID = 7, 7, 8
		b.ID = 5
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{a, b, c}}
		body := ambil(t, d, "/admin", "tok-admin")
		if !strings.Contains(body, "<strong>Matematika</strong>") || !strings.Contains(body, "2 sedang berlangsung") {
			t.Fatal("ringkasan harus menampilkan satu mapel dari dua ujian aktif")
		}
	})

	t.Run("jumlah ruang mengikuti daftar sekolah", func(t *testing.T) {
		d := deps
		ruang := &ruangPalsu{}
		d.Ruang = ruang
		for _, n := range []int{2, 3, 0} {
			ruang.daftar = make([]master.Ruang, n)
			if !strings.Contains(ambil(t, d, "/admin", "tok-admin"), fmt.Sprintf(`data-angka="ruang">%d<`, n)) {
				t.Fatalf("jumlah ruang seharusnya %d", n)
			}
		}
	})

	t.Run("admin: kemajuan peserta ujian berlangsung", func(t *testing.T) {
		body := ambil(t, deps, "/admin", "tok-admin")
		if len(dasbor.diminta) != 4 {
			t.Fatalf("status diminta untuk %v, harap semua 4 ujian", dasbor.diminta)
		}
		b := potongBagian(t, body, `id="judul-berlangsung"`)
		for _, harap := range []string{
			"PTS Matematika", "10 selesai · 20 mengerjakan · 2 terkunci · 8 belum mulai", "Kelas VIII A, VIII B",
			"42 menit lagi", `/admin/ujian/1/monitor`,
			// Batang bertumpuk: selesai 25%, mengerjakan 50%, terkunci 5% mulai di 75%.
			`class="bagian-selesai" x="0%" width="25%"`, `class="bagian-mengerjakan" x="25%" width="50%"`,
			`class="bagian-terkunci" x="75%" width="5%"`, `class="bagian-belum" x="80%" width="20%"`,
			// Ringkasan lintas ujian berlangsung.
			`data-pantau="mengerjakan">20<`, `data-pantau="online">21</span> online`, `data-pantau="pelanggaran">7<`, `href="/admin/pelanggaran"`,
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

	t.Run("admin: beranda ringkas tanpa blok perlu tindakan dan aktivitas", func(t *testing.T) {
		body := ambil(t, deps, "/admin", "tok-admin")
		for _, tidakAda := range []string{`id="judul-tindakan"`, `id="judul-aktivitas"`, `id="judul-selesai"`, `id="judul-grafik-jadwal"`} {
			if strings.Contains(body, tidakAda) {
				t.Fatalf("beranda admin tidak boleh lagi menampilkan blok lama %s", tidakAda)
			}
		}
		if !strings.Contains(body, `id="judul-pengawas"`) {
			t.Fatal("beranda admin harus menampilkan matriks pengawas ruang")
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

	t.Run("guru: essay tetap per ujian di perlu tindakan", func(t *testing.T) {
		d := deps
		lain := ujian.Ujian{ID: 5, Judul: "PTS Fisika Kemarin", Mulai: kini.Add(-50 * time.Hour), Selesai: kini.Add(-48 * time.Hour)}
		d.Ujian = &ujianPalsu{daftar: append(append([]ujian.Ujian(nil), daftar...), lain)}
		st := map[uint64]laporan.StatusUjian{}
		for k, v := range dasbor.status {
			st[k] = v
		}
		st[5] = laporan.StatusUjian{Peserta: 20, Selesai: 20, MenungguEssay: 8, JumlahSoal: 10, JumlahKelas: 1}
		d.Dasbor = &dasborPalsu{status: st}
		g := potongBagian(t, ambil(t, d, "/guru", "tok-guru"), `id="judul-tindakan"`)
		if !strings.Contains(g, "5 essay menunggu nilai") || !strings.Contains(g, "8 essay menunggu nilai") {
			t.Fatalf("guru harus melihat essay per ujian:\n%s", g)
		}
	})

	t.Run("guru: tidak melihat verifikasi admin", func(t *testing.T) {
		d := deps
		tenggat := kini.Add(20 * time.Hour)
		dd := append([]ujian.Ujian(nil), daftar...)
		dd = append(dd,
			ujian.Ujian{ID: 6, Judul: "Diajukan", Mulai: kini.Add(72 * time.Hour), Selesai: kini.Add(73 * time.Hour), StatusSoal: ujian.StatusSoalDiajukan},
			ujian.Ujian{ID: 7, Judul: "Draf Dekat", Mulai: kini.Add(96 * time.Hour), Selesai: kini.Add(97 * time.Hour), StatusSoal: ujian.StatusSoalDraf, TenggatSoal: &tenggat},
		)
		d.Ujian = &ujianPalsu{daftar: dd}
		if g := ambil(t, d, "/guru", "tok-guru"); strings.Contains(g, "verifikasi-soal") {
			t.Fatal("guru tidak boleh melihat tindakan verifikasi admin")
		}
	})

	t.Run("rincian per kelas: belum beres di atas, sisanya di balik tombol, galat tidak menutup ujian", func(t *testing.T) {
		d := deps
		jalan := ujian.Ujian{ID: 31, Judul: "PTS Matematika", Mulai: kini.Add(-time.Hour), Selesai: kini.Add(time.Hour)}
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{jalan}}
		kelas := []laporan.StatusKelas{
			{KelasID: 1, NamaKelas: "VII A", Peserta: 30, Selesai: 30},
			{KelasID: 2, NamaKelas: "VII B", Peserta: 32, Selesai: 28, Mengerjakan: 2, Terkunci: 1, BelumMulai: 1},
		}
		for i := 3; i <= 8; i++ {
			kelas = append(kelas, laporan.StatusKelas{KelasID: uint64(i), NamaKelas: fmt.Sprintf("VIII %c", 'A'+i-3), Peserta: 10, Selesai: 10})
		}
		d.Dasbor = &dasborPalsu{
			status: map[uint64]laporan.StatusUjian{31: {Peserta: 122, Selesai: 118, Mengerjakan: 2, Terkunci: 1, BelumMulai: 1, Online: 3, JumlahSoal: 5, JumlahKelas: 8}},
			kelas:  map[uint64][]laporan.StatusKelas{31: kelas},
		}
		b := potongBagian(t, ambil(t, d, "/admin", "tok-admin"), `id="judul-berlangsung"`)
		for _, harap := range []string{"2 mengerjakan · 1 terkunci · 1 belum mulai", `class="teks-perlu">4<`, ">Selesai semua<", "Lihat semua kelas (2 lagi)", "VII B: 28 dari 32 selesai", ">87%<", ">100%<"} {
			if !strings.Contains(b, harap) {
				t.Fatalf("rincian kelas tidak memuat %q:\n%s", harap, b)
			}
		}
		if vb, va := strings.Index(b, ">VII B<"), strings.Index(b, ">VII A<"); vb < 0 || va < vb {
			t.Fatalf("kelas yang belum beres harus di atas kelas yang beres (%d %d)", vb, va)
		}
		if lain := b[strings.Index(b, "Lihat semua kelas"):]; !strings.Contains(lain, ">VIII F<") {
			t.Fatal("kelas ketujuh dan seterusnya harus di balik tombol Lihat semua kelas")
		}

		d.Dasbor = &dasborPalsu{status: map[uint64]laporan.StatusUjian{31: {Peserta: 10, Mengerjakan: 10, JumlahSoal: 5, JumlahKelas: 1}}, errKelas: errors.New("db")}
		b = potongBagian(t, ambil(t, d, "/admin", "tok-admin"), `id="judul-berlangsung"`)
		if !strings.Contains(b, "Rincian kelas gagal dimuat") || !strings.Contains(b, "PTS Matematika") {
			t.Fatalf("galat rincian kelas harus tampil tanpa menyembunyikan ujian:\n%s", b)
		}
	})

	t.Run("status pembaruan langsung dan ujian lintas hari", func(t *testing.T) {
		d := deps
		panjang := ujian.Ujian{ID: 10, Judul: "Ujian Sebulan", Mulai: kini.Add(-time.Hour), Selesai: kini.AddDate(0, 0, 30)}
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{panjang}}
		d.Dasbor = &dasborPalsu{status: map[uint64]laporan.StatusUjian{10: {Peserta: 3, Selesai: 1, BelumMulai: 2, JumlahSoal: 5, JumlahKelas: 1}}}
		body := ambil(t, d, "/admin", "tok-admin")
		for _, harap := range []string{`data-detik-segar="5"`, "Langsung · Diperbarui", ">09.00.00<", "data-perbarui", "08.00 – 7 Jan 2027, 09.00", "30 hari lagi"} {
			if !strings.Contains(body, harap) {
				t.Fatalf("beranda tidak memuat %q", harap)
			}
		}
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{daftar[1]}}
		tenang := ambil(t, d, "/admin", "tok-admin")
		if !strings.Contains(tenang, `data-detik-segar="15"`) || strings.Contains(tenang, "Langsung · ") {
			t.Fatal("tanpa ujian berlangsung beranda harus memakai jeda tenang tanpa label Langsung")
		}
		if !strings.Contains(potongBagian(t, tenang, `id="judul-berlangsung"`), "Tidak ada ujian hari ini") {
			t.Fatal("state kosong ujian hari ini tidak tampil")
		}
	})

	t.Run("guru: semua beres menampilkan state kosong tindakan", func(t *testing.T) {
		d := deps
		d.Ujian = &ujianPalsu{daftar: []ujian.Ujian{daftar[3]}}
		b := potongBagian(t, ambil(t, d, "/guru", "tok-guru"), `id="judul-tindakan"`)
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
		if !strings.Contains(potongBagian(t, body, `id="judul-berlangsung"`), "Status peserta gagal dimuat") {
			t.Fatal("galat dasbor harus diberitahukan")
		}
	})
}
