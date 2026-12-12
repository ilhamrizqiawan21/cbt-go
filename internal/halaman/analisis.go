package halaman

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/analisis"
	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/ujian"
)

// pembacaAnalisis dipenuhi *laporan.Layanan (Deps.Rekap). Otorisasi ujian ada di domain.
type pembacaAnalisis interface {
	AnalisisButir(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (laporan.AnalisisUjian, error)
}

const maksCuplikanSoal = 140

type opsiTampil struct {
	ID, Label, Teks, Jumlah, Persen, Rerata string
	Lebar                                   int // 0-100, lebar batang
	Kunci, Mati                             bool
}

type barisAnalisis struct {
	analisis.HasilButir
	Cuplikan, KunciTampil string
	Benar, P, D, Korelasi string
	LabelP, KelasP        string
	LabelD, KelasD        string
	LabelRek, KelasRek    string
	Kelompok              string
	OpsiTampil            []opsiTampil
	PerluPerhatian        bool
}

type batangHistogram struct {
	Rentang string
	Jumlah  int
	Tinggi  int // 0-100
}

type ringkasTampil struct {
	Peserta, Butir, RerataPersen, SimpanganBaku string
	KR20, LabelKR20, KelasKR20, ArtiKR20        string
	SEM                                         string
	Perhatian                                   int
}

type dataAnalisis struct {
	Layout
	dataTabUjian
	A                laporan.AnalisisUjian
	Min              int
	Ringkas          ringkasTampil
	Baris            []barisAnalisis
	Histogram        []batangHistogram
	PeringatanSampel string
	URLXLSX, URLPDF  string
	Ambang           ambangTampil
}

// ambangTampil memuat batas kategori untuk panel "Cara membaca", dari konstanta paket analisis.
type ambangTampil struct {
	Sukar, Sedang         string
	DJelek, DCukup, DBaik string
	PengecohMati          string
}

// koma memformat angka dengan koma desimal Indonesia.
func koma(v float64, digit int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', digit, 64), ".", ",", 1)
}

func komaPtr(v *float64, digit int) string {
	if v == nil {
		return "–"
	}
	return koma(*v, digit)
}

func titik(v float64, digit int) string { return strconv.FormatFloat(v, 'f', digit, 64) }

func titikPtr(v *float64, digit int) string {
	if v == nil {
		return ""
	}
	return titik(*v, digit)
}

func ringkasTeks(s string, maks int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maks {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:maks])) + "…"
}

// labelOpsi menampilkan id opsi: huruf PG apa adanya, benar/salah berkapital.
func labelOpsi(id string) string {
	switch id {
	case "benar":
		return "Benar"
	case "salah":
		return "Salah"
	}
	return id
}

func labelKesukaran(k string) (string, string) {
	switch k {
	case analisis.Sukar:
		return "Sukar", "st-menunggu"
	case analisis.Mudah:
		return "Mudah", "st-menunggu"
	}
	return "Sedang", "st-selesai"
}

func labelDayaPembeda(k string) (string, string) {
	switch k {
	case analisis.DSangatBaik:
		return "Sangat baik", "st-selesai"
	case analisis.DBaik:
		return "Baik", "st-selesai"
	case analisis.DCukup:
		return "Cukup", "st-berlangsung"
	case analisis.DJelek:
		return "Jelek", "st-menunggu"
	case analisis.DNegatif:
		return "Negatif", "st-terkunci"
	}
	return "Tidak terhitung", "st-netral"
}

func labelSaran(k string) (string, string) {
	switch k {
	case analisis.Revisi:
		return "Revisi", "st-menunggu"
	case analisis.Buang:
		return "Buang", "st-terkunci"
	}
	return "Pertahankan", "st-selesai"
}

