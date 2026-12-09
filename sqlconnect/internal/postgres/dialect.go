package postgres

import (
	"encoding/json"

	"github.com/khulnasoft/go-kit/sqlconnect"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/base"
)

func init() {
	sqlconnect.RegisterDialectFactory(DatabaseType, func(_ json.RawMessage) (sqlconnect.Dialect, error) {
		return newDialect(), nil
	})
}

// newDialect creates a new postgres dialect
func newDialect() sqlconnect.Dialect {
	return base.Dialect{SqlbuilderDialect: base.NewSqlbuilderDialect(DatabaseType, SqlbuilderDialectOptions(), SqlbuilderExpressions())}
}
