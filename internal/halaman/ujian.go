package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

const formatWaktuForm = "2006-01-02T15:04"

var zonaJakarta = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}()

var pesanUjianMap = map[string]string{
	"ujian-dibuat":  "Ujian ditambahkan",
	"ujian-diubah":  "Ujian diperbarui",
	"ujian-dihapus": "Ujian dihapus",
	"ujian-kelas":   "Kelas peserta disimpan",
	"ujian-token":   "Token diperbarui",
}

type barisUjian struct {
	ujian.Ujian
	NamaMapel string
	KelasTeks string
	Status    string // "Belum mulai" | "Berlangsung" | "Selesai"
	KelasSt   string // kelas CSS lencana
	URLUbah   string
	URLKelas  string
	URLToken  string
	URLHapus  string
	URLPantau string
	URLSoal   string
}

type opsiKelasUjian struct {
	ID         uint64
	Nama       string
	Tercentang bool
}

type dataUjian struct {
	Layout
	Awal        string
	Daftar      []barisUjian
	PesanSukses string
	URLTambah   string

	DialogFormBuka bool
	FormTambah     bool
	FormAction     string
	FormJudul      string
	FormMapelID    uint64
	FormMulai      string
	FormSelesai    string
	FormDurasi     string
	FormBatas      string
	FormAcakSoal   bool
	FormAcakOpsi   bool
	PilihanMapel   []master.Mapel
	GalatUmum      string
	GalatJudul     string
	GalatMapel     string
	GalatJadwal    string
	GalatDurasi    string
	GalatBatas     string

	DialogKelasBuka bool
	KelasID         uint64
	KelasJudul      string
	PilihanKelas    []opsiKelasUjian
	GalatKelas      string

	DialogTokenBuka bool
	TokenID         uint64
	TokenJudul      string
	TokenSekarang   string
	GalatToken      string

	DialogHapusBuka bool
	HapusID         uint64
	HapusJudul      string
	GalatHapus      string
}

func (d Deps) sekarang() time.Time {
	if d.Jam != nil {
		return d.Jam()
	}
	return time.Now()
}

func statusUjian(u ujian.Ujian, kini time.Time) (string, string) {
	switch {
	case kini.Before(u.Mulai):
		return "Belum mulai", "st-menunggu"
	case kini.Before(u.Selesai):
		return "Berlangsung", "st-berlangsung"
	default:
		return "Selesai", "st-selesai"
	}
}

func pelakuUjian(w http.ResponseWriter, r *http.Request, d Deps) (auth.Pelaku, bool) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return pelaku, false
	}
	if d.KelolaUjian == nil || d.Mapel == nil || d.Kelas == nil {
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return pelaku, false
	}
	return pelaku, true
}

