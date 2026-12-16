package halaman

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/ujian"
)

// selRekap adalah satu baris rekap yang sudah diformat untuk template (LP-01).
type selRekap struct {
	laporan.BarisRekap
	No          int
	StatusLabel string // status koreksi bila selesai, status sesi bila belum
	StatusKelas string // kelas badge st-*
	SkorPG      string
	SkorEssay   string
	CaraLabel   string
}

type ringkasRekap struct {
	Peserta, Selesai, MenungguEssay, BelumIkut int
}

type dataRekap struct {
	Layout
	dataTabUjian
	Rekap     laporan.Rekap
	Baris     []selRekap
	Ringkas   ringkasRekap
	Kop       string
	BisaCetak bool
}

// labelStatusRekap memberi label (laporan.LabelStatus, sama dengan berkas ekspor)
// dan kelas badge. Sesi selesai memakai status koreksi.
func labelStatusRekap(b laporan.BarisRekap) (string, string) {
	kelas := "st-netral"
	switch b.Status {
	case laporan.StatusSelesai:
		switch b.StatusKoreksi {
		case "final":
			kelas = "st-selesai"
		case "menunggu_essay":
			kelas = "st-menunggu"
		}
	case laporan.StatusSedangUjian:
		kelas = "st-berlangsung"
	case laporan.StatusKeluarPaksa:
		kelas = "st-terkunci"
	}
	return laporan.LabelStatus(b), kelas
}

func skorTeks(p *int) string {
	if p == nil {
		return ""
	}
	return formatSkor(*p)
}

func susunRekap(r laporan.Rekap) ([]selRekap, ringkasRekap) {
	out := make([]selRekap, len(r.Baris))
	ring := ringkasRekap{Peserta: len(r.Baris)}
	for i, b := range r.Baris {
		label, kelas := labelStatusRekap(b)
		out[i] = selRekap{
			BarisRekap: b, No: i + 1, StatusLabel: label, StatusKelas: kelas,
			SkorPG: skorTeks(b.SkorPGSeratus), SkorEssay: skorTeks(b.SkorEssaySeratus),
			CaraLabel: laporan.LabelCaraSelesai(b.CaraSelesai),
		}
		switch {
		case b.Status == laporan.StatusSelesai:
			ring.Selesai++
			if b.StatusKoreksi == "menunggu_essay" {
				ring.MenungguEssay++
			}
		case b.Status == laporan.StatusBelumIkut:
			ring.BelumIkut++
		}
	}
	return out, ring
}

// muatRekap membaca parameter id dan ?kelas= lalu rekap dari domain. false berarti
// respons galat sudah ditulis (404 parameter, 403/404/500 dari domain).
func muatRekap(w http.ResponseWriter, r *http.Request, d Deps) (auth.Pelaku, laporan.Rekap, bool) {
	pelaku, ok := auth.PelakuDari(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return pelaku, laporan.Rekap{}, false
	}
	id, ok := parseIDKelas(r.PathValue("id"))
	if !ok || d.Rekap == nil {
		d.Renderer.Galat(w, http.StatusNotFound)
		return pelaku, laporan.Rekap{}, false
	}
	var kelasID uint64
	if raw := r.URL.Query().Get("kelas"); raw != "" {
		if kelasID, ok = parseIDKelas(raw); !ok {
			d.Renderer.Galat(w, http.StatusNotFound)
			return pelaku, laporan.Rekap{}, false
		}
	}
	rekap, err := d.Rekap.Rekap(r.Context(), pelaku, id, kelasID)
	if err != nil {
		jawabGalatEssay(w, d, err, "muat rekap nilai")
		return pelaku, laporan.Rekap{}, false
	}
	return pelaku, rekap, true
}

func tanganiRekap(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, rekap, ok := muatRekap(w, r, d)
		if !ok {
			return
		}
		data := dataRekap{dataTabUjian: dataTabUjian{Awal: awal}, Rekap: rekap, Kop: d.Sekolah.Ambil().KopLaporan}
		data.Baris, data.Ringkas = susunRekap(rekap)
		_, data.BisaCetak = d.Rekap.(pembacaLaporanCetak)
		data.BisaCetak = data.BisaCetak && d.Kelas != nil
		u := ujian.Ujian{ID: rekap.UjianID, Judul: rekap.Judul}
		data.dataTabUjian = buatTabUjian(awal, u, rekap.Mapel, "", "", "Rekap")
		if tab, err := muatTabUjian(r.Context(), d, pelaku, awal, u, "Rekap", rekap.Mapel); err == nil {
			data.dataTabUjian = tab
		} else if d.Log != nil {
			d.Log.Error("muat tab rekap nilai", "err", err)
		}
		w.Header().Set("Cache-Control", "no-store")
		menuRekap, indukRekap := indukHub(awal, "rekap")
		data.Layout = Layout{
			Judul:  "Rekap nilai",
			Pelaku: pelaku,
			Menu:   MenuUntuk(pelaku.Peran, menuRekap),
			Remah:  remahStaf(awal, indukRekap, Remah{Label: rekap.Judul, Href: fmt.Sprintf("%s/ujian/%d", awal, rekap.UjianID)}, Remah{Label: "Rekap nilai"}),
		}
		if err := d.Renderer.Render(w, http.StatusOK, "rekap", &data); err != nil && d.Log != nil {
			d.Log.Error("render rekap nilai", "err", err)
		}
	}
}

// tanganiRekapEkspor mengirim rekap sebagai berkas (LP-02, G-090). Berkas disusun di
// buffer dulu agar galat tulis menjadi 500, bukan unduhan terpotong.
func tanganiRekapEkspor(d Deps, f laporan.FormatEkspor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, rekap, ok := muatRekap(w, r, d)
		if !ok {
			return
		}
		var buf bytes.Buffer
		if err := laporan.TulisEksporBerkop(&buf, f, rekap, kopEkspor(d)); err != nil {
			if d.Log != nil {
				d.Log.Error("tulis ekspor rekap", "format", f, "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		if f == laporan.FormatXLSX {
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		} else {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		}
		w.Header().Set("Content-Disposition", `attachment; filename="`+laporan.NamaBerkas(rekap, f, time.Now())+`"`)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}

// kopEkspor memberi XLSX rekap kop sekolah dari pengaturan.
func kopEkspor(d Deps) laporan.KopEkspor {
	if d.Sekolah == nil {
		return laporan.KopEkspor{}
	}
	k := laporan.KopEkspor{Instansi: d.Sekolah.Nama()}
	if kop := strings.TrimSpace(d.Sekolah.Ambil().KopLaporan); kop != "" {
		k.Kop = strings.Split(kop, "\n")
	}
	return k
}
