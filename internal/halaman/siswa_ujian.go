package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/perangkat"
	"cbt-go/internal/sesi"
)

type kartuUjianSiswa struct {
	sesi.UjianSiswa
	RentangJam string
	LabelAksi  string
	HrefAksi   string
	TeksStatus string
}

type dataSiswaBeranda struct {
	Layout
	Ujian      []kartuUjianSiswa
	Berikutnya []kartuUjianSiswa // mulai besok atau sesudahnya
}

type dataSiswaKonfirmasi struct {
	Layout
	Ujian         sesi.UjianSiswa
	RentangJam    string
	JamMulai      string
	TeksPerangkat string
	BolehMulai    bool
	TeksJendela   string
	GalatUmum     string
	GalatToken    string
}

type dataSiswaTerkirim struct {
	Layout
	JudulUjian string
}

var zonaWIB = muatZonaWIB()

func muatZonaWIB() *time.Location {
	if wib, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return wib
	}
	return time.FixedZone("WIB", 7*3600)
}

func formatJamWIB(t time.Time) string {
	w := t.In(zonaWIB)
	return fmt.Sprintf("%02d.%02d", w.Hour(), w.Minute())
}

func formatRentangUjian(u sesi.UjianSiswa, kini time.Time) string {
	m := u.Mulai.In(zonaWIB)
	s := u.Selesai.In(zonaWIB)
	k := kini.In(zonaWIB)
	rentang := formatJamWIB(m) + "–" + formatJamWIB(s)
	if m.Year() == k.Year() && m.Month() == k.Month() && m.Day() == k.Day() {
		return rentang
	}
	return fmt.Sprintf("%s, %d %s %d · %s", namaHariID[m.Weekday()], m.Day(), namaBulanPendek[m.Month()-1], m.Year(), rentang)
}

// teksDibuka: "Dibuka pukul 07.30" (hari ini), "Dibuka besok pukul 07.30", "Dibuka Jumat pukul 07.30"
// (dalam 6 hari), atau "Dibuka 23 Desember pukul 07.30".
func teksDibuka(kini, mulai time.Time) string {
	kini, mulai = kini.In(zonaWIB), mulai.In(zonaWIB)
	hari := teksMulai(kini, mulai)
	switch {
	case hari == "hari ini":
		return "Dibuka pukul " + formatJamWIB(mulai)
	case hari != "besok" && mulai.After(kini) && mulai.Before(awalHari(kini).AddDate(0, 0, 7)):
		hari = namaHariID[mulai.Weekday()]
	}
	return "Dibuka " + hari + " pukul " + formatJamWIB(mulai)
}

func awalHari(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func tanganiSiswaBeranda(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}

		daftar, err := d.UjianSiswa.DaftarUjianSiswa(r.Context(), pelaku.ID)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("daftar ujian siswa", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		kini := time.Now()
		if d.Jam != nil {
			kini = d.Jam()
		}

		besok := awalHari(kini.In(zonaWIB)).AddDate(0, 0, 1)
		var hariIni, berikutnya []kartuUjianSiswa
		for _, u := range daftar {
			item := kartuUjianSiswa{
				UjianSiswa: u,
				RentangJam: formatRentangUjian(u, kini),
			}
			switch {
			case u.StatusSesi == sesi.StatusSelesai:
				item.TeksStatus = "Jawaban terkirim"
			case u.StatusSesi == sesi.StatusSedangUjian || u.StatusSesi == sesi.StatusKeluarPaksa:
				item.LabelAksi = "Lanjutkan"
				item.HrefAksi = fmt.Sprintf("/siswa/sesi/%d", u.SesiID)
			case u.Jendela == sesi.JendelaTerbuka:
				item.LabelAksi = "Buka ujian"
				item.HrefAksi = fmt.Sprintf("/siswa/ujian/%d", u.UjianID)
			case u.Jendela == sesi.JendelaBelumDibuka:
				item.TeksStatus = teksDibuka(kini, u.Mulai)
			default:
				item.TeksStatus = "Sudah ditutup"
			}
			if u.Mulai.Before(besok) {
				hariIni = append(hariIni, item)
			} else {
				berikutnya = append(berikutnya, item)
			}
		}

		if err := d.Renderer.Render(w, http.StatusOK, "siswa-beranda", dataSiswaBeranda{
			Layout:     Layout{Judul: "Beranda", Pelaku: pelaku},
			Ujian:      hariIni,
			Berikutnya: berikutnya,
		}); err != nil && d.Log != nil {
			d.Log.Error("render siswa beranda", "err", err)
		}
	}
}

