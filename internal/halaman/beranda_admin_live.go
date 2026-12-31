package halaman

import (
	"context"
	"encoding/json"
	"errors"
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

const (
	detikSegarAdminLive   = 5
	detikSegarAdminTenang = 15
)

type pembacaRingkasanSekolah interface {
	RingkasanSekolah(ctx context.Context) (laporan.RingkasanSekolah, error)
}

type pengelolaPengawasRuang interface {
	DaftarPengawasTanggal(ctx context.Context, tanggal string) ([]master.PengawasRuang, error)
	SimpanPengawasSlot(ctx context.Context, pelakuID uint64, tanggal, jamMulai, jamSelesai string, penugasan map[uint64]uint64) error
}

type pembacaKomposisiKelasRuang interface {
	KomposisiKelasRuang(ctx context.Context) (map[uint64][]master.JumlahKelas, error)
}

type ruangMatriks struct {
	ID        uint64 `json:"id"`
	Nama      string `json:"nama"`
	Kursi     int    `json:"kursi"`
	Terisi    int    `json:"terisi"`
	Komposisi string `json:"komposisi"`
}

type slotPengawas struct {
	Kunci       string `json:"kunci"`
	JamMulai    string `json:"jam_mulai"`
	JamSelesai  string `json:"jam_selesai"`
	Rentang     string `json:"rentang"`
	Mapel       string `json:"mapel"`
	Status      string `json:"status"` // berlangsung | akan_datang | selesai | manual
	StatusLabel string `json:"status_label"`
	Terisi      int    `json:"terisi"`
	TotalRuang  int    `json:"total_ruang"`
}

type selPengawas struct {
	SlotKunci  string `json:"slot_kunci"`
	JamMulai   string `json:"jam_mulai"`
	JamSelesai string `json:"jam_selesai"`
	GuruID     uint64 `json:"guru_id"`
	NamaGuru   string `json:"nama_guru"`
	Bentrok    bool   `json:"bentrok"`
	Aktif      bool   `json:"aktif"`
}

type barisMatriksPengawas struct {
	Ruang ruangMatriks  `json:"ruang"`
	Sel   []selPengawas `json:"sel"`
}

type opsiGuruPengawas struct {
	ID   uint64 `json:"id"`
	Nama string `json:"nama"`
}

type matriksPengawas struct {
	Tanggal       string                 `json:"tanggal"`
	BisaAtur      bool                   `json:"bisa_atur"`
	GagalPengawas bool                   `json:"gagal"`
	Ruang         []ruangMatriks         `json:"ruang"`
	Slot          []slotPengawas         `json:"slot"`
	Baris         []barisMatriksPengawas `json:"baris"`
	GuruAktif     []opsiGuruPengawas     `json:"guru_aktif"`
	TotalTerisi   int                    `json:"total_terisi"`
	TotalSel      int                    `json:"total_sel"`
}

// isiProfilDanLiveAdmin melengkapi data sekolah, tahun ajaran aktif, statistik L/P,
// pelanggaran hari ini, dan matriks pengawas ruangan hari ini untuk beranda admin.
func isiProfilDanLiveAdmin(r *http.Request, d Deps, data *dataBeranda, daftar []ujian.Ujian, kini time.Time, namaMapel map[uint64]string) {
	ctx := r.Context()
	if d.Sekolah != nil {
		data.ProfilSekolah = d.Sekolah.Ambil()
	} else {
		data.ProfilSekolah = master.Pengaturan{NamaSekolah: master.NamaSekolahBawaan}
	}
	data.AdaProfilLengkap = data.ProfilSekolah.NPSN != "" ||
		data.ProfilSekolah.Akreditasi != "" ||
		data.ProfilSekolah.KepalaSekolah != "" ||
		data.ProfilSekolah.Alamat != ""

	if pembacaTahun, ok := d.Pengaturan.(pembacaTahunAjaran); ok {
		if daftarTahun, err := pembacaTahun.DaftarTahunAjaran(ctx); err == nil {
			for i := range daftarTahun {
				if daftarTahun[i].Aktif {
					t := daftarTahun[i]
					data.TahunAktif = &t
					break
				}
			}
		} else if d.Log != nil {
			d.Log.Error("beranda tahun ajaran", "err", err)
		}
	}

	if ringkas, ok := d.Dasbor.(pembacaRingkasanSekolah); ok {
		if rs, err := ringkas.RingkasanSekolah(ctx); err == nil {
			data.SiswaAktif = angkaBeranda{Nilai: rs.SiswaAktif, Ada: true}
			data.SiswaLaki = rs.SiswaLaki
			data.SiswaPerempuan = rs.SiswaPerempuan
			data.AdaGender = rs.SiswaLaki > 0 || rs.SiswaPerempuan > 0
			data.PelanggaranHariIni = rs.PelanggaranHariIni
			data.AdaPelanggaranHariIni = true
		} else if d.Log != nil {
			d.Log.Error("beranda ringkasan sekolah", "err", err)
		}
	}

	if d.Ruang != nil {
		var perKelas map[uint64][]master.JumlahKelas
		if pembaca, ok := d.Ruang.(pembacaKomposisiKelasRuang); ok {
			if pk, err := pembaca.KomposisiKelasRuang(ctx); err == nil {
				perKelas = pk
			} else if d.Log != nil {
				d.Log.Error("beranda komposisi kelas ruang", "err", err)
			}
		}
		if ruang, err := d.Ruang.DaftarRuang(ctx); err == nil {
			data.TotalRuang = angkaBeranda{Nilai: len(ruang), Ada: true}
			kapasitas, terisi := 0, 0
			for _, rg := range ruang {
				kapasitas += rg.Kursi()
				terisi += rg.Terisi
				komposisi := ringkasKomposisiKelas(perKelas[rg.ID])
				if komposisi == "" {
					komposisi = ringkasKomposisiRuang(rg.Komposisi)
				}
				data.Pengawas.Ruang = append(data.Pengawas.Ruang, ruangMatriks{
					ID:        rg.ID,
					Nama:      rg.Nama,
					Kursi:     rg.Kursi(),
					Terisi:    rg.Terisi,
					Komposisi: komposisi,
				})
			}
			data.KapasitasKursi = kapasitas
			data.KursiTerisi = terisi
			data.AdaKapasitas = true
		} else if d.Log != nil {
			d.Log.Error("beranda daftar ruang", "err", err)
		}
	}

	if d.Guru != nil {
		if guru, err := d.Guru.DaftarGuru(ctx); err == nil {
			for _, g := range guru {
				if g.Aktif {
					data.Pengawas.GuruAktif = append(data.Pengawas.GuruAktif, opsiGuruPengawas{ID: g.ID, Nama: g.Nama})
				}
			}
		}
	}

	isiMatriksPengawas(r, d, data, daftar, kini, namaMapel)
}

func ringkasKomposisiKelas(daftar []master.JumlahKelas) string {
	if len(daftar) == 0 {
		return ""
	}
	bagian := make([]string, 0, len(daftar))
	for _, k := range daftar {
		bagian = append(bagian, fmt.Sprintf("%s (%d)", k.Nama, k.Jumlah))
	}
	return strings.Join(bagian, ", ")
}

func ringkasKomposisiRuang(komposisi []master.JumlahTingkat) string {
	if len(komposisi) == 0 {
		return ""
	}
	bagian := make([]string, 0, len(komposisi))
	for _, k := range komposisi {
		bagian = append(bagian, fmt.Sprintf("%s: %d", teksTingkatRomawi(k.Tingkat), k.Jumlah))
	}
	return strings.Join(bagian, " · ")
}

func teksTingkatRomawi(t int) string {
	romawi := [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	if t >= 1 && t <= len(romawi) {
		return romawi[t-1]
	}
	return strconv.Itoa(t)
}

func isiMatriksPengawas(r *http.Request, d Deps, data *dataBeranda, daftar []ujian.Ujian, kini time.Time, namaMapel map[uint64]string) {
	kiniWIB := kini.In(zonaWIB)
	tanggal := kiniWIB.Format("2006-01-02")
	data.Pengawas.Tanggal = tanggal

	pengelola, bisa := d.Ruang.(pengelolaPengawasRuang)
	data.Pengawas.BisaAtur = bisa && len(data.Pengawas.Ruang) > 0

	var penugasan []master.PengawasRuang
	if bisa {
		var err error
		penugasan, err = pengelola.DaftarPengawasTanggal(r.Context(), tanggal)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("beranda pengawas ruang", "err", err)
			}
			data.Pengawas.GagalPengawas = true
		}
	}

	type slotAkum struct {
		jamMulai   string
		jamSelesai string
		mapel      []string
		mapelAda   map[string]bool
		berjalan   bool
		akanDatang bool
		selesai    bool
	}
	slotMap := map[string]*slotAkum{}
	ambilSlot := func(mulai, selesai string) *slotAkum {
		kunci := mulai + "-" + selesai
		s, ada := slotMap[kunci]
		if !ada {
			s = &slotAkum{jamMulai: mulai, jamSelesai: selesai, mapelAda: map[string]bool{}}
			slotMap[kunci] = s
		}
		return s
	}

	th, bl, hr := kiniWIB.Date()
	awalHari := time.Date(th, bl, hr, 0, 0, 0, 0, zonaWIB)
	besokHari := awalHari.AddDate(0, 0, 1)

	for _, u := range daftar {
		mulai := u.Mulai.In(zonaWIB)
		selesai := u.Selesai.In(zonaWIB)
		berlangsung := !kini.Before(u.Mulai) && kini.Before(u.Selesai)
		mulaiHariIni := !mulai.Before(awalHari) && mulai.Before(besokHari)
		if !berlangsung && !mulaiHariIni {
			continue
		}
		jm := mulai.Format("15:04")
		js := selesai.Format("15:04")
		if jm >= js {
			js = "23:59"
		}
		sl := ambilSlot(jm, js)
		nama := namaMapel[u.MapelID]
		if nama == "" {
			nama = u.Judul
		}
		if nama != "" && !sl.mapelAda[nama] {
			sl.mapelAda[nama] = true
			sl.mapel = append(sl.mapel, nama)
		}
		switch {
		case berlangsung:
			sl.berjalan = true
		case kini.Before(u.Mulai):
			sl.akanDatang = true
		default:
			sl.selesai = true
		}
	}

	for _, p := range penugasan {
		ambilSlot(p.JamMulai, p.JamSelesai)
	}

	kunciUrut := make([]string, 0, len(slotMap))
	for k := range slotMap {
		kunciUrut = append(kunciUrut, k)
	}
	sort.Strings(kunciUrut)

	petaTugas := map[string]master.PengawasRuang{}
	hitungGuruSlot := map[string]map[uint64]int{}
	for _, p := range penugasan {
		slotKunci := p.JamMulai + "-" + p.JamSelesai
		petaTugas[fmt.Sprintf("%d|%s", p.RuangID, slotKunci)] = p
		if hitungGuruSlot[slotKunci] == nil {
			hitungGuruSlot[slotKunci] = map[uint64]int{}
		}
		hitungGuruSlot[slotKunci][p.GuruID]++
	}

	slots := make([]slotPengawas, 0, len(kunciUrut))
	for _, k := range kunciUrut {
		ak := slotMap[k]
		sort.Strings(ak.mapel)
		st, label := "manual", "Terjadwal"
		switch {
		case ak.berjalan:
			st, label = "berlangsung", "Berlangsung"
		case ak.akanDatang:
			st, label = "akan_datang", "Akan datang"
		case ak.selesai:
			st, label = "selesai", "Selesai"
		}
		terisi := 0
		for _, rg := range data.Pengawas.Ruang {
			if _, ok := petaTugas[fmt.Sprintf("%d|%s", rg.ID, k)]; ok {
				terisi++
			}
		}
		slots = append(slots, slotPengawas{
			Kunci:       k,
			JamMulai:    ak.jamMulai,
			JamSelesai:  ak.jamSelesai,
			Rentang:     strings.ReplaceAll(ak.jamMulai, ":", ".") + "–" + strings.ReplaceAll(ak.jamSelesai, ":", "."),
			Mapel:       strings.Join(ak.mapel, ", "),
			Status:      st,
			StatusLabel: label,
			Terisi:      terisi,
			TotalRuang:  len(data.Pengawas.Ruang),
		})
	}
	data.Pengawas.Slot = slots

	baris := make([]barisMatriksPengawas, 0, len(data.Pengawas.Ruang))
	totalTerisi, totalSel := 0, 0
	for _, rg := range data.Pengawas.Ruang {
		sel := make([]selPengawas, 0, len(slots))
		for _, sl := range slots {
			totalSel++
			item := selPengawas{
				SlotKunci:  sl.Kunci,
				JamMulai:   sl.JamMulai,
				JamSelesai: sl.JamSelesai,
				Aktif:      sl.Status == "berlangsung",
			}
			if tugas, ada := petaTugas[fmt.Sprintf("%d|%s", rg.ID, sl.Kunci)]; ada {
				item.GuruID = tugas.GuruID
				item.NamaGuru = tugas.NamaGuru
				item.Bentrok = hitungGuruSlot[sl.Kunci][tugas.GuruID] > 1
				totalTerisi++
			}
			sel = append(sel, item)
		}
		baris = append(baris, barisMatriksPengawas{Ruang: rg, Sel: sel})
	}
	data.Pengawas.Baris = baris
	data.Pengawas.TotalTerisi = totalTerisi
	data.Pengawas.TotalSel = totalSel
}

