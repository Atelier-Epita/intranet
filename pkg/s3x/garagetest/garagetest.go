// Package garagetest starts a single-node Garage (S3) for integration tests.
package garagetest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/pkg/s3x"
)

const (
	garageImage  = "dxflrs/garage:v2.4.1"
	garageToken  = "test-admin-token"
	garageBucket = "atelier-test"
)

const garageConfig = `metadata_dir = "/var/lib/garage/meta"
data_dir = "/var/lib/garage/data"
db_engine = "sqlite"
replication_factor = 1
rpc_bind_addr = "[::]:3901"
rpc_public_addr = "127.0.0.1:3901"
rpc_secret = "8f1c3c8a6b3f4e0e9a7d2b5c4e6f8a1b3d5c7e9f0a2b4c6d8e0f1a3b5c7d9e1f"

[s3_api]
s3_region = "garage"
api_bind_addr = "[::]:3900"
root_domain = ".s3.localhost"

[admin]
api_bind_addr = "[::]:3903"
admin_token = "` + garageToken + `"
`

var (
	garageOnce sync.Once
	garageURL  string
	garageErr  error
)

// sharedGarage starts one single-node Garage per test binary, with the test key
// allowed on garageBucket, and returns its S3 endpoint.
func sharedGarage(accessKey, secretKey string) (string, error) {
	garageOnce.Do(func() {
		ctx := context.Background()
		c, err := testcontainers.Run(ctx, garageImage,
			testcontainers.WithExposedPorts("3900/tcp", "3903/tcp"),
			testcontainers.WithFiles(testcontainers.ContainerFile{
				Reader: strings.NewReader(garageConfig), ContainerFilePath: "/etc/garage.toml", FileMode: 0o644,
			}),
			testcontainers.WithWaitStrategy(wait.ForHTTP("/v2/GetClusterHealth").WithPort("3903/tcp").
				WithHeaders(map[string]string{"Authorization": "Bearer " + garageToken})),
		)
		if err != nil {
			garageErr = err
			return
		}
		admin, err := c.PortEndpoint(ctx, "3903/tcp", "http")
		if err != nil {
			garageErr = err
			return
		}
		if garageErr = initGarage(ctx, admin+"/v2", accessKey, secretKey); garageErr == nil {
			garageURL, garageErr = c.PortEndpoint(ctx, "3900/tcp", "http")
		}
	})
	return garageURL, garageErr
}

// initGarage mirrors dev/garage/init.sh through the admin API.
func initGarage(ctx context.Context, api, accessKey, secretKey string) error {
	var status struct {
		Nodes []struct{ ID string } `json:"nodes"`
	}
	if err := garageCall(ctx, api+"/GetClusterStatus", nil, &status); err != nil {
		return err
	}
	if len(status.Nodes) == 0 {
		return fmt.Errorf("garage: no node")
	}
	roles := map[string]any{"roles": []any{map[string]any{
		"id": status.Nodes[0].ID, "zone": "dc1", "capacity": 1 << 30, "tags": []string{},
	}}}
	if err := garageCall(ctx, api+"/UpdateClusterLayout", roles, nil); err != nil {
		return err
	}
	var layout struct{ Version int }
	if err := garageCall(ctx, api+"/GetClusterLayout", nil, &layout); err != nil {
		return err
	}
	if err := garageCall(ctx, api+"/ApplyClusterLayout", map[string]int{"version": layout.Version + 1}, nil); err != nil {
		return err
	}
	key := map[string]string{"accessKeyId": accessKey, "secretAccessKey": secretKey, "name": "test"}
	if err := garageCall(ctx, api+"/ImportKey", key, nil); err != nil {
		return err
	}
	var bucket struct{ ID string }
	if err := garageCall(ctx, api+"/CreateBucket", map[string]string{"globalAlias": garageBucket}, &bucket); err != nil {
		return err
	}
	return garageCall(ctx, api+"/AllowBucketKey", map[string]any{
		"bucketId": bucket.ID, "accessKeyId": accessKey,
		"permissions": map[string]bool{"read": true, "write": true, "owner": true},
	}, nil)
}

// garageCall GETs url (or POSTs body as JSON when not nil) and decodes the answer into out.
func garageCall(ctx context.Context, url string, body, out any) error {
	method, payload := http.MethodGet, []byte(nil)
	if body != nil {
		method = http.MethodPost
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+garageToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("garage: %s: %s", url, res.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Start returns the settings and the bucket of the Garage shared by the tests of a binary, or of the
// S3 given by S3_TEST_* env vars. It skips the test in -short mode.
func Start(t testing.TB) (s3x.Config, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	cfg := s3x.Config{
		Endpoint: os.Getenv("S3_TEST_ENDPOINT"), Region: envOr("S3_TEST_REGION", "garage"),
		AccessKey: envOr("S3_TEST_ACCESS_KEY", "GK0123456789abcdef01234567"),
		SecretKey: envOr("S3_TEST_SECRET_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
	}
	if cfg.Endpoint == "" {
		u, err := sharedGarage(cfg.AccessKey, cfg.SecretKey)
		if err != nil {
			t.Fatalf("start garage: %v", err)
		}
		cfg.Endpoint = u
	}
	cfg.PublicEndpoint = cfg.Endpoint
	return cfg, envOr("S3_TEST_BUCKET", garageBucket)
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
