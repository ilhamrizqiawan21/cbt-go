package bank_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// BS-14: pembaca berkas, impor atomik, ekspor, dan template.

func TestBacaButir_TemplateDapatDiunggahBalik(t *testing.T) {
	for _, f := range []bank.FormatBerkas{bank.FormatCSV, bank.FormatXLSX} {
		var buf bytes.Buffer
		if err := bank.TulisTemplateButir(&buf, f); err != nil {
			t.Fatalf("%s: template: %v", f, err)
		}
		baris, err := bank.BacaButir(&buf, f)
		if err != nil {
			t.Fatalf("%s: baca template: %v", f, err)
		}
		if len(baris) != 3 {
			t.Fatalf("%s: %d baris, harap 3 (satu per tipe)", f, len(baris))
		}
		for _, b := range baris {
			if b.Galat != "" {
				t.Fatalf("%s: baris %d galat %q (kolom %s)", f, b.Nomor, b.Galat, b.Kolom)
			}
		}
		if baris[0].Masukan.Tipe != bank.TipePG || baris[0].Masukan.Tingkat != 7 || baris[0].Masukan.Level != "C2" || baris[0].Masukan.Tag[0] != "perkalian" {
			t.Fatalf("%s: baris PG tidak sesuai: %+v", f, baris[0].Masukan)
		}
		if baris[1].Masukan.Tipe != bank.TipeMenjodohkan || baris[1].Masukan.BobotSeratus != 300 {
			t.Fatalf("%s: baris jodoh tidak sesuai: %+v", f, baris[1].Masukan)
		}
	}
}

func TestBacaButir_GalatPerBarisDanBerkas(t *testing.T) {
	csv := "tipe;pertanyaan;a;b;c;d;kunci;pasangan;bobot\n" +
		"pg;Soal ok;1;2;3;4;B;;\n" + // 2: sah (pemisah ; terdeteksi)
		"pg;Kunci salah;1;2;3;4;Z;;\n" + // 3
		"pg;Opsi D kosong;1;2;3;;A;;\n" + // 4
		"menjodohkan;Tanpa panah;;;;;;satu dua;\n" + // 5
		"essay_kertas;Essay berkunci;;;;;A;;\n" + // 6
		"benar_salah;Tipe belum didukung;;;;;benar;;\n" + // 7
		"pg;Bobot;1;2;3;4;A;;2,555\n" + // 8
		"rahasia;Tipe;;;;;;;\n" + // 9
		";;;;;;;;\n" + // kosong dilewati
		"pg;=1+1;a;b;c;d;A;;\n" // 11 sah: teks berawalan = tetap teks polos
	baris, err := bank.BacaButir(strings.NewReader(csv), bank.FormatCSV)
	if err != nil {
		t.Fatalf("BacaButir: %v", err)
	}
	harap := map[int]string{2: "", 3: "kunci", 4: "d", 5: "pasangan", 6: "kunci", 7: "tipe", 8: "bobot", 9: "tipe", 11: ""}
	if len(baris) != len(harap) {
		t.Fatalf("%d baris, harap %d", len(baris), len(harap))
	}
	for _, b := range baris {
		kolom, ada := harap[b.Nomor]
		if !ada {
			t.Fatalf("baris %d tidak diharapkan", b.Nomor)
		}
		if (kolom == "") != (b.Galat == "") || b.Kolom != kolom {
			t.Fatalf("baris %d: kolom=%q galat=%q, harap kolom %q", b.Nomor, b.Kolom, b.Galat, kolom)
		}
	}
	if last := baris[len(baris)-1]; last.Masukan.Pertanyaan != "=1+1" {
		t.Fatalf("rumus harus tetap teks polos: %q", last.Masukan.Pertanyaan)
	}

	salah := map[string]string{
		"header tak dikenal": "tipe,pertanyaan,aneh\npg,x,y\n",
		"kolom wajib hilang": "tipe,a\npg,x\n",
		"duplikat":           "tipe,pertanyaan,tipe\npg,x,pg\n",
		"kosong":             "",
	}
	for nama, isi := range salah {
		if _, err := bank.BacaButir(strings.NewReader(isi), bank.FormatCSV); !errors.Is(err, bank.ErrBerkasBank) {
			t.Fatalf("%s: %v, harap ErrBerkasBank", nama, err)
		}
	}
	if _, err := bank.BacaButir(strings.NewReader("bukan xlsx"), bank.FormatXLSX); !errors.Is(err, bank.ErrBerkasBank) {
		t.Fatalf("xlsx rusak: %v", err)
	}
	besar := "tipe,pertanyaan\n" + strings.Repeat("essay_kertas,x\n", bank.MaksBarisImporBank+1)
	if _, err := bank.BacaButir(strings.NewReader(besar), bank.FormatCSV); !errors.Is(err, bank.ErrBerkasBank) {
		t.Fatalf("> batas baris: %v", err)
	}
	raksasa := strings.Repeat("a", bank.MaksUkuranImporBank+10)
	if _, err := bank.BacaButir(strings.NewReader(raksasa), bank.FormatCSV); !errors.Is(err, bank.ErrBerkasBank) {
		t.Fatalf("> batas ukuran: %v", err)
	}
}

