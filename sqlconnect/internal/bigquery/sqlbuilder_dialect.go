package bigquery

import (
	"fmt"
	"strings"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/base"
)

func init() {
	sqlbuilder.RegisterDialect(DatabaseType, SqlbuilderDialectOptions())
}

func SqlbuilderDialectOptions() *sqlgen.SQLDialectOptions {
	o := sqlgen.DefaultDialectOptions()
	o.QuoteIdentifiers = false
	o.QuoteRune = '`'
	return o
}

func SqlbuilderExpressions() *base.Expressions {
	return &base.Expressions{
		TimestampAdd: func(timeValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("TIMESTAMP_ADD(?, INTERVAL %d %s)", interval, strings.ToUpper(unit)), timeValue)
		},

		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("DATE_ADD(DATE(?), INTERVAL %d %s)", interval, strings.ToUpper(unit)), dateValue)
		},
	}
}
