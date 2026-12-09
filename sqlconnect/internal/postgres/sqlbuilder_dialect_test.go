package postgres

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
			require.Equal(t, "(CURRENT_DATE::TIMESTAMP + INTERVAL '1 hour')", toSQL(t, expressions.TimestampAdd(sqlbuilder.L("CURRENT_DATE"), 1, "hour")))
			require.Equal(t, "('2020-01-01'::TIMESTAMP + INTERVAL '1 day')", toSQL(t, expressions.TimestampAdd(sqlbuilder.L("'2020-01-01'"), 1, "day")))
		})

		t.Run("time", func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, "2020-01-01T00:00:00Z")
			require.NoError(t, err)
			require.Equal(t, "('2020-01-01T00:00:00Z'::TIMESTAMP + INTERVAL '1 day')", toSQL(t, expressions.TimestampAdd(now, 1, "day")))
		})
	})

	t.Run("DateAdd", func(t *testing.T) {
		t.Run("literal", func(t *testing.T) {
			require.Equal(t, "(DATE(CURRENT_DATE) + INTERVAL '1 day')", toSQL(t, expressions.DateAdd(sqlbuilder.L("CURRENT_DATE"), 1, "day")))
			require.Equal(t, "(DATE('2020-01-01') + INTERVAL '1 day')", toSQL(t, expressions.DateAdd(sqlbuilder.L("'2020-01-01'"), 1, "day")))
		})

		t.Run("time", func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, "2020-01-01T00:00:00Z")
			require.NoError(t, err)
			require.Equal(t, "(DATE('2020-01-01T00:00:00Z') + INTERVAL '1 day')", toSQL(t, expressions.DateAdd(now, 1, "day")))
		})
	})
}

func toSQL(t *testing.T, expression any) string {
	esg := sqlgen.NewExpressionSQLGenerator(DatabaseType, SqlbuilderDialectOptions())
	sql, _, err := sqlgen.GenerateExpressionSQL(esg, false, expression)
	require.NoError(t, err)
	return sql
}
