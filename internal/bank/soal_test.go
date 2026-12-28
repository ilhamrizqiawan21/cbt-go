package bank_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/master"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
	"cbt-go/internal/ujian"
)

var opsiPGSah = json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`)
var kunciPGSah = json.RawMessage(`"B"`)
var opsiJodohSah = json.RawMessage(`{"kiri":[{"id":"k1","teks":"Ibu kota RI"}],"kanan":[{"id":"n1","teks":"Jakarta"},{"id":"n2","teks":"Bandung"}]}`)
var kunciJodohSah = json.RawMessage(`{"k1":"n1"}`)

func seedPenggunaBank(t *testing.T, conn *sql.DB, username, peran string) uint64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO pengguna (username, password_hash, nama, peran, aktif) VALUES (?, 'x', ?, ?, TRUE)`,
		username, username, peran,
	)
	if err != nil {
		t.Fatalf("seed pengguna %s: %v", username, err)
	}
	id, _ := res.LastInsertId()
	return uint64(id)
}

func seedSesiBank(t *testing.T, conn *sql.DB, ujianID uint64, nis, status string) uint64 {
	t.Helper()
	resK, err := conn.Exec(`INSERT INTO kelas (nama, tingkat) VALUES (?, 7)`, "K-"+nis)
	if err != nil {
		t.Fatalf("seed kelas: %v", err)
	}
	kelasID, _ := resK.LastInsertId()
	resS, err := conn.Exec(
		`INSERT INTO siswa (nis, nama, kelas_id, aktif) VALUES (?, ?, ?, TRUE)`,
		nis, "Siswa "+nis, kelasID,
	)
	if err != nil {
		t.Fatalf("seed siswa: %v", err)
	}
	siswaID, _ := resS.LastInsertId()
	res, err := conn.Exec(
		`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, ?, 111)`,
		ujianID, siswaID, status,
	)
	if err != nil {
		t.Fatalf("seed sesi_ujian: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("id sesi_ujian: %v", err)
	}
	return uint64(id)
}

func seedPesertaMulaiBank(t *testing.T, conn *sql.DB, ujianID uint64, n int) sesi.Perangkat {
	t.Helper()
	resK, err := conn.Exec(`INSERT INTO kelas (nama, tingkat) VALUES (?, 7)`, fmt.Sprintf("K-MULAI-%d", n))
	if err != nil {
		t.Fatalf("seed kelas mulai: %v", err)
	}
	kelasID, _ := resK.LastInsertId()
	resS, err := conn.Exec(`INSERT INTO siswa (nis, nama, kelas_id, aktif) VALUES (?, ?, ?, TRUE)`, fmt.Sprintf("MULAI-%d", n), "Siswa Mulai", kelasID)
	if err != nil {
		t.Fatalf("seed siswa mulai: %v", err)
	}
	siswaID, _ := resS.LastInsertId()
	if _, err := conn.Exec(`INSERT INTO ujian_kelas (ujian_id, kelas_id) VALUES (?, ?)`, ujianID, kelasID); err != nil {
		t.Fatalf("seed ujian_kelas mulai: %v", err)
	}
	terbit, err := auth.BaruPenyimpanDB(conn).Buat(context.Background(), auth.SesiBaru{SiswaID: uint64(siswaID)})
	if err != nil {
		t.Fatalf("seed sesi login mulai: %v", err)
	}
	hash := sha256.Sum256([]byte(terbit.DeviceToken))
	return sesi.Perangkat{SiswaID: uint64(siswaID), DeviceHash: hex.EncodeToString(hash[:]), Jenis: "laptop"}
}

func setupBank(t *testing.T) (*sql.DB, *bank.LayananSoal, uint64, uint64, uint64, uint64) {
	t.Helper()
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminID := seedPenggunaBank(t, conn, "admin_bs", "admin")
	guruAID := seedPenggunaBank(t, conn, "guru_a_bs", "guru")
	guruBID := seedPenggunaBank(t, conn, "guru_b_bs", "guru")

	ml := master.BaruLayanan(conn)
	mA, err := ml.Buat(ctx, adminID, "MTK-BS", "Matematika")
	if err != nil {
		t.Fatalf("Buat mapelA: %v", err)
	}
	if err := ml.AturGuru(ctx, adminID, mA.ID, []uint64{guruAID}); err != nil {
		t.Fatalf("AturGuru A: %v", err)
	}

	ax := akses.Baru(conn)
	ul := ujian.BaruLayanan(conn, ax)
	u, err := ul.Buat(ctx, adminUji(t, conn), ujian.Masukan{
		Judul: "Ujian Bank", MapelID: mA.ID, DurasiMenit: 60,
		Mulai:   time.Date(2026, 12, 10, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
		Selesai: time.Date(2026, 12, 10, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600)),
	})
	if err != nil {
		t.Fatalf("Buat ujian: %v", err)
	}

	return conn, bank.BaruLayananSoal(conn, ax), adminID, guruAID, guruBID, u.ID
}

func TestSoal_BuatTigaTipe(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	s1, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe:       bank.TipePG,
		Pertanyaan: "  1 + 1 = ?  ",
		Opsi:       opsiPGSah,
		Kunci:      kunciPGSah,
	})
	if err != nil {
		t.Fatalf("Buat PG: %v", err)
	}
	if s1.Urutan != 1 || s1.BobotSeratus != 200 || s1.ArahTeks != "ltr" || s1.Pertanyaan != "1 + 1 = ?" {
		t.Fatalf("s1 tidak sesuai: %+v", s1)
	}

	s2, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe:         bank.TipeMenjodohkan,
		Pertanyaan:   "Pasangkan",
		ArahTeks:     "rtl",
		Opsi:         opsiJodohSah,
		Kunci:        kunciJodohSah,
		BobotSeratus: 250,
	})
	if err != nil {
		t.Fatalf("Buat Menjodohkan: %v", err)
	}
	if s2.Urutan != 2 || s2.BobotSeratus != 250 || s2.ArahTeks != "rtl" {
		t.Fatalf("s2 tidak sesuai: %+v", s2)
	}

	s3, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe:       bank.TipeEssayKertas,
		Pertanyaan: "Jelaskan fotosintesis",
	})
	if err != nil {
		t.Fatalf("Buat EssayKertas: %v", err)
	}
	if s3.Urutan != 3 || s3.BobotSeratus != 200 {
		t.Fatalf("s3 tidak sesuai: %+v", s3)
	}

	var opsiNull, kunciNull sql.NullString
	if err := conn.QueryRow(`SELECT opsi, kunci FROM soal WHERE id = ?`, s3.ID).Scan(&opsiNull, &kunciNull); err != nil {
		t.Fatalf("cek opsi/kunci essay: %v", err)
	}
	if opsiNull.Valid || kunciNull.Valid {
		t.Fatalf("essay_kertas opsi/kunci harus NULL, dapat valid=%v/%v", opsiNull.Valid, kunciNull.Valid)
	}

	daftar, err := ls.Daftar(ctx, guruA, ujianID)
	if err != nil {
		t.Fatalf("Daftar: %v", err)
	}
	if len(daftar) != 3 || daftar[0].ID != s1.ID || daftar[1].ID != s2.ID || daftar[2].ID != s3.ID {
		t.Fatalf("Daftar tidak urut: %+v", daftar)
	}
	if daftar[1].BobotSeratus != 250 || string(daftar[0].Kunci) != `"B"` {
		t.Fatalf("Daftar bobot/kunci tidak persis: %+v", daftar)
	}
}

