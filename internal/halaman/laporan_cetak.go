package halaman

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

type pembacaLaporanCetak interface {
	Leger(context.Context, auth.Pelaku, laporan.FilterLeger) (laporan.Leger, error)
	RekapUjian(context.Context, auth.Pelaku, laporan.FilterRekapUjian) ([]laporan.BarisRentang, error)
	BeritaAcara(context.Context, auth.Pelaku, uint64, uint64, uint64) (laporan.BeritaAcara, error)
	RekapPelanggaran(context.Context, auth.Pelaku, uint64) ([]laporan.BarisRekapPelanggaran, error)
	JawabanCetak(context.Context, auth.Pelaku, uint64, uint64) ([]laporan.BarisJawabanCetak, error)
}

type dataLaporanCetak struct {
	Layout
	dataTabUjian
	Kop, Subjudul, Galat, Bentuk, Dari, Sampai, Tipe string
	// judulUjian mengisi remah pada laporan satu ujian; kosong untuk rekap dan leger.
	judulUjian string
	// TanggalCetak tampil di blok tanda tangan laporan cetak, mis. "11 Desember 2026".
	TanggalCetak string
	Kelas        []master.Kelas
	KelasID      uint64
	UjianOpsi    []ujian.Ujian
	UjianID      uint64
	// RuangID menyaring daftar hadir dan berita acara per ruang (PW-04b); PilihanRuang
	// mengisi pemilihnya dan URLRuang adalah aksi formulir pemilih itu.
	RuangID          uint64
	PilihanRuang     []master.Ruang
	URLRuang         string
	SesiID           uint64
	Kolom            []string
	Baris            [][]string
	Ringkasan        []string
	URLExcel, URLPDF string
	// JenisNav menjadi pindah-cepat antarjenis pada halaman laporan satu ujian.
	JenisNav []jenisLaporanNav
	// PilihanTipe mengisi saringan jenis ujian di rekap; TautanBaris adalah tautan sel pertama
	// tiap baris rekap (halaman rekap nilai ujian itu).
	PilihanTipe     []string
	TautanBaris     []string
	LegerExcelBaris []string
	LegerPDFBaris   []string
}

// Lanskap: cetak browser mengikuti orientasi PDF yang sama (G-131).
func (d dataLaporanCetak) Lanskap() bool { return laporan.LanskapPDF(len(d.Kolom)) }

type jenisLaporanNav struct {
	Label, Href string
	Aktif       bool
}

type pembacaLegerUjian interface {
	LegerUjian(context.Context, auth.Pelaku, uint64, uint64) (laporan.LegerUjian, error)
}

