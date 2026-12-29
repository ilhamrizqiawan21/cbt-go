package halaman

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
	BuatRuang(ctx context.Context, pelakuID uint64, nama string, bangku int) (master.Ruang, error)
	UbahRuang(ctx context.Context, pelakuID, id uint64, nama string, bangku int) (master.Ruang, error)
	HapusRuang(ctx context.Context, pelakuID, id uint64) error
	DenahRuang(ctx context.Context, id uint64) (master.Denah, error)
	Ringkasan(ctx context.Context) (master.RingkasanRuang, error)
	TempatkanOtomatis(ctx context.Context, pelakuID uint64) (master.HasilPenempatan, error)
	PindahKursi(ctx context.Context, pelakuID, siswaID, ruangID uint64, kursi int) error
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
}

var galatRuangMap = map[string]string{
	"kursi-terisi":   "Kursi itu sudah ditempati. Siswa yang belum punya kursi hanya bisa diberi kursi kosong.",
	"kursi-luar":     "Nomor kursi di luar ruang tujuan. Periksa jumlah bangku ruang itu.",
	"siswa-nonaktif": "Siswa nonaktif tidak bisa diberi kursi.",
	"tidak-ada":      "Siswa atau ruang tujuan tidak ditemukan. Muat ulang halaman lalu coba lagi.",
}

type barisRuang struct {
	master.Ruang
	Nomor int
}

type dataRuang struct {
	Layout
	Daftar        []barisRuang
	Ringkas       master.RingkasanRuang
	BelumTampil   []master.SiswaKursi
	BelumLebih    int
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
}

type pesertaRuang struct {
	master.SiswaKursi
	Posisi string
}

type dataDenah struct {
	Layout
	Denah        master.Denah
	Bangku       []bangkuDenah
	Isi          []pesertaRuang
	PilihanRuang []master.Ruang
	Sejenjang    int
	PesanSukses  string
	PesanGalat   string
	Kop          string
	Kembali      string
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
	data.BelumTampil = ring.Belum
	if len(ring.Belum) > maksBelumTampil {
		data.BelumTampil = ring.Belum[:maksBelumTampil]
		data.BelumLebih = len(ring.Belum) - maksBelumTampil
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
		data := dataRuang{PesanSukses: pesanRuangMap[q.Get("pesan")], PesanGalat: galatRuangMap[q.Get("galat")], FormBangku: "20"}
		if p := pesanPenempatan(q.Get("pesan")); p != "" {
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
		if galatNama != "" || galatBangku != "" {
			ulang.GalatNama, ulang.GalatBangku = galatNama, galatBangku
			renderHalamanRuang(w, r, d, http.StatusBadRequest, pelaku, ulang)
			return
		}
		var err error
		pesan := "ruang-dibuat"
		if tambah {
			_, err = d.Ruang.BuatRuang(r.Context(), pelaku.ID, nama, bangku)
		} else {
			pesan = "ruang-diubah"
			_, err = d.Ruang.UbahRuang(r.Context(), pelaku.ID, id, nama, bangku)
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
				GalatTempat: "Kursi tidak cukup untuk semua siswa aktif. Tambah ruang atau jumlah bangku, lalu ulangi."})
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
		siswaID, sahS := parseIDKelas(r.PostFormValue("siswa_id"))
		ruangID, sahR := parseIDKelas(r.PostFormValue("ruang_id"))
		kursi, errK := strconv.Atoi(strings.TrimSpace(r.PostFormValue("kursi")))
		if !sahS || !sahR || errK != nil {
			http.Redirect(w, r, kembali+"?galat=kursi-luar", http.StatusSeeOther)
			return
		}
		err := d.Ruang.PindahKursi(r.Context(), pelaku.ID, siswaID, ruangID, kursi)
		kode := ""
		switch {
		case err == nil:
			http.Redirect(w, r, kembali+"?pesan=kursi-pindah", http.StatusSeeOther)
			return
		case errors.Is(err, master.ErrKursiTerisi):
			kode = "kursi-terisi"
		case errors.Is(err, master.ErrKursiTidakSah):
			kode = "kursi-luar"
		case errors.Is(err, master.ErrSiswaTidakAktifUji):
			kode = "siswa-nonaktif"
		case errors.Is(err, master.ErrSiswaTidakAda), errors.Is(err, master.ErrRuangTidakAda):
			kode = "tidak-ada"
		default:
			logGalat(d, "pindah kursi", "siswa", siswaID, "err", err)
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, kembali+"?galat="+kode, http.StatusSeeOther)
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
		for _, b := range denah.Bangku {
			data.Bangku = append(data.Bangku, bangkuDenah{Bangku: b, NomorKiri: 2*b.Nomor - 1, NomorKanan: 2 * b.Nomor})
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
