package halaman_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/halaman"
)

type bankHalamanPalsu struct {
	butir        []bank.ButirBank
	total        int
	errBuat      error
	errUbah      error
	errHapus     error
	saring       bank.SaringBank
	pelaku       auth.Pelaku
	masukan      bank.MasukanButir
	idUbah       uint64
	panggilBuat  int
	panggilUbah  int
	panggilHapus int
}

func (b *bankHalamanPalsu) Daftar(_ context.Context, p auth.Pelaku, f bank.SaringBank) (bank.HasilBank, error) {
	b.pelaku, b.saring = p, f
	total := b.total
	if total == 0 {
		total = len(b.butir)
	}
	return bank.HasilBank{Butir: b.butir, Total: total}, nil
}

func (b *bankHalamanPalsu) HitungPerTipe(_ context.Context, _ auth.Pelaku, _ bank.SaringBank) (map[bank.Tipe]int, error) {
	n := map[bank.Tipe]int{}
	for _, x := range b.butir {
		n[x.Tipe]++
	}
	return n, nil
}

func (b *bankHalamanPalsu) Ambil(_ context.Context, p auth.Pelaku, id uint64) (bank.ButirBank, error) {
	for _, x := range b.butir {
		if x.ID == id && (p.Peran == auth.PeranAdmin || x.PemilikID == p.ID) {
			return x, nil
		}
	}
	return bank.ButirBank{}, bank.ErrButirTidakAda
}

func (b *bankHalamanPalsu) Buat(_ context.Context, p auth.Pelaku, m bank.MasukanButir) (bank.ButirBank, error) {
	b.pelaku, b.masukan = p, m
	b.panggilBuat++
	return bank.ButirBank{ID: 99}, b.errBuat
}

func (b *bankHalamanPalsu) Ubah(_ context.Context, p auth.Pelaku, id uint64, m bank.MasukanButir) (bank.ButirBank, error) {
	b.pelaku, b.idUbah, b.masukan = p, id, m
	b.panggilUbah++
	return bank.ButirBank{ID: id}, b.errUbah
}

func (b *bankHalamanPalsu) Hapus(_ context.Context, p auth.Pelaku, id uint64) error {
	b.pelaku, b.idUbah = p, id
	b.panggilHapus++
	return b.errHapus
}

func (b *bankHalamanPalsu) Tag(context.Context, auth.Pelaku) ([]string, error) {
	return []string{"pecahan", "<tag>"}, nil
}

func (b *bankHalamanPalsu) Mapel(_ context.Context, p auth.Pelaku) ([]bank.PilihanMapel, error) {
	if p.ID == 10 { // guru tanpa mapel
		return []bank.PilihanMapel{}, nil
	}
	return []bank.PilihanMapel{{ID: 3, Nama: "Matematika"}}, nil
}

func (b *bankHalamanPalsu) Tingkat(context.Context) ([]int, error) { return []int{7, 8, 9}, nil }

