package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
)

type stubQueryFunc func(query string) (driver.Rows, error)

type stubConnector struct {
	queryFn stubQueryFunc
}

func (c *stubConnector) Connect(context.Context) (driver.Conn, error) {
	return &stubConn{queryFn: c.queryFn}, nil
}

func (c *stubConnector) Driver() driver.Driver {
	return nil
}

type stubConn struct {
	queryFn stubQueryFunc
}

func (c *stubConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *stubConn) Close() error                        { return nil }
func (c *stubConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *stubConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	return c.queryFn(query)
}

type stubRows struct {
	cols   []string
	data   [][]driver.Value
	idx    int
	closed *bool
}

func (r *stubRows) Columns() []string { return r.cols }

func (r *stubRows) Close() error {
	if r.closed != nil {
		*r.closed = true
	}
	return nil
}

func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func newStubMssqlDatabase(queryFn stubQueryFunc) *MssqlDatabase {
	defaultSchema := "dbo"
	return &MssqlDatabase{
		db:            sql.OpenDB(&stubConnector{queryFn: queryFn}),
		defaultSchema: &defaultSchema,
	}
}
