package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

const formatWaktuForm = "2006-01-02T15:04"

var zonaJakarta = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}()

var pesanUjianMap = map[string]string{
	"ujian-dibuat":     "Ujian ditambahkan",
	"ujian-diubah":     "Ujian diperbarui",
	"ujian-diduplikat": "Ujian diduplikat",
	"ujian-dihapus":    "Ujian dihapus",
	"ujian-kelas":      "Kelas peserta disimpan",
	"ujian-token":      "Token diperbarui",
}

type itemKelasUjian struct {
	Nama  string
	Rapat bool
}

type barisUjian struct {
	ujian.Ujian
	NamaMapel   string
	KelasTeks   string
	KelasDaftar []itemKelasUjian
	Status      string // "Belum mulai" | "Berlangsung" | "Selesai"
	KelasSt   string // kelas CSS lencana
	URLUbah   string
	URLKelas  string
	URLToken  string
	URLHapus  string
	URLPantau string
}

type opsiKelasUjian struct {
	ID         uint64
	Nama       string
	Tercentang bool
}

type dataUjian struct {
	Layout
	Awal            string
	Daftar          []barisUjian
	Filter          filterUjian
	GalatFilter     string
	AdaFilter       bool
	FilterLanjutan  int
	SemuaKelas      []master.Kelas
	OpsiDurasi      []struct{ Nilai, Label string }
	OpsiStatus      []struct{ Nilai, Label string }
	TotalSemua      int
	Tabel           tampilanKueri
	KepalaJudul     kepalaUrut
	KepalaJadwal    kepalaUrut
	TersembunyiUrut []map[string]any
	PesanSukses     string
	URLTambah       string

	DialogFormBuka bool
	FormTambah     bool
	DuplikatID     uint64 // ujian asal bila dialog menduplikat
	DuplikatJudul  string
	FormAction     string
	FormJudul      string
	FormMapelID    uint64
	FormJenis      string
	FormTahun      uint64
	PilihanTahun   []master.TahunAjaran
	PilihanJenis   []string
	FormMulai      string
	FormSelesai    string
	FormDurasi     string
	FormBatas      string
	FormAcakSoal   bool
	FormAcakOpsi   bool
	FormHurufOpsi  bool
	PilihanMapel   []master.Mapel
	GalatUmum      string
	GalatJudul     string
	GalatMapel     string
	GalatJadwal    string
	GalatDurasi    string
	GalatBatas     string

	DialogKelasBuka bool
	KelasID         uint64
	KelasJudul      string
	PilihanKelas    []opsiKelasUjian
	GalatKelas      string

	DialogTokenBuka bool
	TokenID         uint64
	TokenJudul      string
	TokenSekarang   string
	GalatToken      string

	DialogHapusBuka bool
	HapusID         uint64
	HapusJudul      string
	GalatHapus      string
}

func (d Deps) sekarang() time.Time {
	if d.Jam != nil {
		return d.Jam()
	}
	return time.Now()
}

func statusUjian(u ujian.Ujian, kini time.Time) (string, string) {
	switch {
	case kini.Before(u.Mulai):
		return "Belum mulai", "st-menunggu"
	case kini.Before(u.Selesai):
		return "Berlangsung", "st-berlangsung"
	default:
		return "Selesai", "st-selesai"
	}
}

func pelakuUjian(w http.ResponseWriter, r *http.Request, d Deps) (auth.Pelaku, bool) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return pelaku, false
	}
	if d.KelolaUjian == nil || d.Mapel == nil || d.Kelas == nil {
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return pelaku, false
	}
	return pelaku, true
}

