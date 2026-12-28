package halaman

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// Batas baris pada daftar ringkas beranda.
const (
	maksBarisBeranda    = 5
	hariGrafikJadwal    = 7
	maksTindakan        = 6
	maksAktivitas       = 8   // jumlah kelompok yang ditampilkan
	ambilAktivitas      = 40  // baris log yang dibaca agar penggabungan baris berulang tidak menghabiskan kartu
	maksUjianStatus     = 300 // ujian terbaru yang dihitung statusnya; menjaga query IN tetap kecil
	hariKesiapanJadwal  = 7   // ujian mendatang yang diperiksa kesiapannya
	menitSegeraBerakhir = 10
)

// barisBeranda adalah satu ujian di beranda beserta tautan sesuai peran dan statusnya.
type barisBeranda struct {
	ujian.Ujian
	NamaMapel string
	URLPantau string
	URLSoal   string
	URLRekap  string
	URLEssay  string

	Status    laporan.StatusUjian
	AdaStatus bool
	Siap      bool // punya soal dan kelas peserta
	SisaTeks  string
	// TampilMapel false bila judul sudah memuat nama mapel.
	TampilMapel bool
	MulaiTeks   string // "Hari ini, 10.00 WIB"
	Segera      bool   // berakhir dalam menitSegeraBerakhir
	Bagian      []bagianBatang
}

// bagianBatang adalah satu segmen batang bertumpuk kemajuan peserta (persen, SVG).
type bagianBatang struct {
	Kelas string
	X     int
	Lebar int
}

// tindakan adalah satu hal yang menunggu tindakan admin/guru.
type tindakan struct {
	Ikon      string
	Jenis     string // kelas badge: st-terkunci | st-menunggu | st-berlangsung
	Teks      string
	Ujian     string
	Tanggal   string // hanya untuk ujian yang belum siap
	Href      string
	Tombol    string
	Prioritas int
	ujianID   uint64
}

// barisAktivitas adalah satu entri log aktivitas yang siap tampil.
type barisAktivitas struct {
	Nama  string
	Teks  string
	Waktu time.Time
	Lalu  string
	Kali  int // >1 bila beberapa aksi identik berurutan digabung
}

// batangGrafik adalah satu batang grafik batang HTML. Persen relatif ke nilai terbesar.
type batangGrafik struct {
	Label  string
	Sub    string
	Nilai  int
	Persen int
	Tinggi int // px, atribut height SVG grafik kolom (CSP melarang style inline)
}

// angkaBeranda menyimpan angka yang bisa gagal dimuat (Ada=false -> tampil "—").
type angkaBeranda struct {
	Nilai int
	Ada   bool
}

type dataBeranda struct {
	Layout
	Admin       bool
	Awal        string
	URLTambah   string
	TanggalIni  time.Time
	Berlangsung []barisBeranda
	Mendatang   []barisBeranda
	Selesai     []barisBeranda
	JumlahUjian int

	// Status peserta (Deps.Dasbor). AdaDasbor=false bila tidak terpasang; GagalDasbor bila galat.
	AdaDasbor   bool
	GagalDasbor bool
	Online      angkaBeranda
	Mengerjakan int
	// Agregat ujian berlangsung untuk panel pemantauan.
	PesertaLive     int
	SelesaiLive     int
	TerkunciLive    int
	BelumLive       int
	PelanggaranLive int
	EssayMenunggu   int // semua ujian yang tersaring peran
	// Progres penilaian: hanya ujian yang masih punya essay menunggu.
	EssayTotal     int
	EssayDinilai   int
	BagianEssay    []bagianBatang
	BagianLive     []bagianBatang
	Tindakan       []tindakan
	TindakanLain   int // jumlah tindakan di luar maksTindakan
	JumlahTindakan int

	// Hanya admin.
	TotalSiswa     angkaBeranda
	TotalKelas     angkaBeranda
	TotalGuru      angkaBeranda
	TotalMapel     angkaBeranda
	Aktivitas      []barisAktivitas
	GagalAktivitas bool

	GrafikJadwal []batangGrafik
	MaksJadwal   int
	GrafikKelas  []batangGrafik
}

