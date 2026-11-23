package testenv

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

func status(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return problem.From(err).Status
}

func TestAuthz(t *testing.T) {
	a := NewAuthz()
	a.Grant(Treasurer, access.InvoiceRead, authzclient.Scope{Sites: []string{"paris"}})
	a.Grant(Member, access.InvoiceRead, authzclient.Scope{Projects: []string{"p1"}, IDs: []string{"inv1"}})
	a.Grant("*", access.QuoteRead, authzclient.Scope{All: true})
	inv := func(site, id string) arn.ARN { return access.ARN(access.TypeInvoice, site, id) }

	tests := []struct {
		name    string
		ctx     context.Context
		perm    string
		target  arn.ARN
		parents []arn.ARN
		want    int
	}{
		{"site", As(Treasurer), access.InvoiceRead, inv("paris", "x"), nil, http.StatusOK},
		{"other site", As(Treasurer), access.InvoiceRead, inv("lyon", "x"), nil, http.StatusForbidden},
		{"id", As(Member), access.InvoiceRead, inv("lyon", "inv1"), nil, http.StatusOK},
		{"project", As(Member), access.InvoiceRead, inv("lyon", "x"), access.Parents("lyon", "p1"), http.StatusOK},
		{"other project", As(Member), access.InvoiceRead, inv("lyon", "x"), access.Parents("lyon", "p2"), http.StatusForbidden},
		{"wildcard target", As(Member), access.InvoiceRead, inv("lyon", arn.Wildcard), nil, http.StatusForbidden},
		{"everyone", As(Stranger), access.QuoteRead, inv("lyon", "x"), nil, http.StatusOK},
		{"no grant", As(Stranger), access.InvoiceRead, inv("paris", "x"), nil, http.StatusForbidden},
		{"anonymous", context.Background(), access.QuoteRead, inv("paris", "x"), nil, http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := status(a.Check(tc.ctx, tc.perm, tc.target, tc.parents...)); got != tc.want {
				t.Fatalf("status %d, want %d", got, tc.want)
			}
		})
	}

	errs, err := a.CheckMany(As(Member), []authzclient.Item{
		{Permission: access.InvoiceRead, Target: inv("lyon", "inv1")},
		{Permission: access.InvoiceRead, Target: inv("lyon", "x")},
	})
	if err != nil || len(errs) != 2 || errs[0] != nil || status(errs[1]) != http.StatusForbidden || a.Batches != 1 {
		t.Fatalf("check many: %v %v %d", errs, err, a.Batches)
	}
	if s, err := a.Lookup(As(Treasurer), access.InvoiceRead); err != nil || len(s.Sites) != 1 {
		t.Fatalf("lookup: %+v %v", s, err)
	}

	a.Fail = true
	if status(a.Check(As(Treasurer), access.InvoiceRead, inv("paris", "x"))) != http.StatusServiceUnavailable {
		t.Fatal("failing check")
	}
	if _, err := a.CheckMany(As(Treasurer), nil); status(err) != http.StatusServiceUnavailable {
		t.Fatalf("failing check many: %v", err)
	}
	if _, err := a.Lookup(As(Treasurer), access.InvoiceRead); status(err) != http.StatusServiceUnavailable {
		t.Fatalf("failing lookup: %v", err)
	}
}

func TestFilesAndOrg(t *testing.T) {
	ctx := context.Background()
	f := &Files{}
	id, err := f.Upload(ctx, "owner", []string{"p"}, "a.pdf", "invoice", []byte("%PDF"))
	if err != nil || id == "" || f.Count() != 1 || f.Uploads[0].Name != "a.pdf" {
		t.Fatalf("upload: %v %+v", err, f.Uploads)
	}
	f.Fail = true
	if _, err := f.Upload(ctx, "owner", nil, "b.pdf", "invoice", nil); status(err) != http.StatusServiceUnavailable || f.Count() != 1 {
		t.Fatalf("failing upload: %v", err)
	}

	o := &Org{Err: errors.New("authz down")}
	if _, err := o.Organization(ctx); err == nil {
		t.Fatal("org error")
	}
	c := &Clock{}
	c.Set(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if c.Now().Year() != 2027 {
		t.Fatal("clock")
	}
	if p := principal.FromContext(Service()); p.Kind != principal.KindService {
		t.Fatalf("service principal: %+v", p)
	}
}

func TestEnvFixtures(t *testing.T) {
	e := New(t)
	if Logger() == nil || e.Clock.Now().IsZero() {
		t.Fatal("env not wired")
	}
	company, person := e.Company(t), e.Individual(t)
	if company.ID == "" || person.ID == "" {
		t.Fatal("parties")
	}
	if got := e.Published(t, "finance.customer.v1", "finance.customer.created"); len(got) != 2 {
		t.Fatalf("customer events: %d", len(got))
	}
	draft := e.Draft(t, company.ID, "")
	if draft.Status != invoice.StatusDraft || len(draft.Lines) != 2 {
		t.Fatalf("draft: %+v", draft)
	}
	issued := e.Issued(t, person.ID, Line("Atelier", 1, 1000, 2000))
	if issued.Status != invoice.StatusIssued || issued.Number == "" {
		t.Fatalf("issued: %+v", issued)
	}
	if len(e.Audits(t, "finance.invoice.issue")) != 1 || len(e.RawOutbox(t)) == 0 {
		t.Fatal("outbox")
	}
}
