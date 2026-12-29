package sesi_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

type mulaiFixture struct {
	c           *sql.DB
	l           *sesi.LayananDB
	p           sesi.Perangkat
	u, g, k     uint64
	soalFixture uint64
}

// hapusSoalFixture membuang soal bawaan fixture agar tes yang menyusun soal sendiri
// menghitung hanya soalnya. Aman dipanggil berulang.
func (f *mulaiFixture) hapusSoalFixture(t *testing.T) {
	t.Helper()
	if _, err := f.c.Exec("DELETE FROM soal WHERE id=?", f.soalFixture); err != nil {
		t.Fatal(err)
	}
}

func mulaiExec(t *testing.T, c *sql.DB, q string, args ...any) uint64 {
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
func mulaiHash(token string) string {
	v := sha256.Sum256([]byte(token))
	return hex.EncodeToString(v[:])
}
func mulaiBaru(t *testing.T) *mulaiFixture {
	t.Helper()
	return mulaiBaruDari(t, testdb.Baru(t))
}
func mulaiBaruDari(t *testing.T, c *sql.DB) *mulaiFixture {
	t.Helper()
	g := mulaiExec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "guru-mulai", "tidak-dipakai", "Guru Uji", "guru")
	k := mulaiExec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES (?,?)", "Kelas Mulai", 1)
	m := mulaiExec(t, c, "INSERT INTO mapel(kode,nama) VALUES (?,?)", "MUL", "Mapel Mulai")
	s := mulaiExec(t, c, "INSERT INTO siswa(nis,nomor_peserta,nama,kelas_id) VALUES (?,?,?,?)", "mulai-001", "mulai-001", "Siswa Uji", k)
	u := mulaiExec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai,batas_pelanggaran) VALUES (?,?,?,60,NOW()-INTERVAL 10 MINUTE,NOW()+INTERVAL 2 HOUR,5)", "Ujian Mulai", m, g)
	mulaiExec(t, c, "INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?)", u, k)
	// SE-11: ujian tanpa soal tidak bisa dimulai. Tes yang memakai soal sendiri menghapus soal ini dulu.
	sf := mulaiExec(t, c, `INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,opsi,kunci,bobot) VALUES (?,1,'pg','Soal fixture','[{"id":"A","teks":"A"},{"id":"B","teks":"B"}]','"A"',2)`, u)
	p, err := auth.BaruPenyimpanDB(c).Buat(context.Background(), auth.SesiBaru{SiswaID: s})
	if err != nil {
		t.Fatal(err)
	}
	return &mulaiFixture{c: c, l: sesi.BaruLayananDB(c, nil), p: sesi.Perangkat{SiswaID: s, DeviceHash: mulaiHash(p.DeviceToken), Jenis: "laptop"}, u: u, g: g, k: k, soalFixture: sf}
}
func (f *mulaiFixture) mulai(t *testing.T) sesi.Info {
	t.Helper()
	v, err := f.l.Mulai(context.Background(), f.p, f.u, "")
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func mulaiTolak(t *testing.T, f *mulaiFixture, want error) {
	t.Helper()
	v, err := f.l.Mulai(context.Background(), f.p, f.u, "")
	if !errors.Is(err, want) || v != (sesi.Info{}) {
		t.Fatalf("got %+v %v want %v", v, err, want)
	}
}

type mulaiSimpan struct {
	mulai, batas time.Time
	seed         uint64
	device       string
	jenis        sql.NullString
}

func mulaiBaca(t *testing.T, f *mulaiFixture, id uint64) mulaiSimpan {
	t.Helper()
	var v mulaiSimpan
	if err := f.c.QueryRow("SELECT mulai_pada,batas_waktu,seed_acak,device_token,device_type FROM sesi_ujian WHERE id=?", id).Scan(&v.mulai, &v.batas, &v.seed, &v.device, &v.jenis); err != nil {
		t.Fatal(err)
	}
	return v
}
func mulaiJumlah(t *testing.T, f *mulaiFixture) int {
	t.Helper()
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM sesi_ujian WHERE siswa_id=? AND ujian_id=?", f.p.SiswaID, f.u).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func TestMulai_Sukses(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	stored := mulaiBaca(t, f, v.SesiID)
	if v.Status != sesi.StatusSedangUjian || v.UjianID != f.u || v.SisaDetik < 3595 || v.SisaDetik > 3600 || v.BatasPelanggaran != 5 || v.Pelanggaran != 0 || stored.seed == 0 || stored.device != f.p.DeviceHash || stored.jenis.String != "laptop" || !v.BatasWaktu.Equal(stored.batas) {
		t.Fatalf("info %+v stored %+v", v, stored)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas").Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit %d: %v", n, err)
	}
}
func TestMulai_DuaKaliTidakResetTimer(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := f.mulai(t)
	before := mulaiBaca(t, f, a.SesiID)
	if _, err := f.c.Exec("SELECT SLEEP(1)"); err != nil {
		t.Fatal(err)
	}
	b := f.mulai(t)
	after := mulaiBaca(t, f, b.SesiID)
	if a.SesiID != b.SesiID || before != after || b.SisaDetik >= a.SisaDetik {
		t.Fatalf("sesi direset: %+v %+v", a, b)
	}
}
func TestMulai_ParalelSatuSesi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	type hasil struct {
		v   sesi.Info
		err error
	}
	out := make(chan hasil, 10)
	start := make(chan struct{})
	ready := make(chan struct{}, 10)
	for range 10 {
		go func() { ready <- struct{}{}; <-start; v, err := f.l.Mulai(ctx, f.p, f.u, ""); out <- hasil{v, err} }()
	}
	for range 10 {
		<-ready
	}
	close(start)
	var id uint64
	for range 10 {
		r := <-out
		if r.err != nil {
			t.Fatal(r.err)
		}
		if id == 0 {
			id = r.v.SesiID
		}
		if r.v.SesiID != id {
			t.Fatal("ID berbeda")
		}
	}
	if mulaiJumlah(t, f) != 1 {
		t.Fatal("sesi ganda")
	}
}
func TestMulai_ParalelDenganLogin(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "INSERT INTO pin_mapel(mapel_id,tingkat,pin) SELECT u.mapel_id,1,'731902' FROM ujian u WHERE u.id=?", f.u)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := auth.BaruPenyimpanDB(f.c)
	for i := range 20 {
		a, err := auth.MasukSiswa(ctx, f.c, p, auth.MasukSiswaInput{NIS: "mulai-001", PIN: "731902"})
		if err != nil {
			t.Fatal(err)
		}
		old := f.p
		old.DeviceHash = mulaiHash(a.DeviceToken)
		type mulaiHasil struct {
			v   sesi.Info
			err error
		}
		type loginHasil struct {
			v   auth.SesiTerbit
			err error
		}
		mo := make(chan mulaiHasil, 1)
		lo := make(chan loginHasil, 1)
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		go func() { ready <- struct{}{}; <-start; v, err := f.l.Mulai(ctx, old, f.u, ""); mo <- mulaiHasil{v, err} }()
		go func() {
			ready <- struct{}{}
			<-start
			v, err := auth.MasukSiswa(ctx, f.c, p, auth.MasukSiswaInput{NIS: "mulai-001", PIN: "731902"})
			lo <- loginHasil{v, err}
		}()
		<-ready
		<-ready
		close(start)
		m, b := <-mo, <-lo
		if b.err != nil && !errors.Is(b.err, auth.ErrSesiAktifDiPerangkatLain) {
			t.Fatalf("iterasi %d login: %v", i, b.err)
		}
		if b.err != nil {
			// Mulai menang: sesi ujian aktif di perangkat lama, login baru ditolak (tanpa ambil alih).
			if m.err != nil {
				t.Fatalf("iterasi %d: login ditolak karena sesi aktif, tetapi Mulai gagal: %v", i, m.err)
			}
			mulaiExec(t, f.c, "DELETE FROM sesi_ujian WHERE id=?", m.v.SesiID)
			continue
		}
		if m.err == nil {
			stored := mulaiBaca(t, f, m.v.SesiID)
			if stored.device != mulaiHash(b.v.DeviceToken) {
				t.Fatalf("iterasi %d: perangkat login B kalah", i)
			}
			mulaiExec(t, f.c, "DELETE FROM sesi_ujian WHERE id=?", m.v.SesiID)
		} else if !errors.Is(m.err, sesi.ErrTokenLama) || mulaiJumlah(t, f) != 0 {
			t.Fatalf("iterasi %d: %v", i, m.err)
		}
	}
	t.Log("20 balapan Mulai pertama dengan login baru lulus")
}
func TestMulai_LoginLamaTidakBisaMulai(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	b, err := auth.BaruPenyimpanDB(f.c).Buat(context.Background(), auth.SesiBaru{SiswaID: f.p.SiswaID})
	if err != nil {
		t.Fatal(err)
	}
	mulaiTolak(t, f, sesi.ErrTokenLama)
	if mulaiJumlah(t, f) != 0 {
		t.Fatal("login lama membuat sesi")
	}
	f.p.DeviceHash = mulaiHash(b.DeviceToken)
	f.mulai(t)
}
func TestMulai_DiLuarJadwal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ nama, sql string }{{"sebelum", "UPDATE ujian SET mulai=NOW()+INTERVAL 1 HOUR,selesai=NOW()+INTERVAL 2 HOUR WHERE id=?"}, {"sesudah", "UPDATE ujian SET mulai=NOW()-INTERVAL 2 HOUR,selesai=NOW()-INTERVAL 1 HOUR WHERE id=?"}} {
		t.Run(tc.nama, func(t *testing.T) {
			f := mulaiBaru(t)
			mulaiExec(t, f.c, tc.sql, f.u)
			mulaiTolak(t, f, sesi.ErrDiLuarJadwal)
			if mulaiJumlah(t, f) != 0 {
				t.Fatal("sesi dibuat di luar jadwal")
			}
		})
	}
}
func TestMulai_TanpaSoal(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "DELETE FROM soal WHERE ujian_id=?", f.u)
	mulaiTolak(t, f, sesi.ErrBelumAdaSoal)
	if mulaiJumlah(t, f) != 0 {
		t.Fatal("sesi dibuat untuk ujian tanpa soal")
	}
}
func TestMulai_KelasLain(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "DELETE FROM ujian_kelas WHERE ujian_id=?", f.u)
	mulaiTolak(t, f, sesi.ErrBukanPeserta)
	f.u += 999
	mulaiTolak(t, f, sesi.ErrBukanPeserta)
}
func TestMulai_SiswaNonaktif(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "UPDATE siswa SET aktif=FALSE WHERE id=?", f.p.SiswaID)
	mulaiTolak(t, f, sesi.ErrBukanPeserta)
}
func TestMulai_Token(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama  string
		token any
		input string
		want  error
	}{{"tanpa", nil, "", nil}, {"benar", "ABC234", "ABC234", nil}, {"fold", "ABC234", " abc234 ", nil}, {"salah", "ABC234", "ZZZ234", sesi.ErrTokenUjianSalah}} {
		t.Run(tc.nama, func(t *testing.T) {
			f := mulaiBaru(t)
			mulaiExec(t, f.c, "UPDATE ujian SET token_ujian=? WHERE id=?", tc.token, f.u)
			v, err := f.l.Mulai(context.Background(), f.p, f.u, tc.input)
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatal(err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			before := mulaiBaca(t, f, v.SesiID)
			mulaiExec(t, f.c, "UPDATE ujian SET token_ujian=?,mulai=NOW()-INTERVAL 2 HOUR,selesai=NOW()-INTERVAL 1 HOUR WHERE id=?", "NEW234", f.u)
			r, err := f.l.Mulai(context.Background(), f.p, f.u, "salah")
			if err != nil || r.SesiID != v.SesiID || mulaiBaca(t, f, r.SesiID) != before {
				t.Fatalf("lanjut meminta jadwal/token: %v", err)
			}
		})
	}
}
func TestMulai_SesiSelesai(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai',cara_selesai='siswa' WHERE id=?", v.SesiID)
	f.p.DeviceHash = strings.Repeat("b", 64)
	mulaiTolak(t, f, sesi.ErrSudahSelesai)
}
func TestMulai_PerangkatLain(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	f.p.DeviceHash = strings.Repeat("b", 64)
	mulaiTolak(t, f, sesi.ErrTokenLama)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET device_token=NULL WHERE id=?", v.SesiID)
	mulaiTolak(t, f, sesi.ErrTokenLama)
}
func TestMulai_BatasDipotongJadwal(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "UPDATE ujian SET selesai=NOW()+INTERVAL 10 MINUTE WHERE id=?", f.u)
	v := f.mulai(t)
	if v.SisaDetik < 595 || v.SisaDetik > 600 {
		t.Fatalf("sisa %d", v.SisaDetik)
	}
	var sama bool
	if err := f.c.QueryRow("SELECT s.batas_waktu=u.selesai FROM sesi_ujian s JOIN ujian u ON u.id=s.ujian_id WHERE s.id=?", v.SesiID).Scan(&sama); err != nil || !sama {
		t.Fatalf("batas salah: %v", err)
	}
}
func TestMulai_BelumMulaiSusulan(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	mulaiExec(t, f.c, "UPDATE ujian SET mulai=NOW()-INTERVAL 3 HOUR,selesai=NOW()-INTERVAL 2 HOUR WHERE id=?", f.u)
	id := mulaiExec(t, f.c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,seed_acak,tambahan_menit,susulan_mulai,susulan_selesai) VALUES (?,?,'belum_mulai',NULL,42,15,NOW()-INTERVAL 1 MINUTE,NOW()+INTERVAL 2 HOUR)", f.u, f.p.SiswaID)
	v := f.mulai(t)
	stored := mulaiBaca(t, f, id)
	if v.SesiID != id || v.Status != sesi.StatusSedangUjian || stored.seed != 42 || stored.device != f.p.DeviceHash || v.SisaDetik < 4495 || v.SisaDetik > 4500 {
		t.Fatalf("susulan %+v %+v", v, stored)
	}
	if _, err := f.c.Exec("SELECT SLEEP(1)"); err != nil {
		t.Fatal(err)
	}
	f.mulai(t)
	if mulaiBaca(t, f, id) != stored {
		t.Fatal("susulan direset")
	}
}
func TestMulai_BelumMulaiTokenBarisLama(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := mulaiExec(t, f.c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,seed_acak) VALUES (?,?,'belum_mulai',?,42)", f.u, f.p.SiswaID, strings.Repeat("b", 64))
	v := f.mulai(t)
	stored := mulaiBaca(t, f, id)
	if v.SesiID != id || v.Status != sesi.StatusSedangUjian || stored.device != f.p.DeviceHash || stored.seed != 42 {
		t.Fatalf("sesi pending %+v tersimpan %+v", v, stored)
	}
}

