package webhooks

import (
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

var discordHosts = []string{"discord.com", "discordapp.com", "canary.discord.com", "ptb.discord.com"}

// checkURL validates a webhook URL for kind and returns its displayable hint ("https://host").
// Plain HTTP is only accepted when allowHTTP (development).
func checkURL(kind, raw string, allowHTTP bool) (string, bool) {
	if len(raw) > 2048 {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return "", false
	}
	if u.Scheme != "https" && (u.Scheme != "http" || !allowHTTP) {
		return "", false
	}
	if kind == model.KindDiscord && (!slices.Contains(discordHosts, strings.ToLower(u.Hostname())) ||
		!strings.HasPrefix(u.Path, "/api/webhooks/")) {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

// checkTypes validates an organisation type filter: known types allowed on organisation webhooks.
func checkTypes(types []string) bool {
	if len(types) > 64 {
		return false
	}
	for _, id := range types {
		if t, ok := catalog.Get(id); !ok || !t.Org {
			return false
		}
	}
	return true
}

// newSecret returns a random signing secret.
func newSecret() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return "whsec_" + base64.RawURLEncoding.EncodeToString(b)
}

func validName(s string) bool { n := len(strings.TrimSpace(s)); return n >= 1 && n <= 100 }

func validKind(k string) bool { return k == model.KindDiscord || k == model.KindWebhook }

func validScope(s string) bool { return s == model.ScopeUser || s == model.ScopeOrganization }

func validLocale(l string) bool { return l == "" || slices.Contains(catalog.Locales, l) }

func uniq(ss []string) []string {
	out := []string{}
	for _, s := range ss {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
