// Package service provides interfaces for image processing
package service

import (
	"context"
	"io"
)

type Service interface {
	Process(ctx context.Context, req *ProcessRequest) (io.Reader, error)
}