func tanganiBeranda(d Deps, templat string, pathAktif string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		daftar, err := d.Ujian.Daftar(r.Context(), pelaku)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat beranda", "peran", pelaku.Peran, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		kini := d.sekarang()
		admin := pelaku.Peran == auth.PeranAdmin
		data := dataBeranda{
			Layout: Layout{
				Judul:      "Beranda",
				Pelaku:     pelaku,
				Menu:       MenuUntuk(pelaku.Peran, pathAktif),
				Remah:      remahStaf(pathAktif),
				TanpaRemah: true,
			},
			Admin:       admin,
			Awal:        pathAktif,
			TanggalIni:  kini,
			JumlahUjian: len(daftar),
		}
		if admin {
			data.URLTambah = pathAktif + "/ujian?tambah=1"
		}

		namaMapel := map[uint64]string{}
		if d.Mapel != nil {
			if mapel, err := d.Mapel.Daftar(r.Context()); err == nil {
				for _, m := range mapel {
					namaMapel[m.ID] = m.Nama
				}
				data.TotalMapel = angkaBeranda{Nilai: len(mapel), Ada: true}
			} else if d.Log != nil {
				d.Log.Error("beranda daftar mapel", "err", err)
			}
		}

		status := muatStatusBeranda(r, d, &data, daftar)
		isiUjianBeranda(&data, daftar, kini, namaMapel, status)
		if status != nil {
			isiTindakanBeranda(&data, daftar, kini, status)
		}
		if admin {
			isiMasterBeranda(r, d, &data)
			isiAktivitasBeranda(r, d, &data, kini)
		}

		if err := d.Renderer.Render(w, http.StatusOK, templat, data); err != nil && d.Log != nil {
			d.Log.Error("render beranda", "templat", templat, "err", err)
		}
	}
}

// muatStatusBeranda membaca status peserta untuk ujian yang SUDAH tersaring peran
// (daftar dari PendaftarUjian). nil bila Dasbor tidak terpasang atau galat.
func muatStatusBeranda(r *http.Request, d Deps, data *dataBeranda, daftar []ujian.Ujian) map[uint64]laporan.StatusUjian {
	if d.Dasbor == nil {
		return nil
	}
	data.AdaDasbor = true
	urut := append([]ujian.Ujian(nil), daftar...)
	sort.SliceStable(urut, func(i, j int) bool { return urut[i].Mulai.After(urut[j].Mulai) })
	if len(urut) > maksUjianStatus {
		urut = urut[:maksUjianStatus]
	}
	ids := make([]uint64, len(urut))
	for i, u := range urut {
		ids[i] = u.ID
	}
	status, err := d.Dasbor.StatusUjian(r.Context(), ids)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("beranda status ujian", "err", err)
		}
		data.GagalDasbor = true
		return nil
	}
	return status
}

