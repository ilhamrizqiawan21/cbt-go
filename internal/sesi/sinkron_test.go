package sesi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/bank"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

type sinkronFixture struct {
	*mulaiFixture
	id   uint64
	soal []uint64
}

func sinkronBaru(t *testing.T, n int) *sinkronFixture {
	t.Helper()
	return sinkronDari(t, mulaiBaru(t), n)
}
func sinkronDari(t *testing.T, f *mulaiFixture, n int) *sinkronFixture {
	t.Helper()
	s := &sinkronFixture{mulaiFixture: f}
	for i := 1; i <= n; i++ {
		s.soal = append(s.soal, seedSoalMuat(t, f, i, "pg", "Soal sinkron", opsiPGMuat, `"A"`, "2"))
	}
	s.id = f.mulai(t).SesiID
	return s
}
func sinkronItem(id uint64, versi uint32, isi string) sesi.ItemJawaban {
	return sesi.ItemJawaban{SoalID: id, Versi: versi, Isi: json.RawMessage(isi)}
}
func sinkronKirim(t *testing.T, f *sinkronFixture, items ...sesi.ItemJawaban) sesi.HasilSinkron {
	t.Helper()
	out, err := f.l.Sinkron(context.Background(), f.p, f.id, items)
	if err != nil {
		t.Fatal(err)
	}
	if out.Sesi.SesiID != f.id || out.Sesi.UjianID != f.u || out.Sesi.Status != sesi.StatusSedangUjian {
		t.Fatalf("Info: %+v", out.Sesi)
	}
	return out
}
func sinkronAck(t *testing.T, out sesi.HasilSinkron, items []sesi.ItemJawaban, status ...sesi.StatusAck) {
	t.Helper()
	if len(out.Ack) != len(items) || len(status) != len(items) {
		t.Fatalf("ack=%+v, item=%+v", out.Ack, items)
	}
	for i, a := range out.Ack {
		if a.SoalID != items[i].SoalID || a.Versi != items[i].Versi || a.Status != status[i] {
			t.Fatalf("ack[%d]=%+v, ingin %s", i, a, status[i])
		}
	}
}
func sinkronBaca(t *testing.T, f *sinkronFixture, id uint64, versi uint32, isi string) {
	t.Helper()
	var v uint32
	var raw string
	if err := f.c.QueryRow("SELECT versi,isi FROM jawaban WHERE sesi_id=? AND soal_id=?", f.id, id).Scan(&v, &raw); err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(isi), &want); err != nil {
		t.Fatal(err)
	}
	if v != versi || !reflect.DeepEqual(got, want) {
		t.Fatalf("tersimpan v%d %s, ingin v%d %s", v, raw, versi, isi)
	}
}
func sinkronJumlah(t *testing.T, f *sinkronFixture, want int) {
	t.Helper()
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM jawaban WHERE sesi_id=?", f.id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Fatalf("baris=%d ingin %d", n, want)
	}
}

