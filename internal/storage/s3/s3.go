package s3

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	awsTypes "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go/middleware"
	cfgPkg "github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/types"
)

type StorageRepository struct {
	client          *s3.Client
	presignedClient *s3.PresignClient
	bucketName      string
}

func NewStorageRepository(client *s3.Client, bucketName string) *StorageRepository {
	return &StorageRepository{
		client:          client,
		presignedClient: s3.NewPresignClient(client),
		bucketName:      bucketName,
	}
}

func NewS3Client(ctx context.Context, awsCfg cfgPkg.AwsConfig) (*s3.Client, error) {
	sdkConfig, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(awsCfg.DefaultRegion),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			awsCfg.S3Config.AccessKey,
			awsCfg.S3Config.SecretKey,
			"",
		)),
	)
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(sdkConfig, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(awsCfg.S3Config.Endpoint)
		o.UsePathStyle = true
		// Remove middleware that adds Accept-Encoding to SigV4 SignedHeaders
		o.APIOptions = append(o.APIOptions, func(stack *middleware.Stack) error {
			stack.Finalize.Remove("DisableAcceptEncodingGzip")
			return nil
		})
	})
	return client, nil
}

// Returns (pre-signed-url, error)
func (r *StorageRepository) GetPreSignedUrl(ctx context.Context, key string, contentType string, expiry time.Duration) (string, error) {
	input := &s3.PutObjectInput{
		Bucket:      aws.String(r.bucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}
	req, err := r.presignedClient.PresignPutObject(ctx, input, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

func (r *StorageRepository) CheckObjectExists(ctx context.Context, key string) (bool, int64, error) {
	head, err := r.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(r.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return false, 0, err
	}
	return true, *head.ContentLength, nil
}

func (r *StorageRepository) DownloadObject(ctx context.Context, key string, localPath string) error {
	obj, err := r.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucketName),
		Key:    aws.String(key),
	})

	if err != nil {
		return err
	}

	defer obj.Body.Close()

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}

	file, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, obj.Body)
	if err != nil {
		return err
	}

	return nil
}

func (r *StorageRepository) UploadDirectory(ctx context.Context, localDir string, s3Prefix string) error {
	err := filepath.WalkDir(localDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(localDir, path)
		if err != nil {
			return err
		}

		// If s3Prefix is "hls/123" and relPath is "360p/segment_000.ts",
		// s3Key becomes "hls/123/360p/segment_000.ts"
		s3Key := filepath.ToSlash(filepath.Join(s3Prefix, relPath))

		contentType := "video/mp4"
		switch filepath.Ext(path) {
		case ".m3u8":
			contentType = "text/plain"
		case ".ts":
			contentType = "video/mp4"
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		}

		var cacheControl string
		switch filepath.Ext(path) {
		case ".ts":
			cacheControl = "public, max-age=31536000, immutable" // 1 year (immutable segments)
		case ".m3u8":
			cacheControl = "public, max-age=86400" // 24 hours (VOD playlists)
		case ".jpg", ".jpeg":
			cacheControl = "public, max-age=2592000" // 30 days (posters)
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = r.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:       &r.bucketName,
			Key:          aws.String(s3Key),
			Body:         file,
			ContentType:  aws.String(contentType),
			CacheControl: aws.String(cacheControl),
		})
		return err
	})

	return err
}

func (r *StorageRepository) InitiateMultiPartUpload(ctx context.Context, key string, contentType string) (string, error) {
	res, err := r.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket:      aws.String(r.bucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}
	return *res.UploadId, nil
}

func (r *StorageRepository) GetPresignedUploadPartUrls(ctx context.Context, key string, uploadId string, parts []int) (*types.GetPartUrlsRes, error) {
	var fileParts []types.FileMultiPart

	for _, part := range parts {
		result, err := r.presignedClient.PresignUploadPart(ctx, &s3.UploadPartInput{
			Bucket:     aws.String(r.bucketName),
			Key:        aws.String(key),
			UploadId:   aws.String(uploadId),
			PartNumber: aws.Int32(int32(part)),
		}, func(opts *s3.PresignOptions) {
			opts.Expires = 30 * time.Minute
		})

		if err != nil {
			return nil, err
		}
		fileParts = append(fileParts, types.FileMultiPart{
			PartNumber: part,
			Url:        result.URL,
		})
	}

	res := &types.GetPartUrlsRes{
		Parts: fileParts,
	}

	return res, nil
}

func (r *StorageRepository) CompleteMultiPartUpload(ctx context.Context, uploadId string, key string, parts []types.CompletePart) error {
	// convert the custom parts to awstypes
	var multiParts []awsTypes.CompletedPart

	for _, part := range parts {
		multiParts = append(multiParts, awsTypes.CompletedPart{
			ETag:       aws.String(part.Etag),
			PartNumber: aws.Int32(int32(part.PartNumber)),
		})
	}

	_, err := r.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(r.bucketName),
		Key:      aws.String(key),
		UploadId: aws.String(uploadId),
		MultipartUpload: &awsTypes.CompletedMultipartUpload{
			Parts: multiParts,
		},
	})
	return err
}

func (r *StorageRepository) DeleteObject(ctx context.Context, key string) error {
	_, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Key:    aws.String(key),
		Bucket: aws.String(r.bucketName),
	})
	return err
}
