package halaman_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/perangkat"
	"cbt-go/internal/sesi"
)

// EB-04: halaman unduh publik memilih APK versi tertinggi dari APK_DIR; berkas lain diabaikan.
func TestUnduhAplikasi(t *testing.T) {
	dir := t.TempDir()
	tulis := func(nama, isi string) {
		if err := os.WriteFile(filepath.Join(dir, nama), []byte(isi), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tulis("cbt-ujian-1.2.0.apk", "apk lama")
	tulis("cbt-ujian-1.10.0.apk", "apk terbaru")
	tulis("cbt-ujian-9.9.9-uji.apk", "nama bukan versi")
	tulis("cbt-ujian-..apk", "rusak")
	tulis("lain.apk", "bukan milik sekolah")
	if err := os.Mkdir(filepath.Join(dir, "cbt-ujian-99.0.0.apk"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := siapkanRouter(t, halaman.Deps{DirektoriAPK: dir})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://10.0.0.5:8080/unduh/aplikasi", nil))
	b := rec.Body.String()
	sum := sha256.Sum256([]byte("apk terbaru"))
	for _, ingin := range []string{"Unduh versi 1.10.0 (1 KB)", `href="/unduh/cbt-ujian.apk"`, "cbt-ujian-1.10.0.apk", hex.EncodeToString(sum[:]), "http://10.0.0.5:8080/", perangkat.VersiAPKMinimal, "versi 1.2.0 atau lebih lama sudah terpasang, hapus dulu"} {
		if !strings.Contains(b, ingin) {
			t.Fatalf("halaman tanpa %q: status=%d\n%s", ingin, rec.Code, b)
		}
	}
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d cache=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/unduh/cbt-ujian.apk", nil))
	isi, _ := io.ReadAll(rec.Body)
	if rec.Code != http.StatusOK || string(isi) != "apk terbaru" ||
		rec.Header().Get("Content-Type") != "application/vnd.android.package-archive" ||
		rec.Header().Get("Content-Disposition") != `attachment; filename="cbt-ujian-1.10.0.apk"` {
		t.Fatalf("unduh: status=%d isi=%q header=%v", rec.Code, isi, rec.Header())
	}
}

func TestUnduhAplikasiBelumAda(t *testing.T) {
	for _, dir := range []string{"", filepath.Join(t.TempDir(), "tidak-ada"), t.TempDir()} {
		h := siapkanRouter(t, halaman.Deps{DirektoriAPK: dir})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/unduh/aplikasi", nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Aplikasi belum tersedia di server ini") || strings.Contains(rec.Body.String(), `href="/unduh/cbt-ujian.apk"`) {
			t.Fatalf("dir %q: status=%d body=%s", dir, rec.Code, rec.Body.String())
		}
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/unduh/cbt-ujian.apk", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("dir %q: unduh status=%d, ingin 404", dir, rec.Code)
		}
	}
}

// EB-04: APK di bawah versi minimum ditolak di gerbang ujian (kedua mode) dengan ajakan perbarui.
func TestSiswa_APKLamaPerbarui(t *testing.T) {
	us := &ujianSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{1: {UjianID: 1, Judul: "PAS", Jendela: sesi.JendelaTerbuka, BatasPelanggaran: 3}}}
	for _, wajib := range []bool{false, true} {
		p := pelakuSiswaTes("hp")
		p.Aplikasi = "1.0.0"
		p.AplikasiTerverifikasi = true
		h := siapkanRouter(t, halaman.Deps{
			Penyimpan:          &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-siswa": p}},
			UjianSiswa:         us,
			Pemulai:            &pemulaiPalsu{},
			WajibBuktiAplikasi: wajib,
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqSiswa(http.MethodGet, "/siswa/ujian/1", ""))
		b := rec.Body.String()
		if rec.Code != http.StatusForbidden || !strings.Contains(b, "Perbarui aplikasi ujian") || !strings.Contains(b, "versi "+perangkat.VersiAPKMinimal) || strings.Contains(b, "bukti.js") {
			t.Fatalf("wajib=%v status=%d body=%s", wajib, rec.Code, b)
		}
	}
}
