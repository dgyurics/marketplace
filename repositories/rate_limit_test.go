package repositories

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/dgyurics/marketplace/types"
	"github.com/stretchr/testify/assert"
)

func TestRecordHit_FirstHit(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("first_hit")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		Limit:     5,
	}

	defer cleanupRateLimit(t, ip, path)

	err := repo.RecordHit(ctx, rl)
	assert.NoError(t, err, "Expected no error on first hit")
	assert.Equal(t, 1, rl.HitCount, "Expected hit count to be 1")
}

func TestRecordHit_MultipleHits(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("multiple_hits")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		Limit:     5,
	}

	defer cleanupRateLimit(t, ip, path)

	// Record multiple hits
	for i := 1; i <= 5; i++ {
		err := repo.RecordHit(ctx, rl)
		assert.NoError(t, err, "Expected no error on hit %d", i)
		assert.Equal(t, i, rl.HitCount, "Expected hit count to be %d", i)
	}
}

func TestGetHitCount_NoRecord(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("no_record")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
	}

	// Check hit count for non-existent record
	err := repo.GetHitCount(ctx, rl)
	assert.NoError(t, err, "Expected no error when record doesn't exist")
	assert.Equal(t, 0, rl.HitCount, "Expected hit count to be 0 when record doesn't exist")
}

func TestGetHitCount_WithinLimit(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("within_limit_check")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		Limit:     5,
	}

	defer cleanupRateLimit(t, ip, path)

	// Record some hits
	err := repo.RecordHit(ctx, rl)
	assert.NoError(t, err, "Expected no error recording hit")
	assert.Equal(t, 1, rl.HitCount, "Expected hit count to be 1")

	err = repo.RecordHit(ctx, rl)
	assert.NoError(t, err, "Expected no error recording second hit")
	assert.Equal(t, 2, rl.HitCount, "Expected hit count to be 2")

	// Check hit count
	err = repo.GetHitCount(ctx, rl)
	assert.NoError(t, err, "Expected no error getting hit count")
	assert.Equal(t, 2, rl.HitCount, "Expected hit count to be 2")
}

func TestGetHitCount_AtLimit(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("at_limit_check")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		Limit:     5,
	}

	defer cleanupRateLimit(t, ip, path)

	// Record hits up to 3
	for i := 0; i < 3; i++ {
		err := repo.RecordHit(ctx, rl)
		assert.NoError(t, err, "Expected no error recording hit %d", i+1)
		assert.Equal(t, i+1, rl.HitCount, "Expected hit count to be %d", i+1)
	}

	// Check hit count
	err := repo.GetHitCount(ctx, rl)
	assert.NoError(t, err, "Expected no error getting hit count")
	assert.Equal(t, 3, rl.HitCount, "Expected hit count to be 3")
}

func TestGetHitCount_ExceedLimit(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ctx := context.Background()

	ip := generateTestIP()
	path := generateTestEndpoint("exceed_limit_check")
	rl := &types.RateLimit{
		IPAddress: ip,
		Path:      path,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		Limit:     5,
	}

	defer cleanupRateLimit(t, ip, path)

	// Record 4 hits
	for i := 0; i < 4; i++ {
		err := repo.RecordHit(ctx, rl)
		assert.NoError(t, err, "Expected no error recording hit %d", i+1)
		assert.Equal(t, i+1, rl.HitCount, "Expected hit count to be %d", i+1)
	}

	// Check hit count
	err := repo.GetHitCount(ctx, rl)
	assert.NoError(t, err, "Expected no error getting hit count")
	assert.Equal(t, 4, rl.HitCount, "Expected hit count to be 4")
}

func TestRecordHit_ConcurrentLimit(t *testing.T) {
	repo := NewRateLimitRepository(dbPool)
	ip := generateTestIP()
	path := generateTestEndpoint("concurrent_limit")
	defer cleanupRateLimit(t, ip, path)

	const limit = 5
	const requests = 20
	expiry := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	start := make(chan struct{})
	results := make(chan int, requests)
	errs := make(chan error, requests)
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			rl := &types.RateLimit{IPAddress: ip, Path: path, Limit: limit, ExpiresAt: expiry}
			err := repo.RecordHit(context.Background(), rl)
			results <- rl.HitCount
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		assert.NoError(t, err)
	}
	allowed := 0
	for count := range results {
		if count <= limit {
			allowed++
		}
	}
	assert.Equal(t, limit, allowed)

	// Rejected hits must not extend the expiry or increment the stored count.
	rl := &types.RateLimit{IPAddress: ip, Path: path, Limit: limit, ExpiresAt: expiry.Add(time.Hour)}
	assert.NoError(t, repo.RecordHit(context.Background(), rl))
	assert.Equal(t, limit+1, rl.HitCount)
	var count int
	var storedExpiry time.Time
	err := dbPool.QueryRowContext(context.Background(),
		"SELECT hit_count, expires_at FROM rate_limits WHERE ip_address = $1 AND path = $2", ip, path,
	).Scan(&count, &storedExpiry)
	assert.NoError(t, err)
	assert.Equal(t, limit, count)
	assert.True(t, expiry.Equal(storedExpiry))
}

// Helper function to generate unique test IP addresses
func generateTestIP() string {
	return fmt.Sprintf("192.168.%d.%d",
		time.Now().UnixNano()%255+1,
		time.Now().UnixNano()%254+1)
}

// Helper function to generate unique test endpoints
func generateTestEndpoint(prefix string) string {
	return fmt.Sprintf("/test/%s/%d", prefix, time.Now().UnixNano())
}

// Helper function to clean up test data
func cleanupRateLimit(t *testing.T, ip, path string) {
	t.Helper()
	ctx := context.Background()

	// Parse IP to ensure it's valid for INET type
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		t.Logf("Warning: invalid IP address for cleanup: %s", ip)
		return
	}

	_, err := dbPool.ExecContext(ctx,
		"DELETE FROM rate_limits WHERE ip_address = $1 AND path = $2",
		ip, path)
	if err != nil {
		t.Logf("Warning: failed to cleanup rate limit record: %v", err)
	}
}
