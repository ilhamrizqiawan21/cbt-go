package master_test

import (
	"errors"
	"testing"

	"cbt-go/internal/master"
)

// [DB] G-151: aturan sisi ruang, ringkasan per jenjang, isi kelas ke ruang, dan cek sisi saat pindah.
// Satu database untuk semua sub-tes karena migrasi tes lambat.
func TestRuang_AturanSisi(t *testing.T) {
	f := ruangBaru(t, map[int]int{7: 5, 8: 2, 9: 3})
	if _, err := f.l.BuatRuang(f.ctx, f.admin, "Salah", 2, 7, 7); !errors.Is(err, master.ErrInputSisi) {
		t.Fatalf("sisi sama: err=%v", err)
	}
	r1, err := f.l.BuatRuang(f.ctx, f.admin, "Ruang 1", 2, 7, 9)
	if err != nil {
		t.Fatal(err)
	}
	r2 := f.ruang(t, "Ruang 2", 3) // bebas
	if got, _ := f.l.AmbilRuang(f.ctx, r1.ID); got.TingkatKiri != 7 || got.TingkatKanan != 9 {
		t.Fatalf("sisi tersimpan %d/%d", got.TingkatKiri, got.TingkatKanan)
	}

	t.Run("ringkasan per jenjang", func(t *testing.T) {
		ring, err := f.l.Ringkasan(f.ctx)
		if err != nil {
			t.Fatal(err)
		}
		if ring.KursiBebas != 6 || len(ring.PerTingkat) != 3 {
			t.Fatalf("bebas=%d per=%v", ring.KursiBebas, ring.PerTingkat)
		}
		if p := ring.PerTingkat[0]; p.Tingkat != 7 || p.Siswa != 5 || p.KursiSisi != 2 || p.Kurang() != 3 {
			t.Errorf("kelas 7: %+v", p)
		}
		if p := ring.PerTingkat[1]; p.Tingkat != 8 || p.KursiSisi != 0 {
			t.Errorf("kelas 8: %+v", p)
		}
		if ring.Belum[0].KelasID != f.kelas[7] {
			t.Errorf("KelasID belum diisi: %+v", ring.Belum[0])
		}
	})

	t.Run("isi kelas mengikuti sisi", func(t *testing.T) {
		if _, err := f.l.IsiKelasKeRuang(f.ctx, f.admin, f.kelas[8], r1.ID, ""); !errors.Is(err, master.ErrKursiSalahSisi) {
			t.Fatalf("kelas 8 ke ruang 7/9: err=%v", err)
		}
		h, err := f.l.IsiKelasKeRuang(f.ctx, f.admin, f.kelas[7], r1.ID, "kanan") // sisi diabaikan: ruang bersisi
		if err != nil {
			t.Fatal(err)
		}
		if h.Ditempatkan != 2 || h.Sisa != 3 {
			t.Fatalf("hasil %+v, harap 2 ditempatkan 3 sisa", h)
		}
		var ganjil int
		if err := f.conn.QueryRow(`SELECT COUNT(*) FROM penempatan_ruang WHERE ruang_id = ? AND kursi % 2 = 1`, r1.ID).Scan(&ganjil); err != nil || ganjil != 2 {
			t.Fatalf("kursi kiri terisi %d err=%v", ganjil, err)
		}
		h, err = f.l.IsiKelasKeRuang(f.ctx, f.admin, f.kelas[7], r2.ID, "kiri")
		if err != nil || h.Ditempatkan != 3 || h.Sisa != 0 {
			t.Fatalf("ruang bebas sisi kiri: %+v err=%v", h, err)
		}
		if _, err := f.l.IsiKelasKeRuang(f.ctx, f.admin, f.kelas[7], r2.ID, "tengah"); !errors.Is(err, master.ErrInputSisi) {
			t.Fatalf("sisi tidak sah: err=%v", err)
		}
		if f.jumlahAudit(t, "ruang.isi_kelas") != 2 {
			t.Errorf("audit isi kelas")
		}
	})

	t.Run("pindah ditolak di sisi jenjang lain", func(t *testing.T) {
		siswa9 := f.siswa[9][0]
		if err := f.l.PindahKursi(f.ctx, f.admin, siswa9, r1.ID, 3); !errors.Is(err, master.ErrKursiSalahSisi) {
			t.Fatalf("kelas 9 ke kursi kiri: err=%v", err)
		}
		if err := f.l.PindahKursi(f.ctx, f.admin, siswa9, r1.ID, 2); err != nil {
			t.Fatalf("kelas 9 ke kursi kanan: %v", err)
		}
		// Tukar: siswa kelas 7 di ruang bebas (kursi 1) dengan siswa kelas 9 di kursi 2 ruang 1 ditolak,
		// karena siswa kelas 7 tidak boleh di sisi kanan ruang 1.
		var siswa7 uint64
		if err := f.conn.QueryRow(`SELECT siswa_id FROM penempatan_ruang WHERE ruang_id = ? AND kursi = 1`, r2.ID).Scan(&siswa7); err != nil {
			t.Fatal(err)
		}
		if err := f.l.PindahKursi(f.ctx, f.admin, siswa7, r1.ID, 2); !errors.Is(err, master.ErrKursiSalahSisi) {
			t.Fatalf("tukar ke sisi salah: err=%v", err)
		}
	})

	t.Run("penempatan otomatis ikut sisi", func(t *testing.T) {
		if _, err := f.l.TempatkanOtomatis(f.ctx, f.admin); err != nil {
			t.Fatal(err)
		}
		var salah int
		if err := f.conn.QueryRow(`SELECT COUNT(*) FROM penempatan_ruang p JOIN siswa s ON s.id = p.siswa_id JOIN kelas k ON k.id = s.kelas_id
WHERE p.ruang_id = ? AND ((p.kursi % 2 = 1 AND k.tingkat <> 7) OR (p.kursi % 2 = 0 AND k.tingkat <> 9))`, r1.ID).Scan(&salah); err != nil || salah != 0 {
			t.Fatalf("kursi tidak sesuai sisi %d err=%v", salah, err)
		}
		ring, _ := f.l.Ringkasan(f.ctx)
		if len(ring.Belum) != 0 { // 10 siswa: ruang 1 memuat 2 kelas 7 + 2 kelas 9, sisanya 6 di ruang bebas
			t.Errorf("belum %d, harap 0", len(ring.Belum))
		}
	})

	t.Run("atur sisi otomatis", func(t *testing.T) {
		n, err := f.l.AturSisiOtomatis(f.ctx, f.admin)
		if err != nil || n != 2 {
			t.Fatalf("atur sisi: %d %v", n, err)
		}
		a, _ := f.l.AmbilRuang(f.ctx, r1.ID)
		b, _ := f.l.AmbilRuang(f.ctx, r2.ID)
		if !a.Bersisi() || !b.Bersisi() || a.TingkatKiri >= a.TingkatKanan {
			t.Fatalf("sisi otomatis %+v %+v", a, b)
		}
		if a.TingkatKiri != 7 { // kelas 7 paling banyak, jadi ruang pertama memuat kelas 7
			t.Errorf("ruang 1 kiri %d, harap 7", a.TingkatKiri)
		}
		if f.jumlahAudit(t, "ruang.atur_sisi") != 1 {
			t.Errorf("audit atur sisi")
		}
	})
}
