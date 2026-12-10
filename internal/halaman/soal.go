package halaman

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
	"cbt-go/internal/ujian"
)

var pesanSoalMap = map[string]string{
	"soal-dibuat":  "Soal ditambahkan",
	"soal-diubah":  "Soal diperbarui",
	"soal-dihapus": "Soal dihapus",
	"soal-urutan":  "Urutan soal disimpan",
}

const pesanSoalTerkunci = "Ada siswa yang sedang mengerjakan ujian ini. Soal tidak bisa diubah sampai ujian selesai."

type opsiTampil struct {
	ID    string
	Teks  string
	Kunci bool
}

type barisSoal struct {
	ID         uint64
	Nomor      int
	TipeTeks   string
	Pertanyaan string
	ArahTeks   string
	Bobot      string
	Opsi       []opsiTampil
	BisaUbah   bool
	BisaNaik   bool
	BisaTurun  bool
	URLUbah    string
	URLHapus   string
	URLNaik    string
	URLTurun   string
}

type dataSoal struct {
	Layout
	Awal        string
	UjianID     uint64
	UjianJudul  string
	Daftar      []barisSoal
	PesanSukses string
	URLTambah   string
	URLKembali  string

	DialogFormBuka bool
	FormTambah     bool
	FormAction     string
	FormPertanyaan string
	FormArah       string
	FormBobot      string
	FormOpsi       [4]opsiTampil
	FormKunci      string
	GalatUmum      string
	GalatTanya     string
	GalatOpsi      string
	GalatKunci     string
	GalatBobot     string

	DialogHapusBuka bool
	HapusID         uint64
	HapusRingkas    string
	GalatHapus      string
}

func formatBobotSeratus(n int) string {
	s := fmt.Sprintf("%d,%02d", n/100, n%100)
	s = strings.TrimSuffix(s, "0")
	return strings.TrimSuffix(s, ",0")
}

