package redis

import "github.com/redis/go-redis/v9"

type ImageCache struct {
	Client *redis.Client
}

func NewImageCache(client *redis.Client) *ImageCache {
	return &ImageCache{Client: client}
}
