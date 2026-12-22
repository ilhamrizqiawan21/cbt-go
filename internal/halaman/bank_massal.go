package halaman

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// BS-12..BS-15: bagian bank.LayananBank di luar CRUD dasar. Rute-rutenya hanya dipasang bila
// Deps.BankSoal memenuhi antarmuka ini, sehingga halaman bank dasar tetap jalan dengan pengelola lain.
type pengelolaBankMassal interface {
	AmbilKeUjian(ctx context.Context, p auth.Pelaku, ujianID uint64, butirID []uint64) ([]bank.Soal, error)
	SimpanDariUjian(ctx context.Context, p auth.Pelaku, ujianID uint64, soalID []uint64) ([]bank.ButirBank, error)
	UbahMassal(ctx context.Context, p auth.Pelaku, butirID []uint64, u bank.UbahMassal) (int, error)
	HapusMassal(ctx context.Context, p auth.Pelaku, butirID []uint64) (int, error)
	Impor(ctx context.Context, p auth.Pelaku, mapelID uint64, masukan []bank.MasukanButir, format bank.FormatBerkas) (int, error)
	DaftarSemua(ctx context.Context, p auth.Pelaku, f bank.SaringBank) ([]bank.ButirBank, error)
	AmbilBanyak(ctx context.Context, p auth.Pelaku, butirID []uint64) ([]bank.ButirBank, error)
}

// idDariForm membaca field berulang (checkbox) menjadi daftar id unik berurutan; false bila ada yang tidak sah.
func idDariForm(nilai []string) ([]uint64, bool) {
	var out []uint64
	terlihat := map[uint64]bool{}
	for _, v := range nilai {
		id, ok := parseIDKelas(strings.TrimSpace(v))
		if !ok {
			return nil, false
		}
		if !terlihat[id] {
			terlihat[id] = true
			out = append(out, id)
		}
	}
	return out, true
}

// pesanDomain mengambil kalimat inti galat domain (bagian setelah titik dua terakhir) untuk ditampilkan.
func pesanDomain(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	if s == "" {
		return "Permintaan ditolak."
	}
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

var jenisCetakBank = map[string]string{"naskah": "Naskah soal", "kunci": "Kunci jawaban", "kisi": "Kisi-kisi"}

func tanganiBankSoalMassal(d Deps, awal string, pm pengelolaBankMassal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		dasar := awal + "/bank-soal"
		ids, sah := idDariForm(r.PostForm["id"])
		if !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		aksi := r.PostForm.Get("aksi")
		tolak := func(status int, pesan string, ubah func(*dataBankSoal)) {
			data := dataBankSoal{GalatMassal: pesan, IDTerpilih: ids}
			if !muatDataBank(w, r, d, pelaku, awal, &data) {
				return
			}
			if ubah != nil {
				ubah(&data)
			}
			renderBankSoal(w, r, d, pelaku, awal, status, &data)
		}
		if aksi == "" {
			tolak(http.StatusBadRequest, "Pilih aksi yang akan dijalankan.", nil)
			return
		}
		if len(ids) == 0 {
			tolak(http.StatusBadRequest, "Centang minimal satu soal dulu.", nil)
			return
		}
		if len(ids) > bank.MaksSoalPerUjian {
			tolak(http.StatusBadRequest, fmt.Sprintf("Maksimal %d soal sekali aksi.", bank.MaksSoalPerUjian), nil)
			return
		}

		var err error
		pesan := "massal-diubah"
		tujuan := ""
		switch aksi {
		case "ke-ujian":
			ujianID, ok := parseIDKelas(r.PostForm.Get("ujian_id"))
			if !ok {
				tolak(http.StatusBadRequest, "Pilih ujian tujuan.", nil)
				return
			}
			if _, err = pm.AmbilKeUjian(r.Context(), pelaku, ujianID, ids); err == nil {
				http.Redirect(w, r, fmt.Sprintf("%s/ujian/%d/soal?pesan=dari-bank", awal, ujianID), http.StatusSeeOther)
				return
			}
		case "tingkat":
			t, galatT := strconv.Atoi(strings.TrimSpace(r.PostForm.Get("tingkat")))
			if r.PostForm.Get("tingkat") == "" {
				t, galatT = 0, nil
			}
			if galatT != nil {
				tolak(http.StatusBadRequest, "Pilih tingkat yang tersedia.", nil)
				return
			}
			_, err = pm.UbahMassal(r.Context(), pelaku, ids, bank.UbahMassal{Tingkat: &t})
		case "level":
			level := strings.TrimSpace(r.PostForm.Get("level"))
			_, err = pm.UbahMassal(r.Context(), pelaku, ids, bank.UbahMassal{Level: &level})
		case "tag-tambah", "tag-hapus":
			tag := strings.FieldsFunc(r.PostForm.Get("tag"), func(r rune) bool { return r == ',' || r == ';' })
			if len(tag) == 0 {
				tolak(http.StatusBadRequest, "Tulis minimal satu tag.", nil)
				return
			}
			u := bank.UbahMassal{TambahTag: tag}
			if aksi == "tag-hapus" {
				u = bank.UbahMassal{HapusTag: tag}
			}
			_, err = pm.UbahMassal(r.Context(), pelaku, ids, u)
		case "hapus":
			if r.PostForm.Get("konfirmasi") != "1" {
				tolak(http.StatusOK, "", func(data *dataBankSoal) { data.DialogHapusMassal = true })
				return
			}
			pesan = "massal-hapus"
			_, err = pm.HapusMassal(r.Context(), pelaku, ids)
		case "cetak-naskah", "cetak-kunci", "cetak-kisi":
			v := url.Values{"jenis": {strings.TrimPrefix(aksi, "cetak-")}}
			for _, id := range ids {
				v.Add("id", strconv.FormatUint(id, 10))
			}
			tujuan = dasar + "/cetak?" + v.Encode()
		default:
			tolak(http.StatusBadRequest, "Aksi tidak dikenal.", nil)
			return
		}
		if tujuan != "" {
			http.Redirect(w, r, tujuan, http.StatusSeeOther)
			return
		}
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, dasar, spesBankSoal, pesan), http.StatusSeeOther)
			return
		}
		jawabMassal(w, d, err, tolak)
	}
}

