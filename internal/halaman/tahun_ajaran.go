package halaman

import (
	"context"
	"net/http"
	"strings"

	"cbt-go/internal/auth"

	"cbt-go/internal/master"
)

type pembacaTahunAjaran interface {
	DaftarTahunAjaran(context.Context) ([]master.TahunAjaran, error)
}

type pengelolaTahunAjaran interface {
	pembacaTahunAjaran
	BuatTahunAjaran(context.Context, uint64, string, string, bool) (master.TahunAjaran, error)
	AktifkanTahunAjaran(context.Context, uint64, uint64) (master.TahunAjaran, error)
	PetakanRombel(context.Context, uint64, []master.PetaRombel) (int, error)
}

type dataTahunAjaran struct {
	Layout
	Daftar []master.TahunAjaran
	Kelas  []master.Kelas
	Pesan  string
}

func tanganiTahunAjaran(d Deps, l pengelolaTahunAjaran) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PelakuDari(r.Context())
		if !ok {
			d.Renderer.Galat(w, http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			simpanTahunAjaran(w, r, d, l, p)
			return
		}
		daftar, err := l.DaftarTahunAjaran(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar tahun ajaran")
			return
		}
		kelas, err := d.Kelas.DaftarKelas(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar kelas untuk pemetaan")
			return
		}
		data := dataTahunAjaran{
			Layout: Layout{Judul: "Tahun ajaran", Pelaku: p, Menu: MenuUntuk(p.Peran, r.URL.Path),
				Remah: remahStaf("/admin", Remah{Label: "Tahun ajaran"})},
			Daftar: daftar, Kelas: kelas,
		}
		switch r.URL.Query().Get("pesan") {
		case "tahun-disimpan":
			data.Pesan = "Tahun ajaran disimpan."
		case "tahun-aktif":
			data.Pesan = "Tahun ajaran aktif diperbarui."
		case "rombel-dipetakan":
			data.Pesan = "Pemetaan rombel selesai."
		}
		if err := d.Renderer.Render(w, http.StatusOK, "tahun-ajaran", data); err != nil && d.Log != nil {
			d.Log.Error("render tahun ajaran", "err", err)
		}
	}
}

func simpanTahunAjaran(w http.ResponseWriter, r *http.Request, d Deps, l pengelolaTahunAjaran, p auth.Pelaku) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	var err error
	var pesan string
	switch r.PostForm.Get("aksi") {
	case "buat":
		_, err = l.BuatTahunAjaran(r.Context(), p.ID, r.PostForm.Get("nama"), r.PostForm.Get("semester"), r.PostForm.Get("aktif") == "1")
		pesan = "tahun-disimpan"
	case "aktifkan":
		id, sah := parseIDKelas(r.PostForm.Get("tahun_id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		_, err = l.AktifkanTahunAjaran(r.Context(), p.ID, id)
		pesan = "tahun-aktif"
	case "petakan":
		var peta []master.PetaRombel
		for nama, nilai := range r.PostForm {
			if !strings.HasPrefix(nama, "tujuan_") || len(nilai) != 1 || nilai[0] == "" {
				continue
			}
			asal, sahAsal := parseIDKelas(strings.TrimPrefix(nama, "tujuan_"))
			tujuan, sahTujuan := parseIDKelas(nilai[0])
			if !sahAsal || !sahTujuan {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			peta = append(peta, master.PetaRombel{AsalID: asal, TujuanID: tujuan})
		}
		_, err = l.PetakanRombel(r.Context(), p.ID, peta)
		pesan = "rombel-dipetakan"
	default:
		d.Renderer.Galat(w, http.StatusBadRequest)
		return
	}
	if err != nil {
		jawabGalatEssay(w, d, err, "simpan tahun ajaran atau rombel")
		return
	}
	http.Redirect(w, r, "/admin/tahun-ajaran?pesan="+pesan, http.StatusSeeOther)
}
