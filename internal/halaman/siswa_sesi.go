package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

type dataSiswaSesi struct {
	Layout
	Ujian       sesi.UjianSiswa
	Perangkat   string
	Aplikasi    bool // EB-03: dibuka dari APK sekolah; ujian.js memakai kunci aplikasi, bukan layar penuh
	JedaSinkron int
	JedaDetak   int
	// UJ-03: mode pratinjau guru/admin. URLSoal menggantikan API sesi, URLKeluar tujuan tombol selesai.
	Pratinjau bool
	AcakSoal  bool
	AcakOpsi  bool
	URLSoal   string
	URLKeluar string
}

func tanganiSiswaSesi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}

		if wajibAplikasi(r.Context(), d, pelaku) {
			renderWajibAplikasi(w, d, pelaku)
			return
		}

		sesiID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || sesiID == 0 {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		u, err := d.SesiSiswa.AmbilSesiSiswa(r.Context(), pelaku.ID, sesiID)
		if errors.Is(err, sesi.ErrBukanPeserta) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ambil sesi siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		if u.StatusSesi == sesi.StatusSelesai {
			http.Redirect(w, r, fmt.Sprintf("/siswa/ujian/%d", u.UjianID), http.StatusSeeOther)
			return
		}

		perangkat := pelaku.Jenis
		if perangkat == "" {
			perangkat = "laptop"
		}

		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "siswa-sesi", dataSiswaSesi{
			Layout:      Layout{Judul: u.Judul, Pelaku: pelaku},
			Ujian:       u,
			Perangkat:   perangkat,
			Aplikasi:    pelaku.Aplikasi != "",
			JedaSinkron: int(sesi.JedaSinkronKlien.Seconds()),
			JedaDetak:   int(sesi.JedaDetak.Seconds()),
		}); err != nil && d.Log != nil {
			d.Log.Error("render siswa sesi", "err", err)
		}
	}
}
