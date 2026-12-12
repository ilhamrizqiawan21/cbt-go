package halaman

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/gambar"
	"cbt-go/internal/master"
)

// pengelolaLatar dipenuhi *master.Layanan: nama berkas foto latar halaman depan.
type pengelolaLatar interface {
	AmbilLatar(context.Context) (string, error)
	UbahLatar(ctx context.Context, pelakuID uint64, nama string) (lama string, err error)
	ResetLatar(ctx context.Context, pelakuID uint64) (lama string, err error)
}

// URLLatar adalah alamat publik foto latar. Nama berkas acak dan berganti tiap unggah,
// jadi aman di-cache lama (immutable).
func URLLatar(nama string) string { return "/media/latar/" + nama }

// tanganiLatar menyajikan foto latar tanpa login (halaman depan bersifat publik). Direktori
// penyimpanannya sama dengan gambar soal, jadi hanya nama foto latar yang AKTIF yang dilayani;
// nama lain (mis. gambar soal) dijawab 404 agar rute publik ini tidak membuka gambar soal.
func tanganiLatar(d Deps, latar pengelolaLatar) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nama := r.PathValue("nama")
		aktif, err := latar.AmbilLatar(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("baca nama foto latar", "err", err)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if aktif == "" || nama != aktif {
			http.NotFound(w, r)
			return
		}
		f, err := d.GambarSoal.Buka(nama)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, gambar.ErrInput) {
				http.NotFound(w, r)
				return
			}
			if d.Log != nil {
				d.Log.Error("buka foto latar", "err", err)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeContent(w, r, nama, time.Time{}, f)
	}
}

func tanganiLatarSimpan(d Deps, latar pengelolaLatar, mu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		galat := func(status int, pesan string) {
			p := d.Sekolah.Ambil()
			renderPengaturan(w, r, d, pelaku, status, &dataPengaturan{Nama: p.NamaSekolah, Kop: p.KopLaporan, GalatLatar: pesan})
		}
		r.Body = http.MaxBytesReader(w, r.Body, gambar.MaksByteLatar+64*1024)
		form, err := r.MultipartReader()
		if err != nil {
			galat(http.StatusBadRequest, "Unggah foto JPEG atau PNG.")
			return
		}
		berkas, err := form.NextPart()
		if err != nil || berkas.FormName() != "latar" || berkas.FileName() == "" {
			galat(http.StatusBadRequest, "Pilih berkas foto.")
			return
		}
		nama, err := d.GambarSoal.SimpanLatar(r.Context(), berkas)
		if err != nil {
			if errors.Is(err, gambar.ErrInput) {
				galat(http.StatusBadRequest, "Gunakan foto JPEG atau PNG, minimal 640 × 360 piksel dan maksimal 8 MiB.")
				return
			}
			var batas *http.MaxBytesError
			if errors.As(err, &batas) {
				galat(http.StatusBadRequest, "Foto maksimal 8 MiB.")
				return
			}
			if d.Log != nil {
				d.Log.Error("simpan foto latar", "err", err)
			}
			galat(http.StatusInternalServerError, "Foto gagal disimpan.")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		lama, err := latar.UbahLatar(r.Context(), pelaku.ID, nama)
		if err != nil {
			_ = d.GambarSoal.Hapus(nama)
			if errors.Is(err, master.ErrInputPengaturan) {
				galat(http.StatusBadRequest, "Foto tidak sah.")
				return
			}
			if d.Log != nil {
				d.Log.Error("catat foto latar", "err", err)
			}
			galat(http.StatusInternalServerError, "Foto gagal disimpan.")
			return
		}
		hapusLatarLama(d, lama)
		d.Renderer.AturLatar(URLLatar(nama))
		http.Redirect(w, r, "/admin/pengaturan?pesan=latar-disimpan", http.StatusSeeOther)
	}
}

func tanganiLatarReset(d Deps, latar pengelolaLatar, mu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		lama, err := latar.ResetLatar(r.Context(), pelaku.ID)
		if err != nil {
			jawabGalatEssay(w, d, err, "reset foto latar")
			return
		}
		hapusLatarLama(d, lama)
		d.Renderer.AturLatar("")
		http.Redirect(w, r, "/admin/pengaturan?pesan=latar-direset", http.StatusSeeOther)
	}
}

// hapusLatarLama membuang berkas lama sesudah basis data berpindah; gagal hapus hanya dicatat.
func hapusLatarLama(d Deps, lama string) {
	if lama == "" {
		return
	}
	if err := d.GambarSoal.Hapus(lama); err != nil && !errors.Is(err, os.ErrNotExist) && d.Log != nil {
		d.Log.Error("hapus foto latar lama", "err", err)
	}
}
