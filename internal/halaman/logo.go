package halaman

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

type pengelolaLogo interface {
	AmbilLogo(context.Context) ([]byte, error)
	UbahLogo(context.Context, uint64, []byte) error
	ResetLogo(context.Context, uint64) error
}

func tanganiLogo(d Deps, logo pengelolaLogo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := logo.AmbilLogo(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ambil logo", "err", err)
			}
			http.Error(w, "Logo tidak dapat dibaca.", http.StatusInternalServerError)
			return
		}
		if len(data) == 0 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", http.DetectContentType(data))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := w.Write(data); err != nil && d.Log != nil {
			d.Log.Error("kirim logo", "err", err)
		}
	}
}

func tanganiLogoSimpan(d Deps, logo pengelolaLogo, mu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		tampilkanGalat := func(status int, pesan string) {
			p := d.Sekolah.Ambil()
			renderPengaturan(w, r, d, pelaku, status, &dataPengaturan{
				Nama:      p.NamaSekolah,
				Kop:       p.KopLaporan,
				GalatLogo: pesan,
			})
		}
		r.Body = http.MaxBytesReader(w, r.Body, master.MaksBerkasLogo+16*1024)
		form, err := r.MultipartReader()
		if err != nil {
			tampilkanGalat(http.StatusBadRequest, "Unggah logo PNG atau JPEG.")
			return
		}
		berkas, err := form.NextPart()
		if err != nil || berkas.FormName() != "logo" || berkas.FileName() == "" {
			tampilkanGalat(http.StatusBadRequest, "Pilih berkas logo.")
			return
		}
		data, err := io.ReadAll(io.LimitReader(berkas, master.MaksBerkasLogo+1))
		if err != nil || len(data) > master.MaksBerkasLogo {
			tampilkanGalat(http.StatusBadRequest, "Logo maksimal 2 MiB.")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if err := logo.UbahLogo(r.Context(), pelaku.ID, data); err != nil {
			if errors.Is(err, master.ErrInputPengaturan) {
				tampilkanGalat(http.StatusBadRequest, "Gunakan PNG atau JPEG maksimal 512 × 512 piksel dengan ukuran hasil di bawah 48 KiB.")
				return
			}
			if d.Log != nil {
				d.Log.Error("simpan logo", "err", err)
			}
			tampilkanGalat(http.StatusInternalServerError, "Logo gagal disimpan.")
			return
		}
		d.Renderer.AturLogoAda(true)
		http.Redirect(w, r, "/admin/pengaturan?pesan=logo-disimpan", http.StatusSeeOther)
	}
}

func tanganiLogoReset(d Deps, logo pengelolaLogo, mu *sync.Mutex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if err := logo.ResetLogo(r.Context(), pelaku.ID); err != nil {
			jawabGalatEssay(w, d, err, "reset logo sekolah")
			return
		}
		d.Renderer.AturLogoAda(false)
		http.Redirect(w, r, "/admin/pengaturan?pesan=logo-direset", http.StatusSeeOther)
	}
}
