package halaman

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

// penyusunJadwal dipenuhi *ujian.Layanan (UJ-10, G-144).
type penyusunJadwal interface {
	SiapkanJadwal(ctx context.Context, p auth.Pelaku, teks, jenis string) ([]ujian.RencanaUjian, []ujian.GalatJadwal, error)
	SimpanJadwal(ctx context.Context, p auth.Pelaku, teks string, a ujian.PengaturanJadwal) (int, error)
}

const maksByteJadwal = 64 << 10

type dataJadwal struct {
	Layout
	PilihanJenis []string
	FormJenis    string
	FormTeks     string
	FormPG       string
	FormJodoh    string
	FormEssay    string
	FormTenggat  string
	Diperiksa    bool
	Rencana      []ujian.RencanaUjian
	Galat        []ujian.GalatJadwal
	GalatForm    string
	JumlahBaris  int
}

func renderJadwal(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, status int, data dataJadwal) {
	data.PilihanJenis = []string{"PAS", "PAT", "PTS", "UH", "KUIS", "TO", "LAIN"}
	if data.FormJenis == "" {
		data.FormJenis = "PAS"
	}
	data.Layout = Layout{Judul: "Jadwal sekaligus", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/ujian"),
		Remah: remahStaf("/admin", Remah{Label: "Daftar ujian", Href: "/admin/ujian"}, Remah{Label: "Jadwal sekaligus"})}
	w.Header().Set("Cache-Control", "no-store")
	if err := d.Renderer.Render(w, status, "jadwal-ujian", data); err != nil {
		logGalat(d, "render jadwal ujian", "err", err)
	}
}

func tanganiJadwalForm(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		renderJadwal(w, d, pelaku, http.StatusOK, dataJadwal{FormPG: "30", FormJodoh: "10", FormEssay: "5"})
	}
}

// bacaPengaturanJadwal membaca target dan tenggat; pesan "" berarti sah.
func bacaPengaturanJadwal(data *dataJadwal) (ujian.PengaturanJadwal, string) {
	a := ujian.PengaturanJadwal{Jenis: data.FormJenis}
	for _, f := range []struct {
		raw string
		ke  *int
	}{{data.FormPG, &a.Target.PG}, {data.FormJodoh, &a.Target.Jodoh}, {data.FormEssay, &a.Target.Essay}} {
		if strings.TrimSpace(f.raw) == "" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(f.raw))
		if err != nil || n < 0 || n > ujian.MaksTargetSoal {
			return a, "Target soal harus angka 0 sampai 200."
		}
		*f.ke = n
	}
	if raw := strings.TrimSpace(data.FormTenggat); raw != "" {
		t, err := time.ParseInLocation(formatWaktuForm, raw, zonaJakarta)
		if err != nil {
			return a, "Tanggal tenggat tidak terbaca."
		}
		a.Tenggat = &t
	}
	return a, ""
}

func tanganiJadwalKirim(d Deps, pj penyusunJadwal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maksByteJadwal)
		if err := r.ParseForm(); err != nil {
			renderJadwal(w, d, pelaku, http.StatusRequestEntityTooLarge, dataJadwal{GalatForm: "Teks jadwal terlalu panjang. Pecah menjadi beberapa kali simpan."})
			return
		}
		data := dataJadwal{FormJenis: r.PostFormValue("jenis"), FormTeks: r.PostFormValue("teks"), FormPG: r.PostFormValue("target_pg"),
			FormJodoh: r.PostFormValue("target_jodoh"), FormEssay: r.PostFormValue("target_essay"), FormTenggat: r.PostFormValue("tenggat")}
		aturan, pesan := bacaPengaturanJadwal(&data)
		if pesan != "" {
			data.GalatForm = pesan
			renderJadwal(w, d, pelaku, http.StatusBadRequest, data)
			return
		}
		// aksi lewat URL formaction: dasar.js menonaktifkan tombol pengirim sehingga name/value-nya
		// tidak ikut terkirim.
		if r.URL.Query().Get("aksi") == "simpan" {
			n, err := pj.SimpanJadwal(r.Context(), pelaku, data.FormTeks, aturan)
			if err == nil {
				http.Redirect(w, r, "/admin/verifikasi-soal?pesan=jadwal&jumlah="+strconv.Itoa(n), http.StatusSeeOther)
				return
			}
			if !errors.Is(err, ujian.ErrInputJadwal) && !errors.Is(err, ujian.ErrInputUjian) && !errors.Is(err, ujian.ErrJenisUjian) {
				jawabGalatVerifikasi(w, d, err, "simpan jadwal")
				return
			}
		}
		rencana, gal, err := pj.SiapkanJadwal(r.Context(), pelaku, data.FormTeks, data.FormJenis)
		if errors.Is(err, ujian.ErrJenisUjian) {
			data.GalatForm = "Pilih jenis ujian."
			renderJadwal(w, d, pelaku, http.StatusBadRequest, data)
			return
		}
		if err != nil {
			jawabGalatVerifikasi(w, d, err, "periksa jadwal")
			return
		}
		data.Diperiksa, data.Rencana, data.Galat = true, rencana, gal
		baris := map[int]bool{}
		for _, x := range rencana {
			baris[x.Baris] = true
		}
		data.JumlahBaris = len(baris)
		status := http.StatusOK
		if len(gal) > 0 {
			status = http.StatusBadRequest
		}
		renderJadwal(w, d, pelaku, status, data)
	}
}