// Payload JSON live untuk GET /admin/beranda/data.
type jsonAngka struct {
	Nilai int  `json:"nilai"`
	Ada   bool `json:"ada"`
}

type jsonJenjang struct {
	Label string `json:"label"`
	Kelas int    `json:"kelas"`
	Siswa int    `json:"siswa"`
}

type jsonSekolah struct {
	Nama             string        `json:"nama"`
	NPSN             string        `json:"npsn"`
	Akreditasi       string        `json:"akreditasi"`
	KepalaSekolah    string        `json:"kepala_sekolah"`
	Alamat           string        `json:"alamat"`
	AdaProfilLengkap bool          `json:"ada_profil_lengkap"`
	TahunAjaran      string        `json:"tahun_ajaran"`
	Semester         string        `json:"semester"`
	TotalSiswa       jsonAngka     `json:"total_siswa"`
	SiswaAktif       jsonAngka     `json:"siswa_aktif"`
	SiswaLaki        int           `json:"siswa_laki"`
	SiswaPerempuan   int           `json:"siswa_perempuan"`
	AdaGender        bool          `json:"ada_gender"`
	TotalKelas       jsonAngka     `json:"total_kelas"`
	Jenjang          []jsonJenjang `json:"jenjang"`
	TotalGuru        jsonAngka     `json:"total_guru"`
	TotalMapel       jsonAngka     `json:"total_mapel"`
	TotalRuang       jsonAngka     `json:"total_ruang"`
	KapasitasKursi   int           `json:"kapasitas_kursi"`
	KursiTerisi      int           `json:"kursi_terisi"`
	AdaKapasitas     bool          `json:"ada_kapasitas"`
}

