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
	"unicode/utf8"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
)

// PengelolaRuang adalah bagian master.Layanan untuk ruang ujian dan penempatan siswa
// (RU-01, G-122). *master.Layanan memenuhinya; tes memakai tiruan.
type PengelolaRuang interface {
	JumlahRuang(ctx context.Context) (int, error)
	DaftarRuang(ctx context.Context) ([]master.Ruang, error)
	AmbilRuang(ctx context.Context, id uint64) (master.Ruang, error)
	BuatRuang(ctx context.Context, pelakuID uint64, nama string, bangku, kiri, kanan int) (master.Ruang, error)
	UbahRuang(ctx context.Context, pelakuID, id uint64, nama string, bangku, kiri, kanan int) (master.Ruang, error)
	HapusRuang(ctx context.Context, pelakuID, id uint64) error
	DenahRuang(ctx context.Context, id uint64) (master.Denah, error)
	Ringkasan(ctx context.Context) (master.RingkasanRuang, error)
	TempatkanOtomatis(ctx context.Context, pelakuID uint64) (master.HasilPenempatan, error)
	PindahKursi(ctx context.Context, pelakuID, siswaID, ruangID uint64, kursi int) error
	// G-151: aturan sisi per jenjang, isi satu kelas ke ruang, dan peta kursi untuk pemilih kursi.
	PetaKursi(ctx context.Context) (map[uint64][]master.KursiTerisi, error)
	AturSisiOtomatis(ctx context.Context, pelakuID uint64) (int, error)
	IsiKelasKeRuang(ctx context.Context, pelakuID, kelasID, ruangID uint64, sisi string) (master.HasilIsiKelas, error)
}

// petaRuang adalah data satu ruang untuk pemilih kursi di dialog (ruang.js).
type petaRuang struct {
	ID     uint64               `json:"id"`
	Nama   string               `json:"nama"`
	Kursi  int                  `json:"kursi"`
	Kiri   int                  `json:"kiri"`
	Kanan  int                  `json:"kanan"`
	Terisi []master.KursiTerisi `json:"terisi"`
}

// pilihanIsiRuang adalah satu ruang di form "Isi kelas ini ke ruang" beserta kursi kosong
// yang boleh dipakai kelas terpilih.
type pilihanIsiRuang struct {
	ID     uint64
	Label  string
	Kosong int
}

// susunPeta mengembalikan JSON peta kursi untuk atribut data-peta (CSP melarang skrip inline).
func susunPeta(daftar []master.Ruang, peta map[uint64][]master.KursiTerisi) string {
	b, err := json.Marshal(daftarPeta(daftar, peta))
	if err != nil {
		return "[]"
	}
	return string(b)
}

func daftarPeta(daftar []master.Ruang, peta map[uint64][]master.KursiTerisi) []petaRuang {
	out := make([]petaRuang, 0, len(daftar))
	for _, r := range daftar {
		t := peta[r.ID]
		if t == nil {
			t = []master.KursiTerisi{}
		}
		out = append(out, petaRuang{ID: r.ID, Nama: r.Nama, Kursi: r.Kursi(), Kiri: r.TingkatKiri, Kanan: r.TingkatKanan, Terisi: t})
	}
	return out
}

// kursiKosongUntuk menghitung kursi kosong ruang yang boleh diisi jenjang itu.
func kursiKosongUntuk(r master.Ruang, terisi []master.KursiTerisi, tingkat int) int {
	isi := map[int]bool{}
	for _, k := range terisi {
		isi[k.Kursi] = true
	}
	n := 0
	for k := 1; k <= r.Kursi(); k++ {
		if !isi[k] && (r.TingkatKursi(k) == 0 || r.TingkatKursi(k) == tingkat) {
			n++
		}
	}
	return n
}

// labelSisi menulis aturan sisi untuk tabel dan pilihan ruang.
func labelSisi(r master.Ruang) string {
	if !r.Bersisi() {
		return "bebas"
	}
	return fmt.Sprintf("kiri kelas %d, kanan kelas %d", r.TingkatKiri, r.TingkatKanan)
}

