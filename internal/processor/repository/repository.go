// Package repository defines interfaces for communication with databases and cache memory
package repository

import (
	"context"

	"pixelflow/internal/processor/domain"
)

type ImageRepository interface {
	SaveMetadata(ctx context.Context, img *domain.Image) error
	GetMetadata(ctx context.Context, id string) (*domain.Image, error)
}
