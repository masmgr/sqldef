package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestMssqlExplicitPrimaryKeyClustering(t *testing.T) {
	ddl := func(option string) string {
		return "CREATE TABLE dbo.p (id int NOT NULL, CONSTRAINT pk PRIMARY KEY " + option + " (id));"
	}
	for _, pair := range [][2]string{{"CLUSTERED", "NONCLUSTERED"}, {"NONCLUSTERED", "CLUSTERED"}} {
		ddls, err := generateMssqlDDLs(t, ddl(pair[0]), ddl(pair[1]), true)
		require.NoError(t, err)
		assert.Equal(t, []string{"ALTER TABLE dbo.p DROP CONSTRAINT pk", "ALTER TABLE dbo.p ADD CONSTRAINT pk PRIMARY KEY " + pair[1] + " (id)"}, ddls)
		ddls, err = generateMssqlDDLs(t, ddl(pair[0]), ddl(""), true)
		require.NoError(t, err)
		assert.Empty(t, ddls)
	}
}
