package service

import "io"

type UploadRequest struct {
	OriginalName string
	MimeType     string
	Size         int64
	Body         io.Reader
}
