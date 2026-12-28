package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/ujian"
)

// verifikatorSoal dipenuhi *ujian.Layanan (UJ-09, G-144). Dicek lewat type assertion agar
// pengganti PengelolaUjian di tes lama tidak wajib menulis semua metode ini.
type verifikatorSoal interface {
	AjukanSoal(ctx context.Context, p auth.Pelaku, id uint64) error
	TarikPengajuan(ctx context.Context, p auth.Pelaku, id uint64) error
	LoloskanSoal(ctx context.Context, p auth.Pelaku, id uint64) error
	MintaRevisi(ctx context.Context, p auth.Pelaku, id uint64, catatan string) error
	AturSoalMassal(ctx context.Context, p auth.Pelaku, ids []uint64, a ujian.AturanSoal) (int, error)
	DaftarVerifikasi(ctx context.Context, p auth.Pelaku, status string) ([]ujian.BarisVerifikasi, error)
	HitungSoal(ctx context.Context, p auth.Pelaku, id uint64) (ujian.JumlahSoal, error)
}

// pesanVerifikasi: kode ?pesan= sesudah aksi verifikasi. Awalan "galat-" tampil sebagai peringatan.
var pesanVerifikasi = map[string]string{
	"diajukan":             "Soal diajukan ke panitia. Soal terkunci sampai panitia memeriksanya.",
	"ditarik":              "Pengajuan ditarik. Soal bisa diubah lagi.",
	"diloloskan":           "Soal diloloskan dan dikunci untuk guru.",
	"direvisi":             "Soal dikembalikan ke guru dengan catatan revisi.",
	"diatur":               "Tenggat dan target soal diperbarui.",
	"jadwal":               "Jadwal tersimpan. Guru pengampu sekarang bisa mengisi soal.",
	"galat-status":         "Aksi tidak bisa dilakukan pada status soal sekarang. Muat ulang halaman lalu coba lagi.",
	"galat-tenggat":        "Tenggat pengisian soal sudah lewat. Hubungi panitia.",
	"galat-kosong":         "Ujian ini belum punya soal.",
	"galat-pilih":          "Centang minimal satu ujian (paling banyak 500), lalu pilih tenggat atau target yang akan diubah.",
	"galat-tenggat-format": "Tanggal tenggat tidak terbaca. Isi tanggal dan jam, atau kosongkan untuk menghapus tenggat.",
	"galat-target":         "Target soal harus angka 0 sampai 200.",
	"galat-target-kosong":  "Isi minimal satu target soal. Kolom yang dikosongkan menjadi 0 (tanpa target).",
}

// kodeGalatVerifikasi memetakan galat domain ke kode pesan; "" berarti galat tak terduga.
func kodeGalatVerifikasi(err error) string {
	switch {
	case errors.Is(err, ujian.ErrStatusSoal):
		return "galat-status"
	case errors.Is(err, ujian.ErrTenggatSoal):
		return "galat-tenggat"
	case errors.Is(err, ujian.ErrSoalKosong):
		return "galat-kosong"
	case errors.Is(err, ujian.ErrInputAturan):
		return "galat-pilih"
	}
	return ""
}

// panelVerifikasi adalah kotak status di halaman soal ujian.
type panelVerifikasi struct {
	Status       string
	Label        string
	Catatan      string
	Tenggat      *time.Time
	TenggatLewat bool
	Jumlah       ujian.JumlahSoal
	Target       ujian.TargetSoal
	Admin        bool
	BisaAjukan   bool
	BisaTarik    bool
	BisaLoloskan bool
	BisaRevisi   bool
	Terkunci     bool // guru tidak bisa mengubah soal (diajukan, lolos, atau tenggat lewat)
	Dasar        string
}

func kelasStatusSoal(s string) string {
	switch s {
	case ujian.StatusSoalLolos:
		return "st-selesai"
	case ujian.StatusSoalDiajukan:
		return "st-menunggu"
	case ujian.StatusSoalRevisi:
		return "st-terkunci"
	}
	return "st-netral"
}

