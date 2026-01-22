package service

import (
	"SOCIAL/internal/domain"
	"SOCIAL/internal/store"
	"context"
)

type UserService interface {
	CreateUser(ctx context.Context, user *domain.User, token string) error
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
}

type userService struct {
	store store.Storage
}

func NewUserService(store store.Storage) UserService {
	return &userService{store: store}
}

func (s *userService) CreateUser(ctx context.Context, user *domain.User, token string) error {
	return s.store.Users.CreateAndInvite(ctx, user, token)
}

func (s *userService) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	return s.store.Users.GetByID(ctx, userID)
}
