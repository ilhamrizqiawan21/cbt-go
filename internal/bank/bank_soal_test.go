package bank_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/gambar"
	"cbt-go/internal/master"
)

func mapelBank(t *testing.T, conn *sql.DB) uint64 {
	t.Helper()
	var id uint64
	if err := conn.QueryRow(`SELECT id FROM mapel WHERE kode = 'MTK-BS'`).Scan(&id); err != nil {
		t.Fatalf("mapel uji: %v", err)
	}
	return id
}

func butirPG(mapelID uint64, pertanyaan string) bank.MasukanButir {
	return bank.MasukanButir{
		MasukanSoal: bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: pertanyaan, Opsi: opsiPGSah, Kunci: kunciPGSah},
		MapelID:     mapelID,
	}
}

func TestBankSoal_CRUDTigaTipe(t *testing.T) {
	conn, ls, _, guruAID, _, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	m := butirPG(mapel, "  Hasil 12 x 3 adalah ...  ")
	m.Tingkat, m.Level, m.Sumber = 7, "C2", " Buku Paket Kelas 7 "
	m.Tag = []string{"  Perkalian ", "perkalian", "Bilangan  Bulat", ""}
	m.Pembahasan = "12 x 3 = 36."
	pg, err := lb.Buat(ctx, guruA, m)
	if err != nil {
		t.Fatalf("Buat PG: %v", err)
	}
	if pg.Pertanyaan != "Hasil 12 x 3 adalah ..." || pg.Tingkat != 7 || pg.Level != "C2" || pg.Sumber != "Buku Paket Kelas 7" ||
		pg.PemilikID != guruAID || pg.NamaMapel != "Matematika" || pg.BobotSeratus != bank.BawaanBobotSeratus {
		t.Fatalf("butir PG tidak sesuai: %+v", pg)
	}
	if strings.Join(pg.Tag, "|") != "bilangan bulat|perkalian" {
		t.Fatalf("tag = %q, harap dinormalkan unik urut", pg.Tag)
	}

	jodoh, err := lb.Buat(ctx, guruA, bank.MasukanButir{
		MasukanSoal: bank.MasukanSoal{Tipe: bank.TipeMenjodohkan, Pertanyaan: "Pasangkan.", Opsi: opsiJodohSah, Kunci: kunciJodohSah},
		MapelID:     mapel,
	})
	if err != nil || jodoh.Tingkat != 0 || jodoh.Level != "" || len(jodoh.Tag) != 0 {
		t.Fatalf("Buat menjodohkan: %v %+v", err, jodoh)
	}
	essay, err := lb.Buat(ctx, guruA, bank.MasukanButir{
		MasukanSoal: bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan sifat komutatif."},
		MapelID:     mapel, Level: "C4",
	})
	if err != nil || essay.Opsi != nil || essay.Kunci != nil {
		t.Fatalf("Buat essay: %v %+v", err, essay)
	}

	m.Tag, m.Level, m.Tingkat, m.Pembahasan = []string{"pecahan"}, "C3", 0, ""
	m.BobotSeratus = 350
	ubah, err := lb.Ubah(ctx, guruA, pg.ID, m)
	if err != nil {
		t.Fatalf("Ubah: %v", err)
	}
	if strings.Join(ubah.Tag, "|") != "pecahan" || ubah.Level != "C3" || ubah.Tingkat != 0 || ubah.Pembahasan != "" || ubah.BobotSeratus != 350 {
		t.Fatalf("hasil ubah: %+v", ubah)
	}

	if err := lb.Hapus(ctx, guruA, jodoh.ID); err != nil {
		t.Fatalf("Hapus: %v", err)
	}
	if _, err := lb.Ambil(ctx, guruA, jodoh.ID); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Fatalf("Ambil sesudah hapus = %v, harap ErrButirTidakAda", err)
	}
	hasil, err := lb.Daftar(ctx, guruA, bank.SaringBank{})
	if err != nil || hasil.Total != 2 || hasil.Butir[0].ID != essay.ID {
		t.Fatalf("Daftar: %v total %d", err, hasil.Total)
	}

	for aksi, harap := range map[audit.Aksi]int{audit.AksiBankSoalBuat: 3, audit.AksiBankSoalUbah: 1, audit.AksiBankSoalHapus: 1} {
		var n int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ? AND objek = 'bank_soal'`, aksi).Scan(&n); err != nil || n != harap {
			t.Fatalf("audit %s = %d (%v), harap %d", aksi, n, err, harap)
		}
	}
	var bocor int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi LIKE 'bank_soal.%' AND detail LIKE '%12 x 3%'`).Scan(&bocor); err != nil || bocor != 0 {
		t.Fatalf("audit tidak boleh memuat isi soal: %d %v", bocor, err)
	}
}