func TestMulai_PelanggaranSetelahBukaKunci(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	v := f.mulai(t)
	for range 2 {
		mulaiExec(t, f.c, "INSERT INTO pelanggaran(sesi_id,jenis,dicatat_pada) VALUES (?,?,NOW(3)-INTERVAL 2 SECOND)", v.SesiID, "blur")
	}
	a := f.mulai(t)
	if a.Pelanggaran != 2 {
		t.Fatal(a.Pelanggaran)
	}
	mulaiExec(t, f.c, "INSERT INTO buka_kunci(sesi_id,oleh,dibuka_pada) VALUES (?,?,NOW(3)-INTERVAL 1 SECOND)", v.SesiID, f.g)
	mulaiExec(t, f.c, "INSERT INTO pelanggaran(sesi_id,jenis,dicatat_pada) VALUES (?,?,NOW(3))", v.SesiID, "blur")
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", v.SesiID)
	before := mulaiBaca(t, f, v.SesiID)
	r := f.mulai(t)
	if r.Pelanggaran != 1 || r.Status != sesi.StatusKeluarPaksa || mulaiBaca(t, f, v.SesiID) != before {
		t.Fatalf("info %+v", r)
	}
}
func TestMulai_ErrorDomain(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	for _, tc := range []struct {
		nama  string
		p     sesi.Perangkat
		ujian uint64
		want  error
	}{{"404", sesi.Perangkat{SiswaID: 999999, DeviceHash: f.p.DeviceHash}, f.u, galat.ErrTidakDitemukan}, {"400", sesi.Perangkat{}, f.u, galat.ErrTidakValid}} {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := f.l.Mulai(context.Background(), tc.p, tc.ujian, "")
			if !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
		})
	}
	mulaiExec(t, f.c, "UPDATE ujian SET token_ujian=? WHERE id=?", "ABC234", f.u)
	_, err := f.l.Mulai(context.Background(), f.p, f.u, "")
	if !errors.Is(err, galat.ErrTerlarang) {
		t.Fatal(err)
	}
	v, err := f.l.Mulai(context.Background(), f.p, f.u, "ABC234")
	if err != nil {
		t.Fatal(err)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai' WHERE id=?", v.SesiID)
	_, err = f.l.Mulai(context.Background(), f.p, f.u, "")
	if !errors.Is(err, galat.ErrKonflik) {
		t.Fatal(err)
	}
}
func TestMulai_HashKosongTanpaQuery(t *testing.T) {
	l := sesi.BaruLayananDB(nil, nil)
	_, err := l.Mulai(context.Background(), sesi.Perangkat{}, 1, "")
	if !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestMulai_LoginTidakAdaAtauKedaluwarsa(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"hapus", "kedaluwarsa"} {
		t.Run(mode, func(t *testing.T) {
			f := mulaiBaru(t)
			q := "DELETE FROM sesi_login WHERE siswa_id=?"
			if mode == "kedaluwarsa" {
				q = "UPDATE sesi_login SET kedaluwarsa=NOW()-INTERVAL 1 SECOND WHERE siswa_id=?"
			}
			mulaiExec(t, f.c, q, f.p.SiswaID)
			mulaiTolak(t, f, sesi.ErrTokenLama)
		})
	}
}

