package services

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/dgyurics/marketplace/types"
)

type scheduleService struct {
	db      *sql.DB
	payment PaymentService
}

// ScheduleService is responsible for running tasks at intervals
type ScheduleService interface {
	Start(ctx context.Context)
}

func NewScheduleService(db *sql.DB, payment PaymentService) ScheduleService {
	return &scheduleService{
		db:      db,
		payment: payment,
	}
}

// Start starts the scheduling service.
// Pass it root context to allow for clean shutdown.
func (s *scheduleService) Start(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	jobs := []struct {
		name     types.Job
		interval time.Duration
		run      func(context.Context) error
	}{
		{types.StaleOrders, 15 * time.Minute, s.removeStaleOrders},
		{types.StaleRequestedOrders, 24 * time.Hour, s.removeStaleRequestedOrders},
		{types.StaleAddresses, 24 * time.Hour, s.removeStaleAddresses},
		{types.StaleGuestUsers, 24 * time.Hour, s.removeStaleGuestUsers},
		{types.StaleUnverifiedUsers, 24 * time.Hour, s.removeStaleUnverifiedUsers},
		{types.ExpiredRateLimits, 10 * time.Minute, s.removeStaleRateLimits},
		{types.StaleCartItems, 10 * time.Minute, s.removeStaleCartItems},
		{types.ExpiredRefreshTokens, 24 * time.Hour, s.removeExpiredRefreshTokens},
		{types.ExpiredPasswordResets, 24 * time.Hour, s.removeExpiredPasswordResets},
		{types.ExpiredRegistrationCodes, 24 * time.Hour, s.removeExpiredRegistrationCodes},
	}

	slog.Info("Scheduling service started")
	for {
		select {
		case <-ctx.Done():
			slog.Info("Scheduling service stopped")
			return
		case <-ticker.C:
			for _, job := range jobs {
				s.runJob(ctx, job.name, job.interval, job.run)
			}
		}
	}
}

func (s *scheduleService) runJob(ctx context.Context, name types.Job, interval time.Duration, run func(context.Context) error) {
	if !s.shouldRunJob(ctx, name, interval) {
		return
	}
	jobCtx := ctx
	if name != types.StaleOrders {
		var cancel context.CancelFunc
		jobCtx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}
	err := run(jobCtx)
	if err != nil {
		slog.ErrorContext(ctx, "Scheduled job failed", "job", name, "error", err)
		return
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO job_schedules (job_name, last_run_at) VALUES ($1, NOW())
		ON CONFLICT (job_name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at`, name); err != nil {
		slog.ErrorContext(ctx, "Failed to record scheduled job", "job", name, "error", err)
	}
}

// Users have 15 minutes to fill out payment information upon reaching the payments page
func (s *scheduleService) removeStaleOrders(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM orders WHERE updated_at < NOW() - INTERVAL '15 minutes' AND (status = 'draft' OR (status = 'pending' AND payment_method = 'stripe'))`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var jobErr error
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		orderCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := s.cancelStaleOrder(orderCtx, id)
		cancel()
		if err != nil {
			slog.ErrorContext(ctx, "Could not cancel stale order; inventory remains reserved", "order_id", id, "error", err)
			jobErr = err
		}
	}
	return jobErr
}

func (s *scheduleService) cancelStaleOrder(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var reference sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT status, payment_reference FROM orders WHERE id = $1 AND updated_at < NOW() - INTERVAL '15 minutes' AND (status = 'draft' OR (status = 'pending' AND payment_method = 'stripe')) FOR UPDATE`, id).Scan(&status, &reference)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.cancelExpiredPayment(ctx, status, reference); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE orders
		SET status = 'canceled', updated_at = NOW()
		WHERE id = $1`, id)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE products
		SET inventory = inventory + oi.quantity, updated_at = NOW()
		FROM order_items oi
		WHERE products.id = oi.product_id AND oi.order_id = $1`, id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *scheduleService) cancelExpiredPayment(ctx context.Context, status string, reference sql.NullString) error {
	if status != "pending" {
		return nil
	}
	if !reference.Valid || reference.String == "" {
		return fmt.Errorf("payment reference missing; manual reconciliation required")
	}
	return s.payment.CancelPaymentIntent(ctx, reference.String)

}

// Requested orders expire after seven days without an update. Their stock is already released.
func (s *scheduleService) removeStaleRequestedOrders(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE orders
		SET status = 'canceled', updated_at = NOW()
		WHERE status = 'requested' AND updated_at < NOW() - INTERVAL '7 days'`)
	return err
}

func (s *scheduleService) removeStaleAddresses(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM addresses a
		WHERE a.updated_at < NOW() - INTERVAL '1 day'
		AND NOT EXISTS (SELECT 1 FROM orders o WHERE o.address_id = a.id)`)
	return err
}

// Remove inactive guests without orders or offers. Other user-owned rows cascade.
func (s *scheduleService) removeStaleGuestUsers(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM users u
		WHERE u.role = 'guest'
		AND u.created_at < NOW() - INTERVAL '7 days'
		AND NOT EXISTS (
			SELECT 1 FROM refresh_tokens rt
			WHERE rt.user_id = u.id
			AND rt.last_used >= NOW() - INTERVAL '7 days'
		)
		AND NOT EXISTS (SELECT 1 FROM orders o WHERE o.user_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM offers o WHERE o.user_id = u.id)`)
	return err
}

// Remove abandoned signups while preserving admin-created accounts and active codes.
func (s *scheduleService) removeStaleUnverifiedUsers(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM users u
		WHERE u.role = 'user' AND NOT u.verified AND u.password_hash IS NOT NULL
		AND u.updated_at < NOW() - INTERVAL '7 days'
		AND NOT EXISTS (SELECT 1 FROM registration_codes rc WHERE rc.user_id = u.id AND rc.expires_at > NOW())`)
	return err
}

func (s *scheduleService) removeStaleRateLimits(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
        DELETE FROM rate_limits 
        WHERE expires_at < NOW()`)
	return err
}

func (s *scheduleService) removeStaleCartItems(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM cart_items
		WHERE updated_at < NOW() - INTERVAL '30 days'`)
	return err
}

func (s *scheduleService) removeExpiredRegistrationCodes(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM registration_codes
		WHERE expires_at < NOW()`)
	return err
}

func (s *scheduleService) removeExpiredRefreshTokens(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
        DELETE FROM refresh_tokens 
        WHERE expires_at < NOW() - INTERVAL '1 month'`)
	return err
}

func (s *scheduleService) removeExpiredPasswordResets(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
        DELETE FROM password_reset_codes 
        WHERE expires_at < NOW() - INTERVAL '1 month'`)
	return err
}

// shouldRunJob checks if enough time has passed since the last successful run.
func (s *scheduleService) shouldRunJob(ctx context.Context, job types.Job, interval time.Duration) bool {
	var lastRun sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT last_run_at FROM job_schedules WHERE job_name = $1`, job).Scan(&lastRun)
	if err == sql.ErrNoRows {
		return true
	}
	if err != nil {
		slog.ErrorContext(ctx, "Failed to query job schedule", "job", job, "error", err)
		return false
	}
	return !lastRun.Valid || time.Since(lastRun.Time) >= interval
}
