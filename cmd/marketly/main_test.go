package main

import (
	"context"
	"testing"

	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
	"golang.org/x/crypto/bcrypt"
)

type adminTestRepository struct {
	admins  []types.User
	created *types.User
}

func (r *adminTestRepository) GetAllAdmins(context.Context) ([]types.User, error) {
	return r.admins, nil
}

func (r *adminTestRepository) CreateUser(_ context.Context, user *types.User) error {
	r.created = user
	return nil
}

func TestCreateInitialAdmin(t *testing.T) {
	utilities.InitIDGenerator(0)
	t.Run("production creates a verified admin with a hashed password", func(t *testing.T) {
		t.Setenv("INITIAL_ADMIN_EMAIL", "owner@example.com")
		t.Setenv("INITIAL_ADMIN_PASSWORD", "a-secure-password")
		repo := &adminTestRepository{}
		if err := createInitialAdmin(context.Background(), repo, types.Production); err != nil {
			t.Fatal(err)
		}
		if repo.created == nil || repo.created.Role != types.RoleAdmin || !repo.created.Verified || *repo.created.Email != "owner@example.com" {
			t.Fatalf("unexpected administrator: %+v", repo.created)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*repo.created.PasswordHash), []byte("a-secure-password")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("existing admin is left unchanged", func(t *testing.T) {
		t.Setenv("INITIAL_ADMIN_EMAIL", "")
		t.Setenv("INITIAL_ADMIN_PASSWORD", "")
		repo := &adminTestRepository{admins: []types.User{{Role: types.RoleAdmin}}}
		if err := createInitialAdmin(context.Background(), repo, types.Production); err != nil || repo.created != nil {
			t.Fatalf("existing administrator changed: %v", err)
		}
	})
	t.Run("production rejects missing or weak credentials", func(t *testing.T) {
		for _, tc := range []struct{ email, password string }{{"", "strong-password"}, {"owner@example.com", "admin"}} {
			t.Setenv("INITIAL_ADMIN_EMAIL", tc.email)
			t.Setenv("INITIAL_ADMIN_PASSWORD", tc.password)
			repo := &adminTestRepository{}
			if err := createInitialAdmin(context.Background(), repo, types.Production); err == nil || repo.created != nil {
				t.Fatal("expected invalid credentials to be rejected")
			}
		}
	})
}
