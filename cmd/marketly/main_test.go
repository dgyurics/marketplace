package main

import (
	"context"
	"testing"

	"github.com/dgyurics/marketly/services"
	"github.com/dgyurics/marketly/types"
)

type adminTestUserService struct {
	services.UserService
	admins  []types.User
	created *types.User
}

func (s *adminTestUserService) GetAllAdmins(context.Context) ([]types.User, error) {
	return s.admins, nil
}

func (s *adminTestUserService) CreateUser(_ context.Context, user *types.User) error {
	s.created = user
	return nil
}

func TestCreateInitialAdmin(t *testing.T) {
	t.Run("production creates a verified admin using configured credentials", func(t *testing.T) {
		service := &adminTestUserService{}
		email, password := "owner@example.com", "a-secure-password"
		if err := createInitialAdmin(context.Background(), service, email, password, types.Production); err != nil {
			t.Fatal(err)
		}
		if service.created == nil || service.created.Role != types.RoleAdmin || !service.created.Verified || *service.created.Email != email || *service.created.Password != password {
			t.Fatalf("unexpected administrator: %+v", service.created)
		}
	})
	t.Run("existing admin is left unchanged", func(t *testing.T) {
		service := &adminTestUserService{admins: []types.User{{Role: types.RoleAdmin}}}
		if err := createInitialAdmin(context.Background(), service, "", "", types.Production); err != nil || service.created != nil {
			t.Fatalf("existing administrator changed: %v", err)
		}
	})
	t.Run("production rejects missing or weak credentials", func(t *testing.T) {
		for _, tc := range []struct{ email, password string }{{"", "strong-password"}, {"owner@example.com", "admin"}} {
			service := &adminTestUserService{}
			if err := createInitialAdmin(context.Background(), service, tc.email, tc.password, types.Production); err == nil || service.created != nil {
				t.Fatal("expected invalid credentials to be rejected")
			}
		}
	})
}
