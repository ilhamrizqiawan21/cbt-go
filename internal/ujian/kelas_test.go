package ujian_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
	"cbt-go/internal/ujian"
)

func seedKelas(t *testing.T, conn *sql.DB, nama string, tingkat int) uint64 {
	t.Helper()
	res, err := conn.Exec(`INSERT INTO kelas (nama, tingkat) VALUES (?, ?)`, nama, tingkat)
	if err != nil {
		t.Fatalf("seed kelas %s: %v", nama, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id kelas %s: %v", nama, err)
	}
	return uint64(id)
}

func seedSiswaDiKelas(t *testing.T, conn *sql.DB, nis string, kelasID uint64) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO siswa (nis, nama, kelas_id, aktif) VALUES (?, ?, ?, TRUE)`,
		nis, "Siswa "+nis, kelasID,
	)
	if err != nil {
		t.Fatalf("seed siswa %s: %v", nis, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id siswa %s: %v", nis, err)
	}
	return uint64(id)
}

func TestAturKelas_GantiSet(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Kelas", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}

	k1 := seedKelas(t, conn, "7A", 7)
	k2 := seedKelas(t, conn, "7B", 7)
	k3 := seedKelas(t, conn, "7C", 7)

	// Tambah dengan duplikat input -> terdeduplikasi
	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k2, k1, k2}); err != nil {
		t.Fatalf("AturKelas 1: %v", err)
	}
	got, err := ul.KelasUjian(ctx, pengelola, u.ID)
	if err != nil {
		t.Fatalf("KelasUjian 1: %v", err)
	}
	if !slices.Equal(got, []uint64{k1, k2}) {
		t.Fatalf("KelasUjian 1 = %v, harap [%d %d]", got, k1, k2)
	}

	// Idempoten pada set yang sama
	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k1, k2}); err != nil {
		t.Fatalf("AturKelas idempoten: %v", err)
	}

	// Ganti set: cabut k1, tambah k3
	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k3, k2}); err != nil {
		t.Fatalf("AturKelas ganti: %v", err)
	}
	got, err = ul.KelasUjian(ctx, pengelola, u.ID)
	if err != nil {
		t.Fatalf("KelasUjian 2: %v", err)
	}
	if !slices.Equal(got, []uint64{k2, k3}) {
		t.Fatalf("KelasUjian 2 = %v, harap [%d %d]", got, k2, k3)
	}

	// Set kosong mencabut semua
	if err := ul.AturKelas(ctx, pengelola, u.ID, nil); err != nil {
		t.Fatalf("AturKelas kosong: %v", err)
	}
	got, err = ul.KelasUjian(ctx, pengelola, u.ID)
	if err != nil {
		t.Fatalf("KelasUjian kosong: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("KelasUjian kosong = %v, harap []", got)
	}
}

func TestAturKelas_KelasTidakAda(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Kelas", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	k1 := seedKelas(t, conn, "8A", 8)
	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k1}); err != nil {
		t.Fatalf("AturKelas awal: %v", err)
	}

	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k1, 999999}); !errors.Is(err, ujian.ErrInputUjian) {
		t.Fatalf("AturKelas tidak ada = %v, harap ErrInputUjian", err)
	}
	got, err := ul.KelasUjian(ctx, pengelola, u.ID)
	if err != nil {
		t.Fatalf("KelasUjian: %v", err)
	}
	if !slices.Equal(got, []uint64{k1}) {
		t.Fatalf("set lama berubah menjadi %v, harap [%d]", got, k1)
	}
}

func TestAturKelas_CabutKelasBersesi(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	mulai := waktuWIB(2026, 12, 10, 8, 0)
	selesai := waktuWIB(2026, 12, 10, 10, 0)

	u1, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian 1", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat u1: %v", err)
	}
	u2, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian 2", MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: selesai,
	})
	if err != nil {
		t.Fatalf("Buat u2: %v", err)
	}

	k1 := seedKelas(t, conn, "9A", 9)
	k2 := seedKelas(t, conn, "9B", 9)
	siswa1 := seedSiswaDiKelas(t, conn, "S-UK-1", k1)
	siswa2 := seedSiswaDiKelas(t, conn, "S-UK-2", k2)

	if err := ul.AturKelas(ctx, pengelola, u1.ID, []uint64{k1, k2}); err != nil {
		t.Fatalf("AturKelas u1: %v", err)
	}
	if err := ul.AturKelas(ctx, pengelola, u2.ID, []uint64{k2}); err != nil {
		t.Fatalf("AturKelas u2: %v", err)
	}

	// siswa1 (k1) punya sesi di u1; siswa2 (k2) punya sesi di u2 saja.
	seedSesiUjian(t, conn, u1.ID, siswa1, "sedang_ujian")
	seedSesiUjian(t, conn, u2.ID, siswa2, "selesai")

	// Mencabut k1 dari u1 -> ditolak ErrUjianDipakai, set lama utuh.
	if err := ul.AturKelas(ctx, pengelola, u1.ID, []uint64{k2}); !errors.Is(err, ujian.ErrUjianDipakai) {
		t.Fatalf("cabut k1 bersesi di u1 = %v, harap ErrUjianDipakai", err)
	}
	got, _ := ul.KelasUjian(ctx, pengelola, u1.ID)
	if !slices.Equal(got, []uint64{k1, k2}) {
		t.Fatalf("set lama u1 berubah menjadi %v, harap [%d %d]", got, k1, k2)
	}

	// Mencabut k2 dari u1 (k2 hanya punya sesi di u2, bukan u1) -> diizinkan.
	if err := ul.AturKelas(ctx, pengelola, u1.ID, []uint64{k1}); err != nil {
		t.Fatalf("cabut k2 dari u1 (sesi hanya di u2): %v", err)
	}
	got, _ = ul.KelasUjian(ctx, pengelola, u1.ID)
	if !slices.Equal(got, []uint64{k1}) {
		t.Fatalf("KelasUjian u1 = %v, harap [%d]", got, k1)
	}
}

func TestAturKelas_Lebih100(t *testing.T) {
	conn := testdb.Baru(t)
	ul := ujian.BaruLayanan(conn, akses.Baru(conn))
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

	ids := make([]uint64, ujian.MaksKelasPerUjian+1)
	for i := range ids {
		ids[i] = uint64(i + 1)
	}
	if err := ul.AturKelas(context.Background(), admin, 1, ids); !errors.Is(err, ujian.ErrInputUjian) {
		t.Fatalf("AturKelas > 100 = %v, harap ErrInputUjian", err)
	}
}

func TestAturKelas_IDOR(t *testing.T) {
	conn, ul, _, _, guruAID, guruBID, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	uA, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian A", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat uA: %v", err)
	}

	if err := ul.AturKelas(ctx, guruB, uA.ID, nil); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB AturKelas = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ul.KelasUjian(ctx, guruA, uA.ID); err != nil {
		t.Fatalf("guruA pengampu KelasUjian: %v", err)
	}
	if _, err := ul.KelasUjian(ctx, guruB, uA.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB KelasUjian = %v, harap ErrTidakBerwenang", err)
	}
}

func TestAturKelas_AuditDitulis(t *testing.T) {
	conn, ul, _, _, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pengelola := adminUji(t, conn) // UJ-07: jadwal diatur admin
	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Audit Kelas", MapelID: mapelAID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	k1 := seedKelas(t, conn, "7D", 7)
	if err := ul.AturKelas(ctx, pengelola, u.ID, []uint64{k1}); err != nil {
		t.Fatalf("AturKelas: %v", err)
	}

	var jumlah int
	if err := conn.QueryRow(
		`SELECT COUNT(*) FROM log_aktivitas WHERE objek='ujian' AND objek_id=? AND aksi=?`,
		u.ID, string(audit.AksiUjianAturKelas),
	).Scan(&jumlah); err != nil {
		t.Fatalf("query audit: %v", err)
	}
	if jumlah != 1 {
		t.Fatalf("jumlah audit ujian.atur_kelas = %d, harap 1", jumlah)
	}
}

func TestDaftarKelasUjian_PetaDanOtorisasiTanpaNPlusSatu(t *testing.T) {
	conn, ul, _, adminID, guruAID, guruBID, mapelAID, mapelBID := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	buat := func(p auth.Pelaku, judul string, mapel uint64) uint64 {
		u, err := ul.Buat(ctx, p, ujian.Masukan{
			Judul: judul, MapelID: mapel, DurasiMenit: 60,
			Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
		})
		if err != nil {
			t.Fatalf("Buat %s: %v", judul, err)
		}
		return u.ID
	}
	uA1 := buat(admin, "A1", mapelAID)
	uA2 := buat(admin, "A2", mapelAID)
	uB := buat(admin, "B1", mapelBID)
	k1 := seedKelas(t, conn, "7A", 7)
	k2 := seedKelas(t, conn, "7B", 7)
	if err := ul.AturKelas(ctx, admin, uA1, []uint64{k1, k2}); err != nil {
		t.Fatal(err)
	}
	if err := ul.AturKelas(ctx, admin, uB, []uint64{k2}); err != nil {
		t.Fatal(err)
	}

	got, err := ul.DaftarKelasUjian(ctx, guruA)
	if err != nil {
		t.Fatalf("DaftarKelasUjian guru: %v", err)
	}
	if !slices.Equal(got[uA1], []uint64{k1, k2}) || len(got[uA2]) != 0 {
		t.Fatalf("peta guruA = %v", got)
	}
	if _, ada := got[uB]; ada {
		t.Fatal("guru A melihat kelas ujian guru B")
	}
	if gotB, err := ul.DaftarKelasUjian(ctx, guruB); err != nil || !slices.Equal(gotB[uB], []uint64{k2}) {
		t.Fatalf("peta guruB = %v, %v", gotB, err)
	}
	gotAdmin, err := ul.DaftarKelasUjian(ctx, admin)
	if err != nil || !slices.Equal(gotAdmin[uB], []uint64{k2}) || !slices.Equal(gotAdmin[uA1], []uint64{k1, k2}) {
		t.Fatalf("peta admin = %v, %v", gotAdmin, err)
	}
	if _, err := ul.DaftarKelasUjian(ctx, auth.Pelaku{ID: 1, Peran: auth.PeranSiswa}); err == nil {
		t.Fatal("siswa tidak boleh")
	}

}

func TestAturKelas_CakupanRombelGuru(t *testing.T) {
	conn, ul, m, adminID, guruID, _, mapelID, _ := setupLayanan(t)
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruID, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	k1 := seedKelas(t, conn, "8A", 8)
	k2 := seedKelas(t, conn, "8B", 8)

	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian rombel", MapelID: mapelID, DurasiMenit: 60,
		Mulai: waktuWIB(2026, 12, 10, 8, 0), Selesai: waktuWIB(2026, 12, 10, 10, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ul.AturKelas(ctx, admin, u.ID, []uint64{k2}); err != nil {
		t.Fatalf("admin atur rombel: %v", err)
	}
	if err := m.AturGuruRombel(ctx, adminID, mapelID, []uint64{guruID}, map[uint64][]uint64{guruID: {k1}}); err != nil {
		t.Fatal(err)
	}
	if err := m.AturGuru(ctx, adminID, mapelID, []uint64{guruID}); err != nil {
		t.Fatal(err)
	}
	if _, err := ul.KelasUjian(ctx, guru, u.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru masih dapat membaca ujian rombel luar cakupan: %v", err)
	}
	if daftar, err := ul.Daftar(ctx, guru); err != nil || len(daftar) != 0 {
		t.Fatalf("daftar ujian guru memuat rombel luar cakupan: %+v, %v", daftar, err)
	}
	if err := ul.AturKelas(ctx, admin, u.ID, []uint64{k1}); err != nil {
		t.Fatal(err)
	}
	if err := ul.AturKelas(ctx, guru, u.ID, []uint64{k1, k2}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru dapat menambah rombel di luar cakupan: %v", err)
	}
	if ids, err := ul.KelasUjian(ctx, guru, u.ID); err != nil || !slices.Equal(ids, []uint64{k1}) {
		t.Fatalf("kelas ujian yang sah berubah: %v, %v", ids, err)
	}
}