func butirPGPalsu() bank.ButirBank {
	return bank.ButirBank{
		ID: 5, PemilikID: 8, NamaPemilik: "Bu <i>Sari</i>", MapelID: 3, NamaMapel: "Matematika", Tingkat: 7, Level: "C2",
		Tag: []string{"<pecahan>"}, Pembahasan: "<u>bagi</u>", Tipe: bank.TipePG, Pertanyaan: "<script>alert(1)</script>", ArahTeks: "ltr",
		Opsi:  json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`),
		Kunci: json.RawMessage(`"B"`), BobotSeratus: 200, DipakaiUjian: 2,
	}
}

func routerBank(t *testing.T, bp *bankHalamanPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin":       {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":        {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-guru-kosong": {ID: 10, Nama: "Guru Baru", Peran: auth.PeranGuru},
			"tok-siswa":       {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		BankSoal: bp,
	})
}

func formBankPG(ubah map[string]string) string {
	v := url.Values{"tipe": {"pg"}, "pertanyaan": {"1/2 + 1/4 = ..."}, "arah_teks": {"ltr"}, "bobot": {"2"},
		"opsi_A": {"3/4"}, "opsi_B": {"2/6"}, "opsi_C": {"1/8"}, "opsi_D": {"2/4"}, "kunci": {"A"},
		"mapel_id": {"3"}, "tingkat": {"7"}, "level": {"C3"}, "tag": {"Pecahan, bab 2; pecahan"}, "sumber": {"LKS"}, "pembahasan": {"Samakan penyebut."},
		"kueri": {"tipe=pg&hal=2"}}
	for k, x := range ubah {
		v.Set(k, x)
	}
	return v.Encode()
}

func TestBankSoalHalaman_Akses(t *testing.T) {
	h := routerBank(t, &bankHalamanPalsu{})
	for _, tc := range []struct {
		token, path string
		code        int
	}{
		{"", "/guru/bank-soal", http.StatusSeeOther},
		{"tok-siswa", "/guru/bank-soal", http.StatusForbidden},
		{"tok-guru", "/admin/bank-soal", http.StatusForbidden},
		{"tok-admin", "/guru/bank-soal", http.StatusForbidden},
		{"tok-guru", "/guru/bank-soal", http.StatusOK},
		{"tok-admin", "/admin/bank-soal", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, tc.path, "", tc.token))
		if rec.Code != tc.code {
			t.Fatalf("%s %s = %d, harap %d", tc.token, tc.path, rec.Code, tc.code)
		}
	}
	// Tanpa layanan bank, rute tidak dipasang.
	h = siapkanRouter(t, halaman.Deps{Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-guru": {ID: 8, Peran: auth.PeranGuru}}}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal", "", "tok-guru"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("tanpa layanan = %d, harap 404", rec.Code)
	}
}

func TestBankSoalHalaman_DaftarEscapeDanSaring(t *testing.T) {
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu()}}
	h := routerBank(t, bp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/bank-soal?cari=bagi&mapel=3&tingkat=7&tipe=pg&level=C2&tag=pecahan&hal=1", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;pecahan&gt;", "Bu &lt;i&gt;Sari&lt;/i&gt;", "&lt;u&gt;bagi&lt;/u&gt;", "Kelas 7", "C2", "2 ujian", "Pemilik", "Hapus filter", "Jumlah soal per tipe sesuai filter", "<dt>Pilihan ganda</dt>", "<dt>Essay diketik</dt>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("halaman tidak memuat %q", want)
		}
	}
	for _, bocor := range []string{"<script>alert(1)", "<i>Sari", "<u>bagi", "<pecahan>", "<tag>"} {
		if strings.Contains(body, bocor) {
			t.Fatalf("tidak di-escape: %q", bocor)
		}
	}
	f := bp.saring
	if f.Cari != "bagi" || f.MapelID != 3 || f.Tingkat != 7 || f.Tipe != bank.TipePG || f.Level != "C2" || f.Tag != "pecahan" {
		t.Fatalf("saringan diteruskan salah: %+v", f)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?level=C9", "", "tok-guru"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Filter tidak dikenal") || bp.saring.Level != "" {
		t.Fatalf("filter tidak sah: %d %+v", rec.Code, bp.saring)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?tingkat=x", "", "tok-guru"))
	if !strings.Contains(rec.Body.String(), "Filter tidak dikenal") || bp.saring.Tingkat != 0 {
		t.Fatalf("tingkat tidak sah harus diabaikan: %+v", bp.saring)
	}
}

func TestBankSoalHalaman_Kosong(t *testing.T) {
	h := routerBank(t, &bankHalamanPalsu{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal", "", "tok-guru"))
	if !strings.Contains(rec.Body.String(), "Bank soal masih kosong") {
		t.Fatal("state kosong tidak tampil")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?tipe=pg", "", "tok-guru"))
	if !strings.Contains(rec.Body.String(), "Tidak ada soal yang cocok") {
		t.Fatal("state filter kosong tidak tampil")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal", "", "tok-guru-kosong"))
	if body := rec.Body.String(); !strings.Contains(body, "belum terdaftar sebagai pengampu") || strings.Contains(body, "?tambah=pg") {
		t.Fatal("guru tanpa mapel harus melihat arahan, tanpa tombol tambah")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?tambah=pg", "", "tok-guru-kosong"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("form tambah tanpa mapel = %d", rec.Code)
	}
}

func TestBankSoalHalaman_BuatDanValidasi(t *testing.T) {
	bp := &bankHalamanPalsu{}
	h := routerBank(t, bp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?tambah=menjodohkan", "", "tok-guru"))
	if body := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(body, "Tambah soal menjodohkan di bank") || !strings.Contains(body, `<option value="3" selected>Matematika</option>`) {
		t.Fatalf("form tambah: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal", formBankPG(nil), "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/bank-soal?hal=2&pesan=butir-dibuat&tipe=pg" {
		t.Fatalf("buat: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	m := bp.masukan
	if m.MapelID != 3 || m.Tingkat != 7 || m.Level != "C3" || strings.Join(m.Tag, "|") != "bab 2|pecahan" || m.Sumber != "LKS" ||
		m.Pembahasan != "Samakan penyebut." || m.Tipe != bank.TipePG || string(m.Kunci) != `"A"` {
		t.Fatalf("masukan: %+v", m)
	}

	for nama, ubah := range map[string]map[string]string{
		"mapel bukan pilihan": {"mapel_id": "4"},
		"level":               {"level": "C8"},
		"tingkat":             {"tingkat": "20"},
		"tag panjang":         {"tag": strings.Repeat("a", 41)},
		"sumber":              {"sumber": strings.Repeat("s", 201)},
		"opsi kosong":         {"opsi_B": ""},
	} {
		bp.panggilBuat = 0
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal", formBankPG(ubah), "tok-guru"))
		if rec.Code != http.StatusBadRequest || bp.panggilBuat != 0 || !strings.Contains(rec.Body.String(), "data-buka-otomatis") {
			t.Errorf("%s: status %d panggil %d", nama, rec.Code, bp.panggilBuat)
		}
	}

	bp.errBuat = akses.ErrTidakBerwenang
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal", formBankPG(nil), "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("domain menolak akses = %d", rec.Code)
	}
}

func TestBankSoalHalaman_UbahDanHapusMilikSendiri(t *testing.T) {
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu()}}
	h := routerBank(t, bp)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?ubah=5", "", "tok-guru"))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `action="/guru/bank-soal/5"`) || !strings.Contains(body, `value="&lt;pecahan&gt;"`) || !strings.Contains(body, `<option value="C2" selected>`) {
		t.Fatalf("form ubah: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal/5", formBankPG(map[string]string{"tipe": "essay_kertas"}), "tok-guru"))
	if rec.Code != http.StatusSeeOther || bp.idUbah != 5 || bp.masukan.Tipe != bank.TipePG {
		t.Fatalf("ubah: %d id %d tipe %q (tipe tidak boleh diganti lewat form)", rec.Code, bp.idUbah, bp.masukan.Tipe)
	}

	// Guru lain (Ambil gagal) mendapat 404, tidak bisa membuka maupun mengubah.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?ubah=5", "", "tok-guru-kosong"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("buka ubah milik orang lain = %d", rec.Code)
	}
	bp.panggilUbah = 0
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal/5", formBankPG(nil), "tok-guru-kosong"))
	if rec.Code != http.StatusNotFound || bp.panggilUbah != 0 {
		t.Fatalf("ubah milik orang lain = %d panggil %d", rec.Code, bp.panggilUbah)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/bank-soal?hapus=5", "", "tok-guru"))
	if !strings.Contains(rec.Body.String(), "Hapus soal dari bank?") || !strings.Contains(rec.Body.String(), `action="/guru/bank-soal/5/hapus"`) {
		t.Fatal("dialog hapus tidak terbuka")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal/5/hapus", "kueri=tag%3Dpecahan", "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/bank-soal?pesan=butir-dihapus&tag=pecahan" || bp.panggilHapus != 1 {
		t.Fatalf("hapus: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	bp.errHapus = bank.ErrButirTidakAda
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/bank-soal/5/hapus", "", "tok-guru"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("hapus milik orang lain = %d", rec.Code)
	}
}