func labelReliabilitas(k string) (label, kelas, arti string) {
	switch k {
	case analisis.RelSangatBaik:
		return "Sangat baik", "st-selesai", "Tes ini sangat konsisten mengukur kemampuan siswa."
	case analisis.RelBaik:
		return "Baik", "st-selesai", "Tes ini konsisten mengukur kemampuan siswa."
	case analisis.RelCukup:
		return "Cukup", "st-berlangsung", "Konsistensi cukup; dapat ditingkatkan dengan memperbaiki butir yang bermasalah."
	case analisis.RelCukupRendah:
		return "Cukup rendah", "st-menunggu", "Konsistensi kurang; perbaiki butir bersaran revisi sebelum tes dipakai ulang."
	case analisis.RelRendah:
		return "Rendah", "st-menunggu", "Konsistensi rendah; hasil tes belum sepenuhnya dapat diandalkan."
	case analisis.RelDipertanyakan:
		return "Dipertanyakan", "st-terkunci", "Konsistensi sangat rendah; periksa kunci dan butir bermasalah sebelum memakai nilai tes ini."
	}
	return "Tidak terhitung", "st-netral", "Tidak dapat dihitung: semua peserta bernilai sama atau butir kurang dari dua."
}

func peringatanSampel(n int) string {
	switch {
	case n < 10:
		return fmt.Sprintf("Baru %d siswa selesai. Daya pembeda belum dapat diandalkan karena tiap kelompok atas dan bawah hanya beberapa siswa; anggap angka di bawah gambaran awal.", n)
	case n < analisis.SampelKecil:
		return fmt.Sprintf("Peserta %d siswa, kurang dari %d. Statistik mudah berubah bila ada beberapa siswa yang jawabannya berbeda; gunakan sebagai petunjuk, bukan keputusan akhir.", n, analisis.SampelKecil)
	}
	return ""
}

func susunBarisAnalisis(h analisis.Hasil) []barisAnalisis {
	out := make([]barisAnalisis, len(h.Butir))
	for i, b := range h.Butir {
		lp, kp := labelKesukaran(b.KategoriP)
		ld, kd := labelDayaPembeda(b.KategoriD)
		lr, kr := labelSaran(b.Rekomendasi)
		row := barisAnalisis{
			HasilButir: b, Cuplikan: ringkasTeks(b.Teks, maksCuplikanSoal), KunciTampil: labelOpsi(b.Kunci),
			Benar: fmt.Sprintf("%d dari %d", b.Benar, b.Peserta),
			P:     koma(b.P, 2), D: komaPtr(b.D, 2), Korelasi: komaPtr(b.KorelasiTerkoreksi, 2),
			LabelP: lp, KelasP: kp, LabelD: ld, KelasD: kd, LabelRek: lr, KelasRek: kr,
			Kelompok:       fmt.Sprintf("%d siswa teratas dan %d siswa terbawah", b.NAtas, b.NBawah),
			PerluPerhatian: b.Rekomendasi != analisis.Pertahankan,
		}
		for _, o := range b.Opsi {
			row.OpsiTampil = append(row.OpsiTampil, opsiTampil{
				ID: o.ID, Label: labelOpsi(o.ID), Teks: ringkasTeks(o.Teks, 90), Jumlah: strconv.Itoa(o.Jumlah),
				Persen: koma(o.Persen, 1) + "%", Rerata: komaPtr(o.RerataTerkoreksi, 1),
				Lebar: int(o.Persen + 0.5), Kunci: o.Kunci, Mati: o.PengecohMati,
			})
		}
		out[i] = row
	}
	return out
}

func susunHistogram(h analisis.Ringkasan) []batangHistogram {
	maks := 0
	for _, k := range h.Histogram {
		maks = max(maks, k.Jumlah)
	}
	out := make([]batangHistogram, len(h.Histogram))
	for i, k := range h.Histogram {
		tinggi := 0
		if maks > 0 {
			tinggi = k.Jumlah * 100 / maks
			if k.Jumlah > 0 && tinggi < 4 {
				tinggi = 4
			}
		}
		out[i] = batangHistogram{Rentang: fmt.Sprintf("%d–%d", k.Dari, k.Sampai), Jumlah: k.Jumlah, Tinggi: tinggi}
	}
	return out
}

func susunRingkasAnalisis(r analisis.Ringkasan) ringkasTampil {
	label, kelas, arti := labelReliabilitas(r.KategoriKR20)
	return ringkasTampil{
		Peserta: strconv.Itoa(r.Peserta), Butir: strconv.Itoa(r.JumlahButir),
		RerataPersen: koma(r.RerataPersen, 1), SimpanganBaku: komaPtr(r.SimpanganBaku, 1),
		KR20: komaPtr(r.KR20, 2), LabelKR20: label, KelasKR20: kelas, ArtiKR20: arti,
		SEM: komaPtr(r.SEM, 2), Perhatian: r.ButirPerhatian,
	}
}

