package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

// pendugaUjian menduplikat ujian beserta soal dan kelas pesertanya (G-137).
type pendugaUjian interface {
	Duplikat(ctx context.Context, p auth.Pelaku, asalID uint64, m ujian.Masukan) (ujian.Ujian, error)
}

func (data *dataUjian) siapkanDuplikat(awal string, u ujian.Ujian) {
	data.DialogFormBuka, data.FormTambah = true, true
	data.DuplikatID, data.DuplikatJudul = u.ID, u.Judul
	data.FormAction = fmt.Sprintf("%s/ujian/%d/duplikat", awal, u.ID)
	data.FormMapelID = u.MapelID
}

// isiFormDuplikat mengisi aturan dari ujian asal; jadwal dan tahun ajaran sengaja dikosongkan.
func isiFormDuplikat(data *dataUjian, awal string, u ujian.Ujian) {
	isiFormDariUjian(data, u)
	data.siapkanDuplikat(awal, u)
	judul := []rune("Salinan " + strings.TrimSpace(u.Judul))
	data.FormJudul = string(judul[:min(len(judul), ujian.MaksRuneJudul)])
	data.FormTahun, data.FormMulai, data.FormSelesai = 0, "", ""
}

func tanganiUjianDuplikat(d Deps, layanan pendugaUjian) http.HandlerFunc {
	const awal = "/admin"
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		asal, _, ok := ambilUjianQuery(w, r, d, pelaku, r.PathValue("id"))
		if !ok {
			return
		}
		data := dataUjian{}
		m, sah := bacaFormUjian(r, &data)
		if m.MapelID != asal.MapelID {
			data.GalatMapel, sah = "Mapel salinan harus sama dengan ujian asal.", false
		}
		data.siapkanDuplikat(awal, asal)
		status := http.StatusBadRequest
		if sah {
			baru, err := layanan.Duplikat(r.Context(), pelaku, asal.ID, m)
			if err == nil {
				http.Redirect(w, r, awal+"/ujian/"+strconv.FormatUint(baru.ID, 10)+"?pesan=ujian-diduplikat", http.StatusSeeOther)
				return
			}
			var lanjut bool
			if status, lanjut = d.jawabGalatUjian(w, err, "duplikat ujian"); !lanjut {
				return
			}
			if errors.Is(err, ujian.ErrInputUjian) {
				data.GalatUmum = "Periksa kembali isian ujian."
			}
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}