type jsonBagian struct {
	Kelas string `json:"kelas"`
	X     int    `json:"x"`
	Lebar int    `json:"lebar"`
}

type jsonKelasUjian struct {
	ID          uint64       `json:"id"`
	Nama        string       `json:"nama"`
	Peserta     int          `json:"peserta"`
	Selesai     int          `json:"selesai"`
	Mengerjakan int          `json:"mengerjakan"`
	Terkunci    int          `json:"terkunci"`
	BelumMulai  int          `json:"belum_mulai"`
	Belum       int          `json:"belum"`
	Persen      int          `json:"persen"`
	Beres       bool         `json:"beres"`
	Rinci       string       `json:"rinci"`
	Bagian      []jsonBagian `json:"bagian"`
}

type jsonUjianBerlangsung struct {
	ID          uint64           `json:"id"`
	Judul       string           `json:"judul"`
	NamaMapel   string           `json:"nama_mapel"`
	TampilMapel bool             `json:"tampil_mapel"`
	NamaKelas   string           `json:"nama_kelas"`
	Token       string           `json:"token"`
	JamMulai    string           `json:"jam_mulai"`
	Rentang     string           `json:"rentang"`
	SisaTeks    string           `json:"sisa_teks"`
	Segera      bool             `json:"segera"`
	URLMonitor  string           `json:"url_monitor"`
	AdaStatus   bool             `json:"ada_status"`
	Peserta     int              `json:"peserta"`
	Selesai     int              `json:"selesai"`
	Mengerjakan int              `json:"mengerjakan"`
	Terkunci    int              `json:"terkunci"`
	BelumMulai  int              `json:"belum_mulai"`
	Pelanggaran int              `json:"pelanggaran"`
	Bagian      []jsonBagian     `json:"bagian"`
	GagalKelas  bool             `json:"gagal_kelas"`
	KelasAtas   []jsonKelasUjian `json:"kelas_atas"`
	KelasLain   []jsonKelasUjian `json:"kelas_lain"`
}