func TestSoal_InputTidakSah(t *testing.T) {
	_, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx := context.Background()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	kasus := []struct {
		nama   string
		m      bank.MasukanSoal
		target error
	}{
		{"pertanyaan kosong", bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "   "}, bank.ErrInputSoal},
		{"pertanyaan terlalu panjang", bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: strings.Repeat("a", bank.MaksRunePertanyaan+1)}, bank.ErrInputSoal},
		{"arah x", bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Tanya", ArahTeks: "x"}, bank.ErrInputSoal},
		{"bobot -1", bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Tanya", BobotSeratus: -1}, bank.ErrInputSoal},
		{"bobot 10001", bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Tanya", BobotSeratus: 10001}, bank.ErrInputSoal},
		{"opsi PG 3 elemen", bank.MasukanSoal{
			Tipe:       bank.TipePG,
			Pertanyaan: "PG",
			Opsi:       json.RawMessage(`[{"id":"A","teks":"1"},{"id":"B","teks":"2"},{"id":"C","teks":"3"}]`),
			Kunci:      kunciPGSah,
		}, bank.ErrOpsiTidakSah},
		{"kunci PG E", bank.MasukanSoal{
			Tipe:       bank.TipePG,
			Pertanyaan: "PG",
			Opsi:       opsiPGSah,
			Kunci:      json.RawMessage(`"E"`),
		}, bank.ErrKunciTidakSah},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := ls.Buat(ctx, guruA, ujianID, tc.m)
			if !errors.Is(err, bank.ErrInputSoal) {
				t.Fatalf("Buat(%s) = %v, harap ErrInputSoal", tc.nama, err)
			}
			if !errors.Is(err, tc.target) {
				t.Fatalf("Buat(%s) = %v, harap membungkus %v", tc.nama, err, tc.target)
			}
		})
	}
}

