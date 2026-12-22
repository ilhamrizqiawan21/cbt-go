package halaman

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"cbt-go/internal/perangkat"
)

// Distribusi APK ujian dari server (EB-04, G-123). Berkas dibaca dari Deps.DirektoriAPK
// (APK_DIR, bawaan ./data/apk), bukan di-embed: operator menyalin cbt-ujian-<versi>.apk hasil
// `make apk`; bila ada beberapa, versi tertinggi yang dibagikan. Halaman publik tanpa login
// karena siswa memasang aplikasi sebelum bisa masuk.

const (
	awalanBerkasAPK = "cbt-ujian-"
	akhiranAPK      = ".apk"
	tipeAPK         = "application/vnd.android.package-archive"
)

type berkasAPK struct {
	Nama   string
	Versi  string
	Ukuran int64
	SHA256 string
}

// versiDariNama: "cbt-ujian-1.2.0.apk" -> "1.2.0"; selain angka bertitik -> "".
func versiDariNama(nama string) string {
	if !strings.HasPrefix(nama, awalanBerkasAPK) || !strings.HasSuffix(nama, akhiranAPK) {
		return ""
	}
	v := strings.TrimSuffix(strings.TrimPrefix(nama, awalanBerkasAPK), akhiranAPK)
	if v == "" || v[0] == '.' || v[len(v)-1] == '.' || strings.Contains(v, "..") {
		return ""
	}
	for _, c := range v {
		if c != '.' && (c < '0' || c > '9') {
			return ""
		}
	}
	return v
}

// cariAPK mengembalikan APK versi tertinggi di dir; ok=false bila dir kosong/tidak ada.
func cariAPK(dir string) (berkasAPK, bool, error) {
	if dir == "" {
		return berkasAPK{}, false, nil
	}
	isi, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return berkasAPK{}, false, nil
	}
	if err != nil {
		return berkasAPK{}, false, fmt.Errorf("baca direktori APK: %w", err)
	}
	var pilih berkasAPK
	for _, e := range isi {
		if !e.Type().IsRegular() {
			continue
		}
		v := versiDariNama(e.Name())
		if v == "" || (pilih.Versi != "" && !perangkat.VersiDiBawah(pilih.Versi, v)) {
			continue
		}
		pilih = berkasAPK{Nama: e.Name(), Versi: v}
	}
	return pilih, pilih.Versi != "", nil
}

// bukaAPK membuka APK terpilih lewat os.Root (tidak keluar dari dir) dan mengisi ukuran.
func bukaAPK(dir string) (*os.File, berkasAPK, bool, error) {
	b, ok, err := cariAPK(dir)
	if err != nil || !ok {
		return nil, b, ok, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, b, false, fmt.Errorf("buka direktori APK: %w", err)
	}
	defer root.Close()
	f, err := root.Open(b.Nama)
	if err != nil {
		return nil, b, false, fmt.Errorf("buka APK: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, b, false, fmt.Errorf("stat APK: %w", err)
	}
	b.Ukuran = info.Size()
	return f, b, true, nil
}

type dataUnduhAplikasi struct {
	Layout
	Ada          bool
	APK          berkasAPK
	UkuranTeks   string
	AlamatServer string
	VersiMinimal string
}

func ukuranTeks(n int64) string {
	if n >= 1<<20 {
		return strings.Replace(fmt.Sprintf("%.1f MB", float64(n)/(1<<20)), ".", ",", 1)
	}
	return fmt.Sprintf("%d KB", (n+1023)/1024)
}

func tanganiUnduhAplikasi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		data := dataUnduhAplikasi{
			Layout:       Layout{Judul: "Unduh aplikasi ujian"},
			AlamatServer: "http://" + r.Host + "/",
			VersiMinimal: perangkat.VersiAPKMinimal,
		}
		f, b, ok, err := bukaAPK(d.DirektoriAPK)
		if err != nil && d.Log != nil {
			d.Log.Error("cari APK", "err", err)
		}
		if ok {
			h := sha256.New()
			_, err := io.Copy(h, f)
			f.Close()
			if err != nil {
				if d.Log != nil {
					d.Log.Error("hitung SHA-256 APK", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			b.SHA256 = hex.EncodeToString(h.Sum(nil))
			data.Ada, data.APK, data.UkuranTeks = true, b, ukuranTeks(b.Ukuran)
		}
		if err := d.Renderer.Render(w, http.StatusOK, "unduh-aplikasi", data); err != nil && d.Log != nil {
			d.Log.Error("render unduh aplikasi", "err", err)
		}
	}
}

func tanganiUnduhAPK(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, b, ok, err := bukaAPK(d.DirektoriAPK)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("buka APK", "err", err)
			}
			http.Error(w, "Aplikasi tidak dapat dibaca.", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			http.Error(w, "Aplikasi tidak dapat dibaca.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", tipeAPK)
		w.Header().Set("Content-Disposition", `attachment; filename="`+b.Nama+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, b.Nama, info.ModTime(), f)
	}
}