type jsonTindakan struct {
	Ikon     string `json:"ikon"`
	Jenis    string `json:"jenis"`
	Teks     string `json:"teks"`
	Ujian    string `json:"ujian"`
	Tanggal  string `json:"tanggal"`
	Href     string `json:"href"`
	Tombol   string `json:"tombol"`
	Mendesak bool   `json:"mendesak"`
}

type jsonUjianHariIni struct {
	ID          uint64 `json:"id"`
	Judul       string `json:"judul"`
	NamaMapel   string `json:"nama_mapel"`
	TampilMapel bool   `json:"tampil_mapel"`
	JamMulai    string `json:"jam_mulai"`
	Rentang     string `json:"rentang"`
	URLSoal     string `json:"url_soal"`
	AdaStatus   bool   `json:"ada_status"`
	Peserta     int    `json:"peserta"`
	JumlahSoal  int    `json:"jumlah_soal"`
	JumlahKelas int    `json:"jumlah_kelas"`
	Siap        bool   `json:"siap"`
}

type jsonBerikutnya struct {
	Judul       string `json:"judul"`
	MulaiTeks   string `json:"mulai_teks"`
	AdaStatus   bool   `json:"ada_status"`
	Siap        bool   `json:"siap"`
	JumlahSoal  int    `json:"jumlah_soal"`
	JumlahKelas int    `json:"jumlah_kelas"`
}

