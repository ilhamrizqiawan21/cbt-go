package apisiswa

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/batas"
	"cbt-go/internal/galat"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
)

type api struct{ Deps }

// Batas laju per siswa (kunci auth.Pelaku.ID), jendela tetap satu menit. Klien sah
// memakai sekitar 12 sinkron + 4 detak per menit (JedaSinkronKlien 5 dtk, JedaDetak
// 15 dtk) ditambah kirim ulang/pengurasan antrean offline dan pelanggaran sesekali,
// jadi ambang di bawah ini sekitar 6x lipat pemakaian normal.
const (
	BatasTulisPerMenit = 120 // jawaban + detak + pelanggaran, digabung
	BatasBacaPerMenit  = 240 // soal + pengumuman, digabung
	jendelaBatasLaju   = time.Minute
)

// batasi menolak dengan 429 terlalu_banyak (+ Retry-After) bila siswa melewati l.
func (a api) batasi(l *batas.Laju, next func(http.ResponseWriter, *http.Request, sesi.Perangkat, uint64)) func(http.ResponseWriter, *http.Request, sesi.Perangkat, uint64) {
	return func(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
		if sisa := l.Ambil(strconv.FormatUint(p.SiswaID, 10)); sisa > 0 {
			detik := int64((sisa + time.Second - 1) / time.Second)
			w.Header().Set("Retry-After", strconv.FormatInt(detik, 10))
			a.galat(w, r, galat.ErrTerlaluBanyak)
			return
		}
		next(w, r, p, id)
	}
}

func Pasang(mux *http.ServeMux, d Deps) {
	a := api{d}
	tulis := batas.BaruLaju(BatasTulisPerMenit, jendelaBatasLaju, nil)
	baca := batas.BaruLaju(BatasBacaPerMenit, jendelaBatasLaju, nil)
	pasang := func(pola string, handler http.HandlerFunc) {
		dilindungi := auth.WajibPeran(auth.PeranSiswa)(handler)
		mux.Handle(pola, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Header dipasang sebelum otorisasi agar galat 401/403 juga tidak disimpan.
			w.Header().Set("Cache-Control", "no-store")
			dilindungi.ServeHTTP(w, r)
		}))
	}
	pasang("GET /api/sesi/{id}/soal", a.handler(a.batasi(baca, a.muat)))
	pasang("POST /api/sesi/{id}/jawaban", a.handler(a.batasi(tulis, a.jawaban)))
	pasang("POST /api/sesi/{id}/selesai", a.handler(a.selesai))
	pasang("POST /api/sesi/{id}/detak", a.handler(a.batasi(tulis, a.detak)))
	pasang("POST /api/sesi/{id}/pelanggaran", a.handler(a.batasi(tulis, a.pelanggaran)))
	if pembaca, ok := d.Sesi.(interface {
		PengumumanBaru(context.Context, sesi.Perangkat, uint64, uint64) ([]sesi.Pengumuman, error)
	}); ok {
		pasang("GET /api/sesi/{id}/pengumuman", a.handler(a.batasi(baca, func(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
			var sejak uint64
			if raw := r.URL.Query().Get("sejak"); raw != "" {
				var err error
				sejak, err = strconv.ParseUint(raw, 10, 64)
				if err != nil {
					a.galat(w, r, sesi.ErrInputTidakSah)
					return
				}
			}
			daftar, err := pembaca.PengumumanBaru(r.Context(), p, id, sejak)
			if err != nil {
				a.galat(w, r, err)
				return
			}
			if daftar == nil {
				daftar = []sesi.Pengumuman{}
			}
			httpx.TulisJSON(w, http.StatusOK, daftar)
		})))
	}
}

func (a api) handler(next func(http.ResponseWriter, *http.Request, sesi.Perangkat, uint64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || id == 0 {
			a.galat(w, r, galat.ErrTidakDitemukan)
			return
		}
		pelaku, _ := auth.PelakuDari(r.Context())
		p := sesi.Perangkat{SiswaID: pelaku.ID, DeviceHash: pelaku.DeviceHash, Jenis: pelaku.Jenis}
		next(w, r, p, id)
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

func (a api) muat(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
	out, err := a.Sesi.Muat(r.Context(), p, id)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) jawaban(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
	var in struct {
		Item []sesi.ItemJawaban `json:"item"`
	}
	if err := httpx.BacaJSON(w, r, &in, BatasBodyJawaban); err != nil {
		a.galat(w, r, err)
		return
	}
	if in.Item == nil {
		a.galat(w, r, &httpx.GalatBaca{Status: http.StatusBadRequest, Kode: httpx.KodeTidakValid, Pesan: "Field item wajib berupa daftar"})
		return
	}
	out, err := a.Sesi.Sinkron(r.Context(), p, id, in.Item)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) selesai(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
	out, err := a.Sesi.Selesai(r.Context(), p, id)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}

func (a api) detak(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
	if err := a.Sesi.Detak(r.Context(), p, id); err != nil {
		a.galat(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a api) pelanggaran(w http.ResponseWriter, r *http.Request, p sesi.Perangkat, id uint64) {
	var in struct {
		Jenis string `json:"jenis"`
	}
	if err := httpx.BacaJSON(w, r, &in, BatasBodyPelanggaran); err != nil {
		a.galat(w, r, err)
		return
	}
	out, err := a.Sesi.Catat(r.Context(), p, id, in.Jenis)
	if err != nil {
		a.galat(w, r, err)
		return
	}
	httpx.TulisJSON(w, http.StatusOK, out)
}
