package main

import (
	"log/slog"
	"net/http"

	"pixelflow/internal/gateway/config"
	"pixelflow/internal/gateway/delivery/httpdelivery"
	httpmiddleware "pixelflow/internal/gateway/delivery/httpdelivery/middleware"
	"pixelflow/internal/pkg/logger"
)

func main() {
	config := config.Load()
	router := httpdelivery.NewRouter()
	logger := logger.Init()

	wrapped := httpmiddleware.Logger(logger)(router)
	wrapped = httpmiddleware.Recoverer(logger)(wrapped)

	server := &http.Server{
		Addr:    config.Address(),
		Handler: wrapped,
	}

	err := server.ListenAndServe()
	if err != nil {
		logger.Error("server failed to run", slog.Any("error", err))
	}
}
