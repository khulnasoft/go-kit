package bigquery_test

import (
	"os"
	"strings"
	"testing"

	"github.com/khulnasoft/go-kit/sqlconnect/internal/bigquery"
	integrationtest "github.com/khulnasoft/go-kit/sqlconnect/internal/integration_test"
)

func TestBigqueryDB(t *testing.T) {
	configJSON, ok := os.LookupEnv("BIGQUERY_TEST_ENVIRONMENT_CREDENTIALS")

	if !ok {
		if os.Getenv("FORCE_RUN_INTEGRATION_TESTS") == "true" {
			t.Fatal("BIGQUERY_TEST_ENVIRONMENT_CREDENTIALS environment variable not set")
		}
		t.Skip("skipping bigquery integration test due to lack of a test environment")
	}
	integrationtest.TestDatabaseScenarios(
		t,
		bigquery.DatabaseType,
		[]byte(configJSON),
		strings.ToLower,
		integrationtest.Options{
			LegacySupport:                  true,
			SpecialCharactersInQuotedTable: "-",
		},
	)
}
