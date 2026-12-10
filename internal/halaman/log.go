package halaman

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
)

var zonaLog = time.FixedZone("WIB", 7*3600)

type selLog struct {
	Waktu     string
	Pelaku    string
	Aksi      string // label Indonesia, huruf awal besar
	KodeAksi  string
	Objek     string
	IP        string
	Ringkasan string
}

type opsiKelompok struct {
	Nilai string
	Label string
}

type dataLog struct {
	Layout
	DaftarPelaku  []laporan.OpsiPelaku
	Kelompok      []opsiKelompok
	Filter        laporan.FilterLog
	AdaFilter     bool
	Galat         string
	Baris         []selLog
	Total         int
	MulaiNomor    int
	AkhirNomor    int
	JumlahHalaman int
	AdaSebelumnya bool
	AdaBerikutnya bool
	URLSebelumnya string
	URLBerikutnya string
	DaftarHalaman []tautanHalaman
}

func urlLog(f laporan.FilterLog, hal int) string {
	q := url.Values{}
	if f.PenggunaID != 0 {
		q.Set("pelaku", strconv.FormatUint(f.PenggunaID, 10))
	}
	if f.Kelompok != "" {
		q.Set("kelompok", f.Kelompok)
	}
	if f.Dari != "" {
		q.Set("dari", f.Dari)
	}
	if f.Sampai != "" {
		q.Set("sampai", f.Sampai)
	}
	if hal > 1 {
		q.Set("hal", strconv.Itoa(hal))
	}
	if len(q) == 0 {
		return "/admin/log"
	}
	return "/admin/log?" + q.Encode()
}

func hurufAwalBesar(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func susunBarisLog(b laporan.BarisLog) selLog {
	pelaku := b.NamaPengguna
	switch {
	case pelaku != "":
	case b.PenggunaID != 0:
		pelaku = "Pengguna dihapus"
	case b.Objek == "siswa" && b.ObjekID != 0:
		pelaku = "Siswa #" + strconv.FormatUint(b.ObjekID, 10)
	default:
		pelaku = "Tidak dikenal"
	}
	objek := "–"
	if b.Objek != "" {
		objek = b.Objek
		if b.ObjekID != 0 {
			objek += " #" + strconv.FormatUint(b.ObjekID, 10)
		}
	}
	return selLog{
		Waktu: b.Waktu.In(zonaLog).Format("02/01/2006 15.04"), Pelaku: pelaku,
		Aksi: hurufAwalBesar(laporan.LabelAksi(b.Aksi)), KodeAksi: b.Aksi,
		Objek: objek, IP: b.IP, Ringkasan: b.Ringkasan,
	}
}

func tanganiLog(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.LogAktivitas == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		f := laporan.FilterLog{
			Kelompok: strings.TrimSpace(q.Get("kelompok")),
			Dari:     strings.TrimSpace(q.Get("dari")),
			Sampai:   strings.TrimSpace(q.Get("sampai")),
		}
		f.PenggunaID, _ = strconv.ParseUint(q.Get("pelaku"), 10, 64)
		f.Halaman, _ = strconv.Atoi(q.Get("hal"))

		data := dataLog{Filter: f}
		status := http.StatusOK
		hasil, err := d.LogAktivitas.DaftarLog(r.Context(), pelaku, f)
		switch {
		case errors.Is(err, galat.ErrTidakValid):
			status = http.StatusBadRequest
			data.Galat = "Filter tidak valid. Periksa kelompok aksi dan rentang tanggal."
			data.Filter = laporan.FilterLog{}
		case err != nil:
			jawabGalatEssay(w, d, err, "muat log aktivitas")
			return
		}
		opsi, err := d.LogAktivitas.PelakuLog(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat pelaku log")
			return
		}
		data.DaftarPelaku = opsi
		for _, k := range laporan.KelompokLog() {
			data.Kelompok = append(data.Kelompok, opsiKelompok{Nilai: k, Label: k})
		}
		data.AdaFilter = data.Filter != (laporan.FilterLog{}) && (f.PenggunaID != 0 || f.Kelompok != "" || f.Dari != "" || f.Sampai != "")
		data.Total = hasil.Total
		data.JumlahHalaman = hasil.JumlahHalaman
		for _, b := range hasil.Baris {
			data.Baris = append(data.Baris, susunBarisLog(b))
		}
		if hasil.Total > 0 {
			data.MulaiNomor = (hasil.Halaman-1)*laporan.UkuranHalamanLog + 1
			data.AkhirNomor = data.MulaiNomor + len(hasil.Baris) - 1
		}
		fh := data.Filter
		if hasil.Halaman > 1 {
			data.AdaSebelumnya = true
			data.URLSebelumnya = urlLog(fh, hasil.Halaman-1)
		}
		if hasil.Halaman < hasil.JumlahHalaman {
			data.AdaBerikutnya = true
			data.URLBerikutnya = urlLog(fh, hasil.Halaman+1)
		}
		awal := max(1, hasil.Halaman-2)
		akhir := min(hasil.JumlahHalaman, awal+4)
		awal = max(1, akhir-4)
		for i := awal; hasil.Total > 0 && i <= akhir; i++ {
			data.DaftarHalaman = append(data.DaftarHalaman, tautanHalaman{Nomor: i, Href: urlLog(fh, i), Aktif: i == hasil.Halaman})
		}
		data.Layout = Layout{
			Judul:  "Log aktivitas",
			Pelaku: pelaku,
			Menu:   MenuUntuk(pelaku.Peran, "/admin/log"),
			Remah:  []Remah{{Label: "Pemantauan", Grup: true}, {Label: "Log aktivitas"}},
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, status, "log", &data); err != nil && d.Log != nil {
			d.Log.Error("render log aktivitas", "err", err)
		}
	}
}
