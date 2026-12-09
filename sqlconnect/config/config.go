package config

import (
	"github.com/khulnasoft/go-kit/sqlconnect/internal/bigquery"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/clickhouse"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/databricks"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/fabric"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/maxcompute"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/mysql"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/postgres"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/redshift"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/snowflake"
	"github.com/khulnasoft/go-kit/sqlconnect/internal/trino"
)

type (
	BigQuery     = bigquery.Config
	ClickHouse   = clickhouse.Config
	Databricks   = databricks.Config
	Fabric       = fabric.Config
	MaxCompute   = maxcompute.Config
	Mysql        = mysql.Config
	Postgres     = postgres.Config
	Redshift     = redshift.PostgresConfig
	RedshiftData = redshift.Config
	Snowflake    = snowflake.Config
	Trino        = trino.Config
)