// galatUjian memetakan galat domain ke status HTTP. Mengembalikan false bila sudah dijawab.
func (d Deps) jawabGalatUjian(w http.ResponseWriter, err error, konteks string) (int, bool) {
	switch {
	case errors.Is(err, galat.ErrTerlarang) || errors.Is(err, akses.ErrTidakBerwenang):
		d.Renderer.Galat(w, http.StatusForbidden)
	case errors.Is(err, ujian.ErrUjianTidakAda):
		d.Renderer.Galat(w, http.StatusNotFound)
	case errors.Is(err, ujian.ErrUjianBerjalan):
		return http.StatusConflict, true
	case errors.Is(err, ujian.ErrUjianDipakai):
		return http.StatusConflict, true
	case errors.Is(err, ujian.ErrInputUjian):
		return http.StatusBadRequest, true
	default:
		if d.Log != nil {
			d.Log.Error(konteks, "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
	return 0, false
}

// spesUjian: kueri umum daftar ujian. Filter lama (tanggal, kelas, durasi, status) divalidasi
// oleh parseFilterUjian yang lunak; di sini hanya dipertahankan di tautan.
func spesUjian() spesKueri {
	return spesKueri{
		Urut:        []string{"jadwal", "judul"},
		BawaanTurun: true,
		Saring: map[string][]string{
			"dari": nil, "sampai": nil, "kelas_filter": nil, "durasi": nil, "status": nil, "mapel_filter": nil,
		},
	}
}

func muatDaftarUjian(r *http.Request, d Deps, pelaku auth.Pelaku, awal string, data *dataUjian) bool {
	data.PilihanJenis = []string{"UH", "PTS", "PAS", "PAT", "KUIS", "TO", "LAIN"}
	if pembaca, ok := d.Pengaturan.(pembacaTahunAjaran); ok {
		var err error
		data.PilihanTahun, err = pembaca.DaftarTahunAjaran(r.Context())
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat tahun ajaran", "err", err)
			}
			return false
		}
	}

	daftar, err := d.KelolaUjian.Daftar(r.Context(), pelaku)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar ujian", "err", err)
		}
		return false
	}
	peta, err := d.KelolaUjian.DaftarKelasUjian(r.Context(), pelaku)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas ujian", "err", err)
		}
		return false
	}
	mapel, err := d.Mapel.Daftar(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar mapel ujian", "err", err)
		}
		return false
	}
	kelas, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas ujian", "err", err)
		}
		return false
	}
	namaMapel := make(map[uint64]string, len(mapel))
	for _, m := range mapel {
		namaMapel[m.ID] = m.Nama
	}
	namaKelas := make(map[uint64]string, len(kelas))
	for _, k := range kelas {
		namaKelas[k.ID] = k.Nama
	}

	kini := d.sekarang()
	data.Awal = awal
	data.URLTambah = awal + "/ujian?tambah=1"
	f := parseFilterUjian(kueriAsal(r))
	data.Filter, data.GalatFilter, data.AdaFilter = f, f.galat, f.aktif()
	data.FilterLanjutan = jumlahFilterUjianLanjutan(f)
	data.SemuaKelas, data.OpsiDurasi, data.OpsiStatus = kelas, opsiDurasiUjian, opsiStatusUjian
	data.TotalSemua = len(daftar)
	kueri, galatKueri := bacaKueri(kueriAsal(r), spesUjian())
	data.AdaFilter = f.aktif() || kueri.Cari != ""
	data.URLTambah = kueri.Aksi(awal+"/ujian", "tambah", "1")
	data.Daftar = make([]barisUjian, 0, len(daftar))
	for _, u := range daftar {
		st0, _ := statusUjian(u, kini)
		if !f.cocok(u, peta[u.ID], st0) || !cocokCari(kueri.Cari, u.Judul, namaMapel[u.MapelID]) {
			continue
		}
		var nama []string
		for _, kid := range peta[u.ID] {
			nama = append(nama, namaKelas[kid])
		}
		sort.SliceStable(nama, func(i, j int) bool {
			return urutanNamaKelas(nama[i], nama[j])
		})
		kelasTeks := "Belum ada"
		var kelasDaftar []itemKelasUjian
		if len(nama) > 0 {
			kelasTeks = strings.Join(nama, ", ")
			kelasDaftar = make([]itemKelasUjian, len(nama))
			for i, kn := range nama {
				kelasDaftar[i] = itemKelasUjian{Nama: kn, Rapat: strings.ContainsAny(kn, "- ")}
			}
		}
		st, cls := statusUjian(u, kini)
		data.Daftar = append(data.Daftar, barisUjian{
			Ujian: u, NamaMapel: namaMapel[u.MapelID], KelasTeks: kelasTeks, KelasDaftar: kelasDaftar, Status: st, KelasSt: cls,
			URLUbah:   kueri.Aksi(awal+"/ujian", "ubah", strconv.FormatUint(u.ID, 10)),
			URLKelas:  kueri.Aksi(awal+"/ujian", "kelas", strconv.FormatUint(u.ID, 10)),
			URLToken:  kueri.Aksi(awal+"/ujian", "token", strconv.FormatUint(u.ID, 10)),
			URLHapus:  kueri.Aksi(awal+"/ujian", "hapus", strconv.FormatUint(u.ID, 10)),
			URLPantau: fmt.Sprintf("%s/ujian/%d/monitor", awal, u.ID),
		})
	}

	sort.SliceStable(data.Daftar, func(i, j int) bool {
		a, b := data.Daftar[i], data.Daftar[j]
		var cmp int
		if kueri.Urut == "judul" {
			cmp = strings.Compare(strings.ToLower(a.Judul), strings.ToLower(b.Judul))
		} else if a.Mulai.Before(b.Mulai) {
			cmp = -1
		} else if a.Mulai.After(b.Mulai) {
			cmp = 1
		}
		if cmp == 0 {
			return a.ID < b.ID
		}
		if kueri.Turun {
			return cmp > 0
		}
		return cmp < 0
	})
	dasar := awal + "/ujian"
	info := kueri.Halamani(dasar, len(data.Daftar), master.UkuranHalaman)
	data.Daftar = potongHalaman(data.Daftar, info)
	data.Tabel = tampilanKueri{Kueri: kueri, Info: info, Galat: galatKueri, AdaFilter: data.AdaFilter, TotalSemua: len(daftar)}
	data.KepalaJudul = kueri.Kepala(dasar, "judul", "Ujian")
	data.KepalaJadwal = kueri.Kepala(dasar, "jadwal", "Tanggal")
	data.TersembunyiUrut = kueri.TersembunyiUrut()

	// Pilihan mapel: admin semua; guru hanya mapel ampuannya.
	data.PilihanMapel = mapel
	if pelaku.Peran == auth.PeranGuru {
		ids, err := d.Mapel.MapelGuru(r.Context(), pelaku.ID)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("mapel guru ujian", "err", err)
			}
			return false
		}
		boleh := make(map[uint64]bool, len(ids))
		for _, id := range ids {
			boleh[id] = true
		}
		data.PilihanMapel = nil
		for _, m := range mapel {
			if boleh[m.ID] {
				data.PilihanMapel = append(data.PilihanMapel, m)
			}
		}
	}
	return true
}