// maksBelumTampil membatasi tabel "belum punya kursi" agar halaman tetap ringan.
const maksBelumTampil = 100

var pesanRuangMap = map[string]string{
	"ruang-dibuat":  "Ruang ditambahkan.",
	"ruang-diubah":  "Ruang diperbarui.",
	"ruang-dihapus": "Ruang dihapus. Siswa di dalamnya perlu diberi kursi lagi.",
	"kursi-pindah":  "Kursi siswa diperbarui.",
	"kursi-lepas":   "Kursi dikosongkan.",
	"kursi-kosong":  "Semua kursi dikosongkan.",
	"sisi-diatur":   "Aturan sisi semua ruang diperbarui. Siswa yang sudah duduk tidak dipindah; periksa tanda tidak sesuai di denah.",
}

var galatRuangMap = map[string]string{
	"kursi-terisi":   "Kursi itu sudah ditempati. Siswa yang belum punya kursi hanya bisa diberi kursi kosong.",
	"kursi-luar":     "Nomor kursi di luar ruang tujuan. Periksa jumlah bangku ruang itu.",
	"siswa-nonaktif": "Siswa nonaktif tidak bisa diberi kursi.",
	"tidak-ada":      "Siswa atau ruang tujuan tidak ditemukan. Muat ulang halaman lalu coba lagi.",
	"kursi-sisi":     "Kursi itu untuk jenjang lain menurut aturan sisi ruang. Pilih kursi di sisi jenjang siswa.",
	"isi-sisi":       "Ruang itu tidak punya sisi untuk jenjang kelas ini. Pilih ruang lain atau ubah aturan sisi ruangnya.",
	"isi-gagal":      "Ada kursi yang baru saja diisi orang lain. Muat ulang halaman lalu coba lagi.",
	"isi-penuh":      "Tidak ada kursi kosong yang cocok untuk kelas ini di ruang itu. Pilih ruang lain.",
}

type barisRuang struct {
	master.Ruang
	Nomor int
}

type dataRuang struct {
	Layout
	Daftar      []barisRuang
	Ringkas     master.RingkasanRuang
	BelumTampil []master.SiswaKursi
	BelumLebih  int
	// Saringan kelas daftar "Belum punya kursi" untuk penempatan manual per rombel.
	KelasBelum    []kelasBelum
	SaringKelas   string
	SaringSelesai string
	// G-151: peta kursi untuk dialog, pilihan ruang untuk isi per kelas.
	Peta          string
	PilihanIsi    []pilihanIsiRuang
	SaringID      uint64
	DialogSisi    bool
	KurangKursi   int
	PesanSukses   string
	PesanGalat    string
	GalatTempat   string
	DialogTempat  bool
	GalatKosong   string
	DialogKosong  bool
	SudahAdaKursi bool

	DialogFormBuka bool
	FormTambah     bool
	FormAction     string
	FormNama       string
	FormBangku     string
	FormKiri       int
	FormKanan      int
	GalatSisi      string
	GalatNama      string
	GalatBangku    string
	GalatUmum      string

	DialogHapusBuka bool
	HapusID         uint64
	HapusNama       string
	HapusTerisi     int

	PilihanRuang []master.Ruang
	Kembali      string
}

type bangkuDenah struct {
	master.Bangku
	NomorKiri, NomorKanan int
	WajibKiri, WajibKanan int // jenjang wajib tiap sisi (0 = bebas, G-151)
}

// kelasBelumDenah mengelompokkan siswa tanpa kursi per kelas untuk dialog "Isi kursi".
type kelasBelumDenah struct {
	Nama    string
	Tingkat int
	Siswa   []master.SiswaKursi
}

type pesertaRuang struct {
	master.SiswaKursi
	Posisi string
}

type dataDenah struct {
	Layout
	Peta         string
	Belum        []kelasBelumDenah
	Denah        master.Denah
	Bangku       []bangkuDenah
	Isi          []pesertaRuang
	PilihanRuang []master.Ruang
	Sejenjang    int
	PesanSukses  string
	PesanGalat   string
	Kop          string
	Kembali      string
	SaringKelas  string
}

