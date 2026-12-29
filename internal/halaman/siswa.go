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
	"siswa-dibuat":      "Siswa ditambahkan",
	"siswa-diubah":      "Data siswa diperbarui",
	"siswa-dihapus":     "Siswa dihapus",
	"siswa-lulus":       "Siswa kelas 9 diluluskan",
	"siswa-batal-lulus": "Kelulusan dibatalkan. Siswa kembali aktif di kelas terakhirnya",
	"siswa-massal":      "Aksi massal diterapkan",
	"nomor-terisi":      "Nomor peserta tersimpan",
}

// urlSiswaTanpaNomor membuka Data siswa tersaring pada siswa aktif tanpa nomor peserta (MS-10).
const urlSiswaTanpaNomor = "/admin/siswa?nomor=kosong&status=aktif"

// nilaiTanpaNomor adalah nilai parameter "nomor" untuk saringan tanpa nomor peserta.
const nilaiTanpaNomor = "kosong"

type barisSiswa struct {
	Nomor    int
	URLUbah  string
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
	DaftarKelas      []master.Kelas
	TanpaKelas       bool
	Daftar           []barisSiswa
	Total            int
	MulaiNomor       int
	AkhirNomor       int
	HalamanAktif     int
	JumlahHalaman    int
	AdaSebelumnya    bool
	AdaBerikutnya    bool
	URLSebelumnya    string
	URLBerikutnya    string
	DaftarHalaman    []tautanHalaman
	Filter           master.FilterSiswa
	AdaFilter        bool
	GalatCari        string
	PesanSukses      string
	ImporBuka        bool
	URLTambah        string
	URLHapusFilter   string
	URLEksporPDF     string
	URLEksporXLSX    string
	KepalaNIS        kepalaUrut
	KepalaNama       kepalaUrut
	KepalaKelas      kepalaUrut
	KepalaStatus     kepalaUrut
	DialogFormBuka   bool
	FormModeTambah   bool
	FormAction       string
	FormNIS          string
	FormNama         string
	FormJenisKelamin string
	FormKelasID      uint64
	FormAktif        bool
	GalatUmum        string
	GalatNIS         string

	GalatNama         string
	GalatJenisKelamin string
	GalatKelas        string
	DialogHapusBuka   bool
	HapusID           uint64
	HapusNama         string
	GalatHapus        string
	GalatMassal       string
	MassalAksi        string
	MassalJumlah      int
	MassalTerpilih    map[uint64]bool
	TanpaNomor        int  // siswa aktif tanpa nomor peserta (MS-10)
	BisaIsiNomor      bool // jalur unduh lalu unggah nomor tersedia
	URLTanpaNomor     string
}

// kunciUrutSiswa adalah kunci urut yang sah pada URL; "kelas" = bawaan.
var kunciUrutSiswa = []string{"kelas", "nis", "nama", "status"}

// bacaFilterSiswa membaca filter daftar lewat ambil (query GET atau field f_* pada POST). Nilai yang
// tidak dikenal dibuang dan dilaporkan sebagai pesan galat.
func bacaFilterSiswa(ambil func(string) string) (master.FilterSiswa, string) {
	nilai := func(n string) string { return strings.TrimSpace(ambil(n)) }
	f := master.FilterSiswa{Cari: nilai("cari"), Halaman: 1}
	f.KelasID, _ = parseIDKelas(nilai("kelas"))
	if hal, err := strconv.Atoi(nilai("hal")); err == nil && hal > 1 {
		f.Halaman = hal
	}
	galat := ""
	if utf8.RuneCountInString(f.Cari) > master.MaksRuneCari {
		f.Cari = ""
		galat = fmt.Sprintf("Pencarian maksimal %d karakter.", master.MaksRuneCari)
	}
	switch nilai("nomor") {
	case "":
	case nilaiTanpaNomor:
		f.TanpaNomor = true
	default:
		galat = "Filter tidak dikenal."
	}
	switch s := nilai("status"); s {
	case "", master.StatusSiswaAktif, master.StatusSiswaNonaktif, master.StatusSiswaLulus:
		f.Status = s
	default:
		galat = "Filter tidak dikenal."
	}
	if u := nilai("urut"); u != "" && u != kunciUrutSiswa[0] {
		if berisi(kunciUrutSiswa, u) {
			f.Urut = u
		} else {
			galat = "Kolom urut tidak dikenal."
		}
	}
	switch nilai("arah") {
	case "", "naik":
	case "turun":
		f.Turun = true
	default:
		galat = "Arah urut tidak dikenal."
	}
	return f, galat
}

