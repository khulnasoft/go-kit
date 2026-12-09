package sqlbuilder_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/khulnasoft/go-kit/sqlbuilder"
	"github.com/khulnasoft/go-kit/sqlbuilder/exp"
)

type (
	sqlbuilderExpressionsSuite struct {
		suite.Suite
	}
)

func (ges *sqlbuilderExpressionsSuite) TestCast() {
	ges.Equal(exp.NewCastExpression(sqlbuilder.C("test"), "string"), sqlbuilder.Cast(sqlbuilder.C("test"), "string"))
}

func (ges *sqlbuilderExpressionsSuite) TestDoNothing() {
	ges.Equal(exp.NewDoNothingConflictExpression(), sqlbuilder.DoNothing())
}

func (ges *sqlbuilderExpressionsSuite) TestDoUpdate() {
	ges.Equal(exp.NewDoUpdateConflictExpression("test", sqlbuilder.Record{"a": "b"}), sqlbuilder.DoUpdate("test", sqlbuilder.Record{"a": "b"}))
}

func (ges *sqlbuilderExpressionsSuite) TestOr() {
	e1 := sqlbuilder.C("a").Eq("b")
	e2 := sqlbuilder.C("b").Eq(2)
	ges.Equal(exp.NewExpressionList(exp.OrType, e1, e2), sqlbuilder.Or(e1, e2))
}

func (ges *sqlbuilderExpressionsSuite) TestAnd() {
	e1 := sqlbuilder.C("a").Eq("b")
	e2 := sqlbuilder.C("b").Eq(2)
	ges.Equal(exp.NewExpressionList(exp.AndType, e1, e2), sqlbuilder.And(e1, e2))
}

func (ges *sqlbuilderExpressionsSuite) TestFunc() {
	ges.Equal(exp.NewSQLFunctionExpression("count", sqlbuilder.L("*")), sqlbuilder.Func("count", sqlbuilder.L("*")))
}