// isiUjianBeranda memilah ujian menjadi berlangsung, mendatang, dan baru selesai,
// lalu menghitung angka ringkasan dan grafik jadwal 7 hari (mulai hari ini).
func isiUjianBeranda(data *dataBeranda, daftar []ujian.Ujian, kini time.Time, namaMapel map[uint64]string, status map[uint64]laporan.StatusUjian) {
	lok := kini.Location()
	th, bl, hr := kini.Date()
	awalHari := time.Date(th, bl, hr, 0, 0, 0, 0, lok)

	hitungHari := make([]int, hariGrafikJadwal)
	baris := func(u ujian.Ujian) barisBeranda {
		b := barisBeranda{
			Ujian:     u,
			NamaMapel: namaMapel[u.MapelID],
			URLPantau: fmt.Sprintf("%s/ujian/%d/monitor", data.Awal, u.ID),
			URLSoal:   fmt.Sprintf("%s/ujian/%d/soal", data.Awal, u.ID),
			URLRekap:  fmt.Sprintf("%s/ujian/%d/rekap", data.Awal, u.ID),
			URLEssay:  fmt.Sprintf("%s/ujian/%d/nilai-essay", data.Awal, u.ID),
			MulaiTeks: teksMulai(kini, u.Mulai) + ", " + formatJamWIB(u.Mulai) + " WIB",
		}
		b.TampilMapel = b.NamaMapel != "" && !strings.Contains(strings.ToLower(u.Judul), strings.ToLower(b.NamaMapel))
		if !b.TampilMapel || !data.Admin {
			b.MulaiTeks = hurufAwalBesar(b.MulaiTeks)
		}
		if s, ada := status[u.ID]; ada {
			b.Status, b.AdaStatus = s, true
			b.Siap = s.JumlahSoal > 0 && s.JumlahKelas > 0
		}
		return b
	}

	online := 0
	for _, u := range daftar {
		mulai := u.Mulai.In(lok)
		switch {
		case kini.Before(u.Mulai):
			data.Mendatang = append(data.Mendatang, baris(u))
		case kini.Before(u.Selesai):
			b := baris(u)
			sisa := int(u.Selesai.Sub(kini).Minutes())
			b.SisaTeks = teksDurasi(sisa)
			b.Segera = sisa < menitSegeraBerakhir
			if b.AdaStatus {
				b.Bagian = bagianKemajuan(b.Status)
				online += b.Status.Online
				data.Mengerjakan += b.Status.Mengerjakan
				data.PesertaLive += b.Status.Peserta
				data.SelesaiLive += b.Status.Selesai
				data.TerkunciLive += b.Status.Terkunci
				data.BelumLive += b.Status.BelumMulai
				data.PelanggaranLive += b.Status.Pelanggaran
			}
			data.Berlangsung = append(data.Berlangsung, b)
		default:
			data.Selesai = append(data.Selesai, baris(u))
		}
		t, b, h := mulai.Date()
		if i := int(time.Date(t, b, h, 0, 0, 0, 0, lok).Sub(awalHari).Hours() / 24); i >= 0 && i < hariGrafikJadwal {
			hitungHari[i]++
		}
	}
	if status != nil {
		data.Online = angkaBeranda{Nilai: online, Ada: true}
		data.BagianLive = bagianKemajuan(laporan.StatusUjian{
			Peserta: data.PesertaLive, Selesai: data.SelesaiLive, Mengerjakan: data.Mengerjakan, Terkunci: data.TerkunciLive,
		})
		for _, s := range status {
			data.EssayMenunggu += s.MenungguEssay
			if s.MenungguEssay > 0 {
				data.EssayTotal += s.Selesai
			}
		}
		data.EssayDinilai = max(data.EssayTotal-data.EssayMenunggu, 0)
		data.BagianEssay = bagianKemajuan(laporan.StatusUjian{Peserta: data.EssayTotal, Selesai: data.EssayDinilai})
	}

	sort.SliceStable(data.Berlangsung, func(i, j int) bool { return data.Berlangsung[i].Selesai.Before(data.Berlangsung[j].Selesai) })
	sort.SliceStable(data.Mendatang, func(i, j int) bool { return data.Mendatang[i].Mulai.Before(data.Mendatang[j].Mulai) })
	sort.SliceStable(data.Selesai, func(i, j int) bool { return data.Selesai[i].Selesai.After(data.Selesai[j].Selesai) })
	if len(data.Mendatang) > maksBarisBeranda {
		data.Mendatang = data.Mendatang[:maksBarisBeranda]
	}
	if len(data.Selesai) > maksBarisBeranda {
		data.Selesai = data.Selesai[:maksBarisBeranda]
	}

	maks := 0
	for _, n := range hitungHari {
		maks = max(maks, n)
	}
	data.MaksJadwal = maks
	data.GrafikJadwal = make([]batangGrafik, hariGrafikJadwal)
	for i, n := range hitungHari {
		hari := awalHari.AddDate(0, 0, i)
		data.GrafikJadwal[i] = batangGrafik{
			Label:  namaHariPendek[hari.Weekday()],
			Sub:    strconv.Itoa(hari.Day()),
			Nilai:  n,
			Tinggi: tinggiKolom(n, maks),
		}
	}
}

// bagianKemajuan membagi batang 100% menjadi selesai, mengerjakan, terkunci; sisanya
// adalah belum mulai. Persen dibulatkan ke bawah agar jumlahnya tidak lewat 100.
func bagianKemajuan(s laporan.StatusUjian) []bagianBatang {
	if s.Peserta <= 0 {
		return nil
	}
	var out []bagianBatang
	x, sisa := 0, s.Peserta
	for _, seg := range []struct {
		kelas string
		n     int
	}{{"bagian-selesai", s.Selesai}, {"bagian-mengerjakan", s.Mengerjakan}, {"bagian-terkunci", s.Terkunci}} {
		if seg.n <= 0 {
			continue
		}
		lebar := min(seg.n*100/s.Peserta, 100-x)
		if lebar < 2 {
			lebar = min(2, 100-x) // tetap terlihat walau sedikit, juga di HP
		}
		if sisa -= seg.n; sisa <= 0 {
			lebar = 100 - x
		}
		out = append(out, bagianBatang{Kelas: seg.kelas, X: x, Lebar: lebar})
		x += lebar
	}
	if x < 100 {
		out = append(out, bagianBatang{Kelas: "bagian-belum", X: x, Lebar: 100 - x})
	}
	return out
}

