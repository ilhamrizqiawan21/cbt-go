package halaman

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// PengelolaPINMapel adalah bagian master.Layanan untuk PIN login siswa per mapel dan tingkat.
type PengelolaPINMapel interface {
	DaftarPINMapel(ctx context.Context) ([]master.BarisPINMapel, error)
	BangkitkanPINMapel(ctx context.Context, pelakuID, mapelID uint64, tingkat int) (string, error)
}

type kolomTingkatPIN struct {
	Tingkat int
	Judul   string
}

type dataPINUjian struct {
	Layout
	Baris []master.BarisPINMapel
	Kolom []kolomTingkatPIN
	Pesan string
	Galat string
}

func kolomTingkat() []kolomTingkatPIN {
	var k []kolomTingkatPIN
	for t := master.TingkatMin; t <= master.TingkatMaks; t++ {
		k = append(k, kolomTingkatPIN{Tingkat: t, Judul: "Kelas " + strconv.Itoa(t)})
	}
	return k
}

func tanganiPINUjian(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			gantiPINUjian(w, r, d, p)
			return
		}
		data := dataPINUjian{}
		if r.URL.Query().Get("pesan") == "pin-diganti" {
			data.Pesan = "PIN diganti. Siswa yang masuk dengan PIN lama harus masuk lagi."
		}
		renderPINUjian(w, r, d, p, http.StatusOK, data)
	}
}

func renderPINUjian(w http.ResponseWriter, r *http.Request, d Deps, p auth.Pelaku, status int, data dataPINUjian) {
	baris, err := d.PINMapel.DaftarPINMapel(r.Context())
	if err != nil {
		jawabGalatEssay(w, d, err, "daftar PIN mapel")
		return
	}
	data.Layout = Layout{Judul: "PIN ujian", Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path),
		Remah: remahStaf("/admin", Remah{Label: "PIN ujian"})}
	data.Baris = baris
	data.Kolom = kolomTingkat()
	if err := d.Renderer.Render(w, status, "pin-ujian", data); err != nil && d.Log != nil {
		d.Log.Error("render pin ujian", "err", err)
	}
}

func gantiPINUjian(w http.ResponseWriter, r *http.Request, d Deps, p auth.Pelaku) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	mapelID, sahMapel := parseIDKelas(r.PostForm.Get("mapel_id"))
	tingkat, errT := strconv.Atoi(r.PostForm.Get("tingkat"))
	if !sahMapel || errT != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	_, err := d.PINMapel.BangkitkanPINMapel(r.Context(), p.ID, mapelID, tingkat)
	switch {
	case err == nil:
		http.Redirect(w, r, "/admin/pin-ujian?"+url.Values{"pesan": {"pin-diganti"}}.Encode(), http.StatusSeeOther)
	case errors.Is(err, master.ErrPINMapelSedangUjian):
		renderPINUjian(w, r, d, p, http.StatusConflict, dataPINUjian{Galat: "PIN tidak diganti: masih ada siswa yang sedang mengerjakan ujian mapel ini. Tunggu ujian selesai, lalu coba lagi."})
	case errors.Is(err, master.ErrMapelTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	default:
		jawabGalatEssay(w, d, err, "ganti PIN mapel")
	}
}
