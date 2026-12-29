package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"cbt-go/internal/batas"
)

// GalatTunggu menandai permintaan login ditolak sementara oleh pembatas laju.
type GalatTunggu struct {
	Sisa time.Duration
}

func (g *GalatTunggu) Error() string {
	detik := int64((g.Sisa + time.Second - 1) / time.Second)
	if detik < 1 {
		detik = 1
	}
	return fmt.Sprintf("terlalu banyak percobaan login, coba lagi dalam %d detik", detik)
}

func (g *GalatTunggu) Unwrap() error {
	return ErrTerlaluBanyakPercobaan
}

// PembatasMasuk menggabungkan pembatasan gagal per akun dan laju percobaan per IP (G-048).
type PembatasMasuk struct {
	akun *batas.Pembatas
	ip   *batas.Laju

	// Khusus login siswa: banjir per IP (hanya menahan banjir), dan penghitung tebakan per IP.
	banjirSiswa *batas.Laju
	tebakPIN    *tebakanBeda
	tebakNIS    *tebakanBeda
}

// BaruPembatasMasuk membuat PembatasMasuk sesuai konstanta kontrak auth.
func BaruPembatasMasuk(jam func() time.Time) *PembatasMasuk {
	return &PembatasMasuk{
		akun: batas.Baru(MaksGagalAkun, JedaGagalAkun, jam),
		ip:   batas.BaruLaju(MaksPercobaanIP, JendelaIP, jam),

		banjirSiswa: batas.BaruLaju(MaksPercobaanSiswaIP, JendelaIP, jam),
		tebakPIN:    baruTebakanBeda(MaksTebakanPIN, JendelaTebakan, JedaTebakan, jam),
		tebakNIS:    baruTebakanBeda(MaksTebakanNIS, JendelaTebakan, JedaTebakan, jam),
	}
}

func awalanKunciSiswa(nis string) string {
	return "siswa:" + strings.ToLower(strings.TrimSpace(nis)) + "|"
}

func kunciSiswa(nis, ip string) string {
	return awalanKunciSiswa(nis) + ip
}

func awalanKunciStaf(username string) string {
	return "staf:" + strings.ToLower(strings.TrimSpace(username)) + "|"
}

func kunciStaf(username, ip string) string {
	return awalanKunciStaf(username) + ip
}

// BukaSiswa menghapus hitungan gagal NIS itu dari semua IP tanpa menyentuh batas per IP.
func (b *PembatasMasuk) BukaSiswa(nis string) {
	b.akun.LupakanAwalan(awalanKunciSiswa(nis))
}

// BukaStaf menghapus hitungan gagal username itu dari semua IP tanpa menyentuh batas per IP.
func (b *PembatasMasuk) BukaStaf(username string) {
	b.akun.LupakanAwalan(awalanKunciStaf(username))
}

// maksIdentitasMasuk membatasi username/nomor peserta (byte) sebelum dipakai sebagai kunci
// penghitung di memori. Kolom DB paling panjang 64 karakter.
const maksIdentitasMasuk = 256

// MasukSiswaTerbatas membungkus MasukSiswa dengan pembatas per IP dan per akun.
// Catatan: IP diambil handler dari RemoteAddr/proxy tepercaya, bukan header klien sembarang.
func MasukSiswaTerbatas(ctx context.Context, conn *sql.DB, p Penyimpan, b *PembatasMasuk, in MasukSiswaInput) (SesiTerbit, error) {
	if sisa := b.banjirSiswa.Ambil(in.IP); sisa > 0 {
		return SesiTerbit{}, &GalatTunggu{Sisa: sisa}
	}
	if sisa := max(b.tebakPIN.Sisa(in.IP), b.tebakNIS.Sisa(in.IP)); sisa > 0 {
		return SesiTerbit{}, &GalatTunggu{Sisa: sisa}
	}
	if len(in.NIS) > maksIdentitasMasuk {
		return SesiTerbit{}, ErrKredensialSalah
	}
	kunci := kunciSiswa(in.NIS, in.IP)
	if sisa := b.akun.Sisa(kunci); sisa > 0 {
		return SesiTerbit{}, &GalatTunggu{Sisa: sisa}
	}

	out, err := MasukSiswa(ctx, conn, p, in)
	if err == nil {
		b.akun.Lupakan(kunci)
		catatMasukBerhasil(ctx, conn, "siswa", out.AkunID, string(PeranSiswa), in.IP)
		return out, nil
	}
	if errors.Is(err, ErrKredensialSalah) || errors.Is(err, ErrAkunNonaktif) {
		b.akun.Gagal(kunci)
		terkunci := b.akun.Sisa(kunci) > 0
		switch {
		case errors.Is(err, errPINSalah):
			terkunci = b.tebakPIN.Catat(in.IP, in.PIN) > 0 || terkunci
		case errors.Is(err, errNISTidakAda):
			terkunci = b.tebakNIS.Catat(in.IP, strings.ToLower(strings.TrimSpace(in.NIS))) > 0 || terkunci
		}
		catatMasukGagal(ctx, conn, "siswa", err, terkunci, in.IP)
	}
	if errors.Is(err, ErrSesiAktifDiPerangkatLain) {
		catatMasukGagal(ctx, conn, "siswa", err, false, in.IP)
	}
	return SesiTerbit{}, err
}
