package halaman

import (
	"context"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
)

// pembacaAntreanEssay dipenuhi *laporan.Layanan (Deps.Pantau). Cakupan guru ditegakkan di domain.
type pembacaAntreanEssay interface {
	AntreanEssay(ctx context.Context, p auth.Pelaku) ([]laporan.BarisAntreanEssay, error)
}

type dataAntreanEssay struct {
	Layout
	Awal          string
	Baris         []laporan.BarisAntreanEssay
	TotalMenunggu int
}

func tanganiAntreanEssay(d Deps, awal string, baca pembacaAntreanEssay) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		baris, err := baca.AntreanEssay(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat antrean essay")
			return
		}
		data := dataAntreanEssay{Awal: awal, Baris: baris}
		for _, b := range baris {
			data.TotalMenunggu += b.Menunggu
		}
		data.Layout = Layout{
			Judul: "Perlu dinilai", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, awal+"/perlu-dinilai"),
			Remah: remahStaf(awal, Remah{Label: "Perlu dinilai"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "antrean-essay", &data); err != nil && d.Log != nil {
			d.Log.Error("render antrean essay", "err", err)
		}
	}
}
