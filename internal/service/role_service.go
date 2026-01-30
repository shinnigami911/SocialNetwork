package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"context"
)

type RoleService interface {
	GetRoleByName(ctx context.Context, roleName string) (*domain.Role, error)
}
type roleService struct {
	store *store.Storage
}

func NewRoleService(store *store.Storage) RoleService {
	return &roleService{store: store}
}

func (s *roleService) GetRoleByName(ctx context.Context, roleName string) (*domain.Role, error) {
	return s.store.Roles.GetByName(ctx, roleName)
}
