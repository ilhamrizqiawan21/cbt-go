package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cbt-go/internal/auth"

	"cbt-go/internal/master"
)

type pembacaTahunAjaran interface {
	DaftarTahunAjaran(context.Context) ([]master.TahunAjaran, error)
}

type pengelolaTahunAjaran interface {
	pembacaTahunAjaran
	BuatTahunAjaran(context.Context, uint64, string, string, bool) (master.TahunAjaran, error)
	UbahTahunAjaran(context.Context, uint64, uint64, string, string) (master.TahunAjaran, error)
	HapusTahunAjaran(context.Context, uint64, uint64) error
	AktifkanTahunAjaran(context.Context, uint64, uint64) (master.TahunAjaran, error)
	PetakanRombel(context.Context, uint64, []master.PetaRombel) (master.HasilPetaRombel, error)
}

// nilaiLulus adalah nilai pilihan tujuan untuk meluluskan siswa kelas puncak.
const nilaiLulus = "lulus"

type barisRombel struct {
	master.Kelas
	Puncak  bool
	Saran   string // "" | ID kelas tujuan | nilaiLulus
	Pilihan string // nilai terpilih saat render ulang setelah galat
}

type tingkatRombel struct {
	Tingkat     int
	JumlahAktif int
	Baris       []barisRombel
}

type dataTahunAjaran struct {
	Layout
	Daftar          []master.TahunAjaran
	Pesan           string
	DialogFormBuka  bool
	FormModeTambah  bool
	FormAction      string
	FormNama        string
	FormSemester    string
	FormAktif       bool
	GalatNama       string
	GalatUmum       string
	DialogHapusBuka bool
	HapusID         uint64
	HapusNama       string
	GalatHapus      string
}

type dataPemetaanRombel struct {
	Layout
	Tingkat     []tingkatRombel
	Pesan       string
	GalatRombel string
}

func tanganiTahunAjaran(d Deps, l pengelolaTahunAjaran) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			simpanTahunAjaran(w, r, d, l, p)
			return
		}
		data := dataTahunAjaran{}
		switch r.URL.Query().Get("pesan") {
		case "tahun-disimpan":
			data.Pesan = "Tahun ajaran disimpan."
		case "tahun-aktif":
			data.Pesan = "Tahun ajaran aktif diperbarui."
		case "tahun-diubah":
			data.Pesan = "Tahun ajaran diperbarui."
		case "tahun-dihapus":
			data.Pesan = "Tahun ajaran dihapus."
		}
		renderTahunAjaran(w, r, d, l, p, http.StatusOK, data)
	}
}

func renderTahunAjaran(w http.ResponseWriter, r *http.Request, d Deps, l pengelolaTahunAjaran, p auth.Pelaku, status int, data dataTahunAjaran) {
	daftar, err := l.DaftarTahunAjaran(r.Context())
	if err != nil {
		jawabGalatEssay(w, d, err, "daftar tahun ajaran")
		return
	}
	data.Layout = Layout{Judul: "Tahun ajaran", Pelaku: p, Menu: MenuUntuk(p.Peran, "/admin/pengaturan"),
		Remah: remahStaf("/admin", Remah{Label: "Pengaturan", Href: "/admin/pengaturan"}, Remah{Label: "Tahun ajaran"})}
	data.Daftar = daftar
	if data.FormAction == "" {
		data.FormAction = urlTahunAjaran
	}
	for _, t := range daftar {
		if t.ID == data.HapusID {
			data.HapusNama = t.Nama + " " + t.Semester
		}
	}
	if err := d.Renderer.Render(w, status, "tahun-ajaran", data); err != nil && d.Log != nil {
		d.Log.Error("render tahun ajaran", "err", err)
	}
}

func tanganiPemetaanRombel(d Deps, l pengelolaTahunAjaran) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			simpanPemetaanRombel(w, r, d, l, p)
			return
		}
		data := dataPemetaanRombel{}
		q := r.URL.Query()
		if q.Get("pesan") == "rombel-dipetakan" {
			pindah, _ := strconv.Atoi(q.Get("pindah"))
			lulus, _ := strconv.Atoi(q.Get("lulus"))
			data.Pesan = pesanPetaRombel(pindah, lulus)
		}
		renderPemetaanRombel(w, r, d, p, http.StatusOK, data, nil)
	}
}

func renderPemetaanRombel(w http.ResponseWriter, r *http.Request, d Deps, p auth.Pelaku, status int, data dataPemetaanRombel, pilihan url.Values) {
	kelas, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		jawabGalatEssay(w, d, err, "daftar kelas untuk pemetaan")
		return
	}
	data.Layout = Layout{Judul: "Pemetaan rombel", Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path),
		Remah: remahStaf("/admin", Remah{Label: "Pemetaan rombel"})}
	data.Tingkat = susunRombel(kelas, pilihan)
	if err := d.Renderer.Render(w, status, "pemetaan-rombel", data); err != nil && d.Log != nil {
		d.Log.Error("render pemetaan rombel", "err", err)
	}
}

