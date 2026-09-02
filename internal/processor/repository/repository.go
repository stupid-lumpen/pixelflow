// Package repository defines interfaces for communication with databases and cache memory
package repository

import (
	"context"
	"io"
	"time"

	"pixelflow/internal/processor/domain"
)

//go:generate mockgen -source=repository.go -destination=mocks/mock_repository.go -package=mocks

type ImageRepository interface {
	SaveMetadata(ctx context.Context, img *domain.Image) error
	GetMetadata(ctx context.Context, imageID string) (*domain.Image, error)
}

type ImageCache interface {
	Set(ctx context.Context, key string, data []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
}

type LocalImageStorage interface {
	Save(ctx context.Context, imageID string, src io.Reader) error
	Get(ctx context.Context, imageID string) (io.ReadCloser, error)
	Delete(ctx context.Context, imageID string) error
}