// isiTindakanBeranda menyusun daftar hal yang menunggu tindakan: siswa terkunci di
// ujian berlangsung, essay belum dinilai, dan ujian dalam 7 hari yang belum siap.
func isiTindakanBeranda(data *dataBeranda, daftar []ujian.Ujian, kini time.Time, status map[uint64]laporan.StatusUjian) {
	batasKesiapan := kini.Add(hariKesiapanJadwal * 24 * time.Hour)
	var semua []tindakan
	for _, u := range daftar {
		s, ada := status[u.ID]
		if !ada {
			continue
		}
		url := func(akhiran string) string { return fmt.Sprintf("%s/ujian/%d/%s", data.Awal, u.ID, akhiran) }
		tambah := func(t tindakan) { t.ujianID, t.Ujian = u.ID, u.Judul; semua = append(semua, t) }
		berlangsung := !kini.Before(u.Mulai) && kini.Before(u.Selesai)
		mendatang := kini.Before(u.Mulai)
		if berlangsung && s.Terkunci > 0 {
			tambah(tindakan{Ikon: "i-lock", Jenis: "st-terkunci", Prioritas: 0,
				Teks: fmt.Sprintf("%d siswa terkunci", s.Terkunci), Href: url("monitor"), Tombol: "Buka monitor"})
		}
		if (berlangsung || mendatang) && u.Mulai.Before(batasKesiapan) {
			if s.JumlahSoal == 0 {
				tambah(tindakan{Ikon: "i-clipboard-list", Jenis: "st-menunggu", Prioritas: 1, Tanggal: teksMulai(kini, u.Mulai),
					Teks: "Belum ada soal", Href: url("soal"), Tombol: "Tambah soal"})
			}
			if data.Admin && s.JumlahKelas == 0 {
				tambah(tindakan{Ikon: "i-users", Jenis: "st-menunggu", Prioritas: 1, Tanggal: teksMulai(kini, u.Mulai),
					Teks: "Belum ada kelas peserta", Href: data.Awal + "/ujian", Tombol: "Atur kelas"})
			}
		}
		if s.MenungguEssay > 0 {
			tambah(tindakan{Ikon: "i-pen-line", Jenis: "st-berlangsung", Prioritas: 2,
				Teks: fmt.Sprintf("%d essay menunggu nilai", s.MenungguEssay), Href: url("nilai-essay"), Tombol: "Nilai essay"})
		}
	}
	sort.SliceStable(semua, func(i, j int) bool { return semua[i].Prioritas < semua[j].Prioritas })

	// Jumlah = ujian yang butuh tindakan (satu ujian bisa punya beberapa butir).
	unik := map[uint64]bool{}
	for _, t := range semua {
		unik[t.ujianID] = true
	}
	data.JumlahTindakan = len(unik)
	if len(semua) > maksTindakan {
		data.TindakanLain = len(semua) - maksTindakan
		semua = semua[:maksTindakan]
	}
	data.Tindakan = semua
}

// isiAktivitasBeranda memuat log aktivitas terbaru (admin). Galat hanya ditandai.
func isiAktivitasBeranda(r *http.Request, d Deps, data *dataBeranda, kini time.Time) {
	if d.Dasbor == nil {
		return
	}
	daftar, err := d.Dasbor.AktivitasTerbaru(r.Context(), ambilAktivitas)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("beranda aktivitas", "err", err)
		}
		data.GagalAktivitas = true
		return
	}
	for _, a := range daftar {
		nama := a.NamaPengguna
		if nama == "" {
			nama = "Sistem"
		}
		teks := hurufAwalBesar(laporan.LabelAksi(a.Aksi))
		if n := len(data.Aktivitas); n > 0 && data.Aktivitas[n-1].Nama == nama && data.Aktivitas[n-1].Teks == teks {
			data.Aktivitas[n-1].Kali++
			continue
		}
		if len(data.Aktivitas) == maksAktivitas {
			break
		}
		data.Aktivitas = append(data.Aktivitas, barisAktivitas{Nama: nama, Teks: teks, Waktu: a.Waktu, Lalu: teksLalu(kini, a.Waktu), Kali: 1})
	}
}

