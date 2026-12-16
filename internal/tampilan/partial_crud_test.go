package tampilan

import (
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFungsi_Dict(t *testing.T) {
	dict := buatFuncMap("v1")["dict"].(func(...any) (map[string]any, error))
	m, err := dict("a", 1, "b", "x")
	if err != nil || m["a"] != 1 || m["b"] != "x" {
		t.Fatalf("dict = %v, %v", m, err)
	}
	if _, err := dict("a"); err == nil {
		t.Fatal("jumlah argumen ganjil harus galat")
	}
	if _, err := dict(1, 2); err == nil {
		t.Fatal("kunci bukan string harus galat")
	}
}

func partialProduksi(t *testing.T) *template.Template {
	t.Helper()
	fsys := os.DirFS(filepath.Join("..", "..", "web", "templates"))
	if _, err := fs.Stat(fsys, "partial/crud.html"); err != nil {
		t.Fatalf("partial/crud.html tidak ditemukan: %v", err)
	}
	tpl, err := template.New("p").Funcs(buatFuncMap("v1")).ParseFS(fsys, "partial/crud.html")
	if err != nil {
		t.Fatalf("parse partial: %v", err)
	}
	return tpl
}

func TestPartial_DialogHapus(t *testing.T) {
	tpl := partialProduksi(t)
	var sb strings.Builder
	err := tpl.ExecuteTemplate(&sb, "dialog-hapus", map[string]any{
		"ID": "dlg-x-hapus", "Buka": true, "Judul": "Hapus kelas <b>VII</b>?",
		"Teks": "Kelas yang masih punya siswa tidak dapat dihapus.", "Galat": "Masih ada siswa.",
		"Aksi": "/admin/kelas/7/hapus", "Tombol": "Hapus kelas",
		"Tersembunyi": []map[string]any{{"Nama": "f_hal", "Nilai": "2"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	for _, mau := range []string{
		`id="dlg-x-hapus"`, ` open data-buka-otomatis`, `aria-labelledby="dlg-x-hapus-judul"`,
		`id="dlg-x-hapus-judul"`, `action="/admin/kelas/7/hapus"`, `Hapus kelas</button>`,
		`role="alert">Masih ada siswa.`, `name="f_hal" value="2"`, `data-tutup-dialog autofocus`,
		`Hapus kelas &lt;b&gt;VII&lt;/b&gt;?`,
	} {
		if !strings.Contains(h, mau) {
			t.Errorf("dialog-hapus tidak memuat %q\n%s", mau, h)
		}
	}
	sb.Reset()
	_ = tpl.ExecuteTemplate(&sb, "dialog-hapus", map[string]any{"ID": "d", "Judul": "J", "Aksi": "/a", "Tombol": "Hapus"})
	if strings.Contains(sb.String(), " open") || strings.Contains(sb.String(), "peringatan-galat") {
		t.Errorf("tanpa Buka/Galat dialog tidak boleh terbuka atau memuat galat:\n%s", sb.String())
	}
}

func TestPartial_ToastSukses(t *testing.T) {
	tpl := partialProduksi(t)
	var sb strings.Builder
	if err := tpl.ExecuteTemplate(&sb, "toast-sukses", "Kelas <i>VII</i> disimpan."); err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	for _, mau := range []string{`role="status"`, `Kelas &lt;i&gt;VII&lt;/i&gt; disimpan.`, `data-tutup-toast`, `aria-label="Tutup notifikasi"`} {
		if !strings.Contains(h, mau) {
			t.Errorf("toast-sukses tidak memuat %q\n%s", mau, h)
		}
	}
}

// Salinan markup toast dan dialog hapus per halaman dilarang (UI-10a): pakai partial bersama.
func TestHalamanCRUD_TanpaSalinanMarkup(t *testing.T) {
	dir := filepath.Join("..", "..", "web", "templates", "halaman")
	for _, nama := range []string{"kelas", "siswa", "guru", "mapel", "ujian"} {
		b, err := os.ReadFile(filepath.Join(dir, nama+".html"))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if strings.Contains(s, `class="wilayah-toast"`) {
			t.Errorf("%s.html masih menyalin markup toast; pakai {{template \"toast-sukses\"}}", nama)
		}
		if strings.Contains(s, `id="dlg-`+nama+`-hapus"`) {
			t.Errorf("%s.html masih menyalin dialog hapus; pakai {{template \"dialog-hapus\"}}", nama)
		}
		if !strings.Contains(s, `template "dialog-hapus"`) || !strings.Contains(s, `template "toast-sukses"`) {
			t.Errorf("%s.html harus memakai partial toast-sukses dan dialog-hapus", nama)
		}
	}
}

// Header sticky hanya untuk thead: th di tbody (judul baris, mis. log aktivitas) tidak boleh ikut menempel.
func TestCSS_StickyHanyaThead(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "static", "css", "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	css := string(b)
	if !strings.Contains(css, ".tabel thead th { position: sticky;") {
		t.Error("header tabel harus sticky lewat selector .tabel thead th")
	}
	for _, baris := range strings.Split(css, "\n") {
		if strings.HasPrefix(baris, ".tabel th {") && strings.Contains(baris, "position: sticky") {
			t.Errorf("sticky tidak boleh di .tabel th (kena th baris): %s", baris)
		}
	}
}

// Label "Keluar" disembunyikan hanya di ponsel (<= 600px), bukan di tablet.
func TestCSS_KeluarIkonHanyaDiPonsel(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "static", "css", "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	css := string(b)
	i := strings.Index(css, ".topbar .teks-keluar { display: none; }")
	if i < 0 {
		t.Fatal("aturan .teks-keluar tidak ada")
	}
	if !strings.Contains(css[strings.LastIndex(css[:i], "@media"):i], "max-width: 600px") {
		t.Error(".teks-keluar harus berada di media query max-width: 600px")
	}
}

func TestPartial_KepalaUrut(t *testing.T) {
	tpl := partialProduksi(t)
	var sb strings.Builder
	err := tpl.ExecuteTemplate(&sb, "kepala-urut", map[string]any{
		"K": map[string]any{"Label": "Nama", "Href": "/admin/guru?arah=turun", "Arah": "ascending"}, "Kelas": "kiri",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	for _, mau := range []string{`<th scope="col" class="kiri" aria-sort="ascending">`, `href="/admin/guru?arah=turun"`, `Nama`, `urut-ikon`} {
		if !strings.Contains(h, mau) {
			t.Errorf("kepala-urut tidak memuat %q\n%s", mau, h)
		}
	}
}

func TestPartial_Paginasi(t *testing.T) {
	tpl := partialProduksi(t)
	info := map[string]any{"Jumlah": 3, "Mulai": 51, "Akhir": 100, "Total": 120, "Sebelumnya": "/x", "Berikutnya": "/x?hal=3",
		"Nomor": []map[string]any{{"Nomor": 1, "Href": "/x", "Aktif": false}, {"Nomor": 2, "Href": "/x?hal=2", "Aktif": true}}}
	var sb strings.Builder
	if err := tpl.ExecuteTemplate(&sb, "paginasi", map[string]any{"Info": info, "Satuan": "guru"}); err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	for _, mau := range []string{`Menampilkan 51-100 dari 120 guru`, `aria-label="Halaman berikutnya"`, `href="/x?hal=3"`, `aria-current="page">2</a>`} {
		if !strings.Contains(h, mau) {
			t.Errorf("paginasi tidak memuat %q\n%s", mau, h)
		}
	}
	sb.Reset()
	_ = tpl.ExecuteTemplate(&sb, "paginasi", map[string]any{"Info": map[string]any{"Jumlah": 1, "Total": 3}, "Satuan": "guru"})
	if strings.TrimSpace(sb.String()) != "" {
		t.Errorf("satu halaman tidak boleh menampilkan paginasi:\n%s", sb.String())
	}
}

func TestPartial_BilahCari(t *testing.T) {
	tpl := partialProduksi(t)
	var sb strings.Builder
	err := tpl.ExecuteTemplate(&sb, "bilah-cari", map[string]any{
		"Aksi": "/admin/guru", "Id": "f-cari-guru", "Placeholder": "Cari nama atau username", "Cari": `a"b`,
		"PilihNama": "status", "PilihLabel": "Saring status", "PilihTerpilih": "aktif", "PilihSemua": "Semua status",
		"Opsi":        []map[string]any{{"Nilai": "aktif", "Label": "Aktif"}, {"Nilai": "nonaktif", "Label": "Nonaktif"}},
		"Tersembunyi": []map[string]any{{"Nama": "urut", "Nilai": "username"}},
		"AdaFilter":   true, "URLHapus": "/admin/guru", "Galat": "Pencarian terlalu panjang.",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	for _, mau := range []string{
		`action="/admin/guru"`, `name="cari"`, `value="a&#34;b"`, `<option value="aktif" selected>Aktif</option>`,
		`<option value="">Semua status</option>`, `name="urut" value="username"`, `Hapus filter`, `href="/admin/guru"`,
		`role="alert"`, `aria-invalid="true"`, `<label class="sr-only" for="f-cari-guru">`,
	} {
		if !strings.Contains(h, mau) {
			t.Errorf("bilah-cari tidak memuat %q\n%s", mau, h)
		}
	}
	sb.Reset()
	_ = tpl.ExecuteTemplate(&sb, "bilah-cari", map[string]any{"Aksi": "/a", "Id": "x", "Placeholder": "p"})
	if strings.Contains(sb.String(), "<select") || strings.Contains(sb.String(), "Hapus filter") {
		t.Errorf("tanpa pilihan/filter tidak boleh ada select atau Hapus filter:\n%s", sb.String())
	}
}

// UI-10c menyisakan tiga aksi per baris Ujian; aturan grid sementara harus hilang.
func TestCSS_AksiUjianGridDihapus(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "static", "css", "app.css"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), ".tabel-ujian") {
		t.Error("aturan sementara .tabel-ujian harus dihapus")
	}
}
