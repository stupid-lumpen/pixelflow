// Package service provides interfaces for image processing
package service

import (
	"context"
	"io"
)

type Options struct {
	Width  int
	Height int
	Format string
}

type Service interface {
	Process(ctx context.Context, src io.Reader, opts Options) (io.Reader, error)
}
