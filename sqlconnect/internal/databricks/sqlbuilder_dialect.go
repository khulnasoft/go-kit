package databricks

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
			return sqlbuilder.L(fmt.Sprintf("DATEADD(%s, %d, ?)", strings.ToUpper(unit), interval), timeValue)
		},
		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("DATEADD(%s, %d, DATE(?))", strings.ToUpper(unit), interval), dateValue)
		},
	}
}
