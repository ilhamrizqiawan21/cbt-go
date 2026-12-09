package halaman

import (
	"net/http"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

type dataBeranda struct {
	Layout
	TanggalIni  time.Time
	Berlangsung []ujian.Ujian
	JumlahHari  int
}

func tanganiBeranda(d Deps, templat string, pathAktif string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		daftar, err := d.Ujian.Daftar(r.Context(), pelaku)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat beranda", "peran", pelaku.Peran, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		kini := time.Now()
		if d.Jam != nil {
			kini = d.Jam()
		}
		tahunKini, bulanKini, hariKini := kini.Date()

		var berlangsung []ujian.Ujian
		jumlahHari := 0
		for _, u := range daftar {
			if !u.Mulai.After(kini) && kini.Before(u.Selesai) {
				berlangsung = append(berlangsung, u)
			}
			t, b, h := u.Mulai.In(kini.Location()).Date()
			if t == tahunKini && b == bulanKini && h == hariKini {
				jumlahHari++
			}
		}

		data := dataBeranda{
			Layout: Layout{
				Judul:  "Beranda",
				Pelaku: pelaku,
				Menu:   MenuUntuk(pelaku.Peran, pathAktif),
				Remah: []Remah{
					{Label: d.Sekolah.Nama(), Href: pathAktif},
					{Label: "Beranda"},
				},
			},
			TanggalIni:  kini,
			Berlangsung: berlangsung,
			JumlahHari:  jumlahHari,
		}
		if err := d.Renderer.Render(w, http.StatusOK, templat, data); err != nil && d.Log != nil {
			d.Log.Error("render beranda", "templat", templat, "err", err)
		}
	}
}
