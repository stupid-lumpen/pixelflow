package service_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"testing"

	"pixelflow/internal/processor/repository/mocks"
	"pixelflow/internal/processor/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func createTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	require.NoError(t, err)
	return buf.Bytes()
}

func TestImageProcessor_Upload(t *testing.T) {
	testBytes := createTestPNG(t)

	type fields struct {
		repo *mocks.MockImageRepository
		disk *mocks.MockLocalImageStorage
	}

	tests := []struct {
		name    string
		req     *service.UploadRequest
		prepare func(f fields)
		wantErr bool
	}{
		{
			name: "SuccessUpload",
			req: &service.UploadRequest{
				OriginalName: "avatar.png",
				MIMEType:     "image/png",
				Size:         int64(len(testBytes)),
				Body:         bytes.NewReader(testBytes),
			},
			prepare: func(f fields) {
				f.disk.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
				f.repo.EXPECT().SaveMetadata(gomock.Any(), gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "ValidationError",
			req: &service.UploadRequest{
				OriginalName: "",
				MIMEType:     "",
				Size:         int64(len(testBytes)),
				Body:         bytes.NewReader(testBytes),
			},
			prepare: nil,
			wantErr: true,
		},
		{
			name: "DiskSavingError",
			req: &service.UploadRequest{
				OriginalName: "avatar.png",
				MIMEType:     "image/png",
				Size:         int64(len(testBytes)),
				Body:         bytes.NewReader(testBytes),
			},
			prepare: func(f fields) {
				f.disk.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(errors.New("disk full"))
			},
			wantErr: true,
		},
		{
			name: "RepoSavingError_RollbackSuccess",
			req: &service.UploadRequest{
				OriginalName: "avatar.png",
				MIMEType:     "image/png",
				Size:         int64(len(testBytes)),
				Body:         bytes.NewReader(testBytes),
			},
			prepare: func(f fields) {
				f.disk.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil)
				f.repo.EXPECT().SaveMetadata(gomock.Any(), gomock.Any()).
					Return(errors.New("db timeout"))
				f.disk.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
		{
			name: "RepoSavingError_RollbackError",
			req: &service.UploadRequest{
				OriginalName: "avatar.png",
				MIMEType:     "image/png",
				Size:         int64(len(testBytes)),
				Body:         bytes.NewReader(testBytes),
			},
			prepare: func(f fields) {
				f.disk.EXPECT().Save(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil)
				f.repo.EXPECT().SaveMetadata(gomock.Any(), gomock.Any()).
					Return(errors.New("db timeout"))
				f.disk.EXPECT().Delete(gomock.Any(), gomock.Any()).
					Return(errors.New("file not found"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			f := fields{
				repo: mocks.NewMockImageRepository(ctrl),
				disk: mocks.NewMockLocalImageStorage(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			processor := service.NewImageProcesser(f.repo, nil, f.disk, logger)

			img, err := processor.Upload(context.Background(), tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, img)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, img)
				assert.NotEmpty(t, img.ID)
				assert.Equal(t, tt.req.OriginalName, img.OriginalName)
			}
		})
	}
}
