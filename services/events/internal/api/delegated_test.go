package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// recordSigner records the principals it is asked to sign.
type recordSigner struct{ signed []principal.Principal }

func (s *recordSigner) Sign(p principal.Principal) (string, error) {
	s.signed = append(s.signed, p)
	return "token", nil
}

// TestFeedIsDelegated: the service never signs the owner of a feed as a user, which only the gateway may do.
func TestFeedIsDelegated(t *testing.T) {
	x := newHarness(t)
	x.seed()
	var issued token.Issued
	x.Expect(x.Call(http.MethodPost, "/v1/events/me/calendar-token", "u2", nil), http.StatusCreated, &issued)
	x.authz.Grant("u2", PermReadPrivate, authzclient.Scope{Sites: []string{"paris"}})
	s := &recordSigner{}
	x.h.Signer = s
	w := x.Call(http.MethodGet, "/v1/public/calendar/"+issued.Token+".ics", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Réunion bureau") {
		t.Fatalf("feed: %d", w.Code)
	}
	if len(s.signed) != 1 || s.signed[0] != principal.Delegated("events", "u2", s.signed[0].RequestID) {
		t.Fatalf("signed %+v", s.signed)
	}
}
