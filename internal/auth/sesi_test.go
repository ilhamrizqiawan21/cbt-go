package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/testdb"
	"github.com/go-sql-driver/mysql"
)

func sesiFixture(t *testing.T) (*sql.DB, Penyimpan, uint64, uint64) {
	t.Helper()
	conn := testdb.Baru(t)
	h, err := Hash("731902")
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return uint64(id)
	}
	u := exec("INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "uji-staf", h, "Staf Uji", "guru")
	k := exec("INSERT INTO kelas(nama,tingkat) VALUES (?,?)", "Kelas Uji", 1)
	s := exec("INSERT INTO siswa(nis,nomor_peserta,nama,kelas_id) VALUES (?,?,?,?)", "uji-001", "uji-001", "Siswa Uji", k)
	m := exec("INSERT INTO mapel(kode,nama) VALUES (?,?)", "PINUJI", "Mapel PIN Uji")
	exec("INSERT INTO pin_mapel(mapel_id,tingkat,pin) VALUES (?,?,?)", m, 1, "731902")
	return conn, BaruPenyimpanDB(conn), u, s
}
func buatSesi(t *testing.T, p Penyimpan, s SesiBaru) SesiTerbit {
	t.Helper()
	v, err := p.Buat(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func hashTes(token string) string { h := sha256.Sum256([]byte(token)); return hex.EncodeToString(h[:]) }
func TestSesi_TokenDisimpanSebagaiHash(t *testing.T) {
	c, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u, UserAgent: strings.Repeat("界", 260), IP: "127.0.0.1"})
	raw, err := base64.RawURLEncoding.DecodeString(v.Token)
	if err != nil || len(raw) != 32 {
		t.Fatal("token bukan 32 byte base64url")
	}
	var h, ua, ip string
	var n int
	var exp time.Time
	if err := c.QueryRow("SELECT token_hash,user_agent,ip,kedaluwarsa,TIMESTAMPDIFF(SECOND,NOW(),kedaluwarsa) FROM sesi_login WHERE id=?", v.SesiID).Scan(&h, &ua, &ip, &exp, &n); err != nil {
		t.Fatal(err)
	}
	if h == v.Token || len(h) != 64 || h != hashTes(v.Token) || len([]rune(ua)) != 255 || ip != "127.0.0.1" || !exp.Equal(v.Kedaluwarsa) || n < 43190 || n > 43200 {
		t.Fatal("penyimpanan token/metadata/umur staf salah")
	}
}
func TestSesi_LogoutMenghapus(t *testing.T) {
	c, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u})
	if err := p.Hapus(context.Background(), v.Token); err != nil {
		t.Fatal(err)
	}
	if err := p.Hapus(context.Background(), v.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Cari(context.Background(), v.Token); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	var n int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login").Scan(&n); err != nil || n != 0 {
		t.Fatalf("baris %d err %v", n, err)
	}
}
func TestSesi_RotasiTokenLama(t *testing.T) {
	_, p, u, _ := sesiFixture(t)
	a := buatSesi(t, p, SesiBaru{PenggunaID: u})
	b := buatSesi(t, p, SesiBaru{PenggunaID: u, TokenLama: a.Token})
	if a.Token == b.Token {
		t.Fatal("token tidak dirotasi")
	}
	if _, err := p.Cari(context.Background(), a.Token); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	if _, err := p.Cari(context.Background(), b.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Buat(context.Background(), SesiBaru{PenggunaID: 999999, TokenLama: b.Token}); err == nil {
		t.Fatal("FK gagal harus error")
	}
	if _, err := p.Cari(context.Background(), b.Token); err != nil {
		t.Fatalf("rollback rotasi: %v", err)
	}
}
func TestSesi_AkunNonaktifDitolak(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	for _, tc := range []struct {
		in SesiBaru
		q  string
		id uint64
	}{{SesiBaru{PenggunaID: u}, "UPDATE pengguna SET aktif=FALSE WHERE id=?", u}, {SesiBaru{SiswaID: s}, "UPDATE siswa SET aktif=FALSE WHERE id=?", s}} {
		v := buatSesi(t, p, tc.in)
		if _, err := c.Exec(tc.q, tc.id); err != nil {
			t.Fatal(err)
		}
		if _, err := p.Cari(context.Background(), v.Token); !errors.Is(err, ErrSesiKedaluwarsa) {
			t.Fatal(err)
		}
	}
}
func TestSesi_SiswaPunyaDeviceToken(t *testing.T) {
	c, p, _, s := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{SiswaID: s})
	raw, err := base64.RawURLEncoding.DecodeString(v.DeviceToken)
	if err != nil || len(raw) != 32 || v.DeviceToken == v.Token {
		t.Fatal("device token salah")
	}
	var h string
	var exp time.Time
	if err := c.QueryRow("SELECT device_token_hash,TIMESTAMP(CURDATE(),'23:59:59') FROM sesi_login WHERE id=?", v.SesiID).Scan(&h, &exp); err != nil {
		t.Fatal(err)
	}
	if h != hashTes(v.DeviceToken) || !exp.Equal(v.Kedaluwarsa) {
		t.Fatal("hash perangkat/umur siswa salah")
	}
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil || pel.ID != s || pel.Peran != PeranSiswa || pel.Nama != "Siswa Uji" || pel.SesiID != v.SesiID {
		t.Fatalf("pelaku %+v err %v", pel, err)
	}
}
func TestSesi_StafTanpaDeviceToken(t *testing.T) {
	c, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u})
	var h sql.NullString
	if err := c.QueryRow("SELECT device_token_hash FROM sesi_login WHERE id=?", v.SesiID).Scan(&h); err != nil {
		t.Fatal(err)
	}
	if h.Valid || v.DeviceToken != "" {
		t.Fatal("staf punya device token")
	}
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil || pel.ID != u || pel.Peran != PeranGuru || pel.Nama != "Staf Uji" {
		t.Fatalf("pelaku %+v err %v", pel, err)
	}
}
func TestSesi_DuaIDDitolak(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	old := buatSesi(t, p, SesiBaru{PenggunaID: u})
	for _, in := range []SesiBaru{{TokenLama: old.Token}, {PenggunaID: u, SiswaID: s, TokenLama: old.Token}} {
		if _, err := p.Buat(context.Background(), in); err == nil {
			t.Fatal("ID tidak sah diterima")
		}
	}
	var n int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login").Scan(&n); err != nil || n != 1 {
		t.Fatalf("baris %d err %v", n, err)
	}
}
func TestSesi_Kedaluwarsa(t *testing.T) {
	c, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u})
	if _, err := c.Exec("UPDATE sesi_login SET kedaluwarsa=NOW()-INTERVAL 1 SECOND WHERE id=?", v.SesiID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Cari(context.Background(), v.Token); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "https://sekolah/", nil)
	r.AddCookie(&http.Cookie{Name: NamaCookie, Value: v.Token})
	w := httptest.NewRecorder()
	Sesi(p, false, slog.Default())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := PelakuDari(r.Context()); ok {
			t.Error("pelaku kedaluwarsa")
		}
		w.WriteHeader(204)
	})).ServeHTTP(w, r)
	if w.Code != 204 || len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal("cookie tidak dihapus/handler tidak diteruskan")
	}
}
func TestSesi_RestartServerTetapLogin(t *testing.T) {
	c, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u})
	var name string
	if err := c.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	cfg, err := mysql.ParseDSN(os.Getenv("TEST_DATABASE_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = name
	conn, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://sekolah/", nil)
	r.AddCookie(&http.Cookie{Name: NamaCookie, Value: v.Token})
	Sesi(BaruPenyimpanDB(conn), false, slog.Default())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pel, ok := PelakuDari(r.Context())
		if !ok || pel.ID != u || pel.SesiID != v.SesiID {
			t.Error("sesi hilang setelah koneksi baru")
		}
		w.WriteHeader(204)
	})).ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestBuat_AmbilAlihMenulisDeviceType(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	idAktif := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", "token-lama")
	idSelesai := sesiUjianSiswaTes(t, c, u, s, "selesai", "token-selesai")
	idBelum := sesiUjianSiswaTes(t, c, u, s, "belum_mulai", "token-belum")

	uaAndroid := "Mozilla/5.0 (Linux; Android 13; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.6099.144 Mobile Safari/537.36"
	v := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: uaAndroid, IP: "127.0.0.1"})

	var tok, jenis string
	if err := c.QueryRow("SELECT device_token,device_type FROM sesi_ujian WHERE id=?", idAktif).Scan(&tok, &jenis); err != nil {
		t.Fatal(err)
	}
	if jenis != "hp" || tok != hashTes(v.DeviceToken) {
		t.Fatalf("sesi aktif: device_type=%q device_token=%q, ingin hp & %q", jenis, tok, hashTes(v.DeviceToken))
	}
	if deviceSesiTes(t, c, idSelesai) != "token-selesai" {
		t.Fatal("sesi selesai berubah")
	}
	if deviceSesiTes(t, c, idBelum) != "token-belum" {
		t.Fatal("sesi belum_mulai berubah")
	}
}

