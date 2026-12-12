package schema

import (
	"testing"

	"github.com/sqldef/sqldef/v3/database"
	"github.com/sqldef/sqldef/v3/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateMssqlExtendedPropertyDDLs(t *testing.T, current, desired string, enableDrop bool) ([]string, error) {
	t.Helper()
	return generateMssqlExtendedPropertyDDLsWithConfig(t, current, desired, database.GeneratorConfig{
		EnableDrop:               enableDrop,
		LegacyIgnoreQuotes:       false,
		ManageExtendedProperties: &[]database.ManageObjectRule{{Drop: true}},
	})
}

func generateMssqlExtendedPropertyDDLsWithConfig(t *testing.T, current, desired string, config database.GeneratorConfig) ([]string, error) {
	t.Helper()
	return GenerateIdempotentDDLs(
		GeneratorModeMssql,
		database.NewParser(parser.ParserModeMssql),
		desired,
		current,
		config,
		"dbo",
	)
}

func TestMssqlExtendedProperties(t *testing.T) {
	t.Run("add table and column MS_Description and verify idempotency", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100) NOT NULL
			);
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100) NOT NULL
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'User ID', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'",
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'User ID', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id'",
		}, ddls)

		idempotentDDLs, err := generateMssqlExtendedPropertyDDLs(t, desired, desired, true)
		require.NoError(t, err)
		assert.Empty(t, idempotentDDLs)
	})

	t.Run("create table emits CREATE TABLE before sp_addextendedproperty", func(t *testing.T) {
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, "", desired, true)
		require.NoError(t, err)
		require.Len(t, ddls, 2)
		assert.Contains(t, ddls[0], "CREATE TABLE dbo.users")
		assert.Equal(t, "EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'", ddls[1])
	})

	t.Run("update and drop MS_Description", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100) NOT NULL
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Old table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Old name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100) NOT NULL
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'New table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'New table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'",
			"EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name'",
		}, ddls)
	})

	t.Run("custom extended property names and multiple properties per target", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				email nvarchar(255) NOT NULL
			);
			EXEC sys.sp_addextendedproperty @name = N'Author', @value = N'team-a', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'PII', @value = N'high', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				email nvarchar(255) NOT NULL
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'Author', @value = N'team-b', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Email address', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email';
			EXEC sys.sp_addextendedproperty @name = N'PII', @value = N'high', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users table', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'",
			"EXEC sys.sp_updateextendedproperty @name = N'Author', @value = N'team-b', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'",
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Email address', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email'",
		}, ddls)
	})

	t.Run("named, positional, mixed args, EXEC/EXECUTE, sys/dbo/unqualified are equivalent", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100)
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'ID', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100)
			);
			EXEC sp_addextendedproperty 'MS_Description', 'Users', 'SCHEMA', 'DBO', 'TABLE', 'USERS';
			EXECUTE dbo.sp_addextendedproperty N'MS_Description', N'ID', @level0type = N'schema', @level0name = N'dbo', @level1type = N'table', @level1name = N'users', @level2type = N'column', @level2name = N'ID';
			EXEC [sys].[sp_addextendedproperty] @level2name = N'name', @level2type = N'COLUMN', @level1name = N'users', @level1type = N'TABLE', @level0name = N'dbo', @level0type = N'SCHEMA', @value = N'Name', @name = N'ms_description';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Empty(t, ddls)
	})

	t.Run("unicode, single quotes, semicolons, NULL vs empty string", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				bio nvarchar(100),
				note nvarchar(100)
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = NULL, @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'bio';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'note';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				bio nvarchar(100),
				note nvarchar(100)
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'ユーザー''s 備考; 詳細', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'bio';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = NULL, @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'note';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'ユーザー''s 備考; 詳細', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'id'",
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'bio'",
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = NULL, @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'note'",
		}, ddls)
	})

	t.Run("enable_drop false holds back sp_dropextendedproperty on kept table and column", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100)
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100)
			);
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, false)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"-- Skipped: EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users'",
			"-- Skipped: EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name'",
		}, ddls)
	})

	t.Run("enable_drop false skips sp_dropextendedproperty when table or column drop is skipped", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100)
			);
			CREATE TABLE dbo.logs (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Logs', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'logs';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY
			);
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, false)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"-- Skipped: DROP TABLE dbo.logs",
			"-- Skipped: ALTER TABLE dbo.users DROP COLUMN name",
		}, ddls)
	})

	t.Run("drop table and drop column do not emit redundant sp_dropextendedproperty", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY,
				obsolete nvarchar(100)
			);
			CREATE TABLE dbo.logs (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Obsolete', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'obsolete';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Logs', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'logs';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Log ID', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'logs', @level2type = N'COLUMN', @level2name = N'id';
		`
		desired := `
			CREATE TABLE dbo.users (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"DROP TABLE dbo.logs",
			"ALTER TABLE dbo.users DROP COLUMN obsolete",
		}, ddls)
	})

	t.Run("table and column rename preserves, updates, and drops extended properties", func(t *testing.T) {
		current := `
			CREATE TABLE dbo.user_accounts (
				id int NOT NULL PRIMARY KEY,
				old_name nvarchar(100),
				old_email nvarchar(255),
				old_bio nvarchar(255),
				removed_col int
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'User accounts', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'user_accounts';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Display name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'user_accounts', @level2type = N'COLUMN', @level2name = N'old_name';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Old email', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'user_accounts', @level2type = N'COLUMN', @level2name = N'old_email';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Old bio', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'user_accounts', @level2type = N'COLUMN', @level2name = N'old_bio';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Removed', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'user_accounts', @level2type = N'COLUMN', @level2name = N'removed_col';
		`
		desired := `
			CREATE TABLE dbo.users ( -- @renamed from=user_accounts
				id int NOT NULL PRIMARY KEY,
				name nvarchar(100), -- @renamed from=old_name
				email nvarchar(255), -- @renamed from=old_email
				bio nvarchar(255) -- @renamed from=old_bio
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'User accounts', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Display name', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'name';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'New email', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sp_rename 'user_accounts', 'users'",
			"EXEC sp_rename 'users.old_name', 'name', 'COLUMN'",
			"EXEC sp_rename 'users.old_email', 'email', 'COLUMN'",
			"EXEC sp_rename 'users.old_bio', 'bio', 'COLUMN'",
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'New email', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'email'",
			"ALTER TABLE dbo.users DROP COLUMN removed_col",
			"EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN', @level2name = N'bio'",
		}, ddls)
	})

	t.Run("non-dbo schema", func(t *testing.T) {
		current := `
			CREATE TABLE FOO.items (
				id int NOT NULL PRIMARY KEY
			);
		`
		desired := `
			CREATE TABLE FOO.items (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Items', @level0type = N'SCHEMA', @level0name = N'FOO', @level1type = N'TABLE', @level1name = N'items';
		`

		ddls, err := generateMssqlExtendedPropertyDDLs(t, current, desired, true)
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Items', @level0type = N'SCHEMA', @level0name = N'FOO', @level1type = N'TABLE', @level1name = N'items'",
		}, ddls)
	})

	t.Run("target_tables, skip_tables, and skip_views filtering with bracketed names", func(t *testing.T) {
		current := `
			CREATE TABLE [dbo].[Users] (
				id int NOT NULL PRIMARY KEY
			);
			CREATE TABLE [dbo].[Logs] (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users old', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Logs old', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'logs';
		`
		desired := `
			CREATE TABLE [dbo].[Users] (
				id int NOT NULL PRIMARY KEY
			);
			CREATE TABLE [dbo].[Logs] (
				id int NOT NULL PRIMARY KEY
			);
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Users new', @level0type = N'SCHEMA', @level0name = N'DBO', @level1type = N'TABLE', @level1name = N'USERS';
			EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Logs new', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'logs';
		`

		ddls, err := generateMssqlExtendedPropertyDDLsWithConfig(t, current, desired, database.GeneratorConfig{
			EnableDrop:               true,
			LegacyIgnoreQuotes:       false,
			ManageExtendedProperties: &[]database.ManageObjectRule{{Drop: true}},
			TargetTables:             []string{`dbo\.Users`},
			SkipViews:                []string{`dbo\.Users`},
		})
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'Users new', @level0type = N'SCHEMA', @level0name = N'DBO', @level1type = N'TABLE', @level1name = N'USERS'",
		}, ddls)

		ddlsSkip, err := generateMssqlExtendedPropertyDDLsWithConfig(t, current, desired, database.GeneratorConfig{
			EnableDrop:               true,
			LegacyIgnoreQuotes:       false,
			ManageExtendedProperties: &[]database.ManageObjectRule{{Drop: true}},
			SkipTables:               []string{`dbo\.Logs`},
		})
		require.NoError(t, err)
		assert.Equal(t, []string{
			"EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'Users new', @level0type = N'SCHEMA', @level0name = N'DBO', @level1type = N'TABLE', @level1name = N'USERS'",
		}, ddlsSkip)
	})

	t.Run("error cases", func(t *testing.T) {
		errorCases := []struct {
			name string
			sql  string
		}{
			{
				name: "VIEW target rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'v', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'VIEW', @level1name = N'v_users';`,
			},
			{
				name: "INDEX target rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'i', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'INDEX', @level2name = N'ix_users';`,
			},
			{
				name: "partial level2 rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'c', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users', @level2type = N'COLUMN';`,
			},
			{
				name: "arbitrary stored proc rejected",
				sql:  `EXEC dbo.custom_proc 'arg1';`,
			},
			{
				name: "sp_updateextendedproperty in desired rejected",
				sql:  `EXEC sys.sp_updateextendedproperty @name = N'MS_Description', @value = N'v', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
			{
				name: "sp_dropextendedproperty in desired rejected",
				sql:  `EXEC sys.sp_dropextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
			{
				name: "duplicate parameter rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @name = N'Other', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
			{
				name: "unknown parameter rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @foo = N'bar', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
			{
				name: "missing required parameter rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @level0type = N'SCHEMA', @level0name = N'dbo';`,
			},
			{
				name: "positional after named rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', N'val', @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
			{
				name: "non-literal value rejected",
				sql:  `EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = 123, @level0type = N'SCHEMA', @level0name = N'dbo', @level1type = N'TABLE', @level1name = N'users';`,
			},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := generateMssqlExtendedPropertyDDLs(t, "", tc.sql, true)
				assert.Error(t, err)
			})
		}
	})
}

func TestMssqlExtendedPropertyManagement(t *testing.T) {
	const table = "CREATE TABLE dbo.p (id int);"
	const prop = "EXEC sys.sp_addextendedproperty N'MS_Description', N'label', N'SCHEMA', N'dbo', N'TABLE', N'p';"
	for _, tc := range []struct{ name, config, prefix string }{
		{"unset", "enable_drop: true", ""},
		{"unmatched", "enable_drop: true\nmanage:\n  extended_property: [{target: Other, drop: true}]", ""},
		{"protected", "enable_drop: true\nmanage:\n  extended_property: []", "-- Skipped: EXEC sys.sp_dropextendedproperty"},
		{"enabled", "enable_drop: true\nmanage:\n  extended_property: [{target: MS_Description, drop: true}]", "EXEC sys.sp_dropextendedproperty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := database.ParseGeneratorConfigString(tc.config, database.GeneratorConfig{})
			ddls, err := generateMssqlExtendedPropertyDDLsWithConfig(t, table+prop, table, config)
			require.NoError(t, err)
			if tc.prefix == "" {
				require.Empty(t, ddls)
				ddls, err = generateMssqlExtendedPropertyDDLsWithConfig(t, table, table+prop, config)
				require.NoError(t, err)
				require.Empty(t, ddls)
			} else {
				require.Len(t, ddls, 1)
				assert.Contains(t, ddls[0], tc.prefix)
			}
		})
	}
}
