package service

import (
	"SOCIAL/internal/domain"
	"SOCIAL/internal/store"
	"context"
	"time"
)

type AuthService interface {
	CreateAndInviteUser(ctx context.Context, user *domain.User, token string, invitationExp time.Duration) error
}

type authService struct {
	store *store.Storage
}

func NewAuthService(store *store.Storage) AuthService {
	return &authService{store: store}
}

func (svc *authService) CreateAndInviteUser(ctx context.Context, user *domain.User, token string, exp time.Duration) error {
	return svc.store.Users.CreateAndInvite(ctx, user, token, exp)
}
