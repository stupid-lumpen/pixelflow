package service

import "io"

type UploadRequest struct {
	OriginalName string
	MIMEType     string
	Size         int64
	Body         io.Reader
}

func (r UploadRequest) Validate() error {
	if r.OriginalName == "" || r.MimeType == "" {
		return
	}
	return nil
}