func TestSinkron_SimpanDanMuat(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 2)
	j := seedSoalMuat(t, f.mulaiFixture, 3, "menjodohkan", "Jodoh", opsiJodohMuat, `{"k1":"n1","k2":"n2"}`, "2")
	items := []sesi.ItemJawaban{sinkronItem(f.soal[0], 1, `"B"`), sinkronItem(j, 2, `{"k1":"n3"}`), sinkronItem(f.soal[1], 3, `null`)}
	sinkronAck(t, sinkronKirim(t, f, items...), items, sesi.AckOK, sesi.AckOK, sesi.AckOK)
	m, err := f.l.Muat(context.Background(), f.p, f.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		found := false
		for _, s := range m.Soal {
			if s.ID == item.SoalID {
				found = true
				if s.Versi != item.Versi {
					t.Fatal(s)
				}
				sinkronBaca(t, f, s.ID, item.Versi, string(item.Isi))
				var a, b any
				if err := json.Unmarshal(s.Jawaban, &a); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(item.Isi, &b); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(a, b) {
					t.Fatalf("Muat=%s", s.Jawaban)
				}
			}
		}
		if !found {
			t.Fatal("soal hilang")
		}
	}
}
func TestSinkron_UrutanTerbalikTidakMenimpa(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	id := f.soal[0]
	sinkronKirim(t, f, sinkronItem(id, 1, `"A"`))
	sinkronKirim(t, f, sinkronItem(id, 2, `"B"`))
	item := sinkronItem(id, 1, `"C"`)
	sinkronAck(t, sinkronKirim(t, f, item), []sesi.ItemJawaban{item}, sesi.AckBasi)
	sinkronBaca(t, f, id, 2, `"B"`)
}
func TestSinkron_VersiSamaIdempoten(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	item := sinkronItem(f.soal[0], 1, `"A"`)
	sinkronKirim(t, f, item)
	mulaiExec(t, f.c, "UPDATE jawaban SET diperbarui_pada='2001-01-01 00:00:00.123' WHERE sesi_id=?", f.id)
	sinkronAck(t, sinkronKirim(t, f, item), []sesi.ItemJawaban{item}, sesi.AckOK)
	var waktu time.Time
	if err := f.c.QueryRow("SELECT diperbarui_pada FROM jawaban WHERE sesi_id=?", f.id).Scan(&waktu); err != nil {
		t.Fatal(err)
	}
	if waktu.Year() != 2001 || waktu.Nanosecond() != 123000000 {
		t.Fatalf("timestamp berubah %v", waktu)
	}
	sinkronBaca(t, f, item.SoalID, 1, `"A"`)
}
func TestSinkron_ValidasiPerItem(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	j := seedSoalMuat(t, f.mulaiFixture, 2, "menjodohkan", "Jodoh", opsiJodohMuat, `{"k1":"n1","k2":"n2"}`, "2")
	e := seedSoalMuat(t, f.mulaiFixture, 3, "essay_kertas", "Essay", "", "", "2")
	var mapel uint64
	if err := f.c.QueryRow("SELECT mapel_id FROM ujian WHERE id=?", f.u).Scan(&mapel); err != nil {
		t.Fatal(err)
	}
	u := mulaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES (?,?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", "Ujian lain", mapel, f.g)
	lain := mulaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,kunci,bobot) VALUES (?,1,'pg',?,?,2)", u, "Soal lain", `"A"`)
	cases := []struct {
		nama string
		item sesi.ItemJawaban
		want sesi.StatusAck
	}{
		{"pg_E", sinkronItem(f.soal[0], 1, `"E"`), sesi.AckTidakSah},
		{"pg_angka", sinkronItem(f.soal[0], 2, `1`), sesi.AckTidakSah},
		{"kiri_asing", sinkronItem(j, 1, `{"asing":"n1"}`), sesi.AckTidakSah},
		{"kanan_asing", sinkronItem(j, 2, `{"k1":"asing"}`), sesi.AckTidakSah},
		{"essay_isi", sinkronItem(e, 1, `"A"`), sesi.AckTidakSah},
		{"essay_null", sinkronItem(e, 2, `null`), sesi.AckOK},
		{"ujian_lain", sinkronItem(lain, 1, `"A"`), sesi.AckTidakSah},
		{"tidak_ada", sinkronItem(999999, 1, `"A"`), sesi.AckTidakSah},
		{"id_nol", sinkronItem(0, 1, `"A"`), sesi.AckTidakSah},
		{"versi_nol", sinkronItem(f.soal[0], 0, `"A"`), sesi.AckTidakSah},
		{"isi_hilang", sinkronItem(f.soal[0], 3, ``), sesi.AckTidakSah},
		{"isi_besar", sinkronItem(f.soal[0], 4, `"`+strings.Repeat("A", sesi.MaksIsiJawaban)+`"`), sesi.AckTidakSah},
		{"json_rusak", sinkronItem(f.soal[0], 5, `{`), sesi.AckTidakSah},
		{"sah", sinkronItem(f.soal[0], 6, `"D"`), sesi.AckOK},
	}
	items := make([]sesi.ItemJawaban, len(cases))
	for i, c := range cases {
		items[i] = c.item
	}
	out := sinkronKirim(t, f, items...)
	if len(out.Ack) != len(cases) {
		t.Fatal(out)
	}
	for i, c := range cases {
		t.Run(c.nama, func(t *testing.T) { sinkronAck(t, sesi.HasilSinkron{Ack: out.Ack[i : i+1]}, items[i:i+1], c.want) })
	}
	sinkronJumlah(t, f, 2)
	sinkronBaca(t, f, f.soal[0], 6, `"D"`)
	sinkronBaca(t, f, e, 2, `null`)
}
func TestSinkron_DuplikatDalamBatch(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	id := f.soal[0]
	items := []sesi.ItemJawaban{sinkronItem(id, 1, `"A"`), sinkronItem(id, 3, `"B"`), sinkronItem(id, 2, `"C"`), sinkronItem(id, 3, `"D"`)}
	sinkronAck(t, sinkronKirim(t, f, items...), items, sesi.AckBasi, sesi.AckOK, sesi.AckBasi, sesi.AckBasi)
	sinkronBaca(t, f, id, 3, `"B"`)
}
func TestSinkron_Penolakan(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"hash_kosong", "101_item", "tidak_ada", "siswa_lain", "device_beda", "device_null", "selesai", "belum_mulai", "keluar_paksa", "urutan_device"} {
		t.Run(name, func(t *testing.T) {
			f := sinkronBaru(t, 1)
			p := f.p
			id := f.id
			items := []sesi.ItemJawaban{sinkronItem(f.soal[0], 1, `"A"`)}
			want := sesi.ErrSesiTidakAktif
			switch name {
			case "hash_kosong":
				p.DeviceHash = ""
				want = sesi.ErrInputTidakSah
			case "101_item":
				for len(items) < 101 {
					items = append(items, items[0])
				}
				want = sesi.ErrInputTidakSah
			case "tidak_ada":
				id += 1000
				want = sesi.ErrSesiTidakAda
			case "siswa_lain":
				p.SiswaID++
				p.DeviceHash = "asing"
				want = sesi.ErrSesiTidakAda
			case "device_beda":
				p.DeviceHash = "asing"
				want = sesi.ErrTokenLama
			case "device_null":
				mulaiExec(t, f.c, "UPDATE sesi_ujian SET device_token=NULL WHERE id=?", id)
				want = sesi.ErrTokenLama
			case "selesai":
				mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai' WHERE id=?", id)
				want = sesi.ErrSudahSelesai
			case "urutan_device":
				mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai',device_token=NULL WHERE id=?", id)
				want = sesi.ErrTokenLama
			default:
				mulaiExec(t, f.c, "UPDATE sesi_ujian SET status=? WHERE id=?", name, id)
			}
			out, err := f.l.Sinkron(context.Background(), p, id, items)
			if !errors.Is(err, want) || !reflect.DeepEqual(out, sesi.HasilSinkron{}) {
				t.Fatalf("%+v %v ingin %v", out, err, want)
			}
			sinkronJumlah(t, f, 0)
		})
	}
	t.Run("100_item", func(t *testing.T) {
		f := sinkronBaru(t, 100)
		items := make([]sesi.ItemJawaban, 100)
		for i, id := range f.soal {
			items[i] = sinkronItem(id, 1, `"A"`)
		}
		out := sinkronKirim(t, f, items...)
		for _, a := range out.Ack {
			if a.Status != sesi.AckOK {
				t.Fatal(a)
			}
		}
		sinkronJumlah(t, f, 100)
	})
	// Guard input harus berjalan sebelum ada akses ke pool.
	l := sesi.BaruLayananDB(nil, nil)
	if _, err := l.Sinkron(context.Background(), sesi.Perangkat{}, 1, nil); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
	if _, err := l.Sinkron(context.Background(), sesi.Perangkat{DeviceHash: "x"}, 1, make([]sesi.ItemJawaban, 101)); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestSinkron_TanpaTenggang(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama     string
		selisi   string // batas_waktu relatif terhadap NOW()
		diterima bool
	}{{"sebelum_batas", "+ INTERVAL 5 SECOND", true}, {"lewat_1_detik", "- INTERVAL 1 SECOND", false}, {"lewat_60_detik", "- INTERVAL 60 SECOND", false}} {
		t.Run(tc.nama, func(t *testing.T) {
			f := sinkronBaru(t, 1)
			mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW() "+tc.selisi+" WHERE id=?", f.id)
			item := sinkronItem(f.soal[0], 1, `"A"`)
			out, err := f.l.Sinkron(context.Background(), f.p, f.id, []sesi.ItemJawaban{item})
			if tc.diterima {
				if err != nil {
					t.Fatalf("%+v %v", out, err)
				}
				sinkronAck(t, out, []sesi.ItemJawaban{item}, sesi.AckOK)
				sinkronJumlah(t, f, 1)
				return
			}
			if !errors.Is(err, sesi.ErrWaktuHabis) {
				t.Fatal(err)
			}
			sinkronJumlah(t, f, 0)
		})
	}
}
func TestSinkron_Kosong(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	for _, items := range [][]sesi.ItemJawaban{nil, {}} {
		out := sinkronKirim(t, f, items...)
		if out.Ack == nil || len(out.Ack) != 0 {
			t.Fatalf("ack=%+v", out.Ack)
		}
		raw, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"ack":[]`) {
			t.Fatal(string(raw))
		}
		sinkronJumlah(t, f, 0)
	}
}
func TestSinkron_Paralel(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 10)
	rng := rand.New(rand.NewPCG(42, 77))
	urutan := rng.Perm(100)
	batches := make([][]sesi.ItemJawaban, 100)
	max := make([]uint32, 10)
	isi := func(v uint32) string { return fmt.Sprintf("%q", string(rune('A'+v%4))) }
	for i, v := range urutan {
		for j, id := range f.soal {
			versi := uint32(v*10 + j + 1)
			batches[i] = append(batches[i], sinkronItem(id, versi, isi(versi)))
			if versi > max[j] {
				max[j] = versi
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < 20; g++ {
		wg.Go(func() {
			<-start
			for b := 0; b < 5; b++ {
				items := batches[g*5+b]
				out, err := f.l.Sinkron(ctx, f.p, f.id, items)
				if err != nil {
					t.Error(err)
					continue
				}
				if len(out.Ack) != 10 {
					t.Error(out)
					continue
				}
				for i, a := range out.Ack {
					if a.SoalID != items[i].SoalID || a.Versi != items[i].Versi || (a.Status != sesi.AckOK && a.Status != sesi.AckBasi) {
						t.Error(a)
					}
				}
			}
		})
	}
	close(start)
	wg.Wait()
	for i, id := range f.soal {
		sinkronBaca(t, f, id, max[i], isi(max[i]))
	}
}
func TestSinkron_ParalelDenganSelesai(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	for i := 0; i < 20; i++ {
		if i > 0 {
			mulaiExec(t, f.c, "DELETE FROM sesi_ujian WHERE id=?", f.id)
			f.id = f.mulai(t).SesiID
		}
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		type hasil struct {
			out sesi.HasilSinkron
			err error
		}
		a := make(chan hasil, 1)
		b := make(chan error, 1)
		go func() {
			ready <- struct{}{}
			<-start
			out, err := f.l.Sinkron(ctx, f.p, f.id, []sesi.ItemJawaban{sinkronItem(f.soal[0], 1, `"A"`)})
			a <- hasil{out, err}
		}()
		go func() { ready <- struct{}{}; <-start; _, err := f.l.Selesai(ctx, f.p, f.id); b <- err }()
		<-ready
		<-ready
		close(start)
		sa, se := <-a, <-b
		if se != nil {
			t.Fatal(se)
		}
		var skor float64
		if err := f.c.QueryRow("SELECT skor_otomatis FROM sesi_ujian WHERE id=?", f.id).Scan(&skor); err != nil {
			t.Fatal(err)
		}
		if sa.err == nil {
			sinkronAck(t, sa.out, []sesi.ItemJawaban{sinkronItem(f.soal[0], 1, `"A"`)}, sesi.AckOK)
			sinkronJumlah(t, f, 1)
			if skor != 2 {
				t.Fatalf("ACK tetapi skor=%v", skor)
			}
		} else {
			if !errors.Is(sa.err, sesi.ErrSudahSelesai) {
				t.Fatal(sa.err)
			}
			sinkronJumlah(t, f, 0)
			if skor != 0 {
				t.Fatalf("ditolak tetapi skor=%v", skor)
			}
		}
	}
}
func TestSinkron_KueriTetap(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	f := sinkronDari(t, mulaiBaruDari(t, c), 100)
	for _, n := range []int{1, 100, 0} {
		items := make([]sesi.ItemJawaban, n)
		for i := range items {
			items[i] = sinkronItem(f.soal[i], uint32(n), `"A"`)
		}
		var out sesi.HasilSinkron
		var err error
		jumlah := h.Ukur(func() { out, err = f.l.Sinkron(context.Background(), f.p, f.id, items) })
		if err != nil {
			t.Fatal(err)
		}
		want := int64(5)
		if n == 0 {
			want = 2
		}
		if jumlah != want {
			t.Fatalf("batch %d: %d statement ingin %d", n, jumlah, want)
		}
		for _, a := range out.Ack {
			if a.Status != sesi.AckOK {
				t.Fatal(a)
			}
		}
		t.Logf("batch %d = %d statement", n, jumlah)
	}
	sinkronJumlah(t, f, 100)
}

func TestSinkron_BatasIsiSah(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama    string
		panjang int
		want    sesi.StatusAck
	}{
		{"tepat_batas", sesi.MaksIsiJawaban, sesi.AckOK},
		{"lebih_satu_byte", sesi.MaksIsiJawaban + 1, sesi.AckTidakSah},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			f := sinkronBaru(t, 1)
			isi := `"A"` + strings.Repeat(" ", tc.panjang-len(`"A"`))
			if len(isi) != tc.panjang || !json.Valid([]byte(isi)) {
				t.Fatal("fixture ukuran/JSON tidak sah")
			}
			if err := bank.ValidasiJawaban(bank.TipePG, nil, json.RawMessage(isi)); err != nil {
				t.Fatalf("fixture harus sah tanpa batas ukuran: %v", err)
			}
			item := sinkronItem(f.soal[0], 1, isi)
			sinkronAck(t, sinkronKirim(t, f, item), []sesi.ItemJawaban{item}, tc.want)
			if tc.want == sesi.AckOK {
				sinkronBaca(t, f, item.SoalID, 1, `"A"`)
				sinkronJumlah(t, f, 1)
			} else {
				sinkronJumlah(t, f, 0)
			}
		})
	}
}

func TestSinkron_KonflikVersiSama(t *testing.T) {
	t.Parallel()
	f := sinkronBaru(t, 1)
	id := f.soal[0]
	sinkronKirim(t, f, sinkronItem(id, 1, `"A"`))
	item := sinkronItem(id, 1, `"B"`)
	sinkronAck(t, sinkronKirim(t, f, item), []sesi.ItemJawaban{item}, sesi.StatusAck("konflik"))
	sinkronBaca(t, f, id, 1, `"A"`)
	item.Versi++
	sinkronAck(t, sinkronKirim(t, f, item), []sesi.ItemJawaban{item}, sesi.AckOK)
	sinkronBaca(t, f, id, 2, `"B"`)
}

func TestSinkron_BatasWaktuTepat(t *testing.T) {
	f := sinkronBaru(t, 1)
	f.c.SetMaxOpenConns(1)
	mulaiExec(t, f.c, "SET timestamp=UNIX_TIMESTAMP(NOW())")
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW() WHERE id=?", f.id)
	_, err := f.l.Sinkron(context.Background(), f.p, f.id, []sesi.ItemJawaban{sinkronItem(f.soal[0], 1, `"A"`)})
	if !errors.Is(err, sesi.ErrWaktuHabis) {
		t.Fatalf("jawaban tepat saat waktu habis harus ditolak: %v", err)
	}
}
