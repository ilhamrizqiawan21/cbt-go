package halaman

import (
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

const (
	pesanNamaSekolah = "Nama sekolah wajib diisi, maksimal 150 karakter."
	pesanKopLaporan  = "Kop laporan maksimal 500 karakter."
)

type dataPengaturan struct {
	Layout
	PesanSukses string
	Nama        string
	Kop         string
	GalatNama   string
	GalatKop    string
	GalatUmum   string
}

func renderPengaturan(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataPengaturan) {
	data.Layout = Layout{
		Judul:  "Pengaturan",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/pengaturan"),
		Remah: []Remah{
			{Label: "Sistem", Grup: true},
			{Label: "Pengaturan"},
		},
	}
	if err := d.Renderer.Render(w, status, "pengaturan", data); err != nil && d.Log != nil {
		d.Log.Error("render pengaturan", "err", err)
	}
}

func tanganiPengaturanGet(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		p := d.Sekolah.Ambil()
		renderPengaturan(w, d, pelaku, http.StatusOK, &dataPengaturan{
			PesanSukses: pesanPengaturanMap[r.URL.Query().Get("pesan")],
			Nama:        p.NamaSekolah,
			Kop:         p.KopLaporan,
		})
	}
}

var pesanPengaturanMap = map[string]string{
	"pengaturan-disimpan": "Pengaturan disimpan",
}

func tanganiPengaturanSimpan(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Pengaturan == nil || d.Sekolah == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		mentah := master.Pengaturan{NamaSekolah: r.FormValue("nama_sekolah"), KopLaporan: r.FormValue("kop_laporan")}
		data := dataPengaturan{Nama: mentah.NamaSekolah, Kop: mentah.KopLaporan}

		// Validasi terpisah per kolom agar pesan menunjuk kolom yang salah; aturannya
		// berasal dari NormalisasiPengaturan yang sama dengan domain.
		if _, err := master.NormalisasiPengaturan(master.Pengaturan{NamaSekolah: mentah.NamaSekolah}); err != nil {
			data.GalatNama = pesanNamaSekolah
		}
		if _, err := master.NormalisasiPengaturan(master.Pengaturan{NamaSekolah: "x", KopLaporan: mentah.KopLaporan}); err != nil {
			data.GalatKop = pesanKopLaporan
		}
		if data.GalatNama != "" || data.GalatKop != "" {
			renderPengaturan(w, d, pelaku, http.StatusBadRequest, &data)
			return
		}

		hasil, err := d.Pengaturan.UbahPengaturan(r.Context(), pelaku.ID, mentah)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ubah pengaturan", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		d.Sekolah.Simpan(hasil)
		http.Redirect(w, r, "/admin/pengaturan?pesan=pengaturan-disimpan", http.StatusSeeOther)
	}
}
