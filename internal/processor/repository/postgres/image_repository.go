package postgres

import (
	"context"
	"errors"
	"fmt"

	"pixelflow/internal/processor/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageRepository struct {
	db *pgxpool.Pool
}

func NewImageRepository(db *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

func (rep *ImageRepository) SaveMetadata(ctx context.Context, img *domain.Image) error {
	query := `INSERT INTO images (id, original_name, mime_type, size) 
	VALUES($1, $2, $3, $4) RETURNING created_at`

	err := rep.db.QueryRow(
		ctx, query, img.ID, img.OriginalName, img.MIMEType, img.Size,
	).Scan(&img.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to save image metadata: %w", err)
	}
	return nil
}

func (rep *ImageRepository) GetMetadata(ctx context.Context, imageID string) (*domain.Image, error) {
	query := `SELECT id, original_name, mime_type, size, created_at FROM images
	WHERE id = $1`
	var image domain.Image

	err := rep.db.QueryRow(ctx, query, imageID).Scan(
		&image.ID, &image.OriginalName, &image.MIMEType, &image.Size, &image.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrImageNotFound
		}

		return nil, fmt.Errorf("failed to read image metadata: %w", err)
	}

	return &image, nil
}
