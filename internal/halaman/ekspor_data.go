package halaman

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
)

func kirimEksporData(w http.ResponseWriter, d Deps, nama string, baris [][]string) {
	var buf bytes.Buffer
	if err := laporan.TulisTabelXLSX(&buf, baris); err != nil {
		jawabGalatEssay(w, d, err, "tulis ekspor "+nama)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nama+`.xlsx"`)
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(buf.Bytes()); err != nil && d.Log != nil {
		d.Log.Error("kirim ekspor", "nama", nama, "err", err)
	}
}

func tanganiEksporSiswa(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		filter, sah := parseFilterSiswa(q.Get("cari"), q.Get("kelas"), "1")
		if !sah || d.Siswa == nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		baris := [][]string{{"NIS", "Nama", "Kelas", "Status"}}
		for {
			hasil, err := d.Siswa.DaftarSiswa(r.Context(), filter)
			if err != nil {
				jawabGalatEssay(w, d, err, "muat ekspor siswa")
				return
			}
			for _, s := range hasil.Siswa {
				status := "Nonaktif"
				if s.Aktif {
					status = "Aktif"
				}
				baris = append(baris, []string{s.NIS, s.Nama, s.NamaKelas, status})
			}
			if len(hasil.Siswa) == 0 || filter.Halaman*master.UkuranHalaman >= hasil.Total {
				break
			}
			filter.Halaman++
		}
		kirimEksporData(w, d, "siswa", baris)
	}
}

func tanganiEksporPelanggaran(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok || d.Pantau == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		f := laporan.FilterPelanggaran{
			Jenis: strings.TrimSpace(q.Get("jenis")), Dari: strings.TrimSpace(q.Get("dari")),
			Sampai: strings.TrimSpace(q.Get("sampai")), Halaman: 1,
		}
		f.UjianID, _ = strconv.ParseUint(q.Get("ujian"), 10, 64)
		f.KelasID, _ = strconv.ParseUint(q.Get("kelas"), 10, 64)
		baris := [][]string{{"Waktu (WIB)", "NIS", "Nama", "Kelas", "Ujian", "Pelanggaran", "Perangkat"}}
		for {
			baca := d.Pantau.DaftarPelanggaran
			if guru, ok := d.Pantau.(pembacaLaporanGuru); ok && p.Peran == auth.PeranGuru {
				baca = guru.DaftarPelanggaranGuru
			}
			hasil, err := baca(r.Context(), p, f)
			if err != nil {
				jawabGalatEssay(w, d, err, "muat ekspor pelanggaran")
				return
			}
			for _, b := range hasil.Baris {
				baris = append(baris, []string{waktuLog(b.Waktu), b.NIS, b.Siswa, b.Kelas, b.Ujian, labelJenis(b.Jenis), b.Perangkat})
			}
			if f.Halaman >= hasil.JumlahHalaman {
				break
			}
			f.Halaman++
		}
		kirimEksporData(w, d, "log-kecurangan", baris)
	}
}

func tanganiEksporNilaiEssay(d Deps) http.HandlerFunc {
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
		judul := []string{"NIS", "Nama", "Kelas"}
		for _, s := range papan.Soal {
			judul = append(judul, "Soal "+strconv.Itoa(s.Urutan))
		}
		baris := [][]string{judul}
		for _, b := range papan.Baris {
			sel := []string{b.NIS, b.Nama, b.Kelas}
			for _, s := range papan.Soal {
				nilai := ""
				if skor := b.Skor[s.ID]; skor != nil {
					nilai = strconv.FormatFloat(float64(*skor)/100, 'f', 2, 64)
				}
				sel = append(sel, nilai)
			}
			baris = append(baris, sel)
		}
		kirimEksporData(w, d, "nilai-essay-"+strconv.FormatUint(id, 10), baris)
	}
}
