package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/laporan"
)

var zonaLog = time.FixedZone("WIB", 7*3600)

type selLog struct {
	Waktu     string
	Tanggal   string
	Jam       string
	Pelaku    string
	Aksi      string // label Indonesia, huruf awal besar
	KodeAksi  string
	KelasAksi string // warna badge menurut bobot aksi
	Objek     string
	IP        string
	Ringkasan string
}

type opsiKelompok struct {
	Nilai string
	Label string
}

type dataLog struct {
	Layout
	DaftarPelaku   []laporan.OpsiPelaku
	Kelompok       []opsiKelompok
	Filter         laporan.FilterLog
	AdaFilter      bool
	FilterLanjutan int
	Galat          string
	Baris          []selLog
	Ringkasan      []selRingkasLog
	URLSemua       string
	TotalSemua     int
	Total          int
	MulaiNomor     int
	AkhirNomor     int
	JumlahHalaman  int
	AdaSebelumnya  bool
	AdaBerikutnya  bool
	URLSebelumnya  string
	URLBerikutnya  string
	DaftarHalaman  []tautanHalaman
}

type selRingkasLog struct {
	Label, Href, Ikon, Kat string
	Jumlah, Persen         int
	Aktif                  bool
}

var labelKelompokLog = map[string]string{
	"ujian": "Ujian", "soal": "Soal", "siswa": "Siswa", "guru": "Guru", "kelas": "Kelas", "mapel": "Mapel",
	"sesi": "Sesi ujian", "nilai": "Nilai", "pengaturan": "Pengaturan", "pengguna": "Akun", "admin": "Admin",
	"login": "Masuk", "logout": "Keluar",
}

// ikonKatKelompok memilih ikon dan warna kategori kartu ringkasan per kelompok aksi.
func ikonKatKelompok(k string) (ikon, kat string) {
	switch k {
	case "ujian":
		return "i-file-text", "kat-ujian"
	case "soal":
		return "i-pen-line", "kat-soal"
	case "siswa":
		return "i-users", "kat-siswa"
	case "nilai":
		return "i-chart-column", "kat-nilai"
	case "sesi":
		return "i-monitor-check", "kat-ujian"
	case "guru":
		return "i-graduation-cap", "kat-essay"
	case "kelas":
		return "i-school", "kat-siswa"
	case "mapel":
		return "i-book-open", "kat-soal"
	case "pengaturan":
		return "i-settings", "kat-pelanggaran"
	case "pengguna":
		return "i-id-card", "kat-essay"
	case "admin":
		return "i-shield-alert", "kat-peringatan"
	case "login":
		return "i-lock", "kat-peringatan"
	case "logout":
		return "i-log-out", "kat-ujian"
	}
	return "i-history", "kat-ujian"
}

// kelasBadgeAksi memberi warna badge: gagal/terkunci = bahaya, hapus = peringatan, masuk/keluar = netral.
func kelasBadgeAksi(aksi string) string {
	switch {
	case aksi == "login.gagal" || aksi == "login.terkunci":
		return "st-terkunci"
	case strings.HasSuffix(aksi, ".hapus") || strings.HasSuffix(aksi, ".reset_pin") || strings.HasSuffix(aksi, ".reset_sandi") || aksi == "sesi.paksa_selesai":
		return "st-menunggu"
	case strings.HasPrefix(aksi, "login.") || aksi == "logout":
		return "st-netral"
	}
	return "st-berlangsung"
}

// batasKartuKelompok adalah jumlah kartu kelompok yang ditampilkan; sisanya lewat pilihan "Jenis aksi".
const batasKartuKelompok = 4

func urlLog(f laporan.FilterLog, hal int) string {
	q := url.Values{}
	if f.PenggunaID != 0 {
		q.Set("pelaku", strconv.FormatUint(f.PenggunaID, 10))
	}
	if f.Kelompok != "" {
		q.Set("kelompok", f.Kelompok)
	}
	if f.Dari != "" {
		q.Set("dari", f.Dari)
	}
	if f.Sampai != "" {
		q.Set("sampai", f.Sampai)
	}
	if hal > 1 {
		q.Set("hal", strconv.Itoa(hal))
	}
	if len(q) == 0 {
		return "/admin/log"
	}
	return "/admin/log?" + q.Encode()
}

