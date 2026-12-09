package base

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/exp"
	"github.com/khulnasoft/go-kit/sqlbuilder/sqlgen"
	"github.com/khulnasoft/go-kit/sqlconnect"
	"github.com/khulnasoft/go-kit/sqlconnect/op"
)

func NewSqlbuilderDialect(dialect string, o *sqlgen.SQLDialectOptions, expressions *Expressions) *SqlbuilderDialect {
	return &SqlbuilderDialect{
		esg:         sqlgen.NewExpressionSQLGenerator(dialect, o),
		expressions: expressions,
	}
}

type SqlbuilderDialect struct {
	esg         sqlgen.ExpressionSQLGenerator
	expressions *Expressions
}

type Expressions struct {
	TimestampAdd func(time any, interval int, unit string) sqlbuilder.Expression
	DateAdd      func(date any, interval int, unit string) sqlbuilder.Expression
	CurrentDate  string
}

func (gq *SqlbuilderDialect) QueryCondition(identifier, operator string, args ...any) (sqlconnect.Expression, error) {
	args = lo.Map(args, func(a any, _ int) any {
		if s, ok := a.(sqlconnect.Expression); ok { // unwrap sqlconnect.Expression
			return s.SqlbuilderExpression()
		}
		return a
	})
	var sqlbuilderExpression sqlbuilder.Expression
	switch op.Operator(strings.ToLower(operator)) {
	case op.Eq:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Eq(args[0])
	case op.Neq:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Neq(args[0])
	case op.In:
		if len(args) == 0 {
			return nil, fmt.Errorf("%s operator requires at least one argument", operator)
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).In(args...)
	case op.Nin:
		if len(args) == 0 {
			return nil, fmt.Errorf("%s operator requires at least one argument", operator)
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).NotIn(args...)
	case op.Like:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Like(args[0])
	case op.NLike:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).NotLike(args[0])
	case op.Nnull:
		if len(args) != 0 {
			return nil, fmt.Errorf("%s operator requires no arguments, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).IsNotNull()
	case op.Null:
		if len(args) != 0 {
			return nil, fmt.Errorf("%s operator requires no arguments, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).IsNull()
	case op.Gt:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Gt(args[0])
	case op.Gte:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Gte(args[0])
	case op.Lt:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Lt(args[0])
	case op.Lte:
		if len(args) != 1 {
			return nil, fmt.Errorf("%s operator requires exactly one argument, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Lte(args[0])
	case op.Btw:
		if len(args) != 2 {
			return nil, fmt.Errorf("%s operator requires exactly two arguments, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Between(exp.NewRangeVal(args[0], args[1]))
	case op.Nbtw:
		if len(args) != 2 {
			return nil, fmt.Errorf("%s operator requires exactly two arguments, got %d", operator, len(args))
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).NotBetween(exp.NewRangeVal(args[0], args[1]))
	case op.Inlast:
		if len(args) != 2 {
			return nil, fmt.Errorf("%s operator requires exactly two arguments, got %d", operator, len(args))
		}
		var (
			interval int
			unit     string
			ok       bool
		)
		if interval, ok = args[0].(int); !ok {
			return nil, fmt.Errorf("nbfinterval operator requires first argument to be an integer")
		}
		if unit, ok = args[1].(string); !ok {
			return nil, fmt.Errorf("nbfinterval operator requires second argument to be a string")
		}
		currentDate := gq.expressions.CurrentDate
		if currentDate == "" {
			currentDate = "CURRENT_DATE"
		}
		dateAddExpr, err := gq.DateAdd(currentDate, -interval, unit)
		if err != nil {
			return nil, err
		}
		sqlbuilderExpression = sqlbuilder.C(identifier).Gte(dateAddExpr.SqlbuilderExpression())
	default:
		return nil, fmt.Errorf("unsupported operator: %s", operator)
	}
	return gq.ParseSqlbuilderExpression(sqlbuilderExpression)
}

func (gq *SqlbuilderDialect) ParseSqlbuilderExpression(sqlbuilderExpression sqlconnect.SqlbuilderExpression) (sqlconnect.Expression, error) {
	sql, _, err := sqlgen.GenerateExpressionSQL(gq.esg, false, sqlbuilderExpression)
	if err != nil {
		return nil, err
	}
	return &expression{Expression: sqlbuilderExpression, sql: sql}, nil
}

func (gq *SqlbuilderDialect) Expressions() sqlconnect.Expressions {
	return gq
}

func (gq *SqlbuilderDialect) TimestampAdd(timeValue any, interval int, unit string) (sqlconnect.Expression, error) {
	switch unit {
	case "second", "minute", "hour", "day", "month", "year":
	case "week":
		unit = "day"
		interval *= 7
	default:
		return nil, fmt.Errorf("unsupported unit: %s", unit)
	}

	var v any
	switch timeValue := timeValue.(type) {
	case string:
		v = sqlbuilder.L(timeValue)
	default:
		v = timeValue
	}

	sqlbuilderExpression := gq.expressions.TimestampAdd(v, interval, unit)
	sql, _, err := sqlgen.GenerateExpressionSQL(gq.esg, false, sqlbuilderExpression)
	return &expression{Expression: sqlbuilderExpression, sql: sql}, err
}

func (gq *SqlbuilderDialect) DateAdd(timeValue any, interval int, unit string) (sqlconnect.Expression, error) {
	switch unit {
	case "day", "month", "year":
	case "week":
		unit = "day"
		interval *= 7
	default:
		return nil, fmt.Errorf("unsupported unit: %s", unit)
	}

	var v any
	switch timeValue := timeValue.(type) {
	case string:
		v = sqlbuilder.L(timeValue)
	default:
		v = timeValue
	}

	sqlbuilderExpression := gq.expressions.DateAdd(v, interval, unit)
	sql, _, err := sqlgen.GenerateExpressionSQL(gq.esg, false, sqlbuilderExpression)
	return &expression{Expression: sqlbuilderExpression, sql: sql}, err
}

func (gq *SqlbuilderDialect) Literal(sql string, args ...any) (sqlconnect.Expression, error) {
	sqlbuilderExpression := sqlbuilder.L(sql, args...)
	sql, _, err := sqlgen.GenerateExpressionSQL(gq.esg, false, sqlbuilderExpression)
	return &expression{Expression: sqlbuilderExpression, sql: sql}, err
}

type expression struct {
	sqlbuilder.Expression
	sql string
}

func (e *expression) SqlbuilderExpression() sqlbuilder.Expression {
	return e.Expression
}

func (e *expression) String() string {
	return e.sql
}
