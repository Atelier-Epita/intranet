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
	client, err := connect(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return fetch(ctx, client, cfg.SecretID)
}

func connect(ctx context.Context, cfg Config) (*gophercloud.ServiceClient, error) {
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
	return client, nil
}

func fetch(ctx context.Context, client *gophercloud.ServiceClient, secretID string) (*cryptox.AESKEK, error) {
	payload, err := secrets.GetPayload(ctx, client, secretID, nil).Extract()
	if err != nil {
		return nil, fmt.Errorf("barbican: get secret: %w", err)
	}
	return cryptox.NewAESKEK(payload)
}

// Load returns the KEK selected by settings ("env" or "barbican"), with the decrypt-only ones.
func Load(ctx context.Context, s cryptox.KEKSettings) (*cryptox.AESKEK, error) {
	load, active := cryptox.NewAESKEKFromBase64, s.EnvKey
	if s.Source == "barbican" {
		client, err := connect(ctx, Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion})
		if err != nil {
			return nil, err
		}
		load = func(id string) (*cryptox.AESKEK, error) { return fetch(ctx, client, id) }
		active = s.BarbicanSecretID
	}
	kek, err := load(active)
	if err != nil {
		return nil, err
	}
	var others []*cryptox.AESKEK
	for _, key := range s.DecryptOnly() {
		o, err := load(key)
		if err != nil {
			return nil, fmt.Errorf("decrypt-only KEK: %w", err)
		}
		others = append(others, o)
	}
	return kek.WithDecryptOnly(others...), nil
}
