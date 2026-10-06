// Package config loads the files service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// MaxURLTTL is the longest lifetime S3 accepts for presigned URLs.
const MaxURLTTL = 7 * 24 * time.Hour

// Config is the files service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	AuthzURL      string
	MongoURI      string
	MongoDatabase string
	S3            s3x.Config
	Bucket        string
	// MaxBytes bounds an uploaded file.
	MaxBytes int64
	// MaxImageDimension bounds the longest side of stored images.
	MaxImageDimension int
	// ThumbDimension is the longest side of thumbnails.
	ThumbDimension int
	// MaxPixels bounds decoded images (decompression bombs).
	MaxPixels int
	// ConvertWorkers bounds concurrent image conversions.
	ConvertWorkers int
	URLTTL         time.Duration
	PurgeDelay     time.Duration
	PurgeInterval  time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:            config.LoadCommon(&l, "files"),
		KafkaBrokers:      l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:      l.Require("PRINCIPAL_PUBLIC_KEY"),
		AuthzURL:          l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:          l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:     l.String("MONGO_DATABASE", "files"),
		S3:                s3x.LoadConfig(&l),
		Bucket:            l.String("FILES_BUCKET", "atelier-files"),
		MaxBytes:          int64(l.Int("FILES_MAX_BYTES", 20<<20)),
		MaxImageDimension: l.Int("FILES_MAX_IMAGE_DIMENSION", 2560),
		ThumbDimension:    l.Int("FILES_THUMB_DIMENSION", 320),
		MaxPixels:         l.Int("FILES_MAX_PIXELS", 50_000_000),
		ConvertWorkers:    l.Int("FILES_CONVERT_WORKERS", 2),
		URLTTL:            l.Duration("FILES_URL_TTL", 5*time.Minute),
		PurgeDelay:        l.Duration("FILES_PURGE_DELAY", 24*time.Hour),
		PurgeInterval:     l.Duration("FILES_PURGE_INTERVAL", 15*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8084")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9184")
	}
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	var errs []error
	if c.MaxBytes <= 0 {
		errs = append(errs, errors.New("FILES_MAX_BYTES must be positive"))
	}
	if c.MaxImageDimension <= 0 || c.ThumbDimension <= 0 || c.ThumbDimension > c.MaxImageDimension {
		errs = append(errs, errors.New("FILES_THUMB_DIMENSION must be positive and not exceed FILES_MAX_IMAGE_DIMENSION"))
	}
	if c.MaxPixels <= 0 || c.ConvertWorkers <= 0 {
		errs = append(errs, errors.New("FILES_MAX_PIXELS and FILES_CONVERT_WORKERS must be positive"))
	}
	if c.URLTTL < time.Second || c.URLTTL > MaxURLTTL {
		errs = append(errs, errors.New("FILES_URL_TTL must be between 1s and 7 days"))
	}
	if c.PurgeDelay < 0 || c.PurgeInterval <= 0 {
		errs = append(errs, errors.New("FILES_PURGE_DELAY must not be negative and FILES_PURGE_INTERVAL must be positive"))
	}
	return errors.Join(errs...)
}
