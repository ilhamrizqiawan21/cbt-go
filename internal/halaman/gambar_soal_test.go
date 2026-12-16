package halaman_test

import (
	"bytes"
	"database/sql"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/gambar"
	"cbt-go/internal/halaman"
	"cbt-go/internal/testdb"
)

func sisipGambar(t *testing.T, c *sql.DB, q string, args ...any) uint64 {
	t.Helper()
	r, err := c.Exec(q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return uint64(id)
}

// Siswa hanya boleh membuka gambar soal dari ujian yang sesinya sudah dimulai.
func TestGambarSoal_HakSiswa(t *testing.T) {
	c := testdb.Baru(t)
	dir := t.TempDir()
	store := gambar.Baru(dir)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	namaSoal, err := store.Simpan(t.Context(), bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	namaOpsi, err := store.Simpan(t.Context(), bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	kelas := sisipGambar(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('X-A',10)")
	milik := sisipGambar(t, c, "INSERT INTO siswa(nis,nama,kelas_id) VALUES ('1001','Pemilik',?)", kelas)
	lain := sisipGambar(t, c, "INSERT INTO siswa(nis,nama,kelas_id) VALUES ('1002','Lain',?)", kelas)
	belum := sisipGambar(t, c, "INSERT INTO siswa(nis,nama,kelas_id) VALUES ('1003','Belum',?)", kelas)
	guru := sisipGambar(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('g','x','Guru','guru')")
	mapel := sisipGambar(t, c, "INSERT INTO mapel(kode,nama) VALUES ('MTK','Matematika')")
	uj := sisipGambar(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('PH',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", mapel, guru)
	sisipGambar(t, c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,gambar) VALUES (?,1,'essay_kertas','S1',?)", uj, namaSoal)
	opsi := `[{"id":"A","teks":"a","gambar":"` + namaOpsi + `"},{"id":"B","teks":"b"}]`
	sisipGambar(t, c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,opsi,kunci) VALUES (?,2,'pg','S2',?,'\"A\"')", uj, opsi)
	sisipGambar(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,'selesai',1)", uj, milik)
	sisipGambar(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,'belum_mulai',1)", uj, belum)

	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-milik": {ID: milik, Nama: "Pemilik", Peran: auth.PeranSiswa},
			"tok-lain":  {ID: lain, Nama: "Lain", Peran: auth.PeranSiswa},
			"tok-belum": {ID: belum, Nama: "Belum", Peran: auth.PeranSiswa},
			"tok-guru":  {ID: guru, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		GambarSoal: store,
		Aktivitas:  c,
	})
	get := func(nama, tok string) int {
		t.Helper()
		var r *http.Request
		if tok == "" {
			r = httptest.NewRequest(http.MethodGet, "/media/soal/"+url.PathEscape(nama), nil)
		} else {
			r = reqToken(http.MethodGet, "/media/soal/"+url.PathEscape(nama), "", tok)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	cases := []struct {
		ket, nama, tok string
		want           int
	}{
		{"pemilik, gambar soal", namaSoal, "tok-milik", http.StatusOK},
		{"pemilik, gambar opsi", namaOpsi, "tok-milik", http.StatusOK},
		{"siswa tanpa sesi", namaSoal, "tok-lain", http.StatusNotFound},
		{"siswa tanpa sesi, opsi", namaOpsi, "tok-lain", http.StatusNotFound},
		{"siswa sesi belum_mulai", namaSoal, "tok-belum", http.StatusNotFound},
		{"guru", namaSoal, "tok-guru", http.StatusOK},
		{"guru, opsi", namaOpsi, "tok-guru", http.StatusOK},
		{"tanpa login", namaSoal, "", http.StatusUnauthorized},
		{"wildcard %", "%", "tok-lain", http.StatusNotFound},
		{"wildcard % di nama sah-semu", strings.Repeat("%", 32) + ".png", "tok-lain", http.StatusNotFound},
		{"wildcard _ pemilik", strings.Repeat("_", 32) + ".png", "tok-milik", http.StatusNotFound},
		{"kutip", `a"b.png`, "tok-milik", http.StatusNotFound},
		{"traversal", "../../etc/passwd", "tok-milik", http.StatusNotFound},
		{"berkas tak ada, sah", strings.Repeat("0", 32) + ".png", "tok-milik", http.StatusNotFound},
	}
	for _, tc := range cases {
		if got := get(tc.nama, tc.tok); got != tc.want {
			t.Errorf("%s: status %d, harapan %d", tc.ket, got, tc.want)
		}
	}
}
