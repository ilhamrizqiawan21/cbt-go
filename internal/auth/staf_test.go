package auth_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
)

func seedStaf(t *testing.T, conn *sql.DB, username, sandi string, peran auth.Peran, aktif bool) uint64 {
	t.Helper()
	hash, err := auth.Hash(sandi)
	if err != nil {
		t.Fatalf("hash sandi: %v", err)
	}
	res, err := conn.Exec(
		`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, ?, ?, ?, ?)`,
		username, hash, "Staf "+username, string(peran), aktif,
	)
	if err != nil {
		t.Fatalf("insert pengguna: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("last insert id: %v", err)
	}
	return uint64(id)
}

func TestMasukStaf_Sukses(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	ctx := context.Background()

	adminID := seedStaf(t, conn, "admin_uji", "rahasia-admin-1", auth.PeranAdmin, true)
	guruID := seedStaf(t, conn, "guru_uji", "rahasia-guru-1", auth.PeranGuru, true)

	for _, tc := range []struct {
		nama     string
		username string
		sandi    string
		wantID   uint64
		wantRole auth.Peran
	}{
		{"admin", "admin_uji", "rahasia-admin-1", adminID, auth.PeranAdmin},
		{"guru", "guru_uji", "rahasia-guru-1", guruID, auth.PeranGuru},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			terbit, peran, err := auth.MasukStaf(ctx, conn, p, auth.MasukStafInput{
				Username:  tc.username,
				Sandi:     tc.sandi,
				UserAgent: "Mozilla/5.0",
				IP:        "127.0.0.1",
			})
			if err != nil {
				t.Fatalf("MasukStaf: %v", err)
			}
			if peran != tc.wantRole {
				t.Fatalf("peran = %q, harap %q", peran, tc.wantRole)
			}
			if terbit.Token == "" {
				t.Fatal("token kosong")
			}

			sum := sha256.Sum256([]byte(terbit.Token))
			var penggunaID sql.NullInt64
			if err := conn.QueryRow(`SELECT pengguna_id FROM sesi_login WHERE token_hash = ?`, hex.EncodeToString(sum[:])).Scan(&penggunaID); err != nil {
				t.Fatalf("cek sesi_login: %v", err)
			}
			if !penggunaID.Valid || uint64(penggunaID.Int64) != tc.wantID {
				t.Fatalf("pengguna_id di sesi_login = %+v, harap %d", penggunaID, tc.wantID)
			}
		})
	}
}

func TestMasukStaf_SandiSalah(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	seedStaf(t, conn, "admin_salah", "benar-123", auth.PeranAdmin, true)

	_, _, err := auth.MasukStaf(context.Background(), conn, p, auth.MasukStafInput{
		Username: "admin_salah",
		Sandi:    "salah-123",
	})
	if !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatalf("got %v, harap ErrKredensialSalah", err)
	}
}

func TestMasukStaf_TidakAda(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)

	_, _, err := auth.MasukStaf(context.Background(), conn, p, auth.MasukStafInput{
		Username: "tidak_ada",
		Sandi:    "apapun-123",
	})
	if !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatalf("got %v, harap ErrKredensialSalah", err)
	}
}

func TestMasukStaf_Nonaktif(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	seedStaf(t, conn, "guru_nonaktif", "sandi-benar-1", auth.PeranGuru, false)

	_, _, err := auth.MasukStaf(context.Background(), conn, p, auth.MasukStafInput{
		Username: "guru_nonaktif",
		Sandi:    "sandi-salah",
	})
	if !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatalf("sandi salah akun nonaktif got %v, harap ErrKredensialSalah", err)
	}

	_, _, err = auth.MasukStaf(context.Background(), conn, p, auth.MasukStafInput{
		Username: "guru_nonaktif",
		Sandi:    "sandi-benar-1",
	})
	if !errors.Is(err, auth.ErrAkunNonaktif) {
		t.Fatalf("sandi benar akun nonaktif got %v, harap ErrAkunNonaktif", err)
	}
}

func TestMasukStaf_MasukanTanpaDB(t *testing.T) {
	conn, h := testdb.BaruHitung(t)
	p := auth.BaruPenyimpanDB(conn)
	ctx := context.Background()

	kasus := []auth.MasukStafInput{
		{Username: "", Sandi: "123456"},
		{Username: "   \t\n ", Sandi: "123456"},
		{Username: "admin", Sandi: ""},
		{Username: "admin", Sandi: strings.Repeat("a", auth.MaksPanjangSandi+1)},
	}
	jumlah := h.Ukur(func() {
		for _, in := range kasus {
			_, _, err := auth.MasukStaf(ctx, conn, p, in)
			if !errors.Is(err, auth.ErrKredensialSalah) {
				t.Fatalf("input %+v got %v, harap ErrKredensialSalah", in, err)
			}
		}
	})
	if jumlah != 0 {
		t.Fatalf("statement = %d, harap 0", jumlah)
	}
}

func TestMasukStaf_UsernameTrimDanHuruf(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	seedStaf(t, conn, "admin", "sandi-admin", auth.PeranAdmin, true)

	_, peran, err := auth.MasukStaf(context.Background(), conn, p, auth.MasukStafInput{
		Username: " Admin ",
		Sandi:    "sandi-admin",
	})
	if err != nil {
		t.Fatalf("MasukStaf: %v", err)
	}
	if peran != auth.PeranAdmin {
		t.Fatalf("peran = %q, harap admin", peran)
	}
}