func TestSoal_Maks200(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	for i := 1; i <= bank.MaksSoalPerUjian; i++ {
		if _, err := conn.Exec(
			`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan) VALUES (?, ?, 'essay_kertas', ?)`,
			ujianID, i, fmt.Sprintf("Soal %d", i),
		); err != nil {
			t.Fatalf("seed soal %d: %v", i, err)
		}
	}

	if _, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Ke-201",
	}); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("Buat ke-201 = %v, harap ErrInputSoal", err)
	}
}

func TestSoal_DitolakSaatUjianBerjalan(t *testing.T) {
	conn, dasar, _, guruAID, _, ujianID := setupBank(t)
	ls := dasar.DenganPenghitungUlang(penghitungPenilaian())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	s1, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Awal",
	})
	if err != nil {
		t.Fatalf("Buat awal: %v", err)
	}

	// Sesi selesai saja -> boleh.
	seedSesiBank(t, conn, ujianID, "BS-SEL", "selesai")
	if _, err := ls.Ubah(ctx, guruA, s1.ID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Ubah Selesai",
	}); err != nil {
		t.Fatalf("Ubah saat hanya sesi selesai: %v", err)
	}

	// Sesi sedang_ujian -> semua mutasi ditolak ErrSoalTerkunci.
	seedSesiBank(t, conn, ujianID, "BS-JLN", "sedang_ujian")
	cekTerkunci := func(label string, err error) {
		t.Helper()
		if !errors.Is(err, bank.ErrSoalTerkunci) {
			t.Fatalf("%s saat berjalan = %v, harap ErrSoalTerkunci", label, err)
		}
	}
	_, err = ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Baru"})
	cekTerkunci("Buat sedang_ujian", err)
	_, err = ls.Ubah(ctx, guruA, s1.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Ubah"})
	cekTerkunci("Ubah sedang_ujian", err)
	cekTerkunci("Hapus sedang_ujian", ls.Hapus(ctx, guruA, s1.ID))
	cekTerkunci("AturUrutan sedang_ujian", ls.AturUrutan(ctx, guruA, ujianID, []uint64{s1.ID}))

	// Sesi keluar_paksa juga mengunci.
	if _, err := conn.Exec(`UPDATE sesi_ujian SET status = 'keluar_paksa' WHERE ujian_id = ? AND status = 'sedang_ujian'`, ujianID); err != nil {
		t.Fatalf("update keluar_paksa: %v", err)
	}
	_, err = ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Baru 2"})
	cekTerkunci("Buat keluar_paksa", err)

	daftar, _ := ls.Daftar(ctx, guruA, ujianID)
	if len(daftar) != 1 || daftar[0].Pertanyaan != "Ubah Selesai" {
		t.Fatalf("data soal berubah saat terkunci: %+v", daftar)
	}
}

