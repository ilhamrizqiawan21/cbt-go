package halaman_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// Tambahan bankHalamanPalsu untuk BS-12..BS-15 (antarmuka pengelolaBankMassal).
type catatanMassal struct {
	ujianID    uint64
	ids        []uint64
	ubah       bank.UbahMassal
	hapus      []uint64
	impor      []bank.MasukanButir
	imporMapel uint64
	keBank     []uint64
	errUjian   error
	errUbah    error
	errImpor   error
	panggil    map[string]int
}

var massalPer = map[*bankHalamanPalsu]*catatanMassal{}

func (b *bankHalamanPalsu) c() *catatanMassal {
	if massalPer[b] == nil {
		massalPer[b] = &catatanMassal{panggil: map[string]int{}}
	}
	return massalPer[b]
}

func (b *bankHalamanPalsu) AmbilKeUjian(_ context.Context, _ auth.Pelaku, ujianID uint64, ids []uint64) ([]bank.Soal, error) {
	c := b.c()
	c.panggil["ambil"]++
	c.ujianID, c.ids = ujianID, ids
	return nil, c.errUjian
}
func (b *bankHalamanPalsu) SimpanDariUjian(_ context.Context, _ auth.Pelaku, ujianID uint64, ids []uint64) ([]bank.ButirBank, error) {
	c := b.c()
	c.panggil["kebank"]++
	c.ujianID, c.keBank = ujianID, ids
	return nil, nil
}
func (b *bankHalamanPalsu) UbahMassal(_ context.Context, _ auth.Pelaku, ids []uint64, u bank.UbahMassal) (int, error) {
	c := b.c()
	c.panggil["ubah"]++
	c.ids, c.ubah = ids, u
	return len(ids), c.errUbah
}
func (b *bankHalamanPalsu) HapusMassal(_ context.Context, _ auth.Pelaku, ids []uint64) (int, error) {
	c := b.c()
	c.panggil["hapus"]++
	c.hapus = ids
	return len(ids), nil
}
func (b *bankHalamanPalsu) Impor(_ context.Context, _ auth.Pelaku, mapelID uint64, m []bank.MasukanButir, _ bank.FormatBerkas) (int, error) {
	c := b.c()
	c.panggil["impor"]++
	c.imporMapel, c.impor = mapelID, m
	return len(m), c.errImpor
}
func (b *bankHalamanPalsu) DaftarSemua(_ context.Context, _ auth.Pelaku, _ bank.SaringBank) ([]bank.ButirBank, error) {
	return b.butir, nil
}
func (b *bankHalamanPalsu) AmbilBanyak(_ context.Context, p auth.Pelaku, ids []uint64) ([]bank.ButirBank, error) {
	var out []bank.ButirBank
	for _, id := range ids {
		x, err := b.Ambil(context.Background(), p, id)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

func kirim(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBankMassalHalaman_Aksi(t *testing.T) {
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu()}}
	h := routerBank(t, bp)
	post := func(tok string, v url.Values) *httptest.ResponseRecorder {
		return kirim(h, reqToken(http.MethodPost, "/guru/bank-soal/massal", v.Encode(), tok))
	}

	if rec := post("", url.Values{"aksi": {"hapus"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("anonim = %d", rec.Code)
	}
	if rec := post("tok-siswa", url.Values{"aksi": {"hapus"}}); rec.Code != http.StatusForbidden {
		t.Fatalf("siswa = %d", rec.Code)
	}
	if rec := post("tok-guru", url.Values{"id": {"5"}}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pilih aksi") {
		t.Fatalf("tanpa aksi = %d", rec.Code)
	}
	if rec := post("tok-guru", url.Values{"aksi": {"level"}}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Centang minimal satu soal") {
		t.Fatalf("tanpa id = %d", rec.Code)
	}
	if rec := post("tok-guru", url.Values{"aksi": {"level"}, "id": {"abc"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("id rusak = %d", rec.Code)
	}

	rec := post("tok-guru", url.Values{"aksi": {"tingkat"}, "tingkat": {"8"}, "id": {"5", "5", "6"}, "kueri": {"tipe=pg"}})
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "pesan=massal-diubah") {
		t.Fatalf("ubah tingkat = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	c := bp.c()
	if len(c.ids) != 2 || c.ubah.Tingkat == nil || *c.ubah.Tingkat != 8 {
		t.Fatalf("masukan UbahMassal = %+v ids=%v (id duplikat harus dibuang)", c.ubah, c.ids)
	}
	if rec := post("tok-guru", url.Values{"aksi": {"tag-tambah"}, "tag": {"Bab 1, pecahan"}, "id": {"5"}}); rec.Code != http.StatusSeeOther || len(c.ubah.TambahTag) != 2 {
		t.Fatalf("tambah tag = %d %+v", rec.Code, c.ubah)
	}
	if rec := post("tok-guru", url.Values{"aksi": {"tag-hapus"}, "tag": {""}, "id": {"5"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("tag kosong = %d", rec.Code)
	}

	// Hapus massal butuh konfirmasi.
	rec = post("tok-guru", url.Values{"aksi": {"hapus"}, "id": {"5", "6"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Hapus 2 soal dari bank?") || c.panggil["hapus"] != 0 {
		t.Fatalf("konfirmasi hapus = %d hapus=%d", rec.Code, c.panggil["hapus"])
	}
	rec = post("tok-guru", url.Values{"aksi": {"hapus"}, "id": {"5", "6"}, "konfirmasi": {"1"}})
	if rec.Code != http.StatusSeeOther || c.panggil["hapus"] != 1 || len(c.hapus) != 2 {
		t.Fatalf("hapus = %d panggil=%d", rec.Code, c.panggil["hapus"])
	}

	// Ke ujian: sukses mengarah ke soal ujian; ujian berjalan -> 409 dengan pesan.
	rec = post("tok-guru", url.Values{"aksi": {"ke-ujian"}, "ujian_id": {"7"}, "id": {"5"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian/7/soal?pesan=dari-bank" {
		t.Fatalf("ke ujian = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	c.errUjian = bank.ErrSoalTerkunci
	if rec = post("tok-guru", url.Values{"aksi": {"ke-ujian"}, "ujian_id": {"7"}, "id": {"5"}}); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "soalnya terkunci") {
		t.Fatalf("ujian berjalan = %d", rec.Code)
	}
	c.errUjian = nil
	if rec = post("tok-guru", url.Values{"aksi": {"ke-ujian"}, "id": {"5"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("tanpa ujian = %d", rec.Code)
	}

	// Cetak: alihkan ke halaman cetak dengan id.
	rec = post("tok-guru", url.Values{"aksi": {"cetak-kunci"}, "id": {"5", "6"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/bank-soal/cetak?id=5&id=6&jenis=kunci" {
		t.Fatalf("cetak = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if rec = post("tok-guru", url.Values{"aksi": {"bocor"}, "id": {"5"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("aksi asing = %d", rec.Code)
	}
}

func TestBankMassalHalaman_DaftarMemuatBilahAksi(t *testing.T) {
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu()}}
	rec := kirim(routerBank(t, bp), reqToken(http.MethodGet, "/guru/bank-soal", "", "tok-guru"))
	b := rec.Body.String()
	for _, harap := range []string{`data-form-massal`, `name="id" value="5"`, `data-pilih-semua`, `/guru/bank-soal/impor`, `/guru/bank-soal/ekspor.pdf`, `/guru/bank-soal/ekspor.xlsx`, `value="cetak-kisi"`} {
		if !strings.Contains(b, harap) {
			t.Fatalf("halaman bank tidak memuat %q", harap)
		}
	}
}

func TestBankEksporHalaman(t *testing.T) {
	b := butirPGPalsu()
	b.Pertanyaan = "=HYPERLINK(\"x\")"
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{b}}
	h := routerBank(t, bp)
	rec := kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.csv?tipe=pg", "", "tok-guru"))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("ekspor csv = %d %v", rec.Code, rec.Header())
	}
	if !strings.Contains(rec.Body.String(), "'=HYPERLINK") {
		t.Fatalf("sel rumus tidak dilindungi: %q", rec.Body.String())
	}
	rec = kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.xlsx", "", "tok-guru"))
	if rec.Code != http.StatusOK || !bytes.HasPrefix(rec.Body.Bytes(), []byte("PK")) {
		t.Fatalf("ekspor xlsx = %d", rec.Code)
	}
	rec = kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.pdf", "", "tok-guru"))
	if rec.Code != http.StatusOK || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) || !strings.Contains(rec.Header().Get("Content-Type"), "application/pdf") {
		t.Fatalf("ekspor pdf = %d ct=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("0 0 595.28 841.89")) {
		t.Fatal("ekspor pdf bank soal harus A4 potret")
	}
	if rec = kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.pdf", "", "tok-siswa")); rec.Code != http.StatusForbidden {
		t.Fatalf("siswa pdf = %d", rec.Code)
	}
	if rec = kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.csv?tipe=aneh", "", "tok-guru")); rec.Code != http.StatusBadRequest {
		t.Fatalf("filter rusak = %d", rec.Code)
	}
	if rec = kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/ekspor.csv", "", "tok-siswa")); rec.Code != http.StatusForbidden {
		t.Fatalf("siswa = %d", rec.Code)
	}
}

func TestBankCetakHalaman(t *testing.T) {
	jodoh := bank.ButirBank{ID: 6, PemilikID: 8, NamaMapel: "Matematika", Tipe: bank.TipeMenjodohkan, Pertanyaan: "Pasangkan", ArahTeks: "ltr", BobotSeratus: 300}
	jodoh.Opsi = json.RawMessage(`{"kiri":[{"id":"k1","teks":"Satu"},{"id":"k2","teks":"Dua"}],"kanan":[{"id":"n1","teks":"Zebra"},{"id":"n2","teks":"Apel"},{"id":"n3","teks":"Pengecoh"}]}`)
	jodoh.Kunci = json.RawMessage(`{"k1":"n1","k2":"n2"}`)
	bp := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu(), jodoh}}
	h := routerBank(t, bp)
	get := func(path string) *httptest.ResponseRecorder {
		return kirim(h, reqToken(http.MethodGet, path, "", "tok-guru"))
	}

	naskah := get("/guru/bank-soal/cetak?jenis=naskah&id=5&id=6")
	if naskah.Code != http.StatusOK {
		t.Fatalf("naskah = %d", naskah.Code)
	}
	nb := naskah.Body.String()
	if strings.Contains(nb, "(kunci)") || strings.Contains(nb, "<script>alert") || !strings.Contains(nb, "&lt;script&gt;alert(1)") {
		t.Fatalf("naskah membocorkan kunci atau tidak meng-escape")
	}
	// Pilihan kanan menjodohkan diurut abjad, bukan urutan pasangan (Zebra pasangan pertama): Apel tampil lebih dulu.
	if i, j := strings.Index(nb, "Apel"), strings.Index(nb, "Zebra"); i < 0 || j < 0 || i > j {
		t.Fatalf("pilihan kanan harus berurut abjad (Apel=%d Zebra=%d)", i, j)
	}
	kunci := get("/guru/bank-soal/cetak?jenis=kunci&id=5&id=6")
	kb := kunci.Body.String()
	if kunci.Code != http.StatusOK || !strings.Contains(kb, "<strong>B.</strong> Dua") || !strings.Contains(kb, "Satu → Zebra") || !strings.Contains(kb, "Total bobot: 5") {
		t.Fatalf("kunci = %d, isi tidak sesuai: %q", kunci.Code, kb)
	}
	kisi := get("/guru/bank-soal/cetak?jenis=kisi&id=5")
	if kisi.Code != http.StatusOK || !strings.Contains(kisi.Body.String(), "Level kognitif") || !strings.Contains(kisi.Body.String(), "C2") {
		t.Fatalf("kisi = %d", kisi.Code)
	}
	for _, path := range []string{"/guru/bank-soal/cetak?jenis=bocor&id=5", "/guru/bank-soal/cetak?jenis=naskah", "/guru/bank-soal/cetak?jenis=naskah&id=x"} {
		if rec := get(path); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, harap 400", path, rec.Code)
		}
	}
	if rec := get("/guru/bank-soal/cetak?jenis=naskah&id=999"); rec.Code != http.StatusNotFound {
		t.Fatalf("butir tidak ada = %d, harap 404", rec.Code)
	}
}

func unggahBerkas(t *testing.T, path, tok, nama, isi, mapel string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("mapel_id", mapel)
	fw, err := mw.CreateFormFile("berkas", nama)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(isi))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
	return req
}

func tokenPratinjau(t *testing.T, body string) string {
	t.Helper()
	const pra = `name="token" value="`
	i := strings.Index(body, pra)
	if i < 0 {
		t.Fatalf("token pratinjau tidak ada di halaman")
	}
	rest := body[i+len(pra):]
	return rest[:strings.Index(rest, `"`)]
}

func TestBankImporHalaman_AlurPratinjauSimpan(t *testing.T) {
	bp := &bankHalamanPalsu{}
	h := routerBank(t, bp)
	sah := "tipe,pertanyaan,a,b,c,d,kunci\npg,Soal satu,1,2,3,4,A\npg,Soal dua,1,2,3,4,D\n"
	rusak := "tipe,pertanyaan,a,b,c,d,kunci\npg,Soal satu,1,2,3,4,A\npg,Kunci salah,1,2,3,4,Z\n"

	if rec := kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/impor", "", "tok-guru")); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Template Excel") {
		t.Fatalf("form impor = %d", rec.Code)
	}
	for _, f := range []string{"xlsx", "csv"} {
		rec := kirim(h, reqToken(http.MethodGet, "/guru/bank-soal/impor/template."+f, "", "tok-guru"))
		if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Fatalf("template %s = %d", f, rec.Code)
		}
	}

	// Baris bermasalah: 422, tidak ada token, tidak ada panggilan Impor.
	rec := kirim(h, unggahBerkas(t, "/guru/bank-soal/impor", "tok-guru", "soal.csv", rusak, "3"))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Tidak ada yang disimpan") || strings.Contains(rec.Body.String(), `name="token"`) {
		t.Fatalf("berkas rusak = %d", rec.Code)
	}
	for nama, tc := range map[string]struct{ file, isi, mapel string }{
		"ekstensi":     {"soal.txt", sah, "3"},
		"mapel asing":  {"soal.csv", sah, "99"},
		"header salah": {"soal.csv", "x,y\n1,2\n", "3"},
	} {
		if r := kirim(h, unggahBerkas(t, "/guru/bank-soal/impor", "tok-guru", tc.file, tc.isi, tc.mapel)); r.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, harap 400", nama, r.Code)
		}
	}

	rec = kirim(h, unggahBerkas(t, "/guru/bank-soal/impor", "tok-guru", "soal.csv", sah, "3"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Simpan 2 soal ke bank") {
		t.Fatalf("pratinjau = %d", rec.Code)
	}
	if bp.c().panggil["impor"] != 0 {
		t.Fatalf("pratinjau tidak boleh menyimpan")
	}
	token := tokenPratinjau(t, rec.Body.String())

	// Pelaku lain tidak bisa memakai token; token tidak terpakai oleh percobaan itu.
	if r := kirim(h, reqToken(http.MethodPost, "/admin/bank-soal/impor/simpan", url.Values{"token": {token}}.Encode(), "tok-admin")); r.Code != http.StatusGone {
		t.Fatalf("token pelaku lain = %d, harap 410", r.Code)
	}
	rec = kirim(h, reqToken(http.MethodPost, "/guru/bank-soal/impor/simpan", url.Values{"token": {token}}.Encode(), "tok-guru"))
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "pesan=impor-selesai") {
		t.Fatalf("simpan = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if c := bp.c(); c.panggil["impor"] != 1 || len(c.impor) != 2 || c.imporMapel != 3 {
		t.Fatalf("Impor dipanggil %d kali, %d soal, mapel %d", c.panggil["impor"], len(c.impor), c.imporMapel)
	}
	if r := kirim(h, reqToken(http.MethodPost, "/guru/bank-soal/impor/simpan", url.Values{"token": {token}}.Encode(), "tok-guru")); r.Code != http.StatusGone {
		t.Fatalf("token dipakai dua kali = %d, harap 410", r.Code)
	}
}

func routerSoalBank(t *testing.T, sp *soalHalamanPalsu, bp *bankHalamanPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{7: {ID: 7, Judul: "Ujian <b>", MapelID: 3, DurasiMenit: 90}}},
		Soal:        sp,
		BankSoal:    bp,
	})
}

func soalPG() bank.Soal {
	return bank.Soal{ID: 21, UjianID: 7, Urutan: 1, Tipe: bank.TipePG, Pertanyaan: "Soal rahasia?", ArahTeks: "ltr", BobotSeratus: 200,
		Opsi:  json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`),
		Kunci: json.RawMessage(`"B"`)}
}

func TestSoalKeBankHalaman(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{soalPG()}}
	bp := &bankHalamanPalsu{}
	h := routerSoalBank(t, sp, bp)

	page := kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/soal", "", "tok-guru")).Body.String()
	for _, harap := range []string{`/guru/bank-soal?untuk=7&amp;mapel=3`, `/guru/ujian/7/pratinjau`, `name="soal_id" value="21"`, `data-form-ke-bank`} {
		if !strings.Contains(page, harap) {
			t.Fatalf("halaman soal tidak memuat %q", harap)
		}
	}
	if rec := kirim(h, reqToken(http.MethodPost, "/guru/ujian/7/soal/ke-bank", "", "tok-guru")); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Centang minimal satu soal") {
		t.Fatalf("tanpa centang = %d", rec.Code)
	}
	// Mode "Ambil dari bank" (?untuk=7) menampilkan tombol langsung tanpa dropdown 9 aksi massal.
	bpAmbil := &bankHalamanPalsu{butir: []bank.ButirBank{butirPGPalsu()}}
	ambil := kirim(routerBank(t, bpAmbil), reqToken(http.MethodGet, "/guru/bank-soal?untuk=7&mapel=3", "", "tok-guru")).Body.String()
	for _, harap := range []string{`Ambil soal dari bank`, `name="aksi" value="ke-ujian"`, `name="ujian_id" value="7"`, `Masukkan ke ujian`} {
		if !strings.Contains(ambil, harap) {
			t.Fatalf("mode ambil dari bank kurang %q", harap)
		}
	}
	if strings.Contains(ambil, `data-aksi-massal`) || strings.Contains(ambil, `value="cetak-kisi"`) {
		t.Fatal("mode ambil dari bank tidak boleh menampilkan dropdown aksi massal")
	}
	rec := kirim(h, reqToken(http.MethodPost, "/guru/ujian/7/soal/ke-bank", "soal_id=21", "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian/7/soal?pesan=ke-bank" {
		t.Fatalf("ke bank = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if c := bp.c(); c.panggil["kebank"] != 1 || c.ujianID != 7 || len(c.keBank) != 1 || c.keBank[0] != 21 {
		t.Fatalf("SimpanDariUjian = %+v", c)
	}
	if rec = kirim(h, reqToken(http.MethodPost, "/guru/ujian/7/soal/ke-bank", "soal_id=21", "tok-siswa")); rec.Code != http.StatusForbidden {
		t.Fatalf("siswa = %d", rec.Code)
	}
}

func TestPratinjauUjianHalaman(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{soalPG()}}
	h := routerSoalBank(t, sp, &bankHalamanPalsu{})

	rec := kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/pratinjau", "", "tok-guru"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, `data-pratinjau="1"`) || !strings.Contains(b, `data-url-soal="/guru/ujian/7/pratinjau/soal"`) ||
		!strings.Contains(b, `data-mode-pratinjau="laptop"`) || !strings.Contains(b, `data-mode-pratinjau="hp"`) || !strings.Contains(b, "Kembali ke soal") ||
		!strings.Contains(b, "Keluar dari pratinjau") || !strings.Contains(b, "js/pratinjau.js") || strings.Contains(b, "js/pelanggaran.js") || strings.Contains(b, "js/antrean.js") {
		t.Fatalf("halaman pratinjau = %d, isi tidak sesuai", rec.Code)
	}
	hp := kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/pratinjau?mode=hp", "", "tok-guru"))
	if hp.Code != http.StatusOK || !strings.Contains(hp.Body.String(), `data-perangkat="hp"`) || !strings.Contains(hp.Body.String(), `data-mode-pratinjau="hp" aria-pressed="true"`) {
		t.Fatalf("pratinjau mode hp = %d, isi tidak sesuai", hp.Code)
	}
	menu := kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/pratinjau?dari=menu", "", "tok-guru"))
	if menu.Code != http.StatusOK || !strings.Contains(menu.Body.String(), `href="/guru/pratinjau-soal"`) {
		t.Fatalf("pratinjau dari menu harus kembali ke /guru/pratinjau-soal: %d", menu.Code)
	}
	pilih := kirim(siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-guru": {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		Ujian:  &ujianPalsu{daftar: []ujian.Ujian{{ID: 7, Judul: "UH 1", MapelID: 3}}},
		Mapel:  &mapelPalsu{daftar: []master.Mapel{{ID: 3, Nama: "IPA"}}},
		Dasbor: &dasborPalsu{status: map[uint64]laporan.StatusUjian{7: {JumlahSoal: 10}}},
	}), reqToken(http.MethodGet, "/guru/pratinjau-soal", "", "tok-guru"))
	if pilih.Code != http.StatusOK || !strings.Contains(pilih.Body.String(), `/guru/ujian/7/pratinjau?dari=menu`) || !strings.Contains(pilih.Body.String(), `/guru/ujian/7/pratinjau?mode=hp&amp;dari=menu`) {
		t.Fatalf("halaman pilih pratinjau = %d: %s", pilih.Code, pilih.Body.String())
	}
	if strings.Contains(b, "Ujian <b>") || !strings.Contains(b, "Ujian &lt;b&gt;") {
		t.Fatalf("judul ujian harus di-escape")
	}

	api := kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/pratinjau/soal", "", "tok-guru"))
	if api.Code != http.StatusOK || api.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("api pratinjau = %d", api.Code)
	}
	var muatan struct {
		Status    string `json:"status"`
		SisaDetik int64  `json:"sisa_detik"`
		Soal      []map[string]any
	}
	if err := json.Unmarshal(api.Body.Bytes(), &muatan); err != nil {
		t.Fatalf("json: %v", err)
	}
	if muatan.Status != "sedang_ujian" || muatan.SisaDetik != 5400 || len(muatan.Soal) != 1 {
		t.Fatalf("muatan = %+v", muatan)
	}
	for k := range muatan.Soal[0] {
		if k == "kunci" || k == "bobot" {
			t.Fatalf("muatan pratinjau memuat %q", k)
		}
	}
	if strings.Contains(strings.ToLower(api.Body.String()), "kunci") {
		t.Fatalf("muatan pratinjau membocorkan kunci: %s", api.Body.String())
	}

	for _, tc := range []struct {
		tok, path string
		code      int
	}{
		{"", "/guru/ujian/7/pratinjau", http.StatusSeeOther},
		{"tok-siswa", "/guru/ujian/7/pratinjau", http.StatusForbidden},
		{"tok-siswa", "/guru/ujian/7/pratinjau/soal", http.StatusForbidden},
		{"tok-admin", "/guru/ujian/7/pratinjau", http.StatusForbidden},
		{"tok-admin", "/admin/ujian/7/pratinjau", http.StatusOK},
		{"tok-guru", "/guru/ujian/99/pratinjau", http.StatusNotFound},
	} {
		if rec := kirim(h, reqToken(http.MethodGet, tc.path, "", tc.tok)); rec.Code != tc.code {
			t.Fatalf("%s %s = %d, harap %d", tc.tok, tc.path, rec.Code, tc.code)
		}
	}

	sp.daftar = nil
	rec = kirim(h, reqToken(http.MethodGet, "/guru/ujian/7/pratinjau", "", "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian/7/soal?pesan=pratinjau-kosong" {
		t.Fatalf("pratinjau tanpa soal = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
}
