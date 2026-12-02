package redis

import (
	"context"
	"errors"

	goredis "github.com/redis/go-redis/v9"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
)

func NewClient(cfg config.Redis) (*goredis.Client, error) {
	if cfg.Address == "" {
		return nil, errors.New("redis: address is empty")
	}

	return goredis.NewClient(&goredis.Options{
		Addr:     cfg.Address,
		Username: cfg.Username,
		Password: cfg.Password,
		DB:       cfg.DB,
	}), nil
}

func Ping(ctx context.Context, client *goredis.Client) error {
	return client.Ping(ctx).Err()
}
