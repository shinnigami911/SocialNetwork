package service

import (
	"SOCIAL/internal/store"
)

// Service collects all sub-services
type Service struct {
	PostService     PostService
	UserService     UserService
	CommentService  CommentService
	FollowerService FollowerService
	AuthService     AuthService
}

// NewService creates the service layer, injecting dependencies (Store)
func NewService(store *store.Storage) *Service {
	return &Service{
		PostService:     NewPostService(store),
		UserService:     NewUserService(store),
		CommentService:  NewCommentService(store),
		FollowerService: NewFollowerService(store),
		AuthService:     NewAuthService(store),
	}
}
