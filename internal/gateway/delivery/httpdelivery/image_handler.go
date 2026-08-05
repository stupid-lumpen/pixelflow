package httpdelivery

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"pixelflow/internal/processor/service"
)

type ImageHandler struct {
	processor    service.Service
	maxBodyBytes int64
}

func NewImageHandler(processor service.Service, maxBodyBytes int64) *ImageHandler {
	return &ImageHandler{processor: processor, maxBodyBytes: maxBodyBytes}
}

func parseProcessOptions(r *http.Request) (service.Options, error) {
	widthStr := r.FormValue("width")
	width, err := strconv.Atoi(widthStr)
	if err != nil {
		return service.Options{}, fmt.Errorf("invalid width value: error  %w", err)
	}

	if width <= 0 || width >= 8000 {
		return service.Options{}, fmt.Errorf("invalid width value: error value should be > 0 and < 8000")
	}

	heightStr := r.FormValue("height")
	height, err := strconv.Atoi(heightStr)
	if err != nil {
		return service.Options{}, fmt.Errorf("invalid height value: error  %w", err)
	}

	if height <= 0 || height >= 8000 {
		return service.Options{}, fmt.Errorf("invalid height value: error value should be > 0 and < 8000")
	}

	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))

	switch format {
	case "", "jpg":
		format = "jpeg"
	case "tif":
		format = "tiff"
	case "jpeg", "png", "gif", "tiff", "bmp":
	default:
		return service.Options{}, fmt.Errorf("unsupported image format: %q", format)
	}

	opts := service.Options{
		Width:  width,
		Height: height,
		Format: format,
	}

	return opts, nil
}

func contentTypeByFormat(format string) string {
	var contentType string
	switch format {
	case "png":
		contentType = "image/png"
	case "gif":
		contentType = "image/gif"
	case "bmp":
		contentType = "image/bmp"
	case "tiff":
		contentType = "image/tiff"
	default:
		contentType = "image/jpeg"
	}

	return contentType
}

func isSupportedContentType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/gif", "image/bmp", "image/tiff":
		return true
	default:
		return false
	}
}

func validateFileHeader(file multipart.File) (int, error) {
	buff := make([]byte, 512)
	if _, err := file.Read(buff); err != nil && err != io.EOF {
		return http.StatusBadRequest, fmt.Errorf("failed to read file header: error %w", err)
	}

	if contentType := http.DetectContentType(buff); !isSupportedContentType(contentType) {
		return http.StatusBadRequest, fmt.Errorf("unsupported Content-Type %q", contentType)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to reset file pointer: error %w", err)
	}

	return http.StatusOK, nil
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; exp++ {
		div *= unit
		n /= unit
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func (h *ImageHandler) ProcessImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodyBytes)

	file, _, err := r.FormFile("image")
	if err != nil {
		if maxByterErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
			respondError(w, http.StatusRequestEntityTooLarge,
				fmt.Errorf("file size exceeds %s: error %v", formatBytes(h.maxBodyBytes), maxByterErr))
			return
		}

		respondError(w, http.StatusBadRequest, fmt.Errorf("failed to get image file: error  %w", err))
		return
	}

	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("failed to close image file", slog.Any("error", err))
		}
	}()

	if status, err := validateFileHeader(file); err != nil {
		respondError(w, status, err)
		return
	}

	opts, err := parseProcessOptions(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}

	processedImage, err := h.processor.Process(r.Context(), file, opts)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Errorf("failed to process image: error  %w", err))
		return
	}

	w.Header().Set("Content-Type", contentTypeByFormat(opts.Format))
	w.WriteHeader(http.StatusOK)

	_, err = io.Copy(w, processedImage)
	if err != nil {
		slog.Debug("failed to write response to client", "error", err)
	}
}
