// Package service provides interfaces for image processing
package service

import (
	"context"
	"io"

	"pixelflow/internal/processor/domain"
)

type Service interface {
	Process(ctx context.Context, req *domain.ProcessRequest) (io.Reader, error)
}
