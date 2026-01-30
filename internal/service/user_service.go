package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"github.com/shinnigami911/SocialNetwork/internal/store/cache"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

type UserService interface {
	CreateUser(ctx context.Context, tx *sql.Tx, user *domain.User) error
	GetUserByID(ctx context.Context, userID int64, isRedisEnabled bool) (*domain.User, error)
	ActivateUser(ctx context.Context, token string) error
	Delete(ctx context.Context, userID int64) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
}

type userService struct {
	store      *store.Storage
	cacheStore *cache.Storage
}

func NewUserService(store *store.Storage, cacheStore *cache.Storage) UserService {
	return &userService{
		store:      store,
		cacheStore: cacheStore,
	}
}

func (s *userService) CreateUser(ctx context.Context, tx *sql.Tx, user *domain.User) error {
	return s.store.Users.Create(ctx, tx, user)
}

func (s *userService) GetUserByID(ctx context.Context, userID int64, isRedisEnabled bool) (*domain.User, error) {
	if !isRedisEnabled {
		return s.store.Users.GetByID(ctx, userID)
	}
	user, err := s.cacheStore.Users.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		user, err = s.store.Users.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if err := s.cacheStore.Users.Set(ctx, user); err != nil {
			return nil, err
		}
	} else {
	}

	return user, nil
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

func (s *userService) UpdateUser(ctx context.Context, user *domain.User) error {
	return s.store.Users.Update(ctx, user)
}
