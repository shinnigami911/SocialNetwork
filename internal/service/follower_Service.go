package service

import (
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"context"
)

type FollowerService interface {
	FollowUser(ctx context.Context, followeeID int64, followerID int64) error
	UnfollowUser(ctx context.Context, followeeID int64, followerID int64) error
}

type followService struct {
	store *store.Storage
}

func NewFollowerService(store *store.Storage) FollowerService {
	return &followService{store: store}
}

func (s *followService) FollowUser(ctx context.Context, followeeID int64, followerID int64) error {
	return s.store.Followers.Follow(ctx, followeeID, followerID)
}

func (s *followService) UnfollowUser(ctx context.Context, followeeID int64, followerID int64) error {
	return s.store.Followers.Unfollow(ctx, followeeID, followerID)
}
