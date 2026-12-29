package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/penilaian"
)

func reqImporEssay(target, namaFile, isi, tok string, t *testing.T) *http.Request {
	t.Helper()
	ct, buf := buatMultipartUpload(t, namaFile, []byte(isi))
	req := httptest.NewRequest(http.MethodPost, target, buf)
	req.Header.Set("Content-Type", ct)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
	return req
}

func TestImporEssay_AksesDanUnggah(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	h := routerEssay(t, ep)
	for _, rute := range []string{"/admin/ujian/7/nilai-essay/impor", "/admin/ujian/7/nilai-essay/impor/template.csv", "/admin/ujian/7/nilai-essay/impor/template.xlsx"} {
		if rec := jalankanEssay(h, reqToken("GET", rute, "", "")); rec.Code != http.StatusSeeOther {
			t.Errorf("%s anonim: %d", rute, rec.Code)
		}
		if rec := jalankanEssay(h, reqToken("GET", rute, "", "tok-siswa")); rec.Code != http.StatusForbidden {
			t.Errorf("%s siswa: %d", rute, rec.Code)
		}
		if rec := jalankanEssay(h, reqToken("GET", rute, "", "tok-admin")); rec.Code != http.StatusOK {
			t.Errorf("%s admin: %d", rute, rec.Code)
		}
	}
	rec := jalankanEssay(h, reqToken("GET", "/admin/ujian/7/nilai-essay/impor", "", "tok-admin"))
	b := rec.Body.String()
	for _, mau := range []string{"nilai-essay/impor/template.xlsx", "nilai-essay/impor/template.csv", `name="berkas"`, "soal N", "tidak mengubah"} {
		if !strings.Contains(b, mau) {
			t.Errorf("halaman unggah tidak memuat %q", mau)
		}
	}
}

func TestImporEssay_TemplateMemuatSiswaDanKolomSoal(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	rec := jalankanEssay(routerEssay(t, ep), reqToken("GET", "/guru/ujian/7/nilai-essay/impor/template.csv", "", "tok-guru"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Disposition"), "template-nilai-essay") {
		t.Fatalf("kode %d header %q", rec.Code, rec.Header().Get("Content-Disposition"))
	}
	b := rec.Body.String()
	if !strings.Contains(b, "nomor_peserta,nama,soal 3,soal 4") || !strings.Contains(b, "1001,Ani <i>,2.50,") {
		t.Fatalf("isi template salah: %q", b)
	}
	if ep.pelaku.ID != 8 {
		t.Fatal("template harus lewat otorisasi domain dengan pelaku guru")
	}
}

func TestImporEssay_PratinjauTanpaGalatMenampilkanFormSimpan(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh(), hasilImpor: penilaian.HasilImporEssay{
		Perubahan: []penilaian.PerubahanEssay{
			{SesiID: 21, SoalID: 12, NIS: "1001", Nama: "Ani <i>", Kelas: "8A", Urutan: 4, Awal: "", Baru: "3.00", SkorSeratus: 300},
			{SesiID: 22, SoalID: 11, NIS: "1002", Nama: "Budi", Kelas: "8A", Urutan: 3, Awal: "1.00", Baru: "2.00", SkorSeratus: 200},
		},
		TanpaPerubahan: 1,
	}}
	rec := jalankanEssay(routerEssay(t, ep), reqImporEssay("/admin/ujian/7/nilai-essay/impor", "nilai.csv", "nomor_peserta;soal 3\n1001;1\n", "tok-admin", t))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	for _, mau := range []string{`action="/admin/ujian/7/nilai-essay"`, `name="skor_21_12" value="3.00"`, `name="awal_21_12" value=""`, `name="skor_22_11" value="2.00"`, `name="awal_22_11" value="1.00"`, "Ani &lt;i&gt;", "Simpan 2 perubahan", "1 sel tidak berubah"} {
		if !strings.Contains(b, mau) {
			t.Errorf("tidak memuat %q", mau)
		}
	}
	if len(ep.barisImpor) != 1 || ep.barisImpor[0].NIS != "1001" || ep.barisImpor[0].Skor[3] != "1" {
		t.Fatalf("baris dari file salah: %+v", ep.barisImpor)
	}
	if ep.simpan != 0 {
		t.Fatal("pratinjau tidak boleh menyimpan")
	}
}

func TestImporEssay_PratinjauBerGalatTanpaFormSimpan(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh(), hasilImpor: penilaian.HasilImporEssay{
		Galat: []penilaian.GalatImporEssay{{Baris: 3, Kolom: "soal 3", Pesan: "Skor harus angka 0 sampai 4.00."}, {Baris: 5, Kolom: "nomor_peserta", Pesan: "NIS 9 tidak punya sesi selesai pada ujian ini."}},
	}}
	rec := jalankanEssay(routerEssay(t, ep), reqImporEssay("/guru/ujian/7/nilai-essay/impor", "nilai.csv", "nomor_peserta;soal 3\n1001;9\n", "tok-guru", t))
	if rec.Code != http.StatusOK {
		t.Fatalf("kode %d", rec.Code)
	}
	b := rec.Body.String()
	if !strings.Contains(b, "Skor harus angka 0 sampai 4.00.") || !strings.Contains(b, "2 galat") || strings.Contains(b, "Simpan ") {
		t.Fatalf("galat harus tampil tanpa tombol simpan: %q", b)
	}
}

func TestImporEssay_TanpaPerubahan(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh(), hasilImpor: penilaian.HasilImporEssay{TanpaPerubahan: 3}}
	rec := jalankanEssay(routerEssay(t, ep), reqImporEssay("/admin/ujian/7/nilai-essay/impor", "nilai.csv", "nomor_peserta;soal 3\n1001;2.5\n", "tok-admin", t))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Tidak ada perubahan") || strings.Contains(rec.Body.String(), "Simpan ") {
		t.Fatalf("kode %d", rec.Code)
	}
}

func TestImporEssay_FileTidakSah(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh()}
	h := routerEssay(t, ep)
	if rec := jalankanEssay(h, reqImporEssay("/admin/ujian/7/nilai-essay/impor", "nilai.txt", "x", "tok-admin", t)); rec.Code != http.StatusBadRequest {
		t.Errorf("ekstensi salah: %d", rec.Code)
	}
	rec := jalankanEssay(h, reqImporEssay("/admin/ujian/7/nilai-essay/impor", "nilai.csv", "kolom;lain\n1;2\n", "tok-admin", t))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "File tidak bisa dibaca") {
		t.Errorf("header salah: %d", rec.Code)
	}
	if ep.barisImpor != nil {
		t.Error("domain tidak boleh dipanggil untuk file rusak")
	}
}

func TestImporEssay_GuruLain403(t *testing.T) {
	ep := &essayPalsu{papan: papanContoh(), errImpor: akses.ErrTidakBerwenang}
	rec := jalankanEssay(routerEssay(t, ep), reqImporEssay("/guru/ujian/7/nilai-essay/impor", "nilai.csv", "nomor_peserta;soal 3\n1001;1\n", "tok-guru", t))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("kode %d", rec.Code)
	}
}
