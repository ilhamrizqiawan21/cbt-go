package sesi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

const (
	opsiPGMuat    = `[{"id":"A","teks":"Alpha"},{"id":"B","teks":"Beta"},{"id":"C","teks":"Gamma"},{"id":"D","teks":"Delta"}]`
	opsiJodohMuat = `{"kiri":[{"id":"k1","teks":"Kiri 1"},{"id":"k2","teks":"Kiri 2"}],"kanan":[{"id":"n1","teks":"Kanan 1"},{"id":"n2","teks":"Kanan 2"},{"id":"n3","teks":"Kanan 3"}]}`
)

func seedSoalMuat(t *testing.T, f *mulaiFixture, urutan int, tipe, pertanyaan, opsi, kunci string, bobot string) uint64 {
	t.Helper()
	var opsiArg, kunciArg any
	if opsi != "" {
		opsiArg = opsi
	}
	if kunci != "" {
		kunciArg = kunci
	}
	return mulaiExec(t, f.c,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, opsi, kunci, bobot) VALUES (?, ?, ?, ?, 'ltr', ?, ?, ?)`,
		f.u, urutan, tipe, pertanyaan, opsiArg, kunciArg, bobot,
	)
}

func TestMuat_TanpaKunci(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	seedSoalMuat(t, f, 1, "pg", "Pertanyaan PG", opsiPGMuat, `"KUNCI_RAHASIA_PG"`, "2.50")
	seedSoalMuat(t, f, 2, "menjodohkan", "Pertanyaan Jodoh", opsiJodohMuat, `{"k1":"KUNCI_RAHASIA_JODOH"}`, "3.00")
	seedSoalMuat(t, f, 3, "essay_kertas", "Pertanyaan Essay", "", "", "5.00")

	info := f.mulai(t)
	muatan, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat: %v", err)
	}
	if len(muatan.Soal) != 3 {
		t.Fatalf("len(Soal) = %d, harap 3", len(muatan.Soal))
	}

	raw, err := json.Marshal(muatan)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	teks := string(raw)
	for _, larangan := range []string{`"kunci"`, `"bobot"`, "KUNCI_RAHASIA_PG", "KUNCI_RAHASIA_JODOH"} {
		if strings.Contains(teks, larangan) {
			t.Fatalf("JSON Muatan membocorkan %q: %s", larangan, teks)
		}
	}
}

func TestMuat_UrutanStabil(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	for i := 1; i <= 6; i++ {
		seedSoalMuat(t, f, i, "pg", fmt.Sprintf("Soal %d", i), opsiPGMuat, `"A"`, "2.00")
	}
	seedSoalMuat(t, f, 7, "menjodohkan", "Soal Jodoh", opsiJodohMuat, `{"k1":"n1","k2":"n2"}`, "2.00")

	info := f.mulai(t)
	m1, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat 1: %v", err)
	}
	m2, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat 2: %v", err)
	}

	if len(m1.Soal) != 7 || len(m2.Soal) != 7 {
		t.Fatalf("len soal = %d/%d, harap 7", len(m1.Soal), len(m2.Soal))
	}
	for i := range m1.Soal {
		if m1.Soal[i].Urutan != i+1 || m2.Soal[i].Urutan != i+1 {
			t.Fatalf("Urutan[%d] = %d/%d, harap %d", i, m1.Soal[i].Urutan, m2.Soal[i].Urutan, i+1)
		}
		if m1.Soal[i].ID != m2.Soal[i].ID || string(m1.Soal[i].Opsi) != string(m2.Soal[i].Opsi) {
			t.Fatalf("urutan/opsi tidak stabil pada indeks %d: m1=(%d,%s) m2=(%d,%s)",
				i, m1.Soal[i].ID, string(m1.Soal[i].Opsi), m2.Soal[i].ID, string(m2.Soal[i].Opsi))
		}
	}
}

func TestMuat_AcakMati(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	mulaiExec(t, f.c, `UPDATE ujian SET acak_soal = FALSE, acak_opsi = FALSE WHERE id = ?`, f.u)
	id1 := seedSoalMuat(t, f, 1, "pg", "Soal 1", opsiPGMuat, `"A"`, "2.00")
	id2 := seedSoalMuat(t, f, 2, "menjodohkan", "Soal 2", opsiJodohMuat, `{"k1":"n1","k2":"n2"}`, "2.00")
	id3 := seedSoalMuat(t, f, 3, "essay_kertas", "Soal 3", "", "", "2.00")

	info := f.mulai(t)
	m, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat: %v", err)
	}
	if len(m.Soal) != 3 {
		t.Fatalf("len(Soal) = %d, harap 3", len(m.Soal))
	}
	if m.Soal[0].ID != id1 || m.Soal[1].ID != id2 || m.Soal[2].ID != id3 {
		t.Fatalf("urutan berubah saat acak_soal=false: [%d, %d, %d]", m.Soal[0].ID, m.Soal[1].ID, m.Soal[2].ID)
	}

	var pg []bank.OpsiPG
	if err := json.Unmarshal(m.Soal[0].Opsi, &pg); err != nil {
		t.Fatalf("unmarshal PG: %v", err)
	}
	for i, id := range bank.IDOpsiPG {
		if pg[i].ID != id {
			t.Fatalf("opsi PG tidak urut A-D: %+v", pg)
		}
	}

	var jd bank.OpsiJodoh
	if err := json.Unmarshal(m.Soal[1].Opsi, &jd); err != nil {
		t.Fatalf("unmarshal jodoh: %v", err)
	}
	if len(jd.Kanan) != 3 || jd.Kanan[0].ID != "n1" || jd.Kanan[1].ID != "n2" || jd.Kanan[2].ID != "n3" {
		t.Fatalf("kanan menjodohkan berubah saat acak_opsi=false: %+v", jd.Kanan)
	}
	if string(m.Soal[2].Opsi) != "null" && len(m.Soal[2].Opsi) != 0 {
		t.Fatalf("essay_kertas opsi = %s, harap null", string(m.Soal[2].Opsi))
	}
}

func TestMuat_SeedBeda(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	for i := 1; i <= 10; i++ {
		seedSoalMuat(t, f, i, "pg", fmt.Sprintf("Soal %d", i), opsiPGMuat, `"A"`, "2.00")
	}

	info1 := f.mulai(t)
	// Siswa 2 di kelas yang sama.
	s2 := mulaiExec(t, f.c, "INSERT INTO siswa(nis,nama,kelas_id,pin_hash) VALUES (?,?,?,?)", "mulai-002", "Siswa Dua", f.k, "tidak-dipakai")
	login2, err := auth.BaruPenyimpanDB(f.c).Buat(ctx, auth.SesiBaru{SiswaID: s2})
	if err != nil {
		t.Fatal(err)
	}
	p2 := sesi.Perangkat{SiswaID: s2, DeviceHash: mulaiHash(login2.DeviceToken), Jenis: "laptop"}
	info2, err := f.l.Mulai(ctx, p2, f.u, "")
	if err != nil {
		t.Fatal(err)
	}

	// Tetapkan seed berbeda secara eksplisit agar tes deterministik.
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET seed_acak = 101 WHERE id = ?`, info1.SesiID)
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET seed_acak = 202 WHERE id = ?`, info2.SesiID)

	m1, err := f.l.Muat(ctx, f.p, info1.SesiID)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := f.l.Muat(ctx, p2, info2.SesiID)
	if err != nil {
		t.Fatal(err)
	}

	sama := true
	for i := range m1.Soal {
		if m1.Soal[i].ID != m2.Soal[i].ID {
			sama = false
			break
		}
	}
	if sama {
		t.Fatalf("dua seed berbeda (101 vs 202) menghasilkan urutan soal identik")
	}
}

func TestMuat_JawabanTersimpan(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	id1 := seedSoalMuat(t, f, 1, "pg", "Soal 1", opsiPGMuat, `"A"`, "2.00")
	id2 := seedSoalMuat(t, f, 2, "pg", "Soal 2", opsiPGMuat, `"B"`, "2.00")

	info := f.mulai(t)
	mulaiExec(t, f.c, `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES (?, ?, ?, ?)`,
		info.SesiID, id1, `"C"`, 4)

	m, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat: %v", err)
	}
	var temu1, temu2 bool
	for _, s := range m.Soal {
		switch s.ID {
		case id1:
			temu1 = true
			if string(s.Jawaban) != `"C"` || s.Versi != 4 {
				t.Fatalf("soal 1 jawaban=%s versi=%d, harap \"C\"/4", string(s.Jawaban), s.Versi)
			}
		case id2:
			temu2 = true
			if s.Jawaban != nil || s.Versi != 0 {
				t.Fatalf("soal 2 jawaban=%s versi=%d, harap nil/0", string(s.Jawaban), s.Versi)
			}
		}
	}
	if !temu1 || !temu2 {
		t.Fatalf("soal tidak lengkap: temu1=%v temu2=%v", temu1, temu2)
	}
}

func TestMuat_KeluarPaksa(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	seedSoalMuat(t, f, 1, "pg", "Soal 1", opsiPGMuat, `"A"`, "2.00")
	info := f.mulai(t)
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET status = 'keluar_paksa' WHERE id = ?`, info.SesiID)

	m, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat keluar_paksa: %v", err)
	}
	if m.Info.SesiID != info.SesiID || m.Info.Status != sesi.StatusKeluarPaksa {
		t.Fatalf("Info salah: %+v", m.Info)
	}
	if m.Soal != nil {
		t.Fatalf("Soal harus nil saat keluar_paksa, got len=%d", len(m.Soal))
	}
}

