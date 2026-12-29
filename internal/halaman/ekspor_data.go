package halaman

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
)

// tabelEkspor menyiapkan lembar XLSX berkop sekolah; pemanggil mengisi Kolom dan Baris.
func tabelEkspor(d Deps, lembar, judul, subjudul string) laporan.Tabel {
	t := laporan.Tabel{Lembar: lembar, Judul: judul, Subjudul: subjudul}
	if d.Sekolah != nil {
		t.Instansi = d.Sekolah.Nama()
		if kop := strings.TrimSpace(d.Sekolah.Ambil().KopLaporan); kop != "" {
			t.Kop = strings.Split(kop, "\n")
		}
	}
	return t
}

// kirimPDFTabel menyusun PDF laporan (kop berlogo, tabel, tanda tangan) di buffer dulu agar galat
// susun menjadi 500, bukan unduhan terpotong.
func kirimPDFTabel(w http.ResponseWriter, r *http.Request, d Deps, t laporan.Tabel, bagianNama ...string) {
	opsi := laporan.OpsiPDF{
		TandaTangan: true,
		Tanggal:     tanggalCetak(time.Now()),
	}
	kirimPDFTabelOpsi(w, r, d, t, opsi, bagianNama...)
}

func kirimPDFTabelOpsi(w http.ResponseWriter, r *http.Request, d Deps, t laporan.Tabel, opsi laporan.OpsiPDF, bagianNama ...string) {
	if lg, ok := d.Pengaturan.(pengelolaLogo); ok {
		if logo, err := lg.AmbilLogo(r.Context()); err == nil {
			opsi.Logo = logo
		} else if d.Log != nil {
			d.Log.Error("ambil logo untuk pdf", "err", err)
		}
	}
	var buf bytes.Buffer
	t.Waktu = time.Now()
	if err := laporan.TulisPDFTabel(&buf, t, opsi); err != nil {
		jawabGalatEssay(w, d, err, "tulis pdf "+t.Judul)
		return
	}
	nama := laporan.NamaBerkasTabel("pdf", t.Waktu, bagianNama...)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nama+`"`)
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(buf.Bytes()); err != nil && d.Log != nil {
		d.Log.Error("kirim pdf", "nama", nama, "err", err)
	}
}

// lokasiTitimangsa mengambil nama kota/kabupaten singkat dari alamat sekolah bila tersedia.
func lokasiTitimangsa(d Deps) string {
	if d.Sekolah == nil {
		return ""
	}
	alamat := strings.TrimSpace(d.Sekolah.Ambil().Alamat)
	if alamat == "" {
		return ""
	}
	bagian := strings.Split(alamat, ",")
	kandidat := strings.TrimSpace(bagian[len(bagian)-1])
	for _, awalan := range []string{"Kab. ", "Kab ", "Kabupaten ", "Kota "} {
		if strings.HasPrefix(kandidat, awalan) {
			kandidat = strings.TrimSpace(strings.TrimPrefix(kandidat, awalan))
			break
		}
	}
	if len(kandidat) > 40 {
		return ""
	}
	return kandidat
}

// kirimEksporTabel menyusun XLSX di buffer dulu agar galat tulis menjadi 500, bukan
// unduhan terpotong. Nama berkas disusun dari bagian-bagiannya plus tanggal WIB.
func kirimEksporTabel(w http.ResponseWriter, d Deps, t laporan.Tabel, bagianNama ...string) {
	var buf bytes.Buffer
	t.Waktu = time.Now()
	if err := laporan.TulisLembarXLSX(&buf, t); err != nil {
		jawabGalatEssay(w, d, err, "tulis ekspor "+t.Judul)
		return
	}
	nama := laporan.NamaBerkasTabel("xlsx", t.Waktu, bagianNama...)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nama+`"`)
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(buf.Bytes()); err != nil && d.Log != nil {
		d.Log.Error("kirim ekspor", "nama", nama, "err", err)
	}
}

// kirimTabelFormat mengirim tabel sebagai PDF berkop atau XLSX sesuai bendera pdf.
func kirimTabelFormat(w http.ResponseWriter, r *http.Request, d Deps, t laporan.Tabel, pdf bool, bagianNama ...string) {
	if pdf {
		kirimPDFTabel(w, r, d, t, bagianNama...)
		return
	}
	kirimEksporTabel(w, d, t, bagianNama...)
}

