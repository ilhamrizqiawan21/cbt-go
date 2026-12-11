package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

var pesanSiswaMap = map[string]string{
	"siswa-diubah":  "Data siswa diperbarui",
	"siswa-dihapus": "Siswa dihapus",
	"siswa-lulus":   "Siswa kelas 9 diluluskan",
	"siswa-massal":  "Aksi massal diterapkan",
}

type barisSiswa struct {
	Nomor    int
	URLUbah  string
	URLReset string
	URLHapus string
	master.Siswa
}

type tautanHalaman struct {
	Nomor int
	Href  string
	Aktif bool
}

type dataSiswa struct {
	Layout
	DaftarKelas     []master.Kelas
	TanpaKelas      bool
	Daftar          []barisSiswa
	Total           int
	MulaiNomor      int
	AkhirNomor      int
	HalamanAktif    int
	JumlahHalaman   int
	AdaSebelumnya   bool
	AdaBerikutnya   bool
	URLSebelumnya   string
	URLBerikutnya   string
	DaftarHalaman   []tautanHalaman
	Filter          master.FilterSiswa
	AdaFilter       bool
	GalatCari       string
	PesanSukses     string
	ImporBuka       bool
	URLTambah       string
	URLHapusFilter  string
	DialogFormBuka  bool
	FormModeTambah  bool
	FormAction      string
	FormNIS         string
	FormNama        string
	FormKelasID     uint64
	FormAktif       bool
	GalatUmum       string
	GalatNIS        string
	GalatNama       string
	GalatKelas      string
	GalatPIN        string
	DialogPinBuka   bool
	PinSiswaNama    string
	PinSiswaNIS     string
	PinMentah       string
	PinReset        bool
	URLPinSelesai   string
	DialogResetBuka bool
	ResetID         uint64
	ResetNama       string
	DialogHapusBuka bool
	HapusID         uint64
	HapusNama       string
	GalatHapus      string
	GalatMassal     string
	MassalPINBuka   bool
	MassalPIN       []master.SiswaTerimpor
	MassalLembar    [][]kartuTampil
	MassalAksi      string
	MassalJumlah    int
	MassalTerpilih  map[uint64]bool
}

func parseFilterSiswa(cariRaw, kelasRaw, halRaw string) (master.FilterSiswa, bool) {
	cari := strings.TrimSpace(cariRaw)
	cariSah := utf8.RuneCountInString(cari) <= master.MaksRuneCari
	kelasID, _ := parseIDKelas(strings.TrimSpace(kelasRaw))
	hal, err := strconv.Atoi(strings.TrimSpace(halRaw))
	if err != nil || hal < 1 {
		hal = 1
	}
	return master.FilterSiswa{
		KelasID: kelasID,
		Cari:    cari,
		Halaman: hal,
	}, cariSah
}

func queryFilterSiswa(f master.FilterSiswa) url.Values {
	v := url.Values{}
	if f.Cari != "" {
		v.Set("cari", f.Cari)
	}
	if f.KelasID > 0 {
		v.Set("kelas", strconv.FormatUint(f.KelasID, 10))
	}
	if f.Halaman > 1 {
		v.Set("hal", strconv.Itoa(f.Halaman))
	}
	return v
}

func urlSiswa(f master.FilterSiswa, ekstra ...string) string {
	v := queryFilterSiswa(f)
	for i := 0; i+1 < len(ekstra); i += 2 {
		if ekstra[i+1] != "" {
			v.Set(ekstra[i], ekstra[i+1])
		}
	}
	qs := v.Encode()
	if qs == "" {
		return "/admin/siswa"
	}
	return "/admin/siswa?" + qs
}

func buatTautanHalaman(f master.FilterSiswa, hal, jumlahHal int) []tautanHalaman {
	if jumlahHal <= 0 {
		return nil
	}
	awal := hal - 2
	if awal < 1 {
		awal = 1
	}
	akhir := awal + 4
	if akhir > jumlahHal {
		akhir = jumlahHal
		awal = akhir - 4
		if awal < 1 {
			awal = 1
		}
	}
	out := make([]tautanHalaman, 0, akhir-awal+1)
	for i := awal; i <= akhir; i++ {
		fHal := f
		fHal.Halaman = i
		out = append(out, tautanHalaman{
			Nomor: i,
			Href:  urlSiswa(fHal),
			Aktif: i == hal,
		})
	}
	return out
}