func renderUjian(w http.ResponseWriter, d Deps, pelaku auth.Pelaku, awal string, status int, data *dataUjian) {
	data.Awal = awal
	if data.URLTambah == "" {
		data.URLTambah = awal + "/ujian?tambah=1"
	}
	data.Layout = Layout{
		Judul:  "Ujian",
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah:  remahStaf(awal, Remah{Label: "Daftar ujian"}),
	}
	if data.Tabel.Galat != "" && status == http.StatusOK {
		status = http.StatusBadRequest
	}
	if err := d.Renderer.Render(w, status, "ujian", data); err != nil && d.Log != nil {
		d.Log.Error("render ujian", "err", err)
	}
}

func isiFormDariUjian(data *dataUjian, u ujian.Ujian) {
	data.FormJudul = u.Judul
	data.FormMapelID = u.MapelID
	data.FormJenis = u.Jenis
	if u.TahunAjaranID != nil {
		data.FormTahun = *u.TahunAjaranID
	}
	data.FormMulai = u.Mulai.In(zonaJakarta).Format(formatWaktuForm)
	data.FormSelesai = u.Selesai.In(zonaJakarta).Format(formatWaktuForm)
	data.FormDurasi = strconv.Itoa(u.DurasiMenit)
	data.FormBatas = strconv.Itoa(u.BatasPelanggaran)
	data.FormAcakSoal = u.AcakSoal
	data.FormAcakOpsi = u.AcakOpsi
	data.FormHurufOpsi = u.HurufOpsi
}

