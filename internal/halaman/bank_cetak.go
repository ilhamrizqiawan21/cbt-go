package halaman

import (
	"net/http"
	"sort"
	"strconv"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// BS-15: cetak naskah soal, kunci jawaban, dan kisi-kisi dari butir bank terpilih. HTML berkop yang
// dicetak lewat dialog peramban ("Simpan sebagai PDF"), pola G-110.

type barisCetakBank struct {
	barisSoal
	Butir bank.ButirBank
	Nomor int
	// PilihanKanan adalah seluruh teks kanan menjodohkan (pasangan + pengecoh) diurut abjad agar naskah
	// tidak membocorkan kunci lewat urutan.
	PilihanKanan []pilihanKananCetak
}

type pilihanKananCetak struct{ Huruf, Teks string }

type dataBankCetak struct {
	Layout
	Dasar        string
	Kop          string
	Jenis        string
	JudulCetak   string
	Subjudul     string
	TanggalCetak string
	TotalBobot   string
	Butir        []barisCetakBank
	JenisNav     []jenisLaporanNav
}

func tanganiBankSoalCetak(d Deps, awal string, pm pengelolaBankMassal) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, ok := auth.PelakuDari(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		jenis := r.URL.Query().Get("jenis")
		judul, sah := jenisCetakBank[jenis]
		ids, idSah := idDariForm(r.URL.Query()["id"])
		if !sah || !idSah || len(ids) == 0 || len(ids) > bank.MaksSoalPerUjian {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		butir, err := pm.AmbilBanyak(r.Context(), pelaku, ids)
		if err != nil {
			if status, lanjut := jawabGalatBank(w, d, err, "ambil butir untuk cetak"); lanjut {
				d.Renderer.Galat(w, status)
			}
			return
		}
		soal := make([]bank.Soal, len(butir))
		for i, b := range butir {
			soal[i] = b.SebagaiSoal()
		}
		baris, err := susunBarisSoal(soal)
		if err != nil {
			if d.Log != nil {
				d.Log.Error("susun baris cetak bank", "err", err)
			}
			d.Renderer.Galat(w, http.StatusInternalServerError)
			return
		}
		data := dataBankCetak{Dasar: awal + "/bank-soal", Kop: d.Sekolah.Ambil().KopLaporan, Jenis: jenis, JudulCetak: judul, TanggalCetak: tanggalCetak(time.Now())}
		mapel := map[string]bool{}
		total := 0
		for i, b := range butir {
			baris[i].TipeLabel = labelTipeBank(b.Tipe)
			c := barisCetakBank{barisSoal: baris[i], Butir: b, Nomor: i + 1}
			if b.Tipe == bank.TipeMenjodohkan {
				var teks []string
				for _, p := range baris[i].Pasangan {
					teks = append(teks, p.Kanan)
				}
				teks = append(teks, baris[i].Pengecoh...)
				sort.Strings(teks)
				for j, t := range teks {
					c.PilihanKanan = append(c.PilihanKanan, pilihanKananCetak{Huruf: string(rune('A' + j)), Teks: t})
				}
			}
			data.Butir = append(data.Butir, c)
			mapel[b.NamaMapel] = true
			total += b.BobotSeratus
		}
		data.TotalBobot = formatBobotForm(total)
		nama := ""
		for m := range mapel {
			if nama != "" {
				nama += ", "
			}
			nama += m
		}
		data.Subjudul = nama + " · " + strconv.Itoa(len(butir)) + " soal"
		for _, j := range []string{"naskah", "kunci", "kisi"} {
			q := r.URL.Query()
			q.Set("jenis", j)
			data.JenisNav = append(data.JenisNav, jenisLaporanNav{Label: jenisCetakBank[j], Href: data.Dasar + "/cetak?" + q.Encode(), Aktif: j == jenis})
		}
		data.Layout = Layout{Judul: judul, Pelaku: pelaku, Menu: MenuUntuk(pelaku.Peran, data.Dasar),
			Remah: remahStaf(awal, Remah{Label: "Bank soal", Href: data.Dasar}, Remah{Label: judul})}
		w.Header().Set("Cache-Control", "no-store")
		if err := d.Renderer.Render(w, http.StatusOK, "bank-cetak", data); err != nil && d.Log != nil {
			d.Log.Error("render cetak bank soal", "err", err)
		}
	}
}