// galatUjian memetakan galat domain ke status HTTP. Mengembalikan false bila sudah dijawab.
func (d Deps) jawabGalatUjian(w http.ResponseWriter, err error, konteks string) (int, bool) {
	switch {
	case errors.Is(err, galat.ErrTerlarang) || errors.Is(err, akses.ErrTidakBerwenang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, ujian.ErrUjianTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	case errors.Is(err, ujian.ErrUjianBerjalan):
		return http.StatusConflict, true
	case errors.Is(err, ujian.ErrUjianDipakai):
		return http.StatusConflict, true
	case errors.Is(err, ujian.ErrInputUjian):
		return http.StatusBadRequest, true
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
	return 0, false
}

func muatDaftarUjian(r *http.Request, d Deps, pelaku auth.Pelaku, awal string, data *dataUjian) bool {
	daftar, err := d.KelolaUjian.Daftar(r.Context(), pelaku)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar ujian", "err", err)
		}
		return false
	}
	peta, err := d.KelolaUjian.DaftarKelasUjian(r.Context(), pelaku)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas ujian", "err", err)
		}
		return false
	}
	mapel, err := d.Mapel.Daftar(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar mapel ujian", "err", err)
		}
		return false
	}
	kelas, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas ujian", "err", err)
		}
		return false
	}
	namaMapel := make(map[uint64]string, len(mapel))
	for _, m := range mapel {
		namaMapel[m.ID] = m.Nama
	}
	namaKelas := make(map[uint64]string, len(kelas))
	for _, k := range kelas {
		namaKelas[k.ID] = k.Nama
	}

	kini := d.sekarang()
	data.Awal = awal
	data.URLTambah = awal + "/ujian?tambah=1"
	data.Daftar = make([]barisUjian, len(daftar))
	for i, u := range daftar {
		var nama []string
		for _, kid := range peta[u.ID] {
			nama = append(nama, namaKelas[kid])
		}
		kelasTeks := "Belum ada"
		if len(nama) > 0 {
			kelasTeks = strings.Join(nama, ", ")
		}
		st, cls := statusUjian(u, kini)
		data.Daftar[i] = barisUjian{
			Ujian: u, NamaMapel: namaMapel[u.MapelID], KelasTeks: kelasTeks, Status: st, KelasSt: cls,
			URLUbah:   fmt.Sprintf("%s/ujian?ubah=%d", awal, u.ID),
			URLKelas:  fmt.Sprintf("%s/ujian?kelas=%d", awal, u.ID),
			URLToken:  fmt.Sprintf("%s/ujian?token=%d", awal, u.ID),
			URLHapus:  fmt.Sprintf("%s/ujian?hapus=%d", awal, u.ID),
			URLPantau: fmt.Sprintf("%s/ujian/%d/monitor", awal, u.ID),
			URLSoal:   fmt.Sprintf("%s/ujian/%d/soal", awal, u.ID),
		}
	}

	// Pilihan mapel: admin semua; guru hanya mapel ampuannya.
	data.PilihanMapel = mapel
	if pelaku.Peran == auth.PeranGuru {
		ids, err := d.Mapel.MapelGuru(r.Context(), pelaku.ID)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("mapel guru ujian", "err", err)
			}
			return false
		}
		boleh := make(map[uint64]bool, len(ids))
		for _, id := range ids {
			boleh[id] = true
		}
		data.PilihanMapel = nil
		for _, m := range mapel {
			if boleh[m.ID] {
				data.PilihanMapel = append(data.PilihanMapel, m)
			}
		}
	}
	return true
}

func renderUjian(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataUjian) {
	data.Awal = awal
	data.URLTambah = awal + "/ujian?tambah=1"
	data.Layout = Layout{
		Judul:  "Ujian",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah:  []Remah{{Label: "Ujian"}},
	}
	if err := d.Renderer.Render(w, status, "ujian", data); err != nil && d.Log != nil {
		d.Log.Error("render ujian", "err", err)
	}
}

func isiFormDariUjian(data *dataUjian, u ujian.Ujian) {
	data.FormJudul = u.Judul
	data.FormMapelID = u.MapelID
	data.FormMulai = u.Mulai.In(zonaJakarta).Format(formatWaktuForm)
	data.FormSelesai = u.Selesai.In(zonaJakarta).Format(formatWaktuForm)
	data.FormDurasi = strconv.Itoa(u.DurasiMenit)
	data.FormBatas = strconv.Itoa(u.BatasPelanggaran)
	data.FormAcakSoal = u.AcakSoal
	data.FormAcakOpsi = u.AcakOpsi
}

