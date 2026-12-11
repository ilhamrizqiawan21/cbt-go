package halaman

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

type pembacaLaporanCetak interface {
	Leger(context.Context, auth.Pelaku, laporan.FilterLeger) (laporan.Leger, error)
	RekapRentang(context.Context, auth.Pelaku, time.Time, time.Time) ([]laporan.BarisRentang, error)
	BeritaAcara(context.Context, auth.Pelaku, uint64, uint64) (laporan.BeritaAcara, error)
	RekapPelanggaran(context.Context, auth.Pelaku, uint64) ([]laporan.BarisRekapPelanggaran, error)
	JawabanCetak(context.Context, auth.Pelaku, uint64, uint64) ([]laporan.BarisJawabanCetak, error)
}

type dataLaporanCetak struct {
	Layout
	dataTabUjian
	Kop, Subjudul, Galat, Bentuk, Dari, Sampai string
	// TanggalCetak tampil di blok tanda tangan laporan cetak, mis. "11 Desember 2026".
	TanggalCetak string
	Kelas        []master.Kelas
	KelasID      uint64
	SesiID       uint64
	Kolom        []string
	Baris        [][]string
	Ringkasan    []string
	// CetakOtomatis membuka dialog cetak (simpan PDF) begitu halaman dimuat.
	CetakOtomatis bool
	URLExcel      string
	// DaftarUjian mengisi panel "Laporan per ujian"; JenisNav menjadi pindah-cepat antarjenis
	// pada halaman laporan satu ujian.
	DaftarUjian []ujian.Ujian
	JenisNav    []jenisLaporanNav
}

type jenisLaporanNav struct {
	Label, Href string
	Aktif       bool
}

// jenisLaporanUjian adalah laporan cetak per ujian, berurutan seperti di layar.
var jenisLaporanUjian = []struct{ Kode, Label string }{
	{"hasil", "Hasil ujian"}, {"hadir", "Daftar hadir"}, {"pelanggaran", "Rekap pelanggaran"}, {"berita-acara", "Berita acara"},
}

func jenisLaporanSah(kode string) bool {
	for _, j := range jenisLaporanUjian {
		if j.Kode == kode {
			return true
		}
	}
	return false
}

func nilaiCetak(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}

func tanganiLaporanCetak(d Deps, awal string, l pembacaLaporanCetak) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		q := r.URL.Query()
		data := dataLaporanCetak{Kop: d.Sekolah.Ambil().KopLaporan, Dari: q.Get("dari"), Sampai: q.Get("sampai")}
		data.Awal = awal
		data.SesiID, _ = strconv.ParseUint(q.Get("sesi"), 10, 64)
		data.KelasID, _ = strconv.ParseUint(q.Get("kelas"), 10, 64)
		judul := "Laporan"
		status := http.StatusOK
		var err error
		if raw := r.PathValue("id"); raw != "" {
			id, sah := parseIDKelas(raw)
			if !sah {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			judul, err = muatCetakUjian(r.Context(), d, p, awal, l, id, &data, r.PathValue("jenis"))
		} else {
			if q.Get("jenis") == "ujian" {
				// Panel "Laporan per ujian": arahkan ke halaman cetak ujian itu. Hak akses
				// diperiksa di sana, bukan di sini.
				id, sah := parseIDKelas(q.Get("ujian"))
				if sah && jenisLaporanSah(q.Get("laporan")) {
					tujuan := awal + "/ujian/" + strconv.FormatUint(id, 10) + "/cetak/" + q.Get("laporan")
					if k := q.Get("kelas_ujian"); k != "" && q.Get("laporan") != "pelanggaran" {
						if kid, ok := parseIDKelas(k); ok {
							tujuan += "?kelas=" + strconv.FormatUint(kid, 10)
						}
					}
					http.Redirect(w, r, tujuan, http.StatusSeeOther)
					return
				}
				status, data.Galat = http.StatusBadRequest, "Pilih ujian dan jenis laporannya."
			}
			data.Kelas, err = d.Kelas.DaftarKelas(r.Context())
			if err == nil && d.Ujian != nil {
				data.DaftarUjian, err = d.Ujian.Daftar(r.Context(), p)
			}
			if err == nil {
				switch q.Get("jenis") {
				case "leger":
					judul = "Leger nilai"
					data.Bentuk = "leger"
					err = muatCetakLeger(r.Context(), p, l, &data)
				case "rentang":
					judul = "Rekap ujian per tanggal"
					data.Bentuk = "rentang"
					if data.Dari != "" || data.Sampai != "" {
						dari, a := time.ParseInLocation(time.DateOnly, data.Dari, zonaWIB)
						sampai, b := time.ParseInLocation(time.DateOnly, data.Sampai, zonaWIB)
						if a != nil || b != nil || sampai.Before(dari) {
							status, data.Galat = http.StatusBadRequest, "Periksa tanggal mulai dan akhir."
						} else {
							err = muatCetakRentang(r.Context(), p, l, &data, dari, sampai)
						}
					}
				}
			}
		}
		if err != nil {
			jawabGalatEssay(w, d, err, "muat laporan cetak")
			return
		}
		data.Layout = Layout{Judul: judul, Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path),
			Remah: remahStaf(awal, Remah{Label: judul})}
		w.Header().Set("Cache-Control", "no-store")
		if q.Get("format") == "xlsx" {
			if status != http.StatusOK || len(data.Baris) == 0 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			tabel := tabelEkspor(d, judul, judul, data.Subjudul)
			tabel.Ringkasan, tabel.Kolom, tabel.Baris = data.Ringkasan, data.Kolom, data.Baris
			if data.Bentuk == "rentang" {
				tabel.Subjudul = "Periode " + tanggalID(data.Dari) + " sampai " + tanggalID(data.Sampai)
			}
			kirimEksporTabel(w, d, tabel, judul, data.Subjudul)
			return
		}
		if len(data.Baris) > 0 {
			q.Set("format", "xlsx")
			data.URLExcel = "?" + q.Encode()
		}
		data.TanggalCetak = tanggalCetak(time.Now())
		if err := d.Renderer.Render(w, status, "laporan-cetak", data); err != nil && d.Log != nil {
			d.Log.Error("render laporan cetak", "err", err)
		}
	}
}