func muatAnalisis(w http.ResponseWriter, r *http.Request, d Deps, l pembacaAnalisis) (auth.Pelaku, laporan.AnalisisUjian, bool) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return pelaku, laporan.AnalisisUjian{}, false
	}
	id, ok := parseIDKelas(r.PathValue("id"))
	if !ok {
		d.Renderer.Galat(w, http.StatusNotFound)
		return pelaku, laporan.AnalisisUjian{}, false
	}
	var kelasID uint64
	if raw := r.URL.Query().Get("kelas"); raw != "" {
		if kelasID, ok = parseIDKelas(raw); !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return pelaku, laporan.AnalisisUjian{}, false
		}
	}
	a, err := l.AnalisisButir(r.Context(), pelaku, id, kelasID)
	if err != nil {
		jawabGalatEssay(w, d, err, "muat analisis butir")
		return pelaku, laporan.AnalisisUjian{}, false
	}
	return pelaku, a, true
}

// tanganiAnalisis menampilkan analisis butir satu ujian; ?format=xlsx|pdf mengunduh tabelnya.
func tanganiAnalisis(d Deps, awal string, l pembacaAnalisis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, a, ok := muatAnalisis(w, r, d, l)
		if !ok {
			return
		}
		if format := r.URL.Query().Get("format"); format == "xlsx" || format == "pdf" {
			if !a.Cukup {
				d.Renderer.Galat(w, http.StatusBadRequest)
				return
			}
			t := tabelAnalisis(d, a)
			if format == "pdf" {
				kirimPDFTabel(w, r, d, t, "analisis butir", a.Judul)
			} else {
				kirimEksporTabel(w, d, t, "analisis butir", a.Judul)
			}
			return
		}

		data := dataAnalisis{A: a, Min: analisis.MinPeserta, Ambang: ambangBawaan()}
		if a.Cukup {
			data.Ringkas = susunRingkasAnalisis(a.Hasil.Ringkasan)
			data.Baris = susunBarisAnalisis(a.Hasil)
			data.Histogram = susunHistogram(a.Hasil.Ringkasan)
			data.PeringatanSampel = peringatanSampel(a.Hasil.Ringkasan.Peserta)
			dasar := fmt.Sprintf("%s/ujian/%d/analisis?", awal, a.UjianID)
			if a.KelasID != 0 {
				dasar += "kelas=" + strconv.FormatUint(a.KelasID, 10) + "&"
			}
			data.URLXLSX, data.URLPDF = dasar+"format=xlsx", dasar+"format=pdf"
		}
		u := ujian.Ujian{ID: a.UjianID, Judul: a.Judul}
		data.dataTabUjian = buatTabUjian(awal, u, a.Mapel, "", "", "Analisis")
		if tab, err := muatTabUjian(r.Context(), d, pelaku, awal, u, "Analisis", a.Mapel); err == nil {
			data.dataTabUjian = tab
		} else if d.Log != nil {
			d.Log.Error("muat tab analisis butir", "err", err)
		}
		data.Layout = Layout{
			Judul:  "Analisis butir soal",
			Pelaku: pelaku,
			Menu:   MenuUntuk(pelaku.Peran, awal+"/analisis"),
			Remah: remahStaf(awal, Remah{Label: "Analisis butir soal", Href: awal + "/analisis"},
				Remah{Label: a.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, a.UjianID)}, Remah{Label: "Analisis"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "analisis", &data); err != nil && d.Log != nil {
			d.Log.Error("render analisis butir", "err", err)
		}
	}
}

func ambangBawaan() ambangTampil {
	return ambangTampil{
		Sukar: koma(analisis.SukarMaks, 2), Sedang: koma(analisis.SedangMaks, 2),
		DJelek: koma(analisis.DJelekMaks, 2), DCukup: koma(analisis.DCukupMaks, 2), DBaik: koma(analisis.DBaikMaks, 2),
		PengecohMati: koma(analisis.PengecohMatiPersen, 0),
	}
}

