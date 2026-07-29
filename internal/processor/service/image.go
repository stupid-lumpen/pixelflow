package service

import (
	"log/slog"
)

type ImageProcesser struct {
	logger *slog.Logger
}

func NewImageProcesser(logger *slog.Logger) *ImageProcesser {
	if logger == nil {
		logger = slog.Default()
	}

	return &ImageProcesser{logger: logger}
}

/*func (p *ImageProcesser) Process(ctx context.Context, src io.Reader, opts Options) (io.Reader, error) {
}*/
