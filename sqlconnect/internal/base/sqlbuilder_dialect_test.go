package base

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/dialect/sqlserver"
)

func TestQueryConditionInlastDefaultsToCurrentDate(t *testing.T) {
	opts := sqlserver.DialectOptions()
	opts.QuoteIdentifiers = false
	dialect := NewSqlbuilderDialect("test", opts, &Expressions{
		DateAdd: func(date any, _ int, _ string) sqlbuilder.Expression {
			return sqlbuilder.L("DATE_ADD(?)", date)
		},
	})

	expression, err := dialect.QueryCondition("created_at", "inlast", 1, "day")
	require.NoError(t, err)
	require.Equal(t, "(created_at >= DATE_ADD(CURRENT_DATE))", expression.String())
}
