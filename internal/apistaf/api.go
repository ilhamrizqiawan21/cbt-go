package apistaf

import (
	"net/http"
	"strconv"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/httpx"
)

type api struct{ Deps }

// Pasang mendaftarkan rute API staf ke mux.
func Pasang(mux *http.ServeMux, d Deps) {
	a := api{d}
	dilindungi := auth.WajibPeran(auth.PeranAdmin, auth.PeranGuru)(http.HandlerFunc(a.monitor))
	mux.Handle("GET /api/ujian/{id}/monitor", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Header dipasang sebelum otorisasi agar 401/403 juga tidak disimpan.
		w.Header().Set("Cache-Control", "no-store")
		dilindungi.ServeHTTP(w, r)
	}))
}

func (a api) monitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		httpx.TulisGalatDomain(w, r, a.Log, galat.ErrTidakDitemukan)
		return
	}
	pelaku, _ := auth.PelakuDari(r.Context())
	out, err := a.Monitor.Monitor(r.Context(), pelaku, id)
	if err != nil {
		httpx.TulisGalatDomain(w, r, a.Log, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}