func TestMasukStaf_Terbatas(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	ctx := context.Background()
	seedStaf(t, conn, "guru_batas", "sandi-tepat", auth.PeranGuru, true)

	jam := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	b := auth.BaruPembatasMasuk(func() time.Time { return jam })

	for i := 0; i < auth.MaksGagalAkun; i++ {
		_, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
			Username: "guru_batas",
			Sandi:    "salah",
			IP:       "10.0.0.1",
		})
		if !errors.Is(err, auth.ErrKredensialSalah) {
			t.Fatalf("gagal ke-%d: got %v, harap ErrKredensialSalah", i+1, err)
		}
	}

	_, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
		Username: "guru_batas",
		Sandi:    "sandi-tepat",
		IP:       "10.0.0.1",
	})
	var gt *auth.GalatTunggu
	if !errors.As(err, &gt) || gt.Sisa <= 0 {
		t.Fatalf("percobaan ke-6 got %v, harap *GalatTunggu", err)
	}

	// Lewat masa tunggu, lalu sukses melupakan hitungan gagal.
	jam = jam.Add(auth.JedaGagalAkun + time.Second)
	if _, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
		Username: " guru_batas ",
		Sandi:    "sandi-tepat",
		IP:       "10.0.0.1",
	}); err != nil {
		t.Fatalf("sukses setelah jeda: %v", err)
	}

	// Gagal lagi 1x tidak langsung terkunci karena hitungan sudah dilupakan.
	_, _, err = auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
		Username: "guru_batas",
		Sandi:    "salah",
		IP:       "10.0.0.1",
	})
	if !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatalf("gagal sesudah reset: got %v, harap ErrKredensialSalah", err)
	}
}

func TestMasukStafTerbatas_AkunBedaIP(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	ctx := context.Background()
	seedStaf(t, conn, "guru_ip", "sandi-tepat", auth.PeranGuru, true)

	jam := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	b := auth.BaruPembatasMasuk(func() time.Time { return jam })

	for i := 1; i <= auth.MaksGagalAkun; i++ {
		_, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
			Username: "guru_ip",
			Sandi:    "salah",
			IP:       "10.0.0.1",
		})
		if !errors.Is(err, auth.ErrKredensialSalah) {
			t.Fatalf("gagal ke-%d: %v", i, err)
		}
	}

	_, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
		Username: "guru_ip",
		Sandi:    "sandi-tepat",
		IP:       "10.0.0.2",
	})
	if err != nil {
		t.Fatalf("IP B seharusnya tetap sukses: %v", err)
	}
}

func TestBukaStaf(t *testing.T) {
	conn := testdb.Baru(t)
	p := auth.BaruPenyimpanDB(conn)
	ctx := context.Background()
	seedStaf(t, conn, "guru_buka", "sandi-tepat", auth.PeranGuru, true)
	seedStaf(t, conn, "guru_lain", "sandi-tepat", auth.PeranGuru, true)

	jam := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	b := auth.BaruPembatasMasuk(func() time.Time { return jam })

	for _, ip := range []string{"10.0.0.1", "10.0.0.2"} {
		for i := 0; i < auth.MaksGagalAkun; i++ {
			_, _, _ = auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
				Username: "guru_buka",
				Sandi:    "salah",
				IP:       ip,
			})
		}
	}
	for i := 0; i < auth.MaksGagalAkun; i++ {
		_, _, _ = auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
			Username: "guru_lain",
			Sandi:    "salah",
			IP:       "10.0.0.1",
		})
		_, _ = auth.MasukSiswaTerbatas(ctx, conn, p, b, auth.MasukSiswaInput{
			NIS: "guru_buka",
			PIN: "000000",
			IP:  "10.0.0.1",
		})
	}

	b.BukaStaf(" GURU_BUKA ")

	for _, ip := range []string{"10.0.0.1", "10.0.0.2"} {
		res, _, err := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
			Username: "guru_buka",
			Sandi:    "sandi-tepat",
			IP:       ip,
		})
		if err != nil || res.Token == "" {
			t.Fatalf("setelah BukaStaf dari IP %s gagal login: %v", ip, err)
		}
	}

	_, _, errLain := auth.MasukStafTerbatas(ctx, conn, p, b, auth.MasukStafInput{
		Username: "guru_lain",
		Sandi:    "sandi-tepat",
		IP:       "10.0.0.1",
	})
	var gt *auth.GalatTunggu
	if !errors.As(errLain, &gt) {
		t.Fatalf("guru_lain seharusnya tetap terkunci, got %v", errLain)
	}

	_, errSiswa := auth.MasukSiswaTerbatas(ctx, conn, p, b, auth.MasukSiswaInput{
		NIS: "guru_buka",
		PIN: "000000",
		IP:  "10.0.0.1",
	})
	if !errors.As(errSiswa, &gt) {
		t.Fatalf("siswa NIS sama seharusnya tetap terkunci, got %v", errSiswa)
	}
}
