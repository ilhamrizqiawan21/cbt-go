package halaman_test

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/sesi"
	"cbt-go/internal/ujian"
)

type ujianDuplikatPalsu struct {
	kelolaUjianPalsu
	asal uint64
	m    ujian.Masukan
	err  error
}

func (u *ujianDuplikatPalsu) Duplikat(_ context.Context, _ auth.Pelaku, asal uint64, m ujian.Masukan) (ujian.Ujian, error) {
	u.asal, u.m = asal, m
	return ujian.Ujian{ID: 9}, u.err
}

func TestUjian_Duplikat(t *testing.T) {
	mulai := time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC)
	u := ujian.Ujian{ID: 4, Judul: "UH IPA", Jenis: "PTS", MapelID: 2, DurasiMenit: 45, BatasPelanggaran: 6, Mulai: mulai, Selesai: mulai.Add(time.Hour)}
	k := &ujianDuplikatPalsu{kelolaUjianPalsu: kelolaUjianPalsu{daftar: []ujian.Ujian{u}, ambil: map[uint64]ujian.Ujian{4: u}}}
	d := depsStaf()
	d.KelolaUjian = k
	d.Mapel = &mapelPalsu{daftar: []master.Mapel{{ID: 2, Nama: "IPA"}, {ID: 3, Nama: "Fikih"}}}
	d.Kelas = &kelasPalsu{}
	h := siapkanRouter(t, d)

	body := ambilAdmin(h, "/admin/ujian?duplikat=4").Body.String()
	for _, s := range []string{`action="/admin/ujian/4/duplikat"`, "Duplikat ujian</h2>", `value="Salinan UH IPA"`, `name="durasi" type="number" inputmode="numeric" min="1" max="480" required value="45"`, "Buat salinan"} {
		if !strings.Contains(body, s) {
			t.Errorf("dialog duplikat tidak memuat %q", s)
		}
	}
	dlg := body[strings.Index(body, `id="dlg-ujian-form"`):]
	if strings.Contains(dlg, ">Fikih</option>") || !strings.Contains(dlg, `name="mulai" type="datetime-local" required value=""`) {
		t.Error("mapel lain tidak boleh bisa dipilih dan jadwal harus dikosongkan")
	}

	isi := url.Values{"judul": {"Salinan"}, "mapel_id": {"3"}, "jenis": {"UH"}, "durasi": {"45"}, "mulai": {"2026-12-28T08:00"}, "selesai": {"2026-12-28T10:00"}}
	cekGalatForm(t, kirimAdmin(h, "/admin/ujian/4/duplikat", isi), http.StatusBadRequest, "Mapel salinan harus sama", `action="/admin/ujian/4/duplikat"`)
	if k.asal != 0 {
		t.Fatal("beda mapel tidak boleh sampai ke layanan")
	}
	isi.Set("mapel_id", "2")
	rec := kirimAdmin(h, "/admin/ujian/4/duplikat", isi)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/ujian/9?pesan=ujian-diduplikat" || k.asal != 4 || k.m.DurasiMenit != 45 {
		t.Fatalf("%d %q asal=%d %+v", rec.Code, rec.Header().Get("Location"), k.asal, k.m)
	}
	if rec := kirimAdmin(h, "/admin/ujian/77/duplikat", isi); rec.Code != http.StatusNotFound {
		t.Errorf("asal tidak ada: %d", rec.Code)
	}
}

type ruangKosongPalsu struct {
	ruangPalsu
	lepas uint64
	err   error
}

func (r *ruangKosongPalsu) LepasKursi(_ context.Context, _, siswa uint64) error {
	r.lepas = siswa
	return r.err
}
func (r *ruangKosongPalsu) KosongkanPenempatan(context.Context, uint64) (int, error) { return 2, r.err }

func TestRuang_Kosongkan(t *testing.T) {
	rp := &ruangKosongPalsu{}
	rp.daftar = []master.Ruang{{ID: 1, Nama: "R1", JumlahBangku: 2}}
	rp.ringkas.Ditempatkan = 1
	rp.denah = master.Denah{Ruang: rp.daftar[0], Bangku: []master.Bangku{{Nomor: 1, Kiri: &master.SiswaKursi{SiswaID: 6, Nama: "Nadia", Kursi: 1}}}}
	h := routerRuang(t, rp)
	if body := ambilAdmin(h, "/admin/ruang/1").Body.String(); !strings.Contains(body, `data-buka-dialog="dlg-lepas-kursi"`) || !strings.Contains(body, "js/kartu.js") {
		t.Error("denah harus punya tombol kosongkan dan skrip cetak")
	}
	loc := kirimAdmin(h, "/admin/ruang/lepas", url.Values{"siswa_id": {"6"}, "kembali": {"/admin/ruang/1"}}).Header().Get("Location")
	if loc != "/admin/ruang/1?pesan=kursi-lepas" || rp.lepas != 6 {
		t.Fatalf("lepas: %q %d", loc, rp.lepas)
	}
	if loc := kirimAdmin(h, "/admin/ruang/lepas", url.Values{"siswa_id": {"6"}, "kembali": {"//jahat.example"}}).Header().Get("Location"); loc != "/admin/ruang?pesan=kursi-lepas" {
		t.Errorf("redirect luar: %q", loc)
	}
	if loc := kirimAdmin(h, "/admin/ruang/kosongkan", nil).Header().Get("Location"); loc != "/admin/ruang?pesan=kursi-kosong" {
		t.Errorf("kosongkan: %q", loc)
	}
	rp.err = master.ErrPenempatanSaatUjian
	cekGalatForm(t, kirimAdmin(h, "/admin/ruang/kosongkan", nil), http.StatusConflict, "sedang mengerjakan ujian", `id="dlg-kosongkan" open data-buka-otomatis`)
}