func validasiFormRuang(namaRaw, bangkuRaw string) (string, int, string, string) {
	nama := strings.TrimSpace(namaRaw)
	var galatNama, galatBangku string
	if n := utf8.RuneCountInString(nama); n < 1 || n > master.MaksRuneNamaRuang {
		galatNama = fmt.Sprintf("Nama ruang wajib diisi, maksimal %d karakter.", master.MaksRuneNamaRuang)
	}
	bangku, err := strconv.Atoi(strings.TrimSpace(bangkuRaw))
	if err != nil || bangku < 1 || bangku > master.MaksBangkuRuang {
		galatBangku = fmt.Sprintf("Isi jumlah bangku 1 sampai %d. Satu bangku untuk dua siswa.", master.MaksBangkuRuang)
	}
	return nama, bangku, galatNama, galatBangku
}

// validasiSisiForm membaca pilihan sisi ("" = bebas). Galat bila hanya satu sisi diisi atau sama.
func validasiSisiForm(kiriRaw, kananRaw string) (int, int, string) {
	baca := func(raw string) (int, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return 0, true
		}
		t, err := strconv.Atoi(raw)
		return t, err == nil && t >= master.TingkatMin && t <= master.TingkatMaks
	}
	kiri, ok1 := baca(kiriRaw)
	kanan, ok2 := baca(kananRaw)
	switch {
	case !ok1 || !ok2:
		return 0, 0, "Pilih kelas 7, 8, atau 9 untuk tiap sisi."
	case (kiri == 0) != (kanan == 0):
		return kiri, kanan, "Isi kedua sisi, atau biarkan keduanya Bebas."
	case kiri != 0 && kiri == kanan:
		return kiri, kanan, "Sisi kiri dan kanan harus jenjang berbeda agar teman sebangku beda jenjang."
	}
	return kiri, kanan, ""
}

func logGalat(d Deps, pesan string, args ...any) {
	if d.Log != nil {
		d.Log.Error(pesan, args...)
	}
}

func renderHalamanRuang(w http.ResponseWriter, r *http.Request, d Deps, status int, pelaku auth.Pelaku, data dataRuang) {
	ctx := r.Context()
	daftar, err := d.Ruang.DaftarRuang(ctx)
	if err != nil {
		logGalat(d, "daftar ruang", "err", err)
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return
	}
	ring, err := d.Ruang.Ringkasan(ctx)
	if err != nil {
		logGalat(d, "ringkasan ruang", "err", err)
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return
	}
	data.Daftar = make([]barisRuang, len(daftar))
	for i, ru := range daftar {
		data.Daftar[i] = barisRuang{Ruang: ru, Nomor: i + 1}
	}
	data.PilihanRuang = daftar
	data.Ringkas = ring
	belum := ring.Belum
	for _, s := range ring.Belum {
		if n := len(data.KelasBelum); n > 0 && data.KelasBelum[n-1].Nama == s.Kelas {
			data.KelasBelum[n-1].Jumlah++
		} else {
			data.KelasBelum = append(data.KelasBelum, kelasBelum{Nama: s.Kelas, Jumlah: 1})
		}
	}
	if data.SaringKelas != "" {
		var pilih []master.SiswaKursi
		for _, s := range ring.Belum {
			if s.Kelas == data.SaringKelas {
				pilih = append(pilih, s)
			}
		}
		if len(pilih) > 0 {
			belum = pilih
		} else {
			data.SaringSelesai, data.SaringKelas = data.SaringKelas, ""
		}
	}
	peta, err := d.Ruang.PetaKursi(ctx)
	if err != nil {
		logGalat(d, "peta kursi", "err", err)
		d.Renderer.Galat(w, http.StatusInternalServerError)
		return
	}
	data.Peta = susunPeta(daftar, peta)
	if data.SaringKelas != "" && len(belum) > 0 {
		data.SaringID = belum[0].KelasID
		for _, ru := range daftar {
			n := kursiKosongUntuk(ru, peta[ru.ID], belum[0].Tingkat)
			if ru.Bersisi() && ru.TingkatKiri != belum[0].Tingkat && ru.TingkatKanan != belum[0].Tingkat {
				continue
			}
			data.PilihanIsi = append(data.PilihanIsi, pilihanIsiRuang{ID: ru.ID, Kosong: n,
				Label: fmt.Sprintf("%s · %s · %d kursi kosong", ru.Nama, labelSisi(ru), n)})
		}
	}
	data.BelumTampil = belum
	if len(belum) > maksBelumTampil {
		data.BelumTampil = belum[:maksBelumTampil]
		data.BelumLebih = len(belum) - maksBelumTampil
	}
	if ring.SiswaAktif > ring.Kursi {
		data.KurangKursi = ring.SiswaAktif - ring.Kursi
	}
	data.SudahAdaKursi = ring.Ditempatkan > 0
	data.Kembali = "/admin/ruang"
	data.Layout = Layout{Judul: "Ruang ujian", Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/ruang"),
		Remah: remahStaf("/admin", Remah{Label: "Ruang ujian"})}
	w.Header().Set("Cache-Control", "no-store")
	if err := d.Renderer.Render(w, status, "ruang", data); err != nil {
		logGalat(d, "render ruang", "err", err)
	}
}