// susunRombel mengelompokkan kelas per tingkat (DaftarKelas sudah urut tingkat, nama)
// dan mengisi saran naik kelas: 7A -> 8A (atau VII A -> VIII A), kelas puncak -> lulus.
func susunRombel(kelas []master.Kelas, pilihan url.Values) []tingkatRombel {
	perNama := map[string]uint64{}
	for _, k := range kelas {
		perNama[kunciNamaKelas(k.Tingkat, k.Nama)] = k.ID
	}
	var out []tingkatRombel
	for _, k := range kelas {
		if len(out) == 0 || out[len(out)-1].Tingkat != k.Tingkat {
			out = append(out, tingkatRombel{Tingkat: k.Tingkat})
		}
		b := barisRombel{Kelas: k, Puncak: k.Tingkat == master.TingkatMaks,
			Pilihan: pilihan.Get(fmt.Sprintf("tujuan_%d", k.ID))}
		if b.Puncak {
			b.Saran = nilaiLulus
		} else if nama, ok := namaNaikKelas(k.Tingkat, k.Nama); ok {
			if id, ada := perNama[kunciNamaKelas(k.Tingkat+1, nama)]; ada {
				b.Saran = strconv.FormatUint(id, 10)
			}
		}
		g := &out[len(out)-1]
		g.JumlahAktif += k.JumlahAktif
		g.Baris = append(g.Baris, b)
	}
	return out
}

func kunciNamaKelas(tingkat int, nama string) string {
	return strconv.Itoa(tingkat) + "|" + strings.ToUpper(strings.TrimSpace(nama))
}

var romawiTingkat = map[int]string{7: "VII", 8: "VIII", 9: "IX"}

// namaNaikKelas mengganti awalan tingkat pada nama kelas dengan tingkat berikutnya.
func namaNaikKelas(tingkat int, nama string) (string, bool) {
	nama = strings.TrimSpace(nama)
	if s := strconv.Itoa(tingkat); strings.HasPrefix(nama, s) {
		sisa := nama[len(s):]
		if sisa == "" || sisa[0] < '0' || sisa[0] > '9' {
			return strconv.Itoa(tingkat+1) + sisa, true
		}
	}
	rom, romBaru := romawiTingkat[tingkat], romawiTingkat[tingkat+1]
	if rom != "" && romBaru != "" && strings.HasPrefix(strings.ToUpper(nama), rom) {
		sisa := nama[len(rom):]
		if sisa == "" || !strings.ContainsRune("IVXivx", rune(sisa[0])) {
			return romBaru + sisa, true
		}
	}
	return "", false
}

func pesanPetaRombel(pindah, lulus int) string {
	switch {
	case pindah > 0 && lulus > 0:
		return fmt.Sprintf("Pemetaan rombel selesai: %d siswa pindah kelas dan %d siswa diluluskan.", pindah, lulus)
	case lulus > 0:
		return fmt.Sprintf("Pemetaan rombel selesai: %d siswa diluluskan.", lulus)
	default:
		return fmt.Sprintf("Pemetaan rombel selesai: %d siswa pindah kelas.", pindah)
	}
}

// bacaPetaRombel membaca field tujuan_<asal> = "" | <id kelas> | "lulus".
func bacaPetaRombel(form url.Values) ([]master.PetaRombel, bool) {
	var peta []master.PetaRombel
	for nama, nilai := range form {
		if !strings.HasPrefix(nama, "tujuan_") || len(nilai) != 1 || nilai[0] == "" {
			continue
		}
		asal, sah := parseIDKelas(strings.TrimPrefix(nama, "tujuan_"))
		if !sah {
			return nil, false
		}
		if nilai[0] == nilaiLulus {
			peta = append(peta, master.PetaRombel{AsalID: asal, Lulus: true})
			continue
		}
		tujuan, sah := parseIDKelas(nilai[0])
		if !sah {
			return nil, false
		}
		peta = append(peta, master.PetaRombel{AsalID: asal, TujuanID: tujuan})
	}
	return peta, true
}

func pesanGalatRombel(err error) (string, int, bool) {
	switch {
	case errors.Is(err, master.ErrPetaRombelSedangUjian):
		return "Pemetaan dibatalkan: masih ada siswa dari kelas asal yang sedang mengerjakan ujian. Tunggu ujian selesai, lalu terapkan lagi.", http.StatusConflict, true
	case errors.Is(err, master.ErrSiswaLulusTingkat):
		return fmt.Sprintf("Hanya kelas %d yang dapat diluluskan. Pilih kelas tujuan untuk kelas lainnya.", master.TingkatMaks), http.StatusUnprocessableEntity, true
	case errors.Is(err, master.ErrPetaRombelInput):
		return "Belum ada kelas yang dipindahkan. Pilih tujuan untuk sedikitnya satu kelas, atau tekan Isi saran naik kelas.", http.StatusUnprocessableEntity, true
	}
	return "", 0, false
}

