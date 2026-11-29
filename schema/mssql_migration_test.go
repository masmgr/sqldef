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

func TestMssqlPrimaryKeyOmittedClusteredDoesNotForceNonclustered(t *testing.T) {
	current := `
		CREATE TABLE dbo.users (
			id int NOT NULL,
			tenant_id int NOT NULL,
			CONSTRAINT PK_users PRIMARY KEY (id)
		);
	`
	desired := `
		CREATE TABLE dbo.users (
			id int NOT NULL,
			tenant_id int NOT NULL,
			CONSTRAINT PK_users PRIMARY KEY (tenant_id, id)
		);
	`

	ddls, err := generateMssqlDDLs(t, current, desired, true)
	require.NoError(t, err)

	addedPK := false
	for _, ddl := range ddls {
		assert.NotContains(t, ddl, "PRIMARY KEY NONCLUSTERED")
		if strings.Contains(ddl, "ADD CONSTRAINT PK_users PRIMARY KEY") {
			addedPK = true
		}
	}
	assert.True(t, addedPK, "expected PK_users to be re-added, got: %v", ddls)
}
