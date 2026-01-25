package service

import (
	"SOCIAL/internal/domain"
	"SOCIAL/internal/store"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

type UserService interface {
	CreateUser(ctx context.Context, tx *sql.Tx, user *domain.User) error
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
	ActivateUser(ctx context.Context, token string) error
	Delete(ctx context.Context, userID int64) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
}

type userService struct {
	store *store.Storage
}

func NewUserService(store *store.Storage) UserService {
	return &userService{store: store}
}

func (s *userService) CreateUser(ctx context.Context, tx *sql.Tx, user *domain.User) error {
	return s.store.Users.Create(ctx, tx, user)
}

func (s *userService) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	return s.store.Users.GetByID(ctx, userID)
}

func (s *userService) ActivateUser(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])
	return s.store.Users.Activate(ctx, tokenHash)
}

func (s *userService) Delete(ctx context.Context, userID int64) error {
	return s.store.Users.Delete(ctx, userID)
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.store.Users.GetByEmail(ctx, email)
}
