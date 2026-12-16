package db_test

import (
	"context"
	"testing"

	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func TestMigrasiTolakKolomBentukBerbeda(t *testing.T) {
	ctx := context.Background()
	c := testdb.Baru(t)
	const versi = "00014_sesi_jejak_perangkat.sql"
	if _, err := c.Exec("DELETE FROM schema_migrations WHERE versi = ?", versi); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec("ALTER TABLE sesi_ujian MODIFY pindah_perangkat VARCHAR(8) NULL DEFAULT NULL"); err != nil {
		t.Fatal(err)
	}
	err := db.Migrate(ctx, c)
	var tipe string
	var tercatat int
	if q := c.QueryRow("SELECT COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='sesi_ujian' AND COLUMN_NAME='pindah_perangkat'").Scan(&tipe); q != nil {
		t.Fatal(q)
	}
	if q := c.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE versi=?", versi).Scan(&tercatat); q != nil {
		t.Fatal(q)
	}
	if err == nil || tercatat != 0 {
		t.Fatalf("hasil=%v, versi tercatat=%d, tipe=%s", err, tercatat, tipe)
	}
}

func TestMigrasiTolakIndeksAtauTabelBentukBerbeda(t *testing.T) {
	kasus := []struct {
		nama, versi string
		ddl         []string
	}{
		{"indeks", "00003_tahun_ajaran.sql", []string{
			"ALTER TABLE ujian DROP FOREIGN KEY fk_ujian_tahun_ajaran, DROP INDEX idx_ujian_tahun_ajaran",
			"ALTER TABLE ujian ADD INDEX idx_ujian_tahun_ajaran (tahun_ajaran_id, jenis), ADD CONSTRAINT fk_ujian_tahun_ajaran FOREIGN KEY (tahun_ajaran_id) REFERENCES tahun_ajaran(id)",
		}},
		{"tabel", "00012_bank_soal.sql", []string{"ALTER TABLE bank_soal MODIFY sumber VARCHAR(201) NULL"}},
	}
	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			c := testdb.Baru(t)
			for _, ddl := range tc.ddl {
				if _, err := c.Exec(ddl); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := c.Exec("DELETE FROM schema_migrations WHERE versi = ?", tc.versi); err != nil {
				t.Fatal(err)
			}
			if err := db.Migrate(context.Background(), c); err == nil {
				t.Fatal("skema berbeda diterima sebagai migrasi tuntas")
			}
			var tercatat int
			if err := c.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE versi = ?", tc.versi).Scan(&tercatat); err != nil || tercatat != 0 {
				t.Fatalf("versi tercatat=%d: %v", tercatat, err)
			}
		})
	}
}