// filterSiswaPOST membaca filter daftar yang dibawa formulir; nilai rusak cukup dibuang.
func filterSiswaPOST(r *http.Request) master.FilterSiswa {
	f, _ := bacaFilterSiswa(func(n string) string { return r.PostFormValue("f_" + n) })
	return f
}

// kepalaSiswa membuat header kolom yang bisa diurut dengan filter lain dipertahankan.
func kepalaSiswa(f master.FilterSiswa, kunci, label string) kepalaUrut {
	h := kepalaUrut{Label: label, Arah: "none"}
	if kunci == kunciUrutSiswa[0] {
		kunci = ""
	}
	tuju := f
	tuju.Urut, tuju.Turun, tuju.Halaman = kunci, false, 1
	if f.Urut == kunci {
		h.Arah, tuju.Turun = "ascending", !f.Turun
		if f.Turun {
			h.Arah = "descending"
		}
	}
	h.Href = urlSiswa(tuju)
	return h
}

func queryFilterSiswa(f master.FilterSiswa) url.Values {
	v := url.Values{}
	if f.Cari != "" {
		v.Set("cari", f.Cari)
	}
	if f.KelasID > 0 {
		v.Set("kelas", strconv.FormatUint(f.KelasID, 10))
	}
	if f.Status != "" {
		v.Set("status", f.Status)
	}
	if f.TanpaNomor {
		v.Set("nomor", nilaiTanpaNomor)
	}
	if f.Urut != "" {
		v.Set("urut", f.Urut)
	}
	if f.Turun {
		v.Set("arah", arahTeks(true))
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

func validasiFormSiswa(nisRaw, namaRaw, jkRaw, kelasRaw string, daftarKelas []master.Kelas) (master.MasukanSiswa, string, string, string, string) {
	nis := strings.TrimSpace(nisRaw)
	nama := strings.TrimSpace(namaRaw)
	jk, jkSah := master.NormalisasiJenisKelamin(jkRaw)
	kelasID, _ := parseIDKelas(strings.TrimSpace(kelasRaw))

	var gNIS, gNama, gJK, gKelas string
	if !master.NISSah(nis) {
		gNIS = "Nomor peserta wajib diisi, 1-32 karakter: huruf, angka, titik, garis miring, atau tanda hubung."
	}
	if n := utf8.RuneCountInString(nama); n < 1 || n > master.MaksRuneNamaSiswa {
		gNama = fmt.Sprintf("Nama wajib diisi, maksimal %d karakter.", master.MaksRuneNamaSiswa)
	}
	if !jkSah {
		gJK = "Pilih jenis kelamin yang sah."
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
	return master.MasukanSiswa{
		NomorPeserta: &nis,
		Nama:         nama,
		JenisKelamin: jk,
		KelasID:      kelasID,
	}, gNIS, gNama, gJK, gKelas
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
	data.AdaFilter = data.Filter.KelasID > 0 || data.Filter.Cari != "" || data.Filter.Status != "" || data.Filter.TanpaNomor
	data.TanpaNomor = hasil.TanpaNomor
	_, data.BisaIsiNomor = d.Siswa.(pengisiNomor)
	data.URLTanpaNomor = urlSiswaTanpaNomor
	data.KepalaNIS = kepalaSiswa(data.Filter, "nis", "Nomor peserta")
	data.KepalaNama = kepalaSiswa(data.Filter, "nama", "Nama siswa")
	data.KepalaKelas = kepalaSiswa(data.Filter, "kelas", "Kelas")
	data.KepalaStatus = kepalaSiswa(data.Filter, "status", "Status")
	ekspor := data.Filter
	ekspor.Halaman = 1
	kueriEkspor := ""
	if v := queryFilterSiswa(ekspor); len(v) > 0 {
		kueriEkspor = "?" + v.Encode()
	}
	data.URLEksporPDF = "/admin/siswa/ekspor.pdf" + kueriEkspor
	data.URLEksporXLSX = "/admin/siswa/ekspor.xlsx" + kueriEkspor
	data.URLTambah = urlSiswa(data.Filter, "tambah", "1")
	data.URLHapusFilter = "/admin/siswa"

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
		filter, galatFilter := bacaFilterSiswa(q.Get)
		data := dataSiswa{
			Filter:      filter,
			PesanSukses: pesanSiswaMap[q.Get("pesan")],
			ImporBuka:   q.Get("impor") == "1",
			FormAction:  "/admin/siswa",
		}
		if galatFilter != "" {
			data.GalatCari = galatFilter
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
			data.FormNIS = s.NomorPeserta
			data.FormNama = s.Nama
			data.FormJenisKelamin = s.JenisKelamin
			data.FormKelasID = s.KelasID
			data.FormAktif = s.Aktif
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

		filter := filterSiswaPOST(r)

		daftarKelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas buat siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		nisRaw := r.PostFormValue("nomor_peserta")
		if !r.PostForm.Has("nomor_peserta") {
			nisRaw = r.PostFormValue("nis")
		}
		namaRaw := r.PostFormValue("nama")
		jkRaw := r.PostFormValue("jenis_kelamin")
		kelasRaw := r.PostFormValue("kelas_id")
		masukan, gNIS, gNama, gJK, gKelas := validasiFormSiswa(nisRaw, namaRaw, jkRaw, kelasRaw, daftarKelas)
		if gNIS != "" || gNama != "" || gJK != "" || gKelas != "" {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:            filter,
				DialogFormBuka:    true,
				FormModeTambah:    true,
				FormAction:        "/admin/siswa",
				FormNIS:           nisRaw,
				FormNama:          namaRaw,
				FormJenisKelamin:  jkRaw,
				FormKelasID:       masukan.KelasID,
				GalatNIS:          gNIS,
				GalatNama:         gNama,
				GalatJenisKelamin: gJK,
				GalatKelas:        gKelas,
			}, true)
			return
		}

		_, err = d.Siswa.BuatSiswa(r.Context(), pelaku.ID, masukan)
		if err == nil {
			http.Redirect(w, r, urlSiswa(filter, "pesan", "siswa-dibuat"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrNISDipakai) {
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, daftarKelas, dataSiswa{
				Filter:           filter,
				DialogFormBuka:   true,
				FormModeTambah:   true,
				FormAction:       "/admin/siswa",
				FormNIS:          nisRaw,
				FormNama:         namaRaw,
				FormJenisKelamin: jkRaw,
				FormKelasID:      masukan.KelasID,
				GalatNIS:         "Nomor peserta sudah terdaftar.",
			}, true)
			return
		}
		if errors.Is(err, master.ErrInputSiswa) {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:           filter,
				DialogFormBuka:   true,
				FormModeTambah:   true,
				FormAction:       "/admin/siswa",
				FormNIS:          nisRaw,
				FormNama:         namaRaw,
				FormJenisKelamin: jkRaw,
				FormKelasID:      masukan.KelasID,
				GalatUmum:        "Data siswa tidak sah. Periksa kembali isian Anda.",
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

		filter := filterSiswaPOST(r)

		daftarKelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat kelas ubah siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		action := fmt.Sprintf("/admin/siswa/%d", id)
		nisRaw := r.PostFormValue("nomor_peserta")
		if !r.PostForm.Has("nomor_peserta") {
			nisRaw = r.PostFormValue("nis")
		}
		namaRaw := r.PostFormValue("nama")
		jkRaw := r.PostFormValue("jenis_kelamin")
		kelasRaw := r.PostFormValue("kelas_id")
		aktif := r.PostFormValue("aktif") == "1"
		masukan, gNIS, gNama, gJK, gKelas := validasiFormSiswa(nisRaw, namaRaw, jkRaw, kelasRaw, daftarKelas)
		if gNIS != "" || gNama != "" || gJK != "" || gKelas != "" {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:            filter,
				DialogFormBuka:    true,
				FormModeTambah:    false,
				FormAction:        action,
				FormNIS:           nisRaw,
				FormNama:          namaRaw,
				FormJenisKelamin:  jkRaw,
				FormKelasID:       masukan.KelasID,
				FormAktif:         aktif,
				GalatNIS:          gNIS,
				GalatNama:         gNama,
				GalatJenisKelamin: gJK,
				GalatKelas:        gKelas,
			}, true)
			return
		}

		_, err = d.Siswa.UbahSiswa(r.Context(), pelaku.ID, id, masukan, aktif)
		if err == nil {
			http.Redirect(w, r, urlSiswa(filter, "pesan", "siswa-diubah"), http.StatusSeeOther)
			return
		}
		tampilGalatUbah := func(pesan string) {
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, daftarKelas, dataSiswa{
				Filter: filter, DialogFormBuka: true, FormAction: action, FormNIS: nisRaw, FormNama: namaRaw,
				FormJenisKelamin: jkRaw, FormKelasID: masukan.KelasID, FormAktif: aktif, GalatUmum: pesan,
			}, true)
		}
		if errors.Is(err, master.ErrSiswaSudahLulus) {
			tampilGalatUbah("Siswa ini sudah lulus. Pilih siswanya di daftar lalu jalankan aksi Batalkan kelulusan sebelum mengaktifkan atau memindahkannya.")
			return
		}
		var sedangUjian *master.SiswaMassalSedangUjianError
		if errors.As(err, &sedangUjian) {
			tampilGalatUbah(fmt.Sprintf("%s sedang ujian, jadi belum bisa dinonaktifkan. Selesaikan ujiannya dulu.", sedangUjian.Nama))
			return
		}
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrNISDipakai) {
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, daftarKelas, dataSiswa{
				Filter:           filter,
				DialogFormBuka:   true,
				FormModeTambah:   false,
				FormAction:       action,
				FormNIS:          nisRaw,
				FormNama:         namaRaw,
				FormJenisKelamin: jkRaw,
				FormKelasID:      masukan.KelasID,
				FormAktif:        aktif,
				GalatNIS:         "Nomor peserta sudah terdaftar.",
			}, true)
			return
		}
		if errors.Is(err, master.ErrInputSiswa) {
			renderHalamanSiswa(w, r, d, http.StatusBadRequest, pelaku, daftarKelas, dataSiswa{
				Filter:           filter,
				DialogFormBuka:   true,
				FormModeTambah:   false,
				FormAction:       action,
				FormNIS:          nisRaw,
				FormNama:         namaRaw,
				FormJenisKelamin: jkRaw,
				FormKelasID:      masukan.KelasID,
				FormAktif:        aktif,
				GalatUmum:        "Data siswa tidak sah. Periksa kembali isian Anda.",
			}, true)
			return
		}
		if d.Log != nil {
			d.Log.Error("ubah siswa", "id", id, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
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

		filter := filterSiswaPOST(r)

		err := d.Siswa.HapusSiswa(r.Context(), pelaku.ID, id)
		if err == nil {
			http.Redirect(w, r, urlSiswa(filter, "pesan", "siswa-dihapus"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrSiswaTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrSiswaPunyaSesi) || errors.Is(err, master.ErrSiswaSudahLulus) {
			pesan := "Siswa ini sudah pernah ujian, jadi tidak bisa dihapus. Nonaktifkan saja lewat Ubah."
			if errors.Is(err, master.ErrSiswaSudahLulus) {
				pesan = "Siswa ini sudah lulus, jadi datanya disimpan. Batalkan kelulusan dulu bila siswa ini salah diluluskan."
			}
			var nama string
			if s, errAmbil := d.Siswa.AmbilSiswa(r.Context(), id); errAmbil == nil {
				nama = s.Nama
			}
			renderHalamanSiswa(w, r, d, http.StatusConflict, pelaku, nil, dataSiswa{
				Filter:          filter,
				DialogHapusBuka: true,
				HapusID:         id,
				HapusNama:       nama,
				GalatHapus:      pesan,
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
		filter := filterSiswaPOST(r)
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
		err := d.Siswa.AksiMassalSiswa(r.Context(), pelaku.ID, ids, aksi, kelasID)
		if err == nil {
			pesan := "siswa-massal"
			if aksi == master.AksiSiswaLuluskan {
				pesan = "siswa-lulus"
			}
			if aksi == master.AksiSiswaBatalLulus {
				pesan = "siswa-batal-lulus"
			}
			http.Redirect(w, r, urlSiswa(filter, "pesan", pesan), http.StatusSeeOther)
			return
		}

		status := http.StatusInternalServerError
		pesan := "Aksi massal gagal. Coba lagi."
		switch {
		case errors.Is(err, master.ErrSiswaSudahLulus):
			status = http.StatusConflict
			pesan = "Siswa yang sudah lulus tidak dapat diaktifkan atau dipindahkan. Batalkan kelulusannya dulu."
		case errors.Is(err, master.ErrSiswaBelumLulus):
			status = http.StatusConflict
			pesan = "Ada siswa yang belum lulus. Pilih hanya siswa berstatus Lulus untuk membatalkan kelulusan."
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

// Tersembunyi membawa filter, urutan, dan halaman daftar ke setiap formulir agar kembali ke tampilan yang sama.
func (d dataSiswa) Tersembunyi() []map[string]any {
	v := queryFilterSiswa(d.Filter)
	out := make([]map[string]any, 0, len(v))
	for _, nama := range []string{"cari", "kelas", "nomor", "status", "urut", "arah", "hal"} {
		if nilai := v.Get(nama); nilai != "" {
			out = append(out, map[string]any{"Nama": "f_" + nama, "Nilai": nilai})
		}
	}
	return out
}
