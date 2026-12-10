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
	"soal-urutan":  "Urutan soal diperbarui",
}

type barisSoal struct {
	bank.Soal
	Opsi      []bank.OpsiPG
	KunciPG   string
	BobotTeks string
	TipeLabel string
	BisaEdit  bool
	BisaNaik  bool
	BisaTurun bool
}

type dataSoal struct {
	Layout
	Awal        string
	Ujian       ujian.Ujian
	Daftar      []barisSoal
	PesanSukses string

	DialogFormBuka  bool
	FormTambah      bool
	FormAction      string
	FormPertanyaan  string
	FormArah        string
	FormBobot       string
	FormOpsi        [4]string
	FormKunci       string
	GalatUmum       string
	GalatPertanyaan string
	GalatArah       string
	GalatBobot      string
	GalatOpsi       [4]string
	GalatKunci      string
	HurufOpsi       [4]string

	DialogHapusBuka bool
	HapusID         uint64
	HapusPertanyaan string
	GalatHapus      string
}

func renderSoal(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataSoal) {
	data.HurufOpsi = [4]string{"A", "B", "C", "D"}
	data.Awal = awal
	data.Layout = Layout{
		Judul:  "Bank soal",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah: []Remah{
			{Label: "Ujian", Href: awal + "/ujian"},
			{Label: "Bank soal"},
		},
	}
	if err := d.Renderer.Render(w, status, "soal", data); err != nil && d.Log != nil {
		d.Log.Error("render bank soal", "err", err)
	}
}

