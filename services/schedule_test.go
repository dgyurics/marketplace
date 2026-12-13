package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dgyurics/marketplace/types"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestScheduledJobRecordsOnlySuccess(t *testing.T) {
	env, err := godotenv.Read("../deploy/local/.env")
	if err != nil {
		t.Skip("local PostgreSQL configuration unavailable")
	}
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", env["POSTGRES_HOST"], env["POSTGRES_PORT"], env["POSTGRES_USER"], env["POSTGRES_PASSWORD"], env["POSTGRES_DB"], env["POSTGRES_SSLMODE"])
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TEMP TABLE job_schedules (job_name text PRIMARY KEY, last_run_at timestamp NOT NULL)`)
	require.NoError(t, err)

	s := &scheduleService{db: db}
	ctx := context.Background()
	calls := 0
	failure := func(context.Context) error { calls++; return errors.New("failed") }
	success := func(context.Context) error { calls++; return nil }
	name := types.StaleOrders

	s.runJob(ctx, name, time.Hour, failure)
	require.True(t, s.shouldRunJob(ctx, name, time.Hour))
	s.runJob(ctx, name, time.Hour, success)
	require.False(t, s.shouldRunJob(ctx, name, time.Hour))
	s.runJob(ctx, name, time.Hour, success)
	require.Equal(t, 2, calls)

	_, err = db.Exec(`UPDATE job_schedules SET last_run_at = NOW() - INTERVAL '2 hours'`)
	require.NoError(t, err)
	s.runJob(ctx, name, time.Hour, failure)
	require.True(t, s.shouldRunJob(ctx, name, time.Hour))
	s.runJob(ctx, name, time.Hour, success)
	require.False(t, s.shouldRunJob(ctx, name, time.Hour))
	require.Equal(t, 4, calls)
}
