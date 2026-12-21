package link

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxPathLength bounds a shared path (path, query and fragment).
const MaxPathLength = 2048

// appPath accepts intranet paths only, as the web post-login redirect does (lib/redirect.ts).
var appPath = regexp.MustCompile(`^/app(/|\?|#|$)`)

// NormalizePath checks that raw is a same-origin intranet path and returns it unchanged. Anything
// that could leave the site (scheme, host, "//", backslashes, control characters) or point back to
// a short link is refused, so a short link can never become an open redirect.
func NormalizePath(raw string) (string, error) {
	invalid := problem.Validation(map[string]string{"path": "must be an intranet path starting with /app"})
	if raw == "" || len(raw) > MaxPathLength || !appPath.MatchString(raw) || strings.ContainsAny(raw, `\`) {
		return "", invalid
	}
	for _, r := range raw {
		if r <= ' ' || r == 0x7f {
			return "", invalid
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" || u.User != nil {
		return "", invalid
	}
	if p := u.EscapedPath(); p == "/app/s" || strings.HasPrefix(p, "/app/s/") {
		return "", problem.Validation(map[string]string{"path": "cannot point to another short link"})
	}
	return raw, nil
}
