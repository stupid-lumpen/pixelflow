package disk

import (
	"fmt"
	"os"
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
