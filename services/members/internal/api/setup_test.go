package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

const admin = "00000000-0000-4000-8000-000000000001"

// fakeAuthz grants permissions per user; "*" grants to everyone.
type fakeAuthz struct {
	mu    sync.Mutex
	perms map[string]map[string]bool
}

func (f *fakeAuthz) allowed(ctx context.Context, perm string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	uid := principal.FromContext(ctx).ID
	return f.perms[uid][perm] || f.perms["*"][perm]
}

func (f *fakeAuthz) grant(user string, perms ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.perms[user] == nil {
		f.perms[user] = map[string]bool{}
	}
	for _, p := range perms {
		f.perms[user][p] = true
	}
}

func (f *fakeAuthz) Check(ctx context.Context, perm string, _ arn.ARN, _ ...arn.ARN) error {
	if f.allowed(ctx, perm) {
		return nil
	}
	return problem.Forbidden("permission denied")
}

func (f *fakeAuthz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	return authzclient.Scope{All: f.allowed(ctx, perm)}, nil
}

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *fakeAuthz
	h     http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	az := &fakeAuthz{perms: map[string]map[string]bool{}}
	s := httpx.New(config.Common{Service: "members", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		if u := c.GetHeader("X-Test-User"); u != "" {
			kind := principal.KindUser
			if k := c.GetHeader("X-Test-Kind"); k != "" {
				kind = principal.Kind(k)
			}
			p := principal.Principal{ID: u, Kind: kind}
			if o := c.GetHeader("X-Test-Owner"); o != "" {
				p.Kind, p.OwnerKind, p.OwnerID = principal.KindAPIKey, principal.OwnerUser, o
			}
			c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
		}
		c.Next()
	})
	(&api.Handler{Members: env.Members, Membership: env.Membership, Trainings: env.Trainings, History: env.History,
		Authz: az}).Register(s.Engine)
	return &harness{t: t, env: env, authz: az, h: s.Engine}
}

func (h *harness) req(method, path, user string, body any, headers ...string) *httptest.ResponseRecorder {
	var rd io.Reader
	if b, ok := body.([]byte); ok {
		rd = bytes.NewReader(b)
	} else if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	r := httptest.NewRequest(method, path, rd)
	r.Header.Set("Content-Type", "application/json")
	if user != "" {
		r.Header.Set("X-Test-User", user)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	return w
}

func (h *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	h.t.Helper()
	if w.Code != status {
		h.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			h.t.Fatalf("decode: %v %s", err, w.Body)
		}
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
	return h.req(http.MethodPost, path, user, buf.Bytes(), "Content-Type", mw.FormDataContentType())
}

type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
