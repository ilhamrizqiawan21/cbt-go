package halaman

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maksRuneCariTabel membatasi panjang kata kunci pencarian daftar CRUD.
const maksRuneCariTabel = 100

// spesKueri mendefinisikan parameter sah satu daftar. Semua nilai di luar daftar ditolak
// (G-098): kunci urut dan filter berasal dari daftar tertutup, bukan input mentah.
type spesKueri struct {
	Urut        []string            // kunci urut sah; elemen pertama = bawaan
	BawaanTurun bool                // arah bawaan kunci urut pertama
	Saring      map[string][]string // nama parameter -> nilai sah; nil = nilai apa saja (pemanggil memvalidasi)
}

// turunImplisit: arah bila parameter arah tidak ditulis. Kolom bawaan memakai BawaanTurun,
// kolom lain selalu naik.
func (s spesKueri) turunImplisit(kunci string) bool {
	return kunci == s.Urut[0] && s.BawaanTurun
}

// kueriTabel adalah parameter daftar yang sudah divalidasi: cari, urut, arah, halaman, filter.
type kueriTabel struct {
	Cari    string
	Urut    string
	Turun   bool
	Halaman int
	Saring  url.Values
	spes    spesKueri
}

// bacaKueri memvalidasi parameter query. Bila ada yang tidak sah, kueri bawaan dikembalikan
// beserta pesan galat (pemanggil menjawab 400 dan tetap menampilkan daftar).
func bacaKueri(q url.Values, s spesKueri) (kueriTabel, string) {
	bawaan := kueriTabel{Urut: s.Urut[0], Turun: s.BawaanTurun, Halaman: 1, Saring: url.Values{}, spes: s}
	k := bawaan

	if hal, err := strconv.Atoi(strings.TrimSpace(q.Get("hal"))); err == nil && hal > 1 {
		k.Halaman = hal
	}
	cari := strings.TrimSpace(q.Get("cari"))
	if utf8.RuneCountInString(cari) > maksRuneCariTabel {
		return bawaan, "Pencarian maksimal " + strconv.Itoa(maksRuneCariTabel) + " karakter."
	}
	k.Cari = cari

	if u := q.Get("urut"); u != "" {
		if !berisi(s.Urut, u) {
			return bawaan, "Kolom urut tidak dikenal."
		}
		k.Urut = u
	}
	k.Turun = s.turunImplisit(k.Urut)
	switch q.Get("arah") {
	case "":
	case "naik":
		k.Turun = false
	case "turun":
		k.Turun = true
	default:
		return bawaan, "Arah urut tidak dikenal."
	}

	for nama, sah := range s.Saring {
		nilai := strings.TrimSpace(q.Get(nama))
		if nilai == "" {
			continue
		}
		if sah != nil && !berisi(sah, nilai) {
			return bawaan, "Filter tidak dikenal."
		}
		k.Saring.Set(nama, nilai)
	}
	return k, ""
}

func berisi(daftar []string, nilai string) bool {
	for _, d := range daftar {
		if d == nilai {
			return true
		}
	}
	return false
}

// URL membangun tautan daftar dengan seluruh parameter dipertahankan. ubah menimpa parameter
// tertentu (nilai kosong = hapus). Nilai bawaan tidak ditulis agar URL tetap bersih.
func (k kueriTabel) URL(dasar string, ubah map[string]string) string {
	v := url.Values{}
	if k.Cari != "" {
		v.Set("cari", k.Cari)
	}
	if k.Urut != k.spes.Urut[0] {
		v.Set("urut", k.Urut)
	}
	if k.Turun != k.spes.turunImplisit(k.Urut) {
		v.Set("arah", arahTeks(k.Turun))
	}
	if k.Halaman > 1 {
		v.Set("hal", strconv.Itoa(k.Halaman))
	}
	for nama, nilai := range k.Saring {
		if len(nilai) > 0 {
			v.Set(nama, nilai[0])
		}
	}
	for nama, nilai := range ubah {
		if nilai == "" {
			v.Del(nama)
		} else {
			v.Set(nama, nilai)
		}
	}
	// Mengubah pencarian, filter, atau urut selalu kembali ke halaman 1 kecuali hal diberikan eksplisit.
	if _, eksplisit := ubah["hal"]; !eksplisit && len(ubah) > 0 {
		v.Del("hal")
	}
	if len(v) == 0 {
		return dasar
	}
	return dasar + "?" + v.Encode()
}

func arahTeks(turun bool) string {
	if turun {
		return "turun"
	}
	return "naik"
}

// kepalaUrut adalah satu header kolom yang bisa diurut.
type kepalaUrut struct {
	Label string
	Href  string
	Arah  string // nilai aria-sort: ascending, descending, none
}

