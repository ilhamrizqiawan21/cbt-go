package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/ujian"
)

// bacaFormUjian membaca dan memvalidasi isian form; galat per kolom diisi ke data.
func bacaFormUjian(r *http.Request, data *dataUjian) (ujian.Masukan, bool) {
	var m ujian.Masukan
	data.FormJudul = r.FormValue("judul")
	data.FormMulai = r.FormValue("mulai")
	data.FormSelesai = r.FormValue("selesai")
	data.FormDurasi = strings.TrimSpace(r.FormValue("durasi"))
	data.FormBatas = strings.TrimSpace(r.FormValue("batas"))
	data.FormAcakSoal = r.FormValue("acak_soal") != ""
	data.FormAcakOpsi = r.FormValue("acak_opsi") != ""
	data.FormHurufOpsi = r.FormValue("huruf_opsi") != ""
	mapelRaw := r.FormValue("mapel_id")
	if id, err := strconv.ParseUint(mapelRaw, 10, 64); err == nil {
		data.FormMapelID = id
	}

	data.FormJenis = r.FormValue("jenis")
	data.FormTahun, _ = strconv.ParseUint(r.FormValue("tahun_ajaran_id"), 10, 64)
	m.Jenis, m.TahunAjaranID = data.FormJenis, data.FormTahun
	m.Judul = strings.TrimSpace(data.FormJudul)
	if n := utf8.RuneCountInString(m.Judul); n < 1 || n > ujian.MaksRuneJudul {
		data.GalatJudul = fmt.Sprintf("Judul wajib diisi, maksimal %d karakter.", ujian.MaksRuneJudul)
	}
	m.MapelID = data.FormMapelID
	if m.MapelID == 0 {
		data.GalatMapel = "Pilih mapel."
	}
	mulai, errM := time.ParseInLocation(formatWaktuForm, data.FormMulai, zonaJakarta)
	selesai, errS := time.ParseInLocation(formatWaktuForm, data.FormSelesai, zonaJakarta)
	switch {
	case errM != nil || errS != nil:
		data.GalatJadwal = "Isi tanggal dan jam mulai serta selesai."
	case !selesai.After(mulai):
		data.GalatJadwal = "Jam selesai harus setelah jam mulai."
	}
	m.Mulai, m.Selesai = mulai, selesai
	durasi, err := strconv.Atoi(data.FormDurasi)
	if err != nil || durasi < ujian.MinDurasiMenit || durasi > ujian.MaksDurasiMenit {
		data.GalatDurasi = fmt.Sprintf("Durasi %d sampai %d menit.", ujian.MinDurasiMenit, ujian.MaksDurasiMenit)
	}
	m.DurasiMenit = durasi
	if data.FormBatas != "" {
		batas, err := strconv.Atoi(data.FormBatas)
		if err != nil || batas < ujian.MinBatasPelanggaran || batas > ujian.MaksBatasPelanggaran {
			data.GalatBatas = fmt.Sprintf("Batas pelanggaran %d sampai %d.", ujian.MinBatasPelanggaran, ujian.MaksBatasPelanggaran)
		}
		m.BatasPelanggaran = batas
	}
	m.AcakSoal, m.AcakOpsi, m.HurufOpsi = data.FormAcakSoal, data.FormAcakOpsi, data.FormHurufOpsi
	return m, data.GalatJudul == "" && data.GalatMapel == "" && data.GalatJadwal == "" && data.GalatDurasi == "" && data.GalatBatas == ""
}

func tanganiUjianSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		var id uint64
		action := awal + "/ujian"
		if !tambah {
			if id, ok = parseIDKelas(r.PathValue("id")); !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			action = fmt.Sprintf("%s/ujian/%d", awal, id)
		}
		data := dataUjian{DialogFormBuka: true, FormTambah: tambah, FormAction: action}
		m, sah := bacaFormUjian(r, &data)

		status := http.StatusBadRequest
		if sah {
			var err error
			if tambah {
				_, err = d.KelolaUjian.Buat(r.Context(), pelaku, m)
			} else {
				_, err = d.KelolaUjian.Ubah(r.Context(), pelaku, id, m)
			}
			if err == nil {
				pesan := "ujian-diubah"
				if tambah {
					pesan = "ujian-dibuat"
				}
				http.Redirect(w, r, urlSelesai(r, awal+"/ujian", spesUjian(), pesan), http.StatusSeeOther)
				return
			}
			st, lanjut := d.jawabGalatUjian(w, err, "simpan ujian")
			if !lanjut {
				return
			}
			status = st
			if errors.Is(err, ujian.ErrUjianBerjalan) {
				data.GalatUmum = "Ada siswa yang sedang mengerjakan. Jadwal dan aturan tidak bisa diubah; judul masih bisa."
			} else {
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

func tanganiUjianBuat(d Deps, awal string) http.HandlerFunc { return tanganiUjianSimpan(d, awal, true) }
func tanganiUjianUbah(d Deps, awal string) http.HandlerFunc {
	return tanganiUjianSimpan(d, awal, false)
}

func tanganiUjianKelas(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		mentah := r.Form["kelas_id"]
		if len(mentah) > ujian.MaksKelasPerUjian*2 {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		ids := make([]uint64, 0, len(mentah))
		for _, raw := range mentah {
			kid, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
			if err != nil || kid == 0 {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			ids = append(ids, kid)
		}
		err := d.KelolaUjian.AturKelas(r.Context(), pelaku, id, ids)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, awal+"/ujian", spesUjian(), "ujian-kelas"), http.StatusSeeOther)
			return
		}
		status, lanjut := d.jawabGalatUjian(w, err, "atur kelas ujian")
		if !lanjut {
			return
		}
		data := dataUjian{}
		u, errA := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
		if errA != nil {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if !isiDialogKelas(w, r, d, pelaku, u, &data) {
			return
		}
		if errors.Is(err, ujian.ErrUjianDipakai) {
			data.GalatKelas = "Kelas yang sudah punya sesi tidak bisa dicabut."
		} else {
			data.GalatKelas = "Periksa kembali pilihan kelas."
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}

func tanganiUjianToken(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		var aktif bool
		switch r.FormValue("aksi") {
		case "terbit":
			aktif = true
		case "matikan":
		default:
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		if _, err := d.KelolaUjian.AturToken(r.Context(), pelaku, id, aktif); err != nil {
			if _, lanjut := d.jawabGalatUjian(w, err, "atur token ujian"); lanjut {
				d.Renderer.Galat(w, http.StatusBadRequest)
			}
			return
		}
		http.Redirect(w, r, urlSelesai(r, awal+"/ujian", spesUjian(), "ujian-token"), http.StatusSeeOther)
	}
}

func tanganiUjianHapus(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		err := d.KelolaUjian.Hapus(r.Context(), pelaku, id)
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, awal+"/ujian", spesUjian(), "ujian-dihapus"), http.StatusSeeOther)
			return
		}
		status, lanjut := d.jawabGalatUjian(w, err, "hapus ujian")
		if !lanjut {
			return
		}
		data := dataUjian{DialogHapusBuka: true, HapusID: id, GalatHapus: "Ujian ini sudah punya sesi siswa, tidak bisa dihapus."}
		if u, errA := d.KelolaUjian.Ambil(r.Context(), pelaku, id); errA == nil {
			data.HapusJudul = u.Judul
		}
		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, status, &data)
	}
}