func tanganiUjianDaftar(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		q := r.URL.Query()
		data := dataUjian{PesanSukses: pesanUjianMap[q.Get("pesan")]}

		switch {
		case pelaku.Peran != auth.PeranAdmin:
			// UJ-07 (G-122): dialog jadwal, rombel, token, dan hapus hanya untuk admin.
		case q.Get("tambah") == "1":
			data.DialogFormBuka, data.FormTambah = true, true
			data.FormAction = awal + "/ujian"
			data.FormDurasi, data.FormBatas = "60", strconv.Itoa(ujian.BawaanBatasPelanggaran)
		case q.Get("ubah") != "":
			u, status, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("ubah"))
			if !ok {
				_ = status
				return
			}
			data.DialogFormBuka = true
			data.FormAction = fmt.Sprintf("%s/ujian/%d", awal, u.ID)
			isiFormDariUjian(&data, u)
		case q.Get("duplikat") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("duplikat"))
			if !ok {
				return
			}
			isiFormDuplikat(&data, awal, u)
		case q.Get("kelas") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("kelas"))
			if !ok {
				return
			}
			if !isiDialogKelas(w, r, d, pelaku, u, &data) {
				return
			}
		case q.Get("token") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("token"))
			if !ok {
				return
			}
			data.DialogTokenBuka, data.TokenID, data.TokenJudul, data.TokenSekarang = true, u.ID, u.Judul, u.Token
		case q.Get("hapus") != "":
			u, _, ok := ambilUjianQuery(w, r, d, pelaku, q.Get("hapus"))
			if !ok {
				return
			}
			data.DialogHapusBuka, data.HapusID, data.HapusJudul = true, u.ID, u.Judul
		}

		if !muatDaftarUjian(r, d, pelaku, awal, &data) {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		renderUjian(w, d, pelaku, awal, http.StatusOK, &data)
	}
}

func ambilUjianQuery(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, raw string) (ujian.Ujian, int, bool) {
	id, ok := parseIDKelas(raw)
	if !ok {
		d.Renderer.Galat(w, http.StatusNotFound)
		return ujian.Ujian{}, http.StatusNotFound, false
	}
	u, err := d.KelolaUjian.Ambil(r.Context(), pelaku, id)
	if err != nil {
		st, _ := d.jawabGalatUjian(w, err, "ambil ujian")
		if st != 0 {
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
		return ujian.Ujian{}, 0, false
	}
	return u, http.StatusOK, true
}

func isiDialogKelas(w http.ResponseWriter, r *http.Request, d Deps, pelaku auth.Pelaku, u ujian.Ujian, data *dataUjian) bool {
	kelas, err := d.Kelas.DaftarKelas(r.Context())
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas dialog ujian", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return false
	}
	terpilih, err := d.KelolaUjian.KelasUjian(r.Context(), pelaku, u.ID)
	if err != nil {
		if st, _ := d.jawabGalatUjian(w, err, "kelas ujian dialog"); st != 0 {
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
		return false
	}
	pilih := make(map[uint64]bool, len(terpilih))
	for _, id := range terpilih {
		pilih[id] = true
	}
	data.DialogKelasBuka, data.KelasID, data.KelasJudul = true, u.ID, u.Judul
	data.PilihanKelas = make([]opsiKelasUjian, len(kelas))
	for i, k := range kelas {
		data.PilihanKelas[i] = opsiKelasUjian{ID: k.ID, Nama: k.Nama, Tercentang: pilih[k.ID]}
	}
	return true
}

var tingkatRomawi = map[string]int{
	"I": 1, "II": 2, "III": 3, "IV": 4, "V": 5, "VI": 6,
	"VII": 7, "VIII": 8, "IX": 9, "X": 10, "XI": 11, "XII": 12,
}

func angkaTingkatKelas(nama string) (int, string) {
	s := strings.TrimSpace(nama)
	pref, sisa, _ := strings.Cut(s, "-")
	if pref == s {
		pref, sisa, _ = strings.Cut(s, " ")
	}
	if n, ok := tingkatRomawi[strings.ToUpper(strings.TrimSpace(pref))]; ok {
		return n, strings.ToLower(strings.TrimSpace(sisa))
	}
	return 0, strings.ToLower(s)
}

func urutanNamaKelas(a, b string) bool {
	na, sa := angkaTingkatKelas(a)
	nb, sb := angkaTingkatKelas(b)
	if na != 0 && nb != 0 && na != nb {
		return na < nb
	}
	if na != 0 && nb == 0 {
		return true
	}
	if na == 0 && nb != 0 {
		return false
	}
	if sa != sb {
		return sa < sb
	}
	return strings.ToLower(a) < strings.ToLower(b)
}
