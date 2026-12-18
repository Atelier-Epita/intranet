// Package config loads the borrowing service settings.
package config

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

// Config is the borrowing service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	MongoURI      string
	MongoDatabase string
	InventoryURL  string
	VisionURL     string
	FilesURL      string
	SignaturesURL string
	// SignedRedirect is where the signer lands after signing ({id} = sheet ID).
	SignedRedirect string
	S3             s3x.Config
	IdentityBucket string
	KEK            cryptox.KEKSettings
	// SearchKey keys the blind index of borrower names (32 bytes).
	SearchKey []byte
	// MaxPhotoBytes bounds identity and detection photos.
	MaxPhotoBytes int64
	// PhotoRetention is the delay before an ID photo is deleted once nothing is borrowed.
	PhotoRetention time.Duration
	// ArchiveRetention is the delay before archived identities are crypto-shredded.
	ArchiveRetention time.Duration
	// DueSoon is how long before the due date the due soon reminder is sent.
	DueSoon time.Duration
	// OverdueAfter is how long after the due date the overdue reminder is sent.
	OverdueAfter time.Duration
	JobInterval  time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:           config.LoadCommon(&l, "borrowing"),
		KafkaBrokers:     l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:     l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:       l.String("PRINCIPAL_SIGNING_KEY", ""),
		AuthzURL:         l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:         l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:    l.String("MONGO_DATABASE", "borrowing"),
		InventoryURL:     l.String("INVENTORY_URL", "http://localhost:8085"),
		VisionURL:        l.String("VISION_URL", "http://localhost:8090"),
		FilesURL:         l.String("FILES_URL", "http://localhost:8084"),
		SignaturesURL:    l.String("SIGNATURES_URL", "http://localhost:8097"),
		SignedRedirect:   l.String("BORROWING_SIGNED_REDIRECT_URL", ""),
		S3:               s3x.LoadConfig(&l),
		IdentityBucket:   l.String("BORROWING_IDENTITY_BUCKET", "atelier-identity"),
		KEK:              cryptox.LoadKEKSettings(&l),
		MaxPhotoBytes:    int64(l.Int("BORROWING_MAX_PHOTO_BYTES", 10<<20)),
		PhotoRetention:   l.Duration("BORROWING_ID_PHOTO_RETENTION", 24*time.Hour),
		ArchiveRetention: l.Duration("BORROWING_ARCHIVE_RETENTION", 43800*time.Hour),
		DueSoon:          l.Duration("BORROWING_REMINDER_DUE_SOON", 24*time.Hour),
		OverdueAfter:     l.Duration("BORROWING_REMINDER_OVERDUE_AFTER", time.Hour),
		JobInterval:      l.Duration("BORROWING_JOB_INTERVAL", 15*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8087")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9187")
	}
	key, keyErr := searchKey(l.String("BORROWING_SEARCH_KEY", ""), c.KEK)
	c.SearchKey = key
	return c, errors.Join(l.Err(), keyErr, c.validate())
}

// searchKey decodes BORROWING_SEARCH_KEY or, with an env KEK, derives a dedicated key from it.
func searchKey(b64 string, kek cryptox.KEKSettings) ([]byte, error) {
	if b64 != "" {
		k, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(k) != 32 {
			return nil, errors.New("BORROWING_SEARCH_KEY must be 32 base64 encoded bytes")
		}
		return k, nil
	}
	if kek.Source == "barbican" || kek.EnvKey == "" {
		return nil, errors.New("BORROWING_SEARCH_KEY is required with a Barbican KEK")
	}
	m := hmac.New(sha256.New, []byte(kek.EnvKey))
	m.Write([]byte("borrowing-search-index"))
	return m.Sum(nil), nil
}

func (c Config) validate() error {
	var errs []error
	if c.MaxPhotoBytes <= 0 {
		errs = append(errs, errors.New("BORROWING_MAX_PHOTO_BYTES must be positive"))
	}
	if c.PhotoRetention < 0 || c.ArchiveRetention < c.PhotoRetention {
		errs = append(errs, errors.New("BORROWING_ARCHIVE_RETENTION must be at least BORROWING_ID_PHOTO_RETENTION (both non-negative)"))
	}
	if c.DueSoon < 0 || c.OverdueAfter < 0 || c.JobInterval <= 0 {
		errs = append(errs, errors.New("reminder offsets must not be negative and BORROWING_JOB_INTERVAL must be positive"))
	}
	if c.IsProduction() && c.SigningKey == "" {
		errs = append(errs, errors.New("PRINCIPAL_SIGNING_KEY is required in production (vision and signatures calls)"))
	}
	return errors.Join(errs...)
}
