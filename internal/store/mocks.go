package store

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/pagination"
	"context"
	"database/sql"
	"time"
)

func NewMockStore() *Storage {
	return &Storage{
		Users: &MockUserStore{},
		Posts: &MockPostStore{},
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

func (s *MockUserStore) Update(ctx context.Context, user *domain.User) error {
	return nil
}

type MockPostStore struct{}

func (s *MockPostStore) Create(ctx context.Context, post *domain.Post) error {
	return nil
}

func (s *MockPostStore) GetByID(ctx context.Context, postId int64) (*domain.Post, error) {
	return &domain.Post{}, nil
}

func (s *MockPostStore) Delete(ctx context.Context, postID int64) error {
	return nil
}

func (s *MockPostStore) Update(ctx context.Context, post *domain.Post) error {
	return nil
}

func (s *MockPostStore) GetUserFeed(ctx context.Context, userID int64, fq pagination.PaginatedFeedQuery) ([]domain.PostWithMetadata, error) {
	return nil, nil
}

func (s *MockPostStore) GetByUserID(ctx context.Context, userID int64) ([]domain.Post, error) {
	return nil, nil
}