// wajibAplikasi: siswa yang belum memenuhi syarat aplikasi ditolak di konfirmasi, mulai, dan
// halaman sesi. Mode wajib (EB-07, G-127): setiap siswa butuh sesi login yang lolos bukti APK
// asli, sehingga browser biasa (termasuk mode "situs desktop" di HP) tertolak. Mode ua
// (EB-03, G-123): hanya HP tanpa penanda UA yang ditolak; penanda bisa dipalsukan (G-046).
// G-135: laptop yang masuk lewat ADDR_LAPTOP dikecualikan di kedua mode. Mode bebas (G-142):
// tidak ada yang ditolak kecuali APK sekolah versi lama.
func wajibAplikasi(ctx context.Context, d Deps, p auth.Pelaku) bool {
	if perluPerbarui(p) {
		return true
	}
	if d.BebasAplikasi || perangkat.LaptopSekolah(ctx, p.Jenis, p.Aplikasi) {
		return false
	}
	if d.WajibBuktiAplikasi {
		return !p.AplikasiTerverifikasi
	}
	return p.Jenis == perangkat.HP && p.Aplikasi == ""
}

// perluPerbarui: dibuka dari APK sekolah yang lebih lama dari perangkat.VersiAPKMinimal (EB-04).
func perluPerbarui(p auth.Pelaku) bool {
	return p.Aplikasi != "" && perangkat.VersiDiBawah(p.Aplikasi, perangkat.VersiAPKMinimal)
}

type dataSiswaWajibAplikasi struct {
	Layout
	// Perbarui: APK lama; halaman meminta memasang versi terbaru dari /unduh/aplikasi.
	Perbarui     bool
	VersiMinimal string
	// Periksa: dibuka dari APK sekolah tetapi sesi belum terbukti; halaman menjalankan
	// bukti.js (tantangan -> attestation di APK -> kirim rantai) lalu memuat ulang.
	Periksa bool
}

func renderWajibAplikasi(w http.ResponseWriter, d Deps, pelaku auth.Pelaku) {
	w.Header().Set("Cache-Control", "no-store")
	perbarui := perluPerbarui(pelaku)
	periksa := !perbarui && d.WajibBuktiAplikasi && pelaku.Aplikasi != ""
	judul := "Gunakan aplikasi ujian sekolah"
	switch {
	case perbarui:
		judul = "Perbarui aplikasi ujian"
	case periksa:
		judul = "Memeriksa aplikasi ujian"
	}
	if err := d.Renderer.Render(w, http.StatusForbidden, "siswa-wajib-aplikasi", dataSiswaWajibAplikasi{
		Layout:       Layout{Judul: judul, Pelaku: pelaku},
		Perbarui:     perbarui,
		VersiMinimal: perangkat.VersiAPKMinimal,
		Periksa:      periksa,
	}); err != nil && d.Log != nil {
		d.Log.Error("render siswa wajib aplikasi", "err", err)
	}
}

func teksPerangkatSiswa(p auth.Pelaku, batas int) string {
	if p.Aplikasi != "" {
		return fmt.Sprintf("Perangkat terdeteksi: HP dengan aplikasi ujian sekolah. Layar dikunci selama ujian. Melepas kunci layar atau berpindah aplikasi dihitung pelanggaran, dan %d kali mengunci ujian sampai pengawas membukanya. Untuk keluar di tengah ujian, minta PIN keluar ke pengawas.", batas)
	}
	jenis := p.Jenis
	if jenis == "hp" {
		return fmt.Sprintf("Perangkat terdeteksi: HP. Ujian berjalan dalam layar penuh. Keluar dari layar penuh atau berpindah aplikasi dihitung pelanggaran. Pindah aplikasi %d kali mengunci ujian sampai pengawas membukanya.", batas)
	}
	return fmt.Sprintf("Perangkat terdeteksi: laptop. Ujian berjalan dalam layar penuh. Keluar dari layar penuh atau pindah jendela %d kali mengunci ujian sampai pengawas membukanya.", batas)
}

func renderKonfirmasiSiswa(w http.ResponseWriter, d Deps, status int, pelaku auth.Pelaku, u sesi.UjianSiswa, galatUmum, galatToken string) {
	kini := time.Now()
	if d.Jam != nil {
		kini = d.Jam()
	}
	var teksJendela string
	if u.Jendela == sesi.JendelaBelumDibuka {
		teksJendela = teksDibuka(kini, u.Mulai)
	} else if u.Jendela == sesi.JendelaDitutup {
		teksJendela = "Sudah ditutup"
	}

	if err := d.Renderer.Render(w, status, "siswa-konfirmasi", dataSiswaKonfirmasi{
		Layout:        Layout{Judul: u.Judul, Pelaku: pelaku},
		Ujian:         u,
		RentangJam:    formatRentangUjian(u, kini),
		JamMulai:      formatJamWIB(u.Mulai),
		TeksPerangkat: teksPerangkatSiswa(pelaku, u.BatasPelanggaran),
		BolehMulai:    u.Jendela == sesi.JendelaTerbuka,
		TeksJendela:   teksJendela,
		GalatUmum:     galatUmum,
		GalatToken:    galatToken,
	}); err != nil && d.Log != nil {
		d.Log.Error("render siswa konfirmasi", "err", err)
	}
}

