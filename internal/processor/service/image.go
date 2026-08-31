package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"strings"
	"time"

	"pixelflow/internal/processor/domain"
	"pixelflow/internal/processor/repository"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
)

type Options struct {
	Width  int
	Height int
	Format string
}

type ImageProcessor struct {
	repo   repository.ImageRepository
	cache  repository.ImageCache
	disk   repository.LocalImageStorage
	logger *slog.Logger
}

func NewImageProcesser(repo repository.ImageRepository, cache repository.ImageCache,
	disk repository.LocalImageStorage, logger *slog.Logger,
) *ImageProcessor {
	if logger == nil {
		logger = slog.Default()
	}

	return &ImageProcessor{
		repo:   repo,
		cache:  cache,
		disk:   disk,
		logger: logger,
	}
}

func (p *ImageProcessor) Process(ctx context.Context, req *ProcessRequest) (io.Reader, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate request options: %w", err)
	}

	cacheKey := p.buildCacheKey(req.ImageID, req.Width, req.Height, req.Format)
	cachedBytes, err := p.cache.Get(ctx, cacheKey)
	if err == nil {
		p.logger.Debug("cache hit", slog.String("image_id", req.ImageID))
		return bytes.NewReader(cachedBytes), nil
	}

	if !errors.Is(err, domain.ErrCacheMiss) {
		p.logger.Warn("retrieving cache", slog.Any("error", err))
	}

	file, err := p.disk.Get(ctx, req.ImageID)
	if err != nil {
		if errors.Is(err, domain.ErrImageNotFound) {
			return nil, err
		}

		return nil, fmt.Errorf("failed to get file from disk: %w", err)
	}

	defer file.Close()

	processedBytes, err := p.processImage(ctx, file, Options{
		Width:  req.Width,
		Height: req.Height,
		Format: req.Format,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to process image: %w", err)
	}

	if err := p.cache.Set(
		ctx, cacheKey, processedBytes, p.calculateTTL(24*time.Hour),
	); err != nil {
		p.logger.WarnContext(
			ctx, "failed to save processed file in redis: %w",
			slog.String("cacheKey", cacheKey),
			slog.String("imageID", req.ImageID),
			slog.Any("error", err),
		)
	}

	return bytes.NewReader(processedBytes), nil
}

func (p *ImageProcessor) processImage(ctx context.Context, src io.Reader, opts Options) ([]byte, error) {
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

	return buf.Bytes(), nil
}

func (p *ImageProcessor) Upload(ctx context.Context, req *UploadRequest) (*domain.Image, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate upload request data: %w", err)
	}

	imageID := uuid.NewString()

	if err := p.disk.Save(ctx, imageID, req.Body); err != nil {
		return nil, fmt.Errorf("failed to save image to disk: %w", err)
	}

	image := &domain.Image{
		ID:           imageID,
		OriginalName: req.OriginalName,
		MIMEType:     req.MIMEType,
		Size:         req.Size,
	}

	if err := p.repo.SaveMetadata(ctx, image); err != nil {
		if err := p.disk.Delete(context.WithoutCancel(ctx), imageID); err != nil {
			p.logger.Error("failed to delete image file from disk",
				slog.String("imageID", imageID), slog.Any("error", err))
		}
		return nil, fmt.Errorf("failed to save image metadata to postgres: %w", err)
	}

	return image, nil
}

func (p *ImageProcessor) buildCacheKey(id string, width, height int, format string) string {
	return fmt.Sprintf("img:%s:%dx%d:%s", id, width, height, format)
}

func (p *ImageProcessor) calculateTTL(baseTTL time.Duration) time.Duration {
	jitter := time.Duration(rand.N(30)) * time.Minute
	return baseTTL + jitter
}
