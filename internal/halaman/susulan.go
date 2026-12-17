package halaman

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
	"cbt-go/internal/ujian"
)

type pengelolaSusulan interface {
	DaftarSusulan(context.Context, auth.Pelaku, uint64) ([]sesi.Susulan, error)
	Jadwalkan(context.Context, auth.Pelaku, sesi.JadwalSusulan) (int, error)
	BatalkanSusulan(context.Context, auth.Pelaku, uint64, uint64) error
	ResetSesi(context.Context, auth.Pelaku, uint64, uint64) (sesi.ResetHasil, error)
}

type dataSusulan struct {
	Layout
	dataTabUjian
	Daftar  []sesi.Susulan
	Peserta []sesi.BarisMonitor
	AdaSesi bool
	Pesan   string
	// BolehJadwal: hanya admin yang menjadwalkan atau membatalkan susulan (UJ-07, G-122).
	BolehJadwal bool
}

func tanganiSusulan(d Deps, awal string, l pengelolaSusulan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ada := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ada || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPost {
			ubahSusulan(w, r, d, awal, l, p, id)
			return
		}
		daftar, err := l.DaftarSusulan(r.Context(), p, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar susulan")
			return
		}
		mon, err := d.Monitor.Monitor(r.Context(), p, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar peserta reset")
			return
		}
		tab, err := muatTabUjian(r.Context(), d, p, awal, ujian.Ujian{ID: id, Judul: mon.Judul}, "Susulan dan reset", "")
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ujian susulan")
			return
		}
		tab.Tab = append(tab.Tab, tabHub{Label: "Susulan dan reset", Href: fmt.Sprintf("%s/ujian/%d/susulan", awal, id), Ikon: "i-users", Aktif: true})
		menuSusulan, indukSusulan := indukHub(awal, "monitor")
		data := dataSusulan{
			Layout: Layout{Judul: "Susulan dan reset", Pelaku: p, Menu: MenuUntuk(p.Peran, menuSusulan),
				Remah: remahStaf(awal, indukSusulan, Remah{Label: mon.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, id)}, Remah{Label: "Susulan dan reset"})},
			dataTabUjian: tab, Daftar: daftar, Peserta: mon.Baris, BolehJadwal: p.Peran == auth.PeranAdmin,
		}
		for _, peserta := range mon.Baris {
			data.AdaSesi = data.AdaSesi || peserta.SesiID != 0
		}
		switch r.URL.Query().Get("pesan") {
		case "jadwal":
			data.Pesan = "Jadwal susulan disimpan."
		case "batal":
			data.Pesan = "Jadwal susulan dibatalkan."
		case "reset":
			data.Pesan = "Reset ujian selesai."
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "susulan", data); err != nil && d.Log != nil {
			d.Log.Error("render susulan", "err", err)
		}
	}
}

func ubahSusulan(w http.ResponseWriter, r *http.Request, d Deps, awal string, l pengelolaSusulan, p auth.Pelaku, id uint64) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	aksi := r.PostForm.Get("aksi")
	siswaID, sah := parseIDKelas(r.PostForm.Get("siswa_id"))
	var err error
	switch aksi {
	case "jadwal":
		mulai, e1 := time.ParseInLocation("2006-01-02T15:04", r.PostForm.Get("mulai"), zonaWIB)
		selesai, e2 := time.ParseInLocation("2006-01-02T15:04", r.PostForm.Get("selesai"), zonaWIB)
		if !sah || e1 != nil || e2 != nil {
			err = sesi.ErrInputTidakSah
		} else {
			_, err = l.Jadwalkan(r.Context(), p, sesi.JadwalSusulan{UjianID: id, SiswaIDs: []uint64{siswaID}, Mulai: mulai, Selesai: selesai, Catatan: r.PostForm.Get("catatan")})
		}
	case "batal":
		if !sah {
			err = sesi.ErrInputTidakSah
		} else {
			err = l.BatalkanSusulan(r.Context(), p, id, siswaID)
		}
	case "reset":
		if !sah && r.PostForm.Get("siswa_id") != "semua" {
			err = sesi.ErrInputTidakSah
		} else {
			_, err = l.ResetSesi(r.Context(), p, id, siswaID)
		}
	default:
		err = sesi.ErrInputTidakSah
	}
	if err != nil {
		jawabGalatEssay(w, d, err, "ubah susulan atau reset ujian")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/susulan?pesan=%s", awal, id, aksi), http.StatusSeeOther)
}
