package halaman

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
	"cbt-go/internal/ujian"
)

type dataMonitor struct {
	Layout
	dataTabUjian
	Monitor      sesi.Monitor
	Snapshot     string
	DaftarKelas  string
	KelasList    []string
	JedaMonitor  int
	AwalPeran    string
	BisaUmumkan  bool
	SudahUmumkan bool
}

func tanganiMonitor(d Deps, awalPeran string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ujianID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
		if err != nil || ujianID == 0 {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		mon, err := d.Monitor.Monitor(r.Context(), pelaku, ujianID)
		if errors.Is(err, galat.ErrTidakDitemukan) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, galat.ErrTerlarang) {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat monitor ujian", "ujian_id", ujianID, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		kelasSet := make(map[string]struct{})
		for _, b := range mon.Baris {
			if b.Kelas != "" {
				kelasSet[b.Kelas] = struct{}{}
			}
		}
		kelasList := make([]string, 0, len(kelasSet))
		for k := range kelasSet {
			kelasList = append(kelasList, k)
		}
		sort.Strings(kelasList)

		snapBytes, err := json.Marshal(mon)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("marshal snapshot monitor", "ujian_id", ujianID, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		u := ujian.Ujian{ID: mon.UjianID, Judul: mon.Judul}
		tab := buatTabUjian(awalPeran, u, "", "", "", "Pantau")
		if nav, err := muatTabUjian(r.Context(), d, pelaku, awalPeran, u, "Pantau", ""); err == nil {
			tab = nav
		} else if d.Log != nil {
			d.Log.Error("muat tab monitor ujian", "err", err)
		}
		menuAktif := awalPeran + "/ujian"
		induk := Remah{Label: "Daftar ujian", Href: menuAktif}
		if awalPeran == "/admin" {
			menuAktif = "/admin/pemantauan"
			induk = Remah{Label: "Monitor ujian", Href: menuAktif}
		}
		_, bisaUmumkan := d.Monitor.(pengirimPengumuman)
		if err := d.Renderer.Render(w, http.StatusOK, "monitor", dataMonitor{
			dataTabUjian: tab,
			Layout: Layout{
				Judul:  "Monitor " + mon.Judul,
				Pelaku: pelaku,
				Menu:   MenuUntuk(pelaku.Peran, menuAktif),
				Remah: remahStaf(awalPeran,
					induk,
					Remah{Label: mon.Judul, Href: fmt.Sprintf("%s/ujian/%d", awalPeran, ujianID)},
					Remah{Label: "Pantau"},
				),
			},
			Monitor:      mon,
			Snapshot:     string(snapBytes),
			DaftarKelas:  strings.Join(kelasList, ", "),
			KelasList:    kelasList,
			JedaMonitor:  int(sesi.JedaMonitorKlien.Seconds()),
			AwalPeran:    awalPeran,
			BisaUmumkan:  bisaUmumkan,
			SudahUmumkan: r.URL.Query().Get("pengumuman") == "terkirim",
		}); err != nil && d.Log != nil {
			d.Log.Error("render monitor ujian", "ujian_id", ujianID, "err", err)
		}
	}
}
