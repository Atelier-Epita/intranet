// Package s3x wraps the S3 API (Ceph RGW in production, Garage locally) with presigned URLs.
package s3x

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config holds S3 connection settings.
type Config struct {
	Endpoint  string
	Region    string
	AccessKey string
	SecretKey string
	// PublicEndpoint is used to sign URLs handed to browsers when it differs from Endpoint.
	PublicEndpoint string
}

// LoadConfig reads S3_* env vars.
func LoadConfig(l *config.Loader) Config {
	c := Config{
		Endpoint:  l.Require("S3_ENDPOINT"),
		Region:    l.String("S3_REGION", "garage"),
		AccessKey: l.Require("S3_ACCESS_KEY"),
		SecretKey: l.Require("S3_SECRET_KEY"),
	}
	c.PublicEndpoint = l.String("S3_PUBLIC_ENDPOINT", c.Endpoint)
	return c
}

// Client stores objects and signs URLs.
type Client struct {
	api     *s3.Client
	presign *s3.PresignClient
}

func newAPI(cfg Config, endpoint string) *s3.Client {
	return s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: true,
	})
}

// New returns a client.
func New(cfg Config) *Client {
	return &Client{api: newAPI(cfg, cfg.Endpoint), presign: s3.NewPresignClient(newAPI(cfg, cfg.PublicEndpoint))}
}

// Put uploads an object.
func (c *Client) Put(ctx context.Context, bucket, key, contentType string, body io.Reader, size int64) error {
	_, err := c.api.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &bucket, Key: &key, Body: body, ContentType: &contentType, ContentLength: &size,
	})
	if err != nil {
		return fmt.Errorf("s3x: put %s/%s: %w", bucket, key, err)
	}
	return nil
}

// Get downloads an object; the caller closes the body.
func (c *Client) Get(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	out, err := c.api.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		var nsk *types.NoSuchKey
		if errors.As(err, &nsk) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("s3x: get %s/%s: %w", bucket, key, err)
	}
	return out.Body, nil
}

// Delete removes an object (no error if missing).
func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	if _, err := c.api.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &bucket, Key: &key}); err != nil {
		return fmt.Errorf("s3x: delete %s/%s: %w", bucket, key, err)
	}
	return nil
}

// PresignGet returns a short-lived download URL.
func (c *Client) PresignGet(ctx context.Context, bucket, key string, ttl time.Duration) (string, error) {
	r, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("s3x: presign get: %w", err)
	}
	return r.URL, nil
}

// PresignPut returns a short-lived upload URL bound to a content type.
func (c *Client) PresignPut(ctx context.Context, bucket, key, contentType string, ttl time.Duration) (string, error) {
	r, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: &bucket, Key: &key, ContentType: &contentType},
		s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("s3x: presign put: %w", err)
	}
	return r.URL, nil
}

// Ping checks that bucket is reachable.
func (c *Client) Ping(bucket string) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := c.api.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &bucket})
		return err
	}
}

// ErrNotFound is returned when an object does not exist.
var ErrNotFound = errors.New("s3x: object not found")