func validasiFormSiswa(nisRaw, namaRaw, kelasRaw, pinRaw string, wajibCekPIN bool, daftarKelas []master.Kelas) (master.MasukanSiswa, string, string, string, string) {
	nis := strings.TrimSpace(nisRaw)
	nama := strings.TrimSpace(namaRaw)
	kelasID, _ := parseIDKelas(strings.TrimSpace(kelasRaw))

	var gNIS, gNama, gKelas, gPIN string
	if !master.NISSah(nis) {
		gNIS = "NIS 1-32 karakter: huruf, angka, titik, garis miring, atau tanda hubung."
	}
	if n := utf8.RuneCountInString(nama); n < 1 || n > master.MaksRuneNamaSiswa {
		gNama = fmt.Sprintf("Nama wajib diisi, maksimal %d karakter.", master.MaksRuneNamaSiswa)
	}
	kelasAda := false
	for _, k := range daftarKelas {
		if k.ID == kelasID {
			kelasAda = true
			break
		}
	}
	if !kelasAda {
		gKelas = "Pilih kelas."
	}
	if wajibCekPIN && pinRaw != "" && !master.PINSah(pinRaw) {
		gPIN = "PIN harus 6 angka."
	}
	return master.MasukanSiswa{
		NIS:     nis,
		Nama:    nama,
		KelasID: kelasID,
		PIN:     pinRaw,
	}, gNIS, gNama, gKelas, gPIN
}

