package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

var pesanKelasMap = map[string]string{
	"kelas-dibuat":  "Kelas ditambahkan",
	"kelas-diubah":  "Kelas diperbarui",
	"kelas-dihapus": "Kelas dihapus",
}

type barisKelas struct {
	Nomor int
	master.Kelas
}

type dataKelas struct {
	Layout
	Daftar          []barisKelas
	Total           int
	Tabel           tampilanKueri
	KepalaNama      kepalaUrut
	KepalaTingkat   kepalaUrut
	KepalaSiswa     kepalaUrut
	PesanSukses     string
	DialogFormBuka  bool
	FormModeTambah  bool
	FormAction      string
	FormNama        string
	FormTingkat     int
	GalatUmum       string
	GalatNama       string
	GalatTingkat    string
	DialogHapusBuka bool
	HapusID         uint64
	HapusNama       string
	GalatHapus      string
}

func parseIDKelas(s string) (uint64, bool) {
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, true
}

func validasiFormKelas(namaRaw, tingkatRaw string) (string, int, string, string) {
	nama := strings.TrimSpace(namaRaw)
	var galatNama, galatTingkat string
	if n := utf8.RuneCountInString(nama); n < 1 || n > master.MaksRuneNamaKelas {
		galatNama = fmt.Sprintf("Nama kelas wajib diisi, maksimal %d karakter.", master.MaksRuneNamaKelas)
	}
	tingkat, err := strconv.Atoi(strings.TrimSpace(tingkatRaw))
	if err != nil || tingkat < master.TingkatMin || tingkat > master.TingkatMaks {
		galatTingkat = "Pilih tingkat 7, 8, atau 9."
	}
	return nama, tingkat, galatNama, galatTingkat
}

var spesKelas = spesKueri{
	Urut:   []string{"tingkat", "nama", "siswa"},
	Saring: map[string][]string{"tingkat": {"7", "8", "9"}},
}

// terapkanKueriKelas menyaring (nama, tingkat) lalu mengurutkan; seri dipecah nama lalu id.
func terapkanKueriKelas(daftar []master.Kelas, k kueriTabel) []master.Kelas {
	hasil := make([]master.Kelas, 0, len(daftar))
	for _, kl := range daftar {
		if t := k.Saring.Get("tingkat"); t != "" && strconv.Itoa(kl.Tingkat) != t {
			continue
		}
		if cocokCari(k.Cari, kl.Nama) {
			hasil = append(hasil, kl)
		}
	}
	sort.SliceStable(hasil, func(i, j int) bool {
		a, b := hasil[i], hasil[j]
		var cmp int
		switch k.Urut {
		case "nama":
			cmp = strings.Compare(strings.ToLower(a.Nama), strings.ToLower(b.Nama))
		case "siswa":
			cmp = a.JumlahSiswa - b.JumlahSiswa
		default:
			cmp = a.Tingkat - b.Tingkat
		}
		if cmp != 0 {
			if k.Turun {
				return cmp > 0
			}
			return cmp < 0
		}
		if c := strings.Compare(strings.ToLower(a.Nama), strings.ToLower(b.Nama)); c != 0 {
			return c < 0
		}
		return a.ID < b.ID
	})
	return hasil
}

