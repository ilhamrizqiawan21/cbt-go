package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/galat"
	"cbt-go/internal/testdb"
)

type jamPalsuAuth struct {
	mu  sync.Mutex
	now time.Time
}

func baruJamPalsuAuth() *jamPalsuAuth {
	return &jamPalsuAuth{now: time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)}
}

func (j *jamPalsuAuth) Now() time.Time {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.now
}

func (j *jamPalsuAuth) Maju(d time.Duration) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.now = j.now.Add(d)
}

func TestRateLimit_450SiswaSatuIP(t *testing.T) {
	conn := testdb.Baru(t)
	p := BaruPenyimpanDB(conn)
	kelasID := execSiswaTes(t, conn, "INSERT INTO kelas(nama,tingkat) VALUES (?,?)", "Kelas Massal", 1)
	mapelID := execSiswaTes(t, conn, "INSERT INTO mapel(kode,nama) VALUES (?,?)", "MASSAL", "Mapel Massal")
	execSiswaTes(t, conn, "INSERT INTO pin_mapel(mapel_id,tingkat,pin) VALUES (?,?,?)", mapelID, 1, "731902")

	const jumlah = 450
	var sb strings.Builder
	args := make([]any, 0, jumlah*3)
	sb.WriteString("INSERT INTO siswa(nis,nomor_peserta,nama,kelas_id) VALUES ")
	for i := 0; i < jumlah; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString("(?,?,?,?)")
		args = append(args, fmt.Sprintf("massal-%03d", i), fmt.Sprintf("massal-%03d", i), fmt.Sprintf("Siswa %03d", i), kelasID)
	}
	if _, err := conn.Exec(sb.String(), args...); err != nil {
		t.Fatal(err)
	}

	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	errs := make(chan error, jumlah)
	var wg sync.WaitGroup
	wg.Add(jumlah)
	for i := 0; i < jumlah; i++ {
		nis := fmt.Sprintf("massal-%03d", i)
		go func() {
			defer wg.Done()
			res, err := MasukSiswaTerbatas(context.Background(), conn, p, b, MasukSiswaInput{
				NIS:       nis,
				PIN:       "731902",
				UserAgent: "browser uji",
				IP:        "10.10.0.1",
			})
			if err != nil {
				errs <- fmt.Errorf("%s: %w", nis, err)
				return
			}
			if res.Token == "" {
				errs <- fmt.Errorf("%s: token kosong", nis)
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}
}

func TestRateLimit_BruteForceSatuAkun(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	for i := 1; i <= MaksGagalAkun; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "000000",
			IP:  "10.0.0.1",
		})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("percobaan gagal ke-%d: got %v, harap ErrKredensialSalah", i, err)
		}
	}

	_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: " UJI-001 ",
		PIN: "731902",
		IP:  "10.0.0.1",
	})
	var gt *GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("percobaan ke-6 harap *GalatTunggu, got %v", err)
	}
	if !errors.Is(err, ErrTerlaluBanyakPercobaan) || !errors.Is(err, galat.ErrTerlaluBanyak) {
		t.Fatalf("GalatTunggu tidak membungkus ErrTerlaluBanyakPercobaan/ErrTerlaluBanyak: %v", err)
	}

	j.Maju(JedaGagalAkun + time.Second)
	res, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.0.0.1",
	})
	if err != nil || res.Token == "" {
		t.Fatalf("setelah jeda berlalu gagal login: %v", err)
	}
}

func TestRateLimit_SuksesMereset(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	for i := 0; i < MaksGagalAkun-1; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "000000",
			IP:  "10.0.0.1",
		})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("gagal awal ke-%d: %v", i+1, err)
		}
	}

	if _, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.0.0.1",
	}); err != nil {
		t.Fatalf("login sukses: %v", err)
	}

	for i := 0; i < MaksGagalAkun-1; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "000000",
			IP:  "10.0.0.1",
		})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("gagal setelah reset ke-%d: %v", i+1, err)
		}
	}

	if _, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.0.0.1",
	}); err != nil {
		t.Fatalf("login setelah 4 gagal pasca-reset seharusnya belum terkunci: %v", err)
	}
}

func TestRateLimit_IPMelebihi(t *testing.T) {
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	for i := 0; i < MaksPercobaanSiswaIP; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), nil, nil, b, MasukSiswaInput{
			NIS: fmt.Sprintf("tidak-ada-%d", i),
			PIN: "12345",
			IP:  "10.0.0.5",
		})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("percobaan IP ke-%d = %v, harap ErrKredensialSalah", i+1, err)
		}
	}

	_, err := MasukSiswaTerbatas(context.Background(), nil, nil, b, MasukSiswaInput{
		NIS: "tidak-ada-banjir",
		PIN: "731902",
		IP:  "10.0.0.5",
	})
	var gt *GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("percobaan melebihi ambang banjir harap *GalatTunggu tanpa query DB, got %v", err)
	}
	if !errors.Is(err, galat.ErrTerlaluBanyak) {
		t.Fatalf("got %v", err)
	}
}

