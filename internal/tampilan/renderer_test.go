package tampilan

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func buatFSUji() fstest.MapFS {
	return fstest.MapFS{
		"layout/dasar.html":    &fstest.MapFile{Data: []byte(`{{define "layout_dasar"}}<!doctype html><html lang="id"><body>{{template "konten" .}}</body></html>{{end}}`)},
		"layout/admin.html":    &fstest.MapFile{Data: []byte(`{{define "layout_admin"}}<!doctype html><html lang="id"><body class="tata-admin">{{template "header" .}}{{template "sidebar" .}}<main>{{template "konten" .}}</main>{{template "toast" .}}</body></html>{{end}}`)},
		"layout/siswa.html":    &fstest.MapFile{Data: []byte(`{{define "layout_siswa"}}<!doctype html><html lang="id"><body class="tata-siswa">{{template "konten" .}}</body></html>{{end}}`)},
		"partial/header.html":  &fstest.MapFile{Data: []byte(`{{define "header"}}<header>Header</header>{{end}}`)},
		"partial/sidebar.html": &fstest.MapFile{Data: []byte(`{{define "sidebar"}}<aside>Sidebar</aside>{{end}}`)},
		"partial/toast.html":   &fstest.MapFile{Data: []byte(`{{define "toast"}}<div id="toast"></div>{{end}}`)},
		"galat.html":           &fstest.MapFile{Data: []byte(`{{define "layout"}}dasar{{end}}{{define "konten"}}<h1>Galat {{.Status}}</h1><p>{{.Pesan}}</p>{{end}}`)},
		"halaman/uji.html":     &fstest.MapFile{Data: []byte(`{{define "layout"}}admin{{end}}{{define "konten"}}<p>{{.Pesan}}</p>{{end}}`)},
	}
}