func jawabGalatSoal(w http.ResponseWriter, d Deps, err error, konteks string) (int, bool) {
	switch {
	case errors.Is(err, akses.ErrTidakBerwenang) || errors.Is(err, galat.ErrTerlarang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, bank.ErrSoalTidakAda) || errors.Is(err, ujian.ErrUjianTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	case errors.Is(err, bank.ErrInputSoal):
		return http.StatusBadRequest, true
	case errors.Is(err, bank.ErrSoalTerkunci):
		return http.StatusConflict, true
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
	return 0, false
}

func soalPGDiDaftar(daftar []barisSoal, id uint64) bool {
	for _, s := range daftar {
		if s.ID == id {
			return s.Tipe == bank.TipePG
		}
	}
	return false
}

func susunBarisSoal(soal []bank.Soal) ([]barisSoal, error) {
	baris := make([]barisSoal, len(soal))
	for i, s := range soal {
		b := barisSoal{Soal: s, BobotTeks: formatBobotForm(s.BobotSeratus), TipeLabel: labelTipeSoal(s.Tipe), BisaNaik: i > 0, BisaTurun: i < len(soal)-1}
		if s.Tipe == bank.TipePG {
			b.BisaEdit = true
			if err := json.Unmarshal(s.Opsi, &b.Opsi); err != nil {
				return nil, fmt.Errorf("decode opsi soal %d: %w", s.ID, err)
			}
			if err := json.Unmarshal(s.Kunci, &b.KunciPG); err != nil {
				return nil, fmt.Errorf("decode kunci soal %d: %w", s.ID, err)
			}
		}
		baris[i] = b
	}
	return baris, nil
}

func labelTipeSoal(t bank.Tipe) string {
	switch t {
	case bank.TipePG:
		return "Pilihan ganda"
	case bank.TipeMenjodohkan:
		return "Menjodohkan"
	case bank.TipeEssayKertas:
		return "Essay kertas"
	default:
		return string(t)
	}
}

func inisialisasiFormSoal(data *dataSoal, awal string, tambah bool) {
	data.DialogFormBuka = true
	data.FormTambah = tambah
	data.FormAction = fmt.Sprintf("%s/ujian/%d/soal", awal, data.Ujian.ID)
	data.FormArah = "ltr"
	data.FormBobot = "2.00"
}

func isiFormSoal(data *dataSoal, s bank.Soal) bool {
	if s.Tipe != bank.TipePG {
		return false
	}
	data.FormPertanyaan = s.Pertanyaan
	data.FormArah = s.ArahTeks
	data.FormBobot = formatBobotForm(s.BobotSeratus)
	if err := json.Unmarshal(s.Kunci, &data.FormKunci); err != nil {
		return false
	}
	var opsi []bank.OpsiPG
	if json.Unmarshal(s.Opsi, &opsi) != nil || len(opsi) != 4 {
		return false
	}
	for i := range opsi {
		data.FormOpsi[i] = opsi[i].Teks
	}
	return true
}

func formatBobotForm(v int) string {
	return strconv.FormatFloat(float64(v)/100, 'f', 2, 64)
}

func parseBobotForm(raw string) (int, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
	if raw == "" {
		return bank.BawaanBobotSeratus, nil
	}
	bagian := strings.Split(raw, ".")
	if len(bagian) > 2 || bagian[0] == "" || len(bagian) == 2 && len(bagian[1]) > 2 {
		return 0, errors.New("format bobot tidak sah")
	}
	bilangan, err := strconv.Atoi(bagian[0])
	if err != nil {
		return 0, errors.New("format bobot tidak sah")
	}
	pecahan := 0
	if len(bagian) == 2 {
		pecahan, err = strconv.Atoi(bagian[1])
		if err != nil {
			return 0, errors.New("format bobot tidak sah")
		}
		if len(bagian[1]) == 1 {
			pecahan *= 10
		}
	}
	v := bilangan*100 + pecahan
	if v < 1 || v > bank.MaksBobotSeratus {
		return 0, errors.New("bobot di luar batas")
	}
	return v, nil
}

func bacaFormPG(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	data.FormPertanyaan = r.PostForm.Get("pertanyaan")
	data.FormArah = r.PostForm.Get("arah_teks")
	if data.FormArah == "" {
		data.FormArah = "ltr"
	}
	data.FormBobot = strings.TrimSpace(r.PostForm.Get("bobot"))
	if data.FormBobot == "" {
		data.FormBobot = "2.00"
	}
	for i, id := range bank.IDOpsiPG {
		data.FormOpsi[i] = r.PostForm.Get("opsi_" + id)
	}
	data.FormKunci = r.PostForm.Get("kunci")

	masukan := bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: data.FormPertanyaan, ArahTeks: data.FormArah, Kunci: json.RawMessage(strconv.Quote(data.FormKunci))}
	if n := utf8.RuneCountInString(strings.TrimSpace(data.FormPertanyaan)); n < 1 || n > bank.MaksRunePertanyaan {
		data.GalatPertanyaan = fmt.Sprintf("Pertanyaan wajib diisi, maksimal %d karakter.", bank.MaksRunePertanyaan)
	}
	if data.FormArah != "ltr" && data.FormArah != "rtl" {
		data.GalatArah = "Pilih arah teks yang tersedia."
	}
	bobot, err := parseBobotForm(data.FormBobot)
	if err != nil {
		data.GalatBobot = "Bobot harus 0,01 sampai 100,00."
	} else {
		masukan.BobotSeratus = bobot
	}
	opsi := make([]bank.OpsiPG, 4)
	for i, id := range bank.IDOpsiPG {
		opsi[i] = bank.OpsiPG{ID: id, Teks: data.FormOpsi[i]}
		if utf8.RuneCountInString(strings.TrimSpace(data.FormOpsi[i])) < 1 {
			data.GalatOpsi[i] = "Opsi wajib diisi."
		}
	}
	var errJSON error
	masukan.Opsi, errJSON = json.Marshal(opsi)
	if errJSON != nil {
		data.GalatUmum = "Form soal tidak dapat diproses."
		return masukan, false
	}
	if data.FormKunci != "A" && data.FormKunci != "B" && data.FormKunci != "C" && data.FormKunci != "D" {
		data.GalatKunci = "Pilih kunci jawaban A sampai D."
	}
	if data.GalatPertanyaan != "" || data.GalatArah != "" || data.GalatBobot != "" || data.GalatKunci != "" {
		data.GalatUmum = "Periksa isian soal dan opsi."
		return masukan, false
	}
	for _, err := range data.GalatOpsi {
		if err != "" {
			data.GalatUmum = "Periksa isian soal dan opsi."
			return masukan, false
		}
	}
	return masukan, true
}

func tanganiSoalDaftar(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		data := dataSoal{PesanSukses: pesanSoalMap[r.URL.Query().Get("pesan")]}
		if !muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
			return
		}
		q := r.URL.Query()
		switch {
		case q.Get("tambah") == "1":
			inisialisasiFormSoal(&data, awal, true)
		case q.Get("ubah") != "":
			id, ok := parseIDKelas(q.Get("ubah"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			inisialisasiFormSoal(&data, awal, false)
			found := false
			for _, s := range data.Daftar {
				if s.ID == id && isiFormSoal(&data, s.Soal) {
					data.FormAction = fmt.Sprintf("%s/ujian/%d/soal/%d", awal, data.Ujian.ID, id)
					found = true
					break
				}
			}
			if !found {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
		case q.Get("hapus") != "":
			id, ok := parseIDKelas(q.Get("hapus"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			for _, s := range data.Daftar {
				if s.ID == id {
					data.DialogHapusBuka, data.HapusID, data.HapusPertanyaan = true, id, s.Pertanyaan
					break
				}
			}
			if !data.DialogHapusBuka {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
		}
		renderSoal(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func muatDataSoalDenganWriter(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, awal string, data *dataSoal) bool {
	if d.KelolaUjian == nil || d.Soal == nil {
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return false
	}
	id, ok := parseIDKelas(r.PathValue("id"))
	if !ok {
		d.Renderer.Galat(w, http.StatusNotFound)
		return false
	}
	u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
	if err != nil {
		_, _ = jawabGalatSoal(w, d, err, "ambil ujian bank soal")
		return false
	}
	soal, err := d.Soal.Daftar(r.Context(), pelaku, id)
	if err != nil {
		_, _ = jawabGalatSoal(w, d, err, "daftar bank soal")
		return false
	}
	baris, err := susunBarisSoal(soal)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("susun data bank soal", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return false
	}
	data.Ujian, data.Daftar, data.Awal = u, baris, awal
	return true
}

func tanganiSoalBuat(d Deps, awal string) http.HandlerFunc {
	return tanganiSoalSimpan(d, awal, true)
}

func tanganiSoalUbah(d Deps, awal string) http.HandlerFunc {
	return tanganiSoalSimpan(d, awal, false)
}

func tanganiSoalSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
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
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		data := dataSoal{Ujian: ujian.Ujian{ID: id}, FormTambah: tambah}
		if !muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
			return
		}
		data.FormAction = fmt.Sprintf("%s/ujian/%d/soal", awal, id)
		if !tambah {
			soalID, valid := parseIDKelas(r.PathValue("soalID"))
			if !valid || !soalPGDiDaftar(data.Daftar, soalID) {
				// Domain Ubah mengganti tipe tanpa syarat; hanya PG milik ujian ini yang boleh diubah.
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.FormAction = fmt.Sprintf("%s/ujian/%d/soal/%d", awal, id, soalID)
		}
		data.DialogFormBuka = true
		m, valid := bacaFormPG(r, &data)
		if !valid {
			renderSoal(w, d, pelaku, awal, http.StatusBadRequest, &data)
			return
		}
		var err error
		if tambah {
			_, err = d.Soal.Buat(r.Context(), pelaku, id, m)
		} else {
			soalID, _ := parseIDKelas(r.PathValue("soalID"))
			_, err = d.Soal.Ubah(r.Context(), pelaku, soalID, m)
		}
		if err == nil {
			pesan := "soal-diubah"
			if tambah {
				pesan = "soal-dibuat"
			}
			http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=%s", awal, id, pesan), http.StatusSeeOther)
			return
		}
		status, lanjut := jawabGalatSoal(w, d, err, "simpan bank soal")
		if !lanjut {
			return
		}
		if errors.Is(err, bank.ErrSoalTerkunci) {
			data.GalatUmum = "Ujian sedang berjalan. Soal belum dapat diubah."
		} else {
			data.GalatUmum = "Periksa isian soal dan opsi."
		}
		renderSoal(w, d, pelaku, awal, status, &data)
	}
}

func tanganiSoalHapus(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, valid := parseIDKelas(r.PathValue("id"))
		soalID, validSoal := parseIDKelas(r.PathValue("soalID"))
		if !valid || !validSoal {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if d.Soal == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		err := d.Soal.Hapus(r.Context(), pelaku, soalID)
		if err == nil {
			http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=soal-dihapus", awal, id), http.StatusSeeOther)
			return
		}
		status, lanjut := jawabGalatSoal(w, d, err, "hapus bank soal")
		if !lanjut {
			return
		}
		data := dataSoal{DialogHapusBuka: true, HapusID: soalID, GalatHapus: "Soal belum dapat dihapus."}
		if !muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
			return
		}
		for _, s := range data.Daftar {
			if s.ID == soalID {
				data.HapusPertanyaan = s.Pertanyaan
				break
			}
		}
		renderSoal(w, d, pelaku, awal, status, &data)
	}
}

func tanganiSoalUrutan(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, valid := parseIDKelas(r.PathValue("id"))
		soalID, validSoal := parseIDKelas(r.FormValue("soal_id"))
		if !valid || !validSoal || (r.FormValue("geser") != "naik" && r.FormValue("geser") != "turun") {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		if d.Soal == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		soal, err := d.Soal.Daftar(r.Context(), pelaku, id)
		if err != nil {
			status, lanjut := jawabGalatSoal(w, d, err, "daftar untuk urutkan soal")
			if lanjut {
				d.Renderer.Galat(w, status)
			}
			return
		}
		idx := -1
		for i, s := range soal {
			if s.ID == soalID {
				idx = i
				break
			}
		}
		tujuan := idx - 1
		if r.FormValue("geser") == "turun" {
			tujuan = idx + 1
		}
		if idx >= 0 && tujuan >= 0 && tujuan < len(soal) {
			soal[idx], soal[tujuan] = soal[tujuan], soal[idx]
			ids := make([]uint64, len(soal))
			for i := range soal {
				ids[i] = soal[i].ID
			}
			if err := d.Soal.AturUrutan(r.Context(), pelaku, id, ids); err != nil {
				status, lanjut := jawabGalatSoal(w, d, err, "atur urutan soal")
				if lanjut {
					d.Renderer.Galat(w, status)
				}
				return
			}
		}
		http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=soal-urutan", awal, id), http.StatusSeeOther)
	}
}