func tanganiUjianDaftar(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		q := r.URL.Query()
		data := dataUjian{PesanSukses: pesanUjianMap[q.Get("pesan")]}

		switch {
		case q.Get("tambah") == "1":
			data.DialogFormBuka, data.FormTambah = true, true
			data.FormAction = awal + "/ujian"
			data.FormDurasi, data.FormBatas = "60", strconv.Itoa(ujian.BawaanBatasPelanggaran)
		case q.Get("ubah") != "":
			u, status, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("ubah"))
			if !ok {
				_ = status
				return
			}
			data.DialogFormBuka = true
			data.FormAction = fmt.Sprintf("%s/ujian/%d", awal, u.ID)
			isiFormDariUjian(&data, u)
		case q.Get("kelas") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("kelas"))
			if !ok {
				return
			}
			if !isiDialogKelas(w, r, d, pelaku, u, &data) {
				return
			}
		case q.Get("token") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("token"))
			if !ok {
				return
			}
			data.DialogTokenBuka, data.TokenID, data.TokenJudul, data.TokenSekarang = true, u.ID, u.Judul, u.Token
		case q.Get("hapus") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("hapus"))
			if !ok {
				return
			}
			data.DialogHapusBuka, data.HapusID, data.HapusJudul = true, u.ID, u.Judul
		}

		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func ambilUjianQuery(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, raw string) (ujian.Ujian, int, bool) {
	id, ok := parseIDKelas(raw)
	if !ok {
		d.Renderer.Galat(w, http.StatusNotFound)
		return ujian.Ujian{}, http.StatusNotFound, false
	}
	u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
	if err != nil {
		st, _ := d.jawabGalatUjian(w, err, "ambil ujian")
		if st != 0 {
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
		return ujian.Ujian{}, 0, false
	}
	return u, http.StatusOK, true
}

func isiDialogKelas(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, u ujian.Ujian, data *dataUjian) bool {
	kelas, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas dialog ujian", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return false
	}
	terpilih, err := d.KelolaUjian.KelasUjian(r.Context(), pelaku, u.ID)
	if err != nil {
		if st, _ := d.jawabGalatUjian(w, err, "kelas ujian dialog"); st != 0 {
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
		return false
	}
	pilih := make(map[uint64]bool, len(terpilih))
	for _, id := range terpilih {
		pilih[id] = true
	}
	data.DialogKelasBuka, data.KelasID, data.KelasJudul = true, u.ID, u.Judul
	data.PilihanKelas = make([]opsiKelasUjian, len(kelas))
	for i, k := range kelas {
		data.PilihanKelas[i] = opsiKelasUjian{ID: k.ID, Nama: k.Nama, Tercentang: pilih[k.ID]}
	}
	return true
}

// bacaFormUjian membaca dan memvalidasi isian form; galat per kolom diisi ke data.
func bacaFormUjian(r *http.Request, data *dataUjian) (ujian.Masukan, bool) {
	var m ujian.Masukan
	data.FormJudul = r.FormValue("judul")
	data.FormMulai = r.FormValue("mulai")
	data.FormSelesai = r.FormValue("selesai")
	data.FormDurasi = strings.TrimSpace(r.FormValue("durasi"))
	data.FormBatas = strings.TrimSpace(r.FormValue("batas"))
	data.FormAcakSoal = r.FormValue("acak_soal") != ""
	data.FormAcakOpsi = r.FormValue("acak_opsi") != ""
	mapelRaw := r.FormValue("mapel_id")
	if id, err := strconv.ParseUint(mapelRaw, 10, 64); err == nil {
		data.FormMapelID = id
	}

	m.Judul = strings.TrimSpace(data.FormJudul)
	if n := utf8.RuneCountInString(m.Judul); n < 1 || n > ujian.MaksRuneJudul {
		data.GalatJudul = fmt.Sprintf("Judul wajib diisi, maksimal %d karakter.", ujian.MaksRuneJudul)
	}
	m.MapelID = data.FormMapelID
	if m.MapelID == 0 {
		data.GalatMapel = "Pilih mapel."
	}
	mulai, errM := time.ParseInLocation(formatWaktuForm, data.FormMulai, zonaJakarta)
	selesai, errS := time.ParseInLocation(formatWaktuForm, data.FormSelesai, zonaJakarta)
	switch {
	case errM != nil || errS != nil:
		data.GalatJadwal = "Isi tanggal dan jam mulai serta selesai."
	case !selesai.After(mulai):
		data.GalatJadwal = "Jam selesai harus setelah jam mulai."
	}
	m.Mulai, m.Selesai = mulai, selesai
	durasi, err := strconv.Atoi(data.FormDurasi)
	if err != nil || durasi < ujian.MinDurasiMenit || durasi > ujian.MaksDurasiMenit {
		data.GalatDurasi = fmt.Sprintf("Durasi %d sampai %d menit.", ujian.MinDurasiMenit, ujian.MaksDurasiMenit)
	}
	m.DurasiMenit = durasi
	if data.FormBatas != "" {
		batas, err := strconv.Atoi(data.FormBatas)
		if err != nil || batas < ujian.MinBatasPelanggaran || batas > ujian.MaksBatasPelanggaran {
			data.GalatBatas = fmt.Sprintf("Batas pelanggaran %d sampai %d.", ujian.MinBatasPelanggaran, ujian.MaksBatasPelanggaran)
		}
		m.BatasPelanggaran = batas
	}
	m.AcakSoal, m.AcakOpsi = data.FormAcakSoal, data.FormAcakOpsi
	return m, data.GalatJudul == "" && data.GalatMapel == "" && data.GalatJadwal == "" && data.GalatDurasi == "" && data.GalatBatas == ""
}

func tanganiUjianSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		var id uint64
		action := awal + "/ujian"
		if !tambah {
			if id, ok = parseIDKelas(r.PathValue("id")); !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			action = fmt.Sprintf("%s/ujian/%d", awal, id)
		}
		data := dataUjian{DialogFormBuka: true, FormTambah: tambah, FormAction: action}
		m, sah := bacaFormUjian(r, &data)

		status := http.StatusBadRequest
		if sah {
			var err error
			if tambah {
				_, err = d.KelolaUjian.Buat(r.Context(), pelaku, m)
			} else {
				_, err = d.KelolaUjian.Ubah(r.Context(), pelaku, id, m)
			}
			if err == nil {
				pesan := "ujian-diubah"
				if tambah {
					pesan = "ujian-dibuat"
				}
				http.Redirect(w, r, awal+"/ujian?pesan="+pesan, http.StatusSeeOther)
				return
			}
			st, lanjut := d.jawabGalatUjian(w, err, "simpan ujian")
			if !lanjut {
				return
			}
			status = st
			if errors.Is(err, ujian.ErrUjianBerjalan) {
				data.GalatUmum = "Ada siswa yang sedang mengerjakan. Jadwal dan aturan tidak bisa diubah; judul masih bisa."
			} else {
				data.GalatUmum = "Periksa kembali isian ujian."
			}
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}

func tanganiUjianBuat(d Deps, awal string) http.HandlerFunc { return tanganiUjianSimpan(d, awal, true) }
func tanganiUjianUbah(d Deps, awal string) http.HandlerFunc {
	return tanganiUjianSimpan(d, awal, false)
}

func tanganiUjianKelas(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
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
		mentah := r.Form["kelas_id"]
		if len(mentah) > ujian.MaksKelasPerUjian*2 {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		ids := make([]uint64, 0, len(mentah))
		for _, raw := range mentah {
			kid, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
			if err != nil || kid == 0 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			ids = append(ids, kid)
		}
		err := d.KelolaUjian.AturKelas(r.Context(), pelaku, id, ids)
		if err == nil {
			http.Redirect(w, r, awal+"/ujian?pesan=ujian-kelas", http.StatusSeeOther)
			return
		}
		status, lanjut := d.jawabGalatUjian(w, err, "atur kelas ujian")
		if !lanjut {
			return
		}
		data := dataUjian{}
		u, errA := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
		if errA != nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if !isiDialogKelas(w, r, d, pelaku, u, &data) {
			return
		}
		if errors.Is(err, ujian.ErrUjianDipakai) {
			data.GalatKelas = "Kelas yang sudah punya sesi tidak bisa dicabut."
		} else {
			data.GalatKelas = "Periksa kembali pilihan kelas."
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}

func tanganiUjianToken(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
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
		var aktif bool
		switch r.FormValue("aksi") {
		case "terbit":
			aktif = true
		case "matikan":
		default:
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		if _, err := d.KelolaUjian.AturToken(r.Context(), pelaku, id, aktif); err != nil {
			if _, lanjut := d.jawabGalatUjian(w, err, "atur token ujian"); lanjut {
				d.Renderer.Galat(w, http.StatusBadRequest)
			}
			return
		}
		http.Redirect(w, r, awal+"/ujian?pesan=ujian-token", http.StatusSeeOther)
	}
}

func tanganiUjianHapus(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		err := d.KelolaUjian.Hapus(r.Context(), pelaku, id)
		if err == nil {
			http.Redirect(w, r, awal+"/ujian?pesan=ujian-dihapus", http.StatusSeeOther)
			return
		}
		status, lanjut := d.jawabGalatUjian(w, err, "hapus ujian")
		if !lanjut {
			return
		}
		data := dataUjian{DialogHapusBuka: true, HapusID: id, GalatHapus: "Ujian ini sudah punya sesi siswa, tidak bisa dihapus."}
		if u, errA := d.KelolaUjian.Ambil(r.Context(), pelaku, id); errA == nil {
			data.HapusJudul = u.Judul
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}
