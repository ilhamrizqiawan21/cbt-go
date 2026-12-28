package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

type pengirimPengumuman interface {
	Umumkan(context.Context, auth.Pelaku, uint64, string) (uint64, error)
}

type pengelolaRiwayatPengumuman interface {
	RiwayatPengumuman(context.Context, auth.Pelaku, uint64) ([]sesi.PengumumanTerkirim, error)
	TarikPengumuman(ctx context.Context, oleh auth.Pelaku, ujianID, id uint64) error
}

func tanganiTarikPengumuman(d Deps, awal string, layanan pengelolaRiwayatPengumuman) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		ujianID, sahUjian := parseIDKelas(r.PathValue("id"))
		id, sah := parseIDKelas(r.PathValue("pid"))
		if !ok || !sahUjian || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := layanan.TarikPengumuman(r.Context(), pelaku, ujianID, id); err != nil {
			jawabGalatEssay(w, d, err, "tarik pengumuman")
			return
		}
		http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/monitor?pengumuman=ditarik", awal, ujianID), http.StatusSeeOther)
	}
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
			if errors.Is(err, sesi.ErrInputTidakSah) {
				tampilkanMonitor(w, r, d, awal, http.StatusBadRequest, func(data *dataMonitor) {
					data.DialogUmumBuka = true
					data.FormPesan, data.FormSemua = r.PostForm.Get("pesan"), target == 0
					data.GalatPengumuman = fmt.Sprintf("Isi pengumuman 1 sampai %d karakter.", sesi.MaksPesanPengumuman)
				})
				return
			}
			jawabGalatEssay(w, d, err, "kirim pengumuman")
			return
		}
		http.Redirect(w, r, awal+"/ujian/"+r.PathValue("id")+"/monitor?pengumuman=terkirim", http.StatusSeeOther)
	}
}
