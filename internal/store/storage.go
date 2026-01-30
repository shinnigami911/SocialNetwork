package store

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/pagination"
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
		GetByUserID(ctx context.Context, userID int64) ([]domain.Post, error)
	}

	Users interface {
		Create(ctx context.Context, tx *sql.Tx, user *domain.User) error
		GetByID(ctx context.Context, userID int64) (*domain.User, error)
		CreateAndInvite(ctx context.Context, user *domain.User, token string, invitationExp time.Duration) error
		createUserInvitation(context.Context, *sql.Tx, string, time.Duration, int64) error
		Activate(ctx context.Context, token string) error
		Delete(ctx context.Context, userID int64) error
		GetByEmail(ctx context.Context, email string) (*domain.User, error)
		Update(ctx context.Context, user *domain.User) error
	}

	Comments interface {
		Create(ctx context.Context, comment *domain.Comment) error
		GetByPostID(context.Context, int64) ([]domain.Comment, error)
	}

	Followers interface {
		Follow(ctx context.Context, followeeID int64, followerID int64) error
		Unfollow(ctx context.Context, followeeID int64, followerID int64) error
	}

	Roles interface {
		GetByName(ctx context.Context, roleName string) (*domain.Role, error)
	}

	db *sql.DB
}

func (s *Storage) CloseDb() error {
	return s.db.Close()
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{
		Posts:     &PostStore{db: db},
		Users:     &UserStore{db: db},
		Comments:  &CommentStore{db: db},
		Followers: &FollowerStore{db: db},
		Roles:     &RoleStore{db: db},
		db:        db,
	}
}

func withTx(db *sql.DB, ctx context.Context, fn func(db *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
