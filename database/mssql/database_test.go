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

func TestMssqlUpdateColumnsMultipleChecksNoDuplicateColumn(t *testing.T) {
	d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
		if strings.Contains(query, "JOIN sys.columns") {
			if strings.Contains(query, "sys.check_constraints") {
				return &stubRows{
					cols: []string{
						"schema_name", "table_name", "name", "type_name", "max_length", "precision", "scale",
						"is_nullable", "is_identity", "seed_value", "increment_value", "is_not_for_replication",
						"default_object_id", "default_name", "default_definition",
						"check_name", "check_definition", "check_not_for_replication",
					},
					data: [][]driver.Value{
						{"dbo", "users", "age", "int", "4", "10", "0", true, false, nil, nil, nil, "0", nil, nil, "CK_users_age_min", "([age]>=(0))", false},
						{"dbo", "users", "age", "int", "4", "10", "0", true, false, nil, nil, nil, "0", nil, nil, "CK_users_age_max", "([age]<=(150))", false},
					},
				}, nil
			}
			return &stubRows{
				cols: []string{
					"schema_name", "table_name", "name", "type_name", "max_length", "precision", "scale",
					"is_nullable", "is_identity", "seed_value", "increment_value", "is_not_for_replication",
					"default_object_id", "default_name", "default_definition",
				},
				data: [][]driver.Value{
					{"dbo", "users", "age", "int", "4", "10", "0", true, false, nil, nil, nil, "0", nil, nil},
				},
			}, nil
		}
		if strings.Contains(query, "sys.check_constraints") {
			if strings.Contains(query, "parent_column_id = 0") {
				return &stubRows{
					cols: []string{"schema_name", "table_name", "constraint_name", "check_definition"},
				}, nil
			}
			return &stubRows{
				cols: []string{"schema_name", "table_name", "constraint_name", "check_definition", "is_not_for_replication"},
				data: [][]driver.Value{
					{"dbo", "users", "CK_users_age_min", "([age]>=(0))", false},
					{"dbo", "users", "CK_users_age_max", "([age]<=(150))", false},
				},
			}, nil
		}
		return nil, errors.New("unexpected query")
	})
	defer d.Close()

	require.NoError(t, d.updateColumns())
	require.NoError(t, d.updateCheckDefs())

	cols := d.getColumns("dbo.users")
	assert.Len(t, cols, 1)

	ddl := d.buildExportTableDDL("dbo.users", cols, nil, nil, d.getCheckDefs("dbo.users"))
	assert.Equal(t, 1, strings.Count(ddl, "[age] int"))
	assert.Contains(t, ddl, "CK_users_age_min")
	assert.Contains(t, ddl, "CK_users_age_max")
}
