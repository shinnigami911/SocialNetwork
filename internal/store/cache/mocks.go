package cache

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"context"
)

type MockUserStore struct{}

func NewMockStore() *Storage {
	return &Storage{
		Users: &MockUserStore{},
	}
}

func (s *MockUserStore) Get(ctx context.Context, userID int64) (*domain.User, error) {
	return &domain.User{}, nil

}

func (s *MockUserStore) Set(ctx context.Context, user *domain.User) error {
	return nil
}
