package auth

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func masukSiswaTes(t *testing.T, c *sql.DB, p Penyimpan, tokenLama string) SesiTerbit {
	t.Helper()
	v, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: " uji-001 ", PIN: "731902", UserAgent: "browser uji", IP: "127.0.0.1", TokenLama: tokenLama})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func execSiswaTes(t *testing.T, c *sql.DB, q string, args ...any) uint64 {
	t.Helper()
	r, err := c.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return uint64(id)
}
func sesiUjianSiswaTes(t *testing.T, c *sql.DB, u, s uint64, status, device string) uint64 {
	t.Helper()
	m := execSiswaTes(t, c, "INSERT INTO mapel(kode,nama) VALUES (?,?)", status, status)
	j := execSiswaTes(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES (?,?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", "Ujian Uji", m, u)
	return execSiswaTes(t, c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,device_type,seed_acak) VALUES (?,?,?,?,?,?)", j, s, status, device, "laptop", 42)
}
func deviceSesiTes(t *testing.T, c *sql.DB, id uint64) string {
	t.Helper()
	var device, jenis string
	if err := c.QueryRow("SELECT device_token,device_type FROM sesi_ujian WHERE id=?", id).Scan(&device, &jenis); err != nil {
		t.Fatal(err)
	}
	if jenis != "laptop" {
		t.Fatal("device_type berubah")
	}
	return device
}
func TestMasukSiswa_Sukses(t *testing.T) {
	c, p, _, s := sesiFixture(t)
	v := masukSiswaTes(t, c, p, "")
	if v.SesiID == 0 || v.Token == "" || v.DeviceToken == "" || v.Kedaluwarsa.IsZero() || len(v.DiambilAlih) != 0 {
		t.Fatalf("sesi tidak lengkap: ID=%d", v.SesiID)
	}
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil || pel.ID != s || pel.Peran != PeranSiswa || pel.DeviceHash != hashTes(v.DeviceToken) {
		t.Fatalf("identitas salah: %v", err)
	}
	var ua, ip string
	if err := c.QueryRow("SELECT user_agent,ip FROM sesi_login WHERE id=?", v.SesiID).Scan(&ua, &ip); err != nil {
		t.Fatal(err)
	}
	if ua != "browser uji" || ip != "127.0.0.1" {
		t.Fatal("metadata tidak diteruskan")
	}
	var n int
	if err := c.QueryRow("SELECT COUNT(*) FROM log_aktivitas").Scan(&n); err != nil || n != 0 {
		t.Fatalf("login siswa mencatat audit: %d %v", n, err)
	}
	b := masukSiswaTes(t, c, p, v.Token)
	if b.Token == v.Token {
		t.Fatal("cookie tidak dirotasi")
	}
	if _, err := p.Cari(context.Background(), v.Token); !errors.Is(err, ErrSesiKedaluwarsa) {
		t.Fatal("cookie rotasi masih berlaku")
	}
}
func TestMasukSiswa_PINMapelMengikatSesiKeMapel(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	var mapel uint64
	if err := c.QueryRow("SELECT mapel_id FROM pin_mapel WHERE tingkat=1 AND pin='731902'").Scan(&mapel); err != nil {
		t.Fatal(err)
	}
	v := masukSiswaTes(t, c, p, "")
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil || pel.MapelID != mapel {
		t.Fatalf("MapelID pelaku = %d, %v; harap %d", pel.MapelID, err, mapel)
	}
	// PIN mapel lain di tingkat yang sama menghasilkan sesi mapel lain.
	m2 := execSiswaTes(t, c, "INSERT INTO mapel(kode,nama) VALUES (?,?)", "LAIN", "Mapel Lain")
	execSiswaTes(t, c, "INSERT INTO pin_mapel(mapel_id,tingkat,pin) VALUES (?,?,?)", m2, 1, "555111")
	v2, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "555111", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	if pel, err = p.Cari(context.Background(), v2.Token); err != nil || pel.MapelID != m2 {
		t.Fatalf("MapelID pelaku = %d, %v; harap %d", pel.MapelID, err, m2)
	}
	// PIN tingkat lain tidak berlaku untuk siswa ini.
	execSiswaTes(t, c, "INSERT INTO pin_mapel(mapel_id,tingkat,pin) VALUES (?,?,?)", m2, 2, "222333")
	if _, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "222333", IP: "127.0.0.1"}); !errors.Is(err, ErrKredensialSalah) {
		t.Fatalf("PIN tingkat lain = %v, harap ErrKredensialSalah", err)
	}
}
func TestMasukSiswa_Gagal(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	for _, tc := range []struct{ nama, nis, pin string }{{"NIS tak ada", "tidak-ada", "731902"}, {"PIN salah", "uji-001", "000000"}, {"PIN 5 digit", "uji-001", "12345"}, {"PIN huruf", "uji-001", "abcdef"}, {"digit Unicode", "uji-001", "１２３４５６"}, {"spasi", "uji-001", "73190 "}} {
		t.Run(tc.nama, func(t *testing.T) {
			v, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: tc.nis, PIN: tc.pin})
			if !errors.Is(err, ErrKredensialSalah) || v.Token != "" {
				t.Fatalf("got %v", err)
			}
		})
	}
	var n int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login").Scan(&n); err != nil || n != 0 {
		t.Fatalf("login gagal menulis sesi: %d %v", n, err)
	}
}
func TestMasukSiswa_PINInvalidTanpaQuery(t *testing.T) {
	for _, pin := range []string{"", "12345", "abcdef", "731902\n"} {
		if _, err := MasukSiswa(context.Background(), nil, nil, MasukSiswaInput{PIN: pin}); !errors.Is(err, ErrKredensialSalah) {
			t.Fatal(err)
		}
	}
}
func TestMasukSiswa_SiswaNonaktif(t *testing.T) {
	c, p, _, s := sesiFixture(t)
	execSiswaTes(t, c, "UPDATE siswa SET aktif=FALSE WHERE id=?", s)
	for _, tc := range []struct {
		pin  string
		want error
	}{{"731902", ErrAkunNonaktif}, {"000000", ErrKredensialSalah}} {
		_, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: tc.pin})
		if !errors.Is(err, tc.want) {
			t.Fatalf("got %v want %v", err, tc.want)
		}
	}
}
func TestMasukSiswa_GalatDB(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := MasukSiswa(ctx, c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902"})
	if !errors.Is(err, context.Canceled) || !strings.HasPrefix(err.Error(), "auth: masuk siswa: ") {
		t.Fatalf("error DB: %v", err)
	}
}
func TestLoginSiswa_TokenLamaDitolak(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	a := masukSiswaTes(t, c, p, "")
	ids := []uint64{sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", hashTes(a.DeviceToken)), sesiUjianSiswaTes(t, c, u, s, "keluar_paksa", hashTes(a.DeviceToken))}
	b := masukSiswaTes(t, c, p, "")
	if !reflect.DeepEqual(b.DiambilAlih, ids) {
		t.Fatalf("ID takeover: %v want %v", b.DiambilAlih, ids)
	}
	old, err := p.Cari(context.Background(), a.Token)
	if err != nil || old.DeviceHash != hashTes(a.DeviceToken) {
		t.Fatalf("cookie lama harus tetap sah: %v", err)
	}
	for _, id := range ids {
		device := deviceSesiTes(t, c, id)
		if device != hashTes(b.DeviceToken) || device == old.DeviceHash {
			t.Fatal("perangkat lama belum diganti")
		}
	}
}
func TestLoginSiswa_DuaLoginParalelSatuTokenMenang(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	id := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", strings.Repeat("0", 64))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	type hasil struct {
		v   SesiTerbit
		err error
	}
	out := make(chan hasil, 2)
	start := make(chan struct{})
	ready := make(chan struct{}, 2)
	for range 2 {
		go func() {
			ready <- struct{}{}
			<-start
			v, err := MasukSiswa(ctx, c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902"})
			out <- hasil{v, err}
		}()
	}
	<-ready
	<-ready
	close(start)
	a, b := <-out, <-out
	if a.err != nil || b.err != nil {
		t.Fatalf("login paralel: %v %v", a.err, b.err)
	}
	device := deviceSesiTes(t, c, id)
	matches := 0
	for _, v := range []SesiTerbit{a.v, b.v} {
		if device == hashTes(v.DeviceToken) {
			matches++
		}
		if !reflect.DeepEqual(v.DiambilAlih, []uint64{id}) {
			t.Fatal("ID takeover paralel salah")
		}
		if _, err := p.Cari(ctx, v.Token); err != nil {
			t.Fatal(err)
		}
	}
	if matches != 1 {
		t.Fatal("harus tepat satu perangkat menang")
	}
	last := a.v
	if b.v.SesiID > last.SesiID {
		last = b.v
	}
	if device != hashTes(last.DeviceToken) {
		t.Fatal("pemenang bukan login terakhir")
	}
	var lastID uint64
	var lastHash string
	if err := c.QueryRow("SELECT id,device_token_hash FROM sesi_login WHERE siswa_id=? ORDER BY id DESC LIMIT 1", s).Scan(&lastID, &lastHash); err != nil {
		t.Fatal(err)
	}
	if lastID != last.SesiID || lastHash != device {
		t.Fatal("urutan commit/ID tidak sesuai")
	}
}
func TestLoginSiswa_SesiSelesaiTidakDisentuh(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	old := strings.Repeat("a", 64)
	ids := []uint64{sesiUjianSiswaTes(t, c, u, s, "selesai", old), sesiUjianSiswaTes(t, c, u, s, "belum_mulai", old)}
	v := masukSiswaTes(t, c, p, "")
	if len(v.DiambilAlih) != 0 {
		t.Fatal("sesi nonaktif diambil alih")
	}
	for _, id := range ids {
		if deviceSesiTes(t, c, id) != old {
			t.Fatal("sesi nonaktif berubah")
		}
	}
}
func TestCari_StafTanpaDeviceHash(t *testing.T) {
	_, p, u, _ := sesiFixture(t)
	v := buatSesi(t, p, SesiBaru{PenggunaID: u})
	pel, err := p.Cari(context.Background(), v.Token)
	if err != nil || pel.DeviceHash != "" || len(v.DiambilAlih) != 0 {
		t.Fatalf("staf punya perangkat: %v", err)
	}
}

func TestLoginSiswa_TakeoverGagalRollback(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	a := masukSiswaTes(t, c, p, "")
	id := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", hashTes("uji perangkat"))
	execSiswaTes(t, c, "ALTER TABLE sesi_ujian ADD CONSTRAINT tolak_takeover CHECK (device_token = SHA2('uji perangkat',256))")
	out, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902", TokenLama: a.Token})
	if err == nil || out.Token != "" || len(out.DiambilAlih) != 0 {
		t.Fatal("gagal takeover harus membatalkan hasil")
	}
	if _, err := p.Cari(context.Background(), a.Token); err != nil {
		t.Fatalf("cookie lama tidak dipulihkan: %v", err)
	}
	if deviceSesiTes(t, c, id) != hashTes("uji perangkat") {
		t.Fatal("perangkat berubah meski rollback")
	}
	var n int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login WHERE siswa_id=?", s).Scan(&n); err != nil || n != 1 {
		t.Fatalf("sesi baru tersimpan meski rollback: %d %v", n, err)
	}
}

func TestLoginSiswa_AmbilAlihDitolakSaatPerangkatLamaAktif(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	a := masukSiswaTes(t, c, p, "")
	id := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", hashTes(a.DeviceToken))
	execSiswaTes(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW() WHERE id=?", id)

	// Teman yang tahu NIS dan PIN (perangkat lain, tanpa cookie lama) ditolak dan tidak mengubah apa pun.
	var sebelum int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login WHERE siswa_id=?", s).Scan(&sebelum); err != nil {
		t.Fatal(err)
	}
	_, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902", UserAgent: "perangkat teman", IP: "10.0.0.2"})
	if !errors.Is(err, ErrSesiAktifDiPerangkatLain) {
		t.Fatalf("got %v, harap ErrSesiAktifDiPerangkatLain", err)
	}
	var sesudah int
	if err := c.QueryRow("SELECT COUNT(*) FROM sesi_login WHERE siswa_id=?", s).Scan(&sesudah); err != nil || sesudah != sebelum {
		t.Fatalf("login ditolak tidak boleh menulis sesi: %d -> %d %v", sebelum, sesudah, err)
	}
	if deviceSesiTes(t, c, id) != hashTes(a.DeviceToken) {
		t.Fatal("perangkat sesi ujian berubah meski login ditolak")
	}

	// Perangkat yang sama (cookie lama) tetap boleh masuk lagi, mis. setelah menutup tab.
	b, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902", UserAgent: "browser uji", IP: "127.0.0.1", TokenLama: a.Token})
	if err != nil {
		t.Fatalf("login ulang dari perangkat yang sama: %v", err)
	}
	if deviceSesiTes(t, c, id) != hashTes(b.DeviceToken) {
		t.Fatal("login ulang perangkat sama harus memperbarui token perangkat")
	}
}

func TestLoginSiswa_AmbilAlihBolehBilaPerangkatLamaBermasalah(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	a := masukSiswaTes(t, c, p, "")
	id := sesiUjianSiswaTes(t, c, u, s, "sedang_ujian", hashTes(a.DeviceToken))
	execSiswaTes(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW()-INTERVAL 60 SECOND WHERE id=?", id)
	b, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902", UserAgent: "browser uji", IP: "127.0.0.2"})
	if err != nil {
		t.Fatalf("detak sudah berhenti, ambil alih harus boleh: %v", err)
	}
	if !reflect.DeepEqual(b.DiambilAlih, []uint64{id}) || deviceSesiTes(t, c, id) != hashTes(b.DeviceToken) {
		t.Fatal("sesi ujian harus berpindah ke perangkat baru")
	}
}

func TestLoginSiswa_AmbilAlihSesiSelesaiBelumMulaiTidakDiblokir(t *testing.T) {
	c, p, u, s := sesiFixture(t)
	a := masukSiswaTes(t, c, p, "")
	for _, status := range []string{"selesai", "belum_mulai"} {
		id := sesiUjianSiswaTes(t, c, u, s, status, hashTes(a.DeviceToken))
		execSiswaTes(t, c, "UPDATE sesi_ujian SET terakhir_aktif=NOW(), mulai_pada=NOW() WHERE id=?", id)
	}
	if _, err := MasukSiswa(context.Background(), c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902", UserAgent: "perangkat lain", IP: "10.0.0.3"}); err != nil {
		t.Fatalf("sesi selesai/belum_mulai tidak boleh memblokir login: %v", err)
	}
}

func TestMasukSiswa_MemakaiNomorPeserta(t *testing.T) {
	c, p, _, id := sesiFixture(t)
	execSiswaTes(t, c, "UPDATE siswa SET nomor_peserta=? WHERE id=?", "0007/A", id)
	if _, err := c.Exec("INSERT INTO siswa(nis, nomor_peserta, nama, kelas_id) SELECT ?, ?, ?, kelas_id FROM siswa WHERE id=?", "nomor-ganda", "0007/a", "Siswa Lain", id); err == nil {
		t.Fatal("nomor peserta ganda diterima")
	}

	ctx := context.Background()
	if _, err := MasukSiswa(ctx, c, p, MasukSiswaInput{NIS: "uji-001", PIN: "731902"}); !errors.Is(err, ErrKredensialSalah) {
		t.Fatalf("NIS lama harus ditolak: %v", err)
	}
	if _, err := MasukSiswa(ctx, c, p, MasukSiswaInput{NIS: "0007/A", PIN: "731902"}); err != nil {
		t.Fatalf("nomor peserta harus diterima: %v", err)
	}
}
