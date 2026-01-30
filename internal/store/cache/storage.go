package cache

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"context"
	"github.com/redis/go-redis/v9"
)

type Storage struct {
	Users interface {
		Get(ctx context.Context, userID int64) (*domain.User, error)
		Set(ctx context.Context, user *domain.User) error
	}
}

func NewRedisStorage(rdb *redis.Client) *Storage {
	return &Storage{
		Users: &UserStore{rdb: rdb},
	}
}
