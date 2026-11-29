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

func TestMssqlUpdateExtendedProperties(t *testing.T) {
	t.Run("exports table and column extended properties", func(t *testing.T) {
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			if strings.Contains(query, "sys.extended_properties") {
				return &stubRows{
					cols: []string{"schema_name", "table_name", "column_name", "property_name", "property_value"},
					data: [][]driver.Value{
						{"dbo", "users", nil, "Author", "alice"},
						{"dbo", "users", nil, "MS_Description", "ユーザーテーブル"},
						{"dbo", "users", "id", "MS_Description", "User's ID"},
						{"dbo", "users", "bio", "MS_Description", ""},
						{"dbo", "users", "note", "EmptyProp", nil},
					},
				}, nil
			}
			return nil, errors.New("unexpected query")
		})
		defer d.Close()

		require.NoError(t, d.updateExtendedProperties())

		ddls := d.getExtendedPropertyDDLs("dbo.users")
		assert.Equal(t, []string{
			"EXEC sys.sp_addextendedproperty @name = N'Author', @value = N'alice', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';",
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'ユーザーテーブル', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';",
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'User''s ID', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id';",
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'bio';",
			"EXEC sys.sp_addextendedproperty @name = N'EmptyProp', @value = NULL, @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'note';",
		}, ddls)
		parsed, err := NewParser().Parse(strings.Join(ddls, "\n"))
		require.NoError(t, err)
		assert.Len(t, parsed, len(ddls))
		assert.Empty(t, d.getExtendedPropertyDDLs("dbo.other"))
	})

	t.Run("returns error when query fails", func(t *testing.T) {
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			return nil, errors.New("permission denied")
		})
		defer d.Close()

		err := d.updateExtendedProperties()
		assert.Error(t, err)
	})

	t.Run("closes rows when scan fails", func(t *testing.T) {
		var closed bool
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			return &stubRows{
				cols: []string{"schema_name", "table_name", "column_name", "property_name", "property_value"},
				data: [][]driver.Value{
					{nil, "users", nil, "MS_Description", "desc"},
				},
				closed: &closed,
			}, nil
		})
		defer d.Close()

		err := d.updateExtendedProperties()
		assert.Error(t, err)
		assert.True(t, closed)
	})
}
