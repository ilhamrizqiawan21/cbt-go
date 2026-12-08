package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"cbt-go/internal/galat"
)

const (
	KodeWaktuHabis     = "waktu_habis"
	KodeSudahSelesai   = "sudah_selesai"
	KodeTidakDitemukan = "tidak_ditemukan"  // 404
	KodeBelumMasuk     = "belum_masuk"      // 401
	KodeTerlarang      = "terlarang"        // 403
	KodeTidakValid     = "tidak_valid"      // 400
	KodeKonflik        = "konflik"          // 409
	KodeSesiTidakAktif = "sesi_tidak_aktif" // 403
	KodeTokenLama      = "token_lama"       // 409
	KodeTerlaluBesar   = "terlalu_besar"    // 413
	KodeJenisKonten    = "jenis_konten"     // 415
	KodeTerlaluBanyak  = "terlalu_banyak"   // 429
	KodeInternal       = "internal"         // 500
)

type detailGalat struct {
	Kode  string `json:"kode"`
	Pesan string `json:"pesan"`
}

type responGalat struct {
	Error detailGalat `json:"error"`
}

// GalatBaca merepresentasikan kegagalan membaca body JSON dari klien.
type GalatBaca struct {
	Status int
	Kode   string
	Pesan  string
}

func (g *GalatBaca) Error() string {
	return g.Pesan
}

// TulisJSON menulis respons JSON dengan status dan Content-Type standar.
func TulisJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// TulisGalat menulis respons error JSON dengan bentuk {"error":{"kode":...,"pesan":...}}.
func TulisGalat(w http.ResponseWriter, status int, kode, pesan string) {
	TulisJSON(w, status, responGalat{
		Error: detailGalat{
			Kode:  kode,
			Pesan: pesan,
		},
	})
}

var petaGalatDomain = []struct {
	target error
	status int
	kode   string
	pesan  string
}{
	{galat.ErrTidakDitemukan, http.StatusNotFound, KodeTidakDitemukan, "Data tidak ditemukan"},
	{galat.ErrWaktuHabis, http.StatusForbidden, KodeWaktuHabis, "Waktu ujian sudah habis"},
	{galat.ErrSudahSelesai, http.StatusConflict, KodeSudahSelesai, "Ujian ini sudah selesai"},
	{galat.ErrTerlarang, http.StatusForbidden, KodeTerlarang, "Akses ditolak"},
	{galat.ErrKonflik, http.StatusConflict, KodeKonflik, "Terjadi konflik data"},
	{galat.ErrSesiTidakAktif, http.StatusForbidden, KodeSesiTidakAktif, "Sesi ujian tidak aktif"},
	{galat.ErrTokenLama, http.StatusConflict, KodeTokenLama, "Sesi telah berpindah ke perangkat lain"},
	{galat.ErrTerlaluBanyak, http.StatusTooManyRequests, KodeTerlaluBanyak, "Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi"},
}

// TulisGalatDomain memetakan error domain ke status HTTP dan kode error yang seragam.
func TulisGalatDomain(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	if errors.Is(err, galat.ErrTidakValid) {
		TulisGalat(w, http.StatusBadRequest, KodeTidakValid, err.Error())
		return
	}
	for _, p := range petaGalatDomain {
		if errors.Is(err, p.target) {
			TulisGalat(w, p.status, p.kode, p.pesan)
			return
		}
	}
	if log != nil {
		path := ""
		if r != nil && r.URL != nil {
			path = r.URL.Path
		}
		log.Error("galat internal", "err", err, "path", path)
	}
	TulisGalat(w, http.StatusInternalServerError, KodeInternal, "Terjadi kesalahan pada server")
}

// BacaJSON memvalidasi Content-Type, batas ukuran body, dan mendekode satu objek JSON secara ketat.
func BacaJSON(w http.ResponseWriter, r *http.Request, v any, batasByte int64) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return &GalatBaca{
			Status: http.StatusUnsupportedMediaType,
			Kode:   KodeJenisKonten,
			Pesan:  "Content-Type harus application/json",
		}
	}

	if batasByte > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, batasByte)
	}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		return petakanGalatDecode(err)
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				return &GalatBaca{
					Status: http.StatusRequestEntityTooLarge,
					Kode:   KodeTerlaluBesar,
					Pesan:  "Ukuran data melebihi batas",
				}
			}
		}
		return &GalatBaca{
			Status: http.StatusBadRequest,
			Kode:   KodeTidakValid,
			Pesan:  "Body hanya boleh berisi satu nilai JSON",
		}
	}
	return nil
}

func petakanGalatDecode(err error) *GalatBaca {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return &GalatBaca{
			Status: http.StatusRequestEntityTooLarge,
			Kode:   KodeTerlaluBesar,
			Pesan:  "Ukuran data melebihi batas",
		}
	}
	return &GalatBaca{
		Status: http.StatusBadRequest,
		Kode:   KodeTidakValid,
		Pesan:  "Format JSON tidak valid",
	}
}