func TestRateLimit_Paralel(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	const goroutine = 50
	var wg sync.WaitGroup
	wg.Add(goroutine)
	for i := 0; i < goroutine; i++ {
		go func() {
			defer wg.Done()
			_, _ = MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
				NIS: "uji-001",
				PIN: "000000",
				IP:  "10.1.0.1",
			})
		}()
	}
	wg.Wait()

	_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.1.0.1",
	})
	var gt *GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("setelah 50 percobaan salah paralel harap terkunci (*GalatTunggu), got %v", err)
	}
}

func TestGalatTunggu_Pesan(t *testing.T) {
	for _, tc := range []struct {
		sisa time.Duration
		want string
	}{
		{0, "1 detik"},
		{500 * time.Millisecond, "1 detik"},
		{time.Second, "1 detik"},
		{1200 * time.Millisecond, "2 detik"},
		{5 * time.Minute, "300 detik"},
	} {
		g := &GalatTunggu{Sisa: tc.sisa}
		if !strings.Contains(g.Error(), tc.want) {
			t.Errorf("GalatTunggu(%v).Error() = %q, harap memuat %q", tc.sisa, g.Error(), tc.want)
		}
		if !errors.Is(g, ErrTerlaluBanyakPercobaan) {
			t.Errorf("errors.Is(g, ErrTerlaluBanyakPercobaan) = false")
		}
		if !errors.Is(g, galat.ErrTerlaluBanyak) {
			t.Errorf("errors.Is(g, galat.ErrTerlaluBanyak) = false")
		}
	}
}

func TestRateLimit_AkunBedaIPTidakTerkunci(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	for i := 1; i <= MaksGagalAkun; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "000000",
			IP:  "10.0.0.1",
		})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("gagal ke-%d: %v", i, err)
		}
	}

	_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.0.0.1",
	})
	var gt *GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("IP A seharusnya terkunci (*GalatTunggu), got %v", err)
	}

	res, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
		NIS: "uji-001",
		PIN: "731902",
		IP:  "10.0.0.2",
	})
	if err != nil || res.Token == "" {
		t.Fatalf("IP B seharusnya tetap bisa login: %v", err)
	}
}

func TestRateLimit_BukaSiswa(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)

	for _, ip := range []string{"10.0.0.1", "10.0.0.2"} {
		for i := 1; i <= MaksGagalAkun; i++ {
			_, _ = MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
				NIS: "uji-001",
				PIN: "000000",
				IP:  ip,
			})
		}
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "731902",
			IP:  ip,
		})
		var gt *GalatTunggu
		if !errors.As(err, &gt) {
			t.Fatalf("IP %s seharusnya terkunci, got %v", ip, err)
		}
	}

	b.BukaSiswa(" UJI-001 ")

	for _, ip := range []string{"10.0.0.1", "10.0.0.2"} {
		res, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{
			NIS: "uji-001",
			PIN: "731902",
			IP:  ip,
		})
		if err != nil || res.Token == "" {
			t.Fatalf("setelah BukaSiswa dari IP %s gagal login: %v", ip, err)
		}
	}
}

func TestTebakanBeda_NilaiSamaDihitungSatu(t *testing.T) {
	j := baruJamPalsuAuth()
	tb := baruTebakanBeda(3, time.Minute, time.Minute, j.Now)
	for range 50 {
		if sisa := tb.Catat("10.0.0.7", "111111"); sisa != 0 {
			t.Fatalf("PIN salah yang sama berulang tidak boleh mengunci, sisa %v", sisa)
		}
	}
	tb.Catat("10.0.0.7", "222222")
	if sisa := tb.Catat("10.0.0.7", "333333"); sisa <= 0 {
		t.Fatal("nilai ke-3 yang berbeda harus mengunci")
	}
	if tb.Sisa("10.0.0.7") <= 0 || tb.Sisa("10.0.0.8") != 0 {
		t.Fatal("kunci hanya untuk IP penebak")
	}
	j.Maju(2 * time.Minute)
	if tb.Sisa("10.0.0.7") != 0 {
		t.Fatal("kunci harus lepas setelah jeda")
	}
}

func TestRateLimit_GantiNISTidakMelewatiBatasIP(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	j := baruJamPalsuAuth()
	b := BaruPembatasMasuk(j.Now)
	for i := 0; i < MaksTebakanNIS; i++ {
		_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: fmt.Sprintf("tebak-%d", i), PIN: "731902", IP: "10.0.0.9"})
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("tebakan ke-%d = %v", i+1, err)
		}
	}
	_, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: "uji-001", PIN: "731902", IP: "10.0.0.9"})
	var gt *GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("IP penebak NIS harus terkunci, got %v", err)
	}
	if _, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: "uji-001", PIN: "731902", IP: "10.0.0.10"}); err != nil {
		t.Fatalf("IP lain tidak boleh ikut terkunci: %v", err)
	}
}
