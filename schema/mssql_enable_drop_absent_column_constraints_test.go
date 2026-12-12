package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMssqlEnableDropFalseSkipsDefaultConstraintOnAbsentColumn(t *testing.T) {
	current := `
		CREATE TABLE dbo.users (
			id int NOT NULL PRIMARY KEY,
			status varchar(20) CONSTRAINT DF_users_status DEFAULT 'active'
		);
	`
	desired := `
		CREATE TABLE dbo.users (
			id int NOT NULL PRIMARY KEY
		);
	`

	ddls, err := generateMssqlDDLs(t, current, desired, false)
	require.NoError(t, err)
	assert.NotEmpty(t, ddls)
	for _, ddl := range ddls {
		assert.True(t, strings.HasPrefix(ddl, "-- Skipped: "), "expected all DDLs to be skipped when enable_drop is false, got: %v", ddls)
	}
}

func TestMssqlEnableDropFalseSkipsExportedCheckConstraintOnAbsentColumn(t *testing.T) {
	t.Run("drops column and exported check are both skipped", func(t *testing.T) {
		current := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL PRIMARY KEY,
				[age] int,
				CONSTRAINT [CK_users_age] CHECK ([age]>=(0))
			);
		`
		desired := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL PRIMARY KEY
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, false)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"-- Skipped: ALTER TABLE dbo.[users] DROP CONSTRAINT [CK_users_age]",
			"-- Skipped: ALTER TABLE dbo.[users] DROP COLUMN [age]",
		}, ddls)
	})

	t.Run("keeps column and removes only check is not skipped", func(t *testing.T) {
		current := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL PRIMARY KEY,
				[age] int,
				CONSTRAINT [CK_users_age] CHECK ([age]>=(0))
			);
		`
		desired := `
			CREATE TABLE [dbo].[users] (
				[id] int NOT NULL PRIMARY KEY,
				[age] int
			);
		`

		ddls, err := generateMssqlDDLs(t, current, desired, false)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"ALTER TABLE dbo.[users] DROP CONSTRAINT [CK_users_age]",
		}, ddls)
	})
}

func TestMssqlHoldBackSharedCheck(t *testing.T) {
	const current = "CREATE TABLE dbo.p (a int, b int, CONSTRAINT ck CHECK (a < b));"
	const desired = "CREATE TABLE dbo.p (a int);"
	for _, enableDrop := range []bool{false, true} {
		ddls, err := generateMssqlDDLs(t, current, desired, enableDrop)
		require.NoError(t, err)
		prefix := "-- Skipped: "
		if enableDrop {
			prefix = ""
		}
		assert.Equal(t, []string{prefix + "ALTER TABLE dbo.p DROP CONSTRAINT ck", prefix + "ALTER TABLE dbo.p DROP COLUMN b"}, ddls)
	}
}