func TestMuat_Penolakan(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()
	info := f.mulai(t)

	// Hash kosong -> ErrInputTidakSah.
	if _, err := f.l.Muat(ctx, sesi.Perangkat{SiswaID: f.p.SiswaID, DeviceHash: ""}, info.SesiID); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatalf("hash kosong got %v, harap ErrInputTidakSah", err)
	}

	// Sesi tidak ada / milik siswa lain -> ErrSesiTidakAda.
	if _, err := f.l.Muat(ctx, f.p, 999999); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("sesi tidak ada got %v, harap ErrSesiTidakAda", err)
	}
	if _, err := f.l.Muat(ctx, sesi.Perangkat{SiswaID: f.p.SiswaID + 999, DeviceHash: f.p.DeviceHash}, info.SesiID); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("siswa lain got %v, harap ErrSesiTidakAda", err)
	}

	// Token lama -> ErrTokenLama.
	if _, err := f.l.Muat(ctx, sesi.Perangkat{SiswaID: f.p.SiswaID, DeviceHash: mulaiHash("token-lain")}, info.SesiID); !errors.Is(err, sesi.ErrTokenLama) {
		t.Fatalf("token lama got %v, harap ErrTokenLama", err)
	}

	// belum_mulai -> ErrSesiTidakAktif.
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET status = 'belum_mulai' WHERE id = ?`, info.SesiID)
	if _, err := f.l.Muat(ctx, f.p, info.SesiID); !errors.Is(err, sesi.ErrSesiTidakAktif) {
		t.Fatalf("belum_mulai got %v, harap ErrSesiTidakAktif", err)
	}

	// selesai -> ErrSudahSelesai.
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET status = 'selesai', cara_selesai = 'siswa', selesai_pada = NOW() WHERE id = ?`, info.SesiID)
	if _, err := f.l.Muat(ctx, f.p, info.SesiID); !errors.Is(err, sesi.ErrSudahSelesai) {
		t.Fatalf("selesai got %v, harap ErrSudahSelesai", err)
	}
}

