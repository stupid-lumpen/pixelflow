package service

import (
	"io"

	"pixelflow/internal/processor/domain"
)

type UploadRequest struct {
	OriginalName string
	MIMEType     string
	Size         int64
	Body         io.Reader
}

func (r UploadRequest) Validate() error {
	if r.OriginalName == "" {
		return domain.ErrImageOriginalNameRequired
	}

	if r.MIMEType == "" {
		return domain.ErrImageMIMETypeRequired
	}

	if r.Size <= 0 {
		return domain.ErrInvalidImageSize
	}

	if r.Body == nil {
		return domain.ErrNilBodyPointer
	}
	return nil
}
