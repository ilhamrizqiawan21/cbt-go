package halaman

import (
	"fmt"
	"net/http"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

// tabHub adalah satu tab hub ujian: tautan ke halaman yang sudah ada (UI-10c, G-097).
type tabHub struct {
	Label, Href, Ikon string
	Aktif             bool
}

type dataUjianHub struct {
	Layout
	Awal      string
	Ujian     ujian.Ujian
	NamaMapel string
	Kelas     []string
	Status    string
	KelasSt   string
	Tab       []tabHub
	URLUbah   string
	URLHapus  string
	URLKelas  string
	URLToken  string
}

// tanganiUjianHub menampilkan ringkasan satu ujian dan tab menuju halaman kerjanya.
// Akses mengikuti KelolaUjian.Ambil: admin semua, guru hanya mapel ampuannya (403 bila
// bukan, 404 bila ujian tidak ada atau id bukan angka).
func tanganiUjianHub(d Deps, awal string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := pelakuUjian(w, r, d)
		if !ok {
			return
		}
		u, _, ok := ambilUjianQuery(w, r, d, pelaku, r.PathValue("id"))
		if !ok {
			return
		}
		data, ok := susunHubUjian(r, d, pelaku, awal, u)
		if !ok {
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "ujian-hub", data); err != nil && d.Log != nil {
			d.Log.Error("render hub ujian", "err", err)
		}
	}
}

func susunHubUjian(r *http.Request, d Deps, pelaku auth.Pelaku, awal string, u ujian.Ujian) (*dataUjianHub, bool) {
	ctx := r.Context()
	mapel, err := d.Mapel.Daftar(ctx)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar mapel hub ujian", "err", err)
		}
		return nil, false
	}
	namaMapel := ""
	for _, m := range mapel {
		if m.ID == u.MapelID {
			namaMapel = m.Nama
		}
	}
	kelas, err := d.Kelas.DaftarKelas(ctx)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("daftar kelas hub ujian", "err", err)
		}
		return nil, false
	}
	terpilih, err := d.KelolaUjian.KelasUjian(ctx, pelaku, u.ID)
	if err != nil {
		if d.Log != nil {
			d.Log.Error("kelas ujian hub", "err", err)
		}
		return nil, false
	}
	pilih := make(map[uint64]bool, len(terpilih))
	for _, id := range terpilih {
		pilih[id] = true
	}
	var nama []string
	for _, k := range kelas {
		if pilih[k.ID] {
			nama = append(nama, k.Nama)
		}
	}
	st, cls := statusUjian(u, d.sekarang())
	dasar := fmt.Sprintf("%s/ujian/%d", awal, u.ID)
	data := &dataUjianHub{
		Awal: awal, Ujian: u, NamaMapel: namaMapel, Kelas: nama, Status: st, KelasSt: cls,
		URLUbah:  fmt.Sprintf("%s/ujian?ubah=%d", awal, u.ID),
		URLHapus: fmt.Sprintf("%s/ujian?hapus=%d", awal, u.ID),
		URLKelas: fmt.Sprintf("%s/ujian?kelas=%d", awal, u.ID),
		URLToken: fmt.Sprintf("%s/ujian?token=%d", awal, u.ID),
		Tab: []tabHub{
			{Label: "Ringkasan", Href: dasar, Ikon: "i-file-text", Aktif: true},
			{Label: "Soal", Href: dasar + "/soal", Ikon: "i-clipboard-list"},
			{Label: "Kelas", Href: fmt.Sprintf("%s/ujian?kelas=%d", awal, u.ID), Ikon: "i-school"},
			{Label: "Token", Href: fmt.Sprintf("%s/ujian?token=%d", awal, u.ID), Ikon: "i-lock-open"},
			{Label: "Pantau", Href: dasar + "/monitor", Ikon: "i-eye"},
			{Label: "Nilai essay", Href: dasar + "/nilai-essay", Ikon: "i-pen-line"},
			{Label: "Rekap", Href: dasar + "/rekap", Ikon: "i-chart-column"},
		},
	}
	data.Layout = Layout{
		Judul:  u.Judul,
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah: []Remah{
			{Label: "Ujian", Grup: true},
			{Label: "Daftar ujian", Href: awal + "/ujian"},
			{Label: u.Judul},
		},
	}
	return data, true
}

// kelasHub menggabungkan nama kelas untuk tampilan ringkas.
func (d dataUjianHub) KelasTeks() string {
	if len(d.Kelas) == 0 {
		return "Belum ada"
	}
	return strings.Join(d.Kelas, ", ")
}