// kelasBelum adalah satu pilihan saringan: nama kelas dan jumlah siswanya yang belum punya kursi.
type kelasBelum struct {
	Nama   string
	Jumlah int
}

// saringKelasSah membatasi nilai saringan kelas dari URL atau form.
func saringKelasSah(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || utf8.RuneCountInString(raw) > master.MaksRuneNamaKelas {
		return ""
	}
	return raw
}

// pesanPenempatan membaca kode "ditempatkan.<siswa>.<sejenjang>". Hitungan ikut di
// parameter pesan agar dibersihkan dari URL bersama pesannya (admin-dasar.js).
func pesanPenempatan(kode string) string {
	bagian := strings.Split(kode, ".")
	if len(bagian) != 3 || bagian[0] != "ditempatkan" {
		return ""
	}
	n, err := strconv.Atoi(bagian[1])
	if err != nil || n < 0 {
		return ""
	}
	pesan := fmt.Sprintf("%d siswa ditempatkan.", n)
	if sj, _ := strconv.Atoi(bagian[2]); sj > 0 {
		pesan += fmt.Sprintf(" %d bangku terpaksa berisi dua siswa satu jenjang karena kursi kurang.", sj)
	}
	return pesan
}

func tanganiRuangDaftar(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		q := r.URL.Query()
		data := dataRuang{PesanSukses: pesanRuangMap[q.Get("pesan")], PesanGalat: galatRuangMap[q.Get("galat")], FormBangku: "20",
			SaringKelas: saringKelasSah(q.Get("kelas"))}
		if p := pesanPenempatan(q.Get("pesan")); p != "" {
			data.PesanSukses = p
		}
		if p := pesanIsiKelas(q.Get("pesan")); p != "" {
			data.PesanSukses = p
		}
		renderHalamanRuang(w, r, d, http.StatusOK, pelaku, data)
	}
}

