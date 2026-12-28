package ujian_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

func masukanDasar(mapelID uint64) ujian.Masukan {
	return ujian.Masukan{
		Judul: "Ulangan Bab 1", MapelID: mapelID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	}
}

// UJ-06: tanpa tahun ajaran aktif -> NULL; jenis bawaan UH; sesudah ada yang aktif -> terikat ke yang aktif.
func TestUjian_JenisDanTahunAjaran(t *testing.T) {
	conn, ul, ml, adminID, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin

	lama, err := ul.Buat(ctx, pengelola, masukanDasar(mapelAID))
	if err != nil {
		t.Fatalf("Buat tanpa tahun ajaran: %v", err)
	}
	if lama.Jenis != "UH" || lama.TahunAjaranID != nil {
		t.Fatalf("lama = jenis %q ta %v, harap UH dan nil", lama.Jenis, lama.TahunAjaranID)
	}

	ganjil, err := ml.BuatTahunAjaran(ctx, adminID, "2026/2027", "ganjil", true)
	if err != nil {
		t.Fatalf("BuatTahunAjaran: %v", err)
	}
	genap, err := ml.BuatTahunAjaran(ctx, adminID, "2026/2027", "genap", false)
	if err != nil {
		t.Fatalf("BuatTahunAjaran genap: %v", err)
	}

	m := masukanDasar(mapelAID)
	m.Jenis = " pts "
	baru, err := ul.Buat(ctx, pengelola, m)
	if err != nil {
		t.Fatalf("Buat PTS: %v", err)
	}
	if baru.Jenis != "PTS" || baru.TahunAjaranID == nil || *baru.TahunAjaranID != ganjil.ID {
		t.Fatalf("baru = %q %v, harap PTS dan tahun ajaran aktif %d", baru.Jenis, baru.TahunAjaranID, ganjil.ID)
	}
	diambil, err := ul.Ambil(ctx, pengelola, baru.ID)
	if err != nil || diambil.Jenis != "PTS" || diambil.TahunAjaranID == nil || *diambil.TahunAjaranID != ganjil.ID {
		t.Fatalf("Ambil = %+v, %v", diambil, err)
	}

	// Jenis tak dikenal dan tahun ajaran tak ada ditolak.
	m.Jenis = "UTS"
	if _, err := ul.Buat(ctx, pengelola, m); !errors.Is(err, ujian.ErrJenisUjian) {
		t.Fatalf("jenis salah: harap ErrJenisUjian, dapat %v", err)
	}
	m.Jenis, m.TahunAjaranID = "UH", 999999
	if _, err := ul.Buat(ctx, pengelola, m); !errors.Is(err, ujian.ErrInputUjian) {
		t.Fatalf("tahun ajaran tak ada: harap ErrInputUjian, dapat %v", err)
	}

	// Ubah: 0 = tidak mengubah tahun ajaran; nilai lain memindahkan; audit mencatat field.
	u := masukanDasar(mapelAID)
	u.Jenis = "PAS"
	hasil, err := ul.Ubah(ctx, pengelola, baru.ID, u)
	if err != nil || hasil.Jenis != "PAS" || *hasil.TahunAjaranID != ganjil.ID {
		t.Fatalf("Ubah jenis: %+v, %v", hasil, err)
	}
	u.TahunAjaranID = genap.ID
	hasil, err = ul.Ubah(ctx, pengelola, baru.ID, u)
	if err != nil || *hasil.TahunAjaranID != genap.ID {
		t.Fatalf("Ubah tahun ajaran: %+v, %v", hasil, err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'ujian.ubah' AND JSON_SEARCH(detail, 'one', 'tahun_ajaran_id') IS NOT NULL`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit tahun_ajaran_id = %d, %v; harap 1", n, err)
	}

	// Filter daftar.
	semua, err := ul.DaftarSaring(ctx, pengelola, ujian.Filter{})
	if err != nil || len(semua) != 2 {
		t.Fatalf("tanpa filter = %d, %v; harap 2", len(semua), err)
	}
	f, err := ul.DaftarSaring(ctx, pengelola, ujian.Filter{TahunAjaranID: genap.ID})
	if err != nil || len(f) != 1 || f[0].ID != baru.ID {
		t.Fatalf("filter tahun ajaran = %+v, %v", f, err)
	}
	f, err = ul.DaftarSaring(ctx, pengelola, ujian.Filter{Jenis: "uh"})
	if err != nil || len(f) != 1 || f[0].ID != lama.ID {
		t.Fatalf("filter jenis (guru) = %+v, %v", f, err)
	}
	f, err = ul.DaftarSaring(ctx, auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}, ujian.Filter{Jenis: "PAS", TahunAjaranID: genap.ID})
	if err != nil || len(f) != 1 || f[0].ID != baru.ID {
		t.Fatalf("filter admin = %+v, %v", f, err)
	}
	if _, err := ul.DaftarSaring(ctx, pengelola, ujian.Filter{Jenis: "XX"}); !errors.Is(err, ujian.ErrJenisUjian) {
		t.Fatalf("filter jenis salah: %v", err)
	}
}
