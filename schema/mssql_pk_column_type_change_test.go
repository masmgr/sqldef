package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestMssqlIdentityPrimaryKeyTypeChange(t *testing.T) {
	current := "CREATE TABLE dbo.p (id int NOT NULL IDENTITY(1,1), CONSTRAINT pk PRIMARY KEY CLUSTERED (id));"
	desired := "CREATE TABLE dbo.p (id bigint NOT NULL IDENTITY(1,1), CONSTRAINT pk PRIMARY KEY (id));"
	ddls, err := generateMssqlDDLs(t, current, desired, true)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"ALTER TABLE dbo.p DROP CONSTRAINT pk",
		"ALTER TABLE dbo.p ALTER COLUMN id bigint NOT NULL",
		"ALTER TABLE dbo.p ADD CONSTRAINT pk PRIMARY KEY (id)",
	}, ddls)
}
