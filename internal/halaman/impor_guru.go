package halaman

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// pengimporGuru adalah bagian master.Layanan untuk impor akun guru (G-137).
type pengimporGuru interface {
	PratinjauImporGuru(context.Context, []master.BarisImporGuru) (master.HasilImporGuru, error)
	SimpanImporGuru(context.Context, uint64, []master.BarisImporGuru, master.FormatImpor) ([]master.GuruTerimpor, master.HasilImporGuru, error)
}

type dataImporGuru struct {
	Layout
	Keadaan      string // "unggah" | "pratinjau" | "hasil"
	MaksBaris    int
	GalatUnggah  string
	GalatRincian string
	NamaFile     string
	JumlahValid  int
	GalatBaris   []master.GalatBaris
	Token        string
	Baris        []master.BarisImporGuru
	Hasil        []master.GuruTerimpor
}

func renderImporGuru(w http.ResponseWriter, r *http.Request, d Deps, status int, data dataImporGuru) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	data.MaksBaris = master.MaksBarisImporGuru
	data.Layout = Layout{Judul: "Impor guru", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/guru"),
		Remah: remahStaf("/admin", Remah{Label: "Guru", Href: "/admin/guru"}, Remah{Label: "Impor guru"})}
	w.Header().Set("Cache-Control", "no-store") // halaman hasil memuat kata sandi awal
	if err := d.Renderer.Render(w, status, "impor-guru", data); err != nil {
		logGalat(d, "render impor guru", "err", err)
	}
}

func tanganiGuruImporUnggah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := dataImporGuru{Keadaan: "unggah"}
		if r.URL.Query().Get("pesan") == "impor-kedaluwarsa" {
			data.GalatUnggah = galatImporKedaluwarsa
		}
		renderImporGuru(w, r, d, http.StatusOK, data)
	}
}

func tanganiGuruImporTemplate(d Deps, format master.FormatImpor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := master.TulisTemplateImporGuru(&buf, format); err != nil {
			logGalat(d, "tulis template impor guru", "format", format, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		jenis := "text/csv; charset=utf-8"
		if format == master.FormatXLSX {
			jenis = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		}
		w.Header().Set("Content-Type", jenis)
		w.Header().Set("Content-Disposition", `attachment; filename="template-impor-guru.`+string(format)+`"`)
		_, _ = w.Write(buf.Bytes())
	}
}

func tanganiGuruImporPratinjau(d Deps, impor pengimporGuru, simpan *pratinjauMemori[master.BarisImporGuru]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		u, status, pesan := bacaUnggahanImpor(w, r)
		if pesan != "" {
			renderImporGuru(w, r, d, status, dataImporGuru{Keadaan: "unggah", GalatUnggah: pesan})
			return
		}
		baris, err := master.BacaImporGuru(bytes.NewReader(u.isi), u.format)
		if errors.Is(err, master.ErrFileImpor) {
			renderImporGuru(w, r, d, http.StatusBadRequest, dataImporGuru{Keadaan: "unggah", GalatUnggah: "File tidak bisa dibaca.", GalatRincian: rincianFileImpor(err)})
			return
		}
		if err != nil {
			logGalat(d, "baca file impor guru", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if len(baris) == 0 {
			renderImporGuru(w, r, d, http.StatusBadRequest, dataImporGuru{Keadaan: "unggah", GalatUnggah: "File belum berisi data guru. Isi mulai baris 2."})
			return
		}
		hasil, err := impor.PratinjauImporGuru(r.Context(), baris)
		if err != nil {
			logGalat(d, "pratinjau impor guru", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		data := dataImporGuru{Keadaan: "pratinjau", NamaFile: u.nama, JumlahValid: len(hasil.Valid), GalatBaris: hasil.Galat}
		if len(hasil.Galat) == 0 {
			if data.Token, err = simpan.Taruh(pelaku.ID, u.format, baris); err != nil {
				logGalat(d, "simpan pratinjau impor guru", "err", err)
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.Baris = hasil.Valid
		}
		renderImporGuru(w, r, d, http.StatusOK, data)
	}
}

func tanganiGuruImporSimpan(d Deps, impor pengimporGuru, simpan *pratinjauMemori[master.BarisImporGuru]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		format, baris, ok := simpan.Ambil(pelaku.ID, strings.TrimSpace(r.PostFormValue("token")))
		if !ok {
			http.Redirect(w, r, "/admin/guru/impor?pesan=impor-kedaluwarsa", http.StatusSeeOther)
			return
		}
		terimpor, hasil, err := impor.SimpanImporGuru(r.Context(), pelaku.ID, baris, format)
		switch {
		case err == nil:
			renderImporGuru(w, r, d, http.StatusOK, dataImporGuru{Keadaan: "hasil", Hasil: terimpor})
		case errors.Is(err, master.ErrImporBerGalat):
			renderImporGuru(w, r, d, http.StatusConflict, dataImporGuru{Keadaan: "pratinjau", JumlahValid: len(hasil.Valid), GalatBaris: hasil.Galat})
		case errors.Is(err, master.ErrUsernameDipakai):
			renderImporGuru(w, r, d, http.StatusConflict, dataImporGuru{Keadaan: "unggah", GalatUnggah: "Ada username yang baru saja dipakai akun lain. Tidak ada yang disimpan; unggah ulang file untuk melihat barisnya."})
		default:
			logGalat(d, "simpan impor guru", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
	}
}