func TestCari_JenisSiswa(t *testing.T) {
	_, p, _, s := sesiFixture(t)
	uaIPhone := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1"
	vHP := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: uaIPhone, IP: "127.0.0.1"})
	pelHP, err := p.Cari(context.Background(), vHP.Token)
	if err != nil {
		t.Fatal(err)
	}
	if pelHP.Jenis != "hp" {
		t.Fatalf("iPhone Jenis = %q, ingin hp", pelHP.Jenis)
	}

	uaWin := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	vLap := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: uaWin, IP: "127.0.0.1"})
	pelLap, err := p.Cari(context.Background(), vLap.Token)
	if err != nil {
		t.Fatal(err)
	}
	if pelLap.Jenis != "laptop" {
		t.Fatalf("Chrome Windows Jenis = %q, ingin laptop", pelLap.Jenis)
	}

	vKosong := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "", IP: "127.0.0.1"})
	pelKosong, err := p.Cari(context.Background(), vKosong.Token)
	if err != nil {
		t.Fatal(err)
	}
	if pelKosong.Jenis != "laptop" {
		t.Fatalf("user_agent kosong Jenis = %q, ingin laptop", pelKosong.Jenis)
	}
	if pelHP.Aplikasi != "" || pelLap.Aplikasi != "" {
		t.Fatalf("browser biasa Aplikasi = %q/%q, ingin kosong", pelHP.Aplikasi, pelLap.Aplikasi)
	}

	uaAPK := "Mozilla/5.0 (Linux; Android 10; SM-N960F; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/159.0.8154.58 Mobile Safari/537.36 CBTGoUjian/1.1.0"
	vAPK := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: uaAPK, IP: "127.0.0.1"})
	pelAPK, err := p.Cari(context.Background(), vAPK.Token)
	if err != nil {
		t.Fatal(err)
	}
	if pelAPK.Jenis != "hp" || pelAPK.Aplikasi != "1.1.0" {
		t.Fatalf("APK sekolah Jenis/Aplikasi = %q/%q, ingin hp/1.1.0", pelAPK.Jenis, pelAPK.Aplikasi)
	}
	if pelAPK.AplikasiTerverifikasi {
		t.Fatal("sesi baru sudah terverifikasi, ingin belum")
	}
}

