package mssql

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
