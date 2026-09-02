package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"

	"pixelflow/internal/pkg/logger"
	"pixelflow/internal/processor/config"
	"pixelflow/internal/processor/repository/disk"
	"pixelflow/internal/processor/repository/postgres"
	"pixelflow/internal/processor/repository/redis"
	"pixelflow/internal/processor/service"
)

func main() {
	log := logger.Init()
	cfg := config.Load()
	ctx := context.Background()

	log.Info("--- starting image processor end-to-end smoke test ---")

	// 1. Инициализация инфраструктурных компонентов
	database, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] failed to init postgres pool", slog.Any("error", err))
		return
	}
	defer database.Close()

	redisClient, err := redis.NewRedisClient(ctx, cfg.RedisURL)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] failed to init redis client", slog.Any("error", err))
		return
	}
	defer redisClient.Close()

	diskStorage, err := disk.NewLocalImageStorage(cfg.BaseDir)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] failed to init disk storage", slog.Any("error", err))
		return
	}

	imageRepo := postgres.NewImageRepository(database)
	imageCache := redis.NewImageCache(redisClient)

	// 2. Инициализация сервисного слоя
	processor := service.NewImageProcesser(imageRepo, imageCache, diskStorage, log)

	// 3. Создаем валидную тестовую PNG-картинку 100x100 в памяти
	rawImg := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := 0; x < 100; x++ {
		for y := 0; y < 100; y++ {
			rawImg.Set(x, y, color.RGBA{R: 0, G: 128, B: 255, A: 255}) // Синий квадрат
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, rawImg); err != nil {
		log.Error("[SMOKE TEST FAIL] failed to encode raw test image", slog.Any("error", err))
		return
	}
	rawBytes := buf.Bytes()

	// ----------------------------------------------------
	// ШАГ 1: ТЕСТИРУЕМ МЕТОД UPLOAD
	// ----------------------------------------------------
	log.Info("=== STEP 1: Calling Upload (Disk Save + DB Metadata) ===")

	uploadReq := &service.UploadRequest{
		OriginalName: "test_blue_square.png",
		MIMEType:     "image/png",
		Size:         int64(len(rawBytes)),
		Body:         bytes.NewReader(rawBytes),
	}

	uploadedImage, err := processor.Upload(ctx, uploadReq)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] Upload method failed", slog.Any("error", err))
		return
	}

	log.Info(
		"[SMOKE TEST OK] Upload successful",
		slog.String("image_id", uploadedImage.ID),
		slog.String("original_name", uploadedImage.OriginalName),
		slog.Int64("size", uploadedImage.Size),
	)

	// ----------------------------------------------------
	// ШАГ 2: ВЫЗОВ PROCESS #1 — CACHE MISS (Disk Read -> Resize -> Redis Set)
	// ----------------------------------------------------
	log.Info("=== STEP 2: Calling Process (Expecting Cache Miss -> Disk & Resize) ===")

	processReq := &service.ProcessRequest{
		ImageID: uploadedImage.ID,
		Width:   50,
		Height:  50,
		Format:  "png",
	}

	stream1, err := processor.Process(ctx, processReq)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] first Process call failed", slog.Any("error", err))
		return
	}

	processedBytes1, err := io.ReadAll(stream1)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] failed to read output stream from call 1", slog.Any("error", err))
		return
	}

	if len(processedBytes1) == 0 {
		log.Error("[SMOKE TEST FAIL] processed bytes from call 1 is empty")
		return
	}

	log.Info("[SMOKE TEST OK] Process Call 1 finished successfully", slog.Int("result_bytes", len(processedBytes1)))

	// ----------------------------------------------------
	// ШАГ 3: ВЫЗОВ PROCESS #2 — CACHE HIT (Redis Read)
	// ----------------------------------------------------
	log.Info("=== STEP 3: Calling Process (Expecting Cache Hit from Redis) ===")

	stream2, err := processor.Process(ctx, processReq)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] second Process call failed", slog.Any("error", err))
		return
	}

	processedBytes2, err := io.ReadAll(stream2)
	if err != nil {
		log.Error("[SMOKE TEST FAIL] failed to read output stream from call 2", slog.Any("error", err))
		return
	}

	// Проверяем совпадение байтов с точностью 1 в 1
	if !bytes.Equal(processedBytes1, processedBytes2) {
		log.Error("[SMOKE TEST FAIL] cached payload from Redis does not match original processed payload")
		return
	}

	log.Info("[SMOKE TEST OK] Process Call 2 finished successfully! Payload matches Call 1 bytes.")
	log.Info("--- ALL PROCESSOR SMOKE TESTS PASSED SUCCESSFULLY! ---")
}
