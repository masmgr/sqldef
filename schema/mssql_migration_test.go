package schema

import (
	"strings"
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

func TestMssqlAlterColumnOmitsConstraintsAndIdentity(t *testing.T) {
	t.Run("alter length on column with DEFAULT", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				status varchar(20) NOT NULL CONSTRAINT DF_users_status DEFAULT 'active'
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				status varchar(50) NOT NULL CONSTRAINT DF_users_status DEFAULT 'active'
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{"ALTER TABLE dbo.users ALTER COLUMN status varchar(50) NOT NULL"}, ddls)
	})

	t.Run("alter length on column with inline CHECK", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				code varchar(10) CONSTRAINT CK_users_code CHECK (code <> '')
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				code varchar(20) CONSTRAINT CK_users_code CHECK (code <> '')
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{"ALTER TABLE dbo.users ALTER COLUMN code varchar(20)"}, ddls)
	})

	t.Run("alter type on non-PK IDENTITY column", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.logs (
				id int NOT NULL PRIMARY KEY,
				seq int IDENTITY(1,1) NOT NULL
			);
		`
		desired := `
			CREATE TABLE dbo.logs (
				id int NOT NULL PRIMARY KEY,
				seq bigint IDENTITY(1,1) NOT NULL
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{"ALTER TABLE dbo.logs ALTER COLUMN seq bigint NOT NULL"}, ddls)
	})

	t.Run("rename column and change DEFAULT", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				old_label varchar(20) CONSTRAINT DF_users_label DEFAULT 'draft',
				age int
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				label varchar(20) CONSTRAINT DF_users_label DEFAULT 'active', -- @renamed from=old_label
				age int
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)

		for _, ddl := range ddls {
			if strings.Contains(ddl, "ALTER COLUMN") {
				assert.NotContains(t, ddl, "DEFAULT")
			}
		}
		assert.Contains(t, ddls, "EXEC sp_rename 'users.old_label', 'label', 'COLUMN'")
		assert.Contains(t, ddls, "ALTER TABLE users DROP CONSTRAINT DF_users_label")
		assert.Contains(t, ddls, "ALTER TABLE users ADD CONSTRAINT DF_users_label DEFAULT 'active' FOR label")
	})
}
