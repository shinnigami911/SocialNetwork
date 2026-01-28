package cache

import (
	"SOCIAL/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

const UserExpTime = time.Minute

type UserStore struct {
	rdb *redis.Client
}

func (s *UserStore) Get(ctx context.Context, userID int64) (*domain.User, error) {
	cacheKey := fmt.Sprintf("user-%v", userID)
	log.Printf("reddis key %v", cacheKey)
	data, err := s.rdb.Get(ctx, cacheKey).Result()
	if err != nil {
		log.Printf("error reddis")
		switch {
		case errors.Is(err, redis.Nil):
			log.Printf("error reddis nil")
			return nil, nil
		default:
			return nil, err
		}
	}
	var user domain.User
	if data != "" {
		log.Printf("%v", data)
		err := json.Unmarshal([]byte(data), &user)
		if err != nil {
			return nil, err
		}
	}

	return &user, nil

}

func (s *UserStore) Set(ctx context.Context, user *domain.User) error {
	cacheKey := fmt.Sprintf("user-%v", user.ID)
	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return s.rdb.SetEx(ctx, cacheKey, jsonData, UserExpTime).Err()
}