func tanganiEksporSiswa(d Deps, pdf ...bool) http.HandlerFunc {
	pakaiPDF := len(pdf) > 0 && pdf[0]
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		filter, galatFilter := bacaFilterSiswa(q.Get)
		filter.Halaman = 1
		if galatFilter != "" || d.Siswa == nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		tabel := tabelEkspor(d, "Siswa", "Daftar siswa", "Semua kelas")
		tabel.Kolom = []string{"No", "Nomor peserta", "Nama", "Jenis kelamin", "Kelas", "Status"}
		if filter.KelasID != 0 {
			tabel.Subjudul = "Kelas terpilih"
			if d.Kelas != nil {
				if k, err := d.Kelas.AmbilKelas(r.Context(), filter.KelasID); err == nil {
					tabel.Subjudul = "Kelas " + k.Nama
				}
			}
		}
		if filter.Status != "" {
			tabel.Subjudul += " · status " + filter.Status
		}
		if filter.Cari != "" {
			tabel.Subjudul += " · pencarian \"" + filter.Cari + "\""
		}
		for {
			hasil, err := d.Siswa.DaftarSiswa(r.Context(), filter)
			if err != nil {
				jawabGalatEssay(w, d, err, "muat ekspor siswa")
				return
			}
			for _, s := range hasil.Siswa {
				status := "Nonaktif"
				switch {
				case s.Lulus:
					status = "Lulus"
				case s.Aktif:
					status = "Aktif"
				}
				jk := "—"
				switch s.JenisKelamin {
				case "L":
					jk = "Laki-laki"
				case "P":
					jk = "Perempuan"
				}
				tabel.Baris = append(tabel.Baris, []string{strconv.Itoa(len(tabel.Baris) + 1), s.NomorPeserta, s.Nama, jk, s.NamaKelas, status})
			}
			if len(hasil.Siswa) == 0 || filter.Halaman*master.UkuranHalaman >= hasil.Total {
				break
			}
			filter.Halaman++
		}
		tabel.Ringkasan = []string{strconv.Itoa(len(tabel.Baris)) + " siswa"}
		kirimTabelFormat(w, r, d, tabel, pakaiPDF, "daftar-siswa")
	}
}

// filterPelanggaranDari membaca filter dari query; halaman selalu dimulai dari 1.
func filterPelanggaranDari(r *http.Request) laporan.FilterPelanggaran {
	q := r.URL.Query()
	f := laporan.FilterPelanggaran{
		Jenis: strings.TrimSpace(q.Get("jenis")), Dari: strings.TrimSpace(q.Get("dari")),
		Sampai: strings.TrimSpace(q.Get("sampai")), Halaman: 1,
	}
	f.UjianID, _ = strconv.ParseUint(q.Get("ujian"), 10, 64)
	f.KelasID, _ = strconv.ParseUint(q.Get("kelas"), 10, 64)
	return f
}

// semuaPelanggaran membaca seluruh halaman hasil terfilter (ekspor XLSX dan cetak PDF).
// Guru hanya membaca ujian miliknya lewat pembacaLaporanGuru.
func semuaPelanggaran(ctx context.Context, d Deps, p auth.Pelaku, f laporan.FilterPelanggaran) ([]laporan.BarisPelanggaran, []laporan.JumlahJenis, error) {
	baca := d.Pantau.DaftarPelanggaran
	if guru, ok := d.Pantau.(pembacaLaporanGuru); ok && p.Peran == auth.PeranGuru {
		baca = guru.DaftarPelanggaranGuru
	}
	var semua []laporan.BarisPelanggaran
	for {
		hasil, err := baca(ctx, p, f)
		if err != nil {
			return nil, nil, err
		}
		semua = append(semua, hasil.Baris...)
		if f.Halaman >= hasil.JumlahHalaman {
			return semua, hasil.Ringkasan, nil
		}
		f.Halaman++
	}
}

func tanganiEksporPelanggaran(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok || d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		f := filterPelanggaranDari(r)
		semua, ringkas, err := semuaPelanggaran(r.Context(), d, p, f)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor pelanggaran")
			return
		}
		tabel := tabelEkspor(d, "Pelanggaran", "Log kecurangan", subjudulPelanggaran(f))
		bagian := []string{fmt.Sprintf("%d pelanggaran", len(semua))}
		for _, j := range ringkas {
			bagian = append(bagian, fmt.Sprintf("%s %d", labelJenis(j.Jenis), j.Jumlah))
		}
		tabel.Ringkasan = []string{strings.Join(bagian, " · ")}
		tabel.Kolom = []string{"No", "Waktu (WIB)", "Nomor peserta", "Nama", "Kelas", "Ujian", "Pelanggaran", "Perangkat"}
		for i, b := range semua {
			tabel.Baris = append(tabel.Baris, []string{strconv.Itoa(i + 1), waktuLog(b.Waktu), b.NIS, b.Siswa, b.Kelas, b.Ujian, labelJenis(b.Jenis), labelPerangkat(b.Perangkat)})
		}
		kirimEksporTabel(w, d, tabel, "log-kecurangan")
	}
}

