package main

import (
	"log/slog"
	"net/http"

	"pixelflow/internal/gateway/config"
	"pixelflow/internal/gateway/delivery/httpdelivery"
	httpmiddleware "pixelflow/internal/gateway/delivery/httpdelivery/middleware"
	"pixelflow/internal/pkg/logger"
	"pixelflow/internal/processor/service"
)

func main() {
	config := config.Load()
	logger := logger.Init()

	imageProcessor := service.NewImageProcesser(logger)
	imageHandler := httpdelivery.NewImageHandler(imageProcessor, config.MaxBodyBytes)

	router := httpdelivery.NewRouter(imageHandler)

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
