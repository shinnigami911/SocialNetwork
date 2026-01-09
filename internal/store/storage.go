package store

import (
	"context"
	"database/sql"
	"errors"
)

var (
	ErrNotFound = errors.New("resource not found")
)

type Storage struct {
	Posts interface {
		Create(ctx context.Context, user *Post) error
		GetByID(ctx context.Context, postID int64) (*Post, error)
	}

	Users interface {
		Create(ctx context.Context, user *User) error
	}

	Comments interface {
		Create(ctx context.Context, comment *Comment) error
		GetByPostID(context.Context, int64) ([]Comment, error)
	}
}

func NewPostgresStorage(db *sql.DB) Storage {
	return Storage{
		Posts:    &PostStore{db: db},
		Users:    &UserStore{db: db},
		Comments: &CommentStore{db: db},
	}
}
