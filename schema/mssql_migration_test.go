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

func TestMssqlPrimaryKeyColumnTypeChange(t *testing.T) {
	t.Run("explicit NOT NULL PK type change", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL,
				name varchar(50),
				CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id bigint NOT NULL,
				name varchar(50),
				CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"ALTER TABLE dbo.users DROP CONSTRAINT PK_users",
			"ALTER TABLE dbo.users ALTER COLUMN id bigint NOT NULL",
			"ALTER TABLE dbo.users ADD CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)",
		}, ddls)
	})

	t.Run("table-level PK omitting NOT NULL is idempotent", func(t *testing.T) {
		current := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL,
				CONSTRAINT [PK_users] PRIMARY KEY CLUSTERED ([id])
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int,
				CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Empty(t, ddls)
	})

	t.Run("table-level PK type change omitting NOT NULL keeps NOT NULL", func(t *testing.T) {
		current := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL,
				CONSTRAINT [PK_users] PRIMARY KEY CLUSTERED ([id])
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id bigint,
				CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"ALTER TABLE dbo.users DROP CONSTRAINT [PK_users]",
			"ALTER TABLE dbo.users ALTER COLUMN id bigint NOT NULL",
			"ALTER TABLE dbo.users ADD CONSTRAINT PK_users PRIMARY KEY CLUSTERED (id)",
		}, ddls)
	})
}
