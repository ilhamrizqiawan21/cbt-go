package halaman

import (
	"testing"
	"time"
)

func TestRingkasanLog(t *testing.T) {
	for _, c := range []struct{ masuk, mau string }{
		{"", ""},
		{"kelas_id: 3, nama: Fajar Demo, nis: DEMO-8-003", "Nama: Fajar Demo · NIS: DEMO-8-003 · Kelas #3"},
		{"judul: Demo Matematika, Kelas 7, mapel_id: 2", "Judul: Demo Matematika, Kelas 7 · Mapel #2"},
		{"aktif: true", "Aktif: Ya"},
		{"aktif: false, peran: admin", "Aktif: Tidak · Peran: admin"},
		{"nama_sekolah: MTs Cakrawala, panjang_kop: 40", "Nama sekolah: MTs Cakrawala · Panjang kop: 40"},
		{"tipe: pg, ujian_id: 4, urutan: 3", "Tipe: pg · Urutan: 3 · Ujian #4"},
		{"kunci_baru: x", "Kunci baru: x"},
		{"teks bebas tanpa pola", "teks bebas tanpa pola"},
		{"alasan: <b>x</b>", "Alasan: <b>x</b>"}, // escape dilakukan template, bukan pemformat
	} {
		if got := ringkasanLog(c.masuk); got != c.mau {
			t.Errorf("ringkasanLog(%q) = %q, harap %q", c.masuk, got, c.mau)
		}
	}
}

func TestObjekLogDanWaktuLog(t *testing.T) {
	for _, c := range []struct {
		objek string
		id    uint64
		mau   string
	}{{"", 0, "–"}, {"ujian", 3, "Ujian #3"}, {"pengaturan", 0, "Pengaturan"}, {"pengguna", 2, "Pengguna #2"}, {"aneh", 9, "Aneh #9"}} {
		if got := objekLog(c.objek, c.id); got != c.mau {
			t.Errorf("objekLog(%q,%d) = %q, harap %q", c.objek, c.id, got, c.mau)
		}
	}
	w := time.Date(2026, 12, 10, 14, 5, 0, 0, time.UTC) // 21.05 WIB
	if got := waktuLog(w); got != "10 Des 2026, 21.05" {
		t.Errorf("waktuLog = %q", got)
	}
	w = time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)
	if got := waktuLog(w); got != "2 Jan 2026, 10.04" {
		t.Errorf("waktuLog = %q", got)
	}
}
