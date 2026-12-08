package testdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"
)

func BaruHitung(t testing.TB) (*sql.DB, *Hitung) {
	t.Helper()
	h := &Hitung{}
	conn, _ := baru(t, h)
	return conn, h
}

func (h *Hitung) Jumlah() int64 { return h.n.Load() }

func (h *Hitung) Ukur(fn func()) int64 {
	awal := h.Jumlah()
	fn()
	return h.Jumlah() - awal
}

type konektorHitung struct {
	driver.Connector
	h *Hitung
}

// Antarmuka ini mengikuti driver MySQL yang dipatok proyek.
type koneksiMySQL interface {
	driver.Conn
	driver.QueryerContext
	driver.ExecerContext
	driver.ConnPrepareContext
	driver.ConnBeginTx
	driver.Pinger
	driver.NamedValueChecker
	driver.SessionResetter
	driver.Validator
}

type statementMySQL interface {
	driver.Stmt
	driver.StmtQueryContext
	driver.StmtExecContext
	driver.NamedValueChecker
}

type koneksiHitung struct {
	koneksiMySQL
	h *Hitung
}

type statementHitung struct {
	statementMySQL
	h *Hitung
}

func (c *konektorHitung) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &koneksiHitung{koneksiMySQL: conn.(koneksiMySQL), h: c.h}, nil
}

func (c *koneksiHitung) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.koneksiMySQL.QueryContext(ctx, q, args)
	if err != driver.ErrSkip {
		c.h.n.Add(1)
	}
	return rows, err
}

func (c *koneksiHitung) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.koneksiMySQL.ExecContext(ctx, q, args)
	if err != driver.ErrSkip {
		c.h.n.Add(1)
	}
	return result, err
}

func (c *koneksiHitung) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	stmt, err := c.koneksiMySQL.PrepareContext(ctx, q)
	if err != nil {
		return nil, err
	}
	return &statementHitung{statementMySQL: stmt.(statementMySQL), h: c.h}, nil
}

func (c *koneksiHitung) Prepare(q string) (driver.Stmt, error) {
	stmt, err := c.koneksiMySQL.Prepare(q)
	if err != nil {
		return nil, err
	}
	return &statementHitung{statementMySQL: stmt.(statementMySQL), h: c.h}, nil
}

func (s *statementHitung) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	result, err := s.statementMySQL.ExecContext(ctx, args)
	s.h.n.Add(1)
	return result, err
}

func (s *statementHitung) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := s.statementMySQL.QueryContext(ctx, args)
	s.h.n.Add(1)
	return rows, err
}

func (s *statementHitung) Exec(args []driver.Value) (driver.Result, error) {
	result, err := s.statementMySQL.Exec(args)
	s.h.n.Add(1)
	return result, err
}

func (s *statementHitung) Query(args []driver.Value) (driver.Rows, error) {
	rows, err := s.statementMySQL.Query(args)
	s.h.n.Add(1)
	return rows, err
}