func TestTandaiAplikasiTerverifikasi(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	ctx := context.Background()
	v := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "x CBTGoUjian/1.1.0", IP: "127.0.0.1"})
	lain := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "x CBTGoUjian/1.1.0", IP: "127.0.0.1"})
	// Dua kali berturut-turut (detik yang sama) tetap sukses.
	for i := 0; i < 2; i++ {
		if err := TandaiAplikasiTerverifikasi(ctx, c, v.SesiID); err != nil {
			t.Fatalf("tandai ke-%d: %v", i+1, err)
		}
	}
	pel, err := p.Cari(ctx, v.Token)
	if err != nil || !pel.AplikasiTerverifikasi {
		t.Fatalf("setelah tandai: terverifikasi=%v err=%v", pel.AplikasiTerverifikasi, err)
	}
	// Tanda melekat pada sesi login, bukan pada siswa: login lain tetap belum terbukti.
	if pel, err := p.Cari(ctx, lain.Token); err != nil || pel.AplikasiTerverifikasi {
		t.Fatalf("sesi lain: terverifikasi=%v err=%v", pel.AplikasiTerverifikasi, err)
	}
	staf := buatSesi(t, p, SesiBaru{PenggunaID: u, IP: "127.0.0.1"})
	if err := TandaiAplikasiTerverifikasi(ctx, c, staf.SesiID); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatalf("sesi staf: %v, ingin ErrSesiKedaluwarsa", err)
	}
	if err := TandaiAplikasiTerverifikasi(ctx, c, 0); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatalf("sesi tidak ada: %v, ingin ErrSesiKedaluwarsa", err)
	}
}

func TestCari_JenisStafKosong(t *testing.T) {
	_, p, u, _ := sesiFixture(t)
	uaAndroid := "Mozilla/5.0 (Linux; Android 13; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.6099.144 Mobile Safari/537.36"
	v := buatSesi(t, p, SesiBaru{PenggunaID: u, UserAgent: uaAndroid, IP: "127.0.0.1"})
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil {
		t.Fatal(err)
	}
	if pel.Jenis != "" {
		t.Fatalf("staf Jenis = %q, ingin kosong", pel.Jenis)
	}
}

func pindahSesiTes(t *testing.T, c *sql.DB, id uint64) int {
	t.Helper()
	var n int
	if err := c.QueryRow("SELECT pindah_perangkat FROM sesi_ujian WHERE id=?", id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Login ulang dari perangkat yang sama tidak dihitung pindah; dari perangkat lain dihitung.
func TestBuat_HitungPindahPerangkat(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	awal := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "Mozilla/5.0 (Windows NT 10.0)", IP: "127.0.0.1"})
	id := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", hashTes(awal.DeviceToken))
	if _, err := c.Exec("UPDATE sesi_ujian SET terakhir_aktif=NOW() WHERE id=?", id); err != nil {
		t.Fatal(err)
	}

	sama := buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "Mozilla/5.0 (Windows NT 10.0)", IP: "127.0.0.1", TokenLama: awal.Token})
	if n := pindahSesiTes(t, c, id); n != 0 {
		t.Fatalf("login ulang di perangkat sama dihitung pindah: %d", n)
	}
	if _, err := c.Exec("UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 5 MINUTE WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	_ = sama
	buatSesi(t, p, SesiBaru{SiswaID: s, UserAgent: "Mozilla/5.0 (Linux; Android 13)", IP: "127.0.0.2"})
	if n := pindahSesiTes(t, c, id); n != 1 {
		t.Fatalf("pindah ke perangkat lain: %d, ingin 1", n)
	}
}
