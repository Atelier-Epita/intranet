package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Key is an issued device API key; Secret is only set on creation and rotation.
type Key struct {
	ID     string `json:"id"`
	Prefix string `json:"prefix"`
	Secret string `json:"key"`
}

// Keys manages device API keys through the authz internal API as the devices service principal.
type Keys struct {
	BaseURL string
	HTTP    *http.Client
	Signer  Signer
}

func (k *Keys) do(ctx context.Context, method, path string, in, out any) error {
	tok, err := ServiceToken(k.Signer, ctx)
	if err != nil {
		return problem.Internal(err)
	}
	return callJSON(ctx, k.HTTP, "authorization service", method, join(k.BaseURL, path), tok, in, out)
}

func keysPath(deviceID string) string {
	return "/internal/v1/devices/" + url.PathEscape(deviceID) + "/api-keys"
}

// Create issues a key for the device.
func (k *Keys) Create(ctx context.Context, deviceID, name string) (Key, error) {
	var out Key
	err := k.do(ctx, http.MethodPost, keysPath(deviceID), map[string]any{"name": name}, &out)
	return out, err
}

// Rotate replaces the secret of a key.
func (k *Keys) Rotate(ctx context.Context, deviceID, keyID string) (Key, error) {
	var out Key
	err := k.do(ctx, http.MethodPost, keysPath(deviceID)+"/"+url.PathEscape(keyID)+"/rotate", nil, &out)
	return out, err
}

// RevokeAll revokes every key of the device.
func (k *Keys) RevokeAll(ctx context.Context, deviceID string) error {
	return k.do(ctx, http.MethodDelete, keysPath(deviceID), nil, nil)
}
