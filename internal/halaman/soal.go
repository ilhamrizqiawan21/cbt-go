package halaman

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
	"cbt-go/internal/gambar"
	"cbt-go/internal/ujian"
)

var pesanSoalMap = map[string]string{
	"soal-dibuat":      "Soal ditambahkan",
	"soal-diubah":      "Soal diperbarui",
	"soal-dihapus":     "Soal dihapus",
	"soal-urutan":      "Urutan soal diperbarui",
	"dari-bank":        "Soal dari bank ditambahkan ke ujian",
	"ke-bank":          "Soal terpilih disimpan ke bank soal",
	"pratinjau-kosong": "Tambahkan soal dulu sebelum melihat pratinjau",
}

type barisSoal struct {
	bank.Soal
	Opsi            []bank.OpsiPG
	Pasangan        []pasanganRingkas
	Pengecoh        []string
	KunciPG         string
	KunciBenarSalah string
	AdaGambarOpsi   bool
	BobotTeks       string
	TipeLabel       string
	BisaEdit        bool
	BisaNaik        bool
	BisaTurun       bool
}

type pasanganRingkas struct {
	Kiri  string
	Kanan string
}

type itemJodohForm struct {
	ID        string
	Teks      string
	GalatID   string
	GalatTeks string
}

type dataSoal struct {
	Layout
	dataTabUjian
	Daftar      []barisSoal
	PesanSukses string

	GalatBank       string           // aksi "Simpan ke bank" ditolak (mis. tidak ada soal dicentang)
	Verifikasi      *panelVerifikasi // G-144; nil bila layanan verifikasi tidak terpasang
	Terkunci        bool             // guru tidak bisa mengubah soal; tombol ubah disembunyikan
	BisaKeBank      bool
	BisaPratinjau   bool
	TautBankUjian   string
	DialogFormBuka  bool
	FormTambah      bool
	FormAction      string
	FormTipe        bank.Tipe
	FormPertanyaan  string
	FormArah        string
	FormBobot       string
	BobotDariMapel  bool // G-143: bobot diatur admin per mapel; isian bobot disembunyikan
	FormGambar      string
	BisaGambar      bool
	HapusGambar     bool
	GalatGambar     string
	FormOpsi        [5]string // A-D wajib, E opsional (G-103)
	FormKunci       string
	GalatUmum       string
	GalatPertanyaan string
	GalatArah       string
	GalatBobot      string
	GalatOpsi       [5]string
	GalatKunci      string
	HurufOpsi       [5]string
	FormKiri        []itemJodohForm
	FormKanan       []itemJodohForm
	FormKunciJodoh  []string
	GalatKunciJodoh []string

	DialogHapusBuka bool
	HapusID         uint64
	HapusPertanyaan string
	GalatHapus      string
}

