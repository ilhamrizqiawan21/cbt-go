package halaman

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/ujian"
)

const maksPerubahanTampil = 100

type dataNilaiEssayImpor struct {
	Layout
	dataTabUjian
	Awal           string
	UjianID        uint64
	Keadaan        string // "unggah" | "pratinjau"
	GalatUnggah    string
	GalatRincian   string
	NamaFile       string
	Galat          []penilaian.GalatImporEssay
	Perubahan      []penilaian.PerubahanEssay // semua, untuk field tersembunyi
	Tampil         []penilaian.PerubahanEssay // maks maksPerubahanTampil
	SisaPerubahan  int
	TanpaPerubahan int
}

func renderNilaiEssayImpor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataNilaiEssayImpor) {
	w.Header().Set("Cache-Control", "no-store")
	data.Awal = awal
	u := data.Ujian
	if u.ID == 0 {
		u = ujian.Ujian{ID: data.UjianID}
	}
	if tab, err := muatTabUjian(context.Background(), d, pelaku, awal, u, "Nilai essay", ""); err == nil {
		data.dataTabUjian = tab
		data.UjianID = data.Ujian.ID
	} else if d.Log != nil {
		d.Log.Error("muat tab impor nilai essay", "err", err)
	}
	menuEssay, indukEssay := indukHub(awal, "essay")
	data.Layout = Layout{
		Judul:  "Impor nilai essay",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, menuEssay),
		Remah:  remahStaf(awal, indukEssay, Remah{Label: data.dataTabUjian.Ujian.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, data.UjianID)}, Remah{Label: "Nilai essay", Href: fmt.Sprintf("%s/ujian/%d/nilai-essay", awal, data.UjianID)}, Remah{Label: "Impor"}),
	}
	if err := d.Renderer.Render(w, status, "nilai-essay-impor", data); err != nil && d.Log != nil {
		d.Log.Error("render impor nilai essay", "err", err)
	}
}

func tanganiNilaiEssayImporUnggah(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.Essay == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		papan, err := d.Essay.Papan(r.Context(), pelaku, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat papan impor nilai essay")
			return
		}
		_ = papan
		renderNilaiEssayImpor(w, d, pelaku, awal, http.StatusOK, &dataNilaiEssayImpor{UjianID: id, Keadaan: "unggah"})
	}
}

func tanganiNilaiEssayTemplate(d Deps, format penilaian.FormatImporEssay) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.Essay == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		papan, err := d.Essay.Papan(r.Context(), pelaku, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat papan template nilai essay")
			return
		}
		var buf bytes.Buffer
		if err := penilaian.TulisTemplateEssay(&buf, format, papan); err != nil {
			if d.Log != nil {
				d.Log.Error("tulis template nilai essay", "format", format, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if format == penilaian.FormatImporXLSX {
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		} else {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="template-nilai-essay-%d.%s"`, id, format))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}

func tanganiNilaiEssayImporPratinjau(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.Essay == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		galatUnggah := func(status int, pesan, rincian string) {
			renderNilaiEssayImpor(w, d, pelaku, awal, status, &dataNilaiEssayImpor{UjianID: id, Keadaan: "unggah", GalatUnggah: pesan, GalatRincian: rincian})
		}
		r.Body = http.MaxBytesReader(w, r.Body, penilaian.MaksUkuranImporEssay+(1<<20))
		if err := r.ParseMultipartForm(penilaian.MaksUkuranImporEssay); err != nil {
			var maks *http.MaxBytesError
			if errors.As(err, &maks) {
				galatUnggah(http.StatusRequestEntityTooLarge, "File lebih dari 2 MB.", "")
				return
			}
			galatUnggah(http.StatusBadRequest, "File tidak bisa dibaca.", "")
			return
		}
		file, hdr, err := r.FormFile("berkas")
		if err != nil {
			galatUnggah(http.StatusBadRequest, "Pilih file .csv atau .xlsx.", "")
			return
		}
		defer file.Close()
		var format penilaian.FormatImporEssay
		switch strings.ToLower(filepath.Ext(hdr.Filename)) {
		case ".csv":
			format = penilaian.FormatImporCSV
		case ".xlsx":
			format = penilaian.FormatImporXLSX
		default:
			galatUnggah(http.StatusBadRequest, "Pilih file .csv atau .xlsx.", "")
			return
		}
		isi, err := io.ReadAll(io.LimitReader(file, penilaian.MaksUkuranImporEssay+1))
		if err != nil || len(isi) > penilaian.MaksUkuranImporEssay {
			galatUnggah(http.StatusRequestEntityTooLarge, "File lebih dari 2 MB.", "")
			return
		}
		baris, err := penilaian.BacaImporEssay(bytes.NewReader(isi), format)
		if err != nil {
			if errors.Is(err, penilaian.ErrFileImporEssay) {
				rincian := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(err.Error(), penilaian.ErrFileImporEssay.Error()), ":"))
				galatUnggah(http.StatusBadRequest, "File tidak bisa dibaca.", rincian)
				return
			}
			if d.Log != nil {
				d.Log.Error("baca impor nilai essay", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		hasil, err := d.Essay.PratinjauImpor(r.Context(), pelaku, id, baris)
		if err != nil {
			jawabGalatEssay(w, d, err, "pratinjau impor nilai essay")
			return
		}
		data := dataNilaiEssayImpor{
			UjianID: id, Keadaan: "pratinjau", NamaFile: filepath.Base(hdr.Filename),
			Galat: hasil.Galat, Perubahan: hasil.Perubahan, TanpaPerubahan: hasil.TanpaPerubahan,
		}
		data.Tampil = hasil.Perubahan
		if len(data.Tampil) > maksPerubahanTampil {
			data.SisaPerubahan = len(data.Tampil) - maksPerubahanTampil
			data.Tampil = data.Tampil[:maksPerubahanTampil]
		}
		renderNilaiEssayImpor(w, d, pelaku, awal, http.StatusOK, &data)
	}
}
