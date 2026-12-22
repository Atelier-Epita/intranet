package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
)

// Org fakes the authz organisation settings.
type Org struct {
	Org clients.Organization
	Err error
}

// Organization implements invoice.Organization.
func (o *Org) Organization(context.Context) (clients.Organization, error) { return o.Org, o.Err }

// Upload is a stored file.
type Upload struct {
	ID, Owner, Name, Purpose string
	Parents                  []string
	Data                     []byte
}

// Files fakes the files service.
type Files struct {
	mu      sync.Mutex
	Uploads []Upload
	Fail    bool
}

// Upload implements invoice.Files.
func (f *Files) Upload(_ context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Fail {
		return "", problem.Unavailable("files unavailable")
	}
	u := Upload{ID: ids.New(), Owner: owner, Parents: parents, Name: name, Purpose: purpose, Data: data}
	f.Uploads = append(f.Uploads, u)
	return u.ID, nil
}

// Authz adds the batch checks to the shared fake.
type Authz struct {
	*testkit.Authz
	// Batches counts CheckMany calls.
	Batches int
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{Authz: testkit.NewAuthz()} }

// CheckMany implements api.Authorizer.
func (a *Authz) CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error) {
	if a.Fail {
		return nil, problem.Unavailable("authorization service unavailable")
	}
	a.Batches++
	out := make([]error, len(items))
	for i, it := range items {
		out[i] = a.Check(ctx, it.Permission, it.Target, it.Parents...)
	}
	return out, nil
}
