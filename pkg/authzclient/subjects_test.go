package authzclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

type subjectsFake struct {
	authzv1connect.UnimplementedAuthzServiceHandler
	fail bool
}

func (f *subjectsFake) LookupSubjects(_ context.Context, r *connect.Request[authzv1.LookupSubjectsRequest]) (*connect.Response[authzv1.LookupSubjectsResponse], error) {
	if f.fail || r.Msg.GetPrincipalToken() != "svc" || len(r.Msg.GetResource().GetParents()) != 1 {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	return connect.NewResponse(&authzv1.LookupSubjectsResponse{UserIds: []string{"u1"}, DefaultRole: true}), nil
}

func TestSubjects(t *testing.T) {
	f := &subjectsFake{}
	_, h := authzv1connect.NewAuthzServiceHandler(f)
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := New(srv.URL)
	ctx := principal.WithToken(principal.WithContext(context.Background(), principal.Principal{ID: "notifications", Kind: principal.KindService}), "svc")
	target, site := arn.New("inventory", "paris", "issue", "1"), arn.New("settings", "paris", "site", "paris")
	hs, err := c.Subjects(ctx, "inventory.issue.handle", target, site)
	if err != nil || len(hs.UserIDs) != 1 || !hs.DefaultRole {
		t.Fatalf("subjects: %+v %v", hs, err)
	}
	user := principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser})
	if _, err := c.Subjects(user, "x", target); problem.From(err).Status != http.StatusForbidden {
		t.Fatalf("user caller: %v", err)
	}
	f.fail = true
	if _, err := c.Subjects(ctx, "x", target, site); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
}
