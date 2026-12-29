package halaman

import (
	"context"
	"fmt"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// pemeriksaKesiapan dipenuhi *ujian.Layanan (UJ-08, G-122).
type pemeriksaKesiapan interface {
	Kesiapan(ctx context.Context, p auth.Pelaku) ([]ujian.Kesiapan, error)
}

type masalahTampil struct {
	ujian.Masalah
	Aksi, Href string
}

type kesiapanTampil struct {
	ujian.Kesiapan
	Siap    bool
	Masalah []masalahTampil
}

type dataKesiapan struct {
	Layout
	Daftar          []kesiapanTampil
	JumlahSiap      int
	JumlahPerbaikan int
	AdaRuang        bool
	Ruang           master.RingkasanRuang
	KurangKursi     int
}

// aksiMasalah menautkan setiap temuan ke halaman tempat memperbaikinya.
func aksiMasalah(m ujian.Masalah, id uint64) (string, string) {
	switch m.Kode {
	case "tanpa_soal":
		return "Isi soal", fmt.Sprintf("/admin/ujian/%d/soal", id)
	case "belum_lolos":
		return "Periksa soal", "/admin/verifikasi-soal"
	case "tanpa_rombel":
		return "Atur rombel", fmt.Sprintf("/admin/ujian?kelas=%d", id)
	case "tanpa_nomor":
		return "Isi nomor peserta", urlSiswaTanpaNomor
	case "pin":
		return "Buka PIN ujian", "/admin/pin-ujian"
	case "bentrok":
		return "Ubah jadwal", fmt.Sprintf("/admin/ujian?ubah=%d", id)
	case "tanpa_pengampu":
		return "Atur pengampu", "/admin/mapel"
	}
	return "", ""
}

func tanganiKesiapan(d Deps, k pemeriksaKesiapan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		hasil, err := k.Kesiapan(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "cek kesiapan")
			return
		}
		data := dataKesiapan{}
		for _, h := range hasil {
			t := kesiapanTampil{Kesiapan: h, Siap: h.Siap()}
			for _, m := range h.Masalah {
				aksi, href := aksiMasalah(m, h.UjianID)
				t.Masalah = append(t.Masalah, masalahTampil{Masalah: m, Aksi: aksi, Href: href})
			}
			if t.Siap {
				data.JumlahSiap++
			} else {
				data.JumlahPerbaikan++
			}
			data.Daftar = append(data.Daftar, t)
		}
		if d.Ruang != nil {
			if data.Ruang, err = d.Ruang.Ringkasan(r.Context()); err != nil {
				logGalat(d, "ringkasan ruang kesiapan", "err", err)
				d.Renderer.Galat(w, http.StatusInternalServerError)
				return
			}
			data.AdaRuang = true
			if data.Ruang.SiswaAktif > data.Ruang.Kursi {
				data.KurangKursi = data.Ruang.SiswaAktif - data.Ruang.Kursi
			}
		}
		data.Layout = Layout{Judul: "Cek kesiapan ujian", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/kesiapan"),
			Remah: remahStaf("/admin", Remah{Label: "Cek kesiapan"})}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "kesiapan", data); err != nil {
			logGalat(d, "render kesiapan", "err", err)
		}
	}
}
