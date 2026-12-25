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
	config.Backend
	SigningKey    string
	InventoryURL  string
	VisionURL     string
	FilesURL      string
	MembersURL    string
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
	// SignedYears is how long the signed copies of a sheet are kept after the end of the loan.
	SignedYears int
	// DraftRetention is how long a sheet not checked out may stay unchanged before it is cancelled.
	DraftRetention time.Duration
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
		Backend:          config.LoadBackend(&l, "borrowing", ":8087", ":9187"),
		SigningKey:       l.String("PRINCIPAL_SIGNING_KEY", ""),
		InventoryURL:     l.String("INVENTORY_URL", "http://localhost:8085"),
		VisionURL:        l.String("VISION_URL", "http://localhost:8090"),
		FilesURL:         l.String("FILES_URL", "http://localhost:8084"),
		MembersURL:       l.String("MEMBERS_URL", "http://localhost:8082"),
		SignaturesURL:    l.String("SIGNATURES_URL", "http://localhost:8097"),
		SignedRedirect:   l.String("BORROWING_SIGNED_REDIRECT_URL", ""),
		S3:               s3x.LoadConfig(&l),
		IdentityBucket:   l.String("BORROWING_IDENTITY_BUCKET", "atelier-identity"),
		KEK:              cryptox.LoadKEKSettings(&l),
		MaxPhotoBytes:    int64(l.Int("BORROWING_MAX_PHOTO_BYTES", 10<<20)),
		PhotoRetention:   l.Duration("BORROWING_ID_PHOTO_RETENTION", 24*time.Hour),
		ArchiveRetention: l.Duration("BORROWING_ARCHIVE_RETENTION", 43800*time.Hour),
		SignedYears:      l.Int("BORROWING_SIGNED_RETENTION_YEARS", 5),
		DraftRetention:   l.Duration("BORROWING_DRAFT_RETENTION", 336*time.Hour),
		DueSoon:          l.Duration("BORROWING_REMINDER_DUE_SOON", 24*time.Hour),
		OverdueAfter:     l.Duration("BORROWING_REMINDER_OVERDUE_AFTER", time.Hour),
		JobInterval:      l.Duration("BORROWING_JOB_INTERVAL", 15*time.Minute),
	}
	var keyErr error
	c.SearchKey, keyErr = searchKey(l.String("BORROWING_SEARCH_KEY", ""), c.KEK)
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
	if c.SignedYears <= 0 {
		errs = append(errs, errors.New("BORROWING_SIGNED_RETENTION_YEARS must be positive"))
	}
	if c.DraftRetention <= 0 {
		errs = append(errs, errors.New("BORROWING_DRAFT_RETENTION must be positive"))
	}
	if c.DueSoon < 0 || c.OverdueAfter < 0 || c.JobInterval <= 0 {
		errs = append(errs, errors.New("reminder offsets must not be negative and BORROWING_JOB_INTERVAL must be positive"))
	}
	if c.IsProduction() && c.SigningKey == "" {
		errs = append(errs, errors.New("PRINCIPAL_SIGNING_KEY is required in production (vision, signatures and files calls)"))
	}
	return errors.Join(errs...)
}
