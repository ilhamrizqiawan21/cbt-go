package halaman

import (
	"encoding/json"
	"fmt"
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/laporan"
	"cbt-go/internal/sesi"
)

// BS-12: simpan soal ujian ke bank. UJ-03: pratinjau ujian sebagai siswa tanpa sesi.

func tanganiSoalKeBank(d Deps, awal string, pm pengelolaBankMassal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ujianID, ok := parseIDKelas(r.PathValue("id"))
		if !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		ids, sah := idDariForm(r.PostForm["soal_id"])
		if !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		tolak := func(status int, pesan string) {
			data := dataSoal{GalatBank: pesan}
			if muatDataSoalDenganWriter(w, r, d, pelaku, awal, &data) {
				renderSoal(w, d, pelaku, awal, status, &data)
			}
		}
		if len(ids) == 0 {
			tolak(http.StatusBadRequest, "Centang minimal satu soal untuk disimpan ke bank.")
			return
		}
		if _, err := pm.SimpanDariUjian(r.Context(), pelaku, ujianID, ids); err != nil {
			if status, lanjut := jawabGalatSoal(w, d, err, "simpan soal ujian ke bank"); lanjut {
				tolak(status, pesanDomain(err))
			}
			return
		}
		http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=ke-bank", awal, ujianID), http.StatusSeeOther)
	}
}

type pilihPratinjauBaris struct {
	ID         uint64
	Judul      string
	Mapel      string
	Status     string
	KelasSt    string
	JumlahSoal int
	HrefLaptop string
	HrefHP     string
}

type dataPilihPratinjau struct {
	Layout
	Awal     string
	AdaAngka bool
	Baris    []pilihPratinjauBaris
}

// tanganiPratinjauPilih menampilkan daftar ujian untuk langsung dipratinjau di laptop atau HP.
func tanganiPratinjauPilih(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.Ujian == nil || d.Mapel == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		daftar, err := d.Ujian.Daftar(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar ujian untuk pratinjau")
			return
		}
		mapel, err := d.Mapel.Daftar(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar mapel untuk pratinjau")
			return
		}
		namaMapel := make(map[uint64]string, len(mapel))
		for _, m := range mapel {
			namaMapel[m.ID] = m.Nama
		}
		var status map[uint64]laporan.StatusUjian
		if d.Dasbor != nil && len(daftar) > 0 {
			ids := make([]uint64, len(daftar))
			for i, u := range daftar {
				ids[i] = u.ID
			}
			if status, err = d.Dasbor.StatusUjian(r.Context(), ids); err != nil {
				jawabGalatEssay(w, d, err, "status ujian untuk pratinjau")
				return
			}
		}
		data := dataPilihPratinjau{Awal: awal, AdaAngka: status != nil}
		kini := d.sekarang()
		for _, u := range daftar {
			st, kls := statusUjian(u, kini)
			b := pilihPratinjauBaris{
				ID: u.ID, Judul: u.Judul, Mapel: namaMapel[u.MapelID], Status: st, KelasSt: kls,
				HrefLaptop: fmt.Sprintf("%s/ujian/%d/pratinjau?dari=menu", awal, u.ID),
				HrefHP:     fmt.Sprintf("%s/ujian/%d/pratinjau?mode=hp&dari=menu", awal, u.ID),
			}
			if s, ada := status[u.ID]; ada {
				b.JumlahSoal = s.JumlahSoal
			}
			data.Baris = append(data.Baris, b)
		}
		data.Layout = Layout{
			Judul: "Pratinjau soal", Pelaku: pelaku,
			Menu:  MenuUntuk(pelaku.Peran, awal+"/pratinjau-soal"),
			Remah: remahStaf(awal, Remah{Label: "Pratinjau soal"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "pratinjau-pilih", &data); err != nil && d.Log != nil {
			d.Log.Error("render pilih pratinjau", "err", err)
		}
	}
}

func tanganiPratinjauUjian(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ujianID, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.KelolaUjian == nil || d.Soal == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, ujianID)
		if err != nil {
			_, _ = jawabGalatSoal(w, d, err, "ambil ujian untuk pratinjau")
			return
		}
		soal, err := d.Soal.Daftar(r.Context(), pelaku, ujianID)
		if err != nil {
			_, _ = jawabGalatSoal(w, d, err, "daftar soal untuk pratinjau")
			return
		}
		if len(soal) == 0 {
			http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=pratinjau-kosong", awal, ujianID), http.StatusSeeOther)
			return
		}
		modePerangkat := "laptop"
		if r.URL.Query().Get("mode") == "hp" {
			modePerangkat = "hp"
		}
		urlKeluar := fmt.Sprintf("%s/ujian/%d/soal", awal, ujianID)
		if r.URL.Query().Get("dari") == "menu" {
			urlKeluar = awal + "/pratinjau-soal"
		}
		tab, _ := muatTabUjian(r.Context(), d, pelaku, awal, u, "Soal", "")
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "siswa-sesi", dataSiswaSesi{
			Layout:    Layout{Judul: "Pratinjau · " + u.Judul, Pelaku: pelaku},
			Ujian:     sesi.UjianSiswa{UjianID: ujianID, Judul: u.Judul, Mapel: tab.NamaMapel},
			Perangkat: modePerangkat,
			Pratinjau: true,
			AcakSoal:  u.AcakSoal,
			AcakOpsi:  u.AcakOpsi,
			URLSoal:   fmt.Sprintf("%s/ujian/%d/pratinjau/soal", awal, ujianID),
			URLKeluar: urlKeluar,
		}); err != nil && d.Log != nil {
			d.Log.Error("render pratinjau ujian", "err", err)
		}
	}
}

// tanganiPratinjauSoal menyajikan soal dalam bentuk yang sama dengan GET /api/sesi/{id}/soal, tanpa kunci
// dan tanpa sesi. Susunan sesuai urutan guru (acak per siswa hanya berlaku pada ujian sebenarnya).
func tanganiPratinjauSoal(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Error(w, "Masuk dulu", http.StatusUnauthorized)
			return
		}
		ujianID, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.KelolaUjian == nil || d.Soal == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, ujianID)
		if err != nil {
			_, _ = jawabGalatSoal(w, d, err, "ambil ujian untuk pratinjau soal")
			return
		}
		soal, err := d.Soal.Daftar(r.Context(), pelaku, ujianID)
		if err != nil {
			_, _ = jawabGalatSoal(w, d, err, "daftar soal untuk pratinjau soal")
			return
		}
		muatan := sesi.Muatan{Info: sesi.Info{UjianID: ujianID, Status: sesi.StatusSedangUjian, SisaDetik: int64(u.DurasiMenit) * 60}}
		muatan.Soal = make([]sesi.SoalSesi, len(soal))
		for i, s := range soal {
			ss := bank.TanpaKunci(s)
			tanpaHuruf, err := sesi.TanpaHurufSoal(u.HurufOpsi, ss)
			if err != nil {
				_, _ = jawabGalatSoal(w, d, err, "baca opsi untuk pratinjau soal")
				return
			}
			muatan.Soal[i] = sesi.SoalSesi{SoalSiswa: ss, TanpaHuruf: tanpaHuruf}
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(muatan); err != nil && d.Log != nil {
			d.Log.Error("tulis pratinjau soal", "err", err)
		}
	}
}
