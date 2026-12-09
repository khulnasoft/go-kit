package postgres

import (
	"github.com/khulnasoft/go-kit/sqlbuilder"
)

func DialectOptions() *sqlbuilder.SQLDialectOptions {
	do := sqlbuilder.DefaultDialectOptions()
	do.PlaceHolderFragment = []byte("$")
	do.IncludePlaceholderNum = true
	return do
}

func init() {
	sqlbuilder.RegisterDialect("postgres", DialectOptions())
}