func muatCetakLeger(ctx context.Context, p auth.Pelaku, l pembacaLaporanCetak, d *dataLaporanCetak) error {
	if d.KelasID == 0 {
		return nil
	}
	hasil, err := l.Leger(ctx, p, laporan.FilterLeger{KelasID: d.KelasID})
	if err != nil {
		return err
	}
	d.Subjudul = "Kelas " + hasil.Kelas
	d.Kolom = []string{"NIS", "Nama"}
	for _, k := range hasil.Kolom {
		d.Kolom = append(d.Kolom, k.Judul)
	}
	d.Kolom = append(d.Kolom, "Rata-rata")
	for _, b := range hasil.Baris {
		baris := []string{b.NIS, b.Nama}
		for _, k := range hasil.Kolom {
			n := b.Nilai[k.UjianID]
			sel := nilaiCetak(n)
			if n != nil {
				sel += " (" + master.Predikat(float64(*n), k.KKM) + ")"
			}
			baris = append(baris, sel)
		}
		rata := ""
		if b.Rata != nil {
			rata = fmt.Sprintf("%.1f", *b.Rata)
		}
		d.Baris = append(d.Baris, append(baris, rata))
	}
	return nil
}

func muatCetakRentang(ctx context.Context, p auth.Pelaku, l pembacaLaporanCetak, d *dataLaporanCetak, dari, sampai time.Time) error {
	hasil, err := l.RekapRentang(ctx, p, dari, sampai)
	if err != nil {
		return err
	}
	d.Kolom = []string{"Ujian", "Mapel", "Jenis", "Tanggal", "Peserta", "Dinilai", "KKM", "Tuntas", "Rata-rata"}
	for _, b := range hasil {
		rata := ""
		if b.Rata != nil {
			rata = fmt.Sprintf("%.1f", *b.Rata)
		}
		d.Baris = append(d.Baris, []string{b.Judul, b.Mapel, b.Jenis, b.Mulai.In(zonaWIB).Format("02/01/2006"),
			strconv.Itoa(b.Peserta), strconv.Itoa(b.Selesai), strconv.Itoa(b.KKM), strconv.Itoa(b.Tuntas), rata})
	}
	return nil
}

