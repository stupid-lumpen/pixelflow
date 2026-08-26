package domain

type ProcessRequest struct {
	ImageID string
	Width   int
	Height  int
	Format  string
}

func (r *ProcessRequest) Validate() error {
	if r.ImageID == "" {
		return ErrImageIDRequired
	}

	if r.Width <= 0 || r.Height <= 0 {
		return ErrInvalidDimensions
	}

	if r.Format == "" {
		return ErrInvalidImageFormat
	}

	return nil
}