func TestSoal_HapusMerapatkanUrutanDanAturUrutan(t *testing.T) {
	conn, ls, adminID, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	var ids []uint64
	for i := 1; i <= 3; i++ {
		s, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
			Tipe: bank.TipeEssayKertas, Pertanyaan: fmt.Sprintf("S%d", i),
		})
		if err != nil {
			t.Fatalf("Buat %d: %v", i, err)
		}
		ids = append(ids, s.ID)
	}

	// Hapus soal tengah (urutan 2) -> urutan 3 menjadi 2.
	if err := ls.Hapus(ctx, guruA, ids[1]); err != nil {
		t.Fatalf("Hapus tengah: %v", err)
	}
	daftar, _ := ls.Daftar(ctx, guruA, ujianID)
	if len(daftar) != 2 || daftar[0].Urutan != 1 || daftar[1].Urutan != 2 || daftar[1].ID != ids[2] {
		t.Fatalf("urutan pasca hapus = %+v", daftar)
	}

	// AturUrutan permutasi sah
	if err := ls.AturUrutan(ctx, guruA, ujianID, []uint64{ids[2], ids[0]}); err != nil {
		t.Fatalf("AturUrutan sah: %v", err)
	}
	daftar, _ = ls.Daftar(ctx, guruA, ujianID)
	if daftar[0].ID != ids[2] || daftar[0].Urutan != 1 || daftar[1].ID != ids[0] || daftar[1].Urutan != 2 {
		t.Fatalf("urutan pasca AturUrutan = %+v", daftar)
	}

	// Seed ujian lain untuk uji id ujian lain
	resU, err := conn.Exec(
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai)
		 SELECT 'Ujian Lain', mapel_id, ?, 60, mulai, selesai FROM ujian WHERE id = ?`,
		adminID, ujianID,
	)
	if err != nil {
		t.Fatalf("seed ujian lain: %v", err)
	}
	uLainID, _ := resU.LastInsertId()
	resS, _ := conn.Exec(`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan) VALUES (?, 1, 'essay_kertas', 'Lain')`, uLainID)
	sLainID, _ := resS.LastInsertId()

	// Permutasi salah: kurang satu, lebih satu, duplikat, id ujian lain -> ErrInputSoal
	for _, tc := range []struct {
		nama string
		seq  []uint64
	}{
		{"kurang satu", []uint64{ids[0]}},
		{"lebih satu", []uint64{ids[0], ids[2], uint64(sLainID)}},
		{"duplikat", []uint64{ids[0], ids[0]}},
		{"id ujian lain", []uint64{ids[0], uint64(sLainID)}},
	} {
		if err := ls.AturUrutan(ctx, guruA, ujianID, tc.seq); !errors.Is(err, bank.ErrInputSoal) {
			t.Fatalf("AturUrutan(%s) = %v, harap ErrInputSoal", tc.nama, err)
		}
	}
}

func TestSoal_IDOR(t *testing.T) {
	_, ls, _, guruAID, guruBID, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}

	s1, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe: bank.TipeEssayKertas, Pertanyaan: "Soal A",
	})
	if err != nil {
		t.Fatalf("Buat s1: %v", err)
	}

	if _, err := ls.Buat(ctx, guruB, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "X"}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Buat = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ls.Ubah(ctx, guruB, s1.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "X"}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Ubah = %v, harap ErrTidakBerwenang", err)
	}
	if err := ls.Hapus(ctx, guruB, s1.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Hapus = %v, harap ErrTidakBerwenang", err)
	}
	if err := ls.AturUrutan(ctx, guruB, ujianID, []uint64{s1.ID}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB AturUrutan = %v, harap ErrTidakBerwenang", err)
	}
	if _, err := ls.Daftar(ctx, guruB, ujianID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guruB Daftar = %v, harap ErrTidakBerwenang", err)
	}
}

func TestSoal_AuditTanpaKunci(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}

	const kunciUnik = "KUNCI_RAHASIA_PG_D"
	opsi := json.RawMessage(`[{"id":"A","teks":"1"},{"id":"B","teks":"2"},{"id":"C","teks":"3"},{"id":"D","teks":"` + kunciUnik + `"}]`)

	s, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Pilih D", Opsi: opsi, Kunci: json.RawMessage(`"D"`),
	})
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := ls.Ubah(ctx, guruA, s.ID, bank.MasukanSoal{
		Tipe: bank.TipePG, Pertanyaan: "Pilih C", Opsi: opsi, Kunci: json.RawMessage(`"C"`),
	}); err != nil {
		t.Fatalf("Ubah: %v", err)
	}
	if err := ls.AturUrutan(ctx, guruA, ujianID, []uint64{s.ID}); err != nil {
		t.Fatalf("AturUrutan: %v", err)
	}
	if err := ls.Hapus(ctx, guruA, s.ID); err != nil {
		t.Fatalf("Hapus: %v", err)
	}

	rows, err := conn.Query(`SELECT aksi, detail FROM log_aktivitas WHERE objek='soal' ORDER BY id ASC`)
	if err != nil {
		t.Fatalf("query audit: %v", err)
	}
	defer rows.Close()

	var aksi []string
	for rows.Next() {
		var a string
		var detail sql.NullString
		if err := rows.Scan(&a, &detail); err != nil {
			t.Fatalf("scan audit: %v", err)
		}
		aksi = append(aksi, a)
		if detail.Valid && (strings.Contains(detail.String, `"kunci"`) || strings.Contains(detail.String, kunciUnik)) {
			t.Fatalf("audit membocorkan kunci: %s", detail.String)
		}
	}
	harap := []string{
		string(audit.AksiSoalBuat),
		string(audit.AksiSoalUbah),
		string(audit.AksiSoalAturUrutan),
		string(audit.AksiSoalHapus),
	}
	if len(aksi) != len(harap) {
		t.Fatalf("jumlah audit = %d (%v), harap %d (%v)", len(aksi), aksi, len(harap), harap)
	}
	for i := range harap {
		if aksi[i] != harap[i] {
			t.Fatalf("audit[%d] = %q, harap %q", i, aksi[i], harap[i])
		}
	}
}

func penghitungPenilaian() bank.PenghitungUlang {
	return func(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
		_, err := penilaian.HitungUlangUjianTx(ctx, tx, ujianID)
		return err
	}
}

func TestSoal_HitungUlangFailClosed(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	soal, err := ls.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Sebelum"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiBank(t, conn, ujianID, "BS-FC", "selesai")
	var sebelumAudit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas`).Scan(&sebelumAudit); err != nil {
		t.Fatal(err)
	}
	_, err = ls.Ubah(ctx, guru, soal.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Sesudah"})
	if !errors.Is(err, bank.ErrPenghitungTidakAda) {
		t.Fatalf("Ubah tanpa penghitung = %v, harap ErrPenghitungTidakAda", err)
	}
	var pertanyaan string
	if err := conn.QueryRow(`SELECT pertanyaan FROM soal WHERE id=?`, soal.ID).Scan(&pertanyaan); err != nil {
		t.Fatal(err)
	}
	if pertanyaan != "Sebelum" {
		t.Fatalf("soal berubah saat fail-closed: %q", pertanyaan)
	}
	var sesudahAudit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas`).Scan(&sesudahAudit); err != nil {
		t.Fatal(err)
	}
	if sesudahAudit != sebelumAudit {
		t.Fatalf("audit berubah saat fail-closed: %d -> %d", sebelumAudit, sesudahAudit)
	}
}

func TestSoal_HitungUlangSetelahUbah(t *testing.T) {
	conn, dasar, _, guruAID, _, ujianID := setupBank(t)
	ls := dasar.DenganPenghitungUlang(penghitungPenilaian())
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	soal, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Pilih", Opsi: opsiPGSah, Kunci: json.RawMessage(`"A"`), BobotSeratus: 250})
	if err != nil {
		t.Fatal(err)
	}
	jodoh, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeMenjodohkan, Pertanyaan: "Pasangkan", Opsi: opsiJodohSah, Kunci: kunciJodohSah, BobotSeratus: 250})
	if err != nil {
		t.Fatal(err)
	}
	essay, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan", BobotSeratus: 500})
	if err != nil {
		t.Fatal(err)
	}
	sesiID := seedSesiBank(t, conn, ujianID, "BS-REK", "selesai")
	if _, err := conn.Exec(`INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)`, sesiID, soal.ID, `"A"`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)`, sesiID, jodoh.ID, `{"k1":"n1"}`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO nilai_essay(sesi_id,soal_id,skor,dinilai_oleh) VALUES (?,?,?,?)`, sesiID, essay.ID, "3.00", guruAID); err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Ubah(ctx, guru, soal.ID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Pilih lagi", Opsi: opsiPGSah, Kunci: json.RawMessage(`"B"`), BobotSeratus: 250}); err != nil {
		t.Fatalf("Ubah dengan hitung ulang: %v", err)
	}
	var otomatis string
	var skorEssay string
	var akhir int
	var koreksi string
	if err := conn.QueryRow(`SELECT skor_otomatis,skor_essay,nilai_akhir,status_koreksi FROM sesi_ujian WHERE id=?`, sesiID).Scan(&otomatis, &skorEssay, &akhir, &koreksi); err != nil {
		t.Fatal(err)
	}
	if otomatis != "2.50" || skorEssay != "3.00" || akhir != 55 || koreksi != "final" {
		t.Fatalf("nilai sesudah ubah = %s/%s/%d/%s", otomatis, skorEssay, akhir, koreksi)
	}
}

func TestSoal_HitungUlangGagalRollback(t *testing.T) {
	conn, dasar, _, guruAID, _, ujianID := setupBank(t)
	galatUji := errors.New("penghitung gagal")
	ls := dasar.DenganPenghitungUlang(func(context.Context, *sql.Tx, uint64) error { return galatUji })
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	soal, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Sebelum"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiBank(t, conn, ujianID, "BS-RB", "selesai")
	var sebelumAudit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas`).Scan(&sebelumAudit); err != nil {
		t.Fatal(err)
	}
	_, err = ls.Ubah(ctx, guru, soal.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Sesudah"})
	if !errors.Is(err, galatUji) {
		t.Fatalf("Ubah galat penghitung = %v", err)
	}
	var pertanyaan string
	if err := conn.QueryRow(`SELECT pertanyaan FROM soal WHERE id=?`, soal.ID).Scan(&pertanyaan); err != nil {
		t.Fatal(err)
	}
	if pertanyaan != "Sebelum" {
		t.Fatalf("soal tidak rollback: %q", pertanyaan)
	}
	var sesudahAudit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas`).Scan(&sesudahAudit); err != nil {
		t.Fatal(err)
	}
	if sesudahAudit != sebelumAudit {
		t.Fatalf("audit tidak rollback: %d -> %d", sebelumAudit, sesudahAudit)
	}
}

func TestSoal_MutasiMemanggilPenghitung(t *testing.T) {
	conn, dasar, _, guruAID, _, ujianID := setupBank(t)
	dipanggil := 0
	ls := dasar.DenganPenghitungUlang(func(context.Context, *sql.Tx, uint64) error {
		dipanggil++
		return nil
	})
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	soal, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "A"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiBank(t, conn, ujianID, "BS-MUT", "selesai")
	if _, err := ls.Ubah(ctx, guru, soal.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "B"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "C"}); err != nil {
		t.Fatal(err)
	}
	if err := ls.Hapus(ctx, guru, soal.ID); err != nil {
		t.Fatal(err)
	}
	if dipanggil != 3 {
		t.Fatalf("penghitung dipanggil %d kali, harap 3", dipanggil)
	}
}

func TestSoal_AturUrutanTidakHitungUlang(t *testing.T) {
	conn, dasar, _, guruAID, _, ujianID := setupBank(t)
	dipanggil := 0
	ls := dasar.DenganPenghitungUlang(func(context.Context, *sql.Tx, uint64) error {
		dipanggil++
		return errors.New("AturUrutan tidak boleh menghitung ulang")
	})
	ctx := context.Background()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	a, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := dasar.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "B"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiBank(t, conn, ujianID, "BS-URUT", "selesai")
	if err := ls.AturUrutan(ctx, guru, ujianID, []uint64{b.ID, a.ID}); err != nil {
		t.Fatalf("AturUrutan: %v", err)
	}
	if dipanggil != 0 {
		t.Fatalf("penghitung dipanggil %d kali", dipanggil)
	}
}

func TestSoal_ParalelMulaiDanUbah(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	soal, err := ls.Buat(ctx, guru, ujianID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Awal"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE ujian SET mulai=NOW()-INTERVAL 1 MINUTE, selesai=NOW()+INTERVAL 1 HOUR WHERE id=?`, ujianID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		perangkat := seedPesertaMulaiBank(t, conn, ujianID, i)
		mulai := sesi.BaruLayananDB(conn, nil)
		start := make(chan struct{})
		var wg sync.WaitGroup
		var mulaiErr, ubahErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, mulaiErr = mulai.Mulai(ctx, perangkat, ujianID, "")
		}()
		go func() {
			defer wg.Done()
			<-start
			_, ubahErr = ls.Ubah(ctx, guru, soal.ID, bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: fmt.Sprintf("Putaran %d", i)})
		}()
		close(start)
		wg.Wait()
		if mulaiErr != nil {
			t.Fatalf("putaran %d Mulai: %v", i, mulaiErr)
		}
		if ubahErr != nil && !errors.Is(ubahErr, bank.ErrSoalTerkunci) {
			t.Fatalf("putaran %d Ubah: %v", i, ubahErr)
		}
		if _, err := conn.Exec(`DELETE FROM sesi_ujian WHERE siswa_id=?`, perangkat.SiswaID); err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(`DELETE FROM sesi_login WHERE siswa_id=?`, perangkat.SiswaID); err != nil {
			t.Fatal(err)
		}
	}
}

// adminUji mengembalikan admin pertama di DB tes. Sejak UJ-07 (G-122) hanya admin
// yang membuat ujian; guru mengisi soal pada ujian mapel yang diampu.
func adminUji(t *testing.T, conn *sql.DB) auth.Pelaku {
	t.Helper()
	var id uint64
	if err := conn.QueryRow(`SELECT id FROM pengguna WHERE peran = 'admin' ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf("cari admin uji: %v", err)
	}
	return auth.Pelaku{ID: id, Peran: auth.PeranAdmin}
}
