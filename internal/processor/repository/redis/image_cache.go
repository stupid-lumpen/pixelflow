package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pixelflow/internal/processor/domain"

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

func (c *ImageCache) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := c.Client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, domain.ErrCacheMiss
		}

		return nil, fmt.Errorf("failed to get image cache: %w", err)
	}

	return data, nil
}

func (c *ImageCache) BuildKey(id string, width, height int, format string) string {
	return fmt.Sprintf("img:%s:%dx%d:%s", id, width, height, format)
}
