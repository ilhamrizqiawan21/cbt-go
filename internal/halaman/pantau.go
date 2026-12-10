package halaman

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
)

// PembacaPantau adalah bagian *laporan.Layanan untuk layar pemantauan live (PW-05),
// log kecurangan (PW-06), dan hasil lintas ujian (LP-05). Hanya admin (domain).
type PembacaPantau interface {
	Pemantauan(ctx context.Context, p auth.Pelaku) ([]laporan.BarisPantau, error)
	DaftarPelanggaran(ctx context.Context, p auth.Pelaku, f laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error)
	OpsiFilterPelanggaran(ctx context.Context, p auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error)
	HasilLintas(ctx context.Context, p auth.Pelaku, halaman int) (laporan.HalamanHasil, error)
}

var labelJenisPelanggaran = map[string]string{
	"pindah_tab": "Pindah tab", "blur": "Keluar jendela",
	"keluar_fullscreen": "Keluar layar penuh", "copy_paste": "Salin atau tempel",
}

func labelJenis(j string) string {
	if l, ok := labelJenisPelanggaran[j]; ok {
		return l
	}
	return hurufAwalBesar(strings.ReplaceAll(j, "_", " "))
}

func labelPerangkat(d string) string {
	switch d {
	case "hp":
		return "HP"
	case "laptop":
		return "Laptop"
	}
	return "–"
}

// ---- PW-05 ----

type selPantau struct {
	laporan.BarisPantau
	Jadwal string
}

type dataPantau struct {
	Layout
	Baris                          []selPantau
	Mengerjakan, Terkunci, Offline int
	Pelanggaran                    int
}

func tanganiPantau(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		baris, err := d.Pantau.Pemantauan(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat pemantauan")
			return
		}
		data := dataPantau{}
		for _, b := range baris {
			data.Baris = append(data.Baris, selPantau{BarisPantau: b, Jadwal: b.Mulai.In(zonaLog).Format("15.04") + " - " + b.Selesai.In(zonaLog).Format("15.04")})
			data.Mengerjakan += b.Mengerjakan
			data.Terkunci += b.Terkunci
			data.Offline += b.Offline
			data.Pelanggaran += b.Pelanggaran
		}
		data.Layout = Layout{
			Judul: "Ujian berlangsung", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/pemantauan"),
			Remah: []Remah{{Label: "Pemantauan", Grup: true}, {Label: "Ujian berlangsung"}},
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "pantau", &data); err != nil && d.Log != nil {
			d.Log.Error("render pemantauan", "err", err)
		}
	}
}

// ---- PW-06 ----

type selPelanggaran struct {
	Waktu, NIS, Siswa, Kelas, Ujian, Jenis, Perangkat string
	UjianID                                           uint64
}

type selRingkasJenis struct {
	Label  string
	Jumlah int
}

