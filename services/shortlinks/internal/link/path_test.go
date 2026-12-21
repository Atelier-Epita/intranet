package link

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestNormalizePath(t *testing.T) {
	for _, p := range []string{"/app", "/app/", "/app?x=1", "/app#top", "/app/search?q=dupont&types=member",
		"/app/members/0190", "/app/events/01J?view=week#d", "/app/sapin", "/app/search?q=%C3%A9t%C3%A9"} {
		if got, err := NormalizePath(p); err != nil || got != p {
			t.Errorf("NormalizePath(%q) = %q, %v", p, got, err)
		}
	}
	for _, p := range []string{"", "app", "/", "/apps", "/application", "//evil.test/app", "https://evil.test/app",
		"/app\\..\\x", "/app/ x", "/app/\tx", "/app/\x7f", "/app/s", "/app/s/abc", "/app/s?x", "/app/%zz",
		"/app/" + strings.Repeat("a", MaxPathLength)} {
		if _, err := NormalizePath(p); err == nil || problem.From(err).Status != http.StatusUnprocessableEntity {
			t.Errorf("NormalizePath(%q) accepted or wrong error: %v", p, err)
		}
	}
}
