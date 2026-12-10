package halaman

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

const maksPratinjauTampil = 100

var pesanImporMap = map[string]string{
	"pratinjau-kedaluwarsa": "Pratinjau sudah kedaluwarsa atau sudah dipakai. Unggah file lagi.",
}

type barisPratinjauTampil struct {
	Nomor     int
	NIS       string
	Nama      string
	NamaKelas string
	PINTeks   string
}

type barisHasilImpor struct {
	Nomor     int
	NIS       string
	Nama      string
	NamaKelas string
	PIN       string
}

type dataImpor struct {
	Layout
	Keadaan        string // "unggah" | "pratinjau" | "hasil"
	TanpaKelas     bool
	GalatUnggah    string
	GalatRincian   string
	NamaFile       string
	JumlahValid    int
	JumlahGalat    int
	GalatBaris     []master.GalatBaris
	BarisPratinjau []barisPratinjauTampil
	SisaBaris      int
	Token          string
	Hasil          []barisHasilImpor
	Lembar         [][]kartuTampil
	TotalSimpan    int
}

func tanganiImporUnggah(d Deps) http.HandlerFunc {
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
		daftarKelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas impor", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataImpor{
			Keadaan:     "unggah",
			TanpaKelas:  len(daftarKelas) == 0,
			GalatUnggah: pesanImporMap[r.URL.Query().Get("pesan")],
		}
		renderHalamanImpor(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiImporTemplate(d Deps, format master.FormatImpor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.PelakuDari(r.Context()); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		var buf bytes.Buffer
		if err := master.TulisTemplateImpor(&buf, format); err != nil {
			if d.Log != nil {
				d.Log.Error("tulis template impor", "format", format, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		if format == master.FormatXLSX {
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			w.Header().Set("Content-Disposition", `attachment; filename="template-impor-siswa.xlsx"`)
		} else {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="template-impor-siswa.csv"`)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}

func tanganiImporPratinjau(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Impor == nil || d.Pratinjau == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, master.MaksUkuranImpor+(1<<20))
		if err := r.ParseMultipartForm(master.MaksUkuranImpor); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				renderGalatUnggahImpor(w, d, pelaku, http.StatusRequestEntityTooLarge, "File lebih dari 5 MB.", "")
				return
			}
			renderGalatUnggahImpor(w, d, pelaku, http.StatusBadRequest, "File tidak bisa dibaca.", "")
			return
		}

		file, hdr, err := r.FormFile("berkas")
		if err != nil {
			renderGalatUnggahImpor(w, d, pelaku, http.StatusBadRequest, "Pilih file .csv atau .xlsx.", "")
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
			renderGalatUnggahImpor(w, d, pelaku, http.StatusBadRequest, "Pilih file .csv atau .xlsx.", "")
			return
		}

		isi, err := io.ReadAll(io.LimitReader(file, master.MaksUkuranImpor+1))
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				renderGalatUnggahImpor(w, d, pelaku, http.StatusRequestEntityTooLarge, "File lebih dari 5 MB.", "")
				return
			}
			if d.Log != nil {
				d.Log.Error("baca unggahan impor", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if len(isi) > master.MaksUkuranImpor {
			renderGalatUnggahImpor(w, d, pelaku, http.StatusRequestEntityTooLarge, "File lebih dari 5 MB.", "")
			return
		}

		baris, err := master.BacaImpor(bytes.NewReader(isi), format)
		if err != nil {
			if errors.Is(err, master.ErrFileImpor) {
				if d.Log != nil {
					d.Log.Warn("file impor tidak sah", "nama", hdr.Filename, "err", err)
				}
				rincian := strings.TrimPrefix(err.Error(), master.ErrFileImpor.Error())
				rincian = strings.TrimSpace(strings.TrimPrefix(rincian, ":"))
				renderGalatUnggahImpor(w, d, pelaku, http.StatusBadRequest, "File tidak bisa dibaca.", rincian)
				return
			}
			if d.Log != nil {
				d.Log.Error("parse file impor", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		hasil, err := d.Impor.PratinjauImpor(r.Context(), baris)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("pratinjau impor", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataImpor{
			Keadaan:     "pratinjau",
			NamaFile:    filepath.Base(hdr.Filename),
			JumlahValid: len(hasil.Valid),
			JumlahGalat: len(hasil.Galat),
			GalatBaris:  urutGalatBaris(hasil.Galat),
		}

		if len(hasil.Galat) == 0 {
			tok, err := d.Pratinjau.Taruh(pelaku.ID, format, baris)
			if err != nil {
				if d.Log != nil {
					d.Log.Error("simpan token pratinjau", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.Token = tok
			data.BarisPratinjau, data.SisaBaris = buatBarisPratinjauTampil(hasil.Valid)
		}

		renderHalamanImpor(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiImporSimpan(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Impor == nil || d.Pratinjau == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		token := strings.TrimSpace(r.FormValue("token"))
		format, baris, ok := d.Pratinjau.Ambil(pelaku.ID, token)
		if !ok {
			http.Redirect(w, r, "/admin/siswa/impor?pesan=pratinjau-kedaluwarsa", http.StatusSeeOther)
			return
		}

		terimpor, hasilErr, err := d.Impor.SimpanImpor(r.Context(), pelaku.ID, baris, format)
		if err != nil {
			if errors.Is(err, master.ErrImporBerGalat) {
				data := dataImpor{
					Keadaan:     "pratinjau",
					JumlahValid: len(hasilErr.Valid),
					JumlahGalat: len(hasilErr.Galat),
					GalatBaris:  urutGalatBaris(hasilErr.Galat),
				}
				renderHalamanImpor(w, d, pelaku, http.StatusConflict, &data)
				return
			}
			if d.Log != nil {
				d.Log.Error("simpan impor siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		hasil := make([]barisHasilImpor, len(terimpor))
		for i, s := range terimpor {
			hasil[i] = barisHasilImpor{
				Nomor:     i + 1,
				NIS:       s.NIS,
				Nama:      s.Nama,
				NamaKelas: s.NamaKelas,
				PIN:       s.PIN,
			}
		}
		data := dataImpor{
			Keadaan:     "hasil",
			Hasil:       hasil,
			Lembar:      susunLembar(d.Sekolah.Nama(), r.Host, terimpor),
			TotalSimpan: len(terimpor),
		}
		renderHalamanImpor(w, d, pelaku, http.StatusOK, &data)
	}
}

func renderGalatUnggahImpor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, pesan, rincian string) {
	data := dataImpor{
		Keadaan:      "unggah",
		GalatUnggah:  pesan,
		GalatRincian: rincian,
	}
	renderHalamanImpor(w, d, pelaku, status, &data)
}

func urutGalatBaris(src []master.GalatBaris) []master.GalatBaris {
	if len(src) == 0 {
		return nil
	}
	out := make([]master.GalatBaris, len(src))
	copy(out, src)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Baris < out[j].Baris
	})
	return out
}

func buatBarisPratinjauTampil(valid []master.SiswaImpor) ([]barisPratinjauTampil, int) {
	batas := len(valid)
	sisa := 0
	if batas > maksPratinjauTampil {
		sisa = batas - maksPratinjauTampil
		batas = maksPratinjauTampil
	}
	out := make([]barisPratinjauTampil, batas)
	for i := 0; i < batas; i++ {
		s := valid[i]
		pinTeks := "Dibuat otomatis"
		if s.PIN != "" {
			pinTeks = "Dari file"
		}
		out[i] = barisPratinjauTampil{
			Nomor:     i + 1,
			NIS:       s.NIS,
			Nama:      s.Nama,
			NamaKelas: s.NamaKelas,
			PINTeks:   pinTeks,
		}
	}
	return out, sisa
}

func renderHalamanImpor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataImpor) {
	data.Layout = Layout{
		Judul:  "Impor siswa",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/siswa/impor"),
		Remah: []Remah{
			{Label: "Data master", Grup: true},
			{Label: "Siswa", Href: "/admin/siswa"},
			{Label: fmt.Sprintf("Impor")},
		},
	}
	if err := d.Renderer.Render(w, status, "impor", data); err != nil && d.Log != nil {
		d.Log.Error("render impor siswa", "err", err)
	}
}