// isiMasterBeranda mengisi angka data master dan grafik siswa per kelas (admin).
// Galat tidak menjatuhkan beranda: angka yang gagal tampil sebagai "—".
func isiMasterBeranda(r *http.Request, d Deps, data *dataBeranda) {
	ctx := r.Context()
	if d.Siswa != nil {
		if hal, err := d.Siswa.DaftarSiswa(ctx, master.FilterSiswa{Halaman: 1}); err == nil {
			data.TotalSiswa = angkaBeranda{Nilai: hal.Total, Ada: true}
		} else if d.Log != nil {
			d.Log.Error("beranda total siswa", "err", err)
		}
	}
	if d.Guru != nil {
		if guru, err := d.Guru.DaftarGuru(ctx); err == nil {
			data.TotalGuru = angkaBeranda{Nilai: len(guru), Ada: true}
		} else if d.Log != nil {
			d.Log.Error("beranda total guru", "err", err)
		}
	}
	if d.Kelas == nil {
		return
	}
	kelas, err := d.Kelas.DaftarKelas(ctx)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("beranda daftar kelas", "err", err)
		}
		return
	}
	data.TotalKelas = angkaBeranda{Nilai: len(kelas), Ada: true}
	maks := 0
	for _, k := range kelas {
		maks = max(maks, k.JumlahSiswa)
	}
	data.GrafikKelas = make([]batangGrafik, len(kelas))
	for i, k := range kelas {
		p := persenDari(k.JumlahSiswa, maks)
		data.GrafikKelas[i] = batangGrafik{Label: k.Nama, Nilai: k.JumlahSiswa, Persen: p}
	}
}

func persenDari(n, maks int) int {
	if maks <= 0 || n <= 0 {
		return 0
	}
	return max(n*100/maks, 2)
}

// teksMulai: "hari ini", "besok", atau "23 Desember" (tahun ditulis bila berbeda).
func teksMulai(kini, t time.Time) string {
	t = t.In(kini.Location())
	sama := func(a, b time.Time) bool { return a.Year() == b.Year() && a.YearDay() == b.YearDay() }
	switch {
	case sama(kini, t):
		return "hari ini"
	case sama(kini.AddDate(0, 0, 1), t):
		return "besok"
	}
	s := fmt.Sprintf("%d %s", t.Day(), namaBulanID[t.Month()-1])
	if t.Year() != kini.Year() {
		s += " " + strconv.Itoa(t.Year())
	}
	return s
}

const tinggiGrafikJadwal = 96 // px

// tinggiKolom memberi tinggi batang; hari tanpa ujian tetap bergaris tipis 3 px.
func tinggiKolom(n, maks int) int {
	if n <= 0 || maks <= 0 {
		return 3
	}
	return max(n*tinggiGrafikJadwal/maks, 3)
}

// teksDurasi: "42 menit lagi" / "2 jam 5 menit lagi".
func teksDurasi(menit int) string {
	switch {
	case menit < 1:
		return "kurang dari 1 menit lagi"
	case menit < 120:
		return fmt.Sprintf("%d menit lagi", menit)
	case menit%60 == 0:
		return fmt.Sprintf("%d jam lagi", menit/60)
	default:
		return fmt.Sprintf("%d jam %d menit lagi", menit/60, menit%60)
	}
}

// teksLalu: waktu relatif untuk daftar aktivitas (tampilan saja).
func teksLalu(kini, t time.Time) string {
	d := kini.Sub(t)
	switch {
	case d < time.Minute:
		return "baru saja"
	case d < time.Hour:
		return fmt.Sprintf("%d menit lalu", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d jam lalu", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%d hari lalu", int(d.Hours()/24))
	default:
		tl := t.In(kini.Location())
		return fmt.Sprintf("%d %s %d", tl.Day(), namaBulanPendek[tl.Month()-1], tl.Year())
	}
}

var namaHariID = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

var namaHariPendek = [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}

var namaBulanPendek = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
