package master_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func seedPengguna(t *testing.T, conn *sql.DB, username, peran string, aktif bool) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, 'x', ?, ?, ?)`,
		username, username, peran, aktif,
	)
	if err != nil {
		t.Fatalf("seed pengguna %s: %v", username, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id pengguna %s: %v", username, err)
	}
	return uint64(id)
}

func TestMapel_BuatDanDaftar(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m1", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m1, err := layanan.Buat(ctx, adminID, " mtk-01 ", " Matematika ")
	if err != nil {
		t.Fatalf("Buat mtk: %v", err)
	}
	if m1.ID == 0 || m1.Kode != "MTK-01" || m1.Nama != "Matematika" {
		t.Fatalf("hasil Buat tidak sesuai: %+v", m1)
	}

	m2, err := layanan.Buat(ctx, adminID, "bin", "Bahasa Indonesia")
	if err != nil {
		t.Fatalf("Buat bin: %v", err)
	}

	diambil, err := layanan.Ambil(ctx, m1.ID)
	if err != nil {
		t.Fatalf("Ambil: %v", err)
	}
	if diambil != m1 {
		t.Fatalf("Ambil = %+v, harap %+v", diambil, m1)
	}

	daftar, err := layanan.Daftar(ctx)
	if err != nil {
		t.Fatalf("Daftar: %v", err)
	}
	if len(daftar) != 2 || daftar[0].ID != m2.ID || daftar[1].ID != m1.ID {
		t.Fatalf("urutan Daftar = %+v, harap [BIN, MTK-01]", daftar)
	}
}

func TestMapel_KodeDipakai(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m2", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m1, err := layanan.Buat(ctx, adminID, "IPA", "Ilmu Pengetahuan Alam")
	if err != nil {
		t.Fatalf("Buat pertama: %v", err)
	}
	if _, err := layanan.Buat(ctx, adminID, "ipa", "IPA Duplikat"); !errors.Is(err, master.ErrKodeMapelDipakai) {
		t.Fatalf("Buat duplikat = %v, harap ErrKodeMapelDipakai", err)
	}

	m2, err := layanan.Buat(ctx, adminID, "IPS", "Ilmu Pengetahuan Sosial")
	if err != nil {
		t.Fatalf("Buat kedua: %v", err)
	}
	if _, err := layanan.Ubah(ctx, adminID, m2.ID, "IPA", "IPS Diubah"); !errors.Is(err, master.ErrKodeMapelDipakai) {
		t.Fatalf("Ubah ke kode terpakai = %v, harap ErrKodeMapelDipakai", err)
	}
	_ = m1
}

func TestMapel_InputTidakSah(t *testing.T) {
	layanan := master.BaruLayanan(nil)
	kasus := []struct {
		namaTest, kode, nama string
	}{
		{"kode kosong", "   ", "Matematika"},
		{"kode terlalu panjang", strings.Repeat("A", 21), "Matematika"},
		{"kode karakter ilegal", "MTK_01", "Matematika"},
		{"kode spasi tengah", "MTK 01", "Matematika"},
		{"nama kosong", "MTK", "   "},
		{"nama lebih 100 rune", "MTK", strings.Repeat("a", 101)},
	}
	for _, k := range kasus {
		t.Run(k.namaTest, func(t *testing.T) {
			if _, err := layanan.Buat(context.Background(), 1, k.kode, k.nama); !errors.Is(err, master.ErrInputMapel) {
				t.Fatalf("Buat(%q, %q) = %v, harap ErrInputMapel", k.kode, k.nama, err)
			}
			if _, err := layanan.Ubah(context.Background(), 1, 1, k.kode, k.nama); !errors.Is(err, master.ErrInputMapel) {
				t.Fatalf("Ubah(%q, %q) = %v, harap ErrInputMapel", k.kode, k.nama, err)
			}
		})
	}
}

func TestMapel_UbahTidakAda(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m3", "admin", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := layanan.Ubah(ctx, adminID, 999999, "MTK", "Matematika"); !errors.Is(err, master.ErrMapelTidakAda) {
		t.Fatalf("Ubah ID tak ada = %v, harap ErrMapelTidakAda", err)
	}
	if _, err := layanan.Ambil(ctx, 999999); !errors.Is(err, master.ErrMapelTidakAda) {
		t.Fatalf("Ambil ID tak ada = %v, harap ErrMapelTidakAda", err)
	}
}

func TestMapel_HapusDipakaiUjian(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m4", "admin", true)
	guruID := seedPengguna(t, conn, "guru_m4", "guru", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := layanan.Buat(ctx, adminID, "FIS", "Fisika")
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai) VALUES ('UTS', ?, ?, 60, NOW(), NOW() + INTERVAL 1 HOUR)`,
		m.ID, guruID,
	); err != nil {
		t.Fatalf("seed ujian: %v", err)
	}

	if err := layanan.Hapus(ctx, adminID, m.ID); !errors.Is(err, master.ErrMapelDipakai) {
		t.Fatalf("Hapus mapel ber-ujian = %v, harap ErrMapelDipakai", err)
	}

	if _, err := layanan.Ambil(ctx, m.ID); err != nil {
		t.Fatalf("baris mapel seharusnya tetap ada setelah Hapus ditolak: %v", err)
	}
}

