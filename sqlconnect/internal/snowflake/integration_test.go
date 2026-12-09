package snowflake_test

import (
	"os"
	"strings"
	"testing"

	integrationtest "github.com/khulnasoft/go-kit/sqlconnect/internal/integration_test"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/snowflake"
)

func TestSnowflakeDB(t *testing.T) {
	configJSON, ok := os.LookupEnv("SNOWFLAKE_TEST_ENVIRONMENT_CREDENTIALS")
	if !ok {
		if os.Getenv("FORCE_RUN_INTEGRATION_TESTS") == "true" {
			t.Fatal("SNOWFLAKE_TEST_ENVIRONMENT_CREDENTIALS environment variable not set")
		}
		t.Skip("skipping snowflake integration test due to lack of a test environment")
	}

	integrationtest.TestDatabaseScenarios(
		t,
		snowflake.DatabaseType,
		[]byte(configJSON),
		strings.ToUpper,
		integrationtest.Options{
			LegacySupport: true,
		},
	)
}