func muatCetakUjian(ctx context.Context, d Deps, p auth.Pelaku, awal string, l pembacaLaporanCetak, id uint64, out *dataLaporanCetak, jenis string) (string, error) {
	rekap, err := d.Rekap.Rekap(ctx, p, id, out.KelasID)
	if err != nil {
		return "", err
	}
	out.dataTabUjian, err = muatTabUjian(ctx, d, p, awal, ujian.Ujian{ID: id, Judul: rekap.Judul}, "Rekap", rekap.Mapel)
	if err != nil {
		return "", err
	}
	out.Subjudul = rekap.Judul
	for _, j := range jenisLaporanUjian {
		href := awal + "/ujian/" + strconv.FormatUint(id, 10) + "/cetak/" + j.Kode
		if out.KelasID != 0 && j.Kode != "pelanggaran" {
			href += "?kelas=" + strconv.FormatUint(out.KelasID, 10)
		}
		out.JenisNav = append(out.JenisNav, jenisLaporanNav{Label: j.Label, Href: href, Aktif: j.Kode == jenis})
	}
	switch jenis {
	case "hasil", "jawaban":
		kkm := 75
		if d.Mapel != nil {
			daftar, err := d.Mapel.Daftar(ctx)
			if err != nil {
				return "", err
			}
			for _, m := range daftar {
				if m.ID == out.Ujian.MapelID {
					kkm = m.KKM
					break
				}
			}
		}
		out.Kolom = []string{"NIS", "Nama", "Kelas", "Nilai akhir", "Predikat", "Ketuntasan"}
		for _, b := range rekap.Baris {
			if jenis == "jawaban" && (out.SesiID == 0 || b.SesiID == nil || *b.SesiID != out.SesiID || b.Status != "selesai") {
				continue
			}
			nilai, predikat, tuntas := nilaiCetak(b.NilaiAkhir), "", ""
			if b.NilaiAkhir != nil {
				predikat = master.Predikat(float64(*b.NilaiAkhir), kkm)
				tuntas = "Belum tuntas"
				if master.Tuntas(float64(*b.NilaiAkhir), kkm) {
					tuntas = "Tuntas"
				}
			}
			if jenis == "hasil" {
				out.Baris = append(out.Baris, []string{b.NIS, b.Nama, b.Kelas, nilai, predikat, tuntas})
				continue
			}
			out.Ringkasan = []string{b.Nama + " · " + b.NIS + " · " + b.Kelas}
			if nilai != "" {
				out.Ringkasan = append(out.Ringkasan, "Nilai "+nilai+" · Predikat "+predikat+" · "+tuntas)
			}
			rincian, err := l.JawabanCetak(ctx, p, id, out.SesiID)
			if err != nil {
				return "", err
			}
			out.Kolom = []string{"No", "Soal", "Jawaban", "Skor esai"}
			for _, j := range rincian {
				out.Baris = append(out.Baris, []string{strconv.Itoa(j.Urutan), j.Soal, j.Jawaban, j.SkorEssay})
			}
			return "Rincian jawaban", nil
		}
		if jenis == "jawaban" {
			return "", galat.ErrTidakDitemukan
		}
		return "Hasil ujian", nil
	case "hadir":
		out.Kolom = []string{"NIS", "Nama", "Kelas", "Kehadiran", "Tanda tangan"}
		for _, b := range rekap.Baris {
			hadir := "Tidak hadir"
			if b.Status != "belum_ikut" && b.Status != "belum_mulai" {
				hadir = "Hadir"
			}
			out.Baris = append(out.Baris, []string{b.NIS, b.Nama, b.Kelas, hadir, ""})
		}
		return "Daftar hadir", nil
	case "pelanggaran":
		hasil, err := l.RekapPelanggaran(ctx, p, id)
		if err != nil {
			return "", err
		}
		out.Kolom = []string{"NIS", "Nama", "Kelas", "Pelanggaran", "Jumlah"}
		for _, b := range hasil {
			out.Baris = append(out.Baris, []string{b.NIS, b.Nama, b.Kelas, labelJenis(b.Jenis), strconv.Itoa(b.Jumlah)})
		}
		return "Rekap pelanggaran", nil
	case "berita-acara":
		hasil, err := l.BeritaAcara(ctx, p, id, out.KelasID)
		if err != nil {
			return "", err
		}
		out.Ringkasan = []string{hasil.Mapel + " · " + hasil.Jenis, "Mulai " + waktuLog(hasil.Mulai), "Selesai " + waktuLog(hasil.Selesai),
			fmt.Sprintf("%d peserta · %d hadir · %d tidak hadir · %d pelanggaran", hasil.Peserta, hasil.Hadir, hasil.TidakHadir, hasil.Pelanggaran)}
		out.Kolom = []string{"NIS", "Nama", "Kelas", "Jumlah pelanggaran"}
		for _, b := range hasil.Bermasalah {
			out.Baris = append(out.Baris, []string{b.NIS, b.Nama, b.Kelas, strconv.Itoa(b.Pelanggaran)})
		}
		return "Berita acara", nil
	}
	return "", ujian.ErrJenisUjian
}

// tanggalID mengubah YYYY-MM-DD menjadi DD/MM/YYYY; masukan lain dikembalikan apa adanya.
func tanggalID(v string) string {
	if t, err := time.Parse(time.DateOnly, v); err == nil {
		return t.Format("02/01/2006")
	}
	return v
}

var namaBulanID = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// tanggalCetak memformat tanggal panjang Indonesia (WIB), mis. "11 Desember 2026".
func tanggalCetak(t time.Time) string {
	t = t.In(zonaWIB)
	return fmt.Sprintf("%d %s %d", t.Day(), namaBulanID[t.Month()-1], t.Year())
}