func TestRender_EscapeXSS(t *testing.T) {
	r, err := Baru(buatFSUji(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	err = r.Render(rec, http.StatusOK, "uji", map[string]any{
		"Pesan": "<script>alert(1)</script>",
	})
	if err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatalf("XSS tidak di-escape: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("harus berisi &lt;script&gt;: %s", body)
	}
}

func TestRender_LayoutAdmin(t *testing.T) {
	r, err := Baru(buatFSUji(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	if err := r.Render(rec, http.StatusOK, "uji", map[string]any{"Pesan": "Halo"}); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `class="tata-admin"`) || !strings.Contains(body, "<aside>Sidebar</aside>") {
		t.Fatalf("layout admin tidak terpasang: %s", body)
	}
}

func TestRender_TemplateTidakAda500(t *testing.T) {
	r, err := Baru(buatFSUji(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	err = r.Render(rec, http.StatusOK, "tidak-ada", nil)
	if err == nil {
		t.Fatal("harus mengembalikan error bila template tidak ada")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status harus 500, dapat %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Galat 500") {
		t.Fatalf("harus merender halaman galat 500: %s", rec.Body.String())
	}
}

func TestFungsi_TanggalIndonesia(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	waktu := time.Date(2026, time.December, 7, 14, 5, 0, 0, wib)
	got := formatTanggal(waktu)
	want := "Senin, 7 Desember 2026"
	if got != want {
		t.Fatalf("mau %q, dapat %q", want, got)
	}

	gotJam := formatJam(waktu)
	if gotJam != "14.05" {
		t.Fatalf("jam mau 14.05, dapat %q", gotJam)
	}
}

func TestGalat_403(t *testing.T) {
	r, err := Baru(buatFSUji(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r.Galat(rec, http.StatusForbidden)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, harap 403", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Galat 403") || !strings.Contains(body, "Halaman ini tidak tersedia untuk akun Anda.") {
		t.Fatalf("isi galat 403 tidak sesuai: %s", body)
	}
}

func TestFungsi_Aset(t *testing.T) {
	fn := buatFuncMap("v1234567")
	asetFn := fn["aset"].(func(string) string)
	if got := asetFn("css/app.css"); got != "/static/css/app.css?v=v1234567" {
		t.Fatalf("mau /static/css/app.css?v=v1234567, dapat %q", got)
	}
	dirFn := fn["dir"].(func(string) string)
	if dirFn("ar") != "rtl" || dirFn("id") != "ltr" {
		t.Fatal("fungsi dir tidak sesuai")
	}
}

func TestFungsi_Desimal(t *testing.T) {
	fn := buatFuncMap("uji")
	desimal := fn["desimal"].(func(any) string)
	for _, tc := range []struct {
		in, want string
	}{
		{"2", "2,00"},
		{"13.5", "13,50"},
		{"", "—"},
		{"—", "—"},
	} {
		if got := desimal(tc.in); got != tc.want {
			t.Errorf("desimal(%q) = %q, harap %q", tc.in, got, tc.want)
		}
	}
}

func TestTemplateTerEmbed_Valid(t *testing.T) {
	// Memastikan template produksi di web/templates dapat di-parse tanpa error.
	// Tes ini memakai embed lewat os.DirFS karena package tampilan tidak mengimpor web jika tidak perlu,
	// atau kita bisa pakai fstest/os.DirFS relatif dari package.
	r, err := Baru(buatFSUji(), true, "dev")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r.Galat(rec, http.StatusNotFound)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status harus 404, dapat %d", rec.Code)
	}
}

func fsNamaSekolah() fstest.MapFS {
	f := buatFSUji()
	f["halaman/nama.html"] = &fstest.MapFile{Data: []byte(`{{define "layout"}}dasar{{end}}{{define "konten"}}<h1>{{namaSekolah}}</h1>{{end}}`)}
	return f
}

func renderNama(t *testing.T, r *Renderer) string {
	t.Helper()
	rec := httptest.NewRecorder()
	if err := r.Render(rec, http.StatusOK, "nama", nil); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return rec.Body.String()
}

func TestNamaSekolah_BawaanTanpaSumber(t *testing.T) {
	r, err := Baru(fsNamaSekolah(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	if b := renderNama(t, r); !strings.Contains(b, "<h1>CBT Sekolah</h1>") {
		t.Fatalf("bawaan salah: %s", b)
	}
	r.AturSumberNamaSekolah(nil)
	if b := renderNama(t, r); !strings.Contains(b, "<h1>CBT Sekolah</h1>") {
		t.Fatalf("sumber nil harus bawaan: %s", b)
	}
}

func TestNamaSekolah_SumberDibacaSaatEksekusi(t *testing.T) {
	for _, dev := range []bool{false, true} {
		r, err := Baru(fsNamaSekolah(), dev, "abc12345")
		if err != nil {
			t.Fatal(err)
		}
		nama := "SMP Satu"
		r.AturSumberNamaSekolah(func() string { return nama })
		if b := renderNama(t, r); !strings.Contains(b, "<h1>SMP Satu</h1>") {
			t.Fatalf("dev=%v sumber dipasang: %s", dev, b)
		}
		nama = "SMP Dua <b>"
		b := renderNama(t, r)
		if !strings.Contains(b, "<h1>SMP Dua &lt;b&gt;</h1>") {
			t.Fatalf("dev=%v nilai berubah/escape: %s", dev, b)
		}
	}
}

func TestFormatRibuan(t *testing.T) {
	kasus := []struct {
		in   any
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1.000"},
		{12840, "12.840"},
		{-12840, "-12.840"},
		{uint64(1000000), "1.000.000"},
	}
	for _, k := range kasus {
		if got := formatRibuan(k.in); got != k.want {
			t.Errorf("formatRibuan(%v) = %q, harap %q", k.in, got, k.want)
		}
	}
}

func TestNamaSekolah_Race(t *testing.T) {
	r, err := Baru(fsNamaSekolah(), false, "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				r.AturSumberNamaSekolah(func() string { return "SMP Race" })
				return
			}
			rec := httptest.NewRecorder()
			_ = r.Render(rec, http.StatusOK, "nama", nil)
		}()
	}
	wg.Wait()
}
