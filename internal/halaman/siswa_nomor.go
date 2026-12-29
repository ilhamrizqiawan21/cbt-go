package halaman

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// pengisiNomor dipenuhi *master.Layanan: isi nomor peserta massal lewat unduh lalu unggah
// (MS-10). Didapat dari Deps.Siswa lewat type assertion; tanpa itu rutenya tidak dipasang.
type pengisiNomor interface {
	TulisDaftarTanpaNomor(ctx context.Context, w io.Writer, f master.FormatImpor) error
	PratinjauIsiNomor(ctx context.Context, baris []master.BarisIsiNomor) (master.HasilIsiNomor, error)
	SimpanIsiNomor(ctx context.Context, pelakuID uint64, isi map[uint64]string) (int, error)
}

const awalanFieldNomor = "nomor_"

type dataSiswaNomor struct {
	Layout
	Keadaan       string // "unggah" | "pratinjau"
	GalatUnggah   string
	GalatRincian  string
	NamaFile      string
	Hasil         master.HasilIsiNomor
	Tampil        []master.PerubahanNomor // maks maksPerubahanTampil
	SisaPerubahan int
	FieldNomor    string
}

func renderSiswaNomor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataSiswaNomor) {
	w.Header().Set("Cache-Control", "no-store")
	data.FieldNomor = awalanFieldNomor
	data.Layout = Layout{
		Judul:  "Isi nomor peserta",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/siswa"),
		Remah:  remahStaf("/admin", Remah{Label: "Siswa", Href: "/admin/siswa"}, Remah{Label: "Isi nomor peserta"}),
	}
	if err := d.Renderer.Render(w, status, "siswa-nomor", data); err != nil {
		logGalat(d, "render isi nomor peserta", "err", err)
	}
}

func tanganiSiswaNomorUnggah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		data := dataSiswaNomor{Keadaan: "unggah"}
		if r.URL.Query().Get("pesan") == "pratinjau-berubah" {
			data.GalatUnggah = "Data siswa berubah sejak pratinjau. Tidak ada nomor yang disimpan."
			data.GalatRincian = "Unduh daftar terbaru atau unggah ulang file Anda untuk memeriksa lagi."
		}
		renderSiswaNomor(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiSiswaNomorDaftar(d Deps, pn pengisiNomor, f master.FormatImpor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := pn.TulisDaftarTanpaNomor(r.Context(), &buf, f); err != nil {
			logGalat(d, "tulis daftar tanpa nomor", "format", f, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if f == master.FormatXLSX {
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		} else {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="siswa-tanpa-nomor.%s"`, f))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}

func tanganiSiswaNomorPratinjau(d Deps, pn pengisiNomor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		galatUnggah := func(status int, pesan, rincian string) {
			renderSiswaNomor(w, d, pelaku, status, &dataSiswaNomor{Keadaan: "unggah", GalatUnggah: pesan, GalatRincian: rincian})
		}
		batasMB := master.MaksUkuranImpor >> 20
		r.Body = http.MaxBytesReader(w, r.Body, master.MaksUkuranImpor+(1<<20))
		if err := r.ParseMultipartForm(master.MaksUkuranImpor); err != nil {
			var maks *http.MaxBytesError
			if errors.As(err, &maks) {
				galatUnggah(http.StatusRequestEntityTooLarge, fmt.Sprintf("File lebih dari %d MB.", batasMB), "")
				return
			}
			galatUnggah(http.StatusBadRequest, "File tidak bisa dibaca.", "")
			return
		}
		file, hdr, err := r.FormFile("berkas")
		if err != nil {
			galatUnggah(http.StatusBadRequest, "Pilih file .xlsx atau .csv.", "")
			return
		}
		defer file.Close()
		var format master.FormatImpor
		switch strings.ToLower(filepath.Ext(hdr.Filename)) {
		case ".csv":
			format = master.FormatCSV
		case ".xlsx":
			format = master.FormatXLSX
		default:
			galatUnggah(http.StatusBadRequest, "Pilih file .xlsx atau .csv.", "")
			return
		}
		baris, err := master.BacaIsiNomor(file, format)
		if err != nil {
			if errors.Is(err, master.ErrFileImpor) {
				rincian := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(err.Error(), master.ErrFileImpor.Error()), ":"))
				galatUnggah(http.StatusBadRequest, "File tidak bisa dibaca.", rincian)
				return
			}
			logGalat(d, "baca file isi nomor", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		hasil, err := pn.PratinjauIsiNomor(r.Context(), baris)
		if err != nil {
			if errors.Is(err, master.ErrFileImpor) {
				galatUnggah(http.StatusBadRequest, "File tidak bisa dibaca.", fmt.Sprintf("Maksimal %d baris.", master.MaksBarisImpor))
				return
			}
			logGalat(d, "pratinjau isi nomor", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		data := dataSiswaNomor{Keadaan: "pratinjau", NamaFile: filepath.Base(hdr.Filename), Hasil: hasil, Tampil: hasil.Perubahan}
		if len(data.Tampil) > maksPerubahanTampil {
			data.SisaPerubahan = len(data.Tampil) - maksPerubahanTampil
			data.Tampil = data.Tampil[:maksPerubahanTampil]
		}
		renderSiswaNomor(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiSiswaNomorSimpan(d Deps, pn pengisiNomor) http.HandlerFunc {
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
		isi := map[uint64]string{}
		for nama, nilai := range r.PostForm {
			idTeks, ada := strings.CutPrefix(nama, awalanFieldNomor)
			if !ada {
				continue
			}
			id, err := strconv.ParseUint(idTeks, 10, 64)
			if err != nil || id == 0 || len(nilai) != 1 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			isi[id] = nilai[0]
		}
		if len(isi) == 0 {
			http.Redirect(w, r, "/admin/siswa/nomor", http.StatusSeeOther)
			return
		}
		if _, err := pn.SimpanIsiNomor(r.Context(), pelaku.ID, isi); err != nil {
			switch {
			case errors.Is(err, master.ErrIsiNomorBerubah):
				http.Redirect(w, r, "/admin/siswa/nomor?pesan=pratinjau-berubah", http.StatusSeeOther)
			case errors.Is(err, master.ErrInputSiswa):
				d.Renderer.Galat(w, http.StatusBadRequest)
			default:
				logGalat(d, "simpan isi nomor", "jumlah", len(isi), "err", err)
				d.Renderer.Galat(w, http.StatusInternalServerError)
			}
			return
		}
		http.Redirect(w, r, "/admin/siswa?pesan=nomor-terisi", http.StatusSeeOther)
	}
}
