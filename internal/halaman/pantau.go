package halaman

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
)

// PembacaPantau adalah bagian *laporan.Layanan untuk layar pemantauan live (PW-05),
// dan log kecurangan (PW-06). Hanya admin (domain).
type PembacaPantau interface {
	Pemantauan(ctx context.Context, p auth.Pelaku) ([]laporan.BarisPantau, error)
	DaftarPelanggaran(ctx context.Context, p auth.Pelaku, f laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error)
	OpsiFilterPelanggaran(ctx context.Context, p auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error)
}

var labelJenisPelanggaran = map[string]string{
	"pindah_tab": "Pindah tab", "blur": "Keluar jendela",
	"keluar_fullscreen": "Keluar layar penuh", "copy_paste": "Salin atau tempel",
	"lepas_sematan": "Lepas sematan layar", // EB-06: APK, langsung mengunci ujian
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
	Pelanggaran, Peserta           int
	Selesai, BelumMulai            int
	Diperbarui                     time.Time
	Awal                           string
}

type pembacaPantauGuru interface {
	PemantauanGuru(ctx context.Context, p auth.Pelaku) ([]laporan.BarisPantau, error)
}

func tanganiPantau(d Deps, awalan ...string) http.HandlerFunc {
	awalPeran := "/admin"
	if len(awalan) > 0 {
		awalPeran = awalan[0]
	}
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
		baca := d.Pantau.Pemantauan
		if guru, ok := d.Pantau.(pembacaPantauGuru); ok && awalPeran == "/guru" {
			baca = guru.PemantauanGuru
		}
		baris, err := baca(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat pemantauan")
			return
		}
		data := dataPantau{Awal: awalPeran, Diperbarui: d.sekarang()}
		for _, b := range baris {
			data.Peserta += b.Peserta
			data.Selesai += b.SelesaiN
			data.BelumMulai += b.BelumMulai
			data.Baris = append(data.Baris, selPantau{BarisPantau: b, Jadwal: b.Mulai.In(zonaLog).Format("15.04") + " - " + b.Selesai.In(zonaLog).Format("15.04")})
			data.Mengerjakan += b.Mengerjakan
			data.Terkunci += b.Terkunci
			data.Offline += b.Offline
			data.Pelanggaran += b.Pelanggaran
		}
		data.Layout = Layout{
			Judul: "Monitor ujian", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, awalPeran+"/pemantauan"),
			Remah: remahStaf(awalPeran, Remah{Label: "Monitor ujian"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "pantau", &data); err != nil && d.Log != nil {
			d.Log.Error("render pemantauan", "err", err)
		}
	}
}

// ---- PW-06 ----

type selPelanggaran struct {
	Waktu, Tanggal, Jam, NIS, Siswa, Kelas, Ujian, Jenis, Perangkat string
	KelasJenis                                                      string
	UjianID                                                         uint64
}

// kelasBadgeJenis memilih warna badge menurut bobot pelanggaran.
func kelasBadgeJenis(j string) string {
	switch j {
	case "copy_paste", "lepas_sematan":
		return "st-terkunci"
	case "keluar_fullscreen", "blur":
		return "st-menunggu"
	case "pindah_tab":
		return "st-berlangsung"
	}
	return "st-netral"
}

type selRingkasJenis struct {
	Label, Href, KelasJenis, Ikon, Kat string
	Jumlah, Persen                     int
	Aktif                              bool
}

// ikonKatJenis memilih ikon dan warna kategori kartu ringkasan per jenis.
func ikonKatJenis(j string) (ikon, kat string) {
	switch j {
	case "copy_paste":
		return "i-clipboard-list", "kat-bahaya"
	case "keluar_fullscreen":
		return "i-maximize", "kat-peringatan"
	case "blur":
		return "i-eye-off", "kat-peringatan"
	case "pindah_tab":
		return "i-layers", "kat-ujian"
	case "lepas_sematan":
		return "i-lock-open", "kat-bahaya"
	}
	return "i-shield-alert", "kat-pelanggaran"
}

type dataPelanggaran struct {
	Awal string
	Layout
	Filter         laporan.FilterPelanggaran
	DaftarUjian    []laporan.OpsiUjian
	DaftarKelas    []laporan.KelasOpsi
	DaftarJenis    []opsiKelompok
	AdaFilter      bool
	FilterLanjutan int
	Galat          string
	Baris          []selPelanggaran
	Ringkasan      []selRingkasJenis
	URLSemuaJenis  string
	Total          int
	MulaiNomor     int
	AkhirNomor     int
	JumlahHalaman  int
	AdaSebelumnya  bool
	AdaBerikutnya  bool
	URLSebelumnya  string
	URLBerikutnya  string
	DaftarHalaman  []tautanHalaman
}

func urlPelanggaran(f laporan.FilterPelanggaran, hal int, awalan ...string) string {
	awal := "/admin"
	if len(awalan) > 0 {
		awal = awalan[0]
	}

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
		return awal + "/pelanggaran"
	}
	return awal + "/pelanggaran?" + q.Encode()
}

