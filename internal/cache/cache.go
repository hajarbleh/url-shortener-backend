package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

const keyPrefix = "url:"

type URLCache interface {
	Get(ctx context.Context, shortCode string) (string, error)
	Set(ctx context.Context, shortCode string, longURL string, ttl time.Duration) error
	Delete(ctx context.Context, shortCode string) error
}

type Config struct {
	Addr     string
	Password string
	DB       int
}

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(cfg Config) URLCache {
	return &redisCache{
		client: redis.NewClient(&redis.Options{
			Addr:     cfg.Addr,
			Password: cfg.Password,
			DB:       cfg.DB,
		}),
	}
}

func (c *redisCache) Get(ctx context.Context, shortCode string) (string, error) {
	val, err := c.client.Get(ctx, keyPrefix+shortCode).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrCacheMiss
	}
	return val, err
}

func (c *redisCache) Set(ctx context.Context, shortCode string, longURL string, ttl time.Duration) error {
	return c.client.Set(ctx, keyPrefix+shortCode, longURL, ttl).Err()
}

func (c *redisCache) Delete(ctx context.Context, shortCode string) error {
	return c.client.Del(ctx, keyPrefix+shortCode).Err()
}
