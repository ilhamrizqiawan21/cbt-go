package master_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/audit"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

// MS-10: daftar siswa aktif tanpa nomor diunduh, kolom nomor_peserta diisi, lalu diunggah
// kembali. Hanya nomor yang kosong yang diisi; tidak ada siswa baru.
func TestIsiNomor_UnduhPratinjauSimpan(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_nomor", "admin", true)
	l := master.BaruLayanan(conn)
	k7, err := l.BuatKelas(ctx, admin, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	buat := func(nis, nomor, nama string) master.Siswa {
		t.Helper()
		s, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: nis, NomorPeserta: &nomor, Nama: nama, KelasID: k7.ID})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	ani := buat("N-1", "", "Ani")
	budi := buat("N-2", "", "Budi")
	buat("N-3", "P-003", "Citra")
	dina := buat("N-4", "", "Dina")
	if err := l.AksiMassalSiswa(ctx, admin, []uint64{dina.ID}, master.AksiSiswaNonaktifkan, 0); err != nil {
		t.Fatal(err)
	}

	var xlsx bytes.Buffer
	if err := l.TulisDaftarTanpaNomor(ctx, &xlsx, master.FormatXLSX); err != nil {
		t.Fatal(err)
	}
	xf, err := excelize.OpenReader(bytes.NewReader(xlsx.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := xf.GetRows(xf.GetSheetName(0))
	_ = xf.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || strings.Join(rows[0], ",") != "nis,nama,kelas,nomor_peserta" || rows[1][0] != "N-1" || rows[2][1] != "Budi" {
		t.Fatalf("daftar unduhan harus hanya siswa aktif tanpa nomor: %q", rows)
	}

	var csv bytes.Buffer
	if err := l.TulisDaftarTanpaNomor(ctx, &csv, master.FormatCSV); err != nil {
		t.Fatal(err)
	}
	isi := strings.Replace(csv.String(), "N-1,Ani,7A,", "N-1,Ani,7A,P-001", 1)
	baris, err := master.BacaIsiNomor(strings.NewReader(isi), master.FormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	hasil, err := l.PratinjauIsiNomor(ctx, baris)
	if err != nil {
		t.Fatal(err)
	}
	if len(hasil.Galat) != 0 || len(hasil.Perubahan) != 1 || hasil.Kosong != 1 || hasil.Perubahan[0].SiswaID != ani.ID || hasil.Perubahan[0].Nomor != "P-001" {
		t.Fatalf("pratinjau baris kosong harus dilewati: %+v", hasil)
	}

	n, err := l.SimpanIsiNomor(ctx, admin, map[uint64]string{ani.ID: "P-001"})
	if err != nil || n != 1 {
		t.Fatalf("simpan: n=%d err=%v", n, err)
	}
	got, err := l.AmbilSiswa(ctx, ani.ID)
	if err != nil || got.NomorPeserta != "P-001" {
		t.Fatalf("nomor Ani: %+v %v", got, err)
	}
	var total, jmlLog int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&total); err != nil || total != 4 {
		t.Fatalf("isi nomor tidak boleh menambah siswa: %d %v", total, err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ? AND objek_id = ?`, audit.AksiSiswaIsiNomor, ani.ID).Scan(&jmlLog); err != nil || jmlLog != 1 {
		t.Fatalf("audit isi nomor: %d %v", jmlLog, err)
	}

	// Siswa yang sudah bernomor atau nomor bentrok ditolak saat simpan (data berubah sejak pratinjau).
	if _, err := l.SimpanIsiNomor(ctx, admin, map[uint64]string{ani.ID: "P-009"}); !errors.Is(err, master.ErrIsiNomorBerubah) {
		t.Fatalf("siswa sudah bernomor: %v", err)
	}
	if _, err := l.SimpanIsiNomor(ctx, admin, map[uint64]string{budi.ID: "p-003"}); !errors.Is(err, master.ErrIsiNomorBerubah) {
		t.Fatalf("nomor dipakai siswa lain: %v", err)
	}
	if _, err := l.SimpanIsiNomor(ctx, admin, map[uint64]string{budi.ID: "P 1"}); !errors.Is(err, master.ErrInputSiswa) {
		t.Fatalf("nomor tidak sah: %v", err)
	}
	if got, _ := l.AmbilSiswa(ctx, budi.ID); got.NomorPeserta != "" {
		t.Fatalf("simpan gagal tidak boleh mengubah Budi: %+v", got)
	}
}

func TestIsiNomor_GalatPratinjau(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_nomor_galat", "admin", true)
	l := master.BaruLayanan(conn)
	k7, err := l.BuatKelas(ctx, admin, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct{ nis, nomor string }{{"N-1", ""}, {"N-2", ""}, {"N-3", "P-003"}, {"N-4", ""}} {
		nomor := s.nomor
		if _, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: s.nis, NomorPeserta: &nomor, Nama: "S " + s.nis, KelasID: k7.ID}); err != nil {
			t.Fatal(err)
		}
	}
	isi := "NIS,nomor_peserta\n" +
		"N-1,A-1\n" + // baris 2: sah
		"N-2,a-1\n" + // baris 3: nomor duplikat dalam file (tidak peka huruf)
		"N-3,P-003\n" + // baris 4: sama dengan nomor tersimpan, dilewati
		"N-3,P-777\n" + // baris 5: NIS duplikat dalam file
		"N-4,p-003\n" + // baris 6: nomor dipakai siswa lain
		"N-9,X-9\n" + // baris 7: NIS tidak ada
		"N-2,X 2\n" // baris 8: NIS duplikat, nomor tidak sah
	baris, err := master.BacaIsiNomor(strings.NewReader(isi), master.FormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	hasil, err := l.PratinjauIsiNomor(ctx, baris)
	if err != nil {
		t.Fatal(err)
	}
	galat := map[int]string{}
	for _, g := range hasil.Galat {
		galat[g.Baris] = g.Pesan
	}
	for _, b := range []int{3, 5, 6, 7, 8} {
		if galat[b] == "" {
			t.Errorf("baris %d harus galat; galat=%v", b, galat)
		}
	}
	if galat[2] != "" || galat[4] != "" || hasil.Sama != 1 {
		t.Fatalf("baris 2 sah dan baris 4 sama: galat=%v sama=%d", galat, hasil.Sama)
	}

	// Siswa yang sudah bernomor lain tidak diganti lewat jalur ini.
	b2, err := master.BacaIsiNomor(strings.NewReader("nis,nomor_peserta\nN-3,P-999\n"), master.FormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := l.PratinjauIsiNomor(ctx, b2)
	if err != nil || len(h2.Galat) != 1 || len(h2.Perubahan) != 0 {
		t.Fatalf("siswa bernomor diganti: %+v %v", h2, err)
	}

	if _, err := master.BacaIsiNomor(strings.NewReader("nomor_peserta,nama\nX,Y\n"), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
		t.Fatalf("tanpa kolom nis: %v", err)
	}
}