func tanganiPelanggaran(d Deps, awalan ...string) http.HandlerFunc {
	awalPeran := "/admin"
	if len(awalan) > 0 {
		awalPeran = awalan[0]
	}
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

		data := dataPelanggaran{Filter: f, Awal: awalPeran}
		status := http.StatusOK

		baca, opsi := d.Pantau.DaftarPelanggaran, d.Pantau.OpsiFilterPelanggaran
		if guru, ok := d.Pantau.(pembacaLaporanGuru); ok && awalPeran == "/guru" {
			baca, opsi = guru.DaftarPelanggaranGuru, guru.OpsiFilterPelanggaranGuru
		}
		hasil, err := baca(r.Context(), pelaku, f)
		switch {
		case errors.Is(err, galat.ErrTidakValid):
			status = http.StatusBadRequest
			data.Galat = "Filter tidak valid. Periksa rentang tanggal."
			data.Filter = laporan.FilterPelanggaran{}
		case err != nil:
			jawabGalatEssay(w, d, err, "muat pelanggaran")
			return
		}
		data.DaftarUjian, data.DaftarKelas, err = opsi(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat opsi pelanggaran")
			return
		}
		for _, j := range []string{"pindah_tab", "blur", "keluar_fullscreen", "copy_paste", "lepas_sematan"} {
			data.DaftarJenis = append(data.DaftarJenis, opsiKelompok{Nilai: j, Label: labelJenis(j)})
		}
		fh := data.Filter
		data.AdaFilter = fh.UjianID != 0 || fh.KelasID != 0 || fh.Jenis != "" || fh.Dari != "" || fh.Sampai != ""
		if fh.Jenis != "" {
			data.FilterLanjutan++
		}
		if fh.Dari != "" {
			data.FilterLanjutan++
		}
		if fh.Sampai != "" {
			data.FilterLanjutan++
		}
		data.Total = hasil.Total
		data.JumlahHalaman = hasil.JumlahHalaman
		semuaJenis := fh
		semuaJenis.Jenis = ""
		data.URLSemuaJenis = urlPelanggaran(semuaJenis, 1, awalPeran)
		for _, j := range hasil.Ringkasan {
			saring := fh
			saring.Jenis = j.Jenis
			ikon, kat := ikonKatJenis(j.Jenis)
			persen := 0
			if hasil.Total > 0 {
				persen = (j.Jumlah*100 + hasil.Total/2) / hasil.Total
			}
			data.Ringkasan = append(data.Ringkasan, selRingkasJenis{
				Label: labelJenis(j.Jenis), Jumlah: j.Jumlah, Persen: persen, Ikon: ikon, Kat: kat,
				Href: urlPelanggaran(saring, 1, awalPeran), Aktif: fh.Jenis == j.Jenis,
			})
		}
		for _, b := range hasil.Baris {
			waktu := waktuLog(b.Waktu)
			tgl, jam, _ := strings.Cut(waktu, ", ")
			data.Baris = append(data.Baris, selPelanggaran{
				Waktu: waktu, Tanggal: tgl, Jam: jam, KelasJenis: kelasBadgeJenis(b.Jenis), NIS: b.NIS, Siswa: b.Siswa, Kelas: b.Kelas,
				Ujian: b.Ujian, UjianID: b.UjianID, Jenis: labelJenis(b.Jenis), Perangkat: labelPerangkat(b.Perangkat),
			})
		}
		if hasil.Total > 0 {
			data.MulaiNomor = (hasil.Halaman-1)*laporan.UkuranHalamanPantau + 1
			data.AkhirNomor = data.MulaiNomor + len(hasil.Baris) - 1
		}
		if hasil.Halaman > 1 {
			data.AdaSebelumnya, data.URLSebelumnya = true, urlPelanggaran(fh, hasil.Halaman-1, awalPeran)
		}
		if hasil.Halaman < hasil.JumlahHalaman {
			data.AdaBerikutnya, data.URLBerikutnya = true, urlPelanggaran(fh, hasil.Halaman+1, awalPeran)
		}
		awal := max(1, hasil.Halaman-2)
		akhir := min(hasil.JumlahHalaman, awal+4)
		awal = max(1, akhir-4)
		for i := awal; hasil.Total > 0 && i <= akhir; i++ {
			data.DaftarHalaman = append(data.DaftarHalaman, tautanHalaman{Nomor: i, Href: urlPelanggaran(fh, i, awalPeran), Aktif: i == hasil.Halaman})
		}
		data.Layout = Layout{
			Judul: "Pelanggaran", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, awalPeran+"/pelanggaran"),
			Remah: remahStaf(awalPeran, Remah{Label: "Pelanggaran"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, status, "pelanggaran", &data); err != nil && d.Log != nil {
			d.Log.Error("render pelanggaran", "err", err)
		}
	}
}

type pembacaLaporanGuru interface {
	DaftarPelanggaranGuru(context.Context, auth.Pelaku, laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error)
	OpsiFilterPelanggaranGuru(context.Context, auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error)
}
