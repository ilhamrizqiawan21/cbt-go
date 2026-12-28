package apisiswa_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"cbt-go/internal/apisiswa"
	"cbt-go/internal/auth"
	"cbt-go/internal/httpx"
	"cbt-go/internal/perangkat"
)

type buktiUji struct {
	bukti    *apisiswa.Bukti
	mux      *http.ServeMux
	tandai   []uint64
	rantai   [][]byte
	tantang  []byte
	hasil    error
	kini     time.Time
	layanan  *layananTiruan
	errTanda error
}

func siapBukti(wajib bool) *buktiUji {
	u := &buktiUji{kini: time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC), layanan: &layananTiruan{}}
	u.bukti = &apisiswa.Bukti{
		Wajib: wajib,
		Tandai: func(_ context.Context, id uint64) error {
			u.tandai = append(u.tandai, id)
			return u.errTanda
		},
		Jam: func() time.Time { return u.kini },
		Periksa: func(rantai [][]byte, tantangan []byte) error {
			u.rantai, u.tantang = rantai, tantangan
			return u.hasil
		},
	}
	u.mux = http.NewServeMux()
	apisiswa.Pasang(u.mux, apisiswa.Deps{Sesi: u.layanan, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Bukti: u.bukti})
	return u
}

func (u *buktiUji) nonce(t *testing.T, p *auth.Pelaku) string {
	t.Helper()
	w := minta(u.mux, "POST", "/api/aplikasi/tantangan", "", "", p)
	if w.Code != http.StatusOK {
		t.Fatalf("tantangan: %d %s", w.Code, w.Body.String())
	}
	cacheUji(t, w)
	var v struct{ Nonce string }
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || len(v.Nonce) < 40 {
		t.Fatalf("nonce %q err %v", v.Nonce, err)
	}
	return v.Nonce
}

const badanRantai = `{"rantai":["AQID","BAUG"]}`

func TestAPI_BuktiLolos(t *testing.T) {
	t.Parallel()
	u := siapBukti(true)
	p := &auth.Pelaku{ID: 301, SesiID: 77, Peran: auth.PeranSiswa, Jenis: "hp", Aplikasi: "1.1.0"}
	n := u.nonce(t, p)
	w := minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p)
	if w.Code != http.StatusNoContent {
		t.Fatalf("bukti: %d %s", w.Code, w.Body.String())
	}
	if len(u.tandai) != 1 || u.tandai[0] != 77 {
		t.Fatalf("tandai %v, ingin [77]", u.tandai)
	}
	if len(u.rantai) != 2 || !bytes.Equal(u.rantai[0], []byte{1, 2, 3}) {
		t.Fatalf("rantai %v", u.rantai)
	}
	// Tantangan terikat asal server (Host request httptest = example.com, http).
	if !bytes.Equal(u.tantang, perangkat.TantanganBukti("example.com:80", n)) {
		t.Fatal("tantangan tidak diturunkan dari asal server + nonce")
	}
	// Sekali pakai: kiriman ulang tanpa tantangan baru ditolak.
	galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p), http.StatusConflict, httpx.KodeKonflik)
}

