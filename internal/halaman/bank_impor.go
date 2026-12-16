package halaman

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// BS-14: impor butir bank dari XLSX/CSV. Dua langkah: unggah lalu pratinjau, kemudian simpan.
// Hasil bacaan yang sah ditaruh di memori proses (tanpa berkas di disk) dan diikat ke pelaku.

const (
	umurPratinjauBank   = 15 * time.Minute
	maksPratinjauBank   = 100
	maksBarisTampilBank = 100
)

type entriPratinjauBank struct {
	pelakuID uint64
	mapelID  uint64
	format   bank.FormatBerkas
	masukan  []bank.MasukanButir
	dibuat   time.Time
}

// penyimpanPratinjauBank menyimpan hasil unggah satu kali pakai selama umurPratinjauBank.
type penyimpanPratinjauBank struct {
	mu   sync.Mutex
	data map[string]entriPratinjauBank
}

func baruPenyimpanPratinjauBank() *penyimpanPratinjauBank {
	return &penyimpanPratinjauBank{data: map[string]entriPratinjauBank{}}
}

func (p *penyimpanPratinjauBank) taruh(e entriPratinjauBank) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("token pratinjau bank: %w", err)
	}
	token := hex.EncodeToString(b)
	e.dibuat = time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range p.data {
		if time.Since(v.dibuat) > umurPratinjauBank {
			delete(p.data, k)
		}
	}
	if len(p.data) >= maksPratinjauBank { // buang yang tertua
		var tertua string
		for k, v := range p.data {
			if tertua == "" || v.dibuat.Before(p.data[tertua].dibuat) {
				tertua = k
			}
		}
		delete(p.data, tertua)
	}
	p.data[token] = e
	return token, nil
}

// ambil mengembalikan dan menghapus entri bila milik pelaku dan belum kedaluwarsa.
func (p *penyimpanPratinjauBank) ambil(token string, pelakuID uint64) (entriPratinjauBank, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ada := p.data[token]
	if !ada || e.pelakuID != pelakuID || time.Since(e.dibuat) > umurPratinjauBank {
		return entriPratinjauBank{}, false
	}
	delete(p.data, token)
	return e, true
}

type barisImporBank struct {
	Nomor      int
	Tipe       string
	Pertanyaan string
	Sah        bool
	Kolom      string
	Galat      string
}

type dataBankImpor struct {
	Layout
	Dasar         string
	Keadaan       string // "unggah" | "pratinjau" | "galat-baris"
	PilihanMapel  []bank.PilihanMapel
	FMapel        string
	NamaMapel     string
	NamaFile      string
	GalatUnggah   string
	GalatMapel    string
	Total         int
	JumlahSah     int
	JumlahGalat   int
	Baris         []barisImporBank
	Sisa          int
	Token         string
	MaksBaris     int
	MaksMB        int
	TemplateXLSX  string
	TemplateCSV   string
	DaftarKolom   []string
	DaftarTipeSah string
}

func renderBankImpor(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataBankImpor) {
	data.Dasar = awal + "/bank-soal"
	data.MaksBaris, data.MaksMB = bank.MaksBarisImporBank, bank.MaksUkuranImporBank>>20
	data.TemplateXLSX, data.TemplateCSV = data.Dasar+"/impor/template.xlsx", data.Dasar+"/impor/template.csv"
	data.DaftarKolom = bank.KolomBank
	data.Layout = Layout{
		Judul:  "Impor bank soal",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, data.Dasar),
		Remah:  remahStaf(awal, Remah{Label: "Bank soal", Href: data.Dasar}, Remah{Label: "Impor"}),
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := d.Renderer.Render(w, status, "bank-impor", data); err != nil && d.Log != nil {
		d.Log.Error("render impor bank soal", "err", err)
	}
}

