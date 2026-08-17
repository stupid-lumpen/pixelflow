package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type ImageCache struct {
	Client *redis.Client
}

func NewImageCache(client *redis.Client) *ImageCache {
	return &ImageCache{Client: client}
}

func (c *ImageCache) Set(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	if err := c.Client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set image cache: %w", err)
	}

	return nil
}
