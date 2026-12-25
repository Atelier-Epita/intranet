package api_test

import (
	"bytes"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/owndata"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

const admin = "00000000-0000-4000-8000-000000000001"

type harness struct {
	*testkit.API
	t     *testing.T
	env   *testenv.Env
	authz *testkit.Authz
}

// newHarness serves the API; the user "svc" is a service, see testkit.User for the others.
func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{t: t, env: testenv.New(t), authz: testkit.NewAuthz()}
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/projects" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"p1","name":"Vélos"}],"next_cursor":""}`))
	}))
	t.Cleanup(other.Close)
	h.API = testkit.NewAPI(t, func(r gin.IRouter) {
		(&api.Handler{Members: h.env.Members, Membership: h.env.Membership, Trainings: h.env.Trainings, Documents: h.env.Documents,
			History: h.env.History, Authz: h.authz,
			OwnData: owndata.New(owndata.URLs{Projects: other.URL}, slog.New(slog.DiscardHandler))}).Register(r)
	})
	h.User = func(user string) principal.Principal {
		if user == "svc" || user == "signatures" {
			return principal.Principal{ID: user, Kind: principal.KindService}
		}
		return testkit.User(user)
	}
	return h
}

// grant gives perms on everything to a principal ID.
func (h *harness) grant(id string, perms ...string) {
	for _, p := range perms {
		h.authz.Grant(id, p, authzclient.Scope{All: true})
	}
}

func (h *harness) upload(path, user, csv string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if csv != "" {
		fw, _ := mw.CreateFormFile("file", "members.csv")
		_, _ = fw.Write([]byte(csv))
	}
	_ = mw.Close()
	return h.Call(http.MethodPost, path, user, &buf, "Content-Type", mw.FormDataContentType())
}

type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
