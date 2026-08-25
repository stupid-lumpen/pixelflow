package domain

import (
	"time"
)

type Image struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	MIMEType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	Filepath     string    `json:"filepath"`
	CreatedAt    time.Time `json:"created_at"`
}