// tanganiCetakPelanggaran mengunduh log kecurangan terfilter sebagai PDF berkop (format=pdf);
// tanpa format, halamannya tampil sebagai pratinjau cetak.
func tanganiCetakPelanggaran(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok || d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		f := filterPelanggaranDari(r)
		data := dataLaporanCetak{Bentuk: "pelanggaran", Dari: f.Dari, Sampai: f.Sampai}
		data.Awal = awal
		if d.Sekolah != nil {
			data.Kop = d.Sekolah.Ambil().KopLaporan
		}
		status := http.StatusOK
		semua, ringkas, err := semuaPelanggaran(r.Context(), d, p, f)
		switch {
		case errors.Is(err, galat.ErrTidakValid):
			status, data.Galat = http.StatusBadRequest, "Filter tidak valid. Periksa rentang tanggal."
		case err != nil:
			jawabGalatEssay(w, d, err, "muat cetak pelanggaran")
			return
		}
		if err == nil {
			data.Subjudul = subjudulPelanggaran(f)
			bagian := []string{fmt.Sprintf("%d pelanggaran", len(semua))}
			for _, j := range ringkas {
				bagian = append(bagian, fmt.Sprintf("%s %d", labelJenis(j.Jenis), j.Jumlah))
			}
			data.Ringkasan = []string{strings.Join(bagian, " · ")}
			data.Kolom = []string{"Nama", "Nomor peserta", "Kelas", "Ujian", "Pelanggaran", "Waktu (WIB)", "Perangkat"}
			data.Baris = make([][]string, 0, len(semua))
			for _, b := range semua {
				data.Baris = append(data.Baris, []string{b.Siswa, b.NIS, b.Kelas, b.Ujian, labelJenis(b.Jenis), waktuLog(b.Waktu), labelPerangkat(b.Perangkat)})
			}
		}
		data.Layout = Layout{Judul: "Rekap pelanggaran", Pelaku: p, Menu: MenuUntuk(p.Peran, awal+"/pelanggaran"),
			Remah: remahStaf(awal, Remah{Label: "Pelanggaran", Href: urlPelanggaran(f, 1, awal)}, Remah{Label: "Cetak"})}
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Query().Get("format") == "pdf" && status == http.StatusOK {
			tabel := tabelEkspor(d, "Rekap pelanggaran", "Rekap pelanggaran", data.Subjudul)
			tabel.Ringkasan, tabel.Kolom, tabel.Baris = data.Ringkasan, data.Kolom, data.Baris
			kirimPDFTabel(w, r, d, tabel, "rekap-pelanggaran")
			return
		}
		data.TanggalCetak = tanggalCetak(time.Now())
		if err := d.Renderer.Render(w, status, "laporan-cetak", data); err != nil && d.Log != nil {
			d.Log.Error("render cetak pelanggaran", "err", err)
		}
	}
}

// subjudulPelanggaran menjelaskan rentang tanggal filter; filter ujian/kelas/jenis
// tercermin langsung di kolom tabel.
func subjudulPelanggaran(f laporan.FilterPelanggaran) string {
	switch {
	case f.Dari != "" && f.Sampai != "":
		return "Periode " + f.Dari + " sampai " + f.Sampai
	case f.Dari != "":
		return "Sejak " + f.Dari
	case f.Sampai != "":
		return "Sampai " + f.Sampai
	}
	return "Semua periode"
}

func tanganiEksporNilaiEssay(d Deps, pdf ...bool) http.HandlerFunc {
	pakaiPDF := len(pdf) > 0 && pdf[0]
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		id, sah := parseIDKelas(r.PathValue("id"))
		if !ok || !sah || d.Essay == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		papan, err := d.Essay.Papan(r.Context(), p, id)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor nilai essay")
			return
		}
		judul := []string{"No", "Nomor peserta", "Nama", "Kelas"}
		for _, s := range papan.Soal {
			judul = append(judul, "Soal "+strconv.Itoa(s.Urutan))
		}
		tabel := tabelEkspor(d, "Nilai essay", "Nilai essay", papan.Judul)
		tabel.Ringkasan = []string{fmt.Sprintf("%d peserta · %d soal essay", len(papan.Baris), len(papan.Soal))}
		tabel.Kolom = judul
		for i, b := range papan.Baris {
			sel := []string{strconv.Itoa(i + 1), b.NomorPeserta, b.Nama, b.Kelas}
			for _, s := range papan.Soal {
				nilai := ""
				if skor := b.Skor[s.ID]; skor != nil {
					nilai = strconv.FormatFloat(float64(*skor)/100, 'f', 2, 64)
				}
				sel = append(sel, nilai)
			}
			tabel.Baris = append(tabel.Baris, sel)
		}
		kirimTabelFormat(w, r, d, tabel, pakaiPDF, "nilai-essay", "ujian-"+strconv.FormatUint(id, 10))
	}
}
