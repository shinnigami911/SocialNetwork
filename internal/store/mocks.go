package store

import (
	"SOCIAL/internal/domain"
	"context"
	"database/sql"
	"time"
)

func NewMockStore() *Storage {
	return &Storage{
		Users: &MockUserStore{},
	}
}

type MockUserStore struct{}

func (s *MockUserStore) Create(ctx context.Context, tx *sql.Tx, user *domain.User) error {
	return nil
}

func (s *MockUserStore) GetByID(ctx context.Context, userId int64) (*domain.User, error) {
	return &domain.User{}, nil
}

func (s *MockUserStore) CreateAndInvite(ctx context.Context, user *domain.User, token string, invitationExp time.Duration) error {
	return nil
}

func (s *MockUserStore) Activate(ctx context.Context, hashToken string) error {
	return nil
}

func (s *MockUserStore) Delete(ctx context.Context, userID int64) error {
	return nil
}

func (s *MockUserStore) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return &domain.User{}, nil
}

func (s *MockUserStore) createUserInvitation(ctx context.Context, tx *sql.Tx, token string, exp time.Duration, userID int64) error {
	return nil
}
