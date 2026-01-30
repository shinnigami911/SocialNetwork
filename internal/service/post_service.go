package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/pagination"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"context"
)

type UpdatePostParams struct {
	Title   *string
	Content *string
}

type PostService interface {
	CreatePost(ctx context.Context, post *domain.Post) error
	GetPostByID(ctx context.Context, postID int64) (*domain.Post, error)
	DeletePost(ctx context.Context, postID int64) error
	UpdatePost(ctx context.Context, params UpdatePostParams, post *domain.Post) error
	GetUserFeedWithPosts(context.Context, int64, pagination.PaginatedFeedQuery) ([]domain.PostWithMetadata, error)
	GetPostsByUserID(ctx context.Context, userID int64) ([]domain.Post, error)
}

type postService struct {
	store *store.Storage
}

func NewPostService(store *store.Storage) PostService {
	return &postService{store: store}
}

func (s *postService) CreatePost(ctx context.Context, post *domain.Post) error {
	return s.store.Posts.Create(ctx, post)
}

func (s *postService) GetPostByID(ctx context.Context, postID int64) (*domain.Post, error) {
	return s.store.Posts.GetByID(ctx, postID)
}

func (s *postService) DeletePost(ctx context.Context, postID int64) error {
	return s.store.Posts.Delete(ctx, postID)
}

func (s *postService) UpdatePost(ctx context.Context, params UpdatePostParams, post *domain.Post) error {
	if params.Content != nil {
		post.Content = *params.Content
	}

	if params.Title != nil {
		post.Title = *params.Title
	}
	return s.store.Posts.Update(ctx, post)
}

func (s *postService) GetUserFeedWithPosts(ctx context.Context, userID int64, fq pagination.PaginatedFeedQuery) ([]domain.PostWithMetadata, error) {
	return s.store.Posts.GetUserFeed(ctx, userID, fq)
}

func (s *postService) GetPostsByUserID(ctx context.Context, userID int64) ([]domain.Post, error) {
	return s.store.Posts.GetByUserID(ctx, userID)
}
