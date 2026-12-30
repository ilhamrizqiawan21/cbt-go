package db

import (
	"io/fs"
	"testing"

	"cbt-go/migrations"
)

// Setiap DDL yang dapat diulang setelah commit implisit wajib punya referensi pemulihan;
// tanpa itu, proses yang terhenti di tengah migrasi membuat aplikasi gagal menyala.
func TestReferensiPemulihanLengkap(t *testing.T) {
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		body, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range SplitStatements(string(body)) {
			stmt = komentarAwal.ReplaceAllString(stmt, "")
			if m := indeksDDL.FindStringSubmatch(stmt); m != nil {
				if _, ada := kolomReferensiDDL[name+":"+m[2]+":"+m[1]]; !ada {
					t.Errorf("%s: indeks %s.%s tanpa referensi", name, m[2], m[1])
				}
				continue
			}
			m := tabelDDL.FindStringSubmatch(stmt)
			if m == nil {
				continue
			}
			if m[1] == "CREATE" {
				if _, ada := tabelReferensiDDL[name+":"+m[2]]; !ada {
					t.Errorf("%s: tabel %s tanpa referensi", name, m[2])
				}
				continue
			}
			for _, item := range tambahanDDL.FindAllStringSubmatch(stmt, -1) {
				if _, ada := kolomReferensiDDL[name+":"+m[2]+":"+item[2]]; !ada {
					t.Errorf("%s: %s.%s tanpa referensi", name, m[2], item[2])
				}
			}
		}
	}
}
