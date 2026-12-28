package halaman

import (
	"context"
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

const maksGuruPerMapel = 500

var pesanMapelMap = map[string]string{
	"mapel-dibuat":       "Mapel ditambahkan",
	"mapel-diubah":       "Mapel diperbarui",
	"mapel-dihapus":      "Mapel dihapus",
	"mapel-guru-diatur":  "Guru pengampu disimpan",
	"mapel-kkm-diatur":   "KKM disimpan",
	"mapel-bobot-diatur": "Bobot soal disimpan",
}

type barisMapel struct {
	Nomor        int
	PengampuTeks string
	AdaPengampu  bool
	URLUbah      string
	URLGuru      string
	URLHapus     string
	// G-143: bobot per tipe, format isian "2.00" (dialog) dan ringkasan kolom tabel.
	BobotPG, BobotJodoh, BobotBS, BobotEssay string
	master.Mapel
}

type opsiGuruMapel struct {
	ID         uint64
	Nama       string
	Username   string
	Tercentang bool
	Rombel     map[uint64]bool
}

type pengelolaRombelGuru interface {
	RombelGuruMapel(context.Context, uint64) (map[uint64][]uint64, error)
	AturGuruRombel(context.Context, uint64, uint64, []uint64, map[uint64][]uint64) error
}

type dataMapel struct {
	Layout
	Daftar          []barisMapel
	Total           int
	Tabel           tampilanKueri
	KepalaKode      kepalaUrut
	KepalaNama      kepalaUrut
	PesanSukses     string
	URLTambah       string
	DialogFormBuka  bool
	DialogKKMBuka   bool
	KKMID           uint64
	KKMNama         string
	FormKKM         string
	GalatKKM        string
	FormModeTambah  bool
	FormAction      string
	FormKode        string
	FormNama        string
	GalatUmum       string
	GalatKode       string
	GalatNama       string
	DialogGuruBuka  bool
	GuruMapelID     uint64
	GuruMapelNama   string
	DaftarGuruAktif []opsiGuruMapel
	KelasPengampu   []master.Kelas
	NonaktifTeks    string
	GalatGuru       string
	BobotDariMapel  bool // G-143: kolom dan dialog bobot hanya bila BOBOT_SOAL=admin
	DialogBobotBuka bool
	BobotID         uint64
	BobotNama       string
	FormBobot       [4]string // pg, jodoh, bs, essay
	GalatBobot      string
	DialogHapusBuka bool
	HapusID         uint64
	HapusNama       string
	GalatHapus      string
}

func tanganiMapelDaftar(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Mapel == nil || d.Guru == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataMapel{
			PesanSukses: pesanMapelMap[r.URL.Query().Get("pesan")],
			URLTambah:   "/admin/mapel?tambah=1",
		}

		q := r.URL.Query()
		switch {
		case q.Get("tambah") == "1":
			data.DialogFormBuka = true
			data.FormModeTambah = true
			data.FormAction = "/admin/mapel"
		case q.Get("ubah") != "":
			id, ok := parseIDKelas(q.Get("ubah"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			m, err := d.Mapel.Ambil(r.Context(), id)
			if errors.Is(err, master.ErrMapelTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil mapel ubah", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogFormBuka = true
			data.FormModeTambah = false
			data.FormAction = fmt.Sprintf("/admin/mapel/%d", m.ID)
			data.FormKode = m.Kode
			data.FormNama = m.Nama
		case q.Get("guru") != "":
			id, ok := parseIDKelas(q.Get("guru"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			status, okMuat := muatDialogGuruMapel(r, d, id, &data)
			if !okMuat {
				d.Renderer.Galat(w, status)
				return
			}
		case q.Get("hapus") != "":
			id, ok := parseIDKelas(q.Get("hapus"))
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			m, err := d.Mapel.Ambil(r.Context(), id)
			if errors.Is(err, master.ErrMapelTidakAda) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			if err != nil {
				if d.Log != nil {
					d.Log.Error("ambil mapel hapus", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.DialogHapusBuka = true
			data.HapusID = m.ID
			data.HapusNama = m.Nama
		}

		if !muatDaftarMapel(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanMapel(w, d, pelaku, http.StatusOK, &data)
	}
}

func tanganiMapelBuat(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Mapel == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		kodeRaw := r.FormValue("kode")
		namaRaw := r.FormValue("nama")
		data := dataMapel{
			URLTambah:      "/admin/mapel?tambah=1",
			DialogFormBuka: true,
			FormModeTambah: true,
			FormAction:     "/admin/mapel",
			FormKode:       kodeRaw,
			FormNama:       namaRaw,
		}

		validasiFieldMapel(kodeRaw, namaRaw, &data)
		if data.GalatKode != "" || data.GalatNama != "" {
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, pelaku, http.StatusUnprocessableEntity, &data)
			return
		}

		_, err := d.Mapel.Buat(r.Context(), pelaku.ID, kodeRaw, namaRaw)
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, master.ErrKodeMapelDipakai):
				status = http.StatusConflict
				data.GalatKode = "Kode sudah dipakai mapel lain."
			case errors.Is(err, master.ErrInputMapel):
				status = http.StatusUnprocessableEntity
				data.GalatUmum = "Periksa kembali isian mapel."
			default:
				if d.Log != nil {
					d.Log.Error("buat mapel", "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, pelaku, status, &data)
			return
		}

		http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-dibuat"), http.StatusSeeOther)
	}
}

func tanganiMapelUbah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Mapel == nil {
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

		kodeRaw := r.FormValue("kode")
		namaRaw := r.FormValue("nama")
		data := dataMapel{
			URLTambah:      "/admin/mapel?tambah=1",
			DialogFormBuka: true,
			FormModeTambah: false,
			FormAction:     fmt.Sprintf("/admin/mapel/%d", id),
			FormKode:       kodeRaw,
			FormNama:       namaRaw,
		}

		validasiFieldMapel(kodeRaw, namaRaw, &data)
		if data.GalatKode != "" || data.GalatNama != "" {
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, pelaku, http.StatusUnprocessableEntity, &data)
			return
		}

		_, err := d.Mapel.Ubah(r.Context(), pelaku.ID, id, kodeRaw, namaRaw)
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, master.ErrMapelTidakAda):
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			case errors.Is(err, master.ErrKodeMapelDipakai):
				status = http.StatusConflict
				data.GalatKode = "Kode sudah dipakai mapel lain."
			case errors.Is(err, master.ErrInputMapel):
				status = http.StatusUnprocessableEntity
				data.GalatUmum = "Periksa kembali isian mapel."
			default:
				if d.Log != nil {
					d.Log.Error("ubah mapel", "id", id, "err", err)
				}
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, pelaku, status, &data)
			return
		}

		http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-diubah"), http.StatusSeeOther)
	}
}

func tanganiMapelGuru(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Mapel == nil || d.Guru == nil {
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

		mentah := r.Form["guru_id"]
		if len(mentah) > maksGuruPerMapel {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		guruIDs := make([]uint64, 0, len(mentah))
		for _, raw := range mentah {
			gid, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
			if err != nil || gid == 0 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			guruIDs = append(guruIDs, gid)
		}

		var err error
		if layanan, ok := d.Mapel.(pengelolaRombelGuru); ok && r.PostForm.Get("atur_rombel") == "1" {
			rombel := make(map[uint64][]uint64)
			for _, guruID := range guruIDs {
				for _, raw := range r.PostForm["rombel_"+strconv.FormatUint(guruID, 10)] {
					kelasID, sah := parseIDKelas(raw)
					if !sah {
						d.Renderer.Galat(w, http.StatusBadRequest)
						return
					}
					rombel[guruID] = append(rombel[guruID], kelasID)
				}
			}
			err = layanan.AturGuruRombel(r.Context(), pelaku.ID, id, guruIDs, rombel)
		} else {
			err = d.Mapel.AturGuru(r.Context(), pelaku.ID, id, guruIDs)
		}
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-guru-diatur"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrMapelTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if !errors.Is(err, master.ErrBukanGuru) && !errors.Is(err, master.ErrKelasTidakAda) {
			if d.Log != nil {
				d.Log.Error("atur guru mapel", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataMapel{
			URLTambah: "/admin/mapel?tambah=1",
			GalatGuru: "Daftar guru berubah. Periksa lagi lalu simpan.",
		}
		if errors.Is(err, master.ErrKelasTidakAda) {
			data.GalatGuru = "Daftar rombel berubah. Periksa lagi lalu simpan."
		}

		status, okMuat := muatDialogGuruMapel(r, d, id, &data)
		if !okMuat {
			d.Renderer.Galat(w, status)
			return
		}
		if !muatDaftarMapel(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanMapel(w, d, pelaku, http.StatusConflict, &data)
	}
}

func tanganiMapelHapus(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Mapel == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		err := d.Mapel.Hapus(r.Context(), pelaku.ID, id)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-dihapus"), http.StatusSeeOther)
			return
		}
		if errors.Is(err, master.ErrMapelTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if !errors.Is(err, master.ErrMapelDipakai) {
			if d.Log != nil {
				d.Log.Error("hapus mapel", "id", id, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		data := dataMapel{
			URLTambah:       "/admin/mapel?tambah=1",
			DialogHapusBuka: true,
			HapusID:         id,
			GalatHapus:      "Mapel ini sudah dipakai ujian, jadi tidak bisa dihapus.",
		}
		if errors.Is(err, master.ErrMapelPunyaBankSoal) {
			data.GalatHapus = "Mapel ini masih punya butir di bank soal. Hapus atau pindahkan butir soalnya dulu."
		}
		if m, errAmbil := d.Mapel.Ambil(r.Context(), id); errAmbil == nil {
			data.HapusNama = m.Nama
		}
		if !muatDaftarMapel(r, d, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderHalamanMapel(w, d, pelaku, http.StatusConflict, &data)
	}
}

func validasiFieldMapel(kodeRaw, namaRaw string, data *dataMapel) {
	if !master.KodeMapelSah(kodeRaw) {
		data.GalatKode = "Kode 1-20 karakter: huruf besar, angka, atau tanda hubung."
	}
	nama := strings.TrimSpace(namaRaw)
	if nama == "" || utf8.RuneCountInString(nama) > master.MaksRuneNamaMapel {
		data.GalatNama = "Nama wajib diisi, maksimal 100 karakter."
	}
}

func muatDialogGuruMapel(r *http.Request, d Deps, mapelID uint64, data *dataMapel) (int, bool) {
	m, err := d.Mapel.Ambil(r.Context(), mapelID)
	if errors.Is(err, master.ErrMapelTidakAda) {
		return http.StatusNotFound, false
	}
	if err != nil {
		if d.Log != nil {
			d.Log.Error("ambil mapel dialog guru", "id", mapelID, "err", err)
		}
		return http.StatusInternalServerError, false
	}

	semuaGuru, err := d.Guru.DaftarGuru(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar guru dialog mapel", "err", err)
		}
		return http.StatusInternalServerError, false
	}
	pengampuIDs, err := d.Mapel.GuruMapel(r.Context(), mapelID)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("guru mapel saat ini", "id", mapelID, "err", err)
		}
		return http.StatusInternalServerError, false
	}
	terpilih := make(map[uint64]bool, len(pengampuIDs))
	for _, gid := range pengampuIDs {
		terpilih[gid] = true
	}

	var rombel map[uint64][]uint64
	if layanan, ok := d.Mapel.(pengelolaRombelGuru); ok && d.Kelas != nil {
		rombel, err = layanan.RombelGuruMapel(r.Context(), mapelID)
		if err == nil {
			data.KelasPengampu, err = d.Kelas.DaftarKelas(r.Context())
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat rombel guru mapel", "err", err)
			}
			return http.StatusInternalServerError, false
		}
	}
	var aktif []opsiGuruMapel
	var nonaktif []string
	for _, g := range semuaGuru {
		if g.Aktif {
			kelasDipilih := make(map[uint64]bool, len(rombel[g.ID]))
			for _, kelasID := range rombel[g.ID] {
				kelasDipilih[kelasID] = true
			}
			aktif = append(aktif, opsiGuruMapel{
				Rombel:     kelasDipilih,
				ID:         g.ID,
				Nama:       g.Nama,
				Username:   g.Username,
				Tercentang: terpilih[g.ID],
			})
		} else if terpilih[g.ID] {
			nonaktif = append(nonaktif, g.Nama)
		}
	}

	data.DialogGuruBuka = true
	data.GuruMapelID = m.ID
	data.GuruMapelNama = m.Nama
	data.DaftarGuruAktif = aktif
	data.NonaktifTeks = strings.Join(nonaktif, ", ")
	return http.StatusOK, true
}

var spesMapel = spesKueri{Urut: []string{"kode", "nama"}}

// terapkanKueriMapel menyaring (kode atau nama) lalu mengurutkan; id sebagai pengurut sekunder.
func terapkanKueriMapel(daftar []master.Mapel, k kueriTabel) []master.Mapel {
	hasil := make([]master.Mapel, 0, len(daftar))
	for _, m := range daftar {
		if cocokCari(k.Cari, m.Kode, m.Nama) {
			hasil = append(hasil, m)
		}
	}
	sort.SliceStable(hasil, func(i, j int) bool {
		a, b := hasil[i], hasil[j]
		utama, kedua := [2]string{a.Kode, b.Kode}, [2]string{a.Nama, b.Nama}
		if k.Urut == "nama" {
			utama, kedua = kedua, utama
		}
		cmp := strings.Compare(strings.ToLower(utama[0]), strings.ToLower(utama[1]))
		if cmp == 0 {
			cmp = strings.Compare(strings.ToLower(kedua[0]), strings.ToLower(kedua[1]))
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

func muatDaftarMapel(r *http.Request, d Deps, data *dataMapel) bool {
	semua, err := d.Mapel.Daftar(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("muat daftar mapel", "err", err)
		}
		return false
	}
	pengampuMap, err := d.Mapel.PengampuSemua(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("muat pengampu semua", "err", err)
		}
		return false
	}

	k, galatKueri := bacaKueri(kueriAsal(r), spesMapel)
	hasil := terapkanKueriMapel(semua, k)
	info := k.Halamani("/admin/mapel", len(hasil), master.UkuranHalaman)
	daftar := potongHalaman(hasil, info)
	data.Tabel = tampilanKueri{Kueri: k, Info: info, Galat: galatKueri, AdaFilter: k.AdaFilter(), TotalSemua: len(semua),
		Bilah: k.Bilah("/admin/mapel", "f-cari-mapel", "Cari kode atau nama mapel", nil, galatKueri)}
	data.KepalaKode = k.Kepala("/admin/mapel", "kode", "Kode")
	data.KepalaNama = k.Kepala("/admin/mapel", "nama", "Nama mapel")
	data.Total = len(hasil)
	data.Daftar = make([]barisMapel, len(daftar))
	for i, m := range daftar {
		pengampuTeks := "Belum ada"
		if daftarP := pengampuMap[m.ID]; len(daftarP) > 0 {
			bagian := make([]string, len(daftarP))
			for j, p := range daftarP {
				if p.Aktif {
					bagian[j] = p.Nama
				} else {
					bagian[j] = p.Nama + " (nonaktif)"
				}
			}
			pengampuTeks = strings.Join(bagian, ", ")
		}
		data.Daftar[i] = barisMapel{
			Nomor:        info.Awal + i + 1,
			PengampuTeks: pengampuTeks,
			AdaPengampu:  len(pengampuMap[m.ID]) > 0,
			URLUbah:      k.Aksi("/admin/mapel", "ubah", strconv.FormatUint(m.ID, 10)),
			URLGuru:      k.Aksi("/admin/mapel", "guru", strconv.FormatUint(m.ID, 10)),
			URLHapus:     k.Aksi("/admin/mapel", "hapus", strconv.FormatUint(m.ID, 10)),
			BobotPG:      formatBobotForm(m.Bobot.PG),
			BobotJodoh:   formatBobotForm(m.Bobot.Jodoh),
			BobotBS:      formatBobotForm(m.Bobot.BS),
			BobotEssay:   formatBobotForm(m.Bobot.Essay),
			Mapel:        m,
		}
	}
	return true
}

func renderHalamanMapel(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data *dataMapel) {
	data.BobotDariMapel = d.BobotDariMapel
	data.Layout = Layout{
		Judul:  "Mapel",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/mapel"),
		Remah:  remahStaf("/admin", Remah{Label: "Mapel"}),
	}
	if data.Tabel.Galat != "" && status == http.StatusOK {
		status = http.StatusBadRequest
	}
	if err := d.Renderer.Render(w, status, "mapel", data); err != nil && d.Log != nil {
		d.Log.Error("render mapel", "err", err)
	}
}

type pengaturKKM interface {
	AturKKM(context.Context, uint64, uint64, int) error
}

func tanganiKKM(d Deps, pengatur pengaturKKM) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ada := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ada || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		kkm, err := strconv.Atoi(r.FormValue("kkm"))
		if err != nil || kkm < 0 || kkm > 100 {
			m, err := d.Mapel.Ambil(r.Context(), id)
			if err != nil {
				jawabGalatEssay(w, d, err, "ambil mapel KKM")
				return
			}
			data := dataMapel{DialogKKMBuka: true, KKMID: id, KKMNama: m.Nama, FormKKM: r.FormValue("kkm"), GalatKKM: "Isi KKM 0 sampai 100."}
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, p, http.StatusBadRequest, &data)
			return
		}
		if err := pengatur.AturKKM(r.Context(), p.ID, id, kkm); err != nil {
			jawabGalatEssay(w, d, err, "simpan KKM")
			return
		}
		http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-kkm-diatur"), http.StatusSeeOther)
	}
}

type pengaturBobot interface {
	AturBobot(context.Context, uint64, uint64, master.BobotMapel) error
}

// tanganiBobotMapel menyimpan poin per tipe soal satu mapel (G-143, BOBOT_SOAL=admin).
func tanganiBobotMapel(d Deps, pengatur pengaturBobot) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ada := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ada || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		form := [4]string{r.FormValue("pg"), r.FormValue("jodoh"), r.FormValue("bs"), r.FormValue("essay")}
		var nilai [4]int
		valid := true
		for i, raw := range form {
			v, err := parseBobotForm(raw)
			if err != nil || strings.TrimSpace(raw) == "" {
				valid = false
				break
			}
			nilai[i] = v
		}
		if !valid {
			m, err := d.Mapel.Ambil(r.Context(), id)
			if err != nil {
				jawabGalatEssay(w, d, err, "ambil mapel bobot")
				return
			}
			data := dataMapel{DialogBobotBuka: true, BobotID: id, BobotNama: m.Nama, FormBobot: form,
				GalatBobot: "Isi semua bobot 0,01 sampai 100, maksimal dua angka di belakang koma."}
			if !muatDaftarMapel(r, d, &data) {
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			renderHalamanMapel(w, d, p, http.StatusBadRequest, &data)
			return
		}
		b := master.BobotMapel{PG: nilai[0], Jodoh: nilai[1], BS: nilai[2], Essay: nilai[3]}
		if err := pengatur.AturBobot(r.Context(), p.ID, id, b); err != nil {
			jawabGalatEssay(w, d, err, "simpan bobot mapel")
			return
		}
		http.Redirect(w, r, urlSelesai(r, "/admin/mapel", spesMapel, "mapel-bobot-diatur"), http.StatusSeeOther)
	}
}
