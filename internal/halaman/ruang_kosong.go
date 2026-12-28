package halaman

import (
	"context"
	"errors"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// pengosongKursi adalah bagian master.Layanan untuk mengosongkan kursi ujian (G-137).
type pengosongKursi interface {
	LepasKursi(ctx context.Context, pelakuID, siswaID uint64) error
	KosongkanPenempatan(ctx context.Context, pelakuID uint64) (int, error)
}

func tanganiRuangLepas(d Deps, layanan pengosongKursi) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		siswaID, sah := parseIDKelas(r.PostFormValue("siswa_id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		err := layanan.LepasKursi(r.Context(), pelaku.ID, siswaID)
		// Kursi yang sudah kosong (mis. dikosongkan admin lain) berarti keadaan akhirnya sama.
		if err != nil && !errors.Is(err, master.ErrSiswaTanpaKursi) {
			logGalat(d, "lepas kursi", "siswa", siswaID, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, kembaliRuang(r.PostFormValue("kembali"))+"?pesan=kursi-lepas", http.StatusSeeOther)
	}
}

func tanganiRuangKosongkan(d Deps, layanan pengosongKursi) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		_, err := layanan.KosongkanPenempatan(r.Context(), pelaku.ID)
		switch {
		case err == nil:
			http.Redirect(w, r, "/admin/ruang?pesan=kursi-kosong", http.StatusSeeOther)
		case errors.Is(err, master.ErrPenempatanSaatUjian):
			renderHalamanRuang(w, r, d, http.StatusConflict, pelaku, dataRuang{FormBangku: "20", DialogKosong: true,
				GalatKosong: "Masih ada siswa yang sedang mengerjakan ujian. Tunggu semua sesi selesai, lalu ulangi."})
		default:
			logGalat(d, "kosongkan penempatan", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
	}
}
