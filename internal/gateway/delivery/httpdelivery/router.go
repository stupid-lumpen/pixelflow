package httpdelivery

import "net/http"

func NewRouter(ih *ImageHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("POST /api/v1/images", ih.ProcessImage)

	return mux
}