// parseBobotSeratus menerima "2", "2,5", "2.25" (maks 2 desimal) dan mengembalikan bobot x 100.
func parseBobotSeratus(raw string) (int, bool) {
	raw = strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	if raw == "" {
		return 0, false
	}
	bulat, pecah, ada := strings.Cut(raw, ".")
	if bulat == "" || len(bulat) > 3 || len(pecah) > 2 || (ada && pecah == "") {
		return 0, false
	}
	for _, c := range bulat + pecah {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	b, _ := strconv.Atoi(bulat)
	f := 0
	if pecah != "" {
		f, _ = strconv.Atoi((pecah + "0")[:2])
	}
	n := b*100 + f
	if n < 1 || n > bank.MaksBobotSeratus {
		return 0, false
	}
	return n, true
}

func labelTipe(t bank.Tipe) string {
	switch t {
	case bank.TipePG:
		return "Pilihan ganda"
	case bank.TipeMenjodohkan:
		return "Menjodohkan"
	case bank.TipeEssayKertas:
		return "Essay kertas"
	}
	return string(t)
}

func (d Deps) jawabGalatSoal(w http.ResponseWriter, err error, konteks string) (int, bool) {
	switch {
	case errors.Is(err, galat.ErrTerlarang) || errors.Is(err, akses.ErrTidakBerwenang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, bank.ErrSoalTidakAda) || errors.Is(err, ujian.ErrUjianTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	case errors.Is(err, bank.ErrSoalTerkunci):
		return http.StatusConflict, true
	case errors.Is(err, bank.ErrInputSoal):
		return http.StatusBadRequest, true
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
	return 0, false
}

// siapSoal memastikan pelaku, dependensi, dan ujian valid. Menjawab sendiri bila gagal.
func siapSoal(w http.ResponseWriter, r *http.Request, d Deps) (auth.Pelaku, ujian.Ujian, bool) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return pelaku, ujian.Ujian{}, false
	}
	if d.Soal == nil || d.KelolaUjian == nil {
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return pelaku, ujian.Ujian{}, false
	}
	id, ok := parseIDKelas(r.PathValue("id"))
	if !ok {
		d.Renderer.Galat(w, http.StatusNotFound)
		return pelaku, ujian.Ujian{}, false
	}
	u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
	if err != nil {
		if st, _ := d.jawabGalatUjian(w, err, "ambil ujian untuk soal"); st != 0 {
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
		return pelaku, ujian.Ujian{}, false
	}
	return pelaku, u, true
}

func muatSoal(r *http.Request, d Deps, pelaku auth.Pelaku, awal string, u ujian.Ujian, data *dataSoal) ([]bank.Soal, error) {
	daftar, err := d.Soal.Daftar(r.Context(), pelaku, u.ID)
	if err != nil {
		return nil, err
	}
	data.Awal, data.UjianID, data.UjianJudul = awal, u.ID, u.Judul
	data.URLTambah = fmt.Sprintf("%s/ujian/%d/soal?tambah=1", awal, u.ID)
	data.URLKembali = awal + "/ujian"
	data.Daftar = make([]barisSoal, len(daftar))
	for i, s := range daftar {
		dasar := fmt.Sprintf("%s/ujian/%d/soal/%d", awal, u.ID, s.ID)
		b := barisSoal{
			ID: s.ID, Nomor: i + 1, TipeTeks: labelTipe(s.Tipe), Pertanyaan: s.Pertanyaan,
			ArahTeks: s.ArahTeks, Bobot: formatBobotSeratus(s.BobotSeratus),
			BisaUbah: s.Tipe == bank.TipePG, BisaNaik: i > 0, BisaTurun: i < len(daftar)-1,
			URLUbah:  fmt.Sprintf("%s/ujian/%d/soal?ubah=%d", awal, u.ID, s.ID),
			URLHapus: fmt.Sprintf("%s/ujian/%d/soal?hapus=%d", awal, u.ID, s.ID),
			URLNaik:  dasar + "/urutan", URLTurun: dasar + "/urutan",
		}
		if s.Tipe == bank.TipePG {
			var opsi []bank.OpsiPG
			var kunci string
			if json.Unmarshal(s.Opsi, &opsi) == nil && json.Unmarshal(s.Kunci, &kunci) == nil {
				for _, o := range opsi {
					b.Opsi = append(b.Opsi, opsiTampil{ID: o.ID, Teks: o.Teks, Kunci: o.ID == kunci})
				}
			}
		}
		data.Daftar[i] = b
	}
	return daftar, nil
}

func renderSoal(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataSoal) {
	data.Layout = Layout{
		Judul:  "Soal",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah:  []Remah{{Label: "Ujian", Href: awal + "/ujian"}, {Label: "Soal"}},
	}
	if err := d.Renderer.Render(w, status, "soal", data); err != nil && d.Log != nil {
		d.Log.Error("render soal", "err", err)
	}
}

func isiFormDariSoal(data *dataSoal, s bank.Soal) {
	data.FormPertanyaan, data.FormArah = s.Pertanyaan, s.ArahTeks
	data.FormBobot = formatBobotSeratus(s.BobotSeratus)
	var opsi []bank.OpsiPG
	var kunci string
	_ = json.Unmarshal(s.Opsi, &opsi)
	_ = json.Unmarshal(s.Kunci, &kunci)
	for i := range data.FormOpsi {
		data.FormOpsi[i].ID = bank.IDOpsiPG[i]
	}
	for _, o := range opsi {
		for i := range data.FormOpsi {
			if data.FormOpsi[i].ID == o.ID {
				data.FormOpsi[i].Teks = o.Teks
			}
		}
	}
	data.FormKunci = kunci
}

func tanganiSoalDaftar(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, u, ok := siapSoal(w, r, d)
		if !ok {
			return
		}
		q := r.URL.Query()
		data := dataSoal{PesanSukses: pesanSoalMap[q.Get("pesan")]}
		for i := range data.FormOpsi {
			data.FormOpsi[i].ID = bank.IDOpsiPG[i]
		}
		daftar, err := muatSoal(r, d, pelaku, awal, u, &data)
		if err != nil {
			d.jawabGalatSoal(w, err, "daftar soal")
			return
		}
		cari := func(raw string) (bank.Soal, bool) {
			id, ok := parseIDKelas(raw)
			if ok {
				for _, s := range daftar {
					if s.ID == id {
						return s, true
					}
				}
			}
			d.Renderer.Galat(w, http.StatusNotFound)
			return bank.Soal{}, false
		}
		switch {
		case q.Get("tambah") == "1":
			data.DialogFormBuka, data.FormTambah = true, true
			data.FormAction = fmt.Sprintf("%s/ujian/%d/soal", awal, u.ID)
			data.FormArah, data.FormBobot = "ltr", formatBobotSeratus(bank.BawaanBobotSeratus)
		case q.Get("ubah") != "":
			s, ok := cari(q.Get("ubah"))
			if !ok {
				return
			}
			if s.Tipe != bank.TipePG {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.DialogFormBuka = true
			data.FormAction = fmt.Sprintf("%s/ujian/%d/soal/%d", awal, u.ID, s.ID)
			isiFormDariSoal(&data, s)
		case q.Get("hapus") != "":
			s, ok := cari(q.Get("hapus"))
			if !ok {
				return
			}
			data.DialogHapusBuka, data.HapusID = true, s.ID
			data.HapusRingkas = ringkas(s.Pertanyaan)
		}
		renderSoal(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func ringkas(s string) string {
	if utf8.RuneCountInString(s) <= 80 {
		return s
	}
	return string([]rune(s)[:80]) + "…"
}

// bacaFormSoal membaca isian PG dan mengisi galat per kolom.
func bacaFormSoal(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	data.FormPertanyaan = r.FormValue("pertanyaan")
	data.FormArah = r.FormValue("arah_teks")
	data.FormBobot = strings.TrimSpace(r.FormValue("bobot"))
	data.FormKunci = r.FormValue("kunci")
	opsi := make([]bank.OpsiPG, 4)
	for i, id := range bank.IDOpsiPG {
		teks := strings.TrimSpace(r.FormValue("opsi_" + id))
		data.FormOpsi[i] = opsiTampil{ID: id, Teks: teks}
		opsi[i] = bank.OpsiPG{ID: id, Teks: teks}
		if n := utf8.RuneCountInString(teks); n < 1 || n > bank.MaksTeksOpsiPG {
			data.GalatOpsi = fmt.Sprintf("Keempat pilihan wajib diisi, maksimal %d karakter.", bank.MaksTeksOpsiPG)
		}
	}
	tanya := strings.TrimSpace(data.FormPertanyaan)
	if n := utf8.RuneCountInString(tanya); n < 1 || n > bank.MaksRunePertanyaan {
		data.GalatTanya = fmt.Sprintf("Pertanyaan wajib diisi, maksimal %d karakter.", bank.MaksRunePertanyaan)
	}
	if data.FormArah != "ltr" && data.FormArah != "rtl" {
		data.FormArah = "ltr"
	}
	if data.FormKunci != "A" && data.FormKunci != "B" && data.FormKunci != "C" && data.FormKunci != "D" {
		data.GalatKunci = "Pilih jawaban yang benar."
	}
	bobot, okBobot := parseBobotSeratus(data.FormBobot)
	if !okBobot {
		data.GalatBobot = "Bobot 0,01 sampai 100, maksimal dua angka desimal."
	}
	ok := data.GalatTanya == "" && data.GalatOpsi == "" && data.GalatKunci == "" && data.GalatBobot == ""
	if !ok {
		return bank.MasukanSoal{}, false
	}
	opsiJSON, _ := json.Marshal(opsi)
	kunciJSON, _ := json.Marshal(data.FormKunci)
	return bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: tanya, ArahTeks: data.FormArah,
		Opsi: opsiJSON, Kunci: kunciJSON, BobotSeratus: bobot,
	}, true
}

func tanganiSoalSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, u, ok := siapSoal(w, r, d)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		var sid uint64
		action := fmt.Sprintf("%s/ujian/%d/soal", awal, u.ID)
		if !tambah {
			if sid, ok = parseIDKelas(r.PathValue("sid")); !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			action = fmt.Sprintf("%s/%d", action, sid)
		}
		data := dataSoal{DialogFormBuka: true, FormTambah: tambah, FormAction: action}
		m, sah := bacaFormSoal(r, &data)
		status := http.StatusBadRequest
		if sah {
			var err error
			if tambah {
				_, err = d.Soal.Buat(r.Context(), pelaku, u.ID, m)
			} else {
				_, err = d.Soal.Ubah(r.Context(), pelaku, sid, m)
			}
			if err == nil {
				pesan := "soal-diubah"
				if tambah {
					pesan = "soal-dibuat"
				}
				http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=%s", awal, u.ID, pesan), http.StatusSeeOther)
				return
			}
			st, lanjut := d.jawabGalatSoal(w, err, "simpan soal")
			if !lanjut {
				return
			}
			status = st
			if errors.Is(err, bank.ErrSoalTerkunci) {
				data.GalatUmum = pesanSoalTerkunci
			} else {
				data.GalatUmum = "Periksa kembali isian soal."
			}
		}
		if _, err := muatSoal(r, d, pelaku, awal, u, &data); err != nil {
			d.jawabGalatSoal(w, err, "daftar soal")
			return
		}
		renderSoal(w, d, pelaku, awal, status, &data)
	}
}

func tanganiSoalHapus(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, u, ok := siapSoal(w, r, d)
		if !ok {
			return
		}
		sid, ok := parseIDKelas(r.PathValue("sid"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		err := d.Soal.Hapus(r.Context(), pelaku, sid)
		if err == nil {
			http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=soal-dihapus", awal, u.ID), http.StatusSeeOther)
			return
		}
		status, lanjut := d.jawabGalatSoal(w, err, "hapus soal")
		if !lanjut {
			return
		}
		data := dataSoal{DialogHapusBuka: true, HapusID: sid, GalatHapus: pesanSoalTerkunci}
		if _, err := muatSoal(r, d, pelaku, awal, u, &data); err != nil {
			d.jawabGalatSoal(w, err, "daftar soal")
			return
		}
		renderSoal(w, d, pelaku, awal, status, &data)
	}
}

func tanganiSoalUrutan(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, u, ok := siapSoal(w, r, d)
		if !ok {
			return
		}
		sid, ok := parseIDKelas(r.PathValue("sid"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		arah := r.FormValue("arah")
		if arah != "naik" && arah != "turun" {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		daftar, err := d.Soal.Daftar(r.Context(), pelaku, u.ID)
		if err != nil {
			d.jawabGalatSoal(w, err, "daftar soal urutan")
			return
		}
		ids := make([]uint64, len(daftar))
		idx := -1
		for i, s := range daftar {
			ids[i] = s.ID
			if s.ID == sid {
				idx = i
			}
		}
		if idx < 0 {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		tujuan := idx - 1
		if arah == "turun" {
			tujuan = idx + 1
		}
		if tujuan >= 0 && tujuan < len(ids) {
			ids[idx], ids[tujuan] = ids[tujuan], ids[idx]
			if err := d.Soal.AturUrutan(r.Context(), pelaku, u.ID, ids); err != nil {
				status, lanjut := d.jawabGalatSoal(w, err, "atur urutan soal")
				if !lanjut {
					return
				}
				data := dataSoal{GalatUmum: pesanSoalTerkunci}
				if _, err := muatSoal(r, d, pelaku, awal, u, &data); err != nil {
					d.jawabGalatSoal(w, err, "daftar soal")
					return
				}
				renderSoal(w, d, pelaku, awal, status, &data)
				return
			}
		}
		http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=soal-urutan", awal, u.ID), http.StatusSeeOther)
	}
}
