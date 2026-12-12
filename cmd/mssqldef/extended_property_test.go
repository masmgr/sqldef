package main

import (
	"testing"

	"github.com/sqldef/sqldef/v3/database"
	"github.com/stretchr/testify/require"
)

func TestMssqlExportOnlyManagedPropertyTypes(t *testing.T) {
	resetTestDatabase()
	mustMssqlExec("mssqldef_test", `
		CREATE TABLE dbo.p (id int);
		EXEC sys.sp_addextendedproperty N'Numeric', 42, N'SCHEMA', N'dbo', N'TABLE', N'p';
		EXEC sys.sp_addextendedproperty N'Label', N'日本語', N'SCHEMA', N'dbo', N'TABLE', N'p';
		EXEC sys.sp_addextendedproperty N'Empty', NULL, N'SCHEMA', N'dbo', N'TABLE', N'p';
	`)
	db, err := connectDatabase()
	require.NoError(t, err)
	defer db.Close()

	ddl, err := db.ExportDDLs()
	require.NoError(t, err)
	require.NotContains(t, ddl, "sp_addextendedproperty")

	db.SetGeneratorConfig(database.GeneratorConfig{ManageExtendedProperties: &[]database.ManageObjectRule{}})
	ddl, err = db.ExportDDLs()
	require.NoError(t, err)
	require.NotContains(t, ddl, "Numeric")
	require.Contains(t, ddl, "@name = N'Label', @value = N'日本語'")
	require.Contains(t, ddl, "@name = N'Empty', @value = NULL")

	db.SetGeneratorConfig(database.GeneratorConfig{})
	ddl, err = db.ExportDDLs()
	require.NoError(t, err)
	require.NotContains(t, ddl, "sp_addextendedproperty")
}
