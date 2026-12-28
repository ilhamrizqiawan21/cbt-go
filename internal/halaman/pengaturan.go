package halaman

import (
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

const (
	pesanNamaSekolah = "Nama sekolah wajib diisi, maksimal 150 karakter."
	pesanKopLaporan  = "Kop laporan maksimal 500 karakter."
)

type pilihanWarna struct {
	Nilai string
	Label string
}

// pilihanWarnaDasar berurutan sama dengan master.DaftarWarnaDasar.
var pilihanWarnaDasar = []pilihanWarna{
	{"indigo", "Indigo"},
	{"biru", "Biru laut"},
	{"biru-cerah", "Biru cerah"},
	{"teal", "Hijau kebiruan"},
	{"hijau", "Hijau daun"},
	{"jingga", "Jingga bata"},
	{"beri", "Merah beri"},
}

type dataPengaturan struct {
	Layout
	PilihanWarna []pilihanWarna
	Warna        string
	GalatWarna   string
	TahunAktif   *master.TahunAjaran
	GalatTahun   bool
	PesanSukses  string
	Nama         string
	Kop          string
	GalatNama    string
	GalatKop     string
	GalatUmum    string
	GalatLogo    string
	GalatLatar   string
	BisaLatar    bool
	BisaTahun    bool
	BisaAkun     bool
	BisaBackup   bool
}

func renderPengaturan(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, status int, data *dataPengaturan) {
	tahun, adaTahun := d.Pengaturan.(pengelolaTahunAjaran)
	_, data.BisaAkun = d.Pengaturan.(pengelolaAdmin)
	data.BisaTahun = adaTahun && d.Kelas != nil
	data.PilihanWarna = pilihanWarnaDasar
	if data.Warna == "" {
		data.Warna = d.Sekolah.Ambil().WarnaDasar
	}
	if data.BisaTahun {
		daftar, err := tahun.DaftarTahunAjaran(r.Context())
		if err != nil {
			data.GalatTahun = true
			if d.Log != nil {
				d.Log.Error("ambil tahun ajaran untuk pengaturan", "err", err)
			}
		}
		for _, periode := range daftar {
			if periode.Aktif {
				data.TahunAktif = &periode
				break
			}
		}
	}
	_, bisaLatar := d.Pengaturan.(pengelolaLatar)
	data.BisaLatar = bisaLatar && d.GambarSoal != nil
	data.BisaBackup = d.DirektoriBackup != ""
	data.Layout = Layout{
		Judul:  "Pengaturan",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, "/admin/pengaturan"),
		Remah:  remahStaf("/admin", Remah{Label: "Pengaturan"}),
	}
	if err := d.Renderer.Render(w, status, "pengaturan", data); err != nil && d.Log != nil {
		d.Log.Error("render pengaturan", "err", err)
	}
}

func tanganiPengaturanGet(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		p := d.Sekolah.Ambil()
		renderPengaturan(w, r, d, pelaku, http.StatusOK, &dataPengaturan{
			PesanSukses: pesanPengaturanMap[r.URL.Query().Get("pesan")],
			Nama:        p.NamaSekolah,
			Kop:         p.KopLaporan,
		})
	}
}

var pesanPengaturanMap = map[string]string{
	"pengaturan-disimpan": "Pengaturan disimpan",
	"logo-direset":        "Logo bawaan dipulihkan",
	"logo-disimpan":       "Logo sekolah disimpan",
	"latar-disimpan":      "Foto halaman depan disimpan",
	"latar-direset":       "Foto halaman depan dihapus",
}

func tanganiPengaturanSimpan(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Pengaturan == nil || d.Sekolah == nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		mentah := master.Pengaturan{NamaSekolah: r.FormValue("nama_sekolah"), KopLaporan: r.FormValue("kop_laporan")}
		mentah.WarnaDasar = d.Sekolah.Ambil().WarnaDasar
		if r.PostForm.Has("warna_dasar") {
			mentah.WarnaDasar = r.PostForm.Get("warna_dasar")
		}
		data := dataPengaturan{Nama: mentah.NamaSekolah, Kop: mentah.KopLaporan, Warna: mentah.WarnaDasar}
		if r.PostForm.Has("warna_dasar") && !master.WarnaDasarSah(mentah.WarnaDasar) {
			data.GalatWarna = "Pilih warna dasar yang tersedia."
		}

		// Validasi terpisah per kolom agar pesan menunjuk kolom yang salah; aturannya
		// berasal dari NormalisasiPengaturan yang sama dengan domain.
		if _, err := master.NormalisasiPengaturan(master.Pengaturan{NamaSekolah: mentah.NamaSekolah}); err != nil {
			data.GalatNama = pesanNamaSekolah
		}
		if _, err := master.NormalisasiPengaturan(master.Pengaturan{NamaSekolah: "x", KopLaporan: mentah.KopLaporan}); err != nil {
			data.GalatKop = pesanKopLaporan
		}
		if data.GalatNama != "" || data.GalatKop != "" || data.GalatWarna != "" {
			renderPengaturan(w, r, d, pelaku, http.StatusBadRequest, &data)
			return
		}

		hasil, err := d.Pengaturan.UbahPengaturan(r.Context(), pelaku.ID, mentah)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("ubah pengaturan", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		d.Sekolah.Simpan(hasil)
		http.Redirect(w, r, "/admin/pengaturan?pesan=pengaturan-disimpan", http.StatusSeeOther)
	}
}
