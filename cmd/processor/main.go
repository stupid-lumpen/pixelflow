package main

import (
	"context"
	"log/slog"
	"time"

	"pixelflow/internal/pkg/logger"
	"pixelflow/internal/processor/config"
	"pixelflow/internal/processor/domain"
	"pixelflow/internal/processor/repository/postgres"
)

func main() {
	logger := logger.Init()
	config := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	database, err := postgres.NewPool(ctx, config.DatabaseURL)
	if err != nil {
		logger.Error("failed to init pool", slog.Any("error", err))
	}

	imageRepository := postgres.NewImageRepository(database)
	testImage := domain.Image{
		OriginalName: "image.png",
		MIMEType:     "image/png",
		Size:         2048,
	}

	if err := imageRepository.SaveMetadata(ctx, &testImage); err != nil {
		logger.Error("failed to save metadata", slog.Any("error", err))
		return
	}
	logger.Info("successfuly saved metadata with id %s at %s", testImage.ID, testImage.CreatedAt.String())

	fetchedImage, err := imageRepository.GetMetadata(ctx, testImage.ID)
	if err != nil {
		logger.Error("failed to fetch metadata", slog.Any("error", err))
		return
	}
	logger.Info("successfuly fetched metadata ", slog.Any("image", fetchedImage))
}
