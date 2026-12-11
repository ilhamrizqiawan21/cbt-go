package halaman

import (
	"context"
	"net/http"

	"cbt-go/internal/auth"
)

type pengirimPengumuman interface {
	Umumkan(context.Context, auth.Pelaku, uint64, string) (uint64, error)
}

func tanganiKirimPengumuman(d Deps, awal string, layanan pengirimPengumuman) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		id, valid := parseIDKelas(r.PathValue("id"))
		if !ok || !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		target := id
		if r.PostForm.Get("cakupan") == "semua" {
			target = 0
		}
		if _, err := layanan.Umumkan(r.Context(), pelaku, target, r.PostForm.Get("pesan")); err != nil {
			jawabGalatEssay(w, d, err, "kirim pengumuman")
			return
		}
		http.Redirect(w, r, awal+"/ujian/"+r.PathValue("id")+"/monitor?pengumuman=terkirim", http.StatusSeeOther)
	}
}
