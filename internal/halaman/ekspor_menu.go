package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
)

func tanganiEksporPINUjian(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.PINMapel == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		baris, err := d.PINMapel.DaftarPINMapel(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor PIN ujian")
			return
		}
		kolom := []string{"No", "Kode", "Mapel"}
		for t := master.TingkatMin; t <= master.TingkatMaks; t++ {
			kolom = append(kolom, "Kelas "+strconv.Itoa(t))
		}
		tabel := tabelEkspor(d, "PIN ujian", "Daftar PIN ujian", "Semua mapel dan tingkat")
		tabel.Ringkasan = []string{fmt.Sprintf("%d mapel", len(baris))}
		tabel.Kolom = kolom
		for i, b := range baris {
			sel := []string{strconv.Itoa(i + 1), b.Kode, b.Nama}
			for _, p := range b.PIN {
				sel = append(sel, p.PIN)
			}
			tabel.Baris = append(tabel.Baris, sel)
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "pin-ujian")
	}
}

// maksBarisEksporLog membatasi satu unduhan log aktivitas (log terbaru lebih dulu) agar
// ekspor tanpa saringan periode tidak memuat seluruh riwayat ke memori.
const maksBarisEksporLog = 5000

// batasiLogEkspor memotong baris ke maksBarisEksporLog dan melaporkan bila ada yang tidak ikut.
func batasiLogEkspor(baris []laporan.BarisLog, total int) ([]laporan.BarisLog, bool) {
	if len(baris) > maksBarisEksporLog {
		baris = baris[:maksBarisEksporLog]
	}
	return baris, total > len(baris)
}

func tanganiEksporLog(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok || d.LogAktivitas == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		f := laporan.FilterLog{
			Kelompok: strings.TrimSpace(q.Get("kelompok")),
			Dari:     strings.TrimSpace(q.Get("dari")),
			Sampai:   strings.TrimSpace(q.Get("sampai")),
			Halaman:  1,
		}
		f.PenggunaID, _ = strconv.ParseUint(q.Get("pelaku"), 10, 64)

		var semua []laporan.BarisLog
		total := 0
		for len(semua) < maksBarisEksporLog {
			hasil, err := d.LogAktivitas.DaftarLog(r.Context(), pelaku, f)
			switch {
			case errors.Is(err, galat.ErrTidakValid):
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			case err != nil:
				jawabGalatEssay(w, d, err, "muat ekspor log aktivitas")
				return
			}
			semua = append(semua, hasil.Baris...)
			total = hasil.Total
			if f.Halaman >= hasil.JumlahHalaman || len(hasil.Baris) == 0 {
				break
			}
			f.Halaman++
		}
		sub := "Semua periode"
		switch {
		case f.Dari != "" && f.Sampai != "":
			sub = "Periode " + f.Dari + " sampai " + f.Sampai
		case f.Dari != "":
			sub = "Sejak " + f.Dari
		case f.Sampai != "":
			sub = "Sampai " + f.Sampai
		}
		if f.Kelompok != "" {
			if lbl, ada := labelKelompokLog[f.Kelompok]; ada {
				sub += " · " + lbl
			}
		}
		tabel := tabelEkspor(d, "Log aktivitas", "Log aktivitas", sub)
		semua, terpotong := batasiLogEkspor(semua, total)
		tabel.Ringkasan = []string{fmt.Sprintf("%d aktivitas", len(semua))}
		if terpotong {
			tabel.Ringkasan = []string{fmt.Sprintf("%d aktivitas terbaru dari %d. Persempit periode atau kelompok untuk mengunduh sisanya.", len(semua), total)}
		}
		tabel.Kolom = []string{"No", "Waktu (WIB)", "Pelaku", "Aksi", "Objek", "Rincian"}
		for i, b := range semua {
			s := susunBarisLog(b)
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1),
				s.Waktu,
				s.Pelaku,
				s.Aksi,
				s.Objek,
				s.Ringkasan,
			})
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "log-aktivitas")
	}
}

func tanganiEksporUjian(d Deps, awal string, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		var data dataUjian
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		sub := "Semua ujian"
		if awal == "/guru" {
			sub = "Ujian mapel yang diampu"
		}
		if data.AdaFilter {
			sub += " (sesuai filter)"
		}
		tabel := tabelEkspor(d, "Daftar ujian", "Daftar ujian", sub)
		tabel.Ringkasan = []string{fmt.Sprintf("%d ujian", len(data.Daftar))}
		tabel.Kolom = []string{"No", "Judul", "Jenis", "Mapel", "Kelas", "Mulai (WIB)", "Selesai (WIB)", "Durasi (menit)", "Status"}
		for i, u := range data.Daftar {
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1),
				u.Judul,
				u.Jenis,
				u.NamaMapel,
				u.KelasTeks,
				u.Mulai.In(zonaWIB).Format("02/01/2006 15.04"),
				u.Selesai.In(zonaWIB).Format("02/01/2006 15.04"),
				strconv.Itoa(u.DurasiMenit),
				u.Status,
			})
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "daftar-ujian")
	}
}