func TestAPI_BuktiDitolak(t *testing.T) {
	t.Parallel()
	p := &auth.Pelaku{ID: 302, SesiID: 78, Peran: auth.PeranSiswa, Jenis: "hp", Aplikasi: "1.1.0"}

	t.Run("tanpa tantangan", func(t *testing.T) {
		u := siapBukti(true)
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p), http.StatusConflict, httpx.KodeKonflik)
	})
	t.Run("tantangan sesi lain", func(t *testing.T) {
		u := siapBukti(true)
		lain := *p
		lain.SesiID = 79
		u.nonce(t, &lain)
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p), http.StatusConflict, httpx.KodeKonflik)
	})
	t.Run("kedaluwarsa", func(t *testing.T) {
		u := siapBukti(true)
		u.nonce(t, p)
		u.kini = u.kini.Add(apisiswa.UmurTantanganBukti + time.Second)
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p), http.StatusConflict, httpx.KodeKonflik)
	})
	t.Run("verifikasi gagal", func(t *testing.T) {
		u := siapBukti(true)
		u.hasil = &perangkat.GalatBukti{Alasan: perangkat.BuktiBoot, Detail: "rincian-internal-xyz"}
		u.nonce(t, p)
		w := minta(u.mux, "POST", "/api/aplikasi/bukti", badanRantai, "application/json", p)
		galatUji(t, w, http.StatusForbidden, httpx.KodeTerlarang)
		if bytes.Contains(w.Body.Bytes(), []byte("rincian-internal-xyz")) {
			t.Fatal("rincian teknis bocor ke respons")
		}
		if len(u.tandai) != 0 {
			t.Fatal("gagal tidak boleh menandai sesi")
		}
	})
	t.Run("base64 rusak", func(t *testing.T) {
		u := siapBukti(true)
		u.nonce(t, p)
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", `{"rantai":["%%%"]}`, "application/json", p), http.StatusBadRequest, httpx.KodeTidakValid)
	})
	t.Run("rantai kosong", func(t *testing.T) {
		u := siapBukti(true)
		u.nonce(t, p)
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/bukti", `{"rantai":[]}`, "application/json", p), http.StatusBadRequest, httpx.KodeTidakValid)
	})
	t.Run("staf", func(t *testing.T) {
		u := siapBukti(true)
		w := minta(u.mux, "POST", "/api/aplikasi/tantangan", "", "", &auth.Pelaku{ID: 1, Peran: auth.PeranAdmin})
		if w.Code != http.StatusForbidden {
			t.Fatalf("staf: %d", w.Code)
		}
	})
	t.Run("batas laju", func(t *testing.T) {
		u := siapBukti(true)
		for i := 0; i < apisiswa.BatasBuktiPerMenit; i++ {
			u.nonce(t, p)
		}
		galatUji(t, minta(u.mux, "POST", "/api/aplikasi/tantangan", "", "", p), http.StatusTooManyRequests, httpx.KodeTerlaluBanyak)
	})
}

func TestAPI_GerbangBukti(t *testing.T) {
	t.Parallel()
	belum := &auth.Pelaku{ID: 303, SesiID: 80, Peran: auth.PeranSiswa, Jenis: "laptop", DeviceHash: "d"}
	sudah := &auth.Pelaku{ID: 304, SesiID: 81, Peran: auth.PeranSiswa, Jenis: "hp", DeviceHash: "d", Aplikasi: "1.1.0", AplikasiTerverifikasi: true}
	for _, rt := range ruteSemua {
		t.Run(rt.nama, func(t *testing.T) {
			u := siapBukti(true)
			galatUji(t, minta(u.mux, rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", belum), http.StatusForbidden, httpx.KodeTerlarang)
			if u.layanan.calls != 0 {
				t.Fatalf("layanan dipanggil %d kali untuk sesi belum terbukti", u.layanan.calls)
			}
			if w := minta(u.mux, rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", sudah); w.Code == http.StatusForbidden {
				t.Fatalf("sesi terbukti ditolak: %s", w.Body.String())
			}
			// Mode ua: gerbang API tidak aktif (perilaku EB-03).
			ua := siapBukti(false)
			if w := minta(ua.mux, rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", belum); w.Code == http.StatusForbidden {
				t.Fatalf("mode ua menolak: %s", w.Body.String())
			}
		})
	}
}

// G-135: API sesi menerima browser laptop hanya di alamat khusus laptop.
func TestAPI_GerbangAlamatLaptop(t *testing.T) {
	t.Parallel()
	laptop := &auth.Pelaku{ID: 303, SesiID: 80, Peran: auth.PeranSiswa, Jenis: "laptop", DeviceHash: "d"}
	hp := &auth.Pelaku{ID: 305, SesiID: 82, Peran: auth.PeranSiswa, Jenis: "hp", DeviceHash: "d"}
	for _, rt := range ruteSemua {
		t.Run(rt.nama, func(t *testing.T) {
			u := siapBukti(true)
			khusus := perangkat.TandaiAlamatLaptop(u.mux)
			url := "/api/sesi/5/" + rt.akhir
			galatUji(t, minta(khusus, rt.method, url, rt.body, "application/json", hp), http.StatusForbidden, httpx.KodeTerlarang)
			galatUji(t, minta(u.mux, rt.method, url, rt.body, "application/json", laptop), http.StatusForbidden, httpx.KodeTerlarang)
			if u.layanan.calls != 0 {
				t.Fatalf("layanan dipanggil %d kali untuk permintaan yang ditolak", u.layanan.calls)
			}
			if w := minta(khusus, rt.method, url, rt.body, "application/json", laptop); w.Code == http.StatusForbidden {
				t.Fatalf("laptop di alamat laptop ditolak: %s", w.Body.String())
			}
		})
	}
}
