package services

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestRemoveStaleUnverifiedUsers(t *testing.T) {
	env, err := godotenv.Read("../deploy/local/.env")
	if err != nil {
		t.Skip("local PostgreSQL configuration unavailable")
	}
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", env["POSTGRES_HOST"], env["POSTGRES_PORT"], env["POSTGRES_USER"], env["POSTGRES_PASSWORD"], env["POSTGRES_DB"], env["POSTGRES_SSLMODE"])
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TEMP TABLE users (id int PRIMARY KEY, role text, verified bool, password_hash text, updated_at timestamp);
		CREATE TEMP TABLE registration_codes (user_id int, expires_at timestamp);
		CREATE TEMP TABLE refresh_tokens (user_id int);
		CREATE TEMP TABLE orders (user_id int);
		CREATE TEMP TABLE offers (user_id int);
		INSERT INTO users VALUES
			(1, 'user', false, 'hash', NOW() - INTERVAL '8 days'),
			(2, 'user', false, 'hash', NOW() - INTERVAL '1 day'),
			(3, 'user', true, 'hash', NOW() - INTERVAL '8 days'),
			(4, 'user', false, NULL, NOW() - INTERVAL '8 days'),
			(5, 'member', false, 'hash', NOW() - INTERVAL '8 days'),
			(6, 'user', false, 'hash', NOW() - INTERVAL '8 days'),
			(7, 'user', false, 'hash', NOW() - INTERVAL '8 days'),
			(8, 'user', false, 'hash', NOW() - INTERVAL '8 days'),
			(9, 'user', false, 'hash', NOW() - INTERVAL '8 days'),
			(10, 'user', false, 'hash', NOW() - INTERVAL '8 days');
		INSERT INTO registration_codes VALUES (6, NOW() + INTERVAL '1 day'), (10, NOW() - INTERVAL '1 day');
		INSERT INTO refresh_tokens VALUES (7);
		INSERT INTO orders VALUES (8);
		INSERT INTO offers VALUES (9)`)
	require.NoError(t, err)

	(&scheduleService{db: db}).removeStaleUnverifiedUsers(context.Background())
	rows, err := db.Query(`SELECT id FROM users ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		require.NoError(t, rows.Scan(&id))
		ids = append(ids, id)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []int{2, 3, 4, 5, 6, 7, 8, 9}, ids)
}
