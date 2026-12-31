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
	maksAktivitas       = 6   // jumlah kelompok yang ditampilkan
	ambilAktivitas      = 40  // baris log yang dibaca agar penggabungan baris berulang tidak menghabiskan kartu
	maksUjianStatus     = 300 // batas ujian terbaru, ditambah semua ujian aktif yang lebih lama
	hariKesiapanJadwal  = 7   // ujian mendatang yang diperiksa kesiapannya
	menitSegeraBerakhir = 10
	jamTenggatDekat     = 48 // tenggat soal yang dianggap dekat (admin, verifikasi)
	jamMendesak         = 24 // ujian belum siap yang mulai dalam 24 jam ditandai mendesak
	maksKelasTampil     = 6  // rincian kelas per ujian berlangsung sebelum "Lihat semua kelas"
	detikSegarLive      = 10 // jeda pembaruan beranda saat ada ujian berlangsung
	detikSegarTenang    = 60 // jeda pembaruan saat tidak ada ujian berlangsung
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
	RentangTeks string // "07.30–09.00" atau "18.30 – 27 Jan, 19.30" bila lintas hari
	Segera      bool   // berakhir dalam menitSegeraBerakhir
	Bagian      []bagianBatang
	// Rincian per kelas, hanya untuk ujian berlangsung: KelasAtas tampil langsung,
	// KelasLain di balik "Lihat semua kelas". GagalKelas bila query rincian galat.
	KelasAtas  []kelasBeranda
	KelasLain  []kelasBeranda
	GagalKelas bool
}

// kelasBeranda adalah satu kelas di rincian ujian berlangsung: berapa selesai, berapa belum.
type kelasBeranda struct {
	laporan.StatusKelas
	Persen int
	Belum  int    // mengerjakan + terkunci + belum mulai
	Beres  bool   // semua peserta kelas ini sudah selesai
	Rinci  string // "2 mengerjakan · 1 terkunci · 1 belum mulai", bagian nol dilewati
	Bagian []bagianBatang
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
	Kunci     string // identitas stabil baris, dipakai beranda.js untuk menandai baris baru
	Mendesak  bool   // perlu ditangani sekarang: siswa tidak tersambung, ujian < 24 jam belum siap
	ujianID   uint64
	mulai     time.Time
}

// barisAktivitas adalah satu entri log aktivitas yang siap tampil.
type barisAktivitas struct {
	Nama    string
	Inisial string // dua huruf untuk lingkaran linimasa
	Teks    string
	Waktu   time.Time
	Lalu    string
	Kali    int // >1 bila beberapa aksi identik berurutan digabung
}

// batangGrafik adalah satu batang grafik batang HTML. Persen relatif ke nilai terbesar.
type batangGrafik struct {
	Label  string
	Sub    string
	Nilai  int
	Persen int
	Tinggi int // px, atribut height SVG grafik kolom (CSP melarang style inline)
	// HariIni menandai kolom hari ini pada strip pekan.
	HariIni bool
}

// ringkasJenjang adalah jumlah kelas dan siswa per tingkat (admin).
type ringkasJenjang struct {
	Label  string
	Kelas  int
	Siswa  int
	Persen int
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
	JamSegar    string // "22.37.05" WIB, penanda kapan data dimuat
	DetikSegar  int    // jeda pembaruan otomatis (beranda.js)
	Berlangsung []barisBeranda
	// HariIni: ujian yang belum mulai tetapi dijadwalkan hari ini (admin).
	// Admin: Mendatang hanya memuat ujian setelah hari ini; guru: semua mendatang.
	HariIni         []barisBeranda
	Mendatang       []barisBeranda
	JumlahMendatang int
	Selesai         []barisBeranda
	JumlahUjian     int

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
	JumlahMendesak int // baris tindakan yang perlu ditangani sekarang

	// Hanya admin.
	ProfilSekolah         master.Pengaturan
	AdaProfilLengkap      bool
	TahunAktif            *master.TahunAjaran
	SiswaAktif            angkaBeranda
	SiswaLaki             int
	SiswaPerempuan        int
	AdaGender             bool
	KapasitasKursi        int
	KursiTerisi           int
	AdaKapasitas          bool
	PelanggaranHariIni    int
	AdaPelanggaranHariIni bool
	Pengawas              matriksPengawas

	TotalRuang     angkaBeranda
	MapelLive      []string
	TotalSiswa     angkaBeranda
	TotalKelas     angkaBeranda
	TotalGuru      angkaBeranda
	TotalMapel     angkaBeranda
	Aktivitas      []barisAktivitas
	GagalAktivitas bool

	GrafikJadwal []batangGrafik
	MaksJadwal   int
	Jenjang      []ringkasJenjang
	KelasKosong  int
}

