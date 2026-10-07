// Package barbican loads the key encryption key from OpenStack Barbican.
package barbican

import (
	"context"
	"fmt"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack"
	"github.com/gophercloud/gophercloud/v2/openstack/keymanager/v1/secrets"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

// Config holds Keystone application credentials and the KEK secret ID.
type Config struct {
	AuthURL      string
	CredentialID string
	Secret       string
	Region       string
	SecretID     string
}

// LoadKEK fetches the 32-byte KEK payload stored in Barbican.
func LoadKEK(ctx context.Context, cfg Config) (*cryptox.AESKEK, error) {
	provider, err := openstack.AuthenticatedClient(ctx, gophercloud.AuthOptions{
		IdentityEndpoint:            cfg.AuthURL,
		ApplicationCredentialID:     cfg.CredentialID,
		ApplicationCredentialSecret: cfg.Secret,
	})
	if err != nil {
		return nil, fmt.Errorf("barbican: authenticate: %w", err)
	}
	client, err := openstack.NewKeyManagerV1(provider, gophercloud.EndpointOpts{Region: cfg.Region})
	if err != nil {
		return nil, fmt.Errorf("barbican: client: %w", err)
	}
	payload, err := secrets.GetPayload(ctx, client, cfg.SecretID, nil).Extract()
	if err != nil {
		return nil, fmt.Errorf("barbican: get secret: %w", err)
	}
	return cryptox.NewAESKEK(payload)
}

// Load returns the KEK selected by settings ("env" or "barbican").
func Load(ctx context.Context, s cryptox.KEKSettings) (*cryptox.AESKEK, error) {
	if s.Source == "barbican" {
		return LoadKEK(ctx, Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion, SecretID: s.BarbicanSecretID})
	}
	return cryptox.NewAESKEKFromBase64(s.EnvKey)
}