func TestMapel_HapusTanpaUjian(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m5", "admin", true)
	guruID := seedPengguna(t, conn, "guru_m5", "guru", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := layanan.Buat(ctx, adminID, "KIM", "Kimia")
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{guruID}); err != nil {
		t.Fatalf("AturGuru: %v", err)
	}

	if err := layanan.Hapus(ctx, adminID, m.ID); err != nil {
		t.Fatalf("Hapus tanpa ujian: %v", err)
	}
	if _, err := layanan.Ambil(ctx, m.ID); !errors.Is(err, master.ErrMapelTidakAda) {
		t.Fatalf("mapel seharusnya terhapus, didapat: %v", err)
	}

	var sisaGM int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM guru_mapel WHERE mapel_id = ?`, m.ID).Scan(&sisaGM); err != nil {
		t.Fatalf("hitung guru_mapel: %v", err)
	}
	if sisaGM != 0 {
		t.Fatalf("guru_mapel seharusnya terhapus CASCADE, sisa = %d", sisaGM)
	}
}

func TestMapel_AturGuru(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m6", "admin", true)
	g1 := seedPengguna(t, conn, "guru_m6_1", "guru", true)
	g2 := seedPengguna(t, conn, "guru_m6_2", "guru", true)
	g3 := seedPengguna(t, conn, "guru_m6_3", "guru", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := layanan.Buat(ctx, adminID, "BIO", "Biologi")
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}

	// Set awal dengan duplikat pada input.
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{g2, g1, g2}); err != nil {
		t.Fatalf("AturGuru awal: %v", err)
	}
	got, err := layanan.GuruMapel(ctx, m.ID)
	if err != nil {
		t.Fatalf("GuruMapel: %v", err)
	}
	if !slices.Equal(got, []uint64{g1, g2}) {
		t.Fatalf("GuruMapel = %v, harap [%d %d]", got, g1, g2)
	}

	// Ganti set + idempoten.
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{g3, g1}); err != nil {
		t.Fatalf("AturGuru ganti: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{g3, g1}); err != nil {
		t.Fatalf("AturGuru idempoten: %v", err)
	}
	got, err = layanan.GuruMapel(ctx, m.ID)
	if err != nil {
		t.Fatalf("GuruMapel setelah ganti: %v", err)
	}
	if !slices.Equal(got, []uint64{g1, g3}) {
		t.Fatalf("GuruMapel setelah ganti = %v, harap [%d %d]", got, g1, g3)
	}

	// Kosongkan penugasan.
	if err := layanan.AturGuru(ctx, adminID, m.ID, nil); err != nil {
		t.Fatalf("AturGuru kosong: %v", err)
	}
	got, err = layanan.GuruMapel(ctx, m.ID)
	if err != nil {
		t.Fatalf("GuruMapel kosong: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("GuruMapel kosong = %v, harap []", got)
	}
}

func TestMapel_AturGuruBukanGuru(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m7", "admin", true)
	guruAktif := seedPengguna(t, conn, "guru_m7_ok", "guru", true)
	guruNonaktif := seedPengguna(t, conn, "guru_m7_off", "guru", false)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := layanan.Buat(ctx, adminID, "EKO", "Ekonomi")
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{guruAktif}); err != nil {
		t.Fatalf("AturGuru awal: %v", err)
	}

	for _, tc := range []struct {
		nama string
		ids  []uint64
	}{
		{"admin", []uint64{adminID}},
		{"guru nonaktif", []uint64{guruAktif, guruNonaktif}},
		{"id tidak ada", []uint64{guruAktif, 999999}},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			if err := layanan.AturGuru(ctx, adminID, m.ID, tc.ids); !errors.Is(err, master.ErrBukanGuru) {
				t.Fatalf("AturGuru(%v) = %v, harap ErrBukanGuru", tc.ids, err)
			}
			got, err := layanan.GuruMapel(ctx, m.ID)
			if err != nil {
				t.Fatalf("GuruMapel: %v", err)
			}
			if !slices.Equal(got, []uint64{guruAktif}) {
				t.Fatalf("set lama berubah menjadi %v, harap [%d]", got, guruAktif)
			}
		})
	}
}

func TestMapel_MapelGuru(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m8", "admin", true)
	g1 := seedPengguna(t, conn, "guru_m8_1", "guru", true)
	g2 := seedPengguna(t, conn, "guru_m8_2", "guru", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m1, err := layanan.Buat(ctx, adminID, "GEO", "Geografi")
	if err != nil {
		t.Fatalf("Buat m1: %v", err)
	}
	m2, err := layanan.Buat(ctx, adminID, "SEJ", "Sejarah")
	if err != nil {
		t.Fatalf("Buat m2: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m1.ID, []uint64{g1, g2}); err != nil {
		t.Fatalf("AturGuru m1: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m2.ID, []uint64{g1}); err != nil {
		t.Fatalf("AturGuru m2: %v", err)
	}

	got1, err := layanan.MapelGuru(ctx, g1)
	if err != nil {
		t.Fatalf("MapelGuru g1: %v", err)
	}
	if !slices.Equal(got1, []uint64{m1.ID, m2.ID}) {
		t.Fatalf("MapelGuru g1 = %v, harap [%d %d]", got1, m1.ID, m2.ID)
	}

	got2, err := layanan.MapelGuru(ctx, g2)
	if err != nil {
		t.Fatalf("MapelGuru g2: %v", err)
	}
	if !slices.Equal(got2, []uint64{m1.ID}) {
		t.Fatalf("MapelGuru g2 = %v, harap [%d]", got2, m1.ID)
	}
}

func TestMapel_AuditDitulis(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_m9", "admin", true)
	guruID := seedPengguna(t, conn, "guru_m9", "guru", true)
	layanan := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := layanan.Buat(ctx, adminID, "PKN", "Pendidikan Kewarganegaraan")
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := layanan.Ubah(ctx, adminID, m.ID, "PPKN", "PPKn"); err != nil {
		t.Fatalf("Ubah: %v", err)
	}
	if err := layanan.AturGuru(ctx, adminID, m.ID, []uint64{guruID}); err != nil {
		t.Fatalf("AturGuru: %v", err)
	}
	if err := layanan.Hapus(ctx, adminID, m.ID); err != nil {
		t.Fatalf("Hapus: %v", err)
	}

	rows, err := conn.QueryContext(ctx, `SELECT aksi, pengguna_id, objek, objek_id FROM log_aktivitas ORDER BY id ASC`)
	if err != nil {
		t.Fatalf("query log_aktivitas: %v", err)
	}
	defer rows.Close()

	var aksiGot []string
	for rows.Next() {
		var aksi, objek string
		var uid, oid uint64
		if err := rows.Scan(&aksi, &uid, &objek, &oid); err != nil {
			t.Fatalf("scan log: %v", err)
		}
		if uid != adminID || objek != "mapel" || oid != m.ID {
			t.Fatalf("log tidak sesuai: uid=%d objek=%s oid=%d", uid, objek, oid)
		}
		aksiGot = append(aksiGot, aksi)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterasi log: %v", err)
	}

	aksiHarap := []string{
		string(audit.AksiMapelBuat),
		string(audit.AksiMapelUbah),
		string(audit.AksiMapelAturGuru),
		string(audit.AksiMapelHapus),
	}
	if !slices.Equal(aksiGot, aksiHarap) {
		t.Fatalf("aksi log = %v, harap %v", aksiGot, aksiHarap)
	}
}

func TestMapel_PengampuSemua(t *testing.T) {
	conn := testdb.Baru(t)
	layanan := master.BaruLayanan(conn)
	ctx := context.Background()

	adminID := seedPengguna(t, conn, "admin_mp", "admin", true)
	guruZ := seedPengguna(t, conn, "guru_z", "guru", true)
	guruA := seedPengguna(t, conn, "guru_a", "guru", true)
	guruOff := seedPengguna(t, conn, "guru_off", "guru", false)

	// Buat nama berbeda supaya urutan nama jelas (guru_a="Ani", guru_z="Zainal", guru_off="Budi").
	_, _ = conn.Exec(`UPDATE pengguna SET nama = 'Zainal' WHERE id = ?`, guruZ)
	_, _ = conn.Exec(`UPDATE pengguna SET nama = 'Ani' WHERE id = ?`, guruA)
	_, _ = conn.Exec(`UPDATE pengguna SET nama = 'Budi' WHERE id = ?`, guruOff)

	m1, err := layanan.Buat(ctx, adminID, "MTK", "Matematika")
	if err != nil {
		t.Fatalf("Buat m1: %v", err)
	}
	m2, err := layanan.Buat(ctx, adminID, "FIS", "Fisika")
	if err != nil {
		t.Fatalf("Buat m2: %v", err)
	}
	m3, err := layanan.Buat(ctx, adminID, "BIO", "Biologi")
	if err != nil {
		t.Fatalf("Buat m3: %v", err)
	}

	// Sisipkan langsung ke guru_mapel termasuk guru nonaktif dan admin (admin tidak boleh muncul).
	if _, err := conn.Exec(
		`INSERT INTO guru_mapel (pengguna_id, mapel_id) VALUES (?, ?), (?, ?), (?, ?), (?, ?)`,
		guruZ, m1.ID,
		guruA, m1.ID,
		guruOff, m2.ID,
		adminID, m1.ID,
	); err != nil {
		t.Fatalf("seed guru_mapel: %v", err)
	}

	peta, err := layanan.PengampuSemua(ctx)
	if err != nil {
		t.Fatalf("PengampuSemua: %v", err)
	}
	if _, ada := peta[m3.ID]; ada {
		t.Fatalf("mapel tanpa pengampu %d tidak boleh punya kunci di peta", m3.ID)
	}
	gotM1 := peta[m1.ID]
	if len(gotM1) != 2 {
		t.Fatalf("pengampu m1 = %+v, harap 2 (admin tidak boleh muncul)", gotM1)
	}
	if gotM1[0].ID != guruA || gotM1[0].Nama != "Ani" || !gotM1[0].Aktif ||
		gotM1[1].ID != guruZ || gotM1[1].Nama != "Zainal" || !gotM1[1].Aktif {
		t.Fatalf("urutan/isi pengampu m1 = %+v", gotM1)
	}
	gotM2 := peta[m2.ID]
	if len(gotM2) != 1 || gotM2[0].ID != guruOff || gotM2[0].Aktif {
		t.Fatalf("pengampu nonaktif m2 = %+v, harap Budi Aktif=false", gotM2)
	}
}

func TestKodeMapelSah(t *testing.T) {
	kasus := []struct {
		kode string
		sah  bool
	}{
		{" mtk ", true},
		{"B-IND1", true},
		{"", false},
		{"   ", false},
		{strings.Repeat("A", 21), false},
		{"MT K", false},
		{"MTK_1", false},
	}
	for _, tc := range kasus {
		if got := master.KodeMapelSah(tc.kode); got != tc.sah {
			t.Errorf("KodeMapelSah(%q) = %v, harap %v", tc.kode, got, tc.sah)
		}
	}
}

func TestMapel_KKM(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_kkm", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	m, err := l.Buat(ctx, adminID, "KKM-1", "Matematika")
	if err != nil || m.KKM != master.BawaanKKM {
		t.Fatalf("Buat: %+v, %v; harap KKM %d", m, err, master.BawaanKKM)
	}
	for _, salah := range []int{-1, 101} {
		if err := l.AturKKM(ctx, adminID, m.ID, salah); !errors.Is(err, master.ErrKKMTidakSah) {
			t.Fatalf("kkm %d: %v", salah, err)
		}
	}
	if err := l.AturKKM(ctx, adminID, 999999, 70); !errors.Is(err, master.ErrMapelTidakAda) {
		t.Fatalf("mapel tak ada: %v", err)
	}
	if err := l.AturKKM(ctx, adminID, m.ID, 70); err != nil {
		t.Fatalf("AturKKM: %v", err)
	}
	if a, err := l.Ambil(ctx, m.ID); err != nil || a.KKM != 70 {
		t.Fatalf("Ambil = %+v, %v", a, err)
	}
	u, err := l.Ubah(ctx, adminID, m.ID, "KKM-1", "Matematika Wajib")
	if err != nil || u.KKM != 70 {
		t.Fatalf("Ubah mengembalikan KKM %d (%v); harap 70", u.KKM, err)
	}
	if d, err := l.Daftar(ctx); err != nil || len(d) == 0 || d[0].KKM != 70 {
		t.Fatalf("Daftar = %+v, %v", d, err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'mapel.atur_kkm'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit = %d, %v", n, err)
	}
	if !master.Tuntas(70, 70) || master.Tuntas(69.9, 70) {
		t.Fatal("Tuntas salah")
	}
}