// susunPanelVerifikasi mengisi panel dari ujian dan hitungan soal. sekarang hanya untuk tampilan;
// keputusan kunci tetap di domain dengan jam database.
func susunPanelVerifikasi(u ujian.Ujian, j ujian.JumlahSoal, p auth.Pelaku, awal string, sekarang time.Time) panelVerifikasi {
	pv := panelVerifikasi{
		Status: u.StatusSoal, Label: ujian.LabelStatusSoal(u.StatusSoal), Catatan: u.CatatanSoal,
		Tenggat: u.TenggatSoal, Jumlah: j, Target: u.Target, Admin: p.Peran == auth.PeranAdmin,
		Dasar: fmt.Sprintf("%s/ujian/%d/soal", awal, u.ID),
	}
	pv.TenggatLewat = u.TenggatSoal != nil && !sekarang.Before(*u.TenggatSoal)
	bolehUbahStatus := pv.Admin || !pv.TenggatLewat
	bisaDiajukan := u.StatusSoal == ujian.StatusSoalDraf || u.StatusSoal == ujian.StatusSoalRevisi
	pv.BisaAjukan = bisaDiajukan && j.Total > 0 && bolehUbahStatus
	pv.BisaTarik = u.StatusSoal == ujian.StatusSoalDiajukan && bolehUbahStatus
	pv.BisaLoloskan = pv.Admin && u.StatusSoal != ujian.StatusSoalLolos && j.Total > 0
	pv.BisaRevisi = pv.Admin && (u.StatusSoal == ujian.StatusSoalDiajukan || u.StatusSoal == ujian.StatusSoalLolos)
	pv.Terkunci = !pv.Admin && (!bisaDiajukan || pv.TenggatLewat)
	return pv
}

func sekarangTampil(d Deps) time.Time {
	if d.Jam != nil {
		return d.Jam()
	}
	return time.Now()
}

// tanganiAksiStatusSoal menjalankan ajukan/tarik dari halaman soal, lalu kembali ke halaman itu.
func tanganiAksiStatusSoal(d Deps, awal string, v verifikatorSoal, aksi string) http.HandlerFunc {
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
		var err error
		pesan := ""
		switch aksi {
		case "ajukan":
			err, pesan = v.AjukanSoal(r.Context(), pelaku, id), "diajukan"
		case "tarik":
			err, pesan = v.TarikPengajuan(r.Context(), pelaku, id), "ditarik"
		case "loloskan":
			err, pesan = v.LoloskanSoal(r.Context(), pelaku, id), "diloloskan"
		}
		if err != nil {
			if pesan = kodeGalatVerifikasi(err); pesan == "" {
				jawabGalatVerifikasi(w, d, err, "aksi status soal "+aksi)
				return
			}
		}
		http.Redirect(w, r, kembaliVerifikasi(r, fmt.Sprintf("%s/ujian/%d/soal", awal, id))+"pesan="+pesan, http.StatusSeeOther)
	}
}

// kembaliVerifikasi memilih tujuan sesudah aksi: papan verifikasi bila form mengirim kembali=papan.
func kembaliVerifikasi(r *http.Request, bawaan string) string {
	if r.FormValue("kembali") == "papan" {
		tujuan := "/admin/verifikasi-soal?"
		if st := r.FormValue("status"); st != "" {
			tujuan += "status=" + statusSah(st) + "&"
		}
		return tujuan
	}
	return bawaan + "?"
}

func statusSah(s string) string {
	switch s {
	case ujian.StatusSoalDraf, ujian.StatusSoalDiajukan, ujian.StatusSoalRevisi, ujian.StatusSoalLolos:
		return s
	}
	return ""
}

