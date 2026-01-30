package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"github.com/shinnigami911/SocialNetwork/internal/store/cache"
)

// Service collects all sub-services
type Service struct {
	PostService     PostService
	UserService     UserService
	CommentService  CommentService
	FollowerService FollowerService
	AuthService     AuthService
	RoleService     RoleService
}

// NewService creates the service layer, injecting dependencies (Store)
func NewService(store *store.Storage, cacheStore *cache.Storage) *Service {
	return &Service{
		PostService:     NewPostService(store),
		UserService:     NewUserService(store, cacheStore),
		CommentService:  NewCommentService(store),
		FollowerService: NewFollowerService(store),
		AuthService:     NewAuthService(store),
		RoleService:     NewRoleService(store),
	}
}
