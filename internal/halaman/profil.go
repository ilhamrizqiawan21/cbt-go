package halaman

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

type dataProfilGuru struct {
	Layout
	Mapel      []master.Mapel
	GalatMapel bool
	Inisial    string
	// Formulir identitas: nama dan NIP/NUPTK/NPK. Form nil bila Deps.Profil kosong.
	BisaUbah     bool
	Nama         string
	NIP          string
	NIPTersimpan string // untuk kartu identitas; NIP bisa berisi isian yang belum lolos validasi
	GalatNama    string
	GalatNIP     string
	GalatUmum    string
	PesanSukses  string
}

// inisialNama mengambil huruf awal paling banyak dua kata pertama nama (untuk avatar).
func inisialNama(nama string) string {
	var hasil []rune
	for _, kata := range strings.Fields(nama) {
		for _, r := range kata {
			if unicode.IsLetter(r) {
				hasil = append(hasil, unicode.ToUpper(r))
				break
			}
		}
		if len(hasil) == 2 {
			break
		}
	}
	if len(hasil) == 0 {
		return "G"
	}
	return string(hasil)
}

// mapelDiampu membaca mapel yang diampu guru beserta KKM-nya; bool true bila gagal dibaca.
func mapelDiampu(ctx context.Context, d Deps, guruID uint64) ([]master.Mapel, bool) {
	if d.Mapel == nil {
		return nil, false
	}
	ids, err := d.Mapel.MapelGuru(ctx, guruID)
	if err == nil {
		var semua []master.Mapel
		if semua, err = d.Mapel.Daftar(ctx); err == nil {
			boleh := make(map[uint64]bool, len(ids))
			for _, id := range ids {
				boleh[id] = true
			}
			var hasil []master.Mapel
			for _, m := range semua {
				if boleh[m.ID] {
					hasil = append(hasil, m)
				}
			}
			return hasil, false
		}
	}
	if d.Log != nil {
		d.Log.Error("mapel guru profil", "err", err)
	}
	return nil, true
}

// tanganiProfilGuru melayani GET/POST /guru/profil: tampilan profil dan ubah nama + NIP/NUPTK/NPK.
func tanganiProfilGuru(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		p, _ := auth.PelakuDari(r.Context())
		data := dataProfilGuru{
			Layout:   Layout{Judul: "Profil", Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path), Remah: remahStaf("/guru", Remah{Label: "Profil"})},
			BisaUbah: d.Profil != nil,
			Nama:     p.Nama,
		}
		status := http.StatusOK
		render := func() {
			data.Inisial = inisialNama(data.Pelaku.Nama)
			data.Mapel, data.GalatMapel = mapelDiampu(r.Context(), d, p.ID)
			if err := d.Renderer.Render(w, status, "profil-guru", &data); err != nil && d.Log != nil {
				d.Log.Error("render profil", "err", err)
			}
		}
		if r.Method == http.MethodGet {
			if data.BisaUbah {
				g, err := d.Profil.AmbilGuru(r.Context(), p.ID)
				if err != nil {
					if d.Log != nil {
						d.Log.Error("ambil profil guru", "err", err)
					}
					d.Renderer.Galat(w, http.StatusInternalServerError)
					return
				}
				data.Nama, data.NIP, data.NIPTersimpan = g.Nama, g.NIP, g.NIP
			}
			if r.URL.Query().Get("pesan") == "disimpan" {
				data.PesanSukses = "Profil diperbarui."
			}
			render()
			return
		}
		if !data.BisaUbah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		if g, err := d.Profil.AmbilGuru(r.Context(), p.ID); err == nil {
			data.NIPTersimpan = g.NIP
		}
		data.Nama = strings.TrimSpace(r.PostForm.Get("nama"))
		data.NIP = strings.Join(strings.Fields(r.PostForm.Get("nip")), " ")
		if n := utf8.RuneCountInString(data.Nama); n < 1 || n > master.MaksRuneNamaGuru {
			data.GalatNama = "Nama wajib diisi, maksimal 150 karakter."
		}
		if _, err := master.NormalisasiNIP(data.NIP); err != nil {
			data.GalatNIP = "Isi 5 sampai 32 karakter: huruf, angka, titik, strip, atau spasi."
		}
		if data.GalatNama != "" || data.GalatNIP != "" {
			status = http.StatusBadRequest
			render()
			return
		}
		if _, err := d.Profil.UbahProfilGuru(r.Context(), p.ID, data.Nama, data.NIP); err != nil {
			if errors.Is(err, master.ErrInputGuru) {
				status = http.StatusBadRequest
				data.GalatUmum = "Data tidak valid. Periksa nama dan nomor identitas."
			} else {
				if d.Log != nil {
					d.Log.Error("ubah profil guru", "err", err)
				}
				status = http.StatusInternalServerError
				data.GalatUmum = "Profil belum tersimpan karena gangguan server. Coba lagi sebentar."
			}
			render()
			return
		}
		http.Redirect(w, r, "/guru/profil?pesan=disimpan", http.StatusSeeOther)
	}
}
