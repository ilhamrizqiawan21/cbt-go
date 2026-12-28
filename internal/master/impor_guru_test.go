package master_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestBacaImporGuru(t *testing.T) {
	baris, err := master.BacaImporGuru(strings.NewReader("Nama;Username;NIP\nAni;ani;\n;;\nBudi;budi;198701 2\n"), master.FormatCSV)
	if err != nil || len(baris) != 2 || baris[1] != (master.BarisImporGuru{Baris: 4, Nama: "Budi", Username: "budi", NIP: "198701 2"}) {
		t.Fatalf("%+v %v", baris, err)
	}
	if baris, err = master.BacaImporGuru(strings.NewReader("username,nama\nani,Ani\n"), master.FormatCSV); err != nil || len(baris) != 1 {
		t.Fatalf("nip opsional: %+v %v", baris, err)
	}
	for _, isi := range []string{"", "nama\nAni\n", "nama,username,sandi\nAni,ani,x\n", "nama,username\n" + strings.Repeat("a,b\n", master.MaksBarisImporGuru+1)} {
		if _, err := master.BacaImporGuru(strings.NewReader(isi), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
			t.Errorf("%.30q: %v", isi, err)
		}
	}
	for _, f := range []master.FormatImpor{master.FormatCSV, master.FormatXLSX} {
		var buf bytes.Buffer
		if err := master.TulisTemplateImporGuru(&buf, f); err != nil {
			t.Fatal(err)
		}
		if baris, err := master.BacaImporGuru(&buf, f); err != nil || len(baris) != 0 {
			t.Errorf("template %s: %+v %v", f, baris, err)
		}
	}
}

func TestImporGuru_PratinjauDanSimpan(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_impor", "admin", true)
	l := master.BaruLayanan(conn)
	rusak := []master.BarisImporGuru{
		{Baris: 2, Nama: "Sah", Username: "guru.sah"},
		{Baris: 3, Nama: "", Username: "x!", NIP: "a!"},
		{Baris: 4, Nama: "Ganda", Username: "GURU.SAH"},
		{Baris: 5, Nama: "Bentrok", Username: "admin_impor"},
		{Baris: 6, Nama: "NIP rusak Excel", Username: "nip.nol", NIP: "198701012010012000"},
		{Baris: 7, Nama: "NIP ilmiah", Username: "nip.ilmiah", NIP: "1.98701012010012E+17"},
		{Baris: 8, Nama: "NIP utuh", Username: "nip.utuh", NIP: "198701012010012010"},
	}
	h, err := l.PratinjauImporGuru(ctx, rusak)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range h.Galat {
		got = append(got, fmt.Sprintf("%d:%s", g.Baris, g.Kolom))
	}
	if s := strings.Join(got, " "); s != "3:nama 3:username 3:nip 4:username 5:username 6:nip 7:nip" || len(h.Valid) != 2 {
		t.Fatalf("galat %q valid %+v", s, h.Valid)
	}
	for _, g := range h.Galat[len(h.Galat)-2:] {
		if !strings.Contains(g.Pesan, "format Teks") {
			t.Errorf("baris %d: pesan %q", g.Baris, g.Pesan)
		}
	}
	if _, _, err := l.SimpanImporGuru(ctx, admin, rusak, master.FormatCSV); !errors.Is(err, master.ErrImporBerGalat) {
		t.Fatalf("simpan bergalat: %v", err)
	}
	hasil, _, err := l.SimpanImporGuru(ctx, admin, []master.BarisImporGuru{{Baris: 2, Nama: "Ani", Username: "Ani.G", NIP: "19870101"}, {Baris: 3, Nama: "Budi", Username: "budi.g"}}, master.FormatXLSX)
	if err != nil || len(hasil) != 2 || hasil[0].Sandi == hasil[1].Sandi {
		t.Fatalf("simpan: %d baris, %v", len(hasil), err)
	}
	for _, g := range hasil {
		var hash, nip, peran string
		if err := conn.QueryRow(`SELECT password_hash, COALESCE(nip, ''), peran FROM pengguna WHERE username = ? AND aktif`, g.Username).Scan(&hash, &nip, &peran); err != nil {
			t.Fatal(err)
		}
		if ok, err := auth.Cocok(hash, g.Sandi); err != nil || !ok || nip != g.NIP || peran != "guru" || len(g.Sandi) != master.PanjangSandiBangkit {
			t.Errorf("%s: cocok=%v nip=%q peran=%q %v", g.Username, ok, nip, peran, err)
		}
		var bocor int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE CAST(detail AS CHAR) LIKE CONCAT('%', ?, '%')`, g.Sandi).Scan(&bocor); err != nil || bocor != 0 {
			t.Errorf("sandi masuk audit: %d %v", bocor, err)
		}
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = 'guru.impor'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("audit impor %d %v", n, err)
	}
}
