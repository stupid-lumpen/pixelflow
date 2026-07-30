package httpdelivery

import (
	"net/http"

	"pixelflow/internal/processor/service"
)

type ImageHandler struct {
	processor service.Service
}

func NewImageHandler(processor service.Service) *ImageHandler {
	return &ImageHandler{processor: processor}
}

func (h *ImageHandler) ProcessImage(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