func TestBankImpor_EksporLaluImporBalik(t *testing.T) {
	conn, ls, _, guruAID, guruBID, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	// Isi bank dari template (semua tipe), lalu ekspor dan impor ulang dari berkas ekspor.
	var tpl bytes.Buffer
	if err := bank.TulisTemplateButir(&tpl, bank.FormatXLSX); err != nil {
		t.Fatalf("template: %v", err)
	}
	baris, err := bank.BacaButir(&tpl, bank.FormatXLSX)
	if err != nil {
		t.Fatalf("baca template: %v", err)
	}
	var masukan []bank.MasukanButir
	for _, b := range baris {
		masukan = append(masukan, b.Masukan)
	}
	if n, err := lb.Impor(ctx, guruA, mapel, masukan, bank.FormatXLSX); err != nil || n != 3 {
		t.Fatalf("Impor = %d err=%v", n, err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiBankSoalImpor)).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit impor = %d err=%v", n, err)
	}

	semua, err := lb.DaftarSemua(ctx, guruA, bank.SaringBank{})
	if err != nil || len(semua) != 3 {
		t.Fatalf("DaftarSemua = %d err=%v", len(semua), err)
	}
	for _, f := range []bank.FormatBerkas{bank.FormatCSV, bank.FormatXLSX} {
		var buf bytes.Buffer
		if err := bank.TulisButir(&buf, f, semua); err != nil {
			t.Fatalf("%s ekspor: %v", f, err)
		}
		balik, err := bank.BacaButir(&buf, f)
		if err != nil || len(balik) != 3 {
			t.Fatalf("%s baca ekspor: %d baris err=%v", f, len(balik), err)
		}
		for _, b := range balik {
			if b.Galat != "" {
				t.Fatalf("%s: baris %d galat %q", f, b.Nomor, b.Galat)
			}
		}
	}

	// Pasangan dan pengecoh bertahan lewat ekspor.
	var jodoh bank.ButirBank
	for _, b := range semua {
		if b.Tipe == bank.TipeMenjodohkan {
			jodoh = b
		}
	}
	var buf bytes.Buffer
	_ = bank.TulisButir(&buf, bank.FormatCSV, []bank.ButirBank{jodoh})
	if s := buf.String(); !strings.Contains(s, "Indonesia => Jakarta") || !strings.Contains(s, "Seoul") {
		t.Fatalf("ekspor jodoh kehilangan pasangan/pengecoh: %q", s)
	}

	// Guru B tidak melihat butir guru A dan tidak boleh mengimpor ke mapel yang tidak diampu.
	if sB, err := lb.DaftarSemua(ctx, guruB, bank.SaringBank{}); err != nil || len(sB) != 0 {
		t.Fatalf("guru B melihat %d butir err=%v", len(sB), err)
	}
	if _, err := lb.Impor(ctx, guruB, mapel, masukan[:1], bank.FormatCSV); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru B impor: %v, harap ErrTidakBerwenang", err)
	}
}

func TestBankImpor_AtomikDanProteksiRumus(t *testing.T) {
	conn, ls, _, guruAID, _, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	rusak := []bank.MasukanButir{
		butirPG(mapel, "Sah"),
		{MasukanSoal: bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Tanpa opsi"}},
	}
	if _, err := lb.Impor(ctx, guruA, mapel, rusak, bank.FormatCSV); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("impor rusak: %v, harap ErrInputSoal", err)
	}
	var sisa int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM bank_soal`).Scan(&sisa); err != nil || sisa != 0 {
		t.Fatalf("tidak boleh ada yang tersimpan: %d err=%v", sisa, err)
	}
	if _, err := lb.Impor(ctx, guruA, mapel, nil, bank.FormatCSV); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("kosong: %v", err)
	}

	// Ekspor CSV melindungi sel berawalan rumus; impor membukanya kembali.
	b, err := lb.Buat(ctx, guruA, butirPG(mapel, "=HYPERLINK(\"http://x\")"))
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	var buf bytes.Buffer
	if err := bank.TulisButir(&buf, bank.FormatCSV, []bank.ButirBank{b}); err != nil {
		t.Fatalf("ekspor: %v", err)
	}
	if !strings.Contains(buf.String(), "'=HYPERLINK") {
		t.Fatalf("sel rumus tidak dilindungi: %q", buf.String())
	}
	balik, err := bank.BacaButir(&buf, bank.FormatCSV)
	if err != nil || len(balik) != 1 || balik[0].Masukan.Pertanyaan != `=HYPERLINK("http://x")` {
		t.Fatalf("impor balik: %+v err=%v", balik, err)
	}
}
