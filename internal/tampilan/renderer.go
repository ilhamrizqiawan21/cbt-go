// Package tampilan merender template HTML server-side secara aman.
package tampilan

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var (
	zonaWIB  = muatZonaWIB()
	namaHari = [...]string{
		"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu",
	}
	namaBulan = [...]string{
		"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}
)

func muatZonaWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// VersiAset mengembalikan hash revisi git 8 karakter atau timestamp start sebagai fallback.
// Build dari working tree yang belum di-commit (vcs.modified=true) menambahkan timestamp start
// agar aset yang berubah tidak tertahan cache immutable milik revisi yang sama.
func VersiAset() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		rev, kotor := "", false
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				if len(s.Value) >= 8 {
					rev = s.Value[:8]
				}
			case "vcs.modified":
				kotor = s.Value == "true"
			}
		}
		if rev != "" {
			if kotor {
				return rev + "-" + strconv.FormatInt(time.Now().Unix(), 36)
			}
			return rev
		}
	}
	return strconv.FormatInt(time.Now().Unix(), 10)
}

// Renderer mengelola parsing dan eksekusi template html/template.
type Renderer struct {
	fsys        fs.FS
	dev         bool
	versiAset   string
	funcMap     template.FuncMap
	halaman     map[string]*template.Template
	galat       *template.Template
	sumberNama  atomic.Pointer[func() string]
	sumberWarna atomic.Pointer[func() string]
	logoAda     atomic.Bool
	latarURL    atomic.Pointer[string]
}

// VersiAset mengembalikan versi yang dipakai template saat membentuk URL aset.
// Handler aset statis memakai nilai yang sama agar cache immutable konsisten.
func (r *Renderer) VersiAset() string {
	if r == nil {
		return ""
	}
	return r.versiAset
}

// namaSekolahBawaan sama dengan master.NamaSekolahBawaan; ditulis ulang agar tampilan tidak
// bergantung pada master.
const namaSekolahBawaan = "CBT Sekolah"

// AturSumberNamaSekolah memasang sumber nama sekolah untuk fungsi template namaSekolah.
// Sumber dibaca saat template dieksekusi, jadi perubahan langsung tampil tanpa restart.
func (r *Renderer) AturSumberNamaSekolah(f func() string) {
	if f == nil {
		r.sumberNama.Store(nil)
		return
	}
	r.sumberNama.Store(&f)
}

func (r *Renderer) AturSumberWarnaDasar(f func() string) {
	if f == nil {
		r.sumberWarna.Store(nil)
		return
	}
	r.sumberWarna.Store(&f)
}

func (r *Renderer) warnaDasar() string {
	if f := r.sumberWarna.Load(); f != nil {
		return (*f)()
	}
	return ""
}

func (r *Renderer) AturLogoAda(ada bool) { r.logoAda.Store(ada) }

// AturLatar memasang URL foto latar halaman depan; "" berarti tanpa foto.
func (r *Renderer) AturLatar(url string) { r.latarURL.Store(&url) }

func (r *Renderer) latar() string {
	if p := r.latarURL.Load(); p != nil {
		return *p
	}
	return ""
}

func (r *Renderer) namaSekolah() string {
	if f := r.sumberNama.Load(); f != nil {
		return (*f)()
	}
	return namaSekolahBawaan
}

// Baru mem-parsing seluruh layout, partial, galat, dan halaman saat startup.
func Baru(fsys fs.FS, dev bool, versiAset string) (*Renderer, error) {
	if versiAset == "" {
		versiAset = VersiAset()
	}
	r := &Renderer{
		fsys:      fsys,
		dev:       dev,
		versiAset: versiAset,
	}
	r.funcMap = buatFuncMap(versiAset)
	r.funcMap["namaSekolah"] = r.namaSekolah
	r.funcMap["warnaDasar"] = r.warnaDasar
	r.funcMap["logoSekolahAda"] = r.logoAda.Load
	r.funcMap["latarSekolah"] = r.latar
	halaman, galat, err := r.parseSemua()
	if err != nil {
		return nil, err
	}
	r.halaman = halaman
	r.galat = galat
	return r, nil
}

