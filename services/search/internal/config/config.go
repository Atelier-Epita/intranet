// Package config loads the search service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Upstreams are the base URLs of the services whose resources are indexed.
type Upstreams struct {
	Members   string
	Inventory string
	Events    string
	Projects  string
	Borrowing string
	Finance   string
}

// Config is the search service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	MongoURI      string
	MongoDatabase string
	OpenSearchURL []string
	// IndexName is the OpenSearch index holding the search documents.
	IndexName string
	Upstreams Upstreams
	// ReindexInterval is the period of the job checking for reindex requests.
	ReindexInterval time.Duration
	// FetchTimeout bounds every call to an upstream service.
	FetchTimeout time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:        config.LoadCommon(&l, "search"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:    l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:      l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "search"),
		OpenSearchURL: l.List("OPENSEARCH_URL", []string{"http://localhost:9200"}),
		IndexName:     l.String("SEARCH_INDEX", "atelier-search"),
		Upstreams: Upstreams{
			Members:   l.String("MEMBERS_URL", "http://localhost:8082"),
			Inventory: l.String("INVENTORY_URL", "http://localhost:8085"),
			Events:    l.String("EVENTS_URL", "http://localhost:8086"),
			Projects:  l.String("PROJECTS_URL", "http://localhost:8088"),
			Borrowing: l.String("BORROWING_URL", "http://localhost:8087"),
			Finance:   l.String("FINANCE_URL", "http://localhost:8091"),
		},
		ReindexInterval: l.Duration("REINDEX_CHECK_INTERVAL", 30*time.Second),
		FetchTimeout:    l.Duration("FETCH_TIMEOUT", 10*time.Second),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8093")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9193")
	}
	err := l.Err()
	if c.ReindexInterval <= 0 || c.FetchTimeout <= 0 {
		err = errors.Join(err, errors.New("REINDEX_CHECK_INTERVAL and FETCH_TIMEOUT must be positive"))
	}
	return c, err
}
