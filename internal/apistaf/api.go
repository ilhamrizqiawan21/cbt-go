package apistaf

import (
	"errors"
	"net/http"
	"strconv"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
)

type api struct{ Deps }

// Pasang mendaftarkan rute API staf ke mux.
func Pasang(mux *http.ServeMux, d Deps) {
	a := api{d}
	pasang := func(pola string, handler http.HandlerFunc) {
		dilindungi := auth.WajibPeran(auth.PeranAdmin, auth.PeranGuru)(handler)
		mux.Handle(pola, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Header dipasang sebelum otorisasi agar 401/403 juga tidak disimpan.
			w.Header().Set("Cache-Control", "no-store")
			dilindungi.ServeHTTP(w, r)
		}))
	}

	pasang("GET /api/ujian/{id}/monitor", a.handler(a.monitor))
	pasang("POST /api/staf/sesi/{id}/buka-kunci", a.handler(a.bukaKunci))
	pasang("POST /api/staf/sesi/{id}/paksa-selesai", a.handler(a.paksaSelesai))
	pasang("POST /api/ujian/{id}/tambah-waktu", a.handler(a.tambahWaktu))
}

func (a api) handler(next func(http.ResponseWriter, *http.Request, auth.Pelaku, uint64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || id == 0 {
			httpx.TulisGalatDomain(w, r, a.Log, galat.ErrTidakDitemukan)
			return
		}
		pelaku, _ := auth.PelakuDari(r.Context())
		next(w, r, pelaku, id)
	}
}

func (a api) galat(w http.ResponseWriter, r *http.Request, err error) {
	var baca *httpx.GalatBaca
	if errors.As(err, &baca) {
		httpx.TulisGalat(w, baca.Status, baca.Kode, baca.Pesan)
		return
	}
	httpx.TulisGalatDomain(w, r, a.Log, err)
}

func (a api) monitor(w http.ResponseWriter, r *http.Request, pelaku auth.Pelaku, id uint64) {
	out, err := a.Monitor.Monitor(r.Context(), pelaku, id)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) bukaKunci(w http.ResponseWriter, r *http.Request, pelaku auth.Pelaku, id uint64) {
	var in MasukanBukaKunci
	if err := httpx.BacaJSON(w, r, &in, BatasBodyAksi); err != nil {
		a.galat(w, r, err)
		return
	}
	out, err := a.Sesi.BukaKunci(r.Context(), pelaku, id, in.Alasan)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) paksaSelesai(w http.ResponseWriter, r *http.Request, pelaku auth.Pelaku, id uint64) {
	var in struct{}
	if err := httpx.BacaJSON(w, r, &in, BatasBodyAksi); err != nil {
		a.galat(w, r, err)
		return
	}
	out, err := a.Sesi.PaksaSelesai(r.Context(), pelaku, id)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) tambahWaktu(w http.ResponseWriter, r *http.Request, pelaku auth.Pelaku, id uint64) {
	var in MasukanTambahWaktu
	if err := httpx.BacaJSON(w, r, &in, BatasBodyAksi); err != nil {
		a.galat(w, r, err)
		return
	}
	out, err := a.Sesi.TambahWaktu(r.Context(), pelaku, sesi.Tambahan{
		UjianID: id,
		SesiID:  in.SesiID,
		Menit:   in.Menit,
	})
	if err != nil {
		a.galat(w, r, err)
		return
	}
	if out == nil {
		out = []sesi.Info{}
	}
	httpx.TulisJSON(w, http.StatusOK, HasilTambahWaktu{
		Jumlah: len(out),
		Sesi:   out,
	})
}