type dataPelanggaran struct {
	Layout
	Filter        laporan.FilterPelanggaran
	DaftarUjian   []laporan.OpsiUjian
	DaftarKelas   []laporan.KelasOpsi
	DaftarJenis   []opsiKelompok
	AdaFilter     bool
	Galat         string
	Baris         []selPelanggaran
	Ringkasan     []selRingkasJenis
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

func urlPelanggaran(f laporan.FilterPelanggaran, hal int) string {
	q := url.Values{}
	if f.UjianID != 0 {
		q.Set("ujian", strconv.FormatUint(f.UjianID, 10))
	}
	if f.KelasID != 0 {
		q.Set("kelas", strconv.FormatUint(f.KelasID, 10))
	}
	if f.Jenis != "" {
		q.Set("jenis", f.Jenis)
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
		return "/admin/pelanggaran"
	}
	return "/admin/pelanggaran?" + q.Encode()
}

func tanganiPelanggaran(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		f := laporan.FilterPelanggaran{
			Jenis:  strings.TrimSpace(q.Get("jenis")),
			Dari:   strings.TrimSpace(q.Get("dari")),
			Sampai: strings.TrimSpace(q.Get("sampai")),
		}
		f.UjianID, _ = strconv.ParseUint(q.Get("ujian"), 10, 64)
		f.KelasID, _ = strconv.ParseUint(q.Get("kelas"), 10, 64)
		f.Halaman, _ = strconv.Atoi(q.Get("hal"))

		data := dataPelanggaran{Filter: f}
		status := http.StatusOK
		hasil, err := d.Pantau.DaftarPelanggaran(r.Context(), pelaku, f)
		switch {
		case errors.Is(err, galat.ErrTidakValid):
			status = http.StatusBadRequest
			data.Galat = "Filter tidak valid. Periksa rentang tanggal."
			data.Filter = laporan.FilterPelanggaran{}
		case err != nil:
			jawabGalatEssay(w, d, err, "muat pelanggaran")
			return
		}
		data.DaftarUjian, data.DaftarKelas, err = d.Pantau.OpsiFilterPelanggaran(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat opsi pelanggaran")
			return
		}
		for _, j := range []string{"pindah_tab", "blur", "keluar_fullscreen", "copy_paste"} {
			data.DaftarJenis = append(data.DaftarJenis, opsiKelompok{Nilai: j, Label: labelJenis(j)})
		}
		fh := data.Filter
		data.AdaFilter = fh.UjianID != 0 || fh.KelasID != 0 || fh.Jenis != "" || fh.Dari != "" || fh.Sampai != ""
		data.Total = hasil.Total
		data.JumlahHalaman = hasil.JumlahHalaman
		for _, j := range hasil.Ringkasan {
			data.Ringkasan = append(data.Ringkasan, selRingkasJenis{Label: labelJenis(j.Jenis), Jumlah: j.Jumlah})
		}
		for _, b := range hasil.Baris {
			data.Baris = append(data.Baris, selPelanggaran{
				Waktu: waktuLog(b.Waktu), NIS: b.NIS, Siswa: b.Siswa, Kelas: b.Kelas,
				Ujian: b.Ujian, UjianID: b.UjianID, Jenis: labelJenis(b.Jenis), Perangkat: labelPerangkat(b.Perangkat),
			})
		}
		if hasil.Total > 0 {
			data.MulaiNomor = (hasil.Halaman-1)*laporan.UkuranHalamanPantau + 1
			data.AkhirNomor = data.MulaiNomor + len(hasil.Baris) - 1
		}
		if hasil.Halaman > 1 {
			data.AdaSebelumnya, data.URLSebelumnya = true, urlPelanggaran(fh, hasil.Halaman-1)
		}
		if hasil.Halaman < hasil.JumlahHalaman {
			data.AdaBerikutnya, data.URLBerikutnya = true, urlPelanggaran(fh, hasil.Halaman+1)
		}
		awal := max(1, hasil.Halaman-2)
		akhir := min(hasil.JumlahHalaman, awal+4)
		awal = max(1, akhir-4)
		for i := awal; hasil.Total > 0 && i <= akhir; i++ {
			data.DaftarHalaman = append(data.DaftarHalaman, tautanHalaman{Nomor: i, Href: urlPelanggaran(fh, i), Aktif: i == hasil.Halaman})
		}
		data.Layout = Layout{
			Judul: "Pelanggaran", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/pelanggaran"),
			Remah: []Remah{{Label: "Pemantauan", Grup: true}, {Label: "Pelanggaran"}},
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, status, "pelanggaran", &data); err != nil && d.Log != nil {
			d.Log.Error("render pelanggaran", "err", err)
		}
	}
}

// ---- LP-05 ----

type selHasil struct {
	laporan.BarisHasil
	Jadwal      string
	StatusLabel string
	StatusKelas string
	RataNilai   string
}

type dataHasil struct {
	Layout
	Baris         []selHasil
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

func urlHasil(hal int) string {
	if hal > 1 {
		return "/admin/hasil?hal=" + strconv.Itoa(hal)
	}
	return "/admin/hasil"
}

func tanganiHasil(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		hal, _ := strconv.Atoi(r.URL.Query().Get("hal"))
		hasil, err := d.Pantau.HasilLintas(r.Context(), pelaku, hal)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat hasil lintas ujian")
			return
		}
		data := dataHasil{Total: hasil.Total, JumlahHalaman: hasil.JumlahHalaman}
		for _, b := range hasil.Baris {
			s := selHasil{BarisHasil: b, Jadwal: waktuLog(b.Mulai), RataNilai: "–"}
			switch b.Status {
			case "berlangsung":
				s.StatusLabel, s.StatusKelas = "Berlangsung", "st-berlangsung"
			case "terjadwal":
				s.StatusLabel, s.StatusKelas = "Terjadwal", "st-netral"
			default:
				s.StatusLabel, s.StatusKelas = "Selesai", "st-selesai"
			}
			if b.Ringkas.AdaNilai {
				s.RataNilai = strconv.Itoa(b.Ringkas.RataNilai)
			}
			data.Baris = append(data.Baris, s)
		}
		if hasil.Total > 0 {
			data.MulaiNomor = (hasil.Halaman-1)*laporan.UkuranHalamanPantau + 1
			data.AkhirNomor = data.MulaiNomor + len(hasil.Baris) - 1
		}
		if hasil.Halaman > 1 {
			data.AdaSebelumnya, data.URLSebelumnya = true, urlHasil(hasil.Halaman-1)
		}
		if hasil.Halaman < hasil.JumlahHalaman {
			data.AdaBerikutnya, data.URLBerikutnya = true, urlHasil(hasil.Halaman+1)
		}
		awal := max(1, hasil.Halaman-2)
		akhir := min(hasil.JumlahHalaman, awal+4)
		awal = max(1, akhir-4)
		for i := awal; hasil.Total > 0 && i <= akhir; i++ {
			data.DaftarHalaman = append(data.DaftarHalaman, tautanHalaman{Nomor: i, Href: urlHasil(i), Aktif: i == hasil.Halaman})
		}
		data.Layout = Layout{
			Judul: "Hasil dan rekap", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/hasil"),
			Remah: []Remah{{Label: "Ujian", Grup: true}, {Label: "Hasil & rekap"}},
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "hasil", &data); err != nil && d.Log != nil {
			d.Log.Error("render hasil", "err", err)
		}
	}
}
