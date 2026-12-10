package halaman

import (
	"net/http"

	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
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
	Awal    string
	Rekap   laporan.Rekap
	Baris   []selRekap
	Ringkas ringkasRekap
}

func labelCaraSelesai(s string) string {
	switch s {
	case "siswa":
		return "Dikirim siswa"
	case "waktu_habis":
		return "Waktu habis"
	case "paksa_pengawas":
		return "Dihentikan pengawas"
	case "autofinalize_kunci":
		return "Dikunci otomatis"
	default:
		return ""
	}
}

// labelStatusRekap memberi label dan kelas badge. Sesi selesai memakai status koreksi.
func labelStatusRekap(b laporan.BarisRekap) (string, string) {
	switch b.Status {
	case laporan.StatusSelesai:
		switch b.StatusKoreksi {
		case "final":
			return "Final", "st-selesai"
		case "menunggu_essay":
			return "Menunggu essay", "st-menunggu"
		default:
			return labelStatusKoreksi(b.StatusKoreksi), "st-netral"
		}
	case laporan.StatusSedangUjian:
		return "Sedang ujian", "st-berlangsung"
	case laporan.StatusKeluarPaksa:
		return "Terkunci", "st-terkunci"
	case laporan.StatusBelumMulai:
		return "Belum mulai", "st-netral"
	default:
		return "Belum ikut", "st-netral"
	}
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
			CaraLabel: labelCaraSelesai(b.CaraSelesai),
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

func tanganiRekap(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, ok := parseIDKelas(r.PathValue("id"))
		if !ok || d.Rekap == nil {
			d.Renderer.Galat(w, http.StatusNotFound)
			return
		}
		var kelasID uint64
		if raw := r.URL.Query().Get("kelas"); raw != "" {
			if kelasID, ok = parseIDKelas(raw); !ok {
				d.Renderer.Galat(w, http.StatusNotFound)
				return
			}
		}
		rekap, err := d.Rekap.Rekap(r.Context(), pelaku, id, kelasID)
		if err != nil {
			jawabGalatEssay(w, d, err, "muat rekap nilai")
			return
		}
		data := dataRekap{Awal: awal, Rekap: rekap}
		data.Baris, data.Ringkas = susunRekap(rekap)
		w.Header().Set("Cache-Control", "no-store")
		data.Layout = Layout{
			Judul:  "Rekap nilai",
			Pelaku: pelaku,
			Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
			Remah:  []Remah{{Label: "Ujian", Href: awal + "/ujian"}, {Label: "Rekap nilai"}},
		}
		if err := d.Renderer.Render(w, http.StatusOK, "rekap", &data); err != nil && d.Log != nil {
			d.Log.Error("render rekap nilai", "err", err)
		}
	}
}
