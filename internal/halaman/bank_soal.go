package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
	"cbt-go/internal/gambar"
)

// BS-11 (G-114): bank soal mandiri. Editor isi soal memakai partial "editor-soal" yang sama dengan
// soal ujian; halaman ini menambah mapel, tingkat, level kognitif, tag, sumber, dan pembahasan.

var pesanBankSoal = map[string]string{
	"butir-dibuat":  "Soal disimpan ke bank",
	"butir-diubah":  "Soal bank diperbarui",
	"butir-dihapus": "Soal dihapus dari bank",
	"massal-diubah": "Perubahan diterapkan ke soal terpilih",
	"massal-hapus":  "Soal terpilih dihapus dari bank",
	"impor-selesai": "Soal berhasil diimpor ke bank",
	"ke-bank":       "Soal ujian disimpan ke bank",
}

var spesBankSoal = spesKueri{
	Urut: []string{"terbaru"},
	Saring: map[string][]string{
		"mapel":   nil,
		"tingkat": nil,
		"tipe":    {string(bank.TipePG), string(bank.TipeMenjodohkan), string(bank.TipeEssayKertas), string(bank.TipeBenarSalah), string(bank.TipeEssayKetik)},
		"level":   bank.LevelKognitif[:],
		"tag":     nil,
	},
}

type barisBank struct {
	barisSoal
	Butir     bank.ButirBank
	Nomor     int
	TautUbah  string
	TautHapus string
}

// rincianTipe adalah satu kotak pada kartu jumlah soal per tipe.
type rincianTipe struct {
	Tipe   bank.Tipe
	Label  string
	Jumlah int
	Taut   string
	Aktif  bool
}

type dataBankSoal struct {
	dataSoal
	Butir       []barisBank
	Total       int
	PerTipe     []rincianTipe
	Info        infoHalaman
	Kueri       kueriTabel
	KueriBawa   string
	GalatSaring string
	Dasar       string
	Admin       bool

	PilihanMapel   []bank.PilihanMapel
	PilihanTingkat []int
	PilihanTag     []string
	PilihanLevel   []string
	PilihanTipe    []opsiPilih

	FMapel, FTingkat, FTipe, FLevel, FTag string
	JumlahFilterLanjut                    int

	FormMapel, FormTingkat, FormLevel, FormTag, FormSumber, FormPembahasan       string
	GalatMapel, GalatTingkat, GalatLevel, GalatTag, GalatSumber, GalatPembahasan string
	FormPemilik                                                                  string
	TautTambahPG, TautTambahJodoh, TautTambahEssay                               string

	// BS-12..BS-15: aksi massal, impor/ekspor, dan pakai di ujian. Fitur aktif bila BankMassal.
	BankMassal        bool
	GalatMassal       string
	DialogHapusMassal bool
	IDTerpilih        []uint64
	PilihanUjian      []pilihanUjianBank
	UntukUjian        string
	JudulUntukUjian   string
	TautImpor         string
	TautEksporPDF     string
	TautEksporXLSX    string
	TautEksporCSV     string
}

// pilihanUjianBank adalah ujian tujuan "Masukkan ke ujian" pada bilah aksi massal.
type pilihanUjianBank struct {
	ID    uint64
	Label string
}

func labelTipeBank(t bank.Tipe) string {
	switch t {
	case bank.TipeBenarSalah:
		return "Benar/salah"
	case bank.TipeEssayKetik:
		return "Essay"
	}
	return labelTipeSoal(t)
}

func renderBankSoal(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataBankSoal) {
	data.BisaGambar = d.GambarSoal != nil
	data.BobotDariMapel = d.BobotDariMapel
	data.HurufOpsi = bank.IDOpsiPGMaks
	if data.FormTipe == "" {
		data.FormTipe = bank.TipePG
	}
	data.Layout = Layout{
		Judul:  "Bank soal",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/bank-soal"),
		Remah:  remahStaf(awal, Remah{Label: "Bank soal"}),
	}
	if err := d.Renderer.Render(w, status, "bank-soal", data); err != nil && d.Log != nil {
		d.Log.Error("render bank soal mandiri", "err", err)
	}
}