func renderHalamanSiswa(w http.ResponseWriter, r *http.Request, d Deps, status int, pelaku auth.Pelaku, daftarKelas []master.Kelas, data dataSiswa, muatDaftar bool) {
	if daftarKelas == nil {
		var err error
		daftarKelas, err = d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
	}

	var hasil master.HalamanSiswa
	if muatDaftar {
		var err error
		hasil, err = d.Siswa.DaftarSiswa(r.Context(), data.Filter)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("daftar siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		jumlahHal := (hasil.Total + master.UkuranHalaman - 1) / master.UkuranHalaman
		if jumlahHal > 0 && data.Filter.Halaman > jumlahHal {
			data.Filter.Halaman = jumlahHal
			hasil, err = d.Siswa.DaftarSiswa(r.Context(), data.Filter)
			if err != nil {
				if d.Log != nil {
					d.Log.Error("daftar siswa ulang", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
		}
	}

	jumlahHal := (hasil.Total + master.UkuranHalaman - 1) / master.UkuranHalaman
	baris := make([]barisSiswa, len(hasil.Siswa))
	awal := (data.Filter.Halaman-1)*master.UkuranHalaman + 1
	for i, s := range hasil.Siswa {
		idStr := strconv.FormatUint(s.ID, 10)
		baris[i] = barisSiswa{
			Nomor:    awal + i,
			URLUbah:  urlSiswa(data.Filter, "ubah", idStr),
			URLReset: urlSiswa(data.Filter, "reset", idStr),
			URLHapus: urlSiswa(data.Filter, "hapus", idStr),
			Siswa:    s,
		}
	}

	mulaiNomor, akhirNomor := 0, 0
	if hasil.Total > 0 && len(baris) > 0 {
		mulaiNomor = awal
		akhirNomor = awal + len(baris) - 1
	}

	var urlSeb, urlBer string
	if data.Filter.Halaman > 1 {
		fSeb := data.Filter
		fSeb.Halaman--
		urlSeb = urlSiswa(fSeb)
	}
	if jumlahHal > 0 && data.Filter.Halaman < jumlahHal {
		fBer := data.Filter
		fBer.Halaman++
		urlBer = urlSiswa(fBer)
	}

	data.Layout = Layout{
		Judul:  "Siswa",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/siswa"),
		Remah:  remahStaf("/admin", Remah{Label: "Siswa"}),
	}
	data.DaftarKelas = daftarKelas
	data.TanpaKelas = len(daftarKelas) == 0
	data.Daftar = baris
	data.Total = hasil.Total
	data.MulaiNomor = mulaiNomor
	data.AkhirNomor = akhirNomor
	data.HalamanAktif = data.Filter.Halaman
	data.JumlahHalaman = jumlahHal
	data.AdaSebelumnya = data.Filter.Halaman > 1
	data.AdaBerikutnya = jumlahHal > 0 && data.Filter.Halaman < jumlahHal
	data.URLSebelumnya = urlSeb
	data.URLBerikutnya = urlBer
	data.DaftarHalaman = buatTautanHalaman(data.Filter, data.Filter.Halaman, jumlahHal)
	data.AdaFilter = data.Filter.KelasID > 0 || data.Filter.Cari != ""
	data.URLTambah = urlSiswa(data.Filter, "tambah", "1")
	data.URLHapusFilter = "/admin/siswa"
	data.URLPinSelesai = urlSiswa(data.Filter)

	if err := d.Renderer.Render(w, status, "siswa", data); err != nil && d.Log != nil {
		d.Log.Error("render siswa", "err", err)
	}
}

func tanganiSiswaDaftar(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		filter, cariSah := parseFilterSiswa(q.Get("cari"), q.Get("kelas"), q.Get("hal"))
		data := dataSiswa{
			Filter:      filter,
			PesanSukses: pesanSiswaMap[q.Get("pesan")],
			ImporBuka:   q.Get("impor") == "1",
			FormAction:  "/admin/siswa",
		}
		if !cariSah {
			data.Filter.Cari = ""
			data.GalatCari = fmt.Sprintf("Pencarian maksimal %d karakter.", master.MaksRuneCari)
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, nil, data, false)
			return
		}

		if q.Get("tambah") == "1" {
			data.DialogFormBuka = true
			data.FormModeTambah = true
		} else if rawUbah := q.Get("ubah"); rawUbah != "" {
			id, valid := parseIDKelas(rawUbah)
			if !valid {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			s, err := d.Siswa.AmbilSiswa(r.Context(), id)
			if errors.Is(err, master.ErrSiswaTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil siswa ubah", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogFormBuka = true
			data.FormModeTambah = false
			data.FormAction = fmt.Sprintf("/admin/siswa/%d", s.ID)
			data.FormNIS = s.NIS
			data.FormNama = s.Nama
			data.FormKelasID = s.KelasID
			data.FormAktif = s.Aktif
		} else if rawReset := q.Get("reset"); rawReset != "" {
			id, valid := parseIDKelas(rawReset)
			if !valid {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			s, err := d.Siswa.AmbilSiswa(r.Context(), id)
			if errors.Is(err, master.ErrSiswaTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil siswa reset", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogResetBuka = true
			data.ResetID = s.ID
			data.ResetNama = s.Nama
		} else if rawHapus := q.Get("hapus"); rawHapus != "" {
			id, valid := parseIDKelas(rawHapus)
			if !valid {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			s, err := d.Siswa.AmbilSiswa(r.Context(), id)
			if errors.Is(err, master.ErrSiswaTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil siswa hapus", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogHapusBuka = true
			data.HapusID = s.ID
			data.HapusNama = s.Nama
		}

		renderHalamanSiswa(w, r, d, http.StatusOK, pelaku, nil, data, true)
	}
}

func tanganiSiswaBuat(d Deps) http.HandlerFunc {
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

		filter, cariSah := parseFilterSiswa(r.PostFormValue("f_cari"), r.PostFormValue("f_kelas"), r.PostFormValue("f_hal"))
		if !cariSah {
			filter.Cari = ""
		}

		daftarKelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas buat siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		nisRaw := r.PostFormValue("nis")
		namaRaw := r.PostFormValue("nama")
		kelasRaw := r.PostFormValue("kelas_id")
		pinRaw := r.PostFormValue("pin")
		masukan, gNIS, gNama, gKelas, gPIN := validasiFormSiswa(nisRaw, namaRaw, kelasRaw, pinRaw, true, daftarKelas)
		if gNIS != "" || gNama != "" || gKelas != "" || gPIN != "" {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/siswa",
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				GalatNIS:       gNIS,
				GalatNama:      gNama,
				GalatKelas:     gKelas,
				GalatPIN:       gPIN,
			}, true)
			return
		}

		siswa, pinTerbit, err := d.Siswa.BuatSiswa(r.Context(), pelaku.ID, masukan)
		if err == nil {
			w.Header().Set("Cache-Control", "no-store")
			renderHalamanSiswa(w, r, d, http.StatusOK, pelaku, daftarKelas, dataSiswa{
				Filter:        filter,
				DialogPinBuka: true,
				PinSiswaNama:  siswa.Nama,
				PinSiswaNIS:   siswa.NIS,
				PinMentah:     pinTerbit,
			}, true)
			return
		}
		if errors.Is(err, master.ErrNISDipakai) {
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/siswa",
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				GalatNIS:       "NIS sudah terdaftar.",
			}, true)
			return
		}
		if errors.Is(err, master.ErrInputSiswa) {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/siswa",
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				GalatUmum:      "Data siswa tidak sah. Periksa kembali isian Anda.",
			}, true)
			return
		}
		if d.Log != nil {
			d.Log.Error("buat siswa", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func tanganiSiswaUbah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, valid := parseIDKelas(r.PathValue("id"))
		if !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		filter, cariSah := parseFilterSiswa(r.PostFormValue("f_cari"), r.PostFormValue("f_kelas"), r.PostFormValue("f_hal"))
		if !cariSah {
			filter.Cari = ""
		}

		daftarKelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas ubah siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		action := fmt.Sprintf("/admin/siswa/%d", id)
		nisRaw := r.PostFormValue("nis")
		namaRaw := r.PostFormValue("nama")
		kelasRaw := r.PostFormValue("kelas_id")
		aktif := r.PostFormValue("aktif") == "1"
		masukan, gNIS, gNama, gKelas, _ := validasiFormSiswa(nisRaw, namaRaw, kelasRaw, "", false, daftarKelas)
		if gNIS != "" || gNama != "" || gKelas != "" {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				FormAktif:      aktif,
				GalatNIS:       gNIS,
				GalatNama:      gNama,
				GalatKelas:     gKelas,
			}, true)
			return
		}

		_, err = d.Siswa.UbahSiswa(r.Context(), pelaku.ID, id, masukan, aktif)
		if err == nil {
			http.Redirect(w, r, urlSiswa(filter, "pesan", "siswa-diubah"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrSiswaSudahLulus) {
			jawabGalatEssay(w, d, err, "ubah siswa lulus")
			return
		}
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrNISDipakai) {
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				FormAktif:      aktif,
				GalatNIS:       "NIS sudah terdaftar.",
			}, true)
			return
		}
		if errors.Is(err, master.ErrInputSiswa) {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:         filter,
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNIS:        nisRaw,
				FormNama:       namaRaw,
				FormKelasID:    masukan.KelasID,
				FormAktif:      aktif,
				GalatUmum:      "Data siswa tidak sah. Periksa kembali isian Anda.",
			}, true)
			return
		}
		if d.Log != nil {
			d.Log.Error("ubah siswa", "id", id, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func tanganiSiswaResetPIN(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, valid := parseIDKelas(r.PathValue("id"))
		if !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		filter, cariSah := parseFilterSiswa(r.PostFormValue("f_cari"), r.PostFormValue("f_kelas"), r.PostFormValue("f_hal"))
		if !cariSah {
			filter.Cari = ""
		}

		siswa, err := d.Siswa.AmbilSiswa(r.Context(), id)
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ambil siswa reset pin", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		pinBaru, err := d.Siswa.ResetPIN(r.Context(), pelaku.ID, id)
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("reset pin siswa", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if d.Pembatas != nil {
			d.Pembatas.BukaSiswa(siswa.NIS)
		}

		w.Header().Set("Cache-Control", "no-store")
		renderHalamanSiswa(w, r, d, http.StatusOK, pelaku, nil, dataSiswa{
			Filter:        filter,
			DialogPinBuka: true,
			PinSiswaNama:  siswa.Nama,
			PinSiswaNIS:   siswa.NIS,
			PinMentah:     pinBaru,
			PinReset:      true,
		}, true)
	}
}

func tanganiSiswaHapus(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, valid := parseIDKelas(r.PathValue("id"))
		if !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		filter, cariSah := parseFilterSiswa(r.PostFormValue("f_cari"), r.PostFormValue("f_kelas"), r.PostFormValue("f_hal"))
		if !cariSah {
			filter.Cari = ""
		}

		err := d.Siswa.HapusSiswa(r.Context(), pelaku.ID, id)
		if err == nil {
			http.Redirect(w, r, urlSiswa(filter, "pesan", "siswa-dihapus"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrSiswaSudahLulus) {
			jawabGalatEssay(w, d, err, "hapus siswa lulus")
			return
		}
		if errors.Is(err, master.ErrSiswaPunyaSesi) {
			var nama string
			if s, errAmbil := d.Siswa.AmbilSiswa(r.Context(), id); errAmbil == nil {
				nama = s.Nama
			}
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, nil, dataSiswa{
				Filter:          filter,
				DialogHapusBuka: true,
				HapusID:         id,
				HapusNama:       nama,
				GalatHapus:      "Siswa ini sudah pernah ujian, jadi tidak bisa dihapus. Nonaktifkan saja lewat Ubah.",
			}, true)
			return
		}
		if d.Log != nil {
			d.Log.Error("hapus siswa", "id", id, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func tanganiSiswaMassal(d Deps) http.HandlerFunc {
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
		filter, cariSah := parseFilterSiswa(r.PostFormValue("f_cari"), r.PostFormValue("f_kelas"), r.PostFormValue("f_hal"))
		if !cariSah {
			filter.Cari = ""
		}
		ids := make([]uint64, 0, len(r.Form["siswa_id"]))
		terpilih := make(map[uint64]bool, len(r.Form["siswa_id"]))
		for _, raw := range r.Form["siswa_id"] {
			id, valid := parseIDKelas(raw)
			if !valid {
				renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, nil, dataSiswa{Filter: filter, GalatMassal: "Pilihan siswa tidak sah.", MassalTerpilih: terpilih}, true)
				return
			}
			ids = append(ids, id)
			terpilih[id] = true
		}
		aksi := strings.TrimSpace(r.PostFormValue("aksi"))
		kelasID, _ := parseIDKelas(strings.TrimSpace(r.PostFormValue("kelas_id")))
		hasil, err := d.Siswa.AksiMassalSiswa(r.Context(), pelaku.ID, ids, aksi, kelasID)
		if err == nil {
			if aksi == master.AksiSiswaResetPIN {
				if d.Pembatas != nil {
					for _, s := range hasil.Siswa {
						d.Pembatas.BukaSiswa(s.NIS)
					}
				}
				namaSekolah := master.NamaSekolahBawaan
				if d.Sekolah != nil {
					namaSekolah = d.Sekolah.Nama()
				}
				w.Header().Set("Cache-Control", "no-store")
				renderHalamanSiswa(w, r, d, http.StatusOK, pelaku, nil, dataSiswa{
					Filter:        filter,
					MassalPINBuka: true,
					MassalPIN:     hasil.Siswa,
					MassalLembar:  susunLembar(namaSekolah, r.Host, hasil.Siswa),
					MassalAksi:    aksi,
					MassalJumlah:  len(hasil.Siswa),
				}, true)
				return
			}
			pesan := "siswa-massal"
			if aksi == master.AksiSiswaLuluskan {
				pesan = "siswa-lulus"
			}
			http.Redirect(w, r, urlSiswa(filter, "pesan", pesan), http.StatusSeeOther)
			return
		}

		status := http.StatusInternalServerError
		pesan := "Aksi massal gagal. Coba lagi."
		switch {
		case errors.Is(err, master.ErrSiswaSudahLulus):
			status = http.StatusConflict
			pesan = "Siswa yang sudah lulus tidak dapat diaktifkan atau dipindahkan."
		case errors.Is(err, master.ErrSiswaLulusTingkat):
			status = http.StatusBadRequest
			pesan = "Hanya siswa kelas 9 yang dapat diluluskan."
		case errors.Is(err, master.ErrAksiMassalInput), errors.Is(err, master.ErrAksiMassalBatas):
			status = http.StatusBadRequest
			pesan = "Periksa pilihan dan aksi siswa."
		case errors.Is(err, master.ErrKelasTidakAda):
			status = http.StatusNotFound
			pesan = "Kelas tujuan tidak ditemukan. Muat ulang daftar lalu coba lagi."
		case errors.Is(err, master.ErrSiswaTidakAda):
			status = http.StatusNotFound
			pesan = "Ada siswa yang tidak ditemukan. Muat ulang daftar lalu coba lagi."
		case errors.Is(err, master.ErrSiswaMassalSedangUjian):
			status = http.StatusConflict
			var konflik *master.SiswaMassalSedangUjianError
			if errors.As(err, &konflik) {
				pesan = fmt.Sprintf("%s sedang ujian. Selesaikan ujiannya dulu.", konflik.Nama)
			}
		default:
			if d.Log != nil {
				d.Log.Error("aksi massal siswa", "aksi", aksi, "jumlah", len(ids), "err", err)
			}
		}
		renderHalamanSiswa(w, r, d, status, pelaku, nil, dataSiswa{Filter: filter, GalatMassal: pesan, MassalTerpilih: terpilih}, true)
	}
}

// HapusTersembunyi membawa filter dan halaman daftar ke form hapus agar kembali ke tampilan yang sama.
func (d dataSiswa) HapusTersembunyi() []map[string]any {
	kelas := ""
	if d.Filter.KelasID > 0 {
		kelas = strconv.FormatUint(uint64(d.Filter.KelasID), 10)
	}
	return []map[string]any{
		{"Nama": "f_cari", "Nilai": d.Filter.Cari},
		{"Nama": "f_kelas", "Nilai": kelas},
		{"Nama": "f_hal", "Nilai": d.Filter.Halaman},
	}
}