// Kepala membuat header kolom: klik pertama mengurutkan naik, klik berikutnya membalik.
func (k kueriTabel) Kepala(dasar, kunci, label string) kepalaUrut {
	h := kepalaUrut{Label: label, Arah: "none"}
	turunBaru := false
	if k.Urut == kunci {
		h.Arah = "ascending"
		if k.Turun {
			h.Arah = "descending"
		}
		turunBaru = !k.Turun
	}
	// Klik pada kolom aktif membalik arah; kolom lain mulai dari naik. URL() menulis urut/arah
	// hanya bila berbeda dari bawaan, jadi cukup mengganti nilai pada salinan.
	hasil := k
	hasil.Urut, hasil.Turun = kunci, turunBaru
	h.Href = hasil.URL(dasar, map[string]string{"hal": ""})
	return h
}

// tautanNomor adalah satu nomor halaman pada paginasi.
type tautanNomor struct {
	Nomor int
	Href  string
	Aktif bool
}

// infoHalaman menggambarkan satu halaman hasil dan tautan paginasinya.
type infoHalaman struct {
	Total, Jumlah, Aktif int
	Mulai, Akhir         int // nomor baris 1-based untuk teks "Menampilkan x-y dari n"
	Awal, Batas          int // indeks potong [Awal:Batas)
	Sebelumnya           string
	Berikutnya           string
	Nomor                []tautanNomor
}

// Halamani menghitung halaman untuk total baris dengan ukuran tetap. Halaman di luar jangkauan dijepit.
func (k kueriTabel) Halamani(dasar string, total, ukuran int) infoHalaman {
	h := infoHalaman{Total: total}
	if total == 0 || ukuran < 1 {
		return h
	}
	h.Jumlah = (total + ukuran - 1) / ukuran
	h.Aktif = k.Halaman
	if h.Aktif > h.Jumlah {
		h.Aktif = h.Jumlah
	}
	h.Awal = (h.Aktif - 1) * ukuran
	h.Batas = h.Awal + ukuran
	if h.Batas > total {
		h.Batas = total
	}
	h.Mulai, h.Akhir = h.Awal+1, h.Batas
	tuju := func(n int) string {
		ubah := map[string]string{"hal": ""}
		if n > 1 {
			ubah["hal"] = strconv.Itoa(n)
		}
		return k.URL(dasar, ubah)
	}
	if h.Aktif > 1 {
		h.Sebelumnya = tuju(h.Aktif - 1)
	}
	if h.Aktif < h.Jumlah {
		h.Berikutnya = tuju(h.Aktif + 1)
	}
	for n := 1; n <= h.Jumlah; n++ {
		if n == 1 || n == h.Jumlah || (n >= h.Aktif-2 && n <= h.Aktif+2) {
			h.Nomor = append(h.Nomor, tautanNomor{Nomor: n, Href: tuju(n), Aktif: n == h.Aktif})
		}
	}
	return h
}

// potongHalaman mengambil irisan baris untuk halaman yang dihitung Halamani.
func potongHalaman[T any](baris []T, h infoHalaman) []T {
	if h.Batas <= h.Awal || h.Awal >= len(baris) {
		return nil
	}
	return baris[h.Awal:min(h.Batas, len(baris))]
}

// cocokCari: true bila semua bagian teks tidak membedakan huruf besar/kecil memuat kata kunci.
// Kata kunci kosong cocok dengan semuanya. Tanda % dan _ diperlakukan literal.
func cocokCari(cari string, bidang ...string) bool {
	if cari == "" {
		return true
	}
	c := strings.ToLower(cari)
	for _, b := range bidang {
		if strings.Contains(strings.ToLower(b), c) {
			return true
		}
	}
	return false
}

// opsiPilih adalah satu opsi pada pilihan filter.
type opsiPilih struct{ Nilai, Label string }

// pilihanFilter mendeskripsikan satu <select> filter pada bilah cari.
type pilihanFilter struct {
	Nama  string // nama parameter query
	Label string // label untuk pembaca layar
	Semua string // teks opsi kosong, mis. "Semua status"
	Opsi  []opsiPilih
}

// bilahCari adalah data partial "bilah-cari".
type bilahCari struct {
	Aksi, Id, Placeholder, Cari, Galat string
	PilihNama, PilihLabel, PilihSemua  string
	PilihTerpilih                      string
	Opsi                               []opsiPilih
	Tersembunyi                        []map[string]any
	AdaFilter                          bool
	URLHapus                           string
}

// tampilanKueri dibawa ke template: kueri, halaman, bilah cari, dan status filter.
type tampilanKueri struct {
	Kueri      kueriTabel
	Info       infoHalaman
	Bilah      bilahCari
	Galat      string // pesan 400 bila parameter tidak sah
	AdaFilter  bool
	TotalSemua int // jumlah baris sebelum cari/filter
}

