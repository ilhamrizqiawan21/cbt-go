package halaman

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"cbt-go/internal/auth"
)

type dataSiswaLogin struct {
	Judul    string
	NIS      string
	Galat    string
	Aplikasi bool
}

func tanganiSiswaLoginGet(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pelaku, ok := auth.PelakuDari(r.Context()); ok && pelaku.Peran == auth.PeranSiswa {
			http.Redirect(w, r, "/siswa", http.StatusSeeOther)
			return
		}
		if err := d.Renderer.Render(w, http.StatusOK, "siswa-login", dataSiswaLogin{Judul: "Masuk Siswa", Aplikasi: dariAplikasi(r)}); err != nil && d.Log != nil {
			d.Log.Error("render siswa login", "err", err)
		}
	}
}

func tanganiSiswaLoginPost(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		nis := r.PostFormValue("nis")
		pin := r.PostFormValue("pin")

		var tokenLama string
		if c, err := r.Cookie(auth.NamaCookie); err == nil {
			tokenLama = c.Value
		}

		terbit, err := d.MasukSiswa(r.Context(), auth.MasukSiswaInput{
			NIS:       nis,
			PIN:       pin,
			UserAgent: r.UserAgent(),
			IP:        ipDariRequest(r),
			TokenLama: tokenLama,
		})
		if err == nil {
			auth.TulisCookie(w, terbit, d.CookieAman)
			http.Redirect(w, r, "/siswa", http.StatusSeeOther)
			return
		}

		apk := dariAplikasi(r)
		if errors.Is(err, auth.ErrKredensialSalah) || errors.Is(err, auth.ErrAkunNonaktif) {
			_ = d.Renderer.Render(w, http.StatusUnauthorized, "siswa-login", dataSiswaLogin{
				Judul:    "Masuk Siswa",
				NIS:      nis,
				Galat:    "Nomor peserta atau PIN salah.",
				Aplikasi: apk,
			})
			return
		}

		if errors.Is(err, auth.ErrSesiAktifDiPerangkatLain) {
			_ = d.Renderer.Render(w, http.StatusConflict, "siswa-login", dataSiswaLogin{
				Judul:    "Masuk Siswa",
				NIS:      nis,
				Galat:    "Ujianmu sedang berjalan di perangkat lain. Bila perangkat itu mati atau terputus, tunggu sekitar 1 menit lalu masuk lagi. Bila bukan kamu yang sedang ujian, lapor ke pengawas.",
				Aplikasi: apk,
			})
			return
		}

		var gt *auth.GalatTunggu
		if errors.As(err, &gt) {
			detik := int64((gt.Sisa + time.Second - 1) / time.Second)
			if detik < 1 {
				detik = 1
			}
			w.Header().Set("Retry-After", strconv.FormatInt(detik, 10))
			_ = d.Renderer.Render(w, http.StatusTooManyRequests, "siswa-login", dataSiswaLogin{
				Judul:    "Masuk Siswa",
				NIS:      nis,
				Galat:    fmt.Sprintf("Terlalu banyak percobaan. Coba lagi dalam %d detik.", detik),
				Aplikasi: apk,
			})
			return
		}

		if d.Log != nil {
			d.Log.Error("login siswa gagal", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}