func TestMulai_BelumMulaiLoginLamaDitolak(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	id := mulaiExec(t, f.c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,seed_acak) VALUES (?,?,'belum_mulai',NULL,42)", f.u, f.p.SiswaID)
	if _, err := auth.BaruPenyimpanDB(f.c).Buat(context.Background(), auth.SesiBaru{SiswaID: f.p.SiswaID}); err != nil {
		t.Fatal(err)
	}
	mulaiTolak(t, f, sesi.ErrTokenLama)
	var status string
	var device sql.NullString
	var mulai, batas sql.NullTime
	if err := f.c.QueryRow("SELECT status,device_token,mulai_pada,batas_waktu FROM sesi_ujian WHERE id=?", id).Scan(&status, &device, &mulai, &batas); err != nil {
		t.Fatal(err)
	}
	if status != "belum_mulai" || device.Valid || mulai.Valid || batas.Valid {
		t.Fatal("sesi pending dimulai oleh login lama")
	}
}
func TestMulai_JenisKosongDanLoginTerbaruKedaluwarsa(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	b, err := auth.BaruPenyimpanDB(f.c).Buat(context.Background(), auth.SesiBaru{SiswaID: f.p.SiswaID})
	if err != nil {
		t.Fatal(err)
	}
	mulaiExec(t, f.c, "UPDATE sesi_login SET kedaluwarsa=NOW()-INTERVAL 1 SECOND WHERE id=?", b.SesiID)
	f.p.Jenis = ""
	v := f.mulai(t)
	if stored := mulaiBaca(t, f, v.SesiID); stored.jenis.Valid {
		t.Fatal("jenis kosong harus SQL NULL")
	}
}
func TestMulai_ErrorDBDibungkus(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	v, err := f.l.Mulai(ctx, f.p, f.u, "")
	if !errors.Is(err, context.Canceled) || !strings.HasPrefix(err.Error(), "sesi: mulai: ") || v != (sesi.Info{}) {
		t.Fatalf("error DB %+v %v", v, err)
	}
}
