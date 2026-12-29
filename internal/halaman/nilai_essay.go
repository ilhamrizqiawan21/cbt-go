package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/ujian"
)

const pesanEssayTersimpan = "Nilai essay disimpan"

type selEssay struct {
	Nama  string // skor_{sesi}_{soal}
	Awal  string // awal_{sesi}_{soal}
	Asal  string // nilai tersimpan di DB; tetap dipakai di awal_* saat render ulang (HO-359 #2)
	Nilai string
	Galat string
	// Ketik: soal essay_ketik; Jawaban = teks ketikan siswa, kosong = tidak menjawab (GV-07 a).
	Ketik   bool
	Jawaban string
}

type barisNilaiEssay struct {
	penilaian.BarisEssay
	StatusLabel string
	StatusKelas string
	Sel         []selEssay
}

type kolomNilaiEssay struct {
	penilaian.SoalEssay
	BobotTeks string
}

type dataNilaiEssay struct {
	Layout
	dataTabUjian
	Kolom          []kolomNilaiEssay
	Baris          []barisNilaiEssay
	DaftarKelas    []string
	JumlahFinal    int
	JumlahMenunggu int
	PesanSukses    string
	GalatUmum      string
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

// skorTampil menampilkan skor dengan koma desimal untuk layar dan isi kolom; ParseSkor menerima keduanya.
func skorTampil(v int) string { return strings.Replace(formatSkor(v), ".", ",", 1) }

// parseSkorForm memakai aturan bersama dengan impor (penilaian.ParseSkor).
func parseSkorForm(raw string) (*int, bool) { return penilaian.ParseSkor(raw) }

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
		kelas := "st-netral"
		switch b.StatusKoreksi {
		case "final":
			kelas = "st-selesai"
		case "menunggu_essay":
			kelas = "st-menunggu"
		}
		baris := barisNilaiEssay{BarisEssay: b, StatusLabel: labelStatusKoreksi(b.StatusKoreksi), StatusKelas: kelas}
		for _, s := range papan.Soal {
			sel := selEssay{Nama: fmt.Sprintf("skor_%d_%d", b.SesiID, s.ID), Awal: fmt.Sprintf("awal_%d_%d", b.SesiID, s.ID)}
			if s.Tipe == bank.TipeEssayKetik {
				sel.Ketik, sel.Jawaban = true, b.Jawaban[s.ID]
			}
			if v := b.Skor[s.ID]; v != nil {
				sel.Nilai = skorTampil(*v)
				sel.Asal = sel.Nilai
			}
			baris.Sel = append(baris.Sel, sel)
		}
		out[i] = baris
	}
	return out
}

func isiRingkasanEssay(data *dataNilaiEssay) {
	adaKelas := map[string]bool{}
	data.DaftarKelas = nil
	data.JumlahFinal, data.JumlahMenunggu = 0, 0
	for _, b := range data.Baris {
		if b.StatusKoreksi == "final" {
			data.JumlahFinal++
		} else {
			data.JumlahMenunggu++
		}
		if b.Kelas != "" && !adaKelas[b.Kelas] {
			adaKelas[b.Kelas] = true
			data.DaftarKelas = append(data.DaftarKelas, b.Kelas)
		}
	}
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
		data := dataNilaiEssay{dataTabUjian: dataTabUjian{Awal: awal, Ujian: u}, Kolom: susunKolomEssay(papan), Baris: susunBarisEssay(papan)}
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
				sel.Galat = fmt.Sprintf("Skor harus angka 0 sampai %s.", skorTampil(s.BobotSeratus))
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
	case errors.Is(err, galat.ErrTidakValid):
		d.Renderer.Galat(w, http.StatusBadRequest)
	case errors.Is(err, galat.ErrKonflik):
		d.Renderer.Galat(w, http.StatusConflict)
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func renderNilaiEssay(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataNilaiEssay) {
	isiRingkasanEssay(data)
	w.Header().Set("Cache-Control", "no-store")
	if tab, err := muatTabUjian(context.Background(), d, pelaku, awal, data.Ujian, "Nilai essay", ""); err == nil {
		data.dataTabUjian = tab
	} else if d.Log != nil {
		d.Log.Error("muat tab nilai essay", "err", err)
	}
	menuEssay, indukEssay := indukHub(awal, "essay")
	data.Layout = Layout{
		Judul:  "Nilai essay",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, menuEssay),
		Remah:  remahStaf(awal, indukEssay, Remah{Label: data.Ujian.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, data.Ujian.ID)}, Remah{Label: "Nilai essay"}),
	}
	if err := d.Renderer.Render(w, status, "nilai-essay", data); err != nil && d.Log != nil {
		d.Log.Error("render nilai essay", "err", err)
	}
}