type jsonRingkasanLive struct {
	AdaDasbor             bool         `json:"ada_dasbor"`
	GagalDasbor           bool         `json:"gagal_dasbor"`
	JumlahBerlangsung     int          `json:"jumlah_berlangsung"`
	JumlahAkanDatang      int          `json:"jumlah_akan_datang"`
	Online                jsonAngka    `json:"online"`
	Peserta               int          `json:"peserta"`
	Selesai               int          `json:"selesai"`
	Mengerjakan           int          `json:"mengerjakan"`
	Terkunci              int          `json:"terkunci"`
	BelumMulai            int          `json:"belum_mulai"`
	PersenSelesai         int          `json:"persen_selesai"`
	PelanggaranLive       int          `json:"pelanggaran_live"`
	PelanggaranHariIni    int          `json:"pelanggaran_hari_ini"`
	AdaPelanggaranHariIni bool         `json:"ada_pelanggaran_hari_ini"`
	MapelLive             []string     `json:"mapel_live"`
	Bagian                []jsonBagian `json:"bagian"`
}

type responsBerandaAdmin struct {
	Tanggal     string                 `json:"tanggal"`
	JamSegar    string                 `json:"jam_segar"`
	ISO         string                 `json:"iso"`
	DetikSegar  int                    `json:"detik_segar"`
	Sekolah     jsonSekolah            `json:"sekolah"`
	Ringkasan   jsonRingkasanLive      `json:"ringkasan"`
	Tindakan    []jsonTindakan         `json:"tindakan"`
	Berlangsung []jsonUjianBerlangsung `json:"berlangsung"`
	HariIni     []jsonUjianHariIni     `json:"hari_ini"`
	Berikutnya  *jsonBerikutnya        `json:"berikutnya,omitempty"`
	Pengawas    matriksPengawas        `json:"pengawas"`
}

func konversiBagian(in []bagianBatang) []jsonBagian {
	out := make([]jsonBagian, 0, len(in))
	for _, b := range in {
		out = append(out, jsonBagian{Kelas: b.Kelas, X: b.X, Lebar: b.Lebar})
	}
	return out
}

