package chtest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScopedUserStatements_CustomerGrantSet(t *testing.T) {
	grants := []string{
		"GRANT SELECT ON `customer_db`.* TO `khulnasoft_retl`",
		"GRANT SELECT, INSERT, CREATE TABLE, DROP TABLE ON `_khulnasoft`.* TO `khulnasoft_retl`",
		"GRANT ALTER DELETE ON `_khulnasoft`.`sync_log` TO `khulnasoft_retl`",
	}
	head := []string{
		"CREATE USER `khulnasoft_retl` IDENTIFIED WITH sha256_password BY 'pw_Retl_123'",
		"CREATE DATABASE IF NOT EXISTS `_khulnasoft`",
		"CREATE DATABASE IF NOT EXISTS `customer_db`",
	}
	want := append(append([]string{}, head...), grants...)
	require.Equal(t, want, scopedUserStatements("khulnasoft_retl", "pw_Retl_123", "customer_db", "_khulnasoft", false),
		"the sync_log grant is part of the customer set, with or without the table")
	require.Equal(t, append(want, "CREATE TABLE IF NOT EXISTS `_khulnasoft`.`sync_log` (id UInt8) ENGINE = MergeTree ORDER BY id"),
		scopedUserStatements("khulnasoft_retl", "pw_Retl_123", "customer_db", "_khulnasoft", true))
}
