package halaman

import (
	"errors"
	"net/http"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
)

type dataSandi struct {
	Layout
	Kembali, Username, GalatLama, GalatBaru, GalatKonfirmasi, GalatUmum, PesanSukses string
	DialogBuka, Konfirmasi, Hasil                                                    bool
	SandiMentah                                                                      string
}

func tanganiSandi(d Deps, reset bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		p, _ := auth.PelakuDari(r.Context())
		judul, template, path := "Ganti kata sandi", "sandi", "/akun/sandi"
		if reset {
			judul, template, path = "Reset kata sandi admin", "reset-sandi", "/admin/reset-sandi"
		}
		kembali := "/guru"
		if p.Peran == auth.PeranAdmin {
			kembali = "/admin"
		}
		awal := "/guru"
		if p.Peran == auth.PeranAdmin {
			awal = "/admin"
		}
		data := dataSandi{Layout: Layout{Judul: judul, Pelaku: p, Menu: MenuUntuk(p.Peran, path), Remah: remahStaf(awal, Remah{Label: judul})}, Kembali: kembali, DialogBuka: true}
		status := http.StatusOK
		render := func() {
			if err := d.Renderer.Render(w, status, template, &data); err != nil && d.Log != nil {
				d.Log.Error("render sandi", "err", err)
			}
		}
		if r.Method == http.MethodGet {
			if !reset && r.URL.Query().Get("pesan") == "disimpan" {
				data.PesanSukses = "Kata sandi diperbarui. Sesi lain sudah dikeluarkan."
				data.DialogBuka = false
			}
			render()
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		if d.Sandi == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		var err error
		if reset {
			data.Username = strings.TrimSpace(r.PostForm.Get("username"))
			if len(data.Username) < 3 || len(data.Username) > 64 {
				status = http.StatusBadRequest
				data.GalatUmum = "Username admin wajib diisi, 3 sampai 64 karakter."
				render()
				return
			}
			if r.PostForm.Get("konfirmasi") != "1" {
				data.Konfirmasi = true
				data.DialogBuka = false
				render()
				return
			}
			var out auth.SandiAdmin
			out, err = d.Sandi.ResetSandiAdmin(r.Context(), p, data.Username)
			if err == nil {
				if d.Pembatas != nil {
					d.Pembatas.BukaStaf(out.Username)
				}
				data.Username = out.Username
				data.SandiMentah = out.Sandi
				data.Hasil = true
				data.DialogBuka = false
				render()
				return
			}
		} else {
			lama, baru, konfirmasi := r.PostForm.Get("lama"), r.PostForm.Get("baru"), r.PostForm.Get("konfirmasi")
			if lama == "" || len(lama) > auth.MaksPanjangSandi {
				data.GalatLama = "Isi kata sandi lama, maksimal 256 byte."
			}
			if len(baru) < auth.MinPanjangSandi || len(baru) > auth.MaksPanjangSandi {
				data.GalatBaru = "Kata sandi baru harus 8 sampai 256 byte."
			}
			if konfirmasi != baru {
				data.GalatKonfirmasi = "Konfirmasi kata sandi tidak sama."
			}
			if data.GalatLama != "" || data.GalatBaru != "" || data.GalatKonfirmasi != "" {
				status = http.StatusBadRequest
				render()
				return
			}
			err = d.Sandi.GantiSandi(r.Context(), p, lama, baru)
			if err == nil {
				http.Redirect(w, r, "/akun/sandi?pesan=disimpan", http.StatusSeeOther)
				return
			}
		}
		switch {
		case errors.Is(err, auth.ErrSesiKedaluwarsa):
			auth.HapusCookie(w, d.CookieAman)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		case errors.Is(err, galat.ErrTerlarang):
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		case errors.Is(err, auth.ErrKredensialSalah):
			status = http.StatusBadRequest
			data.GalatLama = "Kata sandi lama salah."
		case errors.Is(err, auth.ErrInputSandi):
			status = http.StatusBadRequest
			data.GalatBaru = "Kata sandi baru harus 8 sampai 256 byte."
		case errors.Is(err, auth.ErrSandiBerubah):
			status = http.StatusConflict
			data.GalatUmum = "Kata sandi sudah berubah. Isi ulang dengan kata sandi terbaru."
		case errors.Is(err, auth.ErrAdminTidakAda):
			status = http.StatusNotFound
			data.GalatUmum = "Admin lain tidak ditemukan. Periksa username tujuan."
		default:
			if d.Log != nil {
				d.Log.Error("ubah sandi staf", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		render()
	}
}
