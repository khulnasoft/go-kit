package trino

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
)

func TestExpressions(t *testing.T) {
	expressions := SqlbuilderExpressions()

	t.Run("TimestampAdd", func(t *testing.T) {
		t.Run("literal", func(t *testing.T) {
			require.Equal(t, "DATE_ADD('hour', 1, CURRENT_DATE)", toSQL(t, expressions.TimestampAdd(sqlbuilder.L("CURRENT_DATE"), 1, "hour")))
			require.Equal(t, "DATE_ADD('day', 1, TIMESTAMP '2020-01-01')", toSQL(t, expressions.TimestampAdd(sqlbuilder.L("'2020-01-01'"), 1, "day")))
		})

		t.Run("time", func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, "2020-01-01T00:00:00Z")
			require.NoError(t, err)
			require.Equal(t, "DATE_ADD('day', 1, from_iso8601_timestamp('2020-01-01T00:00:00Z'))", toSQL(t, expressions.TimestampAdd(now, 1, "day")))
		})
	})

	t.Run("DateAdd", func(t *testing.T) {
		t.Run("literal", func(t *testing.T) {
			require.Equal(t, "DATE_ADD('day', 1, DATE(CURRENT_DATE))", toSQL(t, expressions.DateAdd(sqlbuilder.L("CURRENT_DATE"), 1, "day")))
			require.Equal(t, "DATE_ADD('day', 1, DATE(TIMESTAMP '2020-01-01'))", toSQL(t, expressions.DateAdd(sqlbuilder.L("'2020-01-01'"), 1, "day")))
		})

		t.Run("time", func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, "2020-01-01T00:00:00Z")
			require.NoError(t, err)
			require.Equal(t, "DATE_ADD('day', 1, DATE(from_iso8601_timestamp('2020-01-01T00:00:00Z')))", toSQL(t, expressions.DateAdd(now, 1, "day")))
		})
	})
}

func toSQL(t *testing.T, expression any) string {
	esg := sqlgen.NewExpressionSQLGenerator(DatabaseType, SqlbuilderDialectOptions())
	sql, _, err := sqlgen.GenerateExpressionSQL(esg, false, expression)
	require.NoError(t, err)
	return sql
}
