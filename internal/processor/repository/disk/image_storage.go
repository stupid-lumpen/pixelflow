// Package disk provides with functions for managing disk storage
package disk

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"pixelflow/internal/processor/domain"
)

type LocalImageStorage struct {
	baseDir string
}

func NewLocalImageStorage(baseDir string) (*LocalImageStorage, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create dir: %w", err)
	}

	return &LocalImageStorage{baseDir: baseDir}, nil
}

func (s *LocalImageStorage) resolveFilepath(imageID string) (string, error) {
	if imageID == "" || filepath.Base(imageID) != imageID {
		return "", fmt.Errorf("invalid image ID")
	}

	return filepath.Join(s.baseDir, imageID), nil
}

func (s *LocalImageStorage) Save(ctx context.Context, imageID string, src io.Reader) error {
	fullpath, err := s.resolveFilepath(imageID)
	if err != nil {
		return fmt.Errorf("failed to resolve filepath: %w", err)
	}

	destFile, err := os.Create(fullpath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}

	closed := false
	defer func() {
		if !closed {
			_ = destFile.Close()
		}
	}()

	ctxReader := &ContextReader{ctx: ctx, r: src}

	if _, err = io.Copy(destFile, ctxReader); err != nil {
		return fmt.Errorf("failed to copy in destination file: %w", err)
	}

	if err := destFile.Close(); err != nil {
		return fmt.Errorf("failed to close destination file: %w", err)
	}

	closed = true

	return nil
}

func (s *LocalImageStorage) Get(ctx context.Context, imageID string) (io.ReadCloser, error) {
	fullpath, err := s.resolveFilepath(imageID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve filepath: %w", err)
	}

	file, err := os.Open(fullpath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to open file: %w", domain.ErrImageNotFound)
		}

		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

func (s *LocalImageStorage) Delete(ctx context.Context, imageID string) error {
	fullpath, err := s.resolveFilepath(imageID)
	if err != nil {
		return fmt.Errorf("failed to resolve filepath: %w", err)
	}

	if err = os.Remove(fullpath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to delete file: %w", domain.ErrImageNotFound)
		}

		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

type ContextReader struct {
	ctx context.Context
	r   io.Reader
}

func (cr *ContextReader) Read(p []byte) (int, error) {
	if err := cr.ctx.Err(); err != nil {
		return 0, err
	}

	return cr.r.Read(p)
}