// tabelAnalisis menyusun tabel ekspor satu baris per butir (angka berformat titik agar
// terbaca sebagai angka di Excel).
func tabelAnalisis(d Deps, a laporan.AnalisisUjian) laporan.Tabel {
	sub := a.Mapel
	for _, k := range a.Kelas {
		if k.ID == a.KelasID {
			sub += " · Kelas " + k.Nama
		}
	}
	t := tabelEkspor(d, "Analisis butir", "Analisis butir soal: "+a.Judul, sub)
	r := a.Hasil.Ringkasan
	label, _, _ := labelReliabilitas(r.KategoriKR20)
	t.Ringkasan = []string{
		fmt.Sprintf("Peserta dianalisis: %d siswa; jumlah butir: %d", r.Peserta, r.JumlahButir),
		fmt.Sprintf("Rerata nilai: %s%%; reliabilitas KR-20: %s (%s)", koma(r.RerataPersen, 1), komaPtr(r.KR20, 2), strings.ToLower(label)),
	}
	t.Kolom = []string{"No", "Soal", "Kunci", "Benar", "P", "Kesukaran", "D", "Daya pembeda", "Korelasi", "Sebaran jawaban", "Saran", "Catatan"}
	for _, b := range susunBarisAnalisis(a.Hasil) {
		var sebaran []string
		for _, o := range b.Opsi {
			tanda := ""
			if o.Kunci {
				tanda = "*"
			}
			sebaran = append(sebaran, fmt.Sprintf("%s%s %d (%s%%)", labelOpsi(o.ID), tanda, o.Jumlah, koma(o.Persen, 1)))
		}
		t.Baris = append(t.Baris, []string{
			strconv.Itoa(b.Nomor), b.Cuplikan, b.KunciTampil, strconv.Itoa(b.HasilButir.Benar),
			titik(b.HasilButir.P, 2), b.LabelP, titikPtr(b.HasilButir.D, 2), b.LabelD, titikPtr(b.KorelasiTerkoreksi, 2),
			strings.Join(sebaran, "; "), b.LabelRek, strings.Join(b.Alasan, " "),
		})
	}
	return t
}

// pilihAnalisisBaris adalah satu ujian di halaman pemilih analisis.
type pilihAnalisisBaris struct {
	ID              uint64
	Judul, Mapel    string
	Mulai           time.Time
	Status, KelasSt string
	Selesai, Soal   string
	Href            string
}

type dataPilihAnalisis struct {
	Layout
	Baris    []pilihAnalisisBaris
	AdaAngka bool
	Awal     string
}

// tanganiAnalisisPilih menampilkan daftar ujian yang dapat dianalisis (menu "Analisis butir soal").
func tanganiAnalisisPilih(d Deps, awal string) http.HandlerFunc {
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
			jawabGalatEssay(w, d, err, "daftar ujian untuk analisis")
			return
		}
		mapel, err := d.Mapel.Daftar(r.Context())
		if err != nil {
			jawabGalatEssay(w, d, err, "daftar mapel untuk analisis")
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
				jawabGalatEssay(w, d, err, "status ujian untuk analisis")
				return
			}
		}
		data := dataPilihAnalisis{Awal: awal, AdaAngka: status != nil}
		kini := d.sekarang()
		for _, u := range daftar {
			st, kls := statusUjian(u, kini)
			b := pilihAnalisisBaris{
				ID: u.ID, Judul: u.Judul, Mapel: namaMapel[u.MapelID], Status: st, KelasSt: kls,
				Mulai: u.Mulai, Href: fmt.Sprintf("%s/ujian/%d/analisis", awal, u.ID),
			}
			if s, ada := status[u.ID]; ada {
				b.Selesai, b.Soal = strconv.Itoa(s.Selesai), strconv.Itoa(s.JumlahSoal)
			}
			data.Baris = append(data.Baris, b)
		}
		data.Layout = Layout{
			Judul: "Analisis butir soal", Pelaku: pelaku,
			Menu:  MenuUntuk(pelaku.Peran, awal+"/analisis"),
			Remah: remahStaf(awal, Remah{Label: "Analisis butir soal"}),
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "analisis-pilih", &data); err != nil && d.Log != nil {
			d.Log.Error("render pilih analisis", "err", err)
		}
	}
}
