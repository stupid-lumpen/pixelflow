// Package service provides interfaces for image processing
package service

import (
	"context"
	"io"

	"pixelflow/internal/processor/domain"
)

type Service interface {
	Process(ctx context.Context, req *ProcessRequest) (io.Reader, error)
	Upload(ctx context.Context, req *UploadRequest) (*domain.Image, error)
}
