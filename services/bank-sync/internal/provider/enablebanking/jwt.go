package enablebanking

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// jwtTTL is the lifetime of application tokens (Enable Banking accepts up to 24 h).
const jwtTTL = time.Hour

// token returns the application JWT (RS256, kid = application ID).
func token(appID string, key *rsa.PrivateKey, now time.Time) (string, error) {
	enc := base64.RawURLEncoding
	header, err := json.Marshal(map[string]string{"typ": "JWT", "alg": "RS256", "kid": appID})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{
		"iss": "enablebanking.com", "aud": "api.enablebanking.com",
		"iat": now.Unix(), "exp": now.Add(jwtTTL).Unix(),
	})
	if err != nil {
		return "", err
	}
	signing := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	sig, err := provider.SignRS256(key, []byte(signing))
	if err != nil {
		return "", err
	}
	return signing + "." + enc.EncodeToString(sig), nil
}
