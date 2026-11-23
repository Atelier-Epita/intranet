package testenv

import (
	"net/http"
	"testing"
	"time"
)

func TestOpenSearch(t *testing.T) {
	url := OpenSearch(t)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url + "/_cluster/health")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health: %d", resp.StatusCode)
	}
}