func (r *Renderer) parseSemua() (map[string]*template.Template, *template.Template, error) {
	dasar := template.New("dasar").Funcs(r.funcMap)

	for _, pola := range []string{"layout/*.html", "partial/*.html"} {
		berkas, err := fs.Glob(r.fsys, pola)
		if err != nil {
			return nil, nil, fmt.Errorf("cari template %s: %w", pola, err)
		}
		if len(berkas) > 0 {
			if _, err := dasar.ParseFS(r.fsys, berkas...); err != nil {
				return nil, nil, fmt.Errorf("parse %s: %w", pola, err)
			}
		}
	}

	galatKlona, err := dasar.Clone()
	if err != nil {
		return nil, nil, fmt.Errorf("klona dasar untuk galat: %w", err)
	}
	if _, err := galatKlona.ParseFS(r.fsys, "galat.html"); err != nil {
		return nil, nil, fmt.Errorf("parse galat.html: %w", err)
	}

	daftarHalaman, err := fs.Glob(r.fsys, "halaman/*.html")
	if err != nil {
		return nil, nil, fmt.Errorf("cari halaman: %w", err)
	}
	hasil := make(map[string]*template.Template, len(daftarHalaman))
	for _, berkas := range daftarHalaman {
		klona, err := dasar.Clone()
		if err != nil {
			return nil, nil, fmt.Errorf("klona dasar untuk %s: %w", berkas, err)
		}
		if _, err := klona.ParseFS(r.fsys, berkas); err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", berkas, err)
		}
		nama := strings.TrimSuffix(path.Base(berkas), ".html")
		hasil[nama] = klona
	}

	return hasil, galatKlona, nil
}

