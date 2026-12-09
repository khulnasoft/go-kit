package trino

import (
	"fmt"
	"strings"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/exp"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/base"
)

func init() {
	sqlbuilder.RegisterDialect(DatabaseType, SqlbuilderDialectOptions())
}

func SqlbuilderDialectOptions() *sqlgen.SQLDialectOptions {
	o := sqlgen.DefaultDialectOptions()
	o.QuoteIdentifiers = false
	o.UseEqForBooleanDataTypes = true
	o.QuoteRune = '"'
	o.TimeFunctionLiteral = "from_iso8601_timestamp(?)"
	return o
}

func SqlbuilderExpressions() *base.Expressions {
	return &base.Expressions{
		TimestampAdd: func(timeValue any, interval int, unit string) sqlbuilder.Expression {
			switch tt := timeValue.(type) {
			case exp.LiteralExpression:
				if strings.HasPrefix(tt.Literal(), "'") && strings.HasSuffix(tt.Literal(), "'") {
					timeValue = sqlbuilder.L(fmt.Sprintf("TIMESTAMP %s", tt.Literal()), tt.Args()...)
				}
			}
			return sqlbuilder.L(fmt.Sprintf("DATE_ADD('%s', %d, ?)", unit, interval), timeValue)
		},
		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			switch dd := dateValue.(type) {
			case exp.LiteralExpression:
				if strings.HasPrefix(dd.Literal(), "'") && strings.HasSuffix(dd.Literal(), "'") {
					dateValue = sqlbuilder.L(fmt.Sprintf("TIMESTAMP %s", dd.Literal()), dd.Args()...)
				}
			}
			return sqlbuilder.L(fmt.Sprintf("DATE_ADD('%s', %d, DATE(?))", unit, interval), dateValue)
		},
	}
}
