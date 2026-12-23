// Package storage stores file variants in S3 and signs download URLs with
// response headers (content type, disposition) that pkg/s3x does not expose yet.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// Object describes how an object is stored and served.
type Object struct {
	Key         string
	ContentType string
	Disposition string
}

// S3 is a bucket-bound S3 client.
type S3 struct {
	api     *s3.Client
	presign *s3.PresignClient
	bucket  string
}

func newAPI(cfg s3x.Config, endpoint string) *s3.Client {
	return s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: true,
	})
}

// New returns a client for bucket; URLs are signed for cfg.PublicEndpoint.
func New(cfg s3x.Config, bucket string) *S3 {
	public := cfg.PublicEndpoint
	if public == "" {
		public = cfg.Endpoint
	}
	return &S3{api: newAPI(cfg, cfg.Endpoint), presign: s3.NewPresignClient(newAPI(cfg, public)), bucket: bucket}
}

// Put uploads an object with its serving headers.
func (s *S3) Put(ctx context.Context, o Object, data []byte) error {
	_, err := s.api.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket, Key: &o.Key, Body: bytes.NewReader(data), ContentLength: aws.Int64(int64(len(data))),
		ContentType: &o.ContentType, ContentDisposition: &o.Disposition,
	})
	if err != nil {
		return fmt.Errorf("storage: put %s: %w", o.Key, err)
	}
	return nil
}

// Delete removes an object; a missing object is not an error.
func (s *S3) Delete(ctx context.Context, key string) error {
	_, err := s.api.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key})
	var nsk *types.NoSuchKey
	if err != nil && !errors.As(err, &nsk) {
		return fmt.Errorf("storage: delete %s: %w", key, err)
	}
	return nil
}

// Get opens an object; the caller closes it.
func (s *S3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.api.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if err != nil {
		return nil, fmt.Errorf("storage: get %s: %w", key, err)
	}
	return out.Body, nil
}

// PresignGet returns a short-lived download URL forcing the content type and disposition.
func (s *S3) PresignGet(ctx context.Context, o Object, ttl time.Duration) (string, error) {
	r, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket, Key: &o.Key, ResponseContentType: &o.ContentType,
		ResponseContentDisposition: &o.Disposition, ResponseCacheControl: aws.String("private, max-age=300"),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("storage: presign %s: %w", o.Key, err)
	}
	return r.URL, nil
}

// Ping checks that the bucket is reachable.
func (s *S3) Ping(ctx context.Context) error {
	_, err := s.api.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket})
	return err
}
