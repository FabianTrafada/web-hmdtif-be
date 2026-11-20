// Package storage membungkus Neon Object Storage (S3-compatible).
//
// Kredensial dibaca dari environment standar AWS yang di-inject
// `neon deploy` ke .env.local: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY,
// AWS_ENDPOINT_URL_S3, AWS_REGION.
//
// Bucket `assets` bersifat public_read: URL objek stabil dan bisa dipakai
// langsung di halaman web, tanpa presigned URL yang kedaluwarsa.
package storage

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const DefaultBucket = "assets"

type Storage struct {
	client   *s3.Client
	bucket   string
	endpoint string
}

func New(ctx context.Context) (*Storage, error) {
	endpoint := os.Getenv("AWS_ENDPOINT_URL_S3")
	if endpoint == "" {
		return nil, fmt.Errorf("AWS_ENDPOINT_URL_S3 kosong: jalankan `neon deploy`")
	}
	if os.Getenv("AWS_ACCESS_KEY_ID") == "" || os.Getenv("AWS_SECRET_ACCESS_KEY") == "" {
		return nil, fmt.Errorf("kredensial S3 kosong: jalankan `neon deploy`")
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		// Neon hanya mendukung path-style addressing.
		o.UsePathStyle = true
	})

	bucket := os.Getenv("NEON_BUCKET")
	if bucket == "" {
		bucket = DefaultBucket
	}

	return &Storage{
		client:   client,
		bucket:   bucket,
		endpoint: endpoint,
	}, nil
}

func (s *Storage) Bucket() string { return s.bucket }

// PublicURL membentuk URL baca objek. Hanya benar untuk bucket public_read.
func (s *Storage) PublicURL(key string) string {
	return fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, key)
}

func (s *Storage) Put(ctx context.Context, key string, body []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String(contentType),
		// Key memuat UUID, jadi isi tidak pernah berubah di key yang sama.
		CacheControl: aws.String("public, max-age=31536000, immutable"),
	})
	return err
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}
