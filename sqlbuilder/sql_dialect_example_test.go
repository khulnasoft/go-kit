package sqlbuilder_test

import (
	"fmt"

	"github.com/khulnasoft/go-kit/sqlbuilder"
)

func ExampleRegisterDialect() {
	opts := sqlbuilder.DefaultDialectOptions()
	opts.QuoteRune = '`'
	sqlbuilder.RegisterDialect("custom-dialect", opts)

	dialect := sqlbuilder.Dialect("custom-dialect")

	ds := dialect.From("test")

	sql, args, _ := ds.ToSQL()
	fmt.Println(sql, args)

	// Output:
	// SELECT * FROM `test` []
}