func hurufAwalBesar(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func susunBarisLog(b laporan.BarisLog) selLog {
	pelaku := b.NamaPengguna
	switch {
	case pelaku != "":
	case b.PenggunaID != 0:
		pelaku = "Pengguna dihapus"
	case b.Objek == "siswa" && b.ObjekID != 0:
		pelaku = "Siswa #" + strconv.FormatUint(b.ObjekID, 10)
	default:
		pelaku = "Tidak dikenal"
	}
	waktu := waktuLog(b.Waktu)
	tgl, jam, _ := strings.Cut(waktu, ", ")
	return selLog{
		Waktu: waktu, Tanggal: tgl, Jam: jam, Pelaku: pelaku,
		Aksi: hurufAwalBesar(laporan.LabelAksi(b.Aksi)), KodeAksi: b.Aksi, KelasAksi: kelasBadgeAksi(b.Aksi),
		Objek: objekLog(b.Objek, b.ObjekID), IP: b.IP, Ringkasan: ringkasanLog(b.Ringkasan),
	}
}

var singkatBulan = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// waktuLog memformat waktu log ke WIB seperti "10 Des 2026, 21.05".
func waktuLog(t time.Time) string {
	w := t.In(zonaLog)
	return fmt.Sprintf("%d %s %d, %02d.%02d", w.Day(), singkatBulan[w.Month()-1], w.Year(), w.Hour(), w.Minute())
}

// objekLog memformat objek log menjadi "Ujian #3" (tanpa nomor bila ObjekID 0).
func objekLog(objek string, id uint64) string {
	if objek == "" {
		return "–"
	}
	s := hurufAwalBesar(objek)
	if id != 0 {
		s += " #" + strconv.FormatUint(id, 10)
	}
	return s
}

var (
	polaKunciLog  = regexp.MustCompile(`(?:^|, )([a-z][a-z0-9_]*): `)
	labelKunciLog = map[string]string{
		"nis": "NIS", "nama_sekolah": "Nama sekolah", "panjang_kop": "Panjang kop", "warna_dasar": "Warna dasar",
		"dikosongkan": "Dikosongkan",
	}
)

// ringkasanLog mengubah ringkasan mentah "kunci: nilai, kunci2: nilai2" menjadi teks terbaca:
// kunci diberi label, boolean menjadi Ya/Tidak, dan rujukan *_id menjadi "Kelas #3" di akhir.
// Teks yang tidak berpola dikembalikan apa adanya. Escape HTML tetap tugas template.
func ringkasanLog(mentah string) string {
	idx := polaKunciLog.FindAllStringSubmatchIndex(mentah, -1)
	if len(idx) == 0 || idx[0][0] != 0 {
		return mentah
	}
	var biasa, rujukan []string
	for i, m := range idx {
		kunci := mentah[m[2]:m[3]]
		akhir := len(mentah)
		if i+1 < len(idx) {
			akhir = idx[i+1][0]
		}
		nilai := mentah[m[1]:akhir]
		if strings.HasSuffix(kunci, "_id") && len(kunci) > 3 {
			rujukan = append(rujukan, hurufAwalBesar(strings.TrimSuffix(kunci, "_id"))+" #"+nilai)
			continue
		}
		switch nilai {
		case "true":
			nilai = "Ya"
		case "false":
			nilai = "Tidak"
		}
		label, ada := labelKunciLog[kunci]
		if !ada {
			label = hurufAwalBesar(strings.ReplaceAll(kunci, "_", " "))
		}
		biasa = append(biasa, label+": "+nilai)
	}
	return strings.Join(append(biasa, rujukan...), " · ")
}

func tanganiLog(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if d.LogAktivitas == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		f := laporan.FilterLog{
			Kelompok: strings.TrimSpace(q.Get("kelompok")),
			Dari:     strings.TrimSpace(q.Get("dari")),
			Sampai:   strings.TrimSpace(q.Get("sampai")),
		}
		f.PenggunaID, _ = strconv.ParseUint(q.Get("pelaku"), 10, 64)
		f.Halaman, _ = strconv.Atoi(q.Get("hal"))

		data := dataLog{Filter: f}
		status := http.StatusOK
		hasil, err := d.LogAktivitas.DaftarLog(r.Context(), pelaku, f)
		switch {
		case errors.Is(err, galat.ErrTidakValid):
			status = http.StatusBadRequest
			data.Galat = "Filter tidak valid. Periksa kelompok aksi dan rentang tanggal."
			data.Filter = laporan.FilterLog{}
		case err != nil:
			jawabGalatEssay(w, d, err, "muat log aktivitas")
			return
		}
		opsi, err := d.LogAktivitas.PelakuLog(r.Context(), pelaku)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat pelaku log")
			return
		}
		data.DaftarPelaku = opsi
		for _, k := range laporan.KelompokLog() {
			data.Kelompok = append(data.Kelompok, opsiKelompok{Nilai: k, Label: labelKelompokLog[k]})
		}
		ringkas, err := d.LogAktivitas.RingkasanLog(r.Context(), pelaku, data.Filter)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat ringkasan log")
			return
		}
		saring := data.Filter
		saring.Kelompok = ""
		data.URLSemua = urlLog(saring, 1)
		for _, k := range ringkas {
			data.TotalSemua += k.Jumlah
		}
		for i, k := range ringkas {
			if i >= batasKartuKelompok && k.Kelompok != data.Filter.Kelompok {
				continue
			}
			ikon, kat := ikonKatKelompok(k.Kelompok)
			persen := 0
			if data.TotalSemua > 0 {
				persen = (k.Jumlah*100 + data.TotalSemua/2) / data.TotalSemua
			}
			kel := saring
			kel.Kelompok = k.Kelompok
			data.Ringkasan = append(data.Ringkasan, selRingkasLog{
				Label: labelKelompokLog[k.Kelompok], Jumlah: k.Jumlah, Persen: persen, Ikon: ikon, Kat: kat,
				Href: urlLog(kel, 1), Aktif: data.Filter.Kelompok == k.Kelompok,
			})
		}
		data.AdaFilter = data.Filter != (laporan.FilterLog{}) && (f.PenggunaID != 0 || f.Kelompok != "" || f.Dari != "" || f.Sampai != "")
		if f.Dari != "" {
			data.FilterLanjutan++
		}
		if f.Sampai != "" {
			data.FilterLanjutan++
		}
		data.Total = hasil.Total
		data.JumlahHalaman = hasil.JumlahHalaman
		for _, b := range hasil.Baris {
			data.Baris = append(data.Baris, susunBarisLog(b))
		}
		if hasil.Total > 0 {
			data.MulaiNomor = (hasil.Halaman-1)*laporan.UkuranHalamanLog + 1
			data.AkhirNomor = data.MulaiNomor + len(hasil.Baris) - 1
		}
		fh := data.Filter
		if hasil.Halaman > 1 {
			data.AdaSebelumnya = true
			data.URLSebelumnya = urlLog(fh, hasil.Halaman-1)
		}
		if hasil.Halaman < hasil.JumlahHalaman {
			data.AdaBerikutnya = true
			data.URLBerikutnya = urlLog(fh, hasil.Halaman+1)
		}
		awal := max(1, hasil.Halaman-2)
		akhir := min(hasil.JumlahHalaman, awal+4)
		awal = max(1, akhir-4)
		for i := awal; hasil.Total > 0 && i <= akhir; i++ {
			data.DaftarHalaman = append(data.DaftarHalaman, tautanHalaman{Nomor: i, Href: urlLog(fh, i), Aktif: i == hasil.Halaman})
		}
		data.Layout = Layout{
			Judul:  "Log aktivitas",
			Pelaku: pelaku,
			Menu:   MenuUntuk(pelaku.Peran, "/admin/log"),
			Remah:  remahStaf("/admin", Remah{Label: "Log aktivitas"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, status, "log", &data); err != nil && d.Log != nil {
			d.Log.Error("render log aktivitas", "err", err)
		}
	}
}
