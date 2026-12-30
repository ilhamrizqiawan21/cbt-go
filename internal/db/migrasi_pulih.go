package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/go-sql-driver/mysql"
)

var (
	tabelDDL      = regexp.MustCompile(`^(CREATE|ALTER) TABLE ([a-z0-9_]+)`)
	indeksDDL     = regexp.MustCompile(`^CREATE UNIQUE INDEX ([a-z0-9_]+) ON ([a-z0-9_]+)`)
	komentarAwal  = regexp.MustCompile(`^(?:[ \t]*(?:--[^\n]*)?\n)*`)
	tambahanDDL   = regexp.MustCompile(`(?m)^[ \t]*(?:ALTER TABLE [a-z0-9_]+ )?ADD (COLUMN|INDEX|CONSTRAINT) ([a-z0-9_]+)`)
	definisiDDL   = regexp.MustCompile("^(?:(?:KEY|UNIQUE KEY|CONSTRAINT) )?" + "`([a-z0-9_]+)`")
	autoIncrement = regexp.MustCompile(` AUTO_INCREMENT=[0-9]+`)
	kolasiBawaan  = regexp.MustCompile(` DEFAULT CHARSET=[a-zA-Z0-9_]+(?: COLLATE=[a-zA-Z0-9_]+)?$`)
)

// MySQL dapat menuntaskan DDL sebelum runner sempat mencatat versi. Runner
// mengakui DDL duplikat hanya bila definisi objek masih sesuai dengan migrasi.
func ddlSudahTerpasang(ctx context.Context, conn *sql.Conn, versi, stmt string, sebab error) (bool, error) {
	var mysqlErr *mysql.MySQLError
	if !errors.As(sebab, &mysqlErr) {
		return false, nil
	}
	// Komentar di atas pernyataan pertama ikut terbawa SplitStatements.
	stmt = komentarAwal.ReplaceAllString(stmt, "")
	jenis, nama, indeks := "", "", ""
	if m := tabelDDL.FindStringSubmatch(stmt); m != nil {
		jenis, nama = m[1], m[2]
	} else if m := indeksDDL.FindStringSubmatch(stmt); m != nil {
		jenis, nama, indeks = "INDEX", m[2], m[1]
	} else {
		return false, nil
	}

	if mysqlErr.Number == 1091 && versi == "00011_hapus_pin_siswa.sql" {
		var ada bool
		const kolom = `SELECT EXISTS(SELECT 1 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=? AND COLUMN_NAME='pin_hash')`
		if err := conn.QueryRowContext(ctx, kolom, nama).Scan(&ada); err != nil {
			return false, fmt.Errorf("periksa penghapusan pin_hash: %w", err)
		}
		return !ada, nil
	}

	bacaCreate := jenis == "CREATE" && mysqlErr.Number == 1050
	bacaAlter := jenis == "ALTER" && (mysqlErr.Number == 1060 || mysqlErr.Number == 1061 || mysqlErr.Number == 1826 || mysqlErr.Number == 3822)
	bacaIndeks := jenis == "INDEX" && mysqlErr.Number == 1061
	if !bacaCreate && !bacaAlter && !bacaIndeks {
		return false, nil
	}

	var namaAktual, definisi string
	// Nama divalidasi oleh tabelDDL dan berasal dari SQL migrasi ter-embed.
	if err := conn.QueryRowContext(ctx, "SHOW CREATE TABLE `"+nama+"`").Scan(&namaAktual, &definisi); err != nil {
		return false, fmt.Errorf("periksa definisi tabel migrasi %s: %w", nama, err)
	}
	if namaAktual != nama || !strings.HasPrefix(definisi, "CREATE TABLE ") || !strings.Contains(definisi, "\n) ENGINE=InnoDB") {
		return false, nil
	}
	if bacaCreate {
		definisi = autoIncrement.ReplaceAllString(definisi, "")
		if !strings.Contains(stmt, "CHARSET=") {
			definisi = kolasiBawaan.ReplaceAllString(definisi, "")
		}
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(definisi)))
		return hash == tabelReferensiDDL[versi+":"+nama], nil
	}

	aktual := make(map[string]string)
	for _, baris := range strings.Split(definisi, "\n") {
		baris = strings.TrimSuffix(strings.TrimSpace(baris), ",")
		if m := definisiDDL.FindStringSubmatch(baris); m != nil {
			aktual[m[1]] = baris
		}
	}
	if bacaIndeks {
		acuan, ada := kolomReferensiDDL[versi+":"+nama+":"+indeks]
		return ada && acuan == aktual[indeks], nil
	}
	tambahan := tambahanDDL.FindAllStringSubmatch(stmt, -1)
	for _, item := range tambahan {
		definisi, ada := kolomReferensiDDL[versi+":"+nama+":"+item[2]]
		if !ada || definisi != aktual[item[2]] {
			return false, nil
		}
	}
	return len(tambahan) > 0, nil
}
