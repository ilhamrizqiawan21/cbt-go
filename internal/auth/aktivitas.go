package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"cbt-go/internal/audit"
)

// CatatKeluar mencatat logout pelaku ke log_aktivitas (AU-14). Kegagalan hanya dicatat ke logger.
func CatatKeluar(ctx context.Context, ex audit.Eksekutor, p Pelaku, ip string) {
	if ex == nil {
		return
	}
	e := audit.Entri{Aksi: audit.AksiLogout, ObjekID: int64(p.ID), IP: ip, Detail: map[string]any{"peran": string(p.Peran)}}
	if p.Peran == PeranSiswa {
		e.Objek = "siswa"
	} else {
		e.Objek = "pengguna"
		e.PenggunaID = int64(p.ID)
	}
	tulisAktivitas(ctx, ex, e)
}

func catatMasukBerhasil(ctx context.Context, conn *sql.DB, objek string, id uint64, peran, ip string) {
	if conn == nil {
		return
	}
	e := audit.Entri{Aksi: audit.AksiLoginBerhasil, Objek: objek, ObjekID: int64(id), IP: ip, Detail: map[string]any{"peran": peran}}
	if objek == "pengguna" {
		e.PenggunaID = int64(id)
	}
	tulisAktivitas(ctx, conn, e)
}

// catatMasukGagal sengaja tanpa id akun dan tanpa input pengguna: kolom username/NIS bisa berisi PIN
// atau sandi yang salah ketik. terkunci true berarti kegagalan ini memicu penguncian AU-13.
func catatMasukGagal(ctx context.Context, conn *sql.DB, jenis string, err error, terkunci bool, ip string) {
	if conn == nil {
		return
	}
	alasan := "kredensial"
	if errors.Is(err, ErrAkunNonaktif) {
		alasan = "nonaktif"
	}
	if errors.Is(err, ErrSesiAktifDiPerangkatLain) {
		alasan = "sesi_aktif_perangkat_lain"
	}
	detail := map[string]any{"peran": jenis, "alasan": alasan}
	tulisAktivitas(ctx, conn, audit.Entri{Aksi: audit.AksiLoginGagal, IP: ip, Detail: detail})
	if terkunci {
		tulisAktivitas(ctx, conn, audit.Entri{Aksi: audit.AksiLoginTerkunci, IP: ip, Detail: detail})
	}
}

// tulisAktivitas tidak pernah menggagalkan login: galat tulis hanya masuk logger.
func tulisAktivitas(ctx context.Context, ex audit.Eksekutor, e audit.Entri) {
	if err := audit.Catat(ctx, ex, e); err != nil {
		slog.Error("catat aktivitas login", "aksi", string(e.Aksi), "err", err)
	}
}
