package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestMssqlReserveNamedCheckBeforeExpressionMatch(t *testing.T) {
	const current = "CREATE TABLE dbo.p (id int, CONSTRAINT ck CHECK (id > 0));"
	for _, desired := range []string{
		"CREATE TABLE dbo.p (id int CONSTRAINT ck2 CHECK (id > 0), CONSTRAINT ck CHECK (id > 1));",
		"CREATE TABLE dbo.p (id int, CONSTRAINT ck2 CHECK (id > 0), CONSTRAINT ck CHECK (id > 1));",
	} {
		ddls, err := generateMssqlDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"ALTER TABLE dbo.p ADD CONSTRAINT ck2 CHECK (id > 0)", "ALTER TABLE dbo.p DROP CONSTRAINT ck", "ALTER TABLE dbo.p ADD CONSTRAINT ck CHECK (id > 1)"}, ddls)
		ddls, err = generateMssqlDDLs(t, "CREATE TABLE dbo.p (id int, CONSTRAINT ck CHECK (id > 1), CONSTRAINT ck2 CHECK (id > 0));", desired, true)
		require.NoError(t, err)
		assert.Empty(t, ddls)
	}
}
