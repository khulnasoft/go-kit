package sqlbuilder_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/suite"

	"github.com/khulnasoft/go-kit/sqlbuilder"
)

type (
	dialectWrapperSuite struct {
		suite.Suite
	}
)

func (dws *dialectWrapperSuite) SetupSuite() {
	testDialect := sqlbuilder.DefaultDialectOptions()
	// override to some value to ensure correct dialect is set
	sqlbuilder.RegisterDialect("test", testDialect)
}

func (dws *dialectWrapperSuite) TearDownSuite() {
	sqlbuilder.DeregisterDialect("test")
}

func (dws *dialectWrapperSuite) TestFrom() {
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.From("table").WithDialect("test"), dw.From("table"))
}

func (dws *dialectWrapperSuite) TestSelect() {
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.Select("col").WithDialect("test"), dw.Select("col"))
}

func (dws *dialectWrapperSuite) TestInsert() {
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.Insert("table").WithDialect("test"), dw.Insert("table"))
}

func (dws *dialectWrapperSuite) TestDelete() {
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.Delete("table").WithDialect("test"), dw.Delete("table"))
}

func (dws *dialectWrapperSuite) TestTruncate() {
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.Truncate("table").WithDialect("test"), dw.Truncate("table"))
}

func (dws *dialectWrapperSuite) TestDB() {
	mDB, _, err := sqlmock.New()
	dws.Require().NoError(err)
	dw := sqlbuilder.Dialect("test")
	dws.Equal(sqlbuilder.New("test", mDB), dw.DB(mDB))
}

func TestDialectWrapper(t *testing.T) {
	suite.Run(t, new(dialectWrapperSuite))
}
