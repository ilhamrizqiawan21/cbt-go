package halaman

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

// tabHub adalah satu tab hub ujian: tautan ke halaman yang sudah ada (UI-10c, G-097).
type tabHub struct {
	Label, Href, Ikon string
	Aktif             bool
}

type dataTabUjian struct {
	Awal      string
	Ujian     ujian.Ujian
	NamaMapel string
	Status    string
	KelasSt   string
	Tab       []tabHub
	TabAktif  string
}

type dataUjianHub struct {
	Layout
	dataTabUjian
	Kelas       []string
	URLUbah     string
	URLDuplikat string
	PesanSukses string
	URLHapus    string
	URLKelas    string
	URLToken    string
}

// indukHub menentukan item sidebar dan breadcrumb induk untuk halaman anak ujian, supaya
// setiap bagian (Monitor, Nilai essay, Rekap) menyorot menunya sendiri, bukan "Daftar ujian".
func indukHub(awal, bagian string) (string, Remah) {
	switch {
	case bagian == "monitor":
		return awal + "/pemantauan", Remah{Label: "Monitor ujian", Href: awal + "/pemantauan"}
	case bagian == "essay" && awal == "/guru":
		return awal + "/perlu-dinilai", Remah{Label: "Perlu dinilai", Href: awal + "/perlu-dinilai"}
	case bagian == "rekap":
		return awal + "/laporan", Remah{Label: "Laporan", Href: awal + "/laporan"}
	}
	return awal + "/ujian", Remah{Label: "Daftar ujian", Href: awal + "/ujian"}
}

func buatTabUjian(awal string, u ujian.Ujian, namaMapel, status, kelasSt, aktif string) dataTabUjian {
	dasar := fmt.Sprintf("%s/ujian/%d", awal, u.ID)
	tab := []tabHub{
		{Label: "Ringkasan", Href: dasar, Ikon: "i-file-text"},
		{Label: "Soal", Href: dasar + "/soal", Ikon: "i-clipboard-list"},
		{Label: "Kelas", Href: fmt.Sprintf("%s/ujian?kelas=%d", awal, u.ID), Ikon: "i-school"},
		{Label: "Token", Href: fmt.Sprintf("%s/ujian?token=%d", awal, u.ID), Ikon: "i-lock-open"},
		{Label: "Monitor", Href: dasar + "/monitor", Ikon: "i-eye"},
		{Label: "Nilai essay", Href: dasar + "/nilai-essay", Ikon: "i-pen-line"},
		{Label: "Rekap", Href: dasar + "/rekap", Ikon: "i-chart-column"},
		{Label: "Analisis", Href: dasar + "/analisis", Ikon: "i-activity"},
	}
	if awal != "/admin" {
		// UJ-07 (G-122): rombel peserta dan token diatur admin, jadi guru tidak diberi tab itu.
		tab = slices.DeleteFunc(tab, func(t tabHub) bool { return t.Label == "Kelas" || t.Label == "Token" })
	}
	for i := range tab {
		tab[i].Aktif = tab[i].Label == aktif
	}
	return dataTabUjian{Awal: awal, Ujian: u, NamaMapel: namaMapel, Status: status, KelasSt: kelasSt, Tab: tab, TabAktif: aktif}
}

func muatTabUjian(ctx context.Context, d Deps, pelaku auth.Pelaku, awal string, u ujian.Ujian, aktif, namaMapel string) (dataTabUjian, error) {
	if d.KelolaUjian != nil {
		var err error
		u, err = d.KelolaUjian.Ambil(ctx, pelaku, u.ID)
		if err != nil {
			return dataTabUjian{}, fmt.Errorf("ambil ujian untuk tab: %w", err)
		}
	}
	if namaMapel == "" && d.Mapel != nil {
		mapel, err := d.Mapel.Daftar(ctx)
		if err != nil {
			return dataTabUjian{}, fmt.Errorf("daftar mapel untuk tab: %w", err)
		}
		for _, m := range mapel {
			if m.ID == u.MapelID {
				namaMapel = m.Nama
				break
			}
		}
	}
	status, kelasSt := statusUjian(u, d.sekarang())
	return buatTabUjian(awal, u, namaMapel, status, kelasSt, aktif), nil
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
	data := &dataUjianHub{
		dataTabUjian: buatTabUjian(awal, u, namaMapel, st, cls, "Ringkasan"),
		Kelas:        nama,
		URLUbah:      fmt.Sprintf("%s/ujian?ubah=%d", awal, u.ID),
		URLDuplikat:  fmt.Sprintf("%s/ujian?duplikat=%d", awal, u.ID),
		PesanSukses:  pesanUjianMap[r.URL.Query().Get("pesan")],
		URLHapus:     fmt.Sprintf("%s/ujian?hapus=%d", awal, u.ID),
		URLKelas:     fmt.Sprintf("%s/ujian?kelas=%d", awal, u.ID),
		URLToken:     fmt.Sprintf("%s/ujian?token=%d", awal, u.ID),
	}
	data.Layout = Layout{
		Judul:  u.Judul,
		Pelaku: pelaku,
		Menu:   MenuUntuk(pelaku.Peran, awal+"/ujian"),
		Remah:  remahStaf(awal, Remah{Label: "Daftar ujian", Href: awal + "/ujian"}, Remah{Label: u.Judul}),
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
