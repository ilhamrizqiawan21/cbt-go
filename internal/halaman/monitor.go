package halaman

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
)

type dataMonitor struct {
	Layout
	Monitor     sesi.Monitor
	Snapshot    string
	DaftarKelas string
	JedaMonitor int
	AwalPeran   string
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
		if err := d.Renderer.Render(w, http.StatusOK, "monitor", dataMonitor{
			Layout: Layout{
				Judul:  "Monitor " + mon.Judul,
				Pelaku: pelaku,
				Menu:   MenuUntuk(pelaku.Peran, awalPeran),
				Remah: []Remah{
					{Label: d.Sekolah.Nama(), Href: awalPeran},
					{Label: mon.Judul},
				},
			},
			Monitor:     mon,
			Snapshot:    string(snapBytes),
			DaftarKelas: strings.Join(kelasList, ", "),
			JedaMonitor: int(sesi.JedaMonitorKlien.Seconds()),
			AwalPeran:   awalPeran,
		}); err != nil && d.Log != nil {
			d.Log.Error("render monitor ujian", "ujian_id", ujianID, "err", err)
		}
	}
}