func jawabGalatBank(w http.ResponseWriter, d Deps, err error, konteks string) (int, bool) {
	switch {
	case errors.Is(err, akses.ErrTidakBerwenang) || errors.Is(err, galat.ErrTerlarang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, bank.ErrButirTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	case errors.Is(err, bank.ErrInputSoal):
		return http.StatusBadRequest, true
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
	return 0, false
}

func saringDariKueri(k kueriTabel) (bank.SaringBank, bool) {
	f := bank.SaringBank{Cari: k.Cari, Halaman: k.Halaman, Tipe: bank.Tipe(k.Saring.Get("tipe")), Level: k.Saring.Get("level"), Tag: k.Saring.Get("tag")}
	if v := k.Saring.Get("mapel"); v != "" {
		id, ok := parseIDKelas(v)
		if !ok {
			return f, false
		}
		f.MapelID = id
	}
	if v := k.Saring.Get("tingkat"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > bank.MaksTingkat {
			return f, false
		}
		f.Tingkat = n
	}
	if utf8.RuneCountInString(f.Tag) > bank.MaksRuneTag {
		return f, false
	}
	return f, true
}

// muatDataBank memuat pilihan filter dan satu halaman daftar sesuai kueri asal (GET: URL, POST: field kueri).
func muatDataBank(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, awal string, data *dataBankSoal) bool {
	if d.BankSoal == nil {
		d.Renderer.Galat(w, http.StatusNotFound)
		return false
	}
	ctx := r.Context()
	data.Awal, data.Dasar, data.Admin = awal, awal+"/bank-soal", pelaku.Peran == auth.PeranAdmin
	data.PilihanLevel = bank.LevelKognitif[:]
	data.PilihanTipe = []opsiPilih{
		{Nilai: string(bank.TipePG), Label: "Pilihan ganda"},
		{Nilai: string(bank.TipeMenjodohkan), Label: "Menjodohkan"},
		{Nilai: string(bank.TipeEssayKertas), Label: "Essay kertas"},
		{Nilai: string(bank.TipeBenarSalah), Label: "Benar/salah"},
		{Nilai: string(bank.TipeEssayKetik), Label: "Essay"},
	}
	var err error
	if data.PilihanMapel, err = d.BankSoal.Mapel(ctx, pelaku); err != nil {
		_, _ = jawabGalatBank(w, d, err, "pilihan mapel bank soal")
		return false
	}
	if data.PilihanTingkat, err = d.BankSoal.Tingkat(ctx); err != nil {
		_, _ = jawabGalatBank(w, d, err, "pilihan tingkat bank soal")
		return false
	}
	if data.PilihanTag, err = d.BankSoal.Tag(ctx, pelaku); err != nil {
		_, _ = jawabGalatBank(w, d, err, "pilihan tag bank soal")
		return false
	}

	k, galatKueri := bacaKueri(kueriAsal(r), spesBankSoal)
	f, sah := saringDariKueri(k)
	if galatKueri == "" && !sah {
		galatKueri = "Filter tidak dikenal."
	}
	if galatKueri != "" {
		data.GalatSaring = galatKueri
		k, _ = bacaKueri(url.Values{}, spesBankSoal)
		f = bank.SaringBank{Halaman: 1}
	}
	data.Kueri, data.KueriBawa = k, k.Bawa()
	data.FMapel, data.FTingkat, data.FTipe, data.FLevel, data.FTag = k.Saring.Get("mapel"), k.Saring.Get("tingkat"), k.Saring.Get("tipe"), k.Saring.Get("level"), k.Saring.Get("tag")
	for _, v := range []string{data.FTingkat, data.FLevel, data.FTag} {
		if v != "" {
			data.JumlahFilterLanjut++
		}
	}

	hasil, err := d.BankSoal.Daftar(ctx, pelaku, f)
	if err != nil {
		_, _ = jawabGalatBank(w, d, err, "daftar bank soal")
		return false
	}
	// Halaman di luar jangkauan (mis. sesudah hapus butir terakhir) diulang di halaman terakhir.
	if len(hasil.Butir) == 0 && hasil.Total > 0 && f.Halaman > 1 {
		f.Halaman = (hasil.Total + bank.UkuranHalamanBank - 1) / bank.UkuranHalamanBank
		k.Halaman = f.Halaman
		if hasil, err = d.BankSoal.Daftar(ctx, pelaku, f); err != nil {
			_, _ = jawabGalatBank(w, d, err, "daftar bank soal")
			return false
		}
	}
	hitung, err := d.BankSoal.HitungPerTipe(ctx, pelaku, f)
	if err != nil {
		_, _ = jawabGalatBank(w, d, err, "hitung bank soal per tipe")
		return false
	}
	for _, t := range []bank.Tipe{bank.TipePG, bank.TipeMenjodohkan, bank.TipeEssayKertas, bank.TipeBenarSalah, bank.TipeEssayKetik} {
		aktif := data.FTipe == string(t)
		nilaiBaru := string(t)
		if aktif {
			nilaiBaru = ""
		}
		ub := map[string]string{"tipe": nilaiBaru, "hal": ""}
		if u := strings.TrimSpace(r.FormValue("untuk")); u != "" {
			ub["untuk"] = u
		}
		data.PerTipe = append(data.PerTipe, rincianTipe{
			Tipe:   t,
			Label:  labelTipeBank(t),
			Jumlah: hitung[t],
			Taut:   k.URL(data.Dasar, ub),
			Aktif:  aktif,
		})
	}
	soal := make([]bank.Soal, len(hasil.Butir))
	for i, b := range hasil.Butir {
		soal[i] = b.SebagaiSoal()
	}
	baris, err := susunBarisSoal(soal)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("susun baris bank soal", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return false
	}
	data.Butir = make([]barisBank, len(baris))
	for i := range baris {
		baris[i].TipeLabel = labelTipeBank(hasil.Butir[i].Tipe)
		id := strconv.FormatUint(hasil.Butir[i].ID, 10)
		data.Butir[i] = barisBank{barisSoal: baris[i], Butir: hasil.Butir[i], TautUbah: k.Aksi(data.Dasar, "ubah", id), TautHapus: k.Aksi(data.Dasar, "hapus", id)}
	}
	data.Total = hasil.Total
	data.Info = k.Halamani(data.Dasar, hasil.Total, bank.UkuranHalamanBank)
	for i := range data.Butir {
		data.Butir[i].Nomor = data.Info.Mulai + i
	}
	if _, ok := d.BankSoal.(pengelolaBankMassal); ok {
		data.BankMassal = true
		data.TautImpor = data.Dasar + "/impor"
		data.TautEksporPDF = k.URL(data.Dasar+"/ekspor.pdf", nil)
		data.TautEksporXLSX = k.URL(data.Dasar+"/ekspor.xlsx", nil)
		data.TautEksporCSV = k.URL(data.Dasar+"/ekspor.csv", nil)
		data.UntukUjian = strings.TrimSpace(r.FormValue("untuk"))
		if d.KelolaUjian != nil {
			if daftar, err := d.KelolaUjian.Daftar(ctx, pelaku); err == nil {
				nama := map[uint64]string{}
				for _, m := range data.PilihanMapel {
					nama[m.ID] = m.Nama
				}
				for _, u := range daftar {
					if data.UntukUjian != "" && strconv.FormatUint(u.ID, 10) == data.UntukUjian {
						data.JudulUntukUjian = u.Judul
					}
					if n, ada := nama[u.MapelID]; ada && (data.FMapel == "" || data.FMapel == strconv.FormatUint(u.MapelID, 10)) {
						data.PilihanUjian = append(data.PilihanUjian, pilihanUjianBank{ID: u.ID, Label: u.Judul + " · " + n})
					}
				}
			}
		}
	}
	data.TautTambahPG = k.Aksi(data.Dasar, "tambah", string(bank.TipePG))
	data.TautTambahJodoh = k.Aksi(data.Dasar, "tambah", string(bank.TipeMenjodohkan))
	data.TautTambahEssay = k.Aksi(data.Dasar, "tambah", string(bank.TipeEssayKertas))
	return true
}

func isiMetaForm(data *dataBankSoal, b bank.ButirBank) {
	data.FormMapel = strconv.FormatUint(b.MapelID, 10)
	if b.Tingkat > 0 {
		data.FormTingkat = strconv.Itoa(b.Tingkat)
	}
	data.FormLevel, data.FormTag, data.FormSumber, data.FormPembahasan = b.Level, strings.Join(b.Tag, ", "), b.Sumber, b.Pembahasan
	data.FormPemilik = b.NamaPemilik
	ada := false
	for _, m := range data.PilihanMapel {
		ada = ada || m.ID == b.MapelID
	}
	if !ada { // butir lama di mapel yang tidak lagi diampu tetap bisa disimpan di mapelnya
		data.PilihanMapel = append(data.PilihanMapel, bank.PilihanMapel{ID: b.MapelID, Nama: b.NamaMapel})
	}
}

func bukaFormTambahBank(data *dataBankSoal, tipe bank.Tipe) {
	inisialisasiFormSoal(&data.dataSoal, data.Awal, true, tipe)
	data.FormAction = data.Dasar
	data.FormMapel, data.FormTingkat, data.FormLevel = data.FMapel, data.FTingkat, data.FLevel
	if data.FormMapel == "" && len(data.PilihanMapel) == 1 {
		data.FormMapel = strconv.FormatUint(data.PilihanMapel[0].ID, 10)
	}
}

func tanganiBankSoalDaftar(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		data := dataBankSoal{}
		data.PesanSukses = pesanBankSoal[r.URL.Query().Get("pesan")]
		if !muatDataBank(w, r, d, pelaku, awal, &data) {
			return
		}
		q := r.URL.Query()
		switch {
		case q.Get("tambah") != "":
			tipe, ok := tipeFormSoal(q.Get("tambah"))
			if !ok || len(data.PilihanMapel) == 0 {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			bukaFormTambahBank(&data, tipe)
		case q.Get("ubah") != "" || q.Get("hapus") != "":
			mentah, ubah := q.Get("ubah"), true
			if mentah == "" {
				mentah, ubah = q.Get("hapus"), false
			}
			id, ok := parseIDKelas(mentah)
			if !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			b, err := d.BankSoal.Ambil(r.Context(), pelaku, id)
			if err != nil {
				_, _ = jawabGalatBank(w, d, err, "ambil butir bank")
				return
			}
			if !ubah {
				data.DialogHapusBuka, data.HapusID, data.HapusPertanyaan = true, id, b.Pertanyaan
				break
			}
			if !isiFormSoal(&data.dataSoal, b.SebagaiSoal()) {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.DialogFormBuka = true
			data.FormAction = fmt.Sprintf("%s/%d", data.Dasar, id)
			isiMetaForm(&data, b)
		}
		renderBankSoal(w, r, d, pelaku, awal, http.StatusOK, &data)
	}
}

// bacaMetaForm membaca isian data soal (mapel, tingkat, level, tag, sumber, pembahasan) ke masukan.
func bacaMetaForm(r *http.Request, data *dataBankSoal, m *bank.MasukanButir) bool {
	data.FormMapel = strings.TrimSpace(r.PostForm.Get("mapel_id"))
	data.FormTingkat = strings.TrimSpace(r.PostForm.Get("tingkat"))
	data.FormLevel = strings.TrimSpace(r.PostForm.Get("level"))
	data.FormTag = r.PostForm.Get("tag")
	data.FormSumber = r.PostForm.Get("sumber")
	data.FormPembahasan = r.PostForm.Get("pembahasan")

	id, ok := parseIDKelas(data.FormMapel)
	ada := false
	for _, p := range data.PilihanMapel {
		ada = ada || p.ID == id
	}
	if !ok || !ada {
		data.GalatMapel = "Pilih mapel yang Anda ampu."
	}
	m.MapelID = id
	if data.FormTingkat != "" {
		n, err := strconv.Atoi(data.FormTingkat)
		if err != nil || n < 1 || n > bank.MaksTingkat {
			data.GalatTingkat = "Pilih tingkat yang tersedia."
		}
		m.Tingkat = n
	}
	if !bank.LevelSah(data.FormLevel) {
		data.GalatLevel = "Pilih level C1 sampai C6."
	}
	m.Level = data.FormLevel
	tag, err := bank.NormalisasiTag(strings.FieldsFunc(data.FormTag, func(r rune) bool { return r == ',' || r == ';' }))
	if err != nil {
		data.GalatTag = fmt.Sprintf("Maksimal %d tag, masing-masing %d karakter.", bank.MaksTagPerButir, bank.MaksRuneTag)
	}
	m.Tag = tag
	if utf8.RuneCountInString(strings.TrimSpace(data.FormSumber)) > bank.MaksRuneSumber {
		data.GalatSumber = fmt.Sprintf("Sumber maksimal %d karakter.", bank.MaksRuneSumber)
	}
	m.Sumber = data.FormSumber
	if utf8.RuneCountInString(strings.TrimSpace(data.FormPembahasan)) > bank.MaksRunePembahasan {
		data.GalatPembahasan = fmt.Sprintf("Pembahasan maksimal %d karakter.", bank.MaksRunePembahasan)
	}
	m.Pembahasan = data.FormPembahasan
	return data.GalatMapel == "" && data.GalatTingkat == "" && data.GalatLevel == "" && data.GalatTag == "" && data.GalatSumber == "" && data.GalatPembahasan == ""
}

func tanganiBankSoalSimpan(d Deps, awal string, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		var butirID uint64
		if !tambah {
			if butirID, ok = parseIDKelas(r.PathValue("id")); !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, gambar.MaksByte+(1<<20))
		var errForm error
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			errForm = r.ParseMultipartForm(gambar.MaksByte)
			if r.MultipartForm != nil {
				defer r.MultipartForm.RemoveAll()
			}
		} else {
			errForm = r.ParseForm()
		}
		if errForm != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		data := dataBankSoal{}
		if !muatDataBank(w, r, d, pelaku, awal, &data) {
			return
		}
		data.DialogFormBuka, data.FormTambah = true, tambah
		data.FormAction = data.Dasar
		if tambah {
			tipe, sah := tipeFormSoal(r.PostForm.Get("tipe"))
			if !sah {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			data.FormTipe = tipe
		} else {
			b, err := d.BankSoal.Ambil(r.Context(), pelaku, butirID)
			if err != nil {
				_, _ = jawabGalatBank(w, d, err, "ambil butir untuk ubah")
				return
			}
			if _, sah := tipeFormSoal(string(b.Tipe)); !sah {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			data.FormTipe = b.Tipe
			if gambar.NamaSah(b.Gambar) {
				data.FormGambar = b.Gambar
			}
			isiMetaForm(&data, b)
			data.FormAction = fmt.Sprintf("%s/%d", data.Dasar, butirID)
		}

		var isi bank.MasukanSoal
		var valid bool
		switch data.FormTipe {
		case bank.TipeMenjodohkan:
			isi, valid = bacaFormJodoh(r, &data.dataSoal)
		case bank.TipeEssayKertas:
			isi, valid = bacaFormEssay(r, &data.dataSoal)
		default:
			isi, valid = bacaFormPG(r, &data.dataSoal)
		}
		data.HapusGambar = r.PostForm.Get("hapus_gambar") == "1"
		m := bank.MasukanButir{MasukanSoal: isi}
		if !bacaMetaForm(r, &data, &m) {
			valid = false
			if data.GalatUmum == "" {
				data.GalatUmum = "Periksa data soal."
			}
		}
		if !valid {
			renderBankSoal(w, r, d, pelaku, awal, http.StatusBadRequest, &data)
			return
		}
		if err := simpanGambarSoal(r, d, &m.MasukanSoal); err != nil {
			if errors.Is(err, gambar.ErrInput) {
				data.GalatGambar = "Gunakan gambar JPEG atau PNG yang valid, maksimal 2 MiB."
				renderBankSoal(w, r, d, pelaku, awal, http.StatusBadRequest, &data)
			} else {
				_, _ = jawabGalatBank(w, d, err, "simpan gambar bank soal")
			}
			return
		}

		var err error
		pesan := "butir-dibuat"
		if tambah {
			_, err = d.BankSoal.Buat(r.Context(), pelaku, m)
		} else {
			pesan = "butir-diubah"
			_, err = d.BankSoal.Ubah(r.Context(), pelaku, butirID, m)
		}
		if err == nil {
			http.Redirect(w, r, urlSelesai(r, data.Dasar, spesBankSoal, pesan), http.StatusSeeOther)
			return
		}
		if m.Gambar != "" {
			switch {
			case errors.Is(err, bank.ErrInputSoal), errors.Is(err, bank.ErrButirTidakAda), errors.Is(err, akses.ErrTidakBerwenang):
				if gagal := d.GambarSoal.Hapus(m.Gambar); gagal != nil && d.Log != nil {
					d.Log.Error("bersihkan unggahan bank soal yang ditolak", "err", gagal)
				}
			default:
				if d.Log != nil {
					d.Log.Error("unggahan bank soal memerlukan pemeriksaan rujukan", "gambar", m.Gambar, "err", err)
				}
			}
		}
		status, lanjut := jawabGalatBank(w, d, err, "simpan bank soal mandiri")
		if !lanjut {
			return
		}
		data.GalatUmum = "Periksa isian soal dan data soal."
		renderBankSoal(w, r, d, pelaku, awal, status, &data)
	}
}

func tanganiBankSoalHapus(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.BankSoal == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err := d.BankSoal.Hapus(r.Context(), pelaku, id); err != nil {
			if status, lanjut := jawabGalatBank(w, d, err, "hapus butir bank"); lanjut {
				d.Renderer.Galat(w, status)
			}
			return
		}
		http.Redirect(w, r, urlSelesai(r, awal+"/bank-soal", spesBankSoal, "butir-dihapus"), http.StatusSeeOther)
	}
}