func TestMuat_Ukuran50Soal(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	for i := 1; i <= 50; i++ {
		seedSoalMuat(t, f, i, "pg", fmt.Sprintf("Pertanyaan nomor %d untuk uji muat 50 soal PG", i), opsiPGMuat, `"B"`, "2.00")
	}

	info := f.mulai(t)
	m, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat 50 soal: %v", err)
	}
	if len(m.Soal) != 50 {
		t.Fatalf("len(Soal) = %d, harap 50", len(m.Soal))
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	t.Logf("ukuran JSON Muatan 50 soal PG: %d byte", len(raw))
}

func TestMuat_AcakOpsiAktif(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	for i := 1; i <= 5; i++ {
		seedSoalMuat(t, f, i, "pg", fmt.Sprintf("Soal PG %d", i), opsiPGMuat, `"A"`, "2.00")
	}
	const opsiJodoh4 = `{"kiri":[{"id":"k1","teks":"Kiri 1"},{"id":"k2","teks":"Kiri 2"}],"kanan":[{"id":"n1","teks":"Kanan 1"},{"id":"n2","teks":"Kanan 2"},{"id":"n3","teks":"Kanan 3"},{"id":"n4","teks":"Kanan 4"}]}`
	idJodoh := seedSoalMuat(t, f, 6, "menjodohkan", "Soal Jodoh 4", opsiJodoh4, `{"k1":"n1","k2":"n2"}`, "2.00")

	var opsiPGAsli []bank.OpsiPG
	if err := json.Unmarshal([]byte(opsiPGMuat), &opsiPGAsli); err != nil {
		t.Fatal(err)
	}
	var opsiJodohAsli bank.OpsiJodoh
	if err := json.Unmarshal([]byte(opsiJodoh4), &opsiJodohAsli); err != nil {
		t.Fatal(err)
	}

	info := f.mulai(t)
	const seedTetap uint64 = 42
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET seed_acak = ? WHERE id = ?`, seedTetap, info.SesiID)

	m, err := f.l.Muat(ctx, f.p, info.SesiID)
	if err != nil {
		t.Fatalf("Muat: %v", err)
	}
	if len(m.Soal) != 6 {
		t.Fatalf("len(Soal) = %d, harap 6", len(m.Soal))
	}

	adaPGBerbedaABCD := false
	temuJodoh := false
	for _, s := range m.Soal {
		switch s.Tipe {
		case bank.TipePG:
			var got []bank.OpsiPG
			if err := json.Unmarshal(s.Opsi, &got); err != nil {
				t.Fatalf("unmarshal PG %d: %v", s.ID, err)
			}
			want := sesi.AcakOpsiPG(seedTetap, s.ID, opsiPGAsli, true)
			if !slices.Equal(got, want) {
				t.Fatalf("opsi PG %d tidak cocok: got=%+v want=%+v", s.ID, got, want)
			}
			for i, id := range bank.IDOpsiPG {
				if got[i].ID != id {
					adaPGBerbedaABCD = true
					break
				}
			}

		case bank.TipeMenjodohkan:
			if s.ID != idJodoh {
				t.Fatalf("ID menjodohkan = %d, harap %d", s.ID, idJodoh)
			}
			temuJodoh = true
			var got bank.OpsiJodoh
			if err := json.Unmarshal(s.Opsi, &got); err != nil {
				t.Fatalf("unmarshal jodoh %d: %v", s.ID, err)
			}
			if !slices.Equal(got.Kiri, opsiJodohAsli.Kiri) {
				t.Fatalf("sisi kiri menjodohkan berubah: got=%+v want=%+v", got.Kiri, opsiJodohAsli.Kiri)
			}
			wantKanan := sesi.AcakKanan(seedTetap, s.ID, opsiJodohAsli, true).Kanan
			if !slices.Equal(got.Kanan, wantKanan) {
				t.Fatalf("sisi kanan menjodohkan tidak cocok: got=%+v want=%+v", got.Kanan, wantKanan)
			}
		}
	}

	if !temuJodoh {
		t.Fatalf("soal menjodohkan tidak ditemukan")
	}
	if !adaPGBerbedaABCD {
		t.Fatalf("tidak ada satu pun soal PG yang teracak berbeda dari A-B-C-D untuk seed %d", seedTetap)
	}
}

func TestMuat_KueriTetap(t *testing.T) {
	const (
		kueriMuatSedangUjian int64 = 4
		kueriMuatKeluarPaksa int64 = 2
	)
	ctx := context.Background()

	jalankan := func(n int, keluarPaksa bool) int64 {
		t.Helper()
		c, h := testdb.BaruHitung(t)
		f := mulaiBaruDari(t, c)

		var pgID uint64
		for i := 1; i <= n; i++ {
			switch i % 3 {
			case 1:
				id := seedSoalMuat(t, f, i, "pg", fmt.Sprintf("Soal PG %d", i), opsiPGMuat, `"A"`, "2.00")
				if pgID == 0 {
					pgID = id
				}
			case 2:
				seedSoalMuat(t, f, i, "menjodohkan", fmt.Sprintf("Soal Jodoh %d", i), opsiJodohMuat, `{"k1":"n1","k2":"n2"}`, "2.00")
			default:
				seedSoalMuat(t, f, i, "essay_kertas", fmt.Sprintf("Soal Essay %d", i), "", "", "2.00")
			}
		}

		info := f.mulai(t)
		mulaiExec(t, f.c, `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES (?, ?, ?, 1)`, info.SesiID, pgID, `"A"`)
		if keluarPaksa {
			mulaiExec(t, f.c, `UPDATE sesi_ujian SET status = 'keluar_paksa' WHERE id = ?`, info.SesiID)
		}

		var m sesi.Muatan
		var err error
		jumlah := h.Ukur(func() {
			m, err = f.l.Muat(ctx, f.p, info.SesiID)
		})
		if err != nil {
			t.Fatalf("Muat (n=%d, keluarPaksa=%v): %v", n, keluarPaksa, err)
		}
		if keluarPaksa {
			if m.Soal != nil {
				t.Fatalf("keluar_paksa: Soal = %+v, harap nil", m.Soal)
			}
		} else if len(m.Soal) != n {
			t.Fatalf("len(Soal) = %d, harap %d", len(m.Soal), n)
		}
		return jumlah
	}

	kecil := jalankan(5, false)
	besar := jalankan(50, false)
	keluar := jalankan(5, true)
	t.Logf("Muat statement: 5 soal=%d, 50 soal=%d, keluar_paksa=%d", kecil, besar, keluar)
	if kecil != besar {
		t.Fatalf("statement sedang_ujian tidak tetap: 5 soal=%d != 50 soal=%d", kecil, besar)
	}
	if kecil != kueriMuatSedangUjian {
		t.Fatalf("statement sedang_ujian = %d, harap %d", kecil, kueriMuatSedangUjian)
	}
	if keluar != kueriMuatKeluarPaksa {
		t.Fatalf("statement keluar_paksa = %d, harap %d", keluar, kueriMuatKeluarPaksa)
	}
}
