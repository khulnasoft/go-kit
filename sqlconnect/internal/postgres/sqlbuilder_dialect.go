package postgres

import (
	"fmt"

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
	o.QuoteRune = '"'
	o.PlaceHolderFragment = []byte("$")
	o.IncludePlaceholderNum = true
	return o
}

func SqlbuilderExpressions() *base.Expressions {
	return &base.Expressions{
		TimestampAdd: func(timeValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("(?::TIMESTAMP + INTERVAL '%d %s')", interval, unit), timeValue)
		},
		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("(DATE(?) + INTERVAL '%d %s')", interval, unit), dateValue)
		},
	}
}
