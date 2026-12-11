package halaman

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"cbt-go/internal/auth"
)

var namaArsipBackup = regexp.MustCompile("^[A-Za-z0-9_]+-[0-9]{8}-[0-9]{6}\\.sql\\.gz$")

type dataBackup struct {
	Layout
	Daftar   []arsipBackup
	BisaBuat bool
	Diminta  bool
}

type arsipBackup struct {
	Nama   string
	Ukuran int64
	Waktu  string
}

func tanganiBackup(d Deps, dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if dir == "" {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				d.Renderer.Galat(w, http.StatusNotFound)
			} else {
				jawabGalatEssay(w, d, err, "buka direktori backup")
			}
			return
		}
		defer root.Close()
		w.Header().Set("Cache-Control", "no-store")
		if nama := r.PathValue("nama"); nama != "" {
			unduhBackup(w, r, d, root, nama)
			return
		}
		isi, err := fs.ReadDir(root.FS(), ".")
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar arsip backup")
			return
		}
		p, _ := auth.PelakuDari(r.Context())
		data := dataBackup{BisaBuat: d.PermintaanBackup != "", Diminta: d.PermintaanBackup != "" && r.URL.Query().Get("pesan") == "diminta", Layout: Layout{Judul: "Unduh backup", Pelaku: p,
			Menu: MenuUntuk(p.Peran, "/admin/pengaturan"), Remah: remahStaf("/admin", Remah{Label: "Unduh backup"})}}
		for _, f := range isi {
			if !namaArsipBackup.MatchString(f.Name()) || !f.Type().IsRegular() {
				continue
			}
			info, err := f.Info()
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				jawabGalatEssay(w, d, err, "baca arsip backup")
				return
			}
			data.Daftar = append(data.Daftar, arsipBackup{Nama: f.Name(), Ukuran: info.Size(), Waktu: waktuLog(info.ModTime())})
		}
		slices.SortFunc(data.Daftar, func(a, b arsipBackup) int { return strings.Compare(b.Nama, a.Nama) })
		if err := d.Renderer.Render(w, http.StatusOK, "backup", data); err != nil && d.Log != nil {
			d.Log.Error("render backup", "err", err)
		}
	}
}

func unduhBackup(w http.ResponseWriter, r *http.Request, d Deps, root *os.Root, nama string) {
	if !namaArsipBackup.MatchString(nama) {
		d.Renderer.Galat(w, http.StatusNotFound)
		return
	}
	info, err := root.Lstat(nama)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		d.Renderer.Galat(w, http.StatusNotFound)
		return
	}
	if err != nil {
		jawabGalatEssay(w, d, err, "periksa arsip backup")
		return
	}
	f, err := root.Open(nama)
	if errors.Is(err, fs.ErrNotExist) {
		d.Renderer.Galat(w, http.StatusNotFound)
		return
	}
	if err != nil {
		jawabGalatEssay(w, d, err, "buka arsip backup")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nama+`"`)
	http.ServeContent(w, r, nama, info.ModTime(), f)
}

func tanganiPermintaanBackup(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := os.OpenFile(d.PermintaanBackup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil && !errors.Is(err, fs.ErrExist) {
			jawabGalatEssay(w, d, err, "antrekan backup")
			return
		}
		if err == nil {
			if err := f.Close(); err != nil {
				jawabGalatEssay(w, d, err, "tutup penanda backup")
				return
			}
		}
		http.Redirect(w, r, "/admin/backup?pesan=diminta", http.StatusSeeOther)
	}
}