func TestBankSoal_InputTidakSah(t *testing.T) {
	conn, ls, _, guruAID, _, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	banyakTag := make([]string, 11)
	for i := range banyakTag {
		banyakTag[i] = strings.Repeat("t", i+1)
	}
	kasus := map[string]func(*bank.MasukanButir){
		"tanpa mapel":     func(m *bank.MasukanButir) { m.MapelID = 0 },
		"level C7":        func(m *bank.MasukanButir) { m.Level = "C7" },
		"tingkat 13":      func(m *bank.MasukanButir) { m.Tingkat = 13 },
		"tingkat negatif": func(m *bank.MasukanButir) { m.Tingkat = -1 },
		"11 tag":          func(m *bank.MasukanButir) { m.Tag = banyakTag },
		"tag 41":          func(m *bank.MasukanButir) { m.Tag = []string{strings.Repeat("a", 41)} },
		"pembahasan":      func(m *bank.MasukanButir) { m.Pembahasan = strings.Repeat("p", bank.MaksRunePembahasan+1) },
		"sumber":          func(m *bank.MasukanButir) { m.Sumber = strings.Repeat("s", bank.MaksRuneSumber+1) },
		"kunci PG":        func(m *bank.MasukanButir) { m.Kunci = []byte(`"F"`) },
		"pertanyaan":      func(m *bank.MasukanButir) { m.Pertanyaan = "   " },
	}
	for nama, ubah := range kasus {
		m := butirPG(mapel, "Soal sah")
		ubah(&m)
		if _, err := lb.Buat(ctx, guruA, m); !errors.Is(err, bank.ErrInputSoal) {
			t.Errorf("%s: err = %v, harap ErrInputSoal", nama, err)
		}
	}
	if _, err := lb.Daftar(ctx, guruA, bank.SaringBank{Level: "C9"}); !errors.Is(err, bank.ErrInputSoal) {
		t.Errorf("saring level tidak sah = %v", err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM bank_soal`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("tidak boleh ada butir tersimpan: %d %v", n, err)
	}
}

func TestBankSoal_AksesMilikSendiri(t *testing.T) {
	conn, ls, adminID, guruAID, guruBID, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	lb := ls.Bank()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	if _, err := lb.Buat(ctx, guruB, butirPG(mapel, "Bukan mapel B")); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru tanpa mapel Buat = %v, harap ErrTidakBerwenang", err)
	}
	milikA, err := lb.Buat(ctx, guruA, butirPG(mapel, "Milik guru A"))
	if err != nil {
		t.Fatal(err)
	}
	// Guru B diberi mapel yang sama: tetap tidak boleh melihat butir guru A (G-114 milik sendiri saja).
	if _, err := conn.Exec(`INSERT INTO guru_mapel (pengguna_id, mapel_id) VALUES (?, ?)`, guruBID, mapel); err != nil {
		t.Fatal(err)
	}
	if _, err := lb.Ambil(ctx, guruB, milikA.ID); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Errorf("guru B Ambil = %v", err)
	}
	if _, err := lb.Ubah(ctx, guruB, milikA.ID, butirPG(mapel, "Dibajak")); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Errorf("guru B Ubah = %v", err)
	}
	if err := lb.Hapus(ctx, guruB, milikA.ID); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Errorf("guru B Hapus = %v", err)
	}
	if h, err := lb.Daftar(ctx, guruB, bank.SaringBank{}); err != nil || h.Total != 0 {
		t.Errorf("guru B Daftar total %d err %v, harap 0", h.Total, err)
	}
	if tag, err := lb.Tag(ctx, guruB); err != nil || len(tag) != 0 {
		t.Errorf("guru B Tag = %v %v", tag, err)
	}

	if h, err := lb.Daftar(ctx, admin, bank.SaringBank{}); err != nil || h.Total != 1 || h.Butir[0].NamaPemilik != "guru_a_bs" {
		t.Fatalf("admin Daftar: %v %+v", err, h)
	}
	if _, err := lb.Ubah(ctx, admin, milikA.ID, butirPG(mapel, "Dirapikan admin")); err != nil {
		t.Fatalf("admin Ubah: %v", err)
	}
	if b, _ := lb.Ambil(ctx, guruA, milikA.ID); b.PemilikID != guruAID || b.Pertanyaan != "Dirapikan admin" {
		t.Fatalf("pemilik tetap guru A: %+v", b)
	}

	// Memindah ke mapel yang tidak diampu ditolak.
	ml := master.BaruLayanan(conn)
	lain, err := ml.Buat(ctx, adminID, "IPA-BS", "IPA")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lb.Ubah(ctx, guruA, milikA.ID, butirPG(lain.ID, "Pindah")); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("pindah ke mapel tak diampu = %v", err)
	}
	if pil, err := lb.Mapel(ctx, guruA); err != nil || len(pil) != 1 || pil[0].ID != mapel {
		t.Fatalf("Mapel guru A = %+v %v", pil, err)
	}
	if pil, err := lb.Mapel(ctx, admin); err != nil || len(pil) != 2 {
		t.Fatalf("Mapel admin = %+v %v", pil, err)
	}

	siswa := auth.Pelaku{ID: 1, Peran: auth.PeranSiswa}
	if _, err := lb.Daftar(ctx, siswa, bank.SaringBank{}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("siswa Daftar = %v", err)
	}
}

func TestBankSoal_Saring(t *testing.T) {
	conn, ls, _, guruAID, _, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	buat := func(pertanyaan string, tingkat int, level string, tag ...string) {
		t.Helper()
		m := butirPG(mapel, pertanyaan)
		m.Tingkat, m.Level, m.Tag = tingkat, level, tag
		if _, err := lb.Buat(ctx, guruA, m); err != nil {
			t.Fatalf("buat %q: %v", pertanyaan, err)
		}
	}
	buat("Diskon 50% dari 80 ribu", 7, "C3", "persen")
	buat("Nilai 5_0 ditulis", 8, "C1")
	buat("Luas persegi sisi 4", 0, "C2", "geometri", "persen")
	if _, err := lb.Buat(ctx, guruA, bank.MasukanButir{
		MasukanSoal: bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan luas"}, MapelID: mapel, Tingkat: 9,
	}); err != nil {
		t.Fatal(err)
	}

	cek := func(nama string, f bank.SaringBank, harap int) {
		t.Helper()
		h, err := lb.Daftar(ctx, guruA, f)
		if err != nil || h.Total != harap {
			t.Errorf("%s: total %d err %v, harap %d", nama, h.Total, err, harap)
		}
	}
	cek("semua", bank.SaringBank{}, 4)
	cek("tingkat 7 + tanpa tingkat", bank.SaringBank{Tingkat: 7}, 2)
	cek("tipe essay", bank.SaringBank{Tipe: bank.TipeEssayKertas}, 1)
	cek("level C1", bank.SaringBank{Level: "C1"}, 1)
	cek("tag persen", bank.SaringBank{Tag: " Persen "}, 2)
	cek("cari %", bank.SaringBank{Cari: "%"}, 1)
	cek("cari _", bank.SaringBank{Cari: "_"}, 1)
	cek("cari luas", bank.SaringBank{Cari: "luas"}, 2)
	cek("mapel", bank.SaringBank{MapelID: mapel}, 4)

	// Rincian per tipe mengabaikan saringan tipe, tetap mengikuti saringan lain.
	if n, err := lb.HitungPerTipe(ctx, guruA, bank.SaringBank{Tipe: bank.TipeEssayKertas}); err != nil || n[bank.TipePG] != 3 || n[bank.TipeEssayKertas] != 1 || len(n) != 2 {
		t.Errorf("hitung per tipe: %v err %v", n, err)
	}
	if n, err := lb.HitungPerTipe(ctx, guruA, bank.SaringBank{Tingkat: 7}); err != nil || n[bank.TipePG] != 2 || n[bank.TipeEssayKertas] != 0 {
		t.Errorf("hitung per tipe tingkat 7: %v err %v", n, err)
	}

	h, err := lb.Daftar(ctx, guruA, bank.SaringBank{Halaman: 2, Ukuran: 3})
	if err != nil || h.Total != 4 || len(h.Butir) != 1 || h.Butir[0].Pertanyaan != "Diskon 50% dari 80 ribu" {
		t.Fatalf("halaman 2: %v %+v", err, h)
	}
	tag, err := lb.Tag(ctx, guruA)
	if err != nil || strings.Join(tag, "|") != "geometri|persen" {
		t.Fatalf("Tag = %v %v", tag, err)
	}
}

func TestBankSoal_GambarDanRujukanSoal(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	media := gambar.Baru(t.TempDir())
	ls = ls.DenganGambar(media)
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	nama, err := media.Simpan(ctx, &buf)
	if err != nil {
		t.Fatal(err)
	}
	m := butirPG(mapel, "Perhatikan gambar.")
	m.Gambar = nama
	butir, err := lb.Buat(ctx, guruA, m)
	if err != nil || butir.Gambar != nama {
		t.Fatalf("Buat dengan gambar: %v %q", err, butir.Gambar)
	}
	// Soal ujian merujuk berkas yang sama dan berasal dari butir ini.
	soal, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Salinan", Gambar: nama})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE soal SET bank_soal_id = ? WHERE id = ?`, butir.ID, soal.ID); err != nil {
		t.Fatal(err)
	}
	if b, _ := lb.Ambil(ctx, guruA, butir.ID); b.DipakaiUjian != 1 {
		t.Fatalf("DipakaiUjian = %d, harap 1", b.DipakaiUjian)
	}

	if err := ls.Hapus(ctx, guruA, soal.ID); err != nil {
		t.Fatal(err)
	}
	f, err := media.Buka(nama)
	if err != nil {
		t.Fatalf("berkas masih dirujuk bank harus tetap ada: %v", err)
	}
	f.Close()

	soal2, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Salinan 2", Gambar: nama})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE soal SET bank_soal_id = ? WHERE id = ?`, butir.ID, soal2.ID); err != nil {
		t.Fatal(err)
	}
	if err := lb.Hapus(ctx, guruA, butir.ID); err != nil {
		t.Fatal(err)
	}
	var asal sql.NullInt64
	if err := conn.QueryRow(`SELECT bank_soal_id FROM soal WHERE id = ?`, soal2.ID).Scan(&asal); err != nil || asal.Valid {
		t.Fatalf("soal ujian harus tetap ada dengan bank_soal_id NULL: %v %v", asal, err)
	}
	if f, err := media.Buka(nama); err != nil {
		t.Fatalf("berkas masih dirujuk soal ujian: %v", err)
	} else {
		f.Close()
	}
	if err := ls.Hapus(ctx, guruA, soal2.ID); err != nil {
		t.Fatal(err)
	}
	if f, err := media.Buka(nama); !errors.Is(err, os.ErrNotExist) {
		if f != nil {
			f.Close()
		}
		t.Fatalf("berkas tanpa rujukan harus dihapus: %v", err)
	}
}

func TestBankSoal_GuruDanMapelDipakaiTidakBisaDihapus(t *testing.T) {
	conn, ls, adminID, _, _, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ml := master.BaruLayanan(conn)
	guruC := seedPenggunaBank(t, conn, "guru_c_bs", "guru")
	mapelBaru, err := ml.Buat(ctx, adminID, "BIN-BS", "Bahasa Indonesia")
	if err != nil {
		t.Fatal(err)
	}
	if err := ml.AturGuru(ctx, adminID, mapelBaru.ID, []uint64{guruC}); err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Bank().Buat(ctx, auth.Pelaku{ID: guruC, Peran: auth.PeranGuru}, butirPG(mapelBaru.ID, "Sinonim kata indah")); err != nil {
		t.Fatal(err)
	}
	if err := ml.HapusGuru(ctx, adminID, guruC); !errors.Is(err, master.ErrGuruDipakai) {
		t.Errorf("hapus guru pemilik butir = %v, harap ErrGuruDipakai", err)
	}
	if err := ml.Hapus(ctx, adminID, mapelBaru.ID); !errors.Is(err, master.ErrMapelDipakai) {
		t.Errorf("hapus mapel berisi butir = %v, harap ErrMapelDipakai", err)
	}
}
