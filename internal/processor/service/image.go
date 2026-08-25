package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"pixelflow/internal/processor/repository/disk"
	"pixelflow/internal/processor/repository/postgres"
	"pixelflow/internal/processor/repository/redis"

	"github.com/disintegration/imaging"
)

type Options struct {
	Width  int
	Height int
	Format string
}

type ImageProcesser struct {
	repo   *postgres.ImageRepository
	cache  *redis.ImageCache
	disk   *disk.LocalImageStorage
	logger *slog.Logger
}

func NewImageProcesser(repo *postgres.ImageRepository, cache *redis.ImageCache, disk *disk.LocalImageStorage, logger *slog.Logger) *ImageProcesser {
	if logger == nil {
		logger = slog.Default()
	}

	return &ImageProcesser{
		repo:   repo,
		cache:  cache,
		disk:   disk,
		logger: logger,
	}
}

func (p *ImageProcesser) processImage(ctx context.Context, src io.Reader, opts Options) (io.Reader, error) {
	if opts.Width <= 0 && opts.Height <= 0 {
		return nil, fmt.Errorf("invalid dimensions: width=%d, height=%d (at least one must be > 0)", opts.Width, opts.Height)
	}

	image, err := imaging.Decode(src)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	resizedImg := imaging.Resize(image, opts.Width, opts.Height, imaging.Lanczos)

	var buf bytes.Buffer
	var formatType imaging.Format

	switch strings.ToLower(opts.Format) {
	case "jpeg", "jpg":
		formatType = imaging.JPEG
	case "png":
		formatType = imaging.PNG
	case "gif":
		formatType = imaging.GIF
	case "bmp":
		formatType = imaging.BMP
	case "tiff", "tif":
		formatType = imaging.TIFF
	default:
		return nil, fmt.Errorf("unsupported format: %q", opts.Format)
	}

	if err := imaging.Encode(&buf, resizedImg, formatType); err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	p.logger.InfoContext(
		ctx, "image processed successfully",
		slog.Int("width", opts.Width),
		slog.Int("height", opts.Height),
		slog.String("format", opts.Format),
		slog.Int("size_bytes", buf.Len()),
	)

	return bytes.NewReader(buf.Bytes()), nil
}