func (ges *sqlbuilderExpressionsSuite) TestDISTINCT() {
	ges.Equal(exp.NewSQLFunctionExpression("DISTINCT", sqlbuilder.I("col")), sqlbuilder.DISTINCT("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestCOUNT() {
	ges.Equal(exp.NewSQLFunctionExpression("COUNT", sqlbuilder.I("col")), sqlbuilder.COUNT("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestMIN() {
	ges.Equal(exp.NewSQLFunctionExpression("MIN", sqlbuilder.I("col")), sqlbuilder.MIN("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestMAX() {
	ges.Equal(exp.NewSQLFunctionExpression("MAX", sqlbuilder.I("col")), sqlbuilder.MAX("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestAVG() {
	ges.Equal(exp.NewSQLFunctionExpression("AVG", sqlbuilder.I("col")), sqlbuilder.AVG("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestFIRST() {
	ges.Equal(exp.NewSQLFunctionExpression("FIRST", sqlbuilder.I("col")), sqlbuilder.FIRST("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestLAST() {
	ges.Equal(exp.NewSQLFunctionExpression("LAST", sqlbuilder.I("col")), sqlbuilder.LAST("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestSUM() {
	ges.Equal(exp.NewSQLFunctionExpression("SUM", sqlbuilder.I("col")), sqlbuilder.SUM("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestCOALESCE() {
	ges.Equal(exp.NewSQLFunctionExpression("COALESCE", sqlbuilder.I("col"), nil), sqlbuilder.COALESCE(sqlbuilder.I("col"), nil))
}

func (ges *sqlbuilderExpressionsSuite) TestROW_NUMBER() {
	ges.Equal(exp.NewSQLFunctionExpression("ROW_NUMBER"), sqlbuilder.ROW_NUMBER())
}

func (ges *sqlbuilderExpressionsSuite) TestRANK() {
	ges.Equal(exp.NewSQLFunctionExpression("RANK"), sqlbuilder.RANK())
}

func (ges *sqlbuilderExpressionsSuite) TestDENSE_RANK() {
	ges.Equal(exp.NewSQLFunctionExpression("DENSE_RANK"), sqlbuilder.DENSE_RANK())
}

func (ges *sqlbuilderExpressionsSuite) TestPERCENT_RANK() {
	ges.Equal(exp.NewSQLFunctionExpression("PERCENT_RANK"), sqlbuilder.PERCENT_RANK())
}

func (ges *sqlbuilderExpressionsSuite) TestCUME_DIST() {
	ges.Equal(exp.NewSQLFunctionExpression("CUME_DIST"), sqlbuilder.CUME_DIST())
}

func (ges *sqlbuilderExpressionsSuite) TestNTILE() {
	ges.Equal(exp.NewSQLFunctionExpression("NTILE", 1), sqlbuilder.NTILE(1))
}

func (ges *sqlbuilderExpressionsSuite) TestFIRST_VALUE() {
	ges.Equal(exp.NewSQLFunctionExpression("FIRST_VALUE", sqlbuilder.I("col")), sqlbuilder.FIRST_VALUE("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestLAST_VALUE() {
	ges.Equal(exp.NewSQLFunctionExpression("LAST_VALUE", sqlbuilder.I("col")), sqlbuilder.LAST_VALUE("col"))
}

func (ges *sqlbuilderExpressionsSuite) TestNTH_VALUE() {
	ges.Equal(exp.NewSQLFunctionExpression("NTH_VALUE", sqlbuilder.I("col"), 1), sqlbuilder.NTH_VALUE("col", 1))
	ges.Equal(exp.NewSQLFunctionExpression("NTH_VALUE", sqlbuilder.I("col"), 1), sqlbuilder.NTH_VALUE(sqlbuilder.C("col"), 1))
}

func (ges *sqlbuilderExpressionsSuite) TestI() {
	ges.Equal(exp.NewIdentifierExpression("s", "t", "c"), sqlbuilder.I("s.t.c"))
}

func (ges *sqlbuilderExpressionsSuite) TestC() {
	ges.Equal(exp.NewIdentifierExpression("", "", "c"), sqlbuilder.C("c"))
}

func (ges *sqlbuilderExpressionsSuite) TestS() {
	ges.Equal(exp.NewIdentifierExpression("s", "", ""), sqlbuilder.S("s"))
}

func (ges *sqlbuilderExpressionsSuite) TestT() {
	ges.Equal(exp.NewIdentifierExpression("", "t", ""), sqlbuilder.T("t"))
}

func (ges *sqlbuilderExpressionsSuite) TestW() {
	ges.Equal(exp.NewWindowExpression(nil, nil, nil, nil), sqlbuilder.W())
	ges.Equal(exp.NewWindowExpression(sqlbuilder.I("a"), nil, nil, nil), sqlbuilder.W("a"))
	ges.Equal(exp.NewWindowExpression(sqlbuilder.I("a"), sqlbuilder.I("b"), nil, nil), sqlbuilder.W("a", "b"))
	ges.Equal(exp.NewWindowExpression(sqlbuilder.I("a"), sqlbuilder.I("b"), nil, nil), sqlbuilder.W("a", "b", "c"))
}

func (ges *sqlbuilderExpressionsSuite) TestOn() {
	ges.Equal(exp.NewJoinOnCondition(sqlbuilder.Ex{"a": "b"}), sqlbuilder.On(sqlbuilder.Ex{"a": "b"}))
}

func (ges *sqlbuilderExpressionsSuite) TestUsing() {
	ges.Equal(exp.NewJoinUsingCondition("a", "b"), sqlbuilder.Using("a", "b"))
}

func (ges *sqlbuilderExpressionsSuite) TestL() {
	ges.Equal(exp.NewLiteralExpression("? + ?", 1, 2), sqlbuilder.L("? + ?", 1, 2))
}

func (ges *sqlbuilderExpressionsSuite) TestLiteral() {
	ges.Equal(exp.NewLiteralExpression("? + ?", 1, 2), sqlbuilder.Literal("? + ?", 1, 2))
}

func (ges *sqlbuilderExpressionsSuite) TestV() {
	ges.Equal(exp.NewLiteralExpression("?", "a"), sqlbuilder.V("a"))
}

func (ges *sqlbuilderExpressionsSuite) TestRange() {
	ges.Equal(exp.NewRangeVal("a", "b"), sqlbuilder.Range("a", "b"))
}

func (ges *sqlbuilderExpressionsSuite) TestStar() {
	ges.Equal(exp.NewLiteralExpression("*"), sqlbuilder.Star())
}

func (ges *sqlbuilderExpressionsSuite) TestDefault() {
	ges.Equal(exp.Default(), sqlbuilder.Default())
}

func (ges *sqlbuilderExpressionsSuite) TestLateral() {
	ds := sqlbuilder.From("test")
	ges.Equal(exp.NewLateralExpression(ds), sqlbuilder.Lateral(ds))
}

func (ges *sqlbuilderExpressionsSuite) TestAny() {
	ds := sqlbuilder.From("test").Select("id")
	ges.Equal(exp.NewSQLFunctionExpression("ANY ", ds), sqlbuilder.Any(ds))
}

func (ges *sqlbuilderExpressionsSuite) TestAll() {
	ds := sqlbuilder.From("test").Select("id")
	ges.Equal(exp.NewSQLFunctionExpression("ALL ", ds), sqlbuilder.All(ds))
}

func TestSqlbuilderExpressions(t *testing.T) {
	suite.Run(t, new(sqlbuilderExpressionsSuite))
}