func tanganiBankImporUnggah(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		data := dataBankImpor{Keadaan: "unggah", FMapel: r.URL.Query().Get("mapel")}
		var err error
		if data.PilihanMapel, err = d.BankSoal.Mapel(r.Context(), pelaku); err != nil {
			_, _ = jawabGalatBank(w, d, err, "pilihan mapel impor bank")
			return
		}
		renderBankImpor(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func tanganiBankImporTemplate(d Deps, format bank.FormatBerkas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.PelakuDari(r.Context()); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		var buf bytes.Buffer
		if err := bank.TulisTemplateButir(&buf, format); err != nil {
			if d.Log != nil {
				d.Log.Error("tulis template impor bank", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		tipe := "text/csv; charset=utf-8"
		if format == bank.FormatXLSX {
			tipe = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		}
		w.Header().Set("Content-Type", tipe)
		w.Header().Set("Content-Disposition", `attachment; filename="template-bank-soal.`+string(format)+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(buf.Bytes())
	}
}

func potongTeks(s string, maks int) string {
	if utf8.RuneCountInString(s) <= maks {
		return s
	}
	return string([]rune(s)[:maks]) + "…"
}

func tanganiBankImporPratinjau(d Deps, awal string, simpan *penyimpanPratinjauBank) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, bank.MaksUkuranImporBank+(1<<20))
		if err := r.ParseMultipartForm(bank.MaksUkuranImporBank); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll()

		data := dataBankImpor{Keadaan: "unggah", FMapel: strings.TrimSpace(r.PostForm.Get("mapel_id"))}
		var err error
		if data.PilihanMapel, err = d.BankSoal.Mapel(r.Context(), pelaku); err != nil {
			_, _ = jawabGalatBank(w, d, err, "pilihan mapel impor bank")
			return
		}
		mapelID, sah := parseIDKelas(data.FMapel)
		for _, m := range data.PilihanMapel {
			if sah && m.ID == mapelID {
				data.NamaMapel = m.Nama
			}
		}
		if data.NamaMapel == "" {
			data.GalatMapel = "Pilih mapel yang Anda ampu."
		}
		berkas, kepala, errBerkas := r.FormFile("berkas")
		var format bank.FormatBerkas
		var isi []byte
		if errBerkas != nil {
			data.GalatUnggah = "Pilih berkas XLSX atau CSV dulu."
		} else {
			defer berkas.Close()
			data.NamaFile = filepath.Base(kepala.Filename)
			switch strings.ToLower(filepath.Ext(kepala.Filename)) {
			case ".xlsx":
				format = bank.FormatXLSX
			case ".csv":
				format = bank.FormatCSV
			default:
				data.GalatUnggah = "Format berkas harus .xlsx atau .csv."
			}
			if data.GalatUnggah == "" {
				if isi, err = io.ReadAll(io.LimitReader(berkas, bank.MaksUkuranImporBank+1)); err != nil {
					data.GalatUnggah = "Berkas tidak dapat dibaca."
				}
			}
		}
		if data.GalatMapel != "" || data.GalatUnggah != "" {
			renderBankImpor(w, d, pelaku, awal, http.StatusBadRequest, &data)
			return
		}

		baris, err := bank.BacaButir(bytes.NewReader(isi), format)
		if err != nil {
			if errors.Is(err, bank.ErrBerkasBank) {
				data.GalatUnggah = pesanDomain(err)
				renderBankImpor(w, d, pelaku, awal, http.StatusBadRequest, &data)
				return
			}
			if d.Log != nil {
				d.Log.Error("baca berkas impor bank", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if len(baris) == 0 {
			data.GalatUnggah = "Berkas tidak memuat baris soal."
			renderBankImpor(w, d, pelaku, awal, http.StatusBadRequest, &data)
			return
		}

		var masukan []bank.MasukanButir
		for _, b := range baris {
			if b.Galat == "" {
				masukan = append(masukan, b.Masukan)
				data.JumlahSah++
			} else {
				data.JumlahGalat++
			}
		}
		data.Total = len(baris)
		for _, b := range baris {
			if data.JumlahGalat > 0 && b.Galat == "" {
				continue // ada galat: tampilkan hanya baris bermasalah
			}
			if len(data.Baris) >= maksBarisTampilBank {
				data.Sisa++
				continue
			}
			data.Baris = append(data.Baris, barisImporBank{Nomor: b.Nomor, Tipe: labelTipeBank(b.Masukan.Tipe), Pertanyaan: potongTeks(b.Masukan.Pertanyaan, 140),
				Sah: b.Galat == "", Kolom: b.Kolom, Galat: b.Galat})
		}
		if data.JumlahGalat > 0 {
			data.Keadaan = "galat-baris"
			renderBankImpor(w, d, pelaku, awal, http.StatusUnprocessableEntity, &data)
			return
		}
		data.Keadaan = "pratinjau"
		if data.Token, err = simpan.taruh(entriPratinjauBank{pelakuID: pelaku.ID, mapelID: mapelID, format: format, masukan: masukan}); err != nil {
			if d.Log != nil {
				d.Log.Error("simpan pratinjau impor bank", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderBankImpor(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func tanganiBankImporSimpan(d Deps, awal string, pm pengelolaBankMassal, simpan *penyimpanPratinjauBank) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		e, ada := simpan.ambil(r.PostForm.Get("token"), pelaku.ID)
		if !ada {
			data := dataBankImpor{Keadaan: "unggah", GalatUnggah: "Pratinjau sudah kedaluwarsa atau sudah dipakai. Unggah berkas lagi."}
			data.PilihanMapel, _ = d.BankSoal.Mapel(r.Context(), pelaku)
			renderBankImpor(w, d, pelaku, awal, http.StatusGone, &data)
			return
		}
		if _, err := pm.Impor(r.Context(), pelaku, e.mapelID, e.masukan, e.format); err != nil {
			status, lanjut := jawabGalatBank(w, d, err, "simpan impor bank soal")
			if lanjut {
				data := dataBankImpor{Keadaan: "unggah", GalatUnggah: pesanDomain(err)}
				data.PilihanMapel, _ = d.BankSoal.Mapel(r.Context(), pelaku)
				renderBankImpor(w, d, pelaku, awal, status, &data)
			}
			return
		}
		http.Redirect(w, r, awal+"/bank-soal?pesan=impor-selesai", http.StatusSeeOther)
	}
}