func konversiKelas(in []kelasBeranda) []jsonKelasUjian {
	out := make([]jsonKelasUjian, 0, len(in))
	for _, k := range in {
		out = append(out, jsonKelasUjian{
			ID:          k.KelasID,
			Nama:        k.NamaKelas,
			Peserta:     k.Peserta,
			Selesai:     k.Selesai,
			Mengerjakan: k.Mengerjakan,
			Terkunci:    k.Terkunci,
			BelumMulai:  k.BelumMulai,
			Belum:       k.Belum,
			Persen:      k.Persen,
			Beres:       k.Beres,
			Rinci:       k.Rinci,
			Bagian:      konversiBagian(k.Bagian),
		})
	}
	return out
}

func buatResponsBerandaAdmin(data dataBeranda) responsBerandaAdmin {
	jenjang := make([]jsonJenjang, 0, len(data.Jenjang))
	for _, j := range data.Jenjang {
		jenjang = append(jenjang, jsonJenjang{Label: j.Label, Kelas: j.Kelas, Siswa: j.Siswa})
	}
	tahun, semester := "", ""
	if data.TahunAktif != nil {
		tahun, semester = data.TahunAktif.Nama, data.TahunAktif.Semester
	}
	persen := 0
	if data.PesertaLive > 0 {
		persen = 100 * data.SelesaiLive / data.PesertaLive
	}

	berlangsung := make([]jsonUjianBerlangsung, 0, len(data.Berlangsung))
	for _, b := range data.Berlangsung {
		berlangsung = append(berlangsung, jsonUjianBerlangsung{
			ID:          b.ID,
			Judul:       b.Judul,
			NamaMapel:   b.NamaMapel,
			TampilMapel: b.TampilMapel,
			NamaKelas:   b.Status.NamaKelas,
			Token:       b.Token,
			JamMulai:    formatJamWIB(b.Mulai),
			Rentang:     b.RentangTeks,
			SisaTeks:    b.SisaTeks,
			Segera:      b.Segera,
			URLMonitor:  b.URLPantau,
			AdaStatus:   b.AdaStatus,
			Peserta:     b.Status.Peserta,
			Selesai:     b.Status.Selesai,
			Mengerjakan: b.Status.Mengerjakan,
			Terkunci:    b.Status.Terkunci,
			BelumMulai:  b.Status.BelumMulai,
			Pelanggaran: b.Status.Pelanggaran,
			Bagian:      konversiBagian(b.Bagian),
			GagalKelas:  b.GagalKelas,
			KelasAtas:   konversiKelas(b.KelasAtas),
			KelasLain:   konversiKelas(b.KelasLain),
		})
	}

	tindakanList := make([]jsonTindakan, 0, len(data.Tindakan))
	for _, t := range data.Tindakan {
		tindakanList = append(tindakanList, jsonTindakan{
			Ikon:     t.Ikon,
			Jenis:    t.Jenis,
			Teks:     t.Teks,
			Ujian:    t.Ujian,
			Tanggal:  t.Tanggal,
			Href:     t.Href,
			Tombol:   t.Tombol,
			Mendesak: t.Mendesak,
		})
	}

	hariIni := make([]jsonUjianHariIni, 0, len(data.HariIni))
	for _, h := range data.HariIni {
		hariIni = append(hariIni, jsonUjianHariIni{
			ID:          h.ID,
			Judul:       h.Judul,
			NamaMapel:   h.NamaMapel,
			TampilMapel: h.TampilMapel,
			JamMulai:    formatJamWIB(h.Mulai),
			Rentang:     h.RentangTeks,
			URLSoal:     h.URLSoal,
			AdaStatus:   h.AdaStatus,
			Peserta:     h.Status.Peserta,
			JumlahSoal:  h.Status.JumlahSoal,
			JumlahKelas: h.Status.JumlahKelas,
			Siap:        h.Siap,
		})
	}

	var berikut *jsonBerikutnya
	if len(data.Mendatang) > 0 {
		m := data.Mendatang[0]
		berikut = &jsonBerikutnya{
			Judul:       m.Judul,
			MulaiTeks:   m.MulaiTeks,
			AdaStatus:   m.AdaStatus,
			Siap:        m.Siap,
			JumlahSoal:  m.Status.JumlahSoal,
			JumlahKelas: m.Status.JumlahKelas,
		}
	}

	return responsBerandaAdmin{
		Tanggal:    formatTanggalID(data.TanggalIni),
		JamSegar:   data.JamSegar,
		ISO:        data.TanggalIni.Format("2006-01-02T15:04:05Z07:00"),
		DetikSegar: data.DetikSegar,
		Sekolah: jsonSekolah{
			Nama:             data.ProfilSekolah.NamaSekolah,
			NPSN:             data.ProfilSekolah.NPSN,
			Akreditasi:       data.ProfilSekolah.Akreditasi,
			KepalaSekolah:    data.ProfilSekolah.KepalaSekolah,
			Alamat:           data.ProfilSekolah.Alamat,
			AdaProfilLengkap: data.AdaProfilLengkap,
			TahunAjaran:      tahun,
			Semester:         semester,
			TotalSiswa:       jsonAngka{Nilai: data.TotalSiswa.Nilai, Ada: data.TotalSiswa.Ada},
			SiswaAktif:       jsonAngka{Nilai: data.SiswaAktif.Nilai, Ada: data.SiswaAktif.Ada},
			SiswaLaki:        data.SiswaLaki,
			SiswaPerempuan:   data.SiswaPerempuan,
			AdaGender:        data.AdaGender,
			TotalKelas:       jsonAngka{Nilai: data.TotalKelas.Nilai, Ada: data.TotalKelas.Ada},
			Jenjang:          jenjang,
			TotalGuru:        jsonAngka{Nilai: data.TotalGuru.Nilai, Ada: data.TotalGuru.Ada},
			TotalMapel:       jsonAngka{Nilai: data.TotalMapel.Nilai, Ada: data.TotalMapel.Ada},
			TotalRuang:       jsonAngka{Nilai: data.TotalRuang.Nilai, Ada: data.TotalRuang.Ada},
			KapasitasKursi:   data.KapasitasKursi,
			KursiTerisi:      data.KursiTerisi,
			AdaKapasitas:     data.AdaKapasitas,
		},
		Ringkasan: jsonRingkasanLive{
			AdaDasbor:             data.AdaDasbor,
			GagalDasbor:           data.GagalDasbor,
			JumlahBerlangsung:     len(data.Berlangsung),
			JumlahAkanDatang:      len(data.HariIni),
			Online:                jsonAngka{Nilai: data.Online.Nilai, Ada: data.Online.Ada},
			Peserta:               data.PesertaLive,
			Selesai:               data.SelesaiLive,
			Mengerjakan:           data.Mengerjakan,
			Terkunci:              data.TerkunciLive,
			BelumMulai:            data.BelumLive,
			PersenSelesai:         persen,
			PelanggaranLive:       data.PelanggaranLive,
			PelanggaranHariIni:    data.PelanggaranHariIni,
			AdaPelanggaranHariIni: data.AdaPelanggaranHariIni,
			MapelLive:             data.MapelLive,
			Bagian:                konversiBagian(data.BagianLive),
		},
		Tindakan:    tindakanList,
		Berlangsung: berlangsung,
		HariIni:     hariIni,
		Berikutnya:  berikut,
		Pengawas:    data.Pengawas,
	}
}

