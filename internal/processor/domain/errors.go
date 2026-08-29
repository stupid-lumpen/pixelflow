package domain

import "errors"

var (
	ErrImageNotFound             = errors.New("image not fount")
	ErrImageIDRequired           = errors.New("image id is required")
	ErrImageOriginalNameRequired = errors.New("image original name is required")
	ErrImageMIMETypeRequired     = errors.New("image MIME type is required")
	ErrInvalidImageFormat        = errors.New("invalid image format")
	ErrImageTooLarge             = errors.New("image exceeds maximum allowed limit")
	ErrInvalidImageSize          = errors.New("invalid image size value")
	ErrInvalidDimensions         = errors.New("invalid width or height dimensions")
	ErrNilBodyPointer            = errors.New("image body cannot be nil")
	ErrCacheMiss                 = errors.New("image cache not found")
)
