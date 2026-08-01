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
	processor service.Service
}

func NewImageHandler(processor service.Service) *ImageHandler {
	return &ImageHandler{processor: processor}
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

func (h *ImageHandler) ProcessImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 15*1024*1024)

	file, _, err := r.FormFile("image")
	if err != nil {
		if maxByterErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
			respondError(w, http.StatusRequestEntityTooLarge,
				fmt.Errorf("file size exceeds 15MB: error %v", maxByterErr))
			return
		}

		respondError(w, http.StatusBadRequest, fmt.Errorf("failed to get image file: error  %w", err))
		return
	}

	defer file.Close()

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
