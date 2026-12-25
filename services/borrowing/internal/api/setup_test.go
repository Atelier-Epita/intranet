package api

import (
	"bytes"
	"io"
	"mime/multipart"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

const admin = testenv.Admin

type testAPI struct {
	*testkit.API
	t     *testing.T
	env   *testenv.Env
	authz *testkit.Authz
}

// newAPI grants every permission to admin. The user suffix "+" adds a recent passkey validation to
// the testkit ones; "svc:<name>" is a service.
func newAPI(t *testing.T) *testAPI {
	t.Helper()
	x := &testAPI{t: t, env: testenv.New(t), authz: testkit.NewAuthz(PermReadAll)}
	// Site grants reach a resource through its parents only: persons belong to several sites.
	x.authz.Covers = func(s authzclient.Scope, target arn.ARN, parents []arn.ARN) bool {
		inSite := slices.ContainsFunc(parents, func(p arn.ARN) bool { return p.Service == "settings" && slices.Contains(s.Sites, p.Site) })
		s.Sites = nil
		return inSite || testkit.Covers(s, target, parents)
	}
	for _, p := range []string{PermRead, PermCreate, PermUpdate, PermApprove, PermReadAll, PermIdentityRead, PermPersonManage} {
		x.authz.Grant(admin, p, authzclient.Scope{All: true})
	}
	h := &Handler{Sheets: x.env.Sheets, Persons: x.env.Persons, Vision: x.env.Sheets.Vision, Authz: x.authz,
		MaxPhotoBytes: testenv.MaxPhotoBytes, Now: x.env.Clock.Now}
	x.API = testkit.NewAPI(t, h.Register)
	x.User = func(user string) principal.Principal {
		if name, ok := strings.CutPrefix(user, "svc:"); ok {
			return principal.Principal{ID: name, Kind: principal.KindService}
		}
		id, steppedUp := strings.CutSuffix(user, "+")
		p := testkit.User(id)
		if steppedUp {
			p.ACR, p.AuthTime = StepUpACR, x.env.Clock.Now().Add(-time.Minute)
		}
		return p
	}
	return x
}

// form builds a multipart body with fields and one optional file.
func form(fields map[string]string, fileField string, data []byte) (contentType string, body io.Reader) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if fileField != "" {
		w, _ := mw.CreateFormFile(fileField, "photo.jpg")
		_, _ = w.Write(data)
	}
	_ = mw.Close()
	return mw.FormDataContentType(), &b
}
