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

var pesanGuruMap = map[string]string{
	"guru-diubah":  "Data guru diperbarui",
	"guru-dihapus": "Guru dihapus",
}

type barisGuru struct {
	Nomor     int
	MapelTeks string
	URLUbah   string
	URLReset  string
	URLHapus  string
	master.Guru
}

type dataGuru struct {
	Layout
	Daftar            []barisGuru
	Total             int
	Tabel             tampilanKueri
	KepalaNama        kepalaUrut
	KepalaUsername    kepalaUrut
	KepalaStatus      kepalaUrut
	PesanSukses       string
	URLTambah         string
	DialogFormBuka    bool
	FormModeTambah    bool
	FormAction        string
	FormNama          string
	FormUsername      string
	FormAktif         bool
	FormNIP           string
	GalatNIP          string
	GalatUmum         string
	GalatNama         string
	GalatUsername     string
	GalatSandi        string
	DialogSandiBuka   bool
	SandiGuruNama     string
	SandiGuruUsername string
	SandiMentah       string
	SandiReset        bool
	DialogResetBuka   bool
	ResetID           uint64
	ResetNama         string
	DialogHapusBuka   bool
	HapusID           uint64
	HapusNama         string
	GalatHapus        string
}

func tanganiGuruDaftar(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataGuru{
			PesanSukses: pesanGuruMap[r.URL.Query().Get("pesan")],
			URLTambah:   "/admin/guru?tambah=1",
		}
		if !muatDaftarGuru(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		q := r.URL.Query()
		switch {
		case q.Get("tambah") == "1":
			data.DialogFormBuka = true
			data.FormModeTambah = true
			data.FormAction = "/admin/guru"
		case q.Get("ubah") != "":
			id, ok := parseIDKelas(q.Get("ubah"))
			if !ok {
				data.GalatUmum = "Guru tidak ditemukan."
			} else if g, err := d.Guru.AmbilGuru(r.Context(), id); err != nil {
				if errors.Is(err, master.ErrGuruTidakAda) {
					data.GalatUmum = "Guru tidak ditemukan."
				} else {
					if d.Log != nil {
						d.Log.Error("ambil guru ubah", "id", id, "err", err)
					}
					d.Renderer.Galat(w, http.StatusInternalServerError)
					return
				}
			} else {
				data.DialogFormBuka = true
				data.FormModeTambah = false
				data.FormAction = fmt.Sprintf("/admin/guru/%d", g.ID)
				data.FormNama = g.Nama
				data.FormUsername = g.Username
				data.FormNIP = g.NIP
				data.FormAktif = g.Aktif
			}
		case q.Get("reset") != "":
			id, ok := parseIDKelas(q.Get("reset"))
			if !ok {
				data.GalatUmum = "Guru tidak ditemukan."
			} else if g, err := d.Guru.AmbilGuru(r.Context(), id); err != nil {
				if errors.Is(err, master.ErrGuruTidakAda) {
					data.GalatUmum = "Guru tidak ditemukan."
				} else {
					if d.Log != nil {
						d.Log.Error("ambil guru reset", "id", id, "err", err)
					}
					d.Renderer.Galat(w, http.StatusInternalServerError)
					return
				}
			} else {
				data.DialogResetBuka = true
				data.ResetID = g.ID
				data.ResetNama = g.Nama
			}
		case q.Get("hapus") != "":
			id, ok := parseIDKelas(q.Get("hapus"))
			if !ok {
				data.GalatUmum = "Guru tidak ditemukan."
			} else if g, err := d.Guru.AmbilGuru(r.Context(), id); err != nil {
				if errors.Is(err, master.ErrGuruTidakAda) {
					data.GalatUmum = "Guru tidak ditemukan."
				} else {
					if d.Log != nil {
						d.Log.Error("ambil guru hapus", "id", id, "err", err)
					}
					d.Renderer.Galat(w, http.StatusInternalServerError)
					return
				}
			} else {
				data.DialogHapusBuka = true
				data.HapusID = g.ID
				data.HapusNama = g.Nama
			}
		}

		renderHalamanGuru(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiGuruBuat(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		namaRaw := r.FormValue("nama")
		usernameRaw := r.FormValue("username")
		sandiRaw := r.FormValue("sandi")

		data := dataGuru{
			URLTambah:      "/admin/guru?tambah=1",
			DialogFormBuka: true,
			FormModeTambah: true,
			FormAction:     "/admin/guru",
			FormNama:       namaRaw,
			FormUsername:   usernameRaw,
			FormNIP:        r.FormValue("nip"),
		}

		nip := nipFormGuru(r, &data)
		validasiFieldGuru(namaRaw, usernameRaw, sandiRaw, true, &data)
		if data.GalatNama != "" || data.GalatUsername != "" || data.GalatSandi != "" || data.GalatNIP != "" {
			if !muatDaftarGuru(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanGuru(w, d, pelaku, http.StatusUnprocessableEntity, &data)
			return
		}

		g, sandi, err := d.Guru.BuatGuru(r.Context(), pelaku.ID, master.MasukanGuru{
			Username: usernameRaw,
			Nama:     namaRaw,
			NIP:      nip,
			Sandi:    sandiRaw,
		})
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, master.ErrUsernameDipakai):
				status = http.StatusConflict
				data.GalatUsername = "Username sudah dipakai."
			case errors.Is(err, master.ErrInputGuru):
				status = http.StatusUnprocessableEntity
				data.GalatUmum = "Periksa kembali isian guru."
			default:
				if d.Log != nil {
					d.Log.Error("buat guru", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			if !muatDaftarGuru(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanGuru(w, d, pelaku, status, &data)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		dataSukses := dataGuru{
			URLTambah:         "/admin/guru?tambah=1",
			DialogSandiBuka:   true,
			SandiGuruNama:     g.Nama,
			SandiGuruUsername: g.Username,
			SandiMentah:       sandi,
			SandiReset:        false,
		}
		if !muatDaftarGuru(r, d, &dataSukses) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanGuru(w, d, pelaku, http.StatusOK, &dataSukses)
	}
}

func tanganiGuruUbah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		namaRaw := r.FormValue("nama")
		usernameRaw := r.FormValue("username")
		aktif := r.FormValue("aktif") == "1"

		data := dataGuru{
			URLTambah:      "/admin/guru?tambah=1",
			DialogFormBuka: true,
			FormModeTambah: false,
			FormAction:     fmt.Sprintf("/admin/guru/%d", id),
			FormNama:       namaRaw,
			FormUsername:   usernameRaw,
			FormNIP:        r.FormValue("nip"),
			FormAktif:      aktif,
		}

		nip := nipFormGuru(r, &data)
		validasiFieldGuru(namaRaw, usernameRaw, "", false, &data)
		if data.GalatNama != "" || data.GalatUsername != "" || data.GalatNIP != "" {
			if !muatDaftarGuru(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanGuru(w, d, pelaku, http.StatusUnprocessableEntity, &data)
			return
		}

		_, err := d.Guru.UbahGuru(r.Context(), pelaku.ID, id, master.MasukanGuru{
			Username: usernameRaw,
			Nama:     namaRaw,
			NIP:      nip,
		}, aktif)
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, master.ErrGuruTidakAda):
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			case errors.Is(err, master.ErrUsernameDipakai):
				status = http.StatusConflict
				data.GalatUsername = "Username sudah dipakai."
			case errors.Is(err, master.ErrInputGuru):
				status = http.StatusUnprocessableEntity
				data.GalatUmum = "Periksa kembali isian guru."
			default:
				if d.Log != nil {
					d.Log.Error("ubah guru", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			if !muatDaftarGuru(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanGuru(w, d, pelaku, status, &data)
			return
		}

		http.Redirect(w, r, urlSelesai(r, "/admin/guru", spesGuru, "guru-diubah"), http.StatusSeeOther)
	}
}

func tanganiGuruResetSandi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		g, sandi, err := d.Guru.ResetSandiGuru(r.Context(), pelaku.ID, id)
		if err != nil {
			if errors.Is(err, master.ErrGuruTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if d.Log != nil {
				d.Log.Error("reset sandi guru", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if d.Pembatas != nil {
			d.Pembatas.BukaStaf(g.Username)
		}

		w.Header().Set("Cache-Control", "no-store")
		data := dataGuru{
			URLTambah:         "/admin/guru?tambah=1",
			DialogSandiBuka:   true,
			SandiGuruNama:     g.Nama,
			SandiGuruUsername: g.Username,
			SandiMentah:       sandi,
			SandiReset:        true,
		}
		if !muatDaftarGuru(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanGuru(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiGuruHapus(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		err := d.Guru.HapusGuru(r.Context(), pelaku.ID, id)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/guru", spesGuru, "guru-dihapus"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrGuruTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if !errors.Is(err, master.ErrGuruDipakai) {
			if d.Log != nil {
				d.Log.Error("hapus guru", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataGuru{
			URLTambah:       "/admin/guru?tambah=1",
			DialogHapusBuka: true,
			HapusID:         id,
			GalatHapus:      "Guru ini sudah dipakai di ujian atau penilaian, jadi tidak bisa dihapus. Nonaktifkan saja lewat Ubah.",
		}
		if g, errAmbil := d.Guru.AmbilGuru(r.Context(), id); errAmbil == nil {
			data.HapusNama = g.Nama
		}
		if !muatDaftarGuru(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanGuru(w, d, pelaku, http.StatusConflict, &data)
	}
}

const pesanNIPTidakSah = "Isi 5 sampai 32 karakter: huruf, angka, titik, strip, atau spasi."

// nipFormGuru membaca NIP bila field-nya dikirim; nil = NIP tersimpan tidak diubah.
func nipFormGuru(r *http.Request, data *dataGuru) *string {
	if !r.PostForm.Has("nip") {
		return nil
	}
	nip := r.PostForm.Get("nip")
	if _, err := master.NormalisasiNIP(nip); err != nil {
		data.GalatNIP = pesanNIPTidakSah
	}
	return &nip
}

func validasiFieldGuru(namaRaw, usernameRaw, sandiRaw string, cekSandi bool, data *dataGuru) {
	nama := strings.TrimSpace(namaRaw)
	if nama == "" || utf8.RuneCountInString(nama) > master.MaksRuneNamaGuru {
		data.GalatNama = "Nama wajib diisi, maksimal 150 karakter."
	}
	if !master.UsernameSah(usernameRaw) {
		data.GalatUsername = "Username 3-64 karakter: huruf kecil, angka, titik, garis bawah, atau tanda hubung."
	}
	if cekSandi && sandiRaw != "" {
		if len(sandiRaw) < master.MinPanjangSandiGuru || len(sandiRaw) > auth.MaksPanjangSandi {
			data.GalatSandi = "Kata sandi minimal 8 karakter."
		}
	}
}

var spesGuru = spesKueri{
	Urut:   []string{"nama", "username", "status"},
	Saring: map[string][]string{"status": {"aktif", "nonaktif"}},
}

// terapkanKueriGuru menyaring lalu mengurutkan guru. Pengurut sekunder id menjaga paginasi stabil.
func terapkanKueriGuru(daftar []master.Guru, k kueriTabel) []master.Guru {
	hasil := make([]master.Guru, 0, len(daftar))
	for _, g := range daftar {
		if s := k.Saring.Get("status"); (s == "aktif" && !g.Aktif) || (s == "nonaktif" && g.Aktif) {
			continue
		}
		if cocokCari(k.Cari, g.Nama, g.Username, g.NIP) {
			hasil = append(hasil, g)
		}
	}
	sort.SliceStable(hasil, func(i, j int) bool {
		a, b := hasil[i], hasil[j]
		var cmp int
		switch k.Urut {
		case "username":
			cmp = strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
		case "status": // naik = aktif dulu
			if a.Aktif != b.Aktif {
				cmp = -1
				if !a.Aktif {
					cmp = 1
				}
			}
		default:
			cmp = strings.Compare(strings.ToLower(a.Nama), strings.ToLower(b.Nama))
		}
		if cmp == 0 {
			cmp = strings.Compare(strings.ToLower(a.Nama), strings.ToLower(b.Nama))
		}
		if cmp == 0 {
			return a.ID < b.ID
		}
		if k.Turun {
			return cmp > 0
		}
		return cmp < 0
	})
	return hasil
}

func muatDaftarGuru(r *http.Request, d Deps, data *dataGuru) bool {
	semua, err := d.Guru.DaftarGuru(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("muat daftar guru", "err", err)
		}
		return false
	}
	k, galatKueri := bacaKueri(kueriAsal(r), spesGuru)
	hasil := terapkanKueriGuru(semua, k)
	info := k.Halamani("/admin/guru", len(hasil), master.UkuranHalaman)
	daftar := potongHalaman(hasil, info)
	pilih := &pilihanFilter{Nama: "status", Label: "Saring status", Semua: "Semua status",
		Opsi: []opsiPilih{{"aktif", "Aktif"}, {"nonaktif", "Nonaktif"}}}
	data.Tabel = tampilanKueri{Kueri: k, Info: info, Galat: galatKueri, AdaFilter: k.AdaFilter(), TotalSemua: len(semua),
		Bilah: k.Bilah("/admin/guru", "f-cari-guru", "Cari nama, username, atau NIP", pilih, galatKueri)}
	data.URLTambah = k.Aksi("/admin/guru", "tambah", "1")
	data.KepalaNama = k.Kepala("/admin/guru", "nama", "Nama guru")
	data.KepalaUsername = k.Kepala("/admin/guru", "username", "Username")
	data.KepalaStatus = k.Kepala("/admin/guru", "status", "Status")
	data.Total = len(hasil)
	data.Daftar = make([]barisGuru, len(daftar))
	for i, g := range daftar {
		mapelTeks := "-"
		if len(g.Mapel) > 0 {
			mapelTeks = strings.Join(g.Mapel, ", ")
		}
		data.Daftar[i] = barisGuru{
			Nomor:     info.Awal + i + 1,
			MapelTeks: mapelTeks,
			URLUbah:   k.Aksi("/admin/guru", "ubah", strconv.FormatUint(g.ID, 10)),
			URLReset:  k.Aksi("/admin/guru", "reset", strconv.FormatUint(g.ID, 10)),
			URLHapus:  k.Aksi("/admin/guru", "hapus", strconv.FormatUint(g.ID, 10)),
			Guru:      g,
		}
	}
	return true
}

func renderHalamanGuru(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataGuru) {
	data.Layout = Layout{
		Judul:  "Guru",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/guru"),
		Remah:  remahStaf("/admin", Remah{Label: "Guru"}),
	}
	if data.Tabel.Galat != "" && status == http.StatusOK {
		status = http.StatusBadRequest
	}
	if err := d.Renderer.Render(w, status, "guru", data); err != nil && d.Log != nil {
		d.Log.Error("render guru", "err", err)
	}
}
