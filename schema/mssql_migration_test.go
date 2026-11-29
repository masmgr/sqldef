package schema

import (
	"testing"

	"github.com/sqldef/sqldef/v3/database"
	"github.com/sqldef/sqldef/v3/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateMssqlDDLs(t *testing.T, current, desired string, enableDrop bool) ([]string, error) {
	t.Helper()
	return GenerateIdempotentDDLs(
		GeneratorModeMssql,
		database.NewParser(parser.ParserModeMssql),
		desired,
		current,
		database.GeneratorConfig{EnableDrop: enableDrop, LegacyIgnoreQuotes: false},
		"dbo",
	)
}

func TestMssqlUnicodeStringDefault(t *testing.T) {
	t.Run("idempotent DEFAULT N'...'", func(t *testing.T) {
		schemaSQL := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(50) NOT NULL CONSTRAINT DF_users_name DEFAULT N'未設定'
			);
		`

		var (
			ddls []string
			err  error
		)
		require.NotPanics(t, func() {
			ddls, err = generateMssqlDDLs(t, schemaSQL, schemaSQL, true)
		})
		require.NoError(t, err)
		assert.Empty(t, ddls)
	})

	t.Run("add column with DEFAULT N'...' preserves N prefix", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(50) NOT NULL DEFAULT N'未設定'
			);
		`

		var (
			ddls []string
			err  error
		)
		require.NotPanics(t, func() {
			ddls, err = generateMssqlDDLs(t, current, desired, true)
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"ALTER TABLE dbo.users ADD name nvarchar(50) NOT NULL DEFAULT N'未設定'"}, ddls)
	})
}
