package store

import (
	"SOCIAL/internal/domain"
	"SOCIAL/internal/pagination"
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	QueryTimeoutDuration = time.Second * 80
)

type Storage struct {
	Posts interface {
		Create(ctx context.Context, post *domain.Post) error
		GetByID(ctx context.Context, postID int64) (*domain.Post, error)
		Delete(ctx context.Context, postID int64) error
		Update(ctx context.Context, post *domain.Post) error
		GetUserFeed(context.Context, int64, pagination.PaginatedFeedQuery) ([]domain.PostWithMetadata, error)
	}

	Users interface {
		Create(ctx context.Context, user *domain.User) error
		GetByID(ctx context.Context, userID int64) (*domain.User, error)
	}

	Comments interface {
		Create(ctx context.Context, comment *domain.Comment) error
		GetByPostID(context.Context, int64) ([]domain.Comment, error)
	}

	Followers interface {
		Follow(ctx context.Context, followeeID int64, followerID int64) error
		Unfollow(ctx context.Context, followeeID int64, followerID int64) error
	}

	db *sql.DB
}

func (s *Storage) Close() error {
	return s.db.Close()
}

func NewPostgresStorage(db *sql.DB) Storage {
	return Storage{
		Posts:     &PostStore{db: db},
		Users:     &UserStore{db: db},
		Comments:  &CommentStore{db: db},
		Followers: &FollowerStore{db: db},
		db:        db,
	}
}
