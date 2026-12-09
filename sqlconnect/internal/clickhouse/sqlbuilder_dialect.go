package clickhouse

import (
	"fmt"
	"strings"
	"time"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/exp"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/base"
)

func init() {
	sqlbuilder.RegisterDialect(DatabaseType, SqlbuilderDialectOptions())
}

// SqlbuilderDialectOptions returns the Sqlbuilder options of the ClickHouse dialect. Sqlbuilder
// writes identifier text between quote runes without escaping it, so the
// dialect validates every identifier node before rendering (see walkIdentifiers).
func SqlbuilderDialectOptions() *sqlgen.SQLDialectOptions {
	o := sqlgen.DefaultDialectOptions()
	o.QuoteIdentifiers = true
	o.QuoteRune = '`'
	o.UseEqForBooleanDataTypes = true
	o.StringQuote = '\''
	o.EscapedRunes = map[rune][]byte{
		'\'': []byte(`\'`),
		'\\': []byte(`\\`),
		'\n': []byte(`\n`),
		'\r': []byte(`\r`),
		0:    []byte(`\0`),
	}
	// Sqlbuilder renders time.Time in its package location, UTC by default.
	o.TimeFormat = time.RFC3339Nano
	// parseDateTime64BestEffort with scale 9 keeps nanoseconds.
	o.TimeFunctionLiteral = "parseDateTime64BestEffort(?, 9, 'UTC')"
	return o
}

// SqlbuilderExpressions renders TimestampAdd and DateAdd with dateAdd. The base
// dialect has already checked the unit and converted weeks to days.
func SqlbuilderExpressions() *base.Expressions {
	return &base.Expressions{
		TimestampAdd: func(timeValue any, interval int, unit string) sqlbuilder.Expression {
			return sqlbuilder.L(fmt.Sprintf("dateAdd(%s, %d, ?)", unit, interval), chTime(timeValue))
		},
		DateAdd: func(dateValue any, interval int, unit string) sqlbuilder.Expression {
			if isLiteral(dateValue, "CURRENT_DATE") {
				return sqlbuilder.L(fmt.Sprintf("dateAdd(%s, %d, today())", unit, interval))
			}
			return sqlbuilder.L(fmt.Sprintf("dateAdd(%s, %d, toDate(?))", unit, interval), chTime(dateValue))
		},
	}
}

// chTime maps the shared SQL time literals that callers of every dialect pass
// to their ClickHouse forms. CURRENT_TIMESTAMP is not a ClickHouse function.
func chTime(v any) any {
	l, ok := v.(exp.LiteralExpression)
	if !ok || len(l.Args()) != 0 {
		return v
	}
	s := strings.TrimSpace(l.Literal())
	switch {
	case strings.EqualFold(s, "CURRENT_TIMESTAMP"), strings.EqualFold(s, "NOW()"):
		return sqlbuilder.L("now64(9, 'UTC')")
	case strings.EqualFold(s, "CURRENT_DATE"):
		return sqlbuilder.L("today()")
	case strings.HasPrefix(s, "'"):
		return sqlbuilder.L("parseDateTime64BestEffort(" + s + ", 9, 'UTC')")
	}
	return v
}

func isLiteral(v any, want string) bool {
	l, ok := v.(exp.LiteralExpression)
	return ok && len(l.Args()) == 0 && strings.EqualFold(strings.TrimSpace(l.Literal()), want)
}
