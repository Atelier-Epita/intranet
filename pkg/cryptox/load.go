package cryptox

import "github.com/Atelier-Epita/intranet/pkg/config"

// KEKSettings selects where the KEK comes from: "env" (CRYPTO_KEK base64) or "barbican".
type KEKSettings struct {
	Source           string
	EnvKey           string
	BarbicanAuthURL  string
	BarbicanCredID   string
	BarbicanSecret   string
	BarbicanRegion   string
	BarbicanSecretID string
}

// LoadKEKSettings reads the CRYPTO_* env vars.
func LoadKEKSettings(l *config.Loader) KEKSettings {
	s := KEKSettings{Source: l.String("CRYPTO_KEK_SOURCE", "env")}
	switch s.Source {
	case "barbican":
		s.BarbicanAuthURL = l.Require("OS_AUTH_URL")
		s.BarbicanCredID = l.Require("OS_APPLICATION_CREDENTIAL_ID")
		s.BarbicanSecret = l.Require("OS_APPLICATION_CREDENTIAL_SECRET")
		s.BarbicanRegion = l.String("OS_REGION_NAME", "")
		s.BarbicanSecretID = l.Require("CRYPTO_KEK_BARBICAN_SECRET_ID")
	default:
		s.EnvKey = l.Require("CRYPTO_KEK")
	}
	return s
}
