package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/sqldef/sqldef/v3/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMssqlQuoteIdentifier(t *testing.T) {
	db := &MssqlDatabase{}

	for _, legacyIgnoreQuotes := range []bool{true, false} {
		db.SetGeneratorConfig(database.GeneratorConfig{LegacyIgnoreQuotes: legacyIgnoreQuotes})
		for _, input := range []string{"PK_SystemUser", "SystemUserId", "Date", "has-dash"} {
			expected := "[" + strings.ReplaceAll(input, "]", "]]") + "]"
			if got := db.quoteIdentifier(input); got != expected {
				t.Fatalf("quoteIdentifier(%q) = %q, want %q", input, got, expected)
			}
		}
	}
}

func TestBuildExportTableDDLCanonicalPrimaryKey(t *testing.T) {
	db := &MssqlDatabase{}
	db.SetGeneratorConfig(database.GeneratorConfig{LegacyIgnoreQuotes: false})

	ddl := db.buildExportTableDDL(
		"dbo.SystemUser",
		[]column{
			{Name: "SystemUserId", dataType: "int", Nullable: false},
			{Name: "Date", dataType: "date", Nullable: false},
		},
		[]*indexDef{
			{
				name:       "PK_SystemUser",
				columns:    []string{"[SystemUserId]"},
				primary:    true,
				constraint: true,
				indexType:  "CLUSTERED",
			},
		},
		nil,
		nil,
	)

	if !strings.Contains(ddl, "CONSTRAINT [PK_SystemUser] PRIMARY KEY CLUSTERED ([SystemUserId])") {
		t.Fatalf("expected canonical bracketed PK constraint and column in export, got:\n%s", ddl)
	}
	if !strings.Contains(ddl, "[Date] date NOT NULL") {
		t.Fatalf("expected reserved identifier to remain bracketed in export, got:\n%s", ddl)
	}
}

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

func TestMssqlUpdateForeignDefsPreservesReferencedSchema(t *testing.T) {
	d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
		if strings.Contains(query, "OBJECT_SCHEMA_NAME") {
			return &stubRows{
				cols: []string{
					"schema_name", "table_name", "constraint_name", "column_name",
					"ref_schema_name", "ref_table_name", "ref_column_name",
					"update_referential_action_desc", "delete_referential_action_desc",
					"is_not_for_replication", "constraint_column_id",
				},
				data: [][]driver.Value{
					{"dbo", "orders", "FK_orders_user_id", "user_id", "app", "users", "id", "NO_ACTION", "NO_ACTION", false, int64(1)},
				},
			}, nil
		}
		return &stubRows{
			cols: []string{
				"schema_name", "table_name", "constraint_name", "column_name",
				"ref_table_name", "ref_column_name",
				"update_referential_action_desc", "delete_referential_action_desc",
				"is_not_for_replication", "constraint_column_id",
			},
			data: [][]driver.Value{
				{"dbo", "orders", "FK_orders_user_id", "user_id", "users", "id", "NO_ACTION", "NO_ACTION", false, int64(1)},
			},
		}, nil
	})
	defer d.Close()

	require.NoError(t, d.updateForeignDefs())
	defs := d.getForeignDefs("dbo.orders")
	require.Len(t, defs, 1)
	assert.Contains(t, defs[0], "REFERENCES [app].[users]")
}
