// Package access turns the caller's authz scopes into per-type OpenSearch filters. Each type is
// visible through the LookupResources scope of its read permission (all / sites / projects /
// ids) plus the ACL rules of the owning service (private events, own sheets, project members).
package access

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// Permissions used by the filters.
const (
	PermMemberRead      = "members.member.read"
	PermItemRead        = "inventory.item.read"
	PermLocationRead    = "inventory.location.read"
	PermEventUpdate     = "events.event.update"
	PermEventManageAll  = "events.event.manage_all"
	PermEventPrivate    = "events.event.read_private"
	PermProjectRead     = "projects.project.read"
	PermProjectReadAll  = "projects.project.read_all"
	PermSheetRead       = "borrowing.sheet.read"
	PermSheetReadAll    = "borrowing.sheet.read_all"
	PermCustomerRead    = "finance.customer.read"
	PermSupplierRead    = "finance.supplier.read"
	PermQuoteRead       = "finance.quote.read"
	PermInvoiceRead     = "finance.invoice.read"
	PermPurchaseRead    = "finance.purchase.read"
	PermReindex         = "settings.organization.update"
	ownerFieldCreator   = "acl.creator_id"
	ownerFieldBorrower  = "acl.borrower_id"
	ownerFieldMembers   = "acl.member_ids"
	ownerFieldInvitees  = "acl.invitee_ids"
	fieldVisibility     = "acl.visibility"
	fieldReadPrivate    = "acl.read_private_holders"
	fieldInviteeRoles   = "acl.invitee_role_ids"
	fieldInviteeProject = "acl.invitee_project_role_ids"
)

// rule is the visibility rule of a type: the union of the scopes of perms (adminPerms too in
// admin mode) and the documents the user owns through owner fields.
type rule struct {
	perms, adminPerms []string
	owners            []string
}

var rules = map[string]rule{
	model.TypeItem:     {perms: []string{PermItemRead}},
	model.TypeLocation: {perms: []string{PermLocationRead}},
	model.TypeProject:  {perms: []string{PermProjectRead}, adminPerms: []string{PermProjectReadAll}, owners: []string{ownerFieldMembers}},
	model.TypeSheet:    {perms: []string{PermSheetRead}, adminPerms: []string{PermSheetReadAll}, owners: []string{ownerFieldBorrower, ownerFieldCreator}},
	model.TypeCustomer: {perms: []string{PermCustomerRead}},
	model.TypeSupplier: {perms: []string{PermSupplierRead}},
	model.TypeQuote:    {perms: []string{PermQuoteRead}},
	model.TypeInvoice:  {perms: []string{PermInvoiceRead}},
	model.TypePurchase: {perms: []string{PermPurchaseRead}, owners: []string{ownerFieldCreator}},
}

// Authz resolves the caller's scopes and roles (authzclient.Client).
type Authz interface {
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
	Roles(ctx context.Context) (authzclient.Roles, error)
}

// request caches the scopes of one request.
type request struct {
	p      principal.Principal
	scopes map[string]authzclient.Scope
	roles  authzclient.Roles
}

// Filters returns one filter per readable type of types (no filter: nothing readable).
func Filters(ctx context.Context, az Authz, types []string) ([]any, error) {
	r, err := load(ctx, az, types)
	if err != nil {
		return nil, err
	}
	var out []any
	for _, t := range types {
		if f := r.filter(t); f != nil {
			out = append(out, f)
		}
	}
	return out, nil
}

// perms returns the permissions a type rule needs for p.
func perms(p principal.Principal, t string) []string {
	switch t {
	case model.TypeMember:
		if p.Kind == principal.KindUser {
			return nil
		}
		return []string{PermMemberRead}
	case model.TypeEvent:
		ps := []string{PermEventUpdate, PermEventPrivate}
		if p.AdminMode {
			ps = append(ps, PermEventManageAll)
		}
		return ps
	}
	r := rules[t]
	if p.AdminMode {
		return append(append([]string{}, r.perms...), r.adminPerms...)
	}
	return r.perms
}

// load fetches every scope (and the roles when events are searched) concurrently.
func load(ctx context.Context, az Authz, types []string) (*request, error) {
	r := &request{p: principal.FromContext(ctx), scopes: map[string]authzclient.Scope{}}
	need := map[string]bool{}
	for _, t := range types {
		for _, perm := range perms(r.p, t) {
			need[perm] = true
		}
	}
	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	for perm := range need {
		g.Go(func() error {
			s, err := az.Lookup(gctx, perm)
			mu.Lock()
			r.scopes[perm] = s
			mu.Unlock()
			return err
		})
	}
	for _, t := range types {
		if t == model.TypeEvent {
			g.Go(func() (err error) {
				r.roles, err = az.Roles(gctx)
				return err
			})
			break
		}
	}
	return r, g.Wait()
}

// scope returns the union of the cached scopes of perms.
func (r *request) scope(perms []string) authzclient.Scope {
	var out authzclient.Scope
	for _, perm := range perms {
		s := r.scopes[perm]
		out.All = out.All || s.All
		out.Sites, out.Projects, out.IDs = append(out.Sites, s.Sites...), append(out.Projects, s.Projects...), append(out.IDs, s.IDs...)
	}
	return out
}
