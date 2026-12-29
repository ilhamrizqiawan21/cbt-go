package halaman_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

type mapelBobotPalsu struct {
	mapelKKMPalsu
	bobot master.BobotMapel
}

func (m *mapelBobotPalsu) AturBobot(_ context.Context, _, _ uint64, b master.BobotMapel) error {
	m.bobot = b
	return nil
}

func depsMapelBobot(adminMode bool) (halaman.Deps, *mapelBobotPalsu) {
	mp := &mapelBobotPalsu{}
	mp.daftar = []master.Mapel{{ID: 1, Kode: "MTK", Nama: "Matematika", KKM: 75,
		Bobot: master.BobotMapel{PG: 100, Jodoh: 200, BS: 100, Essay: 500}}}
	mp.ambil = map[uint64]master.Mapel{1: mp.daftar[0]}
	d := depsStaf()
	d.Mapel, d.Guru = mp, &guruPalsu{}
	d.BobotDariMapel = adminMode
	return d, mp
}

// G-143: kolom, dialog, dan rute bobot mapel hanya ada bila BOBOT_SOAL=admin.
func TestMapel_BobotHanyaModeAdmin(t *testing.T) {
	d, _ := depsMapelBobot(false)
	h := siapkanRouter(t, d)
	if body := ambilAdmin(h, "/admin/mapel").Body.String(); strings.Contains(body, "dlg-mapel-bobot") {
		t.Fatal("mode guru tidak boleh menampilkan dialog bobot")
	}
	if rec := kirimAdmin(h, "/admin/mapel/1/bobot", url.Values{"pg": {"1"}}); rec.Code == http.StatusSeeOther {
		t.Fatalf("mode guru: rute bobot tidak boleh menyimpan, status %d", rec.Code)
	}

	d, mp := depsMapelBobot(true)
	h = siapkanRouter(t, d)
	body := ambilAdmin(h, "/admin/mapel").Body.String()
	for _, ingin := range []string{`id="dlg-mapel-bobot"`, `data-isi-essay="5.00"`, "PG 1,00 · Essay 5,00"} {
		if !strings.Contains(body, ingin) {
			t.Fatalf("halaman mapel tidak memuat %q", ingin)
		}
	}
	isi := url.Values{"pg": {"1"}, "jodoh": {"2,5"}, "bs": {"1"}, "essay": {"5"}}
	if rec := kirimAdmin(h, "/admin/mapel/1/bobot", isi); rec.Code != http.StatusSeeOther ||
		mp.bobot != (master.BobotMapel{PG: 100, Jodoh: 250, BS: 100, Essay: 500}) {
		t.Fatalf("simpan=%d bobot=%+v", rec.Code, mp.bobot)
	}
	for _, v := range []string{"0", "", "abc", "101", "1,234"} {
		salah := url.Values{"pg": {"1"}, "jodoh": {"2"}, "bs": {"1"}, "essay": {v}}
		cekGalatForm(t, kirimAdmin(h, "/admin/mapel/1/bobot", salah), http.StatusBadRequest,
			"Isi semua bobot 0,01 sampai 100", `action="/admin/mapel/1/bobot"`, `id="dlg-mapel-bobot" open data-buka-otomatis`)
	}
}
