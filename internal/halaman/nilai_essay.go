package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/ujian"
)

const pesanEssayTersimpan = "Nilai essay disimpan"

type selEssay struct {
	Nama  string // skor_{sesi}_{soal}
	Awal  string // awal_{sesi}_{soal}
	Nilai string
	Galat string
}

type barisNilaiEssay struct {
	penilaian.BarisEssay
	StatusLabel string
	Sel         []selEssay
}

type kolomNilaiEssay struct {
	penilaian.SoalEssay
	BobotTeks string
}

type dataNilaiEssay struct {
	Layout
	Awal        string
	Ujian       ujian.Ujian
	Kolom       []kolomNilaiEssay
	Baris       []barisNilaiEssay
	PesanSukses string
	GalatUmum   string
}

func labelStatusKoreksi(s string) string {
	switch s {
	case "final":
		return "Final"
	case "menunggu_essay":
		return "Menunggu essay"
	default:
		return "Belum"
	}
}

// formatSkor menampilkan satuan seratusan sebagai "2.50" (titik, sama dengan bobot).
func formatSkor(v int) string { return fmt.Sprintf("%d.%02d", v/100, v%100) }

// parseSkorForm menerima "" (kosong), angka dengan koma/titik, 0..100,00 dua desimal.
// Batas atas bobot per soal diperiksa lagi oleh domain.
func parseSkorForm(raw string) (nilai *int, ok bool) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
	if raw == "" {
		return nil, true
	}
	bagian := strings.Split(raw, ".")
	if len(bagian) > 2 || bagian[0] == "" || len(bagian[0]) > 3 || len(bagian) == 2 && (len(bagian[1]) == 0 || len(bagian[1]) > 2) {
		return nil, false
	}
	bulat, err := strconv.Atoi(bagian[0])
	if err != nil || bagian[0][0] == '+' || bagian[0][0] == '-' {
		return nil, false
	}
	pecah := 0
	if len(bagian) == 2 {
		if pecah, err = strconv.Atoi(bagian[1]); err != nil || bagian[1][0] == '+' || bagian[1][0] == '-' {
			return nil, false
		}
		if len(bagian[1]) == 1 {
			pecah *= 10
		}
	}
	v := bulat*100 + pecah
	if v > 10000 {
		return nil, false
	}
	return &v, true
}

func susunKolomEssay(papan penilaian.PapanEssay) []kolomNilaiEssay {
	out := make([]kolomNilaiEssay, len(papan.Soal))
	for i, s := range papan.Soal {
		out[i] = kolomNilaiEssay{SoalEssay: s, BobotTeks: formatSkor(s.BobotSeratus)}
	}
	return out
}

func susunBarisEssay(papan penilaian.PapanEssay) []barisNilaiEssay {
	out := make([]barisNilaiEssay, len(papan.Baris))
	for i, b := range papan.Baris {
		baris := barisNilaiEssay{BarisEssay: b, StatusLabel: labelStatusKoreksi(b.StatusKoreksi)}
		for _, s := range papan.Soal {
			sel := selEssay{Nama: fmt.Sprintf("skor_%d_%d", b.SesiID, s.ID), Awal: fmt.Sprintf("awal_%d_%d", b.SesiID, s.ID)}
			if v := b.Skor[s.ID]; v != nil {
				sel.Nilai = formatSkor(*v)
			}
			baris.Sel = append(baris.Sel, sel)
		}
		out[i] = baris
	}
	return out
}

func tanganiNilaiEssay(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.Essay == nil || d.KelolaUjian == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		papan, err := d.Essay.Papan(r.Context(), pelaku, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat papan nilai essay")
			return
		}
		u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "ambil ujian nilai essay")
			return
		}
		data := dataNilaiEssay{Awal: awal, Ujian: u, Kolom: susunKolomEssay(papan), Baris: susunBarisEssay(papan)}
		status := http.StatusOK
		if r.Method == http.MethodPost {
			var selesai bool
			if status, selesai = simpanNilaiEssay(w, r, d, pelaku, id, papan, &data); selesai {
				return
			}
		} else {
			data.PesanSukses = map[string]string{"tersimpan": pesanEssayTersimpan}[r.URL.Query().Get("pesan")]
		}
		renderNilaiEssay(w, d, pelaku, awal, status, &data)
	}
}

// simpanNilaiEssay membaca form. Mengembalikan (status, true) bila respons sudah ditulis
// (redirect atau galat halaman), dan (status, false) bila halaman perlu dirender ulang.
func simpanNilaiEssay(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, id uint64, papan penilaian.PapanEssay, data *dataNilaiEssay) (int, bool) {
	if err := r.ParseForm(); err != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return 0, true
	}
	var masukan []penilaian.MasukanSkor
	adaGalat := false
	for i, b := range papan.Baris {
		for j, s := range papan.Soal {
			sel := &data.Baris[i].Sel[j]
			if !r.PostForm.Has(sel.Nama) {
				continue
			}
			mentah := r.PostForm.Get(sel.Nama)
			if strings.TrimSpace(mentah) == strings.TrimSpace(r.PostForm.Get(sel.Awal)) {
				sel.Nilai = mentah
				continue
			}
			sel.Nilai = mentah
			skor, sah := parseSkorForm(mentah)
			if !sah || skor != nil && *skor > s.BobotSeratus {
				sel.Galat = fmt.Sprintf("Skor harus angka 0 sampai %s.", formatSkor(s.BobotSeratus))
				adaGalat = true
				continue
			}
			masukan = append(masukan, penilaian.MasukanSkor{SesiID: b.SesiID, SoalID: s.ID, SkorSeratus: skor})
		}
	}
	if adaGalat {
		data.GalatUmum = "Ada skor yang tidak sah. Perbaiki sel yang bertanda galat, lalu simpan lagi."
		return http.StatusBadRequest, false
	}
	if len(masukan) > 0 {
		if err := d.Essay.Simpan(r.Context(), pelaku, id, masukan); err != nil {
			if errors.Is(err, penilaian.ErrInputEssay) {
				data.GalatUmum = "Skor tidak dapat disimpan: ada nilai yang tidak sah atau sesi sudah berubah. Muat ulang halaman."
				return http.StatusBadRequest, false
			}
			jawabGalatEssay(w, d, err, "simpan nilai essay")
			return 0, true
		}
	}
	http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/nilai-essay?pesan=tersimpan", data.Awal, id), http.StatusSeeOther)
	return 0, true
}

func jawabGalatEssay(w http.ResponseWriter, d Deps, err error, konteks string) {
	switch {
	case errors.Is(err, akses.ErrTidakBerwenang) || errors.Is(err, galat.ErrTerlarang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, galat.ErrTidakDitemukan) || errors.Is(err, ujian.ErrUjianTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func renderNilaiEssay(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataNilaiEssay) {
	w.Header().Set("Cache-Control", "no-store")
	data.Layout = Layout{
		Judul:  "Nilai essay",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah: []Remah{
			{Label: "Ujian", Href: awal + "/ujian"},
			{Label: "Nilai essay"},
		},
	}
	if err := d.Renderer.Render(w, status, "nilai-essay", data); err != nil && d.Log != nil {
		d.Log.Error("render nilai essay", "err", err)
	}
}
