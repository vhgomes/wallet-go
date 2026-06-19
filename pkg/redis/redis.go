package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vhgomes/wallet-go/pkg/logging"
)

type RedisClient struct {
	*redis.Client
}

func NewClient(addr string) (*RedisClient, error) {
	logging.Info("Inicializing Redis NewClient")

	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		logging.Error("Failed to connect to Redis", err)
		return nil, err
	}

	logging.Info("Connected to Redis")
	return &RedisClient{client}, nil
}