// JumlahPitaTindakan menghitung jumlah item pada pita pengingat panitia di beranda admin.
func (d dataBeranda) JumlahPitaTindakan() int {
	n := len(d.Tindakan)
	if d.TerkunciLive > 0 {
		n++
	}
	return n
}

func tanganiBeranda(d Deps, templat string, pathAktif string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		data, err := bangunDataBeranda(r, d, pelaku, pathAktif)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat beranda", "peran", pelaku.Peran, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}

		if err := d.Renderer.Render(w, http.StatusOK, templat, data); err != nil && d.Log != nil {
			d.Log.Error("render beranda", "templat", templat, "err", err)
		}
	}
}

func bangunDataBeranda(r *http.Request, d Deps, pelaku auth.Pelaku, pathAktif string) (dataBeranda, error) {
	daftar, err := d.Ujian.Daftar(r.Context(), pelaku)
	if err != nil {
		return dataBeranda{}, err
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
		JamSegar:    kini.In(zonaWIB).Format("15.04.05"),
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
		isiKelasBeranda(r, d, &data)
		isiTindakanBeranda(&data, daftar, kini, status)
	}
	if admin {
		data.DetikSegar = detikSegarAdminTenang
		if len(data.Berlangsung) > 0 {
			data.DetikSegar = detikSegarAdminLive
		}
		isiMasterBeranda(r, d, &data)
		isiProfilDanLiveAdmin(r, d, &data, daftar, kini, namaMapel)
	} else {
		data.DetikSegar = detikSegarTenang
		if len(data.Berlangsung) > 0 {
			data.DetikSegar = detikSegarLive
		}
	}
	return data, nil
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
	ids := make([]uint64, 0, min(len(urut), maksUjianStatus))
	for i, u := range urut {
		aktif := !data.TanggalIni.Before(u.Mulai) && data.TanggalIni.Before(u.Selesai)
		if i < maksUjianStatus || aktif {
			ids = append(ids, u.ID)
		}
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

// isiKelasBeranda mengisi rincian per kelas untuk ujian yang sedang berlangsung. Kelas yang
// belum beres di atas (urut nama), lalu kelas yang sudah beres.
func isiKelasBeranda(r *http.Request, d Deps, data *dataBeranda) {
	if len(data.Berlangsung) == 0 {
		return
	}
	ids := make([]uint64, len(data.Berlangsung))
	for i, b := range data.Berlangsung {
		ids[i] = b.ID
	}
	perUjian, err := d.Dasbor.StatusKelas(r.Context(), ids)
	for i := range data.Berlangsung {
		b := &data.Berlangsung[i]
		if err != nil {
			b.GagalKelas = true
			continue
		}
		b.KelasAtas, b.KelasLain = pisahKelas(perUjian[b.ID])
	}
	if err != nil && d.Log != nil {
		d.Log.Error("beranda status kelas", "err", err)
	}
}

func pisahKelas(daftar []laporan.StatusKelas) (atas, lain []kelasBeranda) {
	semua := make([]kelasBeranda, 0, len(daftar))
	for _, k := range daftar {
		belum := k.Peserta - k.Selesai
		persen := 0
		if k.Peserta > 0 {
			persen = 100 * k.Selesai / k.Peserta
		}
		semua = append(semua, kelasBeranda{StatusKelas: k, Persen: persen, Belum: belum, Beres: k.Peserta > 0 && belum == 0, Rinci: rinciBelum(k),
			Bagian: bagianKemajuan(laporan.StatusUjian{Peserta: k.Peserta, Selesai: k.Selesai, Mengerjakan: k.Mengerjakan, Terkunci: k.Terkunci})})
	}
	sort.SliceStable(semua, func(i, j int) bool { return !semua[i].Beres && semua[j].Beres })
	if len(semua) <= maksKelasTampil {
		return semua, nil
	}
	return semua[:maksKelasTampil], semua[maksKelasTampil:]
}

func rinciBelum(k laporan.StatusKelas) string {
	var bagian []string
	for _, b := range []struct {
		n    int
		teks string
	}{{k.Mengerjakan, "mengerjakan"}, {k.Terkunci, "terkunci"}, {k.BelumMulai, "belum mulai"}} {
		if b.n > 0 {
			bagian = append(bagian, fmt.Sprintf("%d %s", b.n, b.teks))
		}
	}
	return strings.Join(bagian, " · ")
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
			Ujian:       u,
			NamaMapel:   namaMapel[u.MapelID],
			URLPantau:   fmt.Sprintf("%s/ujian/%d/monitor", data.Awal, u.ID),
			URLSoal:     fmt.Sprintf("%s/ujian/%d/soal", data.Awal, u.ID),
			URLRekap:    fmt.Sprintf("%s/ujian/%d/rekap", data.Awal, u.ID),
			URLEssay:    fmt.Sprintf("%s/ujian/%d/nilai-essay", data.Awal, u.ID),
			MulaiTeks:   teksMulai(kini, u.Mulai) + ", " + formatJamWIB(u.Mulai) + " WIB",
			RentangTeks: teksRentang(kini, u.Mulai, u.Selesai),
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

	mapelAktif := make(map[uint64]bool)
	online := 0
	for _, u := range daftar {
		mulai := u.Mulai.In(lok)
		switch {
		case kini.Before(u.Mulai):
			data.JumlahMendatang++
			if data.Admin && mulai.Before(awalHari.AddDate(0, 0, 1)) {
				data.HariIni = append(data.HariIni, baris(u))
			} else {
				data.Mendatang = append(data.Mendatang, baris(u))
			}
		case kini.Before(u.Selesai):
			b := baris(u)
			if b.NamaMapel != "" && !mapelAktif[u.MapelID] {
				data.MapelLive = append(data.MapelLive, b.NamaMapel)
				mapelAktif[u.MapelID] = true
			}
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
			b := baris(u)
			if b.AdaStatus {
				b.Bagian = bagianKemajuan(b.Status)
			}
			data.Selesai = append(data.Selesai, b)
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
	sort.SliceStable(data.HariIni, func(i, j int) bool { return data.HariIni[i].Mulai.Before(data.HariIni[j].Mulai) })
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
			Label:   namaHariPendek[hari.Weekday()],
			Sub:     strconv.Itoa(hari.Day()),
			Nilai:   n,
			Tinggi:  tinggiKolom(n, maks),
			HariIni: i == 0,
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

// isiTindakanBeranda menyusun daftar hal yang menunggu tindakan: koneksi terputus di
// ujian berlangsung, ujian dalam 7 hari yang belum siap, verifikasi soal (admin), dan
// essay belum dinilai. Admin melihat essay sebagai satu baris gabungan karena menilai
// essay adalah tugas guru; guru melihat satu baris per ujian.
func isiTindakanBeranda(data *dataBeranda, daftar []ujian.Ujian, kini time.Time, status map[uint64]laporan.StatusUjian) {
	batasKesiapan := kini.Add(hariKesiapanJadwal * 24 * time.Hour)
	var semua []tindakan
	unik := map[uint64]bool{} // jumlah = ujian yang butuh tindakan
	var essay gabunganEssay
	for _, u := range daftar {
		s, ada := status[u.ID]
		if !ada {
			continue
		}
		url := func(akhiran string) string { return fmt.Sprintf("%s/ujian/%d/%s", data.Awal, u.ID, akhiran) }
		tambah := func(t tindakan) { t.ujianID, t.Ujian = u.ID, u.Judul; semua = append(semua, t); unik[u.ID] = true }
		berlangsung := !kini.Before(u.Mulai) && kini.Before(u.Selesai)
		mendatang := kini.Before(u.Mulai)
		// Terkunci sudah muncul di ringkasan peserta. Hanya laporkan putus saat mengerjakan.
		if berlangsung && s.Putus > 0 {
			tambah(tindakan{Ikon: "i-wifi-off", Jenis: "st-terkunci", Prioritas: 0, Mendesak: true, Kunci: fmt.Sprintf("putus-%d", u.ID),
				Teks: fmt.Sprintf("%d siswa tidak tersambung", s.Putus), Href: url("monitor"), Tombol: "Buka monitor"})
		}
		if (berlangsung || mendatang) && u.Mulai.Before(batasKesiapan) {
			segera := u.Mulai.Before(kini.Add(jamMendesak * time.Hour))
			if s.JumlahSoal == 0 {
				tambah(tindakan{Ikon: "i-clipboard-list", Jenis: "st-menunggu", Prioritas: 1, Tanggal: teksMulai(kini, u.Mulai),
					Mendesak: segera, Kunci: fmt.Sprintf("soal-%d", u.ID), mulai: u.Mulai,
					Teks: "Belum ada soal", Href: url("soal"), Tombol: "Tambah soal"})
			}
			if data.Admin && s.JumlahKelas == 0 {
				tambah(tindakan{Ikon: "i-users", Jenis: "st-menunggu", Prioritas: 1, Tanggal: teksMulai(kini, u.Mulai),
					Mendesak: segera, Kunci: fmt.Sprintf("kelas-%d", u.ID), mulai: u.Mulai,
					Teks: "Belum ada kelas peserta", Href: data.Awal + "/ujian", Tombol: "Atur kelas"})
			}
		}
		if s.MenungguEssay <= 0 {
			continue
		}
		if data.Admin {
			essay.tambah(u, s.MenungguEssay)
			unik[u.ID] = true
			continue
		}
		tambah(tindakan{Ikon: "i-pen-line", Jenis: "st-berlangsung", Prioritas: 2, Kunci: fmt.Sprintf("essay-%d", u.ID),
			Teks: fmt.Sprintf("%d essay menunggu nilai", s.MenungguEssay), Href: url("nilai-essay"), Tombol: "Nilai essay"})
	}
	if data.Admin {
		semua = append(semua, tindakanVerifikasi(data.Awal, daftar, kini, unik)...)
		if t, ada := essay.tindakan(data.Awal); ada {
			semua = append(semua, t)
		}
	}
	urutkanTindakan(semua)

	data.JumlahTindakan = len(unik)
	for _, t := range semua {
		if t.Mendesak {
			data.JumlahMendesak++
		}
	}
	if len(semua) > maksTindakan {
		data.TindakanLain = len(semua) - maksTindakan
		semua = semua[:maksTindakan]
	}
	data.Tindakan = semua
}

// urutkanTindakan: yang mendesak dulu, lalu menurut prioritas jenis, lalu ujian yang mulai lebih awal.
func urutkanTindakan(semua []tindakan) {
	sort.SliceStable(semua, func(i, j int) bool {
		a, b := semua[i], semua[j]
		if a.Mendesak != b.Mendesak {
			return a.Mendesak
		}
		if a.Prioritas != b.Prioritas {
			return a.Prioritas < b.Prioritas
		}
		if !a.mulai.IsZero() && !b.mulai.IsZero() {
			return a.mulai.Before(b.mulai)
		}
		return false
	})
}

// gabunganEssay menjumlahkan essay menunggu lintas ujian untuk satu baris tindakan admin.
type gabunganEssay struct {
	total, ujian int
	terbanyak    ujian.Ujian
	maks         int
}

func (g *gabunganEssay) tambah(u ujian.Ujian, n int) {
	g.total += n
	g.ujian++
	if n > g.maks {
		g.maks, g.terbanyak = n, u
	}
}

// tindakan: tautan menuju ujian dengan essay menunggu terbanyak.
func (g gabunganEssay) tindakan(awal string) (tindakan, bool) {
	if g.total == 0 {
		return tindakan{}, false
	}
	keterangan := g.terbanyak.Judul
	if g.ujian > 1 {
		keterangan = fmt.Sprintf("di %d ujian · terbanyak %s (%d)", g.ujian, g.terbanyak.Judul, g.maks)
	}
	return tindakan{Ikon: "i-pen-line", Jenis: "st-berlangsung", Prioritas: 2, Kunci: "essay",
		Teks: fmt.Sprintf("%d essay menunggu nilai", g.total), Ujian: keterangan,
		Href: fmt.Sprintf("%s/ujian/%d/nilai-essay", awal, g.terbanyak.ID), Tombol: "Nilai essay"}, true
}

// tindakanVerifikasi (admin, G-144): ujian yang soalnya sudah diajukan guru dan menunggu
// diperiksa, serta ujian yang belum diajukan padahal tenggatnya lewat atau tinggal
// jamTenggatDekat jam. Ujian yang sudah berakhir diabaikan.
func tindakanVerifikasi(awal string, daftar []ujian.Ujian, kini time.Time, unik map[uint64]bool) []tindakan {
	batasTenggat := kini.Add(jamTenggatDekat * time.Hour)
	diajukan, tenggat := 0, 0
	for _, u := range daftar {
		if !kini.Before(u.Selesai) {
			continue
		}
		switch {
		case u.StatusSoal == ujian.StatusSoalDiajukan:
			diajukan++
			unik[u.ID] = true
		case (u.StatusSoal == ujian.StatusSoalDraf || u.StatusSoal == ujian.StatusSoalRevisi) &&
			u.TenggatSoal != nil && u.TenggatSoal.Before(batasTenggat):
			tenggat++
			unik[u.ID] = true
		}
	}
	var out []tindakan
	if diajukan > 0 {
		out = append(out, tindakan{Ikon: "i-clipboard-check", Jenis: "st-menunggu", Prioritas: 1, Kunci: "verifikasi-diajukan",
			Teks: fmt.Sprintf("%d ujian menunggu verifikasi soal", diajukan), Ujian: "Soal sudah diajukan guru",
			Href: awal + "/verifikasi-soal?status=" + ujian.StatusSoalDiajukan, Tombol: "Periksa soal"})
	}
	if tenggat > 0 {
		out = append(out, tindakan{Ikon: "i-timer", Jenis: "st-menunggu", Prioritas: 1, Kunci: "verifikasi-tenggat",
			Teks: fmt.Sprintf("%d ujian belum diajukan", tenggat), Ujian: "Tenggat soal lewat atau kurang dari 2 hari",
			Href: awal + "/verifikasi-soal", Tombol: "Buka verifikasi"})
	}
	return out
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
		data.Aktivitas = append(data.Aktivitas, barisAktivitas{Nama: nama, Inisial: inisialNama(nama), Teks: teks, Waktu: a.Waktu, Lalu: teksLalu(kini, a.Waktu), Kali: 1})
	}
}

// isiMasterBeranda mengisi angka data master dan ringkasan siswa per jenjang (admin).
// Galat tidak menjatuhkan beranda: angka yang gagal tampil sebagai "—".
func isiMasterBeranda(r *http.Request, d Deps, data *dataBeranda) {
	ctx := r.Context()
	if d.Ruang != nil {
		if n, err := d.Ruang.JumlahRuang(ctx); err == nil {
			data.TotalRuang = angkaBeranda{Nilai: n, Ada: true}
		} else if d.Log != nil {
			d.Log.Error("beranda total ruang", "err", err)
		}
	}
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
	data.Jenjang, data.KelasKosong = ringkasPerJenjang(kelas)
}

// ringkasPerJenjang mengelompokkan kelas menurut tingkat (urut naik) dan menghitung kelas
// tanpa siswa. Persen relatif ke jenjang dengan siswa terbanyak.
func ringkasPerJenjang(kelas []master.Kelas) ([]ringkasJenjang, int) {
	per := map[int]*ringkasJenjang{}
	var tingkat []int
	kosong := 0
	for _, k := range kelas {
		if k.JumlahSiswa == 0 {
			kosong++
		}
		j, ada := per[k.Tingkat]
		if !ada {
			j = &ringkasJenjang{Label: labelJenjang(k.Tingkat)}
			per[k.Tingkat] = j
			tingkat = append(tingkat, k.Tingkat)
		}
		j.Kelas++
		j.Siswa += k.JumlahSiswa
	}
	sort.Ints(tingkat)
	maks := 0
	for _, t := range tingkat {
		maks = max(maks, per[t].Siswa)
	}
	out := make([]ringkasJenjang, len(tingkat))
	for i, t := range tingkat {
		out[i] = *per[t]
		out[i].Persen = persenDari(out[i].Siswa, maks)
	}
	return out, kosong
}

// labelJenjang: "Kelas VIII" untuk tingkat 1..12, "Tanpa tingkat" selain itu.
func labelJenjang(t int) string {
	romawi := [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	if t < 1 || t > len(romawi) {
		return "Tanpa tingkat"
	}
	return "Kelas " + romawi[t-1]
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

// teksDurasi: "42 menit lagi", "2 jam 5 menit lagi", "1 hari 3 jam lagi", "29 hari lagi".
func teksDurasi(menit int) string {
	const menitSehari = 24 * 60
	switch {
	case menit < 1:
		return "kurang dari 1 menit lagi"
	case menit < 120:
		return fmt.Sprintf("%d menit lagi", menit)
	case menit >= 2*menitSehari:
		return fmt.Sprintf("%d hari lagi", menit/menitSehari)
	case menit >= menitSehari:
		if j := (menit % menitSehari) / 60; j > 0 {
			return fmt.Sprintf("1 hari %d jam lagi", j)
		}
		return "1 hari lagi"
	case menit%60 == 0:
		return fmt.Sprintf("%d jam lagi", menit/60)
	default:
		return fmt.Sprintf("%d jam %d menit lagi", menit/60, menit%60)
	}
}

// teksRentang: "07.30–09.00" bila mulai dan selesai di hari yang sama; selain itu tanggal
// selesai ikut ditulis ("18.30 – 27 Jan, 19.30") agar ujian lintas hari tidak terbaca satu jam.
func teksRentang(kini, mulai, selesai time.Time) string {
	m, s := mulai.In(zonaWIB), selesai.In(zonaWIB)
	if m.Year() == s.Year() && m.YearDay() == s.YearDay() {
		return formatJamWIB(m) + "–" + formatJamWIB(s)
	}
	tgl := fmt.Sprintf("%d %s", s.Day(), namaBulanPendek[s.Month()-1])
	if s.Year() != kini.In(zonaWIB).Year() {
		tgl += " " + strconv.Itoa(s.Year())
	}
	return formatJamWIB(m) + " – " + tgl + ", " + formatJamWIB(s)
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