// jenisLaporanUjian adalah laporan cetak per ujian, berurutan seperti di layar.
var jenisLaporanUjian = []struct{ Kode, Label string }{
	{"hasil", "Hasil ujian"}, {"leger", "Leger nilai"}, {"hadir", "Daftar hadir"}, {"pelanggaran", "Rekap pelanggaran"}, {"berita-acara", "Berita acara"},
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
		data.UjianID, _ = strconv.ParseUint(q.Get("ujian"), 10, 64)
		data.RuangID, _ = strconv.ParseUint(q.Get("ruang"), 10, 64)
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
			data.Kelas, err = d.Kelas.DaftarKelas(r.Context())
			if err == nil && d.Ujian != nil {
				data.UjianOpsi, err = d.Ujian.Daftar(r.Context(), p)
			}
			if err == nil {
				if q.Get("jenis") == "leger" {
					judul = "Leger nilai"
					data.Bentuk = "leger"
					if data.UjianID == 0 {
						status, data.Galat = http.StatusBadRequest, "Pilih ujian terlebih dahulu untuk leger nilai."
					} else {
						judul, err = muatCetakUjian(r.Context(), d, p, awal, l, data.UjianID, &data, "leger")
					}
				} else {
					judul = "Laporan"
					data.Bentuk = "rekap"
					data.Tipe = strings.ToUpper(strings.TrimSpace(q.Get("tipe")))
					data.PilihanTipe = pilihanTipeUjian
					var filter laporan.FilterRekapUjian
					filter, status, data.Galat = saringanRekap(&data)
					if data.Galat == "" {
						err = muatCetakRekap(r.Context(), p, l, awal, &data, filter)
					}
				}
			}
		}
		if err != nil {
			jawabGalatEssay(w, d, err, "muat laporan cetak")
			return
		}
		remah := []Remah{{Label: judul}}
		if data.judulUjian != "" {
			_, induk := indukHub(awal, "rekap")
			remah = []Remah{induk, {Label: data.judulUjian, Href: awal + "/ujian/" + r.PathValue("id")}, {Label: judul}}
		}
		data.Layout = Layout{Judul: judul, Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path),
			Remah: remahStaf(awal, remah...)}
		w.Header().Set("Cache-Control", "no-store")
		if format := q.Get("format"); format == "xlsx" || format == "pdf" {
			if status != http.StatusOK || len(data.Baris) == 0 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			if data.Bentuk == "rekap" {
				judul = "Rekap ujian"
			}
			tabel := tabelEkspor(d, judul, judul, data.Subjudul)
			tabel.Ringkasan, tabel.Kolom, tabel.Baris = data.Ringkasan, data.Kolom, data.Baris
			if format == "pdf" {
				if data.Bentuk == "leger" {
					titimangsa := tanggalCetak(time.Now())
					if lok := lokasiTitimangsa(d); lok != "" {
						titimangsa = lok + ", " + titimangsa
					}
					namaTTD := ""
					if p.Peran == auth.PeranGuru {
						namaTTD = p.Nama
					}
					kirimPDFTabelOpsi(w, r, d, tabel, laporan.OpsiPDF{
						TandaTangan:          true,
						TandaTanganKananSaja: true,
						Tanggal:              titimangsa,
						LabelPenandaTangan:   "Guru Mapel",
						NamaPenandaTangan:    namaTTD,
					}, judul, data.Subjudul)
					return
				}
				kirimPDFTabel(w, r, d, tabel, judul, data.Subjudul)
				return
			}
			kirimEksporTabel(w, d, tabel, judul, data.Subjudul)
			return
		}
		if len(data.Baris) > 0 {
			q.Set("format", "xlsx")
			data.URLExcel = "?" + q.Encode()
			q.Set("format", "pdf")
			data.URLPDF = "?" + q.Encode()
		}
		data.Baris = laporan.BarisTampil(data.Kolom, data.Baris)
		data.TanggalCetak = tanggalCetak(time.Now())
		if data.Bentuk == "leger" {
			if lok := lokasiTitimangsa(d); lok != "" {
				data.TanggalCetak = lok + ", " + data.TanggalCetak
			}
		}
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
	d.Kolom = []string{"Nomor peserta", "Nama"}
	for _, k := range hasil.Kolom {
		d.Kolom = append(d.Kolom, k.Judul)
	}
	d.Kolom = append(d.Kolom, "Rata-rata")
	for _, b := range hasil.Baris {
		baris := []string{b.NomorPeserta, b.Nama}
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

var pilihanTipeUjian = []string{"UH", "PTS", "PAS", "PAT", "KUIS", "TO", "LAIN"}

// saringanRekap memvalidasi saringan rekap dari data (tanggal, jenis ujian). Galat tidak kosong
// berarti saringan ditolak dan status 400.
func saringanRekap(data *dataLaporanCetak) (laporan.FilterRekapUjian, int, string) {
	f := laporan.FilterRekapUjian{KelasID: data.KelasID, Jenis: data.Tipe}
	var a, b error
	if data.Dari != "" {
		f.Dari, a = time.ParseInLocation(time.DateOnly, data.Dari, zonaWIB)
	}
	if data.Sampai != "" {
		f.Sampai, b = time.ParseInLocation(time.DateOnly, data.Sampai, zonaWIB)
	}
	if a != nil || b != nil || (!f.Dari.IsZero() && !f.Sampai.IsZero() && f.Sampai.Before(f.Dari)) {
		return f, http.StatusBadRequest, "Periksa tanggal mulai dan akhir."
	}
	if f.Jenis != "" && !slices.Contains(pilihanTipeUjian, f.Jenis) {
		return f, http.StatusBadRequest, "Jenis ujian tidak dikenal."
	}
	return f, http.StatusOK, ""
}

func muatCetakRekap(ctx context.Context, p auth.Pelaku, l pembacaLaporanCetak, awal string, data *dataLaporanCetak, f laporan.FilterRekapUjian) error {
	hasil, err := l.RekapUjian(ctx, p, f)
	if err != nil {
		return err
	}
	data.Subjudul = subjudulRekap(data)
	data.Kolom = []string{"Ujian", "Mapel", "Tanggal", "Status", "Peserta", "Selesai", "Menunggu essay", "Tuntas", "Rata-rata"}
	for _, b := range hasil {
		rata := ""
		if b.Rata != nil {
			rata = fmt.Sprintf("%.1f", *b.Rata)
		}
		data.Baris = append(data.Baris, []string{b.Judul, b.Mapel, b.Mulai.In(zonaWIB).Format("02/01/2006"),
			statusUjianLabel(b.Status), strconv.Itoa(b.Peserta), strconv.Itoa(b.Selesai), strconv.Itoa(b.MenungguEssay), strconv.Itoa(b.Tuntas), rata})
		href := awal + "/ujian/" + strconv.FormatUint(b.UjianID, 10) + "/rekap"
		legerDasar := awal + "/ujian/" + strconv.FormatUint(b.UjianID, 10) + "/cetak/leger"
		kelasQ := ""
		if f.KelasID != 0 {
			kelasQ = "&kelas=" + strconv.FormatUint(f.KelasID, 10)
			href += "?kelas=" + strconv.FormatUint(f.KelasID, 10)
		}
		data.TautanBaris = append(data.TautanBaris, href)
		data.LegerExcelBaris = append(data.LegerExcelBaris, legerDasar+"?format=xlsx"+kelasQ)
		data.LegerPDFBaris = append(data.LegerPDFBaris, legerDasar+"?format=pdf"+kelasQ)
	}
	return nil
}

func statusUjianLabel(s string) string {
	switch s {
	case "terjadwal":
		return "Terjadwal"
	case "berlangsung":
		return "Berlangsung"
	}
	return "Selesai"
}

// subjudulRekap menyebut saringan yang aktif agar cetakan dan Excel menjelaskan isinya.
func subjudulRekap(data *dataLaporanCetak) string {
	var bagian []string
	switch {
	case data.Dari != "" && data.Sampai != "":
		bagian = append(bagian, "Periode "+tanggalID(data.Dari)+" sampai "+tanggalID(data.Sampai))
	case data.Dari != "":
		bagian = append(bagian, "Mulai "+tanggalID(data.Dari))
	case data.Sampai != "":
		bagian = append(bagian, "Sampai "+tanggalID(data.Sampai))
	}
	for _, k := range data.Kelas {
		if k.ID == data.KelasID {
			bagian = append(bagian, "Kelas "+k.Nama)
		}
	}
	if data.Tipe != "" {
		bagian = append(bagian, "Jenis "+data.Tipe)
	}
	if len(bagian) == 0 {
		return "Semua ujian"
	}
	return strings.Join(bagian, " · ")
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
	out.Subjudul, out.judulUjian = rekap.Judul, rekap.Judul
	perRuang := jenis == "hadir" || jenis == "berita-acara"
	if perRuang && d.Ruang != nil {
		if out.PilihanRuang, err = d.Ruang.DaftarRuang(ctx); err != nil {
			return "", err
		}
		out.URLRuang = awal + "/ujian/" + strconv.FormatUint(id, 10) + "/cetak/" + jenis
	}
	if out.RuangID != 0 && !perRuang {
		out.RuangID = 0
	}
	var kursiSiswa map[uint64]int
	if out.RuangID != 0 {
		if d.Ruang == nil {
			return "", galat.ErrTidakDitemukan
		}
		denah, err := d.Ruang.DenahRuang(ctx, out.RuangID)
		if err != nil {
			return "", err
		}
		out.Subjudul = rekap.Judul + " · " + denah.Ruang.Nama
		kursiSiswa = map[uint64]int{}
		for _, b := range denah.Bangku {
			for _, s := range []*master.SiswaKursi{b.Kiri, b.Kanan} {
				if s != nil {
					kursiSiswa[s.SiswaID] = s.Kursi
				}
			}
		}
	}
	for _, j := range jenisLaporanUjian {
		href := awal + "/ujian/" + strconv.FormatUint(id, 10) + "/cetak/" + j.Kode
		v := url.Values{}
		if out.KelasID != 0 && j.Kode != "pelanggaran" {
			v.Set("kelas", strconv.FormatUint(out.KelasID, 10))
		}
		if out.RuangID != 0 && (j.Kode == "hadir" || j.Kode == "berita-acara") {
			v.Set("ruang", strconv.FormatUint(out.RuangID, 10))
		}
		if len(v) > 0 {
			href += "?" + v.Encode()
		}
		out.JenisNav = append(out.JenisNav, jenisLaporanNav{Label: j.Label, Href: href, Aktif: j.Kode == jenis})
	}
	switch jenis {
	case "leger":
		pembaca, ok := l.(pembacaLegerUjian)
		if !ok {
			return "", galat.ErrTidakDitemukan
		}
		hasil, err := pembaca.LegerUjian(ctx, p, id, out.KelasID)
		if err != nil {
			return "", err
		}
		out.Bentuk = "leger"
		out.Kolom = []string{"Nomor peserta", "Nama", "Kelas", "Nilai PG", "Menjodohkan", "Essay", "Nilai final"}
		if hasil.Mapel != "" {
			out.Subjudul = hasil.Judul + " · " + hasil.Mapel
		} else {
			out.Subjudul = hasil.Judul
		}
		if out.KelasID != 0 {
			for _, k := range rekap.Kelas {
				if k.ID == out.KelasID {
					out.Subjudul += " · Kelas " + k.Nama
					break
				}
			}
		}
		formatNilai := func(v *float64) string {
			if v == nil {
				return ""
			}
			return strings.ReplaceAll(fmt.Sprintf("%.1f", *v), ".", ",")
		}
		pembagi := 0
		if hasil.AdaPG {
			pembagi++
		}
		if hasil.AdaJodoh {
			pembagi++
		}
		if hasil.AdaEssay {
			pembagi++
		}
		if pembagi == 3 {
			out.Ringkasan = []string{"Nilai final = (Nilai PG + Menjodohkan + Essay) / 3."}
		} else if pembagi > 0 {
			out.Ringkasan = []string{fmt.Sprintf("Nilai final = rata-rata %d tipe soal yang tersedia pada ujian ini.", pembagi)}
		}
		for _, b := range hasil.Baris {
			out.Baris = append(out.Baris, []string{
				b.NomorPeserta,
				b.Nama,
				b.Kelas,
				formatNilai(b.NilaiPG),
				formatNilai(b.NilaiJodoh),
				formatNilai(b.NilaiEssay),
				formatNilai(b.NilaiFinal),
			})
		}
		return "Leger nilai", nil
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
		out.Kolom = []string{"Nomor peserta", "Nama", "Kelas", "Nilai akhir", "Predikat", "Ketuntasan"}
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
				out.Baris = append(out.Baris, []string{b.NomorPeserta, b.Nama, b.Kelas, nilai, predikat, tuntas})
				continue
			}
			identitas := b.Nama
			if b.NomorPeserta != "" {
				identitas += " · " + b.NomorPeserta
			}
			out.Ringkasan = []string{identitas + " · " + b.Kelas}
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
		out.Kolom = []string{"Nomor peserta", "Nama", "Kelas", "Kehadiran", "Tanda tangan"}
		baris := rekap.Baris
		if kursiSiswa != nil {
			// PW-04b: hanya peserta yang duduk di ruang ini, urut nomor kursi.
			out.Kolom = append([]string{"Kursi"}, out.Kolom...)
			baris = slices.DeleteFunc(slices.Clone(baris), func(b laporan.BarisRekap) bool { return kursiSiswa[b.SiswaID] == 0 })
			slices.SortStableFunc(baris, func(a, b laporan.BarisRekap) int { return kursiSiswa[a.SiswaID] - kursiSiswa[b.SiswaID] })
		}
		for _, b := range baris {
			hadir := "Tidak hadir"
			if b.Status != "belum_ikut" && b.Status != "belum_mulai" {
				hadir = "Hadir"
			}
			sel := []string{b.NomorPeserta, b.Nama, b.Kelas, hadir, ""}
			if kursiSiswa != nil {
				sel = append([]string{strconv.Itoa(kursiSiswa[b.SiswaID])}, sel...)
			}
			out.Baris = append(out.Baris, sel)
		}
		return "Daftar hadir", nil
	case "pelanggaran":
		hasil, err := l.RekapPelanggaran(ctx, p, id)
		if err != nil {
			return "", err
		}
		out.Kolom = []string{"Nomor peserta", "Nama", "Kelas", "Pelanggaran", "Jumlah"}
		for _, b := range hasil {
			out.Baris = append(out.Baris, []string{b.NIS, b.Nama, b.Kelas, labelJenis(b.Jenis), strconv.Itoa(b.Jumlah)})
		}
		return "Rekap pelanggaran", nil
	case "berita-acara":
		hasil, err := l.BeritaAcara(ctx, p, id, out.KelasID, out.RuangID)
		if err != nil {
			return "", err
		}
		out.Ringkasan = []string{hasil.Mapel + " · " + hasil.Jenis, "Mulai " + waktuLog(hasil.Mulai), "Selesai " + waktuLog(hasil.Selesai),
			fmt.Sprintf("%d peserta · %d hadir · %d tidak hadir · %d selesai · %d terkunci · %d pelanggaran",
				hasil.Peserta, hasil.Hadir, hasil.TidakHadir, hasil.SesiSelesai, hasil.Terkunci, hasil.Pelanggaran),
			"Catatan pengawas: ......................................................................................"}
		out.Kolom = []string{"Nomor peserta", "Nama", "Kelas", "Jumlah pelanggaran"}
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
