package mssql

import (
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
