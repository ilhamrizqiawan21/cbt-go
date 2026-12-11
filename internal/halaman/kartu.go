package halaman

import (
	"errors"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// KartuPerLembar: 2 kolom x 4 baris di A4 (G-079).
const kartuPerLembar = 8

type kartuTampil struct {
	Sekolah string
	Nama    string
	NIS     string
	Kelas   string
	PIN     string
	Alamat  string
}

type dataKartu struct {
	Layout
	Keadaan     string // "pilih" | "konfirmasi" | "lembar"
	KelasID     uint64
	NamaKelas   string
	DaftarKelas []master.Kelas
	Galat       string
	Lembar      [][]kartuTampil
	Total       int
}

// susunLembar membagi siswa menjadi kartu, kartuPerLembar per lembar. host berasal dari request.
func susunLembar(sekolah, host string, siswa []master.SiswaTerimpor) [][]kartuTampil {
	alamat := host + "/siswa/login"
	var lembar [][]kartuTampil
	for i, s := range siswa {
		if i%kartuPerLembar == 0 {
			lembar = append(lembar, make([]kartuTampil, 0, kartuPerLembar))
		}
		k := &lembar[len(lembar)-1]
		*k = append(*k, kartuTampil{Sekolah: sekolah, Nama: s.Nama, NIS: s.NIS, Kelas: s.NamaKelas, PIN: s.PIN, Alamat: alamat})
	}
	return lembar
}

func renderKartu(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataKartu) {
	data.Layout = Layout{
		Judul:  "Cetak kartu login",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/siswa"),
		Remah:  remahStaf("/admin", Remah{Label: "Siswa", Href: "/admin/siswa"}, Remah{Label: "Kartu login"}),
	}
	if err := d.Renderer.Render(w, status, "kartu", data); err != nil && d.Log != nil {
		d.Log.Error("render kartu login", "err", err)
	}
}

func tanganiKartuKonfirmasi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Kelas == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		kelasParam, adaKelas := r.URL.Query()["kelas"]
		if !adaKelas || len(kelasParam) == 0 || kelasParam[0] == "" {
			daftar, err := d.Kelas.DaftarKelas(r.Context())
			if err != nil {
				if d.Log != nil {
					d.Log.Error("daftar kelas kartu", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			keadaan := &dataKartu{Keadaan: "pilih", DaftarKelas: daftar}
			renderKartu(w, d, pelaku, http.StatusOK, keadaan)
			return
		}
		id, ok := parseIDKelas(kelasParam[0])
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		k, err := d.Kelas.AmbilKelas(r.Context(), id)
		if errors.Is(err, master.ErrKelasTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ambil kelas kartu", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderKartu(w, d, pelaku, http.StatusOK, &dataKartu{Keadaan: "konfirmasi", KelasID: k.ID, NamaKelas: k.Nama})
	}
}

func tanganiKartuCetak(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Kartu == nil || d.Kelas == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		id, ok := parseIDKelas(r.FormValue("kelas_id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		hasil, err := d.Kartu.BangkitkanPINKelas(r.Context(), pelaku.ID, id)
		if err != nil {
			data := dataKartu{Keadaan: "konfirmasi", KelasID: id}
			if k, errK := d.Kelas.AmbilKelas(r.Context(), id); errK == nil {
				data.NamaKelas = k.Nama
			}
			switch {
			case errors.Is(err, master.ErrKelasTidakAda):
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			case errors.Is(err, master.ErrPINKelasSedangUjian):
				data.Galat = "Ada siswa kelas ini yang sedang ujian. Tunggu sampai selesai, lalu cetak ulang."
				renderKartu(w, d, pelaku, http.StatusConflict, &data)
			case errors.Is(err, master.ErrKelasTanpaSiswa):
				data.Galat = "Kelas ini belum punya siswa aktif."
				renderKartu(w, d, pelaku, http.StatusBadRequest, &data)
			default:
				if d.Log != nil {
					d.Log.Error("cetak ulang kartu kelas", "kelas_id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
			}
			return
		}
		if d.Pembatas != nil {
			for _, s := range hasil {
				d.Pembatas.BukaSiswa(s.NIS)
			}
		}

		w.Header().Set("Cache-Control", "no-store")
		renderKartu(w, d, pelaku, http.StatusOK, &dataKartu{
			Keadaan:   "lembar",
			KelasID:   id,
			NamaKelas: namaKelasPertama(hasil),
			Total:     len(hasil),
			Lembar:    susunLembar(d.Sekolah.Nama(), r.Host, hasil),
		})
	}
}

func namaKelasPertama(s []master.SiswaTerimpor) string {
	if len(s) == 0 {
		return ""
	}
	return s[0].NamaKelas
}
