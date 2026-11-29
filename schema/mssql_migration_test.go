package schema

import (
	"strings"
	"testing"

	"github.com/sqldef/sqldef/v3/database"
	"github.com/sqldef/sqldef/v3/parser"
	"github.com/stretchr/testify/assert"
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

func TestMssqlIdentityAddOrRemove(t *testing.T) {
	t.Run("adding IDENTITY to existing column", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL,
				name varchar(50)
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int IDENTITY(1,1) NOT NULL,
				name varchar(50)
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		if err == nil {
			dropIdx := slicesIndexContains(ddls, "DROP COLUMN id")
			addIdx := slicesIndexContains(ddls, "ADD id ")
			assert.True(t, addIdx == -1 || (dropIdx != -1 && dropIdx < addIdx),
				"cannot ADD existing column id without dropping it first: %v", ddls)
		}
	})

	t.Run("removing IDENTITY from existing column", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int IDENTITY(1,1) NOT NULL,
				name varchar(50)
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL,
				name varchar(50)
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, true)
		if err == nil {
			dropIdx := slicesIndexContains(ddls, "DROP COLUMN id")
			addIdx := slicesIndexContains(ddls, "ADD id ")
			assert.True(t, dropIdx == -1 || addIdx > dropIdx,
				"dropping IDENTITY column id without re-adding it deletes the column: %v", ddls)
		}
	})
}

func slicesIndexContains(items []string, substr string) int {
	for i, item := range items {
		if strings.Contains(item, substr) {
			return i
		}
	}
	return -1
}