// AdaFilter: true bila ada kata kunci atau filter aktif.
func (k kueriTabel) AdaFilter() bool { return k.Cari != "" || len(k.Saring) > 0 }

// TersembunyiUrut mengembalikan urut dan arah (hanya bila bukan bawaan) sebagai input tersembunyi
// agar form pencarian/filter tidak menghapus urutan yang sedang dipakai.
func (k kueriTabel) TersembunyiUrut() []map[string]any {
	var h []map[string]any
	if k.Urut != k.spes.Urut[0] {
		h = append(h, map[string]any{"Nama": "urut", "Nilai": k.Urut})
	}
	if k.Turun != k.spes.turunImplisit(k.Urut) {
		h = append(h, map[string]any{"Nama": "arah", "Nilai": arahTeks(k.Turun)})
	}
	return h
}

// Bilah menyusun data bilah cari. Urut dan filter lain dibawa sebagai input tersembunyi agar
// pencarian tidak menghapusnya; halaman selalu kembali ke 1.
func (k kueriTabel) Bilah(aksi, id, placeholder string, pilih *pilihanFilter, galat string) bilahCari {
	b := bilahCari{Aksi: aksi, Id: id, Placeholder: placeholder, Cari: k.Cari, Galat: galat, AdaFilter: k.AdaFilter(), URLHapus: aksi}
	b.Tersembunyi = k.TersembunyiUrut()
	for nama, nilai := range k.Saring {
		if pilih != nil && nama == pilih.Nama {
			b.PilihTerpilih = nilai[0]
			continue
		}
		b.Tersembunyi = append(b.Tersembunyi, map[string]any{"Nama": nama, "Nilai": nilai[0]})
	}
	if pilih != nil {
		b.PilihNama, b.PilihLabel, b.PilihSemua, b.Opsi = pilih.Nama, pilih.Label, pilih.Semua, pilih.Opsi
	}
	return b
}

// kolomKueri adalah nama field tersembunyi yang membawa kueri daftar (cari, urut, halaman, filter)
// dari dialog ubah/hapus ke POST, agar daftar kembali ke keadaan semula sesudah simpan.
const kolomKueri = "kueri"

// Bawa mengembalikan kueri daftar terenkode (tanpa "?") untuk field tersembunyi; kosong bila bawaan.
func (k kueriTabel) Bawa() string {
	if len(k.spes.Urut) == 0 { // kueri belum dimuat (nilai nol)
		return ""
	}
	_, q, _ := strings.Cut(k.URL("", nil), "?")
	return q
}

// Ekspor membangun tautan unduhan dengan saringan dan urutan daftar, tanpa halaman.
func (k kueriTabel) Ekspor(dasar string) string {
	if len(k.spes.Urut) == 0 { // kueri belum dimuat (nilai nol)
		return dasar
	}
	return k.URL(dasar, map[string]string{"hal": ""})
}

// Aksi membangun tautan pembuka dialog (?ubah=, ?hapus=, ?tambah=, ?reset=) dengan kueri daftar dipertahankan,
// termasuk halaman aktif.
func (k kueriTabel) Aksi(dasar, kunci, nilai string) string {
	if len(k.spes.Urut) == 0 { // kueri belum dimuat (nilai nol)
		return dasar + "?" + url.Values{kunci: {nilai}}.Encode()
	}
	hal := ""
	if k.Halaman > 1 {
		hal = strconv.Itoa(k.Halaman)
	}
	return k.URL(dasar, map[string]string{kunci: nilai, "hal": hal})
}

// kueriAsal mengembalikan kueri daftar permintaan ini: GET memakai query URL; POST memakai field
// tersembunyi "kueri" (kueri daftar yang membuka dialog). Field rusak dianggap kosong.
func kueriAsal(r *http.Request) url.Values {
	if r.Method != http.MethodPost {
		return r.URL.Query()
	}
	v, err := url.ParseQuery(r.PostFormValue(kolomKueri))
	if err != nil {
		return url.Values{}
	}
	return v
}

// urlSelesai adalah tujuan redirect sesudah aksi berhasil: daftar dengan kueri yang dibawa (divalidasi
// ulang lewat spes; yang tidak sah dibuang) ditambah kode pesan sukses.
func urlSelesai(r *http.Request, dasar string, s spesKueri, pesan string) string {
	k, galat := bacaKueri(kueriAsal(r), s)
	if galat != "" {
		k, _ = bacaKueri(url.Values{}, s)
	}
	hal := ""
	if k.Halaman > 1 {
		hal = strconv.Itoa(k.Halaman)
	}
	return k.URL(dasar, map[string]string{"pesan": pesan, "hal": hal})
}