func jawabGalatVerifikasi(w http.ResponseWriter, d Deps, err error, konteks string) {
	switch {
	case errors.Is(err, akses.ErrTidakBerwenang) || errors.Is(err, galat.ErrTerlarang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, ujian.ErrUjianTidakAda) || errors.Is(err, galat.ErrTidakDitemukan):
		d.Renderer.Galat(w, http.StatusNotFound)
	default:
		logGalat(d, konteks, "err", err)
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

// --- Papan verifikasi panitia (/admin/verifikasi-soal) ---

type barisVerifikasiTampil struct {
	ujian.BarisVerifikasi
	Label      string
	KelasSt    string
	Lengkap    bool
	BisaLolos  bool
	BisaRevisi bool
}

type filterStatusSoal struct {
	Nilai  string
	Label  string
	Jumlah int
	Aktif  bool
}

type dataVerifikasi struct {
	Layout
	Daftar       []barisVerifikasiTampil
	Filter       []filterStatusSoal
	Status       string
	Total        int
	PesanSukses  string
	PesanGalat   string
	DialogRevisi bool
	RevisiID     uint64
	RevisiJudul  string
	RevisiLewat  bool // tenggat sudah lewat: guru tidak bisa memperbaiki sebelum tenggat diperpanjang
	FormCatatan  string
	GalatCatatan string
	MaksCatatan  int
	FormTenggat  string
	FormPG       string
	FormJodoh    string
	FormEssay    string
}

func renderVerifikasi(w http.ResponseWriter, r *http.Request, d Deps, v verifikatorSoal, pelaku auth.Pelaku, status int, data dataVerifikasi) {
	semua, err := v.DaftarVerifikasi(r.Context(), pelaku, "")
	if err != nil {
		jawabGalatVerifikasi(w, d, err, "daftar verifikasi soal")
		return
	}
	hitung := map[string]int{}
	for _, b := range semua {
		hitung[b.StatusSoal]++
	}
	data.Total = len(semua)
	data.Filter = []filterStatusSoal{{Nilai: "", Label: "Semua", Jumlah: len(semua), Aktif: data.Status == ""}}
	for _, st := range []string{ujian.StatusSoalDraf, ujian.StatusSoalDiajukan, ujian.StatusSoalRevisi, ujian.StatusSoalLolos} {
		data.Filter = append(data.Filter, filterStatusSoal{Nilai: st, Label: ujian.LabelStatusSoal(st), Jumlah: hitung[st], Aktif: data.Status == st})
	}
	for _, b := range semua {
		if data.Status != "" && b.StatusSoal != data.Status {
			continue
		}
		data.Daftar = append(data.Daftar, barisVerifikasiTampil{
			BarisVerifikasi: b, Label: ujian.LabelStatusSoal(b.StatusSoal), KelasSt: kelasStatusSoal(b.StatusSoal),
			Lengkap:    b.Lengkap(),
			BisaLolos:  b.StatusSoal != ujian.StatusSoalLolos && b.Jumlah.Total > 0,
			BisaRevisi: b.StatusSoal == ujian.StatusSoalDiajukan || b.StatusSoal == ujian.StatusSoalLolos,
		})
		if data.DialogRevisi && b.ID == data.RevisiID {
			data.RevisiJudul = b.NamaMapel + " · " + b.Judul
			data.RevisiLewat = b.TenggatSoal != nil && !b.TenggatSoal.After(sekarangTampil(d))
		}
	}
	data.MaksCatatan = ujian.MaksRuneCatatanSoal
	data.Layout = Layout{Judul: "Verifikasi soal", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/verifikasi-soal"),
		Remah: remahStaf("/admin", Remah{Label: "Verifikasi soal"})}
	w.Header().Set("Cache-Control", "no-store")
	if err := d.Renderer.Render(w, status, "verifikasi-soal", data); err != nil {
		logGalat(d, "render verifikasi soal", "err", err)
	}
}

func tanganiVerifikasiDaftar(d Deps, v verifikatorSoal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		q := r.URL.Query()
		data := dataVerifikasi{Status: statusSah(q.Get("status"))}
		kode := q.Get("pesan")
		if strings.HasPrefix(kode, "galat-") {
			data.PesanGalat = pesanVerifikasi[kode]
		} else {
			data.PesanSukses = pesanVerifikasi[kode]
		}
		if raw := q.Get("revisi"); raw != "" {
			id, ok := parseIDKelas(raw)
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.DialogRevisi, data.RevisiID = true, id
		}
		renderVerifikasi(w, r, d, v, pelaku, http.StatusOK, data)
	}
}

func tanganiVerifikasiRevisi(d Deps, v verifikatorSoal) http.HandlerFunc {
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
		catatan := r.FormValue("catatan")
		err := v.MintaRevisi(r.Context(), pelaku, id, catatan)
		if err == nil {
			http.Redirect(w, r, kembaliVerifikasi(r, fmt.Sprintf("/admin/ujian/%d/soal", id))+"pesan=direvisi", http.StatusSeeOther)
			return
		}
		if errors.Is(err, ujian.ErrCatatanSoal) {
			renderVerifikasi(w, r, d, v, pelaku, http.StatusBadRequest, dataVerifikasi{
				Status: statusSah(r.FormValue("status")), DialogRevisi: true, RevisiID: id, FormCatatan: catatan,
				GalatCatatan: fmt.Sprintf("Tulis catatan untuk guru, paling banyak %d karakter.", ujian.MaksRuneCatatanSoal),
			})
			return
		}
		if kode := kodeGalatVerifikasi(err); kode != "" {
			http.Redirect(w, r, kembaliVerifikasi(r, fmt.Sprintf("/admin/ujian/%d/soal", id))+"pesan="+kode, http.StatusSeeOther)
			return
		}
		jawabGalatVerifikasi(w, d, err, "minta revisi soal")
	}
}