type monitorRiwayatPalsu struct {
	monitorLengkapPalsu
	ditarik    [2]uint64
	errRiwayat error
}

func (m *monitorRiwayatPalsu) RiwayatPengumuman(context.Context, auth.Pelaku, uint64) ([]sesi.PengumumanTerkirim, error) {
	if m.errRiwayat != nil {
		return nil, m.errRiwayat
	}
	return []sesi.PengumumanTerkirim{{ID: 8, Pesan: "Sisa <10> menit", Oleh: "Budi", Pada: time.Now()}}, nil
}
func (m *monitorRiwayatPalsu) TarikPengumuman(_ context.Context, _ auth.Pelaku, u, id uint64) error {
	m.ditarik = [2]uint64{u, id}
	return m.errAksi
}

func TestPengumuman_RiwayatDiMonitor(t *testing.T) {
	m := &monitorRiwayatPalsu{}
	m.out = sesi.Monitor{UjianID: 3, Judul: "Ujian IPA"}
	d := depsStaf()
	d.Monitor = m
	h := siapkanRouter(t, d)
	body := ambilAdmin(h, "/admin/ujian/3/monitor").Body.String()
	if !strings.Contains(body, "Sisa &lt;10&gt; menit") || !strings.Contains(body, `data-aksi="/admin/ujian/3/pengumuman/8/tarik"`) {
		t.Error("riwayat pengumuman tidak tampil")
	}
	rec := kirimAdmin(h, "/admin/ujian/3/pengumuman/8/tarik", nil)
	if loc := rec.Header().Get("Location"); loc != "/admin/ujian/3/monitor?pengumuman=ditarik" || m.ditarik != [2]uint64{3, 8} {
		t.Fatalf("tarik: %q %v", loc, m.ditarik)
	}
	m.errAksi = sesi.ErrPengumumanTidakAda
	if rec := kirimAdmin(h, "/admin/ujian/3/pengumuman/8/tarik", nil); rec.Code != http.StatusNotFound {
		t.Errorf("sudah ditarik: %d", rec.Code)
	}
	m.errRiwayat = errors.New("db putus")
	if rec := ambilAdmin(h, "/admin/ujian/3/monitor"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ujian IPA") {
		t.Errorf("riwayat gagal harus tetap menampilkan monitor: %d", rec.Code)
	}
}

type guruImporPalsu struct {
	guruPalsu
	galat  []master.GalatBaris
	simpan []master.BarisImporGuru
}

func (g *guruImporPalsu) PratinjauImporGuru(_ context.Context, b []master.BarisImporGuru) (master.HasilImporGuru, error) {
	return master.HasilImporGuru{Valid: b, Galat: g.galat}, nil
}
func (g *guruImporPalsu) SimpanImporGuru(_ context.Context, _ uint64, b []master.BarisImporGuru, _ master.FormatImpor) ([]master.GuruTerimpor, master.HasilImporGuru, error) {
	g.simpan = b
	return []master.GuruTerimpor{{Nama: b[0].Nama, Username: b[0].Username, Sandi: "Rahasia123"}}, master.HasilImporGuru{}, nil
}

func TestGuru_Impor(t *testing.T) {
	g := &guruImporPalsu{}
	d := depsStaf()
	d.Guru = g
	h := siapkanRouter(t, d)
	unggah := func(nama, isi string) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("berkas", nama)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte(isi))
		_ = mw.Close()
		req := reqAdmin(http.MethodPost, "/admin/guru/impor", buf.String())
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for _, tuju := range []string{"/admin/guru/impor", "/admin/guru/impor/template.csv", "/admin/guru/impor/template.xlsx"} {
		if rec := ambilAdmin(h, tuju); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", tuju, rec.Code)
		}
	}
	for nama, isi := range map[string]string{"a.txt": "x", "a.csv": "nama\nAni\n", "b.csv": "nama,username\n"} {
		if rec := unggah(nama, isi); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `role="alert"`) {
			t.Errorf("%s: %d", nama, rec.Code)
		}
	}
	rec := unggah("guru.csv", "nama,username\nAni,ani\n")
	token := regexp.MustCompile(`name="token" value="([0-9a-f]{32})"`).FindStringSubmatch(rec.Body.String())
	if rec.Code != http.StatusOK || token == nil {
		t.Fatalf("pratinjau %d tanpa token", rec.Code)
	}
	rec = kirimAdmin(h, "/admin/guru/impor/simpan", url.Values{"token": {token[1]}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Rahasia123") || rec.Header().Get("Cache-Control") != "no-store" || len(g.simpan) != 1 {
		t.Fatalf("simpan %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if loc := kirimAdmin(h, "/admin/guru/impor/simpan", url.Values{"token": {token[1]}}).Header().Get("Location"); loc != "/admin/guru/impor?pesan=impor-kedaluwarsa" {
		t.Errorf("token dipakai ulang: %q", loc)
	}
	g.galat = []master.GalatBaris{{Baris: 2, Kolom: "username", Pesan: "username sudah dipakai"}}
	if body := unggah("guru.csv", "nama,username\nAni,ani\n").Body.String(); !strings.Contains(body, "username sudah dipakai") || strings.Contains(body, `name="token"`) {
		t.Error("pratinjau bergalat tidak boleh bisa disimpan")
	}
}
