package service

import "pixelflow/internal/processor/domain"

type ProcessRequest struct {
	ImageID string
	Width   int
	Height  int
	Format  string
}

func (r *ProcessRequest) Validate() error {
	if r.ImageID == "" {
		return domain.ErrImageIDRequired
	}

	if r.Width <= 0 || r.Height <= 0 {
		return domain.ErrInvalidDimensions
	}

	if r.Format == "" {
		return domain.ErrInvalidImageFormat
	}

	return nil
}
