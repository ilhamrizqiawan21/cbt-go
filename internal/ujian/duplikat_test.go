package ujian_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
	"cbt-go/internal/ujian"
)

func TestDuplikat_SalinSoalKelasAturan(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := auth.Pelaku{ID: seedPengguna(t, conn, "admin_dup", "admin"), Peran: auth.PeranAdmin}
	exec := func(q string, args ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return uint64(id)
	}
	hitung := func(q string, args ...any) (n int) {
		t.Helper()
		if err := conn.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	mapel := exec(`INSERT INTO mapel (kode, nama) VALUES ('IPA', 'IPA')`)
	mapelLain := exec(`INSERT INTO mapel (kode, nama) VALUES ('IPS', 'IPS')`)
	l := ujian.BaruLayanan(conn, akses.Baru(conn))
	mulai := time.Now().Add(-time.Hour).Truncate(time.Second)
	asal, err := l.Buat(ctx, admin, ujian.Masukan{Judul: "UH 1", MapelID: mapel, DurasiMenit: 60, Mulai: mulai, Selesai: mulai.Add(3 * time.Hour), BatasPelanggaran: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.AturToken(ctx, admin, asal.ID, true); err != nil {
		t.Fatal(err)
	}
	siswa := seedKelasDanSiswa(t, conn, "D1")
	exec(`INSERT INTO ujian_kelas (ujian_id, kelas_id) SELECT ?, kelas_id FROM siswa WHERE id = ?`, asal.ID, siswa)
	seedSesiUjian(t, conn, asal.ID, siswa, "sedang_ujian")
	exec(`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot) VALUES
 (?, 1, 'pg', 'Satu', 'rtl', 'a.png', '[{"id":"A","teks":"x"}]', '"A"', 2.5), (?, 2, 'essay_kertas', 'Dua', 'ltr', NULL, NULL, NULL, 4)`, asal.ID, asal.ID)

	m := ujian.Masukan{Judul: "UH 1 susulan", Jenis: "PTS", MapelID: mapel, DurasiMenit: 45, Mulai: mulai.AddDate(0, 0, 7), Selesai: mulai.AddDate(0, 0, 7).Add(2 * time.Hour), BatasPelanggaran: 4}
	baru, err := l.Duplikat(ctx, admin, asal.ID, m)
	if err != nil {
		t.Fatal(err)
	}
	if baru.ID == asal.ID || baru.Judul != m.Judul || baru.Jenis != "PTS" || baru.DurasiMenit != 45 {
		t.Fatalf("salinan %+v", baru)
	}
	if n := hitung(`SELECT COUNT(*) FROM soal a JOIN soal b ON b.ujian_id = ? AND b.urutan = a.urutan AND b.tipe = a.tipe AND b.pertanyaan = a.pertanyaan
 AND b.arah_teks = a.arah_teks AND b.gambar <=> a.gambar AND b.opsi <=> a.opsi AND b.kunci <=> a.kunci AND b.bobot = a.bobot WHERE a.ujian_id = ?`, baru.ID, asal.ID); n != 2 {
		t.Errorf("soal tersalin utuh: %d, harap 2", n)
	}
	if n := hitung(`SELECT COUNT(*) FROM ujian_kelas a JOIN ujian_kelas b USING (kelas_id) WHERE a.ujian_id = ? AND b.ujian_id = ?`, asal.ID, baru.ID); n != 1 {
		t.Errorf("kelas tersalin: %d", n)
	}
	if n := hitung(`SELECT COUNT(*) FROM ujian WHERE id = ? AND token_ujian IS NULL`, baru.ID); n != 1 {
		t.Error("token tidak boleh ikut disalin")
	}
	if n := hitung(`SELECT COUNT(*) FROM sesi_ujian WHERE ujian_id = ?`, baru.ID); n != 0 {
		t.Error("sesi tidak boleh ikut disalin")
	}
	if n := hitung(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'ujian.duplikat' AND objek_id = ?`, baru.ID); n != 1 {
		t.Errorf("audit: %d", n)
	}

	jumlah := hitung(`SELECT COUNT(*) FROM ujian`)
	lain := m
	lain.MapelID = mapelLain
	if _, err := l.Duplikat(ctx, admin, asal.ID, lain); !errors.Is(err, ujian.ErrInputUjian) {
		t.Errorf("beda mapel: %v", err)
	}
	if _, err := l.Duplikat(ctx, admin, 999999, m); !errors.Is(err, ujian.ErrUjianTidakAda) {
		t.Errorf("asal tidak ada: %v", err)
	}
	guru := auth.Pelaku{ID: seedPengguna(t, conn, "guru_dup", "guru"), Peran: auth.PeranGuru}
	if _, err := l.Duplikat(ctx, guru, asal.ID, m); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Errorf("guru: %v", err)
	}
	if n := hitung(`SELECT COUNT(*) FROM ujian`); n != jumlah {
		t.Errorf("penolakan meninggalkan ujian: %d -> %d", jumlah, n)
	}
}
