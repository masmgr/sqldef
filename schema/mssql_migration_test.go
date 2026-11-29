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

func TestMssqlDropColumnWithColumnLevelCheck(t *testing.T) {
	current := `
		CREATE TABLE dbo.users (
			id int NOT NULL PRIMARY KEY,
			age int CONSTRAINT CK_users_age CHECK (age >= 0)
		);
	`
	desired := `
		CREATE TABLE dbo.users (
			id int NOT NULL PRIMARY KEY
		);
	`

	ddls, err := generateMssqlDDLs(t, current, desired, true)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"ALTER TABLE dbo.users DROP CONSTRAINT CK_users_age",
		"ALTER TABLE dbo.users DROP COLUMN age",
	}, ddls)
}

func TestMssqlUnnamedCheckMatchesSameExpressionBeforeOtherColumnChecks(t *testing.T) {
	current := `
		CREATE TABLE [dbo].[users] (
			[id] int NOT NULL PRIMARY KEY,
			[age] int,
			CONSTRAINT [CK_age_max] CHECK ([age]<=(150)),
			CONSTRAINT [CK_age_min] CHECK ([age]>=(0))
		);
	`
	desired := `
		CREATE TABLE dbo.users (
			id int NOT NULL PRIMARY KEY,
			age int CHECK NOT FOR REPLICATION (age >= 0)
		);
	`

	ddls, err := generateMssqlDDLs(t, current, desired, true)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"ALTER TABLE dbo.users DROP CONSTRAINT [CK_age_min]",
		"ALTER TABLE dbo.users ADD CONSTRAINT users_age_check CHECK NOT FOR REPLICATION (age >= 0)",
		"ALTER TABLE dbo.[users] DROP CONSTRAINT [CK_age_max]",
	}, ddls)
}
