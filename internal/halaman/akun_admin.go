package halaman

import (
	"context"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

type pengelolaAdmin interface {
	DaftarAdmin(context.Context) ([]master.Admin, error)
	BuatAdmin(context.Context, uint64, master.MasukanAdmin) (master.Admin, string, error)
	UbahAdmin(context.Context, uint64, uint64, master.MasukanAdmin) error
	AturAktifAdmin(context.Context, uint64, uint64, bool) error
	ResetSandiAdmin(context.Context, uint64, uint64) (string, error)
}

type dataAkunAdmin struct {
	Layout
	Daftar []master.Admin
	Sandi  string
	Pesan  string
}

func tanganiAkunAdmin(d Deps, l pengelolaAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		data := dataAkunAdmin{Layout: Layout{Judul: "Akun admin", Pelaku: p, Menu: MenuUntuk(p.Peran, "/admin/akun"), Remah: remahStaf("/admin", Remah{Label: "Akun admin"})}}
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
			if err := r.ParseForm(); err != nil {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			var err error
			aksi := r.PostForm.Get("aksi")
			if aksi == "buat" {
				_, data.Sandi, err = l.BuatAdmin(r.Context(), p.ID, master.MasukanAdmin{
					Username: r.PostForm.Get("username"), Nama: r.PostForm.Get("nama"),
				})
			} else {
				id, sah := parseIDKelas(r.PostForm.Get("admin_id"))
				if !sah {
					d.Renderer.Galat(w, http.StatusBadRequest)
					return
				}
				switch aksi {
				case "aktif", "nonaktif":
					err = l.AturAktifAdmin(r.Context(), p.ID, id, aksi == "aktif")
				case "ubah":
					err = l.UbahAdmin(r.Context(), p.ID, id, master.MasukanAdmin{Username: r.PostForm.Get("username"), Nama: r.PostForm.Get("nama")})
				case "reset":
					data.Sandi, err = l.ResetSandiAdmin(r.Context(), p.ID, id)
				default:
					err = master.ErrInputAdmin
				}
			}
			if err != nil {
				jawabGalatEssay(w, d, err, "ubah akun admin")
				return
			}
			if data.Sandi == "" {
				http.Redirect(w, r, "/admin/akun?pesan=akun-disimpan", http.StatusSeeOther)
				return
			}
		}
		if r.URL.Query().Get("pesan") == "akun-disimpan" {
			data.Pesan = "Perubahan akun disimpan."
		}
		var err error
		data.Daftar, err = l.DaftarAdmin(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar admin")
			return
		}
		if err := d.Renderer.Render(w, http.StatusOK, "akun-admin", data); err != nil && d.Log != nil {
			d.Log.Error("render akun admin", "err", err)
		}
	}
}