// bacaAturanForm membaca isian atur massal. Kode galat "" berarti sah.
func bacaAturanForm(r *http.Request) ([]uint64, ujian.AturanSoal, string) {
	var a ujian.AturanSoal
	var ids []uint64
	for _, raw := range r.Form["ujian_id"] {
		id, ok := parseIDKelas(raw)
		if !ok {
			return nil, a, "galat-pilih"
		}
		ids = append(ids, id)
	}
	a.UbahTenggat = r.FormValue("ubah_tenggat") == "1"
	if a.UbahTenggat {
		if raw := strings.TrimSpace(r.FormValue("tenggat")); raw != "" {
			t, err := time.ParseInLocation(formatWaktuForm, raw, zonaJakarta)
			if err != nil {
				return nil, a, "galat-tenggat-format"
			}
			a.Tenggat = &t
		}
	}
	a.UbahTarget = r.FormValue("ubah_target") == "1"
	if a.UbahTarget && strings.TrimSpace(r.FormValue("target_pg")+r.FormValue("target_jodoh")+r.FormValue("target_essay")) == "" {
		// Ketiganya kosong hampir pasti lupa mengisi; tanpa ini semua target terhapus jadi 0.
		return nil, a, "galat-target-kosong"
	}
	if a.UbahTarget {
		for _, f := range []struct {
			nama string
			ke   *int
		}{{"target_pg", &a.Target.PG}, {"target_jodoh", &a.Target.Jodoh}, {"target_essay", &a.Target.Essay}} {
			raw := strings.TrimSpace(r.FormValue(f.nama))
			if raw == "" {
				continue
			}
			n, err := strconv.Atoi(raw)
			if err != nil || n < 0 || n > ujian.MaksTargetSoal {
				return nil, a, "galat-target"
			}
			*f.ke = n
		}
	}
	return ids, a, ""
}

func tanganiVerifikasiAtur(d Deps, v verifikatorSoal) http.HandlerFunc {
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
		kembali := "/admin/verifikasi-soal?"
		if st := statusSah(r.FormValue("status")); st != "" {
			kembali += "status=" + st + "&"
		}
		ids, aturan, kode := bacaAturanForm(r)
		if kode == "" && r.FormValue("semua") == "1" {
			daftar, err := v.DaftarVerifikasi(r.Context(), pelaku, statusSah(r.FormValue("status")))
			if err != nil {
				jawabGalatVerifikasi(w, d, err, "daftar untuk atur soal massal")
				return
			}
			ids = ids[:0]
			for _, b := range daftar {
				ids = append(ids, b.ID)
			}
		}
		if kode == "" {
			_, err := v.AturSoalMassal(r.Context(), pelaku, ids, aturan)
			switch {
			case err == nil:
				kode = "diatur"
			case kodeGalatVerifikasi(err) != "":
				kode = kodeGalatVerifikasi(err)
			default:
				jawabGalatVerifikasi(w, d, err, "atur soal massal")
				return
			}
		}
		http.Redirect(w, r, kembali+"pesan="+kode, http.StatusSeeOther)
	}
}