func formatTanggalID(t time.Time) string {
	tl := t.In(zonaWIB)
	return fmt.Sprintf("%s, %d %s %d", namaHariID[tl.Weekday()], tl.Day(), namaBulanID[tl.Month()-1], tl.Year())
}

// tanganiBerandaAdminData melayani pembaruan live JSON untuk beranda admin (tanpa refresh).
func tanganiBerandaAdminData(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Error(w, `{"pesan":"Sesi berakhir."}`, http.StatusUnauthorized)
			return
		}
		data, err := bangunDataBeranda(r, d, pelaku, "/admin")
		if err != nil {
			if d.Log != nil {
				d.Log.Error("beranda admin data", "err", err)
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"pesan": "Data beranda gagal dimuat."})
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(buatResponsBerandaAdmin(data)); err != nil && d.Log != nil {
			d.Log.Error("tulis json beranda admin", "err", err)
		}
	}
}

type masukanPengawasSlot struct {
	Tanggal    string            `json:"tanggal"`
	JamMulai   string            `json:"jam_mulai"`
	JamSelesai string            `json:"jam_selesai"`
	Penugasan  map[string]uint64 `json:"penugasan"`
}

// tanganiBerandaPengawasSimpan menyimpan penugasan pengawas ruang untuk satu slot waktu.
func tanganiBerandaPengawasSimpan(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		pengelola, bisa := d.Ruang.(pengelolaPengawasRuang)
		if !bisa {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}

		inginJSON := strings.Contains(r.Header.Get("Accept"), "application/json") ||
			strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")

		var tanggal, jamMulai, jamSelesai string
		penugasan := map[uint64]uint64{}

		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			var in masukanPengawasSlot
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, "Format data pengawas tidak valid.")
				return
			}
			tanggal, jamMulai, jamSelesai = in.Tanggal, in.JamMulai, in.JamSelesai
			for k, guruID := range in.Penugasan {
				ruangID, err := strconv.ParseUint(k, 10, 64)
				if err != nil || ruangID == 0 {
					tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, "Ruang tidak sah.")
					return
				}
				penugasan[ruangID] = guruID
			}
		} else {
			if err := r.ParseForm(); err != nil {
				tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, "Data formulir tidak valid.")
				return
			}
			tanggal = r.FormValue("tanggal")
			jamMulai = r.FormValue("jam_mulai")
			jamSelesai = r.FormValue("jam_selesai")
			for k, vals := range r.PostForm {
				if !strings.HasPrefix(k, "ruang_") || len(vals) == 0 {
					continue
				}
				ruangID, err := strconv.ParseUint(strings.TrimPrefix(k, "ruang_"), 10, 64)
				if err != nil || ruangID == 0 {
					tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, "Ruang tidak sah.")
					return
				}
				if strings.TrimSpace(vals[0]) == "" || vals[0] == "0" {
					penugasan[ruangID] = 0
					continue
				}
				guruID, err := strconv.ParseUint(vals[0], 10, 64)
				if err != nil {
					tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, "Pengawas yang dipilih tidak sah.")
					return
				}
				penugasan[ruangID] = guruID
			}
		}

		if strings.TrimSpace(tanggal) == "" {
			tanggal = d.sekarang().In(zonaWIB).Format("2006-01-02")
		}
		if err := pengelola.SimpanPengawasSlot(r.Context(), pelaku.ID, tanggal, jamMulai, jamSelesai, penugasan); err != nil {
			if errors.Is(err, master.ErrInputPengawas) {
				tulisGalatPengawas(w, inginJSON, http.StatusBadRequest, pesanGalatPengawas(err))
				return
			}
			if d.Log != nil {
				d.Log.Error("simpan pengawas ruang", "err", err)
			}
			tulisGalatPengawas(w, inginJSON, http.StatusInternalServerError, "Pengawas ruang gagal disimpan.")
			return
		}

		if !inginJSON {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		data, err := bangunDataBeranda(r, d, pelaku, "/admin")
		if err != nil {
			if d.Log != nil {
				d.Log.Error("muat ulang beranda setelah simpan pengawas", "err", err)
			}
			tulisGalatPengawas(w, true, http.StatusInternalServerError, "Tersimpan, tetapi tampilan gagal diperbarui.")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(buatResponsBerandaAdmin(data))
	}
}

func pesanGalatPengawas(err error) string {
	teks := err.Error()
	switch {
	case strings.Contains(teks, "jam selesai harus setelah jam mulai"):
		return "Jam selesai harus lebih akhir daripada jam mulai."
	case strings.Contains(teks, "jam harus berformat"):
		return "Isi jam mulai dan jam selesai dengan format JJ:MM."
	case strings.Contains(teks, "tidak aktif"):
		return "Pengawas yang dipilih sudah tidak aktif. Muat ulang lalu pilih guru lain."
	case strings.Contains(teks, "ruang yang tidak ditemukan"):
		return "Ada ruang yang sudah dihapus. Muat ulang halaman lalu coba lagi."
	default:
		return "Periksa kembali jam dan pilihan pengawas."
	}
}

func tulisGalatPengawas(w http.ResponseWriter, inginJSON bool, status int, pesan string) {
	if inginJSON {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"pesan": pesan})
		return
	}
	http.Error(w, pesan, status)
}
