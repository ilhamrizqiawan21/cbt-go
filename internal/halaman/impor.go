package halaman

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

const maksPratinjauTampil = 100

const galatImporKedaluwarsa = "Pratinjau sudah kedaluwarsa atau sudah dipakai. Unggah file lagi."

type barisPratinjauTampil struct {
	Nomor     int
	NIS       string
	Nama      string
	NamaKelas string
}

type barisHasilImpor struct {
	Nomor     int
	NIS       string
	Nama      string
	NamaKelas string
}

type dataImpor struct {
	Layout
	Keadaan        string // "unggah" | "pratinjau" | "hasil"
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
	TotalSimpan    int
	PerKelas       []ringkasKelasImpor
}

type ringkasKelasImpor struct {
	Nama   string
	Jumlah int
}

// ringkasPerKelas menghitung siswa tersimpan per kelas, berurut menurut nama kelas.
func ringkasPerKelas(hasil []barisHasilImpor) []ringkasKelasImpor {
	hitung := map[string]int{}
	for _, h := range hasil {
		hitung[h.NamaKelas]++
	}
	out := make([]ringkasKelasImpor, 0, len(hitung))
	for nama, n := range hitung {
		out = append(out, ringkasKelasImpor{Nama: nama, Jumlah: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nama < out[j].Nama })
	return out
}

func tanganiImporUnggah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if r.URL.Query().Get("pesan") != "impor-kedaluwarsa" {
			http.Redirect(w, r, "/admin/siswa?impor=1#impor", http.StatusSeeOther)
			return
		}
		data := &dataImpor{Keadaan: "unggah", GalatUnggah: galatImporKedaluwarsa}
		renderHalamanImpor(w, d, pelaku, http.StatusOK, data)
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

type unggahanImpor struct {
	isi    []byte
	nama   string
	format master.FormatImpor
}

// bacaUnggahanImpor membaca field "berkas" (.csv/.xlsx, maksimal MaksUkuranImpor). Bila gagal,
// pesan berisi teks untuk pengguna dan status HTTP-nya.
func bacaUnggahanImpor(w http.ResponseWriter, r *http.Request) (u unggahanImpor, status int, pesan string) {
	const terlaluBesar, takTerbaca, pilih = "File lebih dari 5 MB.", "File tidak bisa dibaca.", "Pilih file .csv atau .xlsx."
	galatBaca := func(err error) (unggahanImpor, int, string) {
		var maks *http.MaxBytesError
		if errors.As(err, &maks) {
			return unggahanImpor{}, http.StatusRequestEntityTooLarge, terlaluBesar
		}
		return unggahanImpor{}, http.StatusBadRequest, takTerbaca
	}
	r.Body = http.MaxBytesReader(w, r.Body, master.MaksUkuranImpor+(1<<20))
	if err := r.ParseMultipartForm(master.MaksUkuranImpor); err != nil {
		return galatBaca(err)
	}
	file, hdr, err := r.FormFile("berkas")
	if err != nil {
		return u, http.StatusBadRequest, pilih
	}
	defer file.Close()
	u.nama = filepath.Base(hdr.Filename)
	switch strings.ToLower(filepath.Ext(hdr.Filename)) {
	case ".csv":
		u.format = master.FormatCSV
	case ".xlsx":
		u.format = master.FormatXLSX
	default:
		return u, http.StatusBadRequest, pilih
	}
	if u.isi, err = io.ReadAll(io.LimitReader(file, master.MaksUkuranImpor+1)); err != nil {
		return galatBaca(err)
	}
	if len(u.isi) > master.MaksUkuranImpor {
		return u, http.StatusRequestEntityTooLarge, terlaluBesar
	}
	return u, http.StatusOK, ""
}

// rincianFileImpor mengambil penjelasan sesudah awalan ErrFileImpor.
func rincianFileImpor(err error) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(err.Error(), master.ErrFileImpor.Error()), ":"))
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

		unggahan, status, pesan := bacaUnggahanImpor(w, r)
		if pesan != "" {
			renderGalatUnggahImpor(w, d, pelaku, status, pesan, "")
			return
		}
		format := unggahan.format

		baris, err := master.BacaImpor(bytes.NewReader(unggahan.isi), format)
		if err != nil {
			if errors.Is(err, master.ErrFileImpor) {
				if d.Log != nil {
					d.Log.Warn("file impor tidak sah", "nama", unggahan.nama, "err", err)
				}
				renderGalatUnggahImpor(w, d, pelaku, http.StatusBadRequest, "File tidak bisa dibaca.", rincianFileImpor(err))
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
			NamaFile:    unggahan.nama,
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
			http.Redirect(w, r, "/admin/siswa/impor?pesan=impor-kedaluwarsa", http.StatusSeeOther)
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
			}
		}
		data := dataImpor{
			Keadaan:     "hasil",
			Hasil:       hasil,
			TotalSimpan: len(terimpor),
			PerKelas:    ringkasPerKelas(hasil),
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
		out[i] = barisPratinjauTampil{
			Nomor:     i + 1,
			NIS:       s.NIS,
			Nama:      s.Nama,
			NamaKelas: s.NamaKelas,
		}
	}
	return out, sisa
}

func renderHalamanImpor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataImpor) {
	data.Layout = Layout{
		Judul:  "Impor siswa",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/siswa"),
		Remah:  remahStaf("/admin", Remah{Label: "Siswa", Href: "/admin/siswa"}, Remah{Label: "Impor siswa"}),
	}
	if err := d.Renderer.Render(w, status, "impor", data); err != nil && d.Log != nil {
		d.Log.Error("render impor siswa", "err", err)
	}
}
