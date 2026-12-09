package fabric

import (
	"fmt"
	"strings"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/dialect/sqlserver"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/base"
)

func init() {
	sqlbuilder.RegisterDialect(DatabaseType, SqlbuilderDialectOptions())
}

func SqlbuilderDialectOptions() *sqlgen.SQLDialectOptions {
	opts := sqlserver.DialectOptions()
	// Identifier quoting is applied by callers. Keeping generated column references
	// unquoted preserves the established QueryCondition contract.
	opts.QuoteIdentifiers = false
	// SQL Server/Fabric string literals escape apostrophes by doubling them;
	// backslash escapes inherited from sqlbuilder's SQL Server dialect are not valid T-SQL.
	opts.EscapedRunes = map[rune][]byte{'\'': []byte("''")}
	opts.TimeFormat = "2006-01-02 15:04:05.999999"
	opts.BooleanDataTypeSupported = true
	opts.UseEqForBooleanDataTypes = true
	return opts
}

func SqlbuilderExpressions() *base.Expressions {
	return &base.Expressions{
		CurrentDate: "CAST(CURRENT_TIMESTAMP AS DATE)",
		TimestampAdd: func(timeValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("DATEADD(%s, %d, ?)", strings.ToUpper(unit), interval), timeValue)
		},
		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("DATEADD(%s, %d, CAST(? AS DATE))", strings.ToUpper(unit), interval), dateValue)
		},
	}
}