func tanganiRuangSimpan(d Deps, tambah bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		var id uint64
		action := "/admin/ruang"
		if !tambah {
			var sah bool
			if id, sah = parseIDKelas(r.PathValue("id")); !sah {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
			action = fmt.Sprintf("/admin/ruang/%d", id)
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		namaRaw, bangkuRaw := r.PostFormValue("nama"), r.PostFormValue("bangku")
		ulang := dataRuang{DialogFormBuka: true, FormTambah: tambah, FormAction: action, FormNama: namaRaw, FormBangku: bangkuRaw}
		nama, bangku, galatNama, galatBangku := validasiFormRuang(namaRaw, bangkuRaw)
		kiri, kanan, galatSisi := validasiSisiForm(r.PostFormValue("kiri"), r.PostFormValue("kanan"))
		ulang.FormKiri, ulang.FormKanan = kiri, kanan
		if galatNama != "" || galatBangku != "" || galatSisi != "" {
			ulang.GalatNama, ulang.GalatBangku, ulang.GalatSisi = galatNama, galatBangku, galatSisi
			renderHalamanRuang(w, r, d, http.StatusBadRequest, pelaku, ulang)
			return
		}
		var err error
		pesan := "ruang-dibuat"
		if tambah {
			_, err = d.Ruang.BuatRuang(r.Context(), pelaku.ID, nama, bangku, kiri, kanan)
		} else {
			pesan = "ruang-diubah"
			_, err = d.Ruang.UbahRuang(r.Context(), pelaku.ID, id, nama, bangku, kiri, kanan)
		}
		switch {
		case err == nil:
			http.Redirect(w, r, "/admin/ruang?pesan="+pesan, http.StatusSeeOther)
		case errors.Is(err, master.ErrRuangTidakAda):
			d.Renderer.Galat(w, http.StatusNotFound)
		case errors.Is(err, master.ErrNamaRuangDipakai):
			ulang.GalatNama = "Nama ruang ini sudah dipakai."
			renderHalamanRuang(w, r, d, http.StatusConflict, pelaku, ulang)
		case errors.Is(err, master.ErrRuangTerisi):
			ulang.GalatBangku = "Kursi di bangku yang akan dihapus masih ditempati siswa. Pindahkan siswanya atau jalankan penempatan ulang dulu."
			renderHalamanRuang(w, r, d, http.StatusConflict, pelaku, ulang)
		case errors.Is(err, master.ErrInputSisi):
			ulang.GalatSisi = "Sisi kiri dan kanan harus jenjang berbeda, atau keduanya Bebas."
			renderHalamanRuang(w, r, d, http.StatusBadRequest, pelaku, ulang)
		case errors.Is(err, master.ErrInputRuang):
			ulang.GalatUmum = "Data ruang tidak sah. Periksa kembali isian Anda."
			renderHalamanRuang(w, r, d, http.StatusBadRequest, pelaku, ulang)
		default:
			logGalat(d, "simpan ruang", "id", id, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
	}
}

func tanganiRuangHapus(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, sah := parseIDKelas(r.PathValue("id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		err := d.Ruang.HapusRuang(r.Context(), pelaku.ID, id)
		switch {
		case err == nil:
			http.Redirect(w, r, "/admin/ruang?pesan=ruang-dihapus", http.StatusSeeOther)
		case errors.Is(err, master.ErrRuangTidakAda):
			d.Renderer.Galat(w, http.StatusNotFound)
		default:
			logGalat(d, "hapus ruang", "id", id, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
	}
}

func tanganiRuangTempatkan(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		hasil, err := d.Ruang.TempatkanOtomatis(r.Context(), pelaku.ID)
		switch {
		case err == nil:
			http.Redirect(w, r, fmt.Sprintf("/admin/ruang?pesan=ditempatkan.%d.%d", hasil.Siswa, hasil.Sejenjang), http.StatusSeeOther)
		case errors.Is(err, master.ErrKapasitasRuang):
			renderHalamanRuang(w, r, d, http.StatusConflict, pelaku, dataRuang{DialogTempat: true,
				GalatTempat: "Kursi tidak cukup untuk semua siswa aktif, atau sisi untuk salah satu jenjang kurang. Lihat ringkasan per jenjang, lalu tambah ruang, ubah aturan sisi, atau tekan Atur sisi otomatis."})
		case errors.Is(err, master.ErrPenempatanSaatUjian):
			renderHalamanRuang(w, r, d, http.StatusConflict, pelaku, dataRuang{DialogTempat: true,
				GalatTempat: "Masih ada siswa yang sedang mengerjakan ujian. Tunggu semua sesi selesai agar daftar ruang pengawas tidak berubah di tengah ujian."})
		default:
			logGalat(d, "tempatkan siswa", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
		}
	}
}

// kembaliRuang hanya menerima path halaman ruang agar redirect tidak bisa dibelokkan.
func kembaliRuang(raw string) string {
	if raw == "/admin/ruang" {
		return raw
	}
	if rest, ok := strings.CutPrefix(raw, "/admin/ruang/"); ok {
		if _, sah := parseIDKelas(rest); sah {
			return raw
		}
	}
	return "/admin/ruang"
}

func tanganiRuangPindah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		kembali := kembaliRuang(r.PostFormValue("kembali"))
		saring := ""
		if k := saringKelasSah(r.PostFormValue("saring_kelas")); k != "" && kembali == "/admin/ruang" {
			saring = "&kelas=" + url.QueryEscape(k)
		}
		siswaID, sahS := parseIDKelas(r.PostFormValue("siswa_id"))
		ruangID, sahR := parseIDKelas(r.PostFormValue("ruang_id"))
		kursi, errK := strconv.Atoi(strings.TrimSpace(r.PostFormValue("kursi")))
		if !sahS || !sahR || errK != nil {
			http.Redirect(w, r, kembali+"?galat=kursi-luar"+saring, http.StatusSeeOther)
			return
		}
		err := d.Ruang.PindahKursi(r.Context(), pelaku.ID, siswaID, ruangID, kursi)
		kode := ""
		switch {
		case err == nil:
			http.Redirect(w, r, kembali+"?pesan=kursi-pindah"+saring, http.StatusSeeOther)
			return
		case errors.Is(err, master.ErrKursiTerisi):
			kode = "kursi-terisi"
		case errors.Is(err, master.ErrKursiTidakSah):
			kode = "kursi-luar"
		case errors.Is(err, master.ErrKursiSalahSisi):
			kode = "kursi-sisi"
		case errors.Is(err, master.ErrSiswaTidakAktifUji):
			kode = "siswa-nonaktif"
		case errors.Is(err, master.ErrSiswaTidakAda), errors.Is(err, master.ErrRuangTidakAda):
			kode = "tidak-ada"
		default:
			logGalat(d, "pindah kursi", "siswa", siswaID, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, kembali+"?galat="+kode+saring, http.StatusSeeOther)
	}
}

func tanganiRuangDenah(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, sah := parseIDKelas(r.PathValue("id"))
		if !sah {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		denah, err := d.Ruang.DenahRuang(r.Context(), id)
		if errors.Is(err, master.ErrRuangTidakAda) {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		if err != nil {
			logGalat(d, "denah ruang", "id", id, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		pilihan, err := d.Ruang.DaftarRuang(r.Context())
		if err != nil {
			logGalat(d, "pilihan ruang", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		q := r.URL.Query()
		data := dataDenah{Denah: denah, PilihanRuang: pilihan, PesanSukses: pesanRuangMap[q.Get("pesan")], PesanGalat: galatRuangMap[q.Get("galat")],
			Kembali: fmt.Sprintf("/admin/ruang/%d", id)}
		peta, err := d.Ruang.PetaKursi(r.Context())
		if err != nil {
			logGalat(d, "peta kursi", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		data.Peta = susunPeta(pilihan, peta)
		ring, err := d.Ruang.Ringkasan(r.Context())
		if err != nil {
			logGalat(d, "ringkasan ruang", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		for _, s := range ring.Belum {
			if n := len(data.Belum); n > 0 && data.Belum[n-1].Nama == s.Kelas {
				data.Belum[n-1].Siswa = append(data.Belum[n-1].Siswa, s)
			} else {
				data.Belum = append(data.Belum, kelasBelumDenah{Nama: s.Kelas, Tingkat: s.Tingkat, Siswa: []master.SiswaKursi{s}})
			}
		}
		for _, b := range denah.Bangku {
			kiri, kanan := 2*b.Nomor-1, 2*b.Nomor
			data.Bangku = append(data.Bangku, bangkuDenah{Bangku: b, NomorKiri: kiri, NomorKanan: kanan,
				WajibKiri: denah.Ruang.TingkatKursi(kiri), WajibKanan: denah.Ruang.TingkatKursi(kanan)})
			if b.Kiri != nil {
				data.Isi = append(data.Isi, pesertaRuang{SiswaKursi: *b.Kiri, Posisi: fmt.Sprintf("Bangku %d kiri", b.Nomor)})
			}
			if b.Kanan != nil {
				data.Isi = append(data.Isi, pesertaRuang{SiswaKursi: *b.Kanan, Posisi: fmt.Sprintf("Bangku %d kanan", b.Nomor)})
			}
			if b.Sejenjang {
				data.Sejenjang++
			}
		}
		if d.Sekolah != nil {
			data.Kop = d.Sekolah.Ambil().KopLaporan
		}
		data.Layout = Layout{Judul: denah.Ruang.Nama, Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, "/admin/ruang"),
			Remah: remahStaf("/admin", Remah{Label: "Ruang ujian", Href: "/admin/ruang"}, Remah{Label: denah.Ruang.Nama})}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "ruang-denah", data); err != nil {
			logGalat(d, "render denah", "err", err)
		}
	}
}

// tanganiRuangAturSisi mengisi aturan sisi semua ruang sesuai jumlah siswa per jenjang (G-151).
func tanganiRuangAturSisi(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if _, err := d.Ruang.AturSisiOtomatis(r.Context(), pelaku.ID); err != nil {
			logGalat(d, "atur sisi ruang", "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/admin/ruang?pesan=sisi-diatur", http.StatusSeeOther)
	}
}

// pesanIsiKelas membaca kode "isi.<ditempatkan>.<sisa>" dari redirect isi kelas.
func pesanIsiKelas(kode string) string {
	bagian := strings.Split(kode, ".")
	if len(bagian) != 3 || bagian[0] != "isi" {
		return ""
	}
	n, err1 := strconv.Atoi(bagian[1])
	sisa, err2 := strconv.Atoi(bagian[2])
	if err1 != nil || err2 != nil || n < 0 || sisa < 0 {
		return ""
	}
	if n == 0 {
		return ""
	}
	pesan := fmt.Sprintf("%d siswa diberi kursi.", n)
	if sisa > 0 {
		pesan += fmt.Sprintf(" %d siswa kelas ini belum kebagian; pilih ruang lain untuk sisanya.", sisa)
	}
	return pesan
}

// tanganiRuangIsiKelas memberi kursi kosong satu ruang kepada siswa satu kelas (G-151).
func tanganiRuangIsiKelas(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		saring := ""
		if k := saringKelasSah(r.PostFormValue("saring_kelas")); k != "" {
			saring = "&kelas=" + url.QueryEscape(k)
		}
		kelasID, sahK := parseIDKelas(r.PostFormValue("kelas_id"))
		ruangID, sahR := parseIDKelas(r.PostFormValue("ruang_id"))
		if !sahK || !sahR {
			http.Redirect(w, r, "/admin/ruang?galat=tidak-ada"+saring, http.StatusSeeOther)
			return
		}
		hasil, err := d.Ruang.IsiKelasKeRuang(r.Context(), pelaku.ID, kelasID, ruangID, r.PostFormValue("sisi"))
		kode := ""
		switch {
		case err == nil && hasil.Ditempatkan == 0:
			kode = "isi-penuh"
		case err == nil:
			http.Redirect(w, r, fmt.Sprintf("/admin/ruang?pesan=isi.%d.%d%s", hasil.Ditempatkan, hasil.Sisa, saring), http.StatusSeeOther)
			return
		case errors.Is(err, master.ErrKursiSalahSisi):
			kode = "isi-sisi"
		case errors.Is(err, master.ErrKursiTerisi):
			kode = "isi-gagal"
		case errors.Is(err, master.ErrRuangTidakAda), errors.Is(err, master.ErrKelasTidakAda), errors.Is(err, master.ErrInputSisi):
			kode = "tidak-ada"
		default:
			logGalat(d, "isi kelas ke ruang", "kelas", kelasID, "ruang", ruangID, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/admin/ruang?galat="+kode+saring, http.StatusSeeOther)
	}
}
