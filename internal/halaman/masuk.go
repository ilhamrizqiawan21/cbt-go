package halaman

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/perangkat"
)

func dariAplikasi(r *http.Request) bool {
	return perangkat.Aplikasi(r.UserAgent()) != ""
}

type dataLogin struct {
	Judul    string
	Username string
	Galat    string
}

func tujuanBeranda(peran auth.Peran) string {
	if peran == auth.PeranGuru {
		return "/guru"
	}
	return "/admin"
}

func ipDariRequest(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func tanganiRoot(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p, ok := auth.PelakuDari(r.Context()); ok {
			tujuan := "/login"
			switch p.Peran {
			case auth.PeranAdmin, auth.PeranGuru:
				tujuan = tujuanBeranda(p.Peran)
			case auth.PeranSiswa:
				tujuan = "/siswa"
			}
			http.Redirect(w, r, tujuan, http.StatusSeeOther)
			return
		}
		if dariAplikasi(r) {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}
		if err := d.Renderer.Render(w, http.StatusOK, "landing", dataLogin{Judul: "Portal ujian"}); err != nil && d.Log != nil {
			d.Log.Error("render halaman depan", "err", err)
		}
	}
}

func tanganiLoginGet(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pelaku, ok := auth.PelakuDari(r.Context()); ok {
			if pelaku.Peran == auth.PeranAdmin || pelaku.Peran == auth.PeranGuru {
				http.Redirect(w, r, tujuanBeranda(pelaku.Peran), http.StatusSeeOther)
				return
			}
		}
		if dariAplikasi(r) {
			http.Redirect(w, r, "/siswa/login", http.StatusSeeOther)
			return
		}
		if err := d.Renderer.Render(w, http.StatusOK, "login", dataLogin{Judul: "Masuk"}); err != nil && d.Log != nil {
			d.Log.Error("render login", "err", err)
		}
	}
}

func tanganiLoginPost(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			d.Renderer.Galat(w, http.StatusBadRequest)
			return
		}
		username := r.PostFormValue("username")
		sandi := r.PostFormValue("sandi")

		var tokenLama string
		if c, err := r.Cookie(auth.NamaCookie); err == nil {
			tokenLama = c.Value
		}

		terbit, peran, err := d.Masuk(r.Context(), auth.MasukStafInput{
			Username:  username,
			Sandi:     sandi,
			UserAgent: r.UserAgent(),
			IP:        ipDariRequest(r),
			TokenLama: tokenLama,
		})
		if err == nil {
			auth.TulisCookie(w, terbit, d.CookieAman)
			http.Redirect(w, r, tujuanBeranda(peran), http.StatusSeeOther)
			return
		}

		if errors.Is(err, auth.ErrKredensialSalah) || errors.Is(err, auth.ErrAkunNonaktif) {
			_ = d.Renderer.Render(w, http.StatusUnauthorized, "login", dataLogin{
				Judul:    "Masuk",
				Username: username,
				Galat:    "Username atau kata sandi salah",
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
			_ = d.Renderer.Render(w, http.StatusTooManyRequests, "login", dataLogin{
				Judul:    "Masuk",
				Username: username,
				Galat:    fmt.Sprintf("Terlalu banyak percobaan. Coba lagi dalam %d detik.", detik),
			})
			return
		}

		if d.Log != nil {
			d.Log.Error("login staf gagal", "err", err)
		}
		d.Renderer.Galat(w, http.StatusInternalServerError)
	}
}

func tanganiLogoutPost(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tujuan := "/login"
		if dariAplikasi(r) {
			tujuan = "/siswa/login"
		}
		if pelaku, ok := auth.PelakuDari(r.Context()); ok {
			if pelaku.Peran == auth.PeranSiswa {
				tujuan = "/siswa/login"
			}
			auth.CatatKeluar(r.Context(), d.Aktivitas, pelaku, ipDariRequest(r))
		}
		if c, err := r.Cookie(auth.NamaCookie); err == nil && c.Value != "" && d.Penyimpan != nil {
			if err := d.Penyimpan.Hapus(r.Context(), c.Value); err != nil && d.Log != nil {
				d.Log.Error("hapus sesi logout", "err", err)
			}
		}
		auth.HapusCookie(w, d.CookieAman)
		http.Redirect(w, r, tujuan, http.StatusSeeOther)
	}
}
