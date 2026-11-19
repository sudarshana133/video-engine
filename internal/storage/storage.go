package storage

import (
	"context"
	"time"

	"github.com/sudarshana133/video-engine/internal/types"
)

type StorageRepository interface {
	// Get presigned url for a video id allowing client to do PUT operation later
	GetPreSignedUrl(ctx context.Context, key string, contentType string, expiry time.Duration) (string, error)
	// Returns (exists, size, error)
	CheckObjectExists(ctx context.Context, key string) (bool, int64, error)
	// Download an object from the storage repository to a local path
	DownloadObject(ctx context.Context, key string, localPath string) error

	/* Uploads directory to s3 */
	UploadDirectory(ctx context.Context, localDir string, s3Prefix string) error

	InitiateMultiPartUpload(ctx context.Context, key string, contentType string) (string, error)
	GetPresignedUploadPartUrls(ctx context.Context, key string, uploadId string, parts []int) (*types.GetPartUrlsRes, error)
	CompleteMultiPartUpload(ctx context.Context, uploadId string, key string, parts []types.CompletePart) error
	DeleteObject(ctx context.Context, key string) error
	DeleteObjects(ctx context.Context, prefix string) error
}
