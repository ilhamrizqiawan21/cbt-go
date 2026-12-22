package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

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
	// Dialog yang dibuka ulang sesudah galat: UbahID 0 = tambah admin.
	DialogBuka    bool
	UbahID        uint64
	FormNama      string
	FormUsername  string
	GalatNama     string
	GalatUsername string
	GalatUmum     string
}

// isiGalatAdmin memetakan galat domain ke pesan formulir; false = bukan galat isian.
func isiGalatAdmin(data *dataAkunAdmin, aksi string, id uint64, form url.Values, err error) (int, bool) {
	if aksi == "buat" || aksi == "ubah" {
		data.DialogBuka, data.UbahID = true, id
		data.FormNama, data.FormUsername = form.Get("nama"), form.Get("username")
	}
	switch {
	case errors.Is(err, master.ErrUsernameDipakai):
		data.GalatUsername = "Nama pengguna sudah dipakai."
		return http.StatusConflict, true
	case errors.Is(err, master.ErrAdminTerakhir):
		data.GalatUmum = "Ini admin aktif terakhir, jadi tidak bisa dinonaktifkan. Aktifkan atau buat admin lain dulu."
		return http.StatusConflict, true
	case errors.Is(err, master.ErrAdminDiriSendiri):
		data.GalatUmum = "Aksi ini tidak bisa dipakai untuk akun Anda sendiri. Ganti sandi sendiri lewat menu Ganti sandi."
		return http.StatusConflict, true
	case errors.Is(err, master.ErrInputAdmin) && data.DialogBuka:
		if !master.UsernameSah(data.FormUsername) {
			data.GalatUsername = "Nama pengguna 3-64 karakter: huruf kecil, angka, titik, garis bawah, atau tanda hubung."
		} else {
			data.GalatNama = fmt.Sprintf("Nama wajib diisi, maksimal %d karakter.", master.MaksRuneNamaGuru)
		}
		return http.StatusBadRequest, true
	}
	return 0, false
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
		status := http.StatusOK
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
			if err := r.ParseForm(); err != nil {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			var err error
			var id uint64
			aksi := r.PostForm.Get("aksi")
			if aksi == "buat" {
				_, data.Sandi, err = l.BuatAdmin(r.Context(), p.ID, master.MasukanAdmin{
					Username: r.PostForm.Get("username"), Nama: r.PostForm.Get("nama"),
				})
			} else {
				var sah bool
				id, sah = parseIDKelas(r.PostForm.Get("admin_id"))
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
				kode, dikenal := isiGalatAdmin(&data, aksi, id, r.PostForm, err)
				if !dikenal {
					jawabGalatEssay(w, d, err, "ubah akun admin")
					return
				}
				status = kode
			} else if data.Sandi == "" {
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
		if err := d.Renderer.Render(w, status, "akun-admin", data); err != nil && d.Log != nil {
			d.Log.Error("render akun admin", "err", err)
		}
	}
}