func tanganiSiswaKonfirmasi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}
		ujianID, valid := parseIDKelas(r.PathValue("id"))
		if !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		if wajibAplikasi(r.Context(), d, pelaku) {
			renderWajibAplikasi(w, d, pelaku)
			return
		}

		u, err := d.UjianSiswa.AmbilUjianSiswa(r.Context(), pelaku.ID, ujianID)
		if errors.Is(err, sesi.ErrBukanPeserta) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ambil ujian siswa", "id", ujianID, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		if u.StatusSesi == sesi.StatusSedangUjian || u.StatusSesi == sesi.StatusKeluarPaksa {
			http.Redirect(w, r, fmt.Sprintf("/siswa/sesi/%d", u.SesiID), http.StatusSeeOther)
			return
		}
		if u.StatusSesi == sesi.StatusSelesai {
			if err := d.Renderer.Render(w, http.StatusOK, "siswa-terkirim", dataSiswaTerkirim{
				Layout:     Layout{Judul: "Jawaban terkirim", Pelaku: pelaku},
				JudulUjian: u.Judul,
			}); err != nil && d.Log != nil {
				d.Log.Error("render siswa terkirim", "err", err)
			}
			return
		}

		renderKonfirmasiSiswa(w, d, http.StatusOK, pelaku, u, "", "")
	}
}

func tanganiSiswaMulai(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}
		ujianID, valid := parseIDKelas(r.PathValue("id"))
		if !valid {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if wajibAplikasi(r.Context(), d, pelaku) {
			renderWajibAplikasi(w, d, pelaku)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}

		token := strings.TrimSpace(r.PostFormValue("token"))
		perangkat := sesi.Perangkat{
			SiswaID:    pelaku.ID,
			DeviceHash: pelaku.DeviceHash,
			Jenis:      pelaku.Jenis,
		}
		info, err := d.Pemulai.Mulai(r.Context(), perangkat, ujianID, token)
		if err == nil {
			http.Redirect(w, r, fmt.Sprintf("/siswa/sesi/%d", info.SesiID), http.StatusSeeOther)
			return
		}
		if errors.Is(err, sesi.ErrSudahSelesai) {
			http.Redirect(w, r, fmt.Sprintf("/siswa/ujian/%d", ujianID), http.StatusSeeOther)
			return
		}
		if errors.Is(err, sesi.ErrBukanPeserta) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		// Ambil ringkasan ujian untuk merender ulang halaman konfirmasi S2.
		u, errAmbil := d.UjianSiswa.AmbilUjianSiswa(r.Context(), pelaku.ID, ujianID)
		if errors.Is(errAmbil, sesi.ErrBukanPeserta) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if errAmbil != nil {
			if d.Log != nil {
				d.Log.Error("ambil ujian ulang mulai", "id", ujianID, "err", errAmbil)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		if errors.Is(err, sesi.ErrTokenUjianSalah) {
			renderKonfirmasiSiswa(w, d, http.StatusForbidden, pelaku, u, "", "Token salah. Tanyakan token ke pengawas ruangan.")
			return
		}
		var gt *sesi.GalatTunggu
		if errors.As(err, &gt) {
			detik := int64((gt.Sisa + time.Second - 1) / time.Second)
			if detik < 1 {
				detik = 1
			}
			w.Header().Set("Retry-After", strconv.FormatInt(detik, 10))
			renderKonfirmasiSiswa(w, d, http.StatusTooManyRequests, pelaku, u, "", fmt.Sprintf("Terlalu banyak token salah. Coba lagi dalam %d detik.", detik))
			return
		}
		if errors.Is(err, sesi.ErrDiLuarJadwal) {
			renderKonfirmasiSiswa(w, d, http.StatusForbidden, pelaku, u, "Ujian ini belum dibuka atau sudah ditutup.", "")
			return
		}
		if errors.Is(err, sesi.ErrBelumAdaSoal) {
			renderKonfirmasiSiswa(w, d, http.StatusConflict, pelaku, u, "Soal ujian ini belum siap. Beri tahu pengawas ruangan.", "")
			return
		}
		if errors.Is(err, sesi.ErrTokenLama) {
			renderKonfirmasiSiswa(w, d, http.StatusConflict, pelaku, u, "Ujian ini sedang dikerjakan di perangkat lain. Masuk ulang di perangkat ini untuk melanjutkan di sini.", "")
			return
		}

		if d.Log != nil {
			d.Log.Error("mulai ujian siswa", "id", ujianID, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}