func tanganiEksporRuangDaftar(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Ruang == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		daftar, err := d.Ruang.DaftarRuang(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor ruang")
			return
		}
		totalKursi, totalTerisi := 0, 0
		tabel := tabelEkspor(d, "Ruang ujian", "Daftar ruang ujian", "Rekap kapasitas dan peserta")
		tabel.Kolom = []string{"No", "Ruang", "Bangku", "Kapasitas", "Terisi", "Kosong"}
		for i, rg := range daftar {
			kursi := rg.Kursi()
			totalKursi += kursi
			totalTerisi += rg.Terisi
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1),
				rg.Nama,
				strconv.Itoa(rg.JumlahBangku),
				strconv.Itoa(kursi),
				strconv.Itoa(rg.Terisi),
				strconv.Itoa(max(0, kursi-rg.Terisi)),
			})
		}
		tabel.Ringkasan = []string{fmt.Sprintf("%d ruang · %d/%d kursi terisi", len(daftar), totalTerisi, totalKursi)}
		kirimTabelFormat(w, r, d, tabel, pdf, "daftar-ruang")
	}
}

func tanganiEksporRuangDenah(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Ruang == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		id, sah := parseIDKelas(r.PathValue("id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		denah, err := d.Ruang.DenahRuang(r.Context(), id)
		if errors.Is(err, master.ErrRuangTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor peserta ruang")
			return
		}
		tabel := tabelEkspor(d, denah.Ruang.Nama, "Daftar peserta ruang", denah.Ruang.Nama)
		tabel.Kolom = []string{"No", "Bangku", "Posisi", "Nomor peserta", "Nama", "Kelas", "Tanda tangan"}
		for _, b := range denah.Bangku {
			if b.Kiri != nil {
				tabel.Baris = append(tabel.Baris, []string{
					strconv.Itoa(len(tabel.Baris) + 1), strconv.Itoa(b.Nomor), "Kiri",
					b.Kiri.NIS, b.Kiri.Nama, b.Kiri.Kelas, "",
				})
			}
			if b.Kanan != nil {
				tabel.Baris = append(tabel.Baris, []string{
					strconv.Itoa(len(tabel.Baris) + 1), strconv.Itoa(b.Nomor), "Kanan",
					b.Kanan.NIS, b.Kanan.Nama, b.Kanan.Kelas, "",
				})
			}
		}
		tabel.Ringkasan = []string{fmt.Sprintf("%d peserta dari %d kursi", len(tabel.Baris), denah.Ruang.Kursi())}
		kirimTabelFormat(w, r, d, tabel, pdf, "peserta-ruang", denah.Ruang.Nama)
	}
}

// subjudulEkspor menandai unduhan yang hanya memuat hasil saringan.
func subjudulEkspor(dasar string, k kueriTabel) string {
	if k.AdaFilter() {
		return dasar + " (sesuai filter)"
	}
	return dasar
}

func tanganiEksporKelas(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Kelas == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		daftar, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor kelas")
			return
		}
		kueri, galatKueri := bacaKueri(r.URL.Query(), spesKelas)
		if galatKueri != "" {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		daftar = terapkanKueriKelas(daftar, kueri)
		tabel := tabelEkspor(d, "Kelas", "Daftar kelas", subjudulEkspor("Semua rombel", kueri))
		tabel.Ringkasan = []string{fmt.Sprintf("%d kelas", len(daftar))}
		tabel.Kolom = []string{"No", "Nama kelas", "Tingkat", "Jumlah siswa"}
		for i, k := range daftar {
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1), k.Nama, strconv.Itoa(k.Tingkat), strconv.Itoa(k.JumlahSiswa),
			})
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "daftar-kelas")
	}
}

func tanganiEksporGuru(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Guru == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		daftar, err := d.Guru.DaftarGuru(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor guru")
			return
		}
		kueri, galatKueri := bacaKueri(r.URL.Query(), spesGuru)
		if galatKueri != "" {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		daftar = terapkanKueriGuru(daftar, kueri)
		tabel := tabelEkspor(d, "Guru", "Daftar guru", subjudulEkspor("Semua guru", kueri))
		tabel.Ringkasan = []string{fmt.Sprintf("%d guru", len(daftar))}
		tabel.Kolom = []string{"No", "NIP", "Nama", "Username", "Status"}
		for i, g := range daftar {
			status := "Aktif"
			if !g.Aktif {
				status = "Nonaktif"
			}
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1), g.NIP, g.Nama, g.Username, status,
			})
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "daftar-guru")
	}
}

func tanganiEksporMapel(d Deps, pdf bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Mapel == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		daftar, err := d.Mapel.Daftar(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ekspor mapel")
			return
		}
		pengampuMap, err := d.Mapel.PengampuSemua(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "muat pengampu ekspor mapel")
			return
		}
		kueri, galatKueri := bacaKueri(r.URL.Query(), spesMapel)
		if galatKueri != "" {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		daftar = terapkanKueriMapel(daftar, kueri)
		tabel := tabelEkspor(d, "Mapel", "Daftar mata pelajaran", subjudulEkspor("Semua mapel dan pengampu", kueri))
		tabel.Ringkasan = []string{fmt.Sprintf("%d mata pelajaran", len(daftar))}
		tabel.Kolom = []string{"No", "Kode", "Mata pelajaran", "KKM", "Pengampu"}
		for i, m := range daftar {
			pengampu := "Belum ada"
			if list := pengampuMap[m.ID]; len(list) > 0 {
				nama := make([]string, len(list))
				for j, g := range list {
					nama[j] = g.Nama
				}
				pengampu = strings.Join(nama, ", ")
			}
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1), m.Kode, m.Nama, strconv.Itoa(m.KKM), pengampu,
			})
		}
		kirimTabelFormat(w, r, d, tabel, pdf, "daftar-mapel")
	}
}
