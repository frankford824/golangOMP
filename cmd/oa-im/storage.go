package main

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"workflow/internal/im"
	"workflow/service"
)

type chatStorage struct {
	config service.UploadServiceClientConfig
	client service.UploadServiceClient
}

func newChatStorage() im.FileStorage {
	base := strings.TrimSpace(os.Getenv("UPLOAD_SERVICE_BASE_URL"))
	token := strings.TrimSpace(os.Getenv("UPLOAD_SERVICE_INTERNAL_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("UPLOAD_SERVICE_AUTH_TOKEN"))
	}
	if base == "" || token == "" {
		return nil
	}
	cfg := service.UploadServiceClientConfig{Enabled: true, BaseURL: base, InternalToken: token,
		StorageProvider: os.Getenv("UPLOAD_SERVICE_STORAGE_PROVIDER"), Timeout: 7 * time.Minute}
	return &chatStorage{config: cfg, client: service.NewUploadServiceClient(cfg)}
}

func (s *chatStorage) Put(ctx context.Context, namespace, key, name, mimeType string, actor, size int64, input io.Reader) (string, error) {
	meta, err := service.UploadSharedObject(ctx, s.config, namespace, key, name, mimeType, actor, size, input)
	if err != nil {
		return "", err
	}
	return meta.StorageKey, nil
}

func (s *chatStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.client.OpenStoredFile(ctx, service.RemoteProbeStoredFileRequest{StorageKey: key})
}
