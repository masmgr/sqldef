package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMssqlIdentityChanges(t *testing.T) {
	const identity = "int IDENTITY(1,1) NOT NULL"
	const replicated = "int IDENTITY(1,1) NOT FOR REPLICATION NOT NULL"
	for _, tc := range []struct{ name, current, desired, message string }{
		{"add", "int NOT NULL", identity, "adding IDENTITY"},
		{"remove", identity, "int NOT NULL", "removing IDENTITY"},
		{"enable replication flag", identity, replicated, "changing IDENTITY"},
		{"disable replication flag", replicated, identity, "changing IDENTITY"},
		{"seed", identity, "int IDENTITY(5,1) NOT NULL", "changing IDENTITY"},
		{"increment", identity, "int IDENTITY(1,2) NOT NULL", "changing IDENTITY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, enableDrop := range []bool{false, true} {
				ddls, err := generateMssqlDDLs(t, "CREATE TABLE dbo.p (id "+tc.current+");", "CREATE TABLE dbo.p (id "+tc.desired+");", enableDrop)
				require.ErrorContains(t, err, tc.message)
				require.Empty(t, ddls)
			}
		})
	}
	sql := "CREATE TABLE dbo.p (id " + identity + ");"
	ddls, err := generateMssqlDDLs(t, sql, sql, true)
	require.NoError(t, err)
	require.Empty(t, ddls)
}