func renderSoal(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataSoal) {
	data.BisaGambar = d.GambarSoal != nil
	data.BobotDariMapel = d.BobotDariMapel
	data.HurufOpsi = bank.IDOpsiPGMaks
	if data.FormTipe == "" {
		data.FormTipe = bank.TipePG
	}
	if _, ok := d.BankSoal.(pengelolaBankMassal); ok {
		data.BisaKeBank = true
		data.TautBankUjian = fmt.Sprintf("%s/bank-soal?untuk=%d&mapel=%d", awal, data.Ujian.ID, data.Ujian.MapelID)
	}
	if v, ok := d.KelolaUjian.(verifikatorSoal); ok && data.Ujian.ID != 0 {
		if j, err := v.HitungSoal(context.Background(), pelaku, data.Ujian.ID); err == nil {
			pv := susunPanelVerifikasi(data.Ujian, j, pelaku, awal, sekarangTampil(d))
			data.Verifikasi = &pv
			data.Terkunci = pv.Terkunci
		} else if d.Log != nil {
			d.Log.Error("hitung soal panel verifikasi", "err", err)
		}
	}
	if tab, err := muatTabUjian(context.Background(), d, pelaku, awal, data.Ujian, "Soal", ""); err == nil {
		data.dataTabUjian = tab
	} else if d.Log != nil {
		d.Log.Error("muat tab bank soal", "err", err)
	}
	data.Layout = Layout{
		Judul:  "Soal ujian",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah:  remahStaf(awal, Remah{Label: "Daftar ujian", Href: awal + "/ujian"}, Remah{Label: data.Ujian.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, data.Ujian.ID)}, Remah{Label: "Soal ujian"}),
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

func soalDiDaftar(daftar []barisSoal, id uint64) (bank.Soal, bool) {
	for _, s := range daftar {
		if s.ID == id {
			return s.Soal, true
		}
	}
	return bank.Soal{}, false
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
			for _, o := range b.Opsi {
				if o.Gambar != "" {
					b.AdaGambarOpsi = true
					break
				}
			}
			if err := json.Unmarshal(s.Kunci, &b.KunciPG); err != nil {
				return nil, fmt.Errorf("decode kunci soal %d: %w", s.ID, err)
			}
		} else if s.Tipe == bank.TipeBenarSalah {
			var k string
			if err := json.Unmarshal(s.Kunci, &k); err != nil {
				return nil, fmt.Errorf("decode kunci benar/salah %d: %w", s.ID, err)
			}
			if k == bank.KunciBenar {
				b.KunciBenarSalah = "Benar"
			} else if k == bank.KunciSalah {
				b.KunciBenarSalah = "Salah"
			}
		} else if s.Tipe == bank.TipeMenjodohkan {
			b.BisaEdit = true
			var opsi bank.OpsiJodoh
			var kunci bank.KunciJodoh
			if err := json.Unmarshal(s.Opsi, &opsi); err != nil {
				return nil, fmt.Errorf("decode opsi menjodohkan %d: %w", s.ID, err)
			}
			if err := json.Unmarshal(s.Kunci, &kunci); err != nil {
				return nil, fmt.Errorf("decode kunci menjodohkan %d: %w", s.ID, err)
			}
			kanan := make(map[string]string, len(opsi.Kanan))
			terpakai := make(map[string]bool, len(opsi.Kiri))
			for _, item := range opsi.Kanan {
				kanan[item.ID] = item.Teks
			}
			for _, item := range opsi.Kiri {
				terpakai[kunci[item.ID]] = true
				b.Pasangan = append(b.Pasangan, pasanganRingkas{Kiri: item.Teks, Kanan: kanan[kunci[item.ID]]})
			}
			for _, item := range opsi.Kanan {
				if !terpakai[item.ID] {
					b.Pengecoh = append(b.Pengecoh, item.Teks)
				}
			}
		} else if s.Tipe == bank.TipeEssayKertas {
			b.BisaEdit = true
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
	case bank.TipeBenarSalah:
		return "Benar/salah"
	case bank.TipeEssayKetik:
		return "Essay ketik"
	default:
		return string(t)
	}
}

func tipeFormSoal(raw string) (bank.Tipe, bool) {
	if raw == "" || raw == string(bank.TipePG) {
		return bank.TipePG, true
	}
	if raw == string(bank.TipeMenjodohkan) {
		return bank.TipeMenjodohkan, true
	}
	if raw == string(bank.TipeEssayKertas) {
		return bank.TipeEssayKertas, true
	}
	return "", false
}

func inisialisasiFormSoal(data *dataSoal, awal string, tambah bool, tipe bank.Tipe) {
	data.DialogFormBuka = true
	data.FormTambah = tambah
	data.FormTipe = tipe
	data.FormAction = fmt.Sprintf("%s/ujian/%d/soal", awal, data.Ujian.ID)
	data.FormArah = "ltr"
	data.FormBobot = "2.00"
	if tipe == bank.TipeMenjodohkan {
		data.FormKiri = []itemJodohForm{{ID: "k1"}}
		data.FormKanan = []itemJodohForm{{ID: "n1"}}
		data.FormKunciJodoh = []string{""}
		data.GalatKunciJodoh = []string{""}
	}
}

