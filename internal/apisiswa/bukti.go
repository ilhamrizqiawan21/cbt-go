package apisiswa

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/batas"
	"cbt-go/internal/httpx"
	"cbt-go/internal/perangkat"
)

// Bukti APK asli (EB-07, G-127). Alur: halaman gerbang di APK meminta tantangan
// (POST /api/aplikasi/tantangan), APK membuat kunci Android Keystore dengan tantangan
// perangkat.TantanganBukti(asal server, nonce), lalu halaman mengirim rantai sertifikatnya
// (POST /api/aplikasi/bukti). Lolos = sesi_login ditandai terverifikasi.
type Bukti struct {
	// Wajib: /api/sesi/* menolak sesi siswa yang belum terverifikasi (BUKTI_APLIKASI=wajib).
	Wajib  bool
	Aturan perangkat.AturanBukti
	Tandai func(ctx context.Context, sesiLoginID uint64) error
	Jam    func() time.Time
	// Periksa menggantikan perangkat.VerifikasiBukti di tes; nil = verifikasi sungguhan.
	Periksa func(rantai [][]byte, tantangan []byte) error

	mu        sync.Mutex
	tantangan map[uint64]tantanganBukti // per sesi_login.id; sekali pakai
}

type tantanganBukti struct {
	nonce       string
	kedaluwarsa time.Time
}

const (
	// UmurTantanganBukti: cukup untuk pembuatan kunci di HP lambat (hingga belasan detik).
	UmurTantanganBukti = 2 * time.Minute
	BatasBodyBukti     = 64 << 10
	// BatasBuktiPerMenit per siswa, gabungan tantangan dan bukti.
	BatasBuktiPerMenit = 10
	maksTantanganAktif = 10000
)

// PesanWajibAplikasi dipakai gerbang API dan halaman.
const PesanWajibAplikasi = "Ujian hanya bisa dikerjakan lewat aplikasi ujian sekolah yang sudah diperiksa."

func (b *Bukti) kini() time.Time {
	if b.Jam != nil {
		return b.Jam()
	}
	return time.Now()
}

// terbitkan membuat nonce baru untuk sesi login, mengganti yang lama.
func (b *Bukti) terbitkan(sesiLoginID uint64) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	nonce := base64.RawURLEncoding.EncodeToString(raw[:])
	kini := b.kini()
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tantangan == nil {
		b.tantangan = make(map[uint64]tantanganBukti)
	}
	if len(b.tantangan) >= maksTantanganAktif {
		for id, t := range b.tantangan {
			if kini.After(t.kedaluwarsa) {
				delete(b.tantangan, id)
			}
		}
	}
	b.tantangan[sesiLoginID] = tantanganBukti{nonce: nonce, kedaluwarsa: kini.Add(UmurTantanganBukti)}
	return nonce, nil
}

// ambil mengembalikan nonce yang masih berlaku lalu menghapusnya (sekali pakai).
func (b *Bukti) ambil(sesiLoginID uint64) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	t, ada := b.tantangan[sesiLoginID]
	delete(b.tantangan, sesiLoginID)
	if !ada || b.kini().After(t.kedaluwarsa) {
		return "", false
	}
	return t.nonce, true
}

// pesanAlasan: teks untuk siswa per kelompok kegagalan, tanpa rincian teknis.
var pesanAlasan = map[perangkat.AlasanBukti]string{
	perangkat.BuktiTantangan: "Pemeriksaan kedaluwarsa. Coba lagi.",
	perangkat.BuktiTingkat:   "HP ini tidak memiliki chip keamanan yang dibutuhkan. Kerjakan ujian dengan HP lain.",
	perangkat.BuktiBoot:      "Sistem HP ini sudah diubah (bootloader terbuka atau ROM modifikasi). Kerjakan ujian dengan HP lain.",
	perangkat.BuktiAplikasi:  "Aplikasi ini bukan aplikasi ujian resmi sekolah. Pasang ulang dari halaman unduh sekolah.",
	perangkat.BuktiDicabut:   "Kunci keamanan HP ini sudah dicabut Google. Kerjakan ujian dengan HP lain.",
}

const pesanBuktiUmum = "HP atau aplikasi ini tidak lolos pemeriksaan keamanan. Kerjakan ujian dengan HP lain atau hubungi pengawas."