func renderHalamanKelas(w http.ResponseWriter, r *http.Request, d Deps, status int, pelaku auth.Pelaku, data dataKelas) {
	daftar, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return
	}

	kueri, galatKueri := bacaKueri(kueriAsal(r), spesKelas)
	hasil := terapkanKueriKelas(daftar, kueri)
	info := kueri.Halamani("/admin/kelas", len(hasil), master.UkuranHalaman)
	tampil := potongHalaman(hasil, info)
	baris := make([]barisKelas, len(tampil))
	for i, k := range tampil {
		baris[i] = barisKelas{Nomor: info.Awal + i + 1, Kelas: k}
	}
	pilih := &pilihanFilter{Nama: "tingkat", Label: "Saring tingkat", Semua: "Semua tingkat",
		Opsi: []opsiPilih{{"7", "Tingkat 7"}, {"8", "Tingkat 8"}, {"9", "Tingkat 9"}}}
	data.Total = len(hasil)
	data.Tabel = tampilanKueri{Kueri: kueri, Info: info, Galat: galatKueri, AdaFilter: kueri.AdaFilter(), TotalSemua: len(daftar),
		Bilah: kueri.Bilah("/admin/kelas", "f-cari-kelas", "Cari nama kelas", pilih, galatKueri)}
	data.KepalaTingkat = kueri.Kepala("/admin/kelas", "tingkat", "Tingkat")
	data.KepalaNama = kueri.Kepala("/admin/kelas", "nama", "Nama kelas")
	data.KepalaSiswa = kueri.Kepala("/admin/kelas", "siswa", "Jumlah siswa")
	if galatKueri != "" && status == http.StatusOK {
		status = http.StatusBadRequest
	}

	data.Layout = Layout{
		Judul:  "Kelas",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/kelas"),
		Remah:  remahStaf("/admin", Remah{Label: "Kelas"}),
	}
	data.Daftar = baris

	if err := d.Renderer.Render(w, status, "kelas", data); err != nil && d.Log != nil {
		d.Log.Error("render kelas", "err", err)
	}
}

