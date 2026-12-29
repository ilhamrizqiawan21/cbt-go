package laporan_test

import (
	"context"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

func TestLegerUjian_PGJodohEssayBagiTiga(t *testing.T) {
	conn := testdb.Baru(t)
	lay := laporan.Baru(conn, akses.Baru(conn))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	admRes, err := conn.ExecContext(ctx, `INSERT INTO pengguna (username, password_hash, nama, peran) VALUES ('adm_lu', 'h', 'Admin', 'admin')`)
	if err != nil {
		t.Fatal(err)
	}
	admID, _ := admRes.LastInsertId()
	kelasRes, err := conn.ExecContext(ctx, `INSERT INTO kelas (nama, tingkat) VALUES ('VIII A', 8)`)
	if err != nil {
		t.Fatal(err)
	}
	kelasID, _ := kelasRes.LastInsertId()
	mapelRes, err := conn.ExecContext(ctx, `INSERT INTO mapel (kode, nama) VALUES ('MTK', 'Matematika')`)
	if err != nil {
		t.Fatal(err)
	}
	mapelID, _ := mapelRes.LastInsertId()

	uRes, err := conn.ExecContext(ctx,
		`INSERT INTO ujian (judul, mapel_id, guru_id, durasi_menit, mulai, selesai) VALUES ('PAS Uji', ?, ?, 90, NOW() - INTERVAL 2 HOUR, NOW() - INTERVAL 1 HOUR)`,
		mapelID, admID)
	if err != nil {
		t.Fatal(err)
	}
	ujianID, _ := uRes.LastInsertId()
	if _, err := conn.ExecContext(ctx, `INSERT INTO ujian_kelas (ujian_id, kelas_id) VALUES (?, ?)`, ujianID, kelasID); err != nil {
		t.Fatal(err)
	}

	// 1 PG (bobot 2), 1 Menjodohkan (bobot 4), 1 Essay (bobot 10)
	sPGRes, err := conn.ExecContext(ctx,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 1, 'pg', 'P1', '[]', '"A"', 2.00)`, ujianID)
	if err != nil {
		t.Fatal(err)
	}
	sPG, _ := sPGRes.LastInsertId()
	sJodohRes, err := conn.ExecContext(ctx,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 2, 'menjodohkan', 'J1', '{}', '{"k1":"n1","k2":"n2"}', 4.00)`, ujianID)
	if err != nil {
		t.Fatal(err)
	}
	sJodoh, _ := sJodohRes.LastInsertId()
	sEssayRes, err := conn.ExecContext(ctx,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, bobot) VALUES (?, 3, 'essay_kertas', 'E1', 10.00)`, ujianID)
	if err != nil {
		t.Fatal(err)
	}
	sEssay, _ := sEssayRes.LastInsertId()

	// Siswa 1: PG benar (100), Jodoh salah (0), Essay 8/10 (80) -> Final = (100 + 0 + 80) / 3 = 60.0
	sw1Res, err := conn.ExecContext(ctx, `INSERT INTO siswa (nis, nomor_peserta, nama, kelas_id) VALUES ('S1', 'NP-01', 'Ani', ?)`, kelasID)
	if err != nil {
		t.Fatal(err)
	}
	sw1, _ := sw1Res.LastInsertId()
	sesi1Res, err := conn.ExecContext(ctx,
		`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak, status_koreksi) VALUES (?, ?, 'selesai', 1, 'final')`, ujianID, sw1)
	if err != nil {
		t.Fatal(err)
	}
	sesi1, _ := sesi1Res.LastInsertId()
	_, _ = conn.ExecContext(ctx, `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES (?, ?, '"A"', 1), (?, ?, '{"k1":"n2","k2":"n1"}', 1)`, sesi1, sPG, sesi1, sJodoh)
	_, _ = conn.ExecContext(ctx, `INSERT INTO nilai_essay (sesi_id, soal_id, skor, dinilai_oleh) VALUES (?, ?, 8.00, ?)`, sesi1, sEssay, admID)

	// Siswa 2: PG salah (0), Jodoh benar (100), Essay menunggu -> Final = nil
	sw2Res, err := conn.ExecContext(ctx, `INSERT INTO siswa (nis, nomor_peserta, nama, kelas_id) VALUES ('S2', 'NP-02', 'Budi', ?)`, kelasID)
	if err != nil {
		t.Fatal(err)
	}
	sw2, _ := sw2Res.LastInsertId()
	sesi2Res, err := conn.ExecContext(ctx,
		`INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak, status_koreksi) VALUES (?, ?, 'selesai', 2, 'menunggu_essay')`, ujianID, sw2)
	if err != nil {
		t.Fatal(err)
	}
	sesi2, _ := sesi2Res.LastInsertId()
	_, _ = conn.ExecContext(ctx, `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES (?, ?, '"B"', 1), (?, ?, '{"k1":"n1","k2":"n2"}', 1)`, sesi2, sPG, sesi2, sJodoh)

	hasil, err := lay.LegerUjian(ctx, auth.Pelaku{ID: uint64(admID), Peran: auth.PeranAdmin}, uint64(ujianID), 0)
	if err != nil {
		t.Fatalf("LegerUjian: %v", err)
	}
	if !hasil.AdaPG || !hasil.AdaJodoh || !hasil.AdaEssay || len(hasil.Baris) != 2 {
		t.Fatalf("hasil metadata salah: %+v", hasil)
	}

	b1 := hasil.Baris[0]
	if b1.NilaiPG == nil || *b1.NilaiPG != 100 || b1.NilaiJodoh == nil || *b1.NilaiJodoh != 0 || b1.NilaiEssay == nil || *b1.NilaiEssay != 80 || b1.NilaiFinal == nil || *b1.NilaiFinal != 60 {
		t.Fatalf("nilai Ani salah: PG=%v Jodoh=%v Essay=%v Final=%v", b1.NilaiPG, b1.NilaiJodoh, b1.NilaiEssay, b1.NilaiFinal)
	}
	b2 := hasil.Baris[1]
	if b2.NilaiPG == nil || *b2.NilaiPG != 0 || b2.NilaiJodoh == nil || *b2.NilaiJodoh != 100 || b2.NilaiEssay != nil || b2.NilaiFinal != nil {
		t.Fatalf("nilai Budi salah: PG=%v Jodoh=%v Essay=%v Final=%v", b2.NilaiPG, b2.NilaiJodoh, b2.NilaiEssay, b2.NilaiFinal)
	}
}
