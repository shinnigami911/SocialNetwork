package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"context"
)

type CommentService interface {
	CreateComment(ctx context.Context, comment *domain.Comment) error
	GetCommentByPostID(ctx context.Context, postId int64) ([]domain.Comment, error)
}

type commentService struct {
	store *store.Storage
}

func NewCommentService(store *store.Storage) CommentService {
	return &commentService{store: store}
}

func (s *commentService) CreateComment(ctx context.Context, comment *domain.Comment) error {
	return s.store.Comments.Create(ctx, comment)
}

func (s *commentService) GetCommentByPostID(ctx context.Context, postId int64) ([]domain.Comment, error) {
	return s.store.Comments.GetByPostID(ctx, postId)
}
