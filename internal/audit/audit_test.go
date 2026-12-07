package audit_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func TestAudit_TanpaRahasia(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	nested := map[string]any{"token": "y"}
	detail := map[string]any{
		"password": "x",
		"PIN":      "1",
		"nested":   nested,
		"nama":     "a",
	}

	err := audit.Catat(ctx, conn, audit.Entri{
		Aksi:   audit.AksiPenggunaMasuk,
		Detail: detail,
		IP:     "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Catat gagal: %v", err)
	}

	// Map milik pemanggil tidak boleh dimutasi.
	if detail["password"] != "x" || detail["PIN"] != "1" || nested["token"] != "y" || detail["nama"] != "a" {
		t.Fatalf("map input termutasi: detail=%v nested=%v", detail, nested)
	}

	var rawJSON string
	if err := conn.QueryRowContext(ctx, `SELECT detail FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiPenggunaMasuk)).Scan(&rawJSON); err != nil {
		t.Fatalf("query log_aktivitas: %v", err)
	}

	var tersimpan map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &tersimpan); err != nil {
		t.Fatalf("unmarshal detail JSON %q: %v", rawJSON, err)
	}

	if tersimpan["password"] != "[disaring]" {
		t.Fatalf("password = %v, ingin [disaring]", tersimpan["password"])
	}
	if tersimpan["PIN"] != "[disaring]" {
		t.Fatalf("PIN = %v, ingin [disaring]", tersimpan["PIN"])
	}
	if tersimpan["nama"] != "a" {
		t.Fatalf("nama = %v, ingin a", tersimpan["nama"])
	}
	sub, ok := tersimpan["nested"].(map[string]any)
	if !ok {
		t.Fatalf("nested bukan object: %T", tersimpan["nested"])
	}
	if sub["token"] != "[disaring]" {
		t.Fatalf("nested.token = %v, ingin [disaring]", sub["token"])
	}
}

func TestAudit_DalamTxIkutRollback(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errBatal := errors.New("batalkan transaksi")
	err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		if err := audit.Catat(ctx, tx, audit.Entri{
			Aksi: audit.AksiSoalUbah,
			IP:   "10.0.0.1",
		}); err != nil {
			return err
		}
		return errBatal
	})
	if !errors.Is(err, errBatal) {
		t.Fatalf("error = %v, ingin errBatal", err)
	}

	var jumlah int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiSoalUbah)).Scan(&jumlah); err != nil {
		t.Fatalf("cek count log_aktivitas: %v", err)
	}
	if jumlah != 0 {
		t.Fatalf("jumlah = %d, ingin 0 karena rollback", jumlah)
	}
}

func TestAudit_NilaiNull(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ErrAksiKosong harus dikembalikan tanpa menjalankan query apa pun.
	if err := audit.Catat(ctx, nil, audit.Entri{}); !errors.Is(err, audit.ErrAksiKosong) {
		t.Fatalf("error aksi kosong = %v, ingin ErrAksiKosong", err)
	}

	conn := testdb.Baru(t)
	if err := audit.Catat(ctx, conn, audit.Entri{
		Aksi: audit.AksiSesiBukaKunci,
	}); err != nil {
		t.Fatalf("Catat gagal: %v", err)
	}

	var (
		penggunaID sql.NullInt64
		objek      sql.NullString
		objekID    sql.NullInt64
		detail     sql.NullString
	)
	err := conn.QueryRowContext(ctx,
		`SELECT pengguna_id, objek, objek_id, detail FROM log_aktivitas WHERE aksi = ?`,
		string(audit.AksiSesiBukaKunci),
	).Scan(&penggunaID, &objek, &objekID, &detail)
	if err != nil {
		t.Fatalf("query log_aktivitas: %v", err)
	}
	if penggunaID.Valid || objek.Valid || objekID.Valid || detail.Valid {
		t.Fatalf("kolom seharusnya NULL: pengguna_id=%v objek=%v objek_id=%v detail=%v", penggunaID, objek, objekID, detail)
	}
}

func TestAudit_TanpaRahasia_TipeBersarang(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	type kredensial struct {
		PIN  string `json:"pin"`
		Nama string `json:"nama"`
	}

	mapStr := map[string]string{"password": "x", "aman": "ok"}
	sliceMap := []map[string]any{{"token": "y", "id": 42}}
	detail := map[string]any{
		"map_str":   mapStr,
		"slice_map": sliceMap,
		"struct":    kredensial{PIN: "1", Nama: "budi"},
	}

	if err := audit.Catat(ctx, conn, audit.Entri{
		Aksi:   audit.AksiSiswaResetPIN,
		Detail: detail,
	}); err != nil {
		t.Fatalf("Catat gagal: %v", err)
	}

	// Input pemanggil tidak boleh dimutasi.
	if mapStr["password"] != "x" || sliceMap[0]["token"] != "y" {
		t.Fatalf("input pemanggil termutasi: mapStr=%v sliceMap=%v", mapStr, sliceMap)
	}

	var rawJSON string
	if err := conn.QueryRowContext(ctx, `SELECT detail FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiSiswaResetPIN)).Scan(&rawJSON); err != nil {
		t.Fatalf("query log_aktivitas: %v", err)
	}

	var tersimpan map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &tersimpan); err != nil {
		t.Fatalf("unmarshal detail JSON %q: %v", rawJSON, err)
	}

	gotMap, ok := tersimpan["map_str"].(map[string]any)
	if !ok {
		t.Fatalf("map_str bukan object: %T", tersimpan["map_str"])
	}
	if gotMap["password"] != "[disaring]" || gotMap["aman"] != "ok" {
		t.Fatalf("map_str = %v, ingin password=[disaring], aman=ok", gotMap)
	}

	gotSlice, ok := tersimpan["slice_map"].([]any)
	if !ok || len(gotSlice) != 1 {
		t.Fatalf("slice_map = %v, ingin 1 elemen", tersimpan["slice_map"])
	}
	elem0, ok := gotSlice[0].(map[string]any)
	if !ok {
		t.Fatalf("slice_map[0] bukan object: %T", gotSlice[0])
	}
	if elem0["token"] != "[disaring]" {
		t.Fatalf("slice_map[0].token = %v, ingin [disaring]", elem0["token"])
	}

	gotStruct, ok := tersimpan["struct"].(map[string]any)
	if !ok {
		t.Fatalf("struct bukan object: %T", tersimpan["struct"])
	}
	if gotStruct["pin"] != "[disaring]" || gotStruct["nama"] != "budi" {
		t.Fatalf("struct = %v, ingin pin=[disaring], nama=budi", gotStruct)
	}
}