// jawabMassal memetakan galat domain aksi massal: tidak berhak/tidak ada -> halaman galat, selain itu tampil di bilah aksi.
func jawabMassal(w http.ResponseWriter, d Deps, err error, tolak func(int, string, func(*dataBankSoal))) {
	switch {
	case errors.Is(err, bank.ErrSoalTerkunci):
		tolak(http.StatusConflict, "Ujian sedang berjalan sehingga soalnya terkunci.", nil)
	case errors.Is(err, bank.ErrInputSoal):
		tolak(http.StatusBadRequest, pesanDomain(err), nil)
	default:
		if status, lanjut := jawabGalatBank(w, d, err, "aksi massal bank soal"); lanjut {
			tolak(status, pesanDomain(err), nil)
		}
	}
}

// tanganiBankSoalEkspor mengunduh butir sesuai saringan halaman (tanpa batas halaman), XLSX atau CSV.
func tanganiBankSoalEkspor(d Deps, pm pengelolaBankMassal, format bank.FormatBerkas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		k, galatKueri := bacaKueri(r.URL.Query(), spesBankSoal)
		f, sah := saringDariKueri(k)
		if galatKueri != "" || !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		butir, err := pm.DaftarSemua(r.Context(), pelaku, f)
		if err != nil {
			if status, lanjut := jawabGalatBank(w, d, err, "ekspor bank soal"); lanjut {
				d.Renderer.Galat(w, status)
			}
			return
		}
		tipeBerkas := "text/csv; charset=utf-8"
		if format == bank.FormatXLSX {
			tipeBerkas = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		}
		w.Header().Set("Content-Type", tipeBerkas)
		w.Header().Set("Content-Disposition", `attachment; filename="bank-soal.`+string(format)+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if err := bank.TulisButir(w, format, butir); err != nil && d.Log != nil {
			d.Log.Error("tulis ekspor bank soal", "err", err)
		}
	}
}

// isiSoalPDF menyusun sel Pertanyaan (berikut opsi PG) dan Kunci satu butir untuk PDF bank soal.
func isiSoalPDF(s bank.Soal, br barisSoal) (tanya, kunci string) {
	tanya, kunci = s.Pertanyaan, "—"
	switch {
	case len(br.Opsi) > 0:
		opsi := make([]string, len(br.Opsi))
		for i, op := range br.Opsi {
			opsi[i] = op.ID + ". " + op.Teks
		}
		tanya += "\n" + strings.Join(opsi, "\n")
		if br.KunciPG != "" {
			kunci = br.KunciPG
		}
	case len(br.Pasangan) > 0:
		pas := make([]string, len(br.Pasangan))
		for i, p := range br.Pasangan {
			pas[i] = p.Kiri + " => " + p.Kanan
		}
		kunci = strings.Join(pas, "\n")
	case s.Tipe == bank.TipeBenarSalah:
		var bs string
		if err := json.Unmarshal(s.Kunci, &bs); err == nil {
			switch bs {
			case "benar":
				kunci = "Benar"
			case "salah":
				kunci = "Salah"
			}
		}
	case s.Tipe.EssayDinilaiGuru():
		kunci = "Manual"
	}
	return tanya, kunci
}

// tanganiBankSoalEksporPDF mengunduh butir bank soal sesuai saringan halaman sebagai PDF A4 potret.
func tanganiBankSoalEksporPDF(d Deps, pm pengelolaBankMassal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		k, galatKueri := bacaKueri(r.URL.Query(), spesBankSoal)
		f, sah := saringDariKueri(k)
		if galatKueri != "" || !sah {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		butir, err := pm.DaftarSemua(r.Context(), pelaku, f)
		if err != nil {
			if status, lanjut := jawabGalatBank(w, d, err, "ekspor pdf bank soal"); lanjut {
				d.Renderer.Galat(w, status)
			}
			return
		}
		soal := make([]bank.Soal, len(butir))
		for i, b := range butir {
			soal[i] = b.SebagaiSoal()
		}
		baris, err := susunBarisSoal(soal)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("susun baris pdf bank soal", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		sub := "Semua butir bank soal"
		if k.AdaFilter() {
			sub = "Sesuai saringan aktif"
		}
		tabel := tabelEkspor(d, "Bank soal", "Bank soal", sub)
		tabel.Ringkasan = []string{fmt.Sprintf("%d soal", len(butir))}
		tabel.Kolom = []string{"No", "Mapel", "Tipe", "Pertanyaan", "Kunci", "Bobot"}
		for i, b := range butir {
			tanya, kunci := isiSoalPDF(soal[i], baris[i])
			tabel.Baris = append(tabel.Baris, []string{
				strconv.Itoa(i + 1),
				b.NamaMapel,
				labelTipeBank(b.Tipe),
				tanya,
				kunci,
				formatBobotForm(b.BobotSeratus),
			})
		}
		kirimPDFTabel(w, r, d, tabel, "bank-soal")
	}
}

// IDTerpilihAda dipakai template untuk mempertahankan centang saat halaman dirender ulang karena galat.
func (d dataBankSoal) IDTerpilihAda(id uint64) bool {
	for _, x := range d.IDTerpilih {
		if x == id {
			return true
		}
	}
	return false
}