func simpanTahunAjaran(w http.ResponseWriter, r *http.Request, d Deps, l pengelolaTahunAjaran, p auth.Pelaku) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	var err error
	var pesan string
	switch r.PostForm.Get("aksi") {
	case "buat":
		_, err = l.BuatTahunAjaran(r.Context(), p.ID, r.PostForm.Get("nama"), r.PostForm.Get("semester"), r.PostForm.Get("aktif") == "1")
		pesan = "tahun-disimpan"
	case "aktifkan":
		id, sah := parseIDKelas(r.PostForm.Get("tahun_id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		_, err = l.AktifkanTahunAjaran(r.Context(), p.ID, id)
		pesan = "tahun-aktif"
	default:
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	if err != nil {
		form := dataTahunAjaran{FormModeTambah: true, FormAction: urlTahunAjaran, FormNama: r.PostForm.Get("nama"),
			FormSemester: r.PostForm.Get("semester"), FormAktif: r.PostForm.Get("aktif") == "1"}
		galatFormTahunAjaran(w, r, d, l, p, form, err, "simpan tahun ajaran")
		return
	}
	http.Redirect(w, r, "/admin/tahun-ajaran?pesan="+pesan, http.StatusSeeOther)
}

const urlTahunAjaran = "/admin/tahun-ajaran"

// galatFormTahunAjaran menampilkan ulang dialog dengan isian semula bila galat berasal dari isian.
func galatFormTahunAjaran(w http.ResponseWriter, r *http.Request, d Deps, l pengelolaTahunAjaran, p auth.Pelaku, data dataTahunAjaran, err error, konteks string) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, master.ErrTahunAjaranAda):
		status = http.StatusConflict
		data.GalatNama = "Tahun ajaran dan semester ini sudah ada."
	case errors.Is(err, master.ErrInputTahunAjaran):
		data.GalatNama = "Tulis seperti 2026/2027. Tahun kedua harus satu tahun setelah tahun pertama."
	default:
		jawabGalatEssay(w, d, err, konteks)
		return
	}
	data.DialogFormBuka = true
	renderTahunAjaran(w, r, d, l, p, status, data)
}

func tanganiTahunAjaranUbah(d Deps, l pengelolaTahunAjaran) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ada := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ada || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		nama, semester := r.PostForm.Get("nama"), r.PostForm.Get("semester")
		if _, err := l.UbahTahunAjaran(r.Context(), p.ID, id, nama, semester); err != nil {
			form := dataTahunAjaran{FormAction: fmt.Sprintf("%s/%d", urlTahunAjaran, id), FormNama: nama, FormSemester: semester}
			galatFormTahunAjaran(w, r, d, l, p, form, err, "ubah tahun ajaran")
			return
		}
		http.Redirect(w, r, urlTahunAjaran+"?pesan=tahun-diubah", http.StatusSeeOther)
	}
}

func tanganiTahunAjaranHapus(d Deps, l pengelolaTahunAjaran) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ada := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ada || !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		err := l.HapusTahunAjaran(r.Context(), p.ID, id)
		if err == nil {
			http.Redirect(w, r, urlTahunAjaran+"?pesan=tahun-dihapus", http.StatusSeeOther)
			return
		}
		data := dataTahunAjaran{DialogHapusBuka: true, HapusID: id}
		switch {
		case errors.Is(err, master.ErrTahunAjaranDipakai):
			data.GalatHapus = "Tahun ajaran ini sudah dipakai ujian, jadi tidak bisa dihapus."
		case errors.Is(err, master.ErrTahunAjaranAktif):
			data.GalatHapus = "Tahun ajaran ini sedang aktif. Aktifkan tahun ajaran lain dulu."
		default:
			jawabGalatEssay(w, d, err, "hapus tahun ajaran")
			return
		}
		renderTahunAjaran(w, r, d, l, p, http.StatusConflict, data)
	}
}

func simpanPemetaanRombel(w http.ResponseWriter, r *http.Request, d Deps, l pengelolaTahunAjaran, p auth.Pelaku) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil || r.PostForm.Get("aksi") != "petakan" {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	peta, sah := bacaPetaRombel(r.PostForm)
	if !sah {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	hasil, err := l.PetakanRombel(r.Context(), p.ID, peta)
	if teks, status, ok := pesanGalatRombel(err); ok {
		renderPemetaanRombel(w, r, d, p, status, dataPemetaanRombel{GalatRombel: teks}, r.PostForm)
		return
	}
	if err != nil {
		jawabGalatEssay(w, d, err, "petakan rombel")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/pemetaan-rombel?pesan=rombel-dipetakan&pindah=%d&lulus=%d", hasil.Pindah, hasil.Lulus), http.StatusSeeOther)
}
