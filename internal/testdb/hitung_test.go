package testdb

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestHitung_Kalibrasi(t *testing.T) {
	conn, h := BaruHitung(t)
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx, "CREATE TABLE hitung (id INT PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	ukur := func(n int64, fn func()) {
		t.Helper()
		awal := h.Jumlah()
		if got := h.Ukur(fn); got != n {
			t.Fatalf("Ukur = %d, ingin %d", got, n)
		}
		if got := h.Jumlah() - awal; got != n {
			t.Fatalf("selisih Jumlah = %d, ingin %d", got, n)
		}
	}
	t.Run("query_arg", func(t *testing.T) {
		ukur(1, func() {
			var n int
			if err := conn.QueryRowContext(ctx, "SELECT ?", 7).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 7 {
				t.Fatalf("hasil = %d", n)
			}
		})
	})
	t.Run("exec_tanpa_arg", func(t *testing.T) {
		ukur(1, func() {
			if _, err := conn.ExecContext(ctx, "INSERT INTO hitung VALUES (1)"); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("tiga_baris", func(t *testing.T) {
		ukur(1, func() {
			rows, err := conn.QueryContext(ctx, "SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			n := 0
			for rows.Next() {
				var v int
				if err := rows.Scan(&v); err != nil {
					t.Fatal(err)
				}
				n++
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if n != 3 {
				t.Fatalf("baris = %d", n)
			}
		})
	})
	t.Run("commit", func(t *testing.T) {
		ukur(2, func() {
			tx, err := conn.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			for _, id := range []int{2, 3} {
				if _, err := tx.ExecContext(ctx, "INSERT INTO hitung VALUES (?)", id); err != nil {
					t.Fatal(err)
				}
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("rollback", func(t *testing.T) {
		ukur(1, func() {
			tx, err := conn.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := tx.ExecContext(ctx, "INSERT INTO hitung VALUES (?)", 4); err != nil {
				t.Fatal(err)
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("prepared", func(t *testing.T) {
		ukur(3, func() {
			stmt, err := conn.PrepareContext(ctx, "INSERT INTO hitung VALUES (?)")
			if err != nil {
				t.Fatal(err)
			}
			defer stmt.Close()
			for _, id := range []int{4, 5, 6} {
				if _, err := stmt.ExecContext(ctx, id); err != nil {
					t.Fatal(err)
				}
			}
		})
	})
	t.Run("duplikat", func(t *testing.T) {
		ukur(1, func() {
			_, err := conn.ExecContext(ctx, "INSERT INTO hitung VALUES (?)", 1)
			var me *mysql.MySQLError
			if !errors.As(err, &me) || me.Number != 1062 {
				t.Fatalf("galat duplikat = %v", err)
			}
		})
	})
	for i := 0; i < 2; i++ {
		ukur(1, func() {
			var n int
			if err := conn.QueryRowContext(ctx, "SELECT 1").Scan(&n); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestHitung_Paralel(t *testing.T) {
	conn, h := BaruHitung(t)
	n := h.Ukur(func() {
		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Go(func() {
				for j := 0; j < 5; j++ {
					var n int
					if err := conn.QueryRow("SELECT ?", j).Scan(&n); err != nil {
						t.Error(err)
					}
				}
			})
		}
		wg.Wait()
	})
	if n != 100 {
		t.Fatalf("Ukur = %d, ingin 100", n)
	}
}
