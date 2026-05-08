package domain

import "context"

type RedisRepository interface {
	GetData(ctx context.Context, key string) (string, error)
	SaveData(ctx context.Context, key string, obj interface{}) error
	DeleteByPrefix(ctx context.Context, prefix string) error
}