func tanganiKelasDaftar(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		q := r.URL.Query()
		data := dataKelas{
			PesanSukses: pesanKelasMap[q.Get("pesan")],
			FormAction:  "/admin/kelas",
			FormTingkat: master.TingkatMin,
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
			k, err := d.Kelas.AmbilKelas(r.Context(), id)
			if errors.Is(err, master.ErrKelasTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil kelas ubah", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogFormBuka = true
			data.FormModeTambah = false
			data.FormAction = fmt.Sprintf("/admin/kelas/%d", k.ID)
			data.FormNama = k.Nama
			data.FormTingkat = k.Tingkat
		} else if rawHapus := q.Get("hapus"); rawHapus != "" {
			id, valid := parseIDKelas(rawHapus)
			if !valid {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			k, err := d.Kelas.AmbilKelas(r.Context(), id)
			if errors.Is(err, master.ErrKelasTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil kelas hapus", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogHapusBuka = true
			data.HapusID = k.ID
			data.HapusNama = k.Nama
		}

		renderHalamanKelas(w, r, d, http.StatusOK, pelaku, data)
	}
}

func tanganiKelasBuat(d Deps) http.HandlerFunc {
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

		namaRaw := r.PostFormValue("nama")
		tingkatRaw := r.PostFormValue("tingkat")
		nama, tingkat, galatNama, galatTingkat := validasiFormKelas(namaRaw, tingkatRaw)
		if galatNama != "" || galatTingkat != "" {
			renderHalamanKelas(w, r, d, http.StatusBadRequest, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/kelas",
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatNama:      galatNama,
				GalatTingkat:   galatTingkat,
			})
			return
		}

		_, err := d.Kelas.BuatKelas(r.Context(), pelaku.ID, nama, tingkat)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/kelas", spesKelas, "kelas-dibuat"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrNamaKelasDipakai) {
			renderHalamanKelas(w, r, d, http.StatusConflict, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/kelas",
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatNama:      "Nama kelas ini sudah dipakai.",
			})
			return
		}
		if errors.Is(err, master.ErrInputKelas) {
			renderHalamanKelas(w, r, d, http.StatusBadRequest, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: true,
				FormAction:     "/admin/kelas",
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatUmum:      "Data kelas tidak sah. Periksa kembali isian Anda.",
			})
			return
		}
		if d.Log != nil {
			d.Log.Error("buat kelas", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func tanganiKelasUbah(d Deps) http.HandlerFunc {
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

		action := fmt.Sprintf("/admin/kelas/%d", id)
		namaRaw := r.PostFormValue("nama")
		tingkatRaw := r.PostFormValue("tingkat")
		nama, tingkat, galatNama, galatTingkat := validasiFormKelas(namaRaw, tingkatRaw)
		if galatNama != "" || galatTingkat != "" {
			renderHalamanKelas(w, r, d, http.StatusBadRequest, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatNama:      galatNama,
				GalatTingkat:   galatTingkat,
			})
			return
		}

		_, err := d.Kelas.UbahKelas(r.Context(), pelaku.ID, id, nama, tingkat)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/kelas", spesKelas, "kelas-diubah"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrKelasTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrNamaKelasDipakai) {
			renderHalamanKelas(w, r, d, http.StatusConflict, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatNama:      "Nama kelas ini sudah dipakai.",
			})
			return
		}
		if errors.Is(err, master.ErrInputKelas) {
			renderHalamanKelas(w, r, d, http.StatusBadRequest, pelaku, dataKelas{
				DialogFormBuka: true,
				FormModeTambah: false,
				FormAction:     action,
				FormNama:       namaRaw,
				FormTingkat:    tingkat,
				GalatUmum:      "Data kelas tidak sah. Periksa kembali isian Anda.",
			})
			return
		}
		if d.Log != nil {
			d.Log.Error("ubah kelas", "id", id, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

// pesanKelasDipakai menjelaskan sebab kelas tidak bisa dihapus dan langkah berikutnya.
func pesanKelasDipakai(err error) string {
	switch {
	case errors.Is(err, master.ErrKonfirmasiNamaKelas):
		return "Nama kelas yang diketik tidak sama. Ketik persis seperti di judul."
	case errors.Is(err, master.ErrSiswaKelasPernahUjian):
		return "Siswa kelas ini sudah pernah ujian, jadi kelas tidak bisa dihapus agar nilainya tetap tersimpan. Pindahkan siswanya ke kelas lain bila kelas ini tidak dipakai lagi."
	case errors.Is(err, master.ErrKelasPunyaSiswa):
		return "Kelas ini masih punya siswa. Pindahkan siswanya ke kelas lain dulu."
	case errors.Is(err, master.ErrKelasDipakaiUjian):
		return "Kelas ini masih menjadi peserta ujian. Lepas kelasnya dari ujian itu dulu."
	case errors.Is(err, master.ErrKelasPunyaRiwayat):
		return "Kelas ini tercatat di riwayat ujian, jadi tidak bisa dihapus."
	case errors.Is(err, master.ErrKelasDipakaiGuru):
		return "Kelas ini masih diajar guru. Lepas kelasnya lewat menu Mapel, tombol Atur guru."
	}
	return "Kelas ini masih dipakai, jadi tidak bisa dihapus."
}

func tanganiKelasHapus(d Deps) http.HandlerFunc {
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

		err := d.Kelas.HapusKelasBesertaSiswa(r.Context(), pelaku.ID, id, r.PostFormValue("konfirmasi_nama"))
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/kelas", spesKelas, "kelas-dihapus"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrKelasTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errors.Is(err, master.ErrKelasDipakai) || errors.Is(err, master.ErrKonfirmasiNamaKelas) {
			var nama string
			if k, errAmbil := d.Kelas.AmbilKelas(r.Context(), id); errAmbil == nil {
				nama = k.Nama
			}
			status := http.StatusConflict
			if errors.Is(err, master.ErrKonfirmasiNamaKelas) {
				status = http.StatusBadRequest
			}
			renderHalamanKelas(w, r, d, status, pelaku, dataKelas{
				DialogHapusBuka: true,
				HapusID:         id,
				HapusNama:       nama,
				GalatHapus:      pesanKelasDipakai(err),
			})
			return
		}
		if d.Log != nil {
			d.Log.Error("hapus kelas", "id", id, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}
