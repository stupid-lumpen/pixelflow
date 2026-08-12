package postgres

import (
	"context"
	"fmt"

	"pixelflow/internal/processor/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (rep *PostgresRepository) SaveMetadata(ctx context.Context, img *domain.Image) error {
	query := `INSERT INTO images (original_name, mime_type, size) 
	VALUES($1, $2, $3) RETURNING id, created_at`

	err := rep.db.QueryRow(
		ctx, query, img.OriginalName, img.MIMEType, img.Size,
	).Scan(&img.ID, &img.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to save image in metadata: %w", err)
	}
	return nil
}
