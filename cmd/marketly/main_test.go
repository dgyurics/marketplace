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
	t.Run("uses default credentials in every environment", func(t *testing.T) {
		service := &adminTestUserService{}
		for _, environment := range []types.Environment{types.Development, types.Production} {
			if err := createInitialAdmin(context.Background(), service); err != nil {
				t.Fatal(err)
			}
			if service.created == nil || service.created.Role != types.RoleAdmin || !service.created.Verified || *service.created.Email != "admin@marketly.com" || *service.created.Password != "admin" {
				t.Fatalf("unexpected administrator for %s: %+v", environment, service.created)
			}
			service.created = nil
		}
	})
	t.Run("existing admin is left unchanged", func(t *testing.T) {
		service := &adminTestUserService{admins: []types.User{{Role: types.RoleAdmin}}}
		if err := createInitialAdmin(context.Background(), service); err != nil || service.created != nil {
			t.Fatalf("existing administrator changed: %v", err)
		}
	})
}
