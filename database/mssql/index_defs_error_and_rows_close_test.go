package mssql

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMssqlUpdateIndexDefsErrorsAndRowClose(t *testing.T) {
	t.Run("returns error when sys.indexes query fails", func(t *testing.T) {
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			if strings.Contains(query, "INFORMATION_SCHEMA.COLUMNS") {
				return &stubRows{cols: []string{"ok"}}, nil
			}
			return nil, errors.New("permission denied")
		})
		defer d.Close()

		err := d.updateIndexDefs()
		assert.Error(t, err)
	})

	t.Run("returns error when is_incremental probe fails", func(t *testing.T) {
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			if strings.Contains(query, "INFORMATION_SCHEMA.COLUMNS") {
				return nil, errors.New("connection lost")
			}
			return &stubRows{cols: []string{}}, nil
		})
		defer d.Close()

		err := d.updateIndexDefs()
		assert.Error(t, err)
	})

	t.Run("closes rows when scan fails on first row", func(t *testing.T) {
		var mainRowsClosed bool
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			if strings.Contains(query, "INFORMATION_SCHEMA.COLUMNS") {
				return &stubRows{cols: []string{"ok"}}, nil
			}
			return &stubRows{
				cols: []string{
					"schema_name", "table_name", "index_name", "is_primary_key", "is_unique",
					"is_unique_constraint", "type_desc", "filter_definition", "is_padded",
					"fill_factor", "ignore_dup_key", "no_recompute", "is_incremental",
					"allow_row_locks", "allow_page_locks", "column_name",
					"is_descending_key", "is_included_column",
				},
				data: [][]driver.Value{
					{nil, "users", "ix_users", false, false, false, "NONCLUSTERED", nil, false, "0", false, false, false, true, true, "id", false, false},
				},
				closed: &mainRowsClosed,
			}, nil
		})
		defer d.Close()

		err := d.updateIndexDefs()
		assert.Error(t, err)
		assert.True(t, mainRowsClosed)
	})
}
