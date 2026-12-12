package mssql

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMssqlUpdateExtendedProperties(t *testing.T) {
	t.Run("exports table and column extended properties", func(t *testing.T) {
		d := newStubMssqlDatabase(func(query string) (driver.Rows, error) {
			if strings.Contains(query, "sys.extended_properties") {
				assert.Contains(t, query, "ep.value IS NULL OR SQL_VARIANT_PROPERTY(ep.value, 'BaseType') = N'nvarchar'")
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
