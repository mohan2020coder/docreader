package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/pkg/logger"
)

type MinIODriver struct {
	client *minio.Client
	bucket string
}

func NewMinIODriver(cfg *config.MinIOConfig) (*MinIODriver, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.SSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	ctx := context.Background()
	err = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{
		Region: cfg.Region,
	})
	if err != nil {
		exists, errExists := client.BucketExists(ctx, cfg.Bucket)
		if errExists != nil || !exists {
			return nil, fmt.Errorf("failed to create/verify bucket: %w", err)
		}
	}

	policy := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [{
			"Effect": "Allow",
			"Principal": {"AWS": ["*"]},
			"Action": ["s3:GetObject"],
			"Resource": ["arn:aws:s3:::%s/*"]
		}]
	}`, cfg.Bucket)

	_ = client.SetBucketPolicy(ctx, cfg.Bucket, policy)

	logger.Info("MinIO storage initialized",
		logger.String("endpoint", cfg.Endpoint),
		logger.String("bucket", cfg.Bucket),
	)

	return &MinIODriver{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func (d *MinIODriver) Upload(ctx context.Context, path string, reader io.Reader, size int64, contentType string) error {
	_, err := d.client.PutObject(ctx, d.bucket, path, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("failed to upload to MinIO: %w", err)
	}
	return nil
}

func (d *MinIODriver) Download(ctx context.Context, path string) (io.ReadCloser, error) {
	obj, err := d.client.GetObject(ctx, d.bucket, path, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to download from MinIO: %w", err)
	}
	return obj, nil
}

func (d *MinIODriver) Delete(ctx context.Context, path string) error {
	err := d.client.RemoveObject(ctx, d.bucket, path, minio.RemoveObjectOptions{
		GovernanceBypass: true,
	})
	if err != nil {
		return fmt.Errorf("failed to delete from MinIO: %w", err)
	}
	return nil
}

func (d *MinIODriver) GetURL(ctx context.Context, path string, expiry time.Duration) (string, error) {
	url, err := d.client.PresignedGetObject(ctx, d.bucket, path, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url.String(), nil
}

func (d *MinIODriver) Exists(ctx context.Context, path string) (bool, error) {
	_, err := d.client.StatObject(ctx, d.bucket, path, minio.StatObjectOptions{})
	if err != nil {
		errResp := minio.ToErrorResponse(err)
		if errResp.Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check object existence: %w", err)
	}
	return true, nil
}