func isiFormSoal(data *dataSoal, s bank.Soal) bool {
	if s.Tipe != bank.TipePG && s.Tipe != bank.TipeMenjodohkan && s.Tipe != bank.TipeEssayKertas {
		return false
	}
	data.FormTipe = s.Tipe
	data.FormPertanyaan = s.Pertanyaan
	if gambar.NamaSah(s.Gambar) {
		data.FormGambar = s.Gambar
	}
	data.FormArah = s.ArahTeks
	data.FormBobot = formatBobotForm(s.BobotSeratus)
	if s.Tipe == bank.TipeEssayKertas {
		return true
	}
	if s.Tipe == bank.TipeMenjodohkan {
		var opsi bank.OpsiJodoh
		var kunci bank.KunciJodoh
		if err := json.Unmarshal(s.Opsi, &opsi); err != nil {
			return false
		}
		if err := json.Unmarshal(s.Kunci, &kunci); err != nil {
			return false
		}
		for _, item := range opsi.Kiri {
			data.FormKiri = append(data.FormKiri, itemJodohForm{ID: item.ID, Teks: item.Teks})
			data.FormKunciJodoh = append(data.FormKunciJodoh, kunci[item.ID])
		}
		for _, item := range opsi.Kanan {
			data.FormKanan = append(data.FormKanan, itemJodohForm{ID: item.ID, Teks: item.Teks})
		}
		data.GalatKunciJodoh = make([]string, len(data.FormKiri))
		return true
	}
	if err := json.Unmarshal(s.Kunci, &data.FormKunci); err != nil {
		return false
	}
	var opsi []bank.OpsiPG
	if json.Unmarshal(s.Opsi, &opsi) != nil || len(opsi) < 4 || len(opsi) > len(data.FormOpsi) {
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

func bacaDasarFormSoal(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	data.FormPertanyaan = r.PostForm.Get("pertanyaan")
	data.FormArah = r.PostForm.Get("arah_teks")
	if data.FormArah == "" {
		data.FormArah = "ltr"
	}
	data.FormBobot = strings.TrimSpace(r.PostForm.Get("bobot"))
	if data.FormBobot == "" {
		data.FormBobot = "2.00"
	}
	for i, id := range bank.IDOpsiPGMaks {
		data.FormOpsi[i] = r.PostForm.Get("opsi_" + id)
	}
	masukan := bank.MasukanSoal{Tipe: data.FormTipe, Pertanyaan: data.FormPertanyaan, ArahTeks: data.FormArah}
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
	return masukan, data.GalatPertanyaan == "" && data.GalatArah == "" && data.GalatBobot == ""
}

func bacaFormPG(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	masukan, validDasar := bacaDasarFormSoal(r, data)
	data.FormKunci = r.PostForm.Get("kunci")
	masukan.Tipe = bank.TipePG
	masukan.Kunci = json.RawMessage(strconv.Quote(data.FormKunci))
	opsi := make([]bank.OpsiPG, 0, len(bank.IDOpsiPGMaks))
	kunciAda := false
	for i, id := range bank.IDOpsiPGMaks {
		kosong := utf8.RuneCountInString(strings.TrimSpace(data.FormOpsi[i])) < 1
		if kosong && i >= len(bank.IDOpsiPG) {
			continue // opsi E boleh kosong
		}
		if kosong {
			data.GalatOpsi[i] = "Opsi wajib diisi."
		}
		opsi = append(opsi, bank.OpsiPG{ID: id, Teks: data.FormOpsi[i]})
		kunciAda = kunciAda || data.FormKunci == id
	}
	var errJSON error
	masukan.Opsi, errJSON = json.Marshal(opsi)
	if errJSON != nil {
		data.GalatUmum = "Form soal tidak dapat diproses."
		return masukan, false
	}
	if !kunciAda {
		data.GalatKunci = "Pilih kunci jawaban dari opsi yang terisi."
	}
	if !validDasar || data.GalatKunci != "" {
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

func idJodohSah(id string) bool {
	if len(id) < 1 || len(id) > bank.MaksPanjangIDItem {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func formItems(ids, teks []string) []itemJodohForm {
	n := len(ids)
	if len(teks) > n {
		n = len(teks)
	}
	if n == 0 {
		n = 1
	}
	if n > bank.MaksPasangan+1 {
		n = bank.MaksPasangan + 1
	}
	items := make([]itemJodohForm, n)
	for i := range items {
		if i < len(ids) {
			items[i].ID = ids[i]
		}
		if i < len(teks) {
			items[i].Teks = teks[i]
		}
	}
	return items
}

func bacaFormJodoh(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	masukan, validDasar := bacaDasarFormSoal(r, data)
	masukan.Tipe = bank.TipeMenjodohkan
	data.FormKiri = formItems(r.PostForm["kiri_id"], r.PostForm["kiri_teks"])
	data.FormKanan = formItems(r.PostForm["kanan_id"], r.PostForm["kanan_teks"])
	data.FormKunciJodoh = append([]string(nil), r.PostForm["kunci"]...)
	for len(data.FormKunciJodoh) < len(data.FormKiri) {
		data.FormKunciJodoh = append(data.FormKunciJodoh, "")
	}
	if len(data.FormKunciJodoh) > len(data.FormKiri) {
		data.FormKunciJodoh = data.FormKunciJodoh[:len(data.FormKiri)]
	}
	data.GalatKunciJodoh = make([]string, len(data.FormKiri))

	if len(r.PostForm["kiri_id"]) < 1 || len(r.PostForm["kiri_id"]) > bank.MaksPasangan {
		validDasar = false
		data.GalatUmum = "Jumlah baris kiri harus 1 sampai 50."
	}
	if len(r.PostForm["kanan_id"]) < 1 || len(r.PostForm["kanan_id"]) > bank.MaksPasangan {
		validDasar = false
		data.GalatUmum = "Jumlah baris kanan harus 1 sampai 50."
	}
	terpakai := map[string]bool{}
	for _, it := range data.FormKiri {
		if id := strings.TrimSpace(it.ID); id != "" {
			terpakai[id] = true
		}
	}
	for _, it := range data.FormKanan {
		if id := strings.TrimSpace(it.ID); id != "" {
			terpakai[id] = true
		}
	}
	isiID := func(items []itemJodohForm, awalan string) {
		n := 1
		for i := range items {
			if strings.TrimSpace(items[i].ID) != "" {
				continue
			}
			for terpakai[fmt.Sprintf("%s%d", awalan, n)] {
				n++
			}
			id := fmt.Sprintf("%s%d", awalan, n)
			items[i].ID = id
			terpakai[id] = true
			n++
		}
	}
	isiID(data.FormKiri, "k")
	isiID(data.FormKanan, "n")
	seen := map[string]bool{}
	for i := range data.FormKiri {
		if !idJodohSah(data.FormKiri[i].ID) {
			data.FormKiri[i].GalatID = "ID 1 sampai 8 karakter: huruf kecil atau angka."
			validDasar = false
		} else if seen[data.FormKiri[i].ID] {
			data.FormKiri[i].GalatID = "ID harus unik."
			validDasar = false
		} else {
			seen[data.FormKiri[i].ID] = true
		}
		if n := utf8.RuneCountInString(strings.TrimSpace(data.FormKiri[i].Teks)); n < 1 || n > bank.MaksTeksJodoh {
			data.FormKiri[i].GalatTeks = "Teks wajib diisi, maksimal 500 karakter."
			validDasar = false
		}
	}
	kanan := map[string]bool{}
	for i := range data.FormKanan {
		if !idJodohSah(data.FormKanan[i].ID) {
			data.FormKanan[i].GalatID = "ID 1 sampai 8 karakter: huruf kecil atau angka."
			validDasar = false
		} else if seen[data.FormKanan[i].ID] || kanan[data.FormKanan[i].ID] {
			data.FormKanan[i].GalatID = "ID harus unik di kedua sisi."
			validDasar = false
		} else {
			seen[data.FormKanan[i].ID] = true
			kanan[data.FormKanan[i].ID] = true
		}
		if n := utf8.RuneCountInString(strings.TrimSpace(data.FormKanan[i].Teks)); n < 1 || n > bank.MaksTeksJodoh {
			data.FormKanan[i].GalatTeks = "Teks wajib diisi, maksimal 500 karakter."
			validDasar = false
		}
	}

	opsi := bank.OpsiJodoh{Kiri: make([]bank.ItemJodoh, len(data.FormKiri)), Kanan: make([]bank.ItemJodoh, len(data.FormKanan))}
	for i, item := range data.FormKiri {
		opsi.Kiri[i] = bank.ItemJodoh{ID: item.ID, Teks: item.Teks}
		if i >= len(data.FormKunciJodoh) || data.FormKunciJodoh[i] == "" || !kanan[data.FormKunciJodoh[i]] {
			data.GalatKunciJodoh[i] = "Pilih pasangan kanan yang tersedia."
			validDasar = false
		}
	}
	for i, item := range data.FormKanan {
		opsi.Kanan[i] = bank.ItemJodoh{ID: item.ID, Teks: item.Teks}
	}
	kunci := make(bank.KunciJodoh, len(data.FormKiri))
	for i, item := range data.FormKiri {
		if i < len(data.FormKunciJodoh) && data.FormKunciJodoh[i] != "" {
			kunci[item.ID] = data.FormKunciJodoh[i]
		}
	}
	var err error
	masukan.Opsi, err = json.Marshal(opsi)
	if err != nil {
		data.GalatUmum = "Form soal tidak dapat diproses."
		return masukan, false
	}
	masukan.Kunci, err = json.Marshal(kunci)
	if err != nil {
		data.GalatUmum = "Form soal tidak dapat diproses."
		return masukan, false
	}
	for _, item := range data.FormKiri {
		if item.GalatID != "" || item.GalatTeks != "" {
			data.GalatUmum = "Periksa pasangan kiri dan kanan."
		}
	}
	for _, item := range data.FormKanan {
		if item.GalatID != "" || item.GalatTeks != "" {
			data.GalatUmum = "Periksa pasangan kiri dan kanan."
		}
	}
	for _, item := range data.GalatKunciJodoh {
		if item != "" {
			data.GalatUmum = "Periksa kunci setiap baris kiri."
		}
	}
	if !validDasar {
		if data.GalatUmum == "" {
			data.GalatUmum = "Periksa isian soal dan pasangan."
		}
		return masukan, false
	}
	return masukan, true
}

func bacaFormEssay(r *http.Request, data *dataSoal) (bank.MasukanSoal, bool) {
	masukan, validDasar := bacaDasarFormSoal(r, data)
	masukan.Tipe = bank.TipeEssayKertas
	if !validDasar {
		data.GalatUmum = "Periksa isian soal."
		return masukan, false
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
		kode := r.URL.Query().Get("pesan")
		data := dataSoal{PesanSukses: pesanSoalMap[kode]}
		if data.PesanSukses == "" {
			if strings.HasPrefix(kode, "galat-") {
				data.GalatBank = pesanVerifikasi[kode]
			} else {
				data.PesanSukses = pesanVerifikasi[kode]
			}
		}
		if !muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
			return
		}
		q := r.URL.Query()
		switch {
		case q.Get("tambah") == "1":
			tipe, ok := tipeFormSoal(q.Get("tipe"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			inisialisasiFormSoal(&data, awal, true, tipe)
		case q.Get("ubah") != "":
			id, ok := parseIDKelas(q.Get("ubah"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			found := false
			for _, s := range data.Daftar {
				if s.ID == id && isiFormSoal(&data, s.Soal) {
					data.DialogFormBuka = true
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

// pembacaBaris dipenuhi *sql.DB (diisi cmd/server lewat Deps.Aktivitas).
type pembacaBaris interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// siswaBerhakGambar benar bila nama gambar dipakai soal pada ujian yang siswa itu
// punya sesi_ujian-nya yang sudah dimulai. Nama divalidasi lebih dulu (hex + ekstensi,
// tanpa wildcard LIKE) dan semua nilai diikat sebagai parameter. Gagal tertutup:
// tanpa handle DB, siswa tidak berhak.
func siswaBerhakGambar(ctx context.Context, d Deps, siswaID uint64, nama string) (bool, error) {
	q, ok := d.Aktivitas.(pembacaBaris)
	if !ok || !gambar.NamaSah(nama) {
		return false, nil
	}
	var ada bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (
SELECT 1 FROM soal s JOIN sesi_ujian su ON su.ujian_id = s.ujian_id
WHERE su.siswa_id = ? AND su.status IN ('sedang_ujian','keluar_paksa','selesai')
AND (s.gambar = ? OR CAST(s.opsi AS CHAR) LIKE ?))`,
		siswaID, nama, `%"`+nama+`"%`).Scan(&ada)
	return ada, err
}

func tanganiGambarSoal(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Error(w, "Masuk untuk melihat gambar", http.StatusUnauthorized)
			return
		}
		nama := r.PathValue("nama")
		if pelaku.Peran == auth.PeranSiswa {
			berhak, err := siswaBerhakGambar(r.Context(), d, pelaku.ID, nama)
			if err != nil {
				if d.Log != nil {
					d.Log.Error("cek hak gambar soal", "err", err)
				}
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if !berhak {
				http.NotFound(w, r)
				return
			}
		}
		f, err := d.GambarSoal.Buka(nama)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, gambar.ErrInput) {
				http.NotFound(w, r)
				return
			}
			if d.Log != nil {
				d.Log.Error("buka gambar soal", "err", err)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer f.Close()
		jenis := "image/png"
		if strings.HasSuffix(nama, ".jpg") {
			jenis = "image/jpeg"
		}
		w.Header().Set("Content-Type", jenis)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.Header().Add("Vary", "Cookie")
		http.ServeContent(w, r, nama, time.Time{}, f)
	}
}

func simpanGambarSoal(r *http.Request, d Deps, m *bank.MasukanSoal) error {
	m.HapusGambar = r.PostForm.Get("hapus_gambar") == "1"
	if r.MultipartForm == nil || len(r.MultipartForm.File["gambar"]) == 0 {
		return nil
	}
	if d.GambarSoal == nil || len(r.MultipartForm.File["gambar"]) != 1 {
		return gambar.ErrInput
	}
	f, _, err := r.FormFile("gambar")
	if err != nil {
		return fmt.Errorf("buka unggahan soal: %w", err)
	}
	defer f.Close()
	m.Gambar, err = d.GambarSoal.Simpan(r.Context(), f)
	m.HapusGambar = false
	return err
}

func tanganiSoalSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		data := dataSoal{dataTabUjian: dataTabUjian{Ujian: ujian.Ujian{ID: id}}, FormTambah: tambah, FormTipe: bank.TipePG}
		if !muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, gambar.MaksByte+(1<<20))
		var errForm error
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			errForm = r.ParseMultipartForm(gambar.MaksByte)
			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}
		} else {
			errForm = r.ParseForm()
		}
		if errForm != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		data.FormAction = fmt.Sprintf("%s/ujian/%d/soal", awal, id)
		if tambah {
			tipe, validTipe := tipeFormSoal(r.PostForm.Get("tipe"))
			if !validTipe {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			data.FormTipe = tipe
		} else {
			soalID, valid := parseIDKelas(r.PathValue("soalID"))
			soal, ada := soalDiDaftar(data.Daftar, soalID)
			tipe := soal.Tipe
			if !valid || !ada || (tipe != bank.TipePG && tipe != bank.TipeMenjodohkan && tipe != bank.TipeEssayKertas) {
				// Domain Ubah mengganti tipe tanpa syarat; hanya tipe editor yang didukung boleh diubah.
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.FormTipe = tipe
			if gambar.NamaSah(soal.Gambar) {
				data.FormGambar = soal.Gambar
			}
			data.FormAction = fmt.Sprintf("%s/ujian/%d/soal/%d", awal, id, soalID)
		}
		data.DialogFormBuka = true
		var m bank.MasukanSoal
		var valid bool
		if data.FormTipe == bank.TipeMenjodohkan {
			m, valid = bacaFormJodoh(r, &data)
		} else if data.FormTipe == bank.TipeEssayKertas {
			m, valid = bacaFormEssay(r, &data)
		} else {
			m, valid = bacaFormPG(r, &data)
		}
		data.HapusGambar = r.PostForm.Get("hapus_gambar") == "1"
		if !valid {
			renderSoal(w, d, pelaku, awal, http.StatusBadRequest, &data)
			return
		}
		if err := simpanGambarSoal(r, d, &m); err != nil {
			if errors.Is(err, gambar.ErrInput) {
				data.GalatGambar = "Gunakan gambar JPEG atau PNG yang valid, maksimal 2 MiB."
				renderSoal(w, d, pelaku, awal, http.StatusBadRequest, &data)
			} else {
				jawabGalatSoal(w, d, err, "simpan gambar soal")
			}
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
		if m.Gambar != "" {
			switch {
			case errors.Is(err, bank.ErrInputSoal), errors.Is(err, bank.ErrSoalTerkunci),
				errors.Is(err, bank.ErrSoalTidakAda), errors.Is(err, akses.ErrTidakBerwenang):
				if gagal := d.GambarSoal.Hapus(m.Gambar); gagal != nil && d.Log != nil {
					d.Log.Error("bersihkan unggahan soal yang ditolak", "err", gagal)
				}
			default:
				// Kegagalan commit bisa ambigu. Pertahankan berkas agar rujukan yang sudah tersimpan tetap dapat dibuka.
				if d.Log != nil {
					d.Log.Error("unggahan soal memerlukan pemeriksaan rujukan", "gambar", m.Gambar, "err", err)
				}
			}
		}

		status, lanjut := jawabGalatSoal(w, d, err, "simpan bank soal")
		if !lanjut {
			return
		}
		if errors.Is(err, bank.ErrSoalTerkunci) {
			data.GalatUmum = bank.PesanTerkunci(err)
		} else {
			data.GalatUmum = "Periksa isian soal dan opsi."
			if data.FormTipe == bank.TipeEssayKertas {
				data.GalatUmum = "Periksa isian soal."
			}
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
		if errors.Is(err, bank.ErrSoalTerkunci) {
			data.GalatHapus = bank.PesanTerkunci(err)
		}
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
				if errors.Is(err, bank.ErrSoalTerkunci) {
					data := dataSoal{GalatBank: bank.PesanTerkunci(err)}
					if muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
						renderSoal(w, d, pelaku, awal, http.StatusConflict, &data)
					}
					return
				}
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