// Render merender halaman ke buffer terlebih dahulu, lalu menulis respons HTML.
func (r *Renderer) Render(w http.ResponseWriter, status int, halaman string, data any) error {
	setHalaman := r.halaman
	if r.dev {
		var err error
		setHalaman, _, err = r.parseSemua()
		if err != nil {
			r.Galat(w, http.StatusInternalServerError)
			return err
		}
	}

	tmpl, ok := setHalaman[halaman]
	if !ok {
		r.Galat(w, http.StatusInternalServerError)
		return fmt.Errorf("template halaman %q tidak ditemukan", halaman)
	}

	var buf bytes.Buffer
	if err := eksekusiDenganLayout(tmpl, &buf, data); err != nil {
		r.Galat(w, http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
	return nil
}

// Galat merender halaman galat 404, 403, atau 500 memakai layout dasar.
func (r *Renderer) Galat(w http.ResponseWriter, status int) {
	tmpl := r.galat
	if r.dev {
		if _, g, err := r.parseSemua(); err == nil {
			tmpl = g
		}
	}

	pesan := "Muat ulang halaman. Jika masalah berlanjut, hubungi pengelola aplikasi."
	judul := "Terjadi kesalahan"
	switch status {
	case http.StatusNotFound:
		judul = "Halaman tidak ditemukan"
		pesan = "Periksa alamat halaman atau kembali ke beranda untuk melanjutkan."
	case http.StatusForbidden:
		judul = "Akses ditolak"
		pesan = "Halaman ini tidak tersedia untuk akun Anda."
	case http.StatusBadRequest:
		judul = "Isian tidak sah"
		pesan = "Kembali ke halaman sebelumnya, periksa isian, lalu coba lagi."
	case http.StatusConflict:
		judul = "Perubahan tidak bisa disimpan"
		pesan = "Data masih dipakai atau sudah berubah. Kembali ke halaman sebelumnya, muat ulang, lalu coba lagi."
	}

	data := map[string]any{
		"Status": status,
		"Judul":  judul,
		"Pesan":  pesan,
	}

	var buf bytes.Buffer
	if tmpl == nil || eksekusiDenganLayout(tmpl, &buf, data) != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(pesan))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func eksekusiDenganLayout(tmpl *template.Template, buf *bytes.Buffer, data any) error {
	namaLayout := "dasar"
	if t := tmpl.Lookup("layout"); t != nil {
		var lb bytes.Buffer
		if err := t.Execute(&lb, data); err != nil {
			return fmt.Errorf("eksekusi nama layout: %w", err)
		}
		if s := strings.TrimSpace(lb.String()); s != "" {
			namaLayout = s
		}
	}
	target := "layout_" + namaLayout
	if err := tmpl.ExecuteTemplate(buf, target, data); err != nil {
		return fmt.Errorf("eksekusi template %s: %w", target, err)
	}
	return nil
}

func buatFuncMap(versiAset string) template.FuncMap {
	return template.FuncMap{
		"tanggal":        formatTanggal,
		"tanggalRingkas": formatTanggalRingkas,
		"hari":           func(t time.Time) string { return namaHari[t.In(zonaWIB).Weekday()] },
		"jam":            formatJam,
		"desimal":        formatDesimal,
		"ribuan":         formatRibuan,
		"aset": func(p string) string {
			bersih := strings.TrimPrefix(p, "/")
			return "/static/" + bersih + "?v=" + versiAset
		},
		"dict": dict,
		"dir": func(kode string) string {
			if strings.EqualFold(kode, "ar") {
				return "rtl"
			}
			return "ltr"
		},
	}
}

// formatRibuan memformat bilangan bulat dengan pemisah ribuan titik khas Indonesia (12.840).
func formatRibuan(v any) string {
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int64:
		n = x
	case int32:
		n = int64(x)
	case uint:
		n = int64(x)
	case uint64:
		n = int64(x)
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		parsed, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return s
		}
		n = parsed
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	awal := len(s) % 3
	if awal > 0 {
		b.WriteString(s[:awal])
	}
	for i := awal; i < len(s); i += 3 {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// formatDesimal menampilkan angka dengan dua tempat desimal dan koma Indonesia.
// String kosong/nilai yang tidak tersedia memakai tanda pisah agar tabel konsisten.
func formatDesimal(v any) string {
	switch p := v.(type) {
	case *int:
		if p == nil {
			return "—"
		}
		return formatDesimal(*p)
	case *string:
		if p == nil {
			return "—"
		}
		return formatDesimal(*p)
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "" || s == "<nil>" || s == "–" || s == "—" || s == "-" {
		return "—"
	}
	s = strings.ReplaceAll(s, ",", ".")
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Sprint(v)
	}
	return strings.ReplaceAll(strconv.FormatFloat(n, 'f', 2, 64), ".", ",")
}

// dict merangkai pasangan kunci-nilai menjadi map agar partial bisa menerima beberapa parameter.
func dict(pasangan ...any) (map[string]any, error) {
	if len(pasangan)%2 != 0 {
		return nil, fmt.Errorf("dict: jumlah argumen harus genap, dapat %d", len(pasangan))
	}
	m := make(map[string]any, len(pasangan)/2)
	for i := 0; i < len(pasangan); i += 2 {
		k, ok := pasangan[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict: kunci ke-%d bukan string", i/2)
		}
		m[k] = pasangan[i+1]
	}
	return m, nil
}

func formatTanggal(t time.Time) string {
	wib := t.In(zonaWIB)
	return fmt.Sprintf("%s, %d %s %d",
		namaHari[wib.Weekday()],
		wib.Day(),
		namaBulan[wib.Month()],
		wib.Year(),
	)
}

func formatTanggalRingkas(t time.Time) string {
	wib := t.In(zonaWIB)
	return fmt.Sprintf("%d %.3s %d", wib.Day(), namaBulan[wib.Month()], wib.Year())
}

func formatJam(t time.Time) string {
	wib := t.In(zonaWIB)
	return fmt.Sprintf("%02d.%02d", wib.Hour(), wib.Minute())
}
