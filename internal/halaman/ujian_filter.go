package halaman

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/ujian"
)

// filterUjian adalah saringan daftar ujian dari query string (dasar: jadwal Mulai
// dalam zona Jakarta, kelas peserta, rentang durasi, dan status).
type filterUjian struct {
	Dari, Sampai string // yyyy-mm-dd, "" = tanpa batas
	KelasID      uint64
	Durasi       string // "" | "pendek" | "sedang" | "panjang" | "sangat-panjang"
	Status       string // "" | "belum" | "berlangsung" | "selesai"
	MapelID      uint64 // 0 = semua mapel
	galat        string
	dari, sampai time.Time
}

var opsiDurasiUjian = []struct{ Nilai, Label string }{
	{"pendek", "Sampai 30 menit"},
	{"sedang", "31-60 menit"},
	{"panjang", "61-120 menit"},
	{"sangat-panjang", "Lebih dari 120 menit"},
}

var opsiStatusUjian = []struct{ Nilai, Label string }{
	{"belum", "Belum mulai"},
	{"berlangsung", "Berlangsung"},
	{"selesai", "Selesai"},
}

func parseFilterUjian(q url.Values) filterUjian {
	f := filterUjian{Durasi: q.Get("durasi"), Status: q.Get("status")}
	f.KelasID, _ = strconv.ParseUint(q.Get("kelas_filter"), 10, 64)
	f.MapelID, _ = strconv.ParseUint(q.Get("mapel_filter"), 10, 64)
	tgl := func(nama string) (string, time.Time) {
		v := strings.TrimSpace(q.Get(nama))
		if v == "" {
			return "", time.Time{}
		}
		t, err := time.ParseInLocation("2006-01-02", v, zonaJakarta)
		if err != nil {
			f.galat = "Tanggal harus berformat tahun-bulan-hari."
			return "", time.Time{}
		}
		return v, t
	}
	f.Dari, f.dari = tgl("dari")
	f.Sampai, f.sampai = tgl("sampai")
	if !f.dari.IsZero() && !f.sampai.IsZero() && f.sampai.Before(f.dari) {
		f.galat = "Tanggal akhir tidak boleh sebelum tanggal awal."
		f.Dari, f.Sampai, f.dari, f.sampai = "", "", time.Time{}, time.Time{}
	}
	ok := false
	for _, o := range opsiDurasiUjian {
		ok = ok || o.Nilai == f.Durasi
	}
	if !ok {
		f.Durasi = ""
	}
	ok = false
	for _, o := range opsiStatusUjian {
		ok = ok || o.Nilai == f.Status
	}
	if !ok {
		f.Status = ""
	}
	return f
}

func (f filterUjian) aktif() bool {
	return f.Dari != "" || f.Sampai != "" || f.KelasID != 0 || f.MapelID != 0 || f.Durasi != "" || f.Status != ""
}

func (f filterUjian) cocok(u ujian.Ujian, kelasIDs []uint64, status string) bool {
	if !f.dari.IsZero() && u.Mulai.In(zonaJakarta).Before(f.dari) {
		return false
	}
	if !f.sampai.IsZero() && !u.Mulai.In(zonaJakarta).Before(f.sampai.AddDate(0, 0, 1)) {
		return false
	}
	if f.MapelID != 0 && u.MapelID != f.MapelID {
		return false
	}
	if f.KelasID != 0 {
		ada := false
		for _, id := range kelasIDs {
			ada = ada || id == f.KelasID
		}
		if !ada {
			return false
		}
	}
	m := u.DurasiMenit
	switch f.Durasi {
	case "pendek":
		if m > 30 {
			return false
		}
	case "sedang":
		if m < 31 || m > 60 {
			return false
		}
	case "panjang":
		if m < 61 || m > 120 {
			return false
		}
	case "sangat-panjang":
		if m <= 120 {
			return false
		}
	}
	switch f.Status {
	case "belum":
		return status == "Belum mulai"
	case "berlangsung":
		return status == "Berlangsung"
	case "selesai":
		return status == "Selesai"
	}
	return true
}

func jumlahFilterUjianLanjutan(f filterUjian) int {
	n := 0
	if f.KelasID != 0 {
		n++
	}
	if f.Durasi != "" {
		n++
	}
	if f.Dari != "" {
		n++
	}
	if f.Sampai != "" {
		n++
	}
	return n
}
