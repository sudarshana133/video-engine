package storage

import (
	"context"
	"time"
)

type StorageRepository interface {
	// Get presigned url for a video id allowing client to do PUT operation later
	GetPreSignedUrl(ctx context.Context, key string, contentType string, expirty time.Duration) (string, error)
	// Returns (exists, size, error)
	CheckObjectExists(ctx context.Context, key string) (bool, int64, error)
}
