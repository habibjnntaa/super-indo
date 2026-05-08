package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"superindo/internal/domain"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

type redisRepository struct {
	redis *redis.Client
}

func NewRedisRepository(redis *redis.Client) domain.RedisRepository {
	return &redisRepository{redis}
}

var RedisRepositorySet = wire.NewSet(NewRedisRepository)

func (r *redisRepository) GetData(ctx context.Context, key string) (string, error) {
	val, err := r.redis.Get(ctx, key).Result()
	return val, err
}

func (r *redisRepository) SaveData(ctx context.Context, key string, obj interface{}) error {
	data, _ := json.Marshal(obj)

	err := r.redis.Set(ctx, key, data, 0).Err()
	if err != nil {
		return err
	}

	return nil
}

func (r *redisRepository) DeleteByPrefix(ctx context.Context, prefix string) error {
	pattern := fmt.Sprintf("*%s*", prefix)

	fmt.Printf("Scanning with pattern: %s\n", pattern)

	iter := r.redis.Scan(ctx, 0, pattern, 0).Iterator()
	count := 0
	for iter.Next(ctx) {
		key := iter.Val()
		err := r.redis.Del(ctx, key).Err()
		if err != nil {
			return err
		}
		fmt.Printf("Deleted key: %s\n", key) // Debugging
		count++
	}

	return nil
}