func (a api) pasangBukti(pasang func(string, http.HandlerFunc)) {
	b := a.Bukti
	laju := batas.BaruLaju(BatasBuktiPerMenit, jendelaBatasLaju, nil)
	dibatasi := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			pelaku, _ := auth.PelakuDari(r.Context())
			if sisa := laju.Ambil(strconv.FormatUint(pelaku.ID, 10)); sisa > 0 {
				tulisTunggu(w, sisa)
				httpx.TulisGalat(w, http.StatusTooManyRequests, httpx.KodeTerlaluBanyak, "Terlalu banyak percobaan. Tunggu sebentar.")
				return
			}
			next(w, r)
		}
	}
	pasang("POST /api/aplikasi/tantangan", dibatasi(func(w http.ResponseWriter, r *http.Request) {
		pelaku, _ := auth.PelakuDari(r.Context())
		nonce, err := b.terbitkan(pelaku.SesiID)
		if err != nil {
			a.galat(w, r, err)
			return
		}
		httpx.TulisJSON(w, http.StatusOK, map[string]string{"nonce": nonce})
	}))
	pasang("POST /api/aplikasi/bukti", dibatasi(func(w http.ResponseWriter, r *http.Request) {
		pelaku, _ := auth.PelakuDari(r.Context())
		var in struct {
			Rantai []string `json:"rantai"`
		}
		if err := httpx.BacaJSON(w, r, &in, BatasBodyBukti); err != nil {
			a.galat(w, r, err)
			return
		}
		nonce, ada := b.ambil(pelaku.SesiID)
		if !ada {
			httpx.TulisGalat(w, http.StatusConflict, httpx.KodeKonflik, pesanAlasan[perangkat.BuktiTantangan])
			return
		}
		if len(in.Rantai) == 0 || len(in.Rantai) > perangkat.MaksRantaiBukti {
			httpx.TulisGalat(w, http.StatusBadRequest, httpx.KodeTidakValid, "Rantai sertifikat tidak sah")
			return
		}
		rantai := make([][]byte, len(in.Rantai))
		for i, s := range in.Rantai {
			der, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				httpx.TulisGalat(w, http.StatusBadRequest, httpx.KodeTidakValid, "Rantai sertifikat tidak sah")
				return
			}
			rantai[i] = der
		}
		asal := perangkat.AsalServer(r.Host, httpx.HTTPS(r))
		tantangan := perangkat.TantanganBukti(asal, nonce)
		var err error
		if b.Periksa != nil {
			err = b.Periksa(rantai, tantangan)
		} else {
			err = perangkat.VerifikasiBukti(rantai, tantangan, b.Aturan, b.kini())
		}
		var gb *perangkat.GalatBukti
		if errors.As(err, &gb) {
			if a.Log != nil {
				a.Log.Warn("bukti aplikasi ditolak", "siswa_id", pelaku.ID, "sesi_login", pelaku.SesiID, "alasan", string(gb.Alasan), "detail", gb.Detail, slog.String("ua_aplikasi", pelaku.Aplikasi))
			}
			pesan, ada := pesanAlasan[gb.Alasan]
			if !ada {
				pesan = pesanBuktiUmum
			}
			httpx.TulisGalat(w, http.StatusForbidden, httpx.KodeTerlarang, pesan)
			return
		}
		if err != nil {
			a.galat(w, r, err)
			return
		}
		if err := b.Tandai(r.Context(), pelaku.SesiID); err != nil {
			a.galat(w, r, err)
			return
		}
		if a.Log != nil {
			a.Log.Info("bukti aplikasi lolos", "siswa_id", pelaku.ID, "sesi_login", pelaku.SesiID)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

// gerbangBukti menolak API sesi untuk siswa yang belum lolos bukti (mode wajib), sehingga
// login dari browser biasa tidak dapat mengambil alih sesi ujian lewat API. Pengecualian:
// laptop yang masuk lewat alamat khusus laptop (G-135).
func (a api) gerbangBukti(next http.HandlerFunc) http.HandlerFunc {
	if a.Bukti == nil || !a.Bukti.Wajib {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		pelaku, _ := auth.PelakuDari(r.Context())
		if !pelaku.AplikasiTerverifikasi && !perangkat.LaptopSekolah(r.Context(), pelaku.Jenis, pelaku.Aplikasi) {
			httpx.TulisGalat(w, http.StatusForbidden, httpx.KodeTerlarang, PesanWajibAplikasi)
			return
		}
		next(w, r)
	}
}
