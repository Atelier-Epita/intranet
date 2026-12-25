package file

import (
	"regexp"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxParents bounds the parents passed with a file.
const MaxParents = 4

// globalSite replaces the "*" site of global owners in object keys.
const globalSite = "global"

var keySegmentRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// Access is a validated owner with the parents named by the uploader. Only the service holding the owner
// knows its real parents: these ones are kept and forwarded to its delegate, never used to grant access.
type Access struct {
	Owner   arn.ARN
	Parents []arn.ARN
}

func invalid(field, reason string) error { return problem.Validation(map[string]string{field: reason}) }

// ParseAccess validates an owner ARN and its parents. The owner site parent is always added;
// other parents must be the owner site or a project of the same site.
func ParseAccess(owner string, parents []string) (Access, error) {
	o, err := arn.Parse(owner)
	if err != nil || len(o.Path) == 0 || o.Descendants || o.Leaf().ID == arn.Wildcard || o.Service == "files" {
		return Access{}, invalid("owner", "invalid")
	}
	for _, s := range o.Path {
		if !keySegmentRe.MatchString(s.ID) {
			return Access{}, invalid("owner", "invalid")
		}
	}
	if len(parents) > MaxParents {
		return Access{}, invalid("parents", "max")
	}
	a := Access{Owner: o}
	seen := map[string]bool{}
	add := func(p arn.ARN) {
		if s := p.String(); !seen[s] {
			seen[s] = true
			a.Parents = append(a.Parents, p)
		}
	}
	if o.Site != arn.Wildcard {
		add(arn.Site(o.Site))
	}
	for _, raw := range parents {
		p, err := arn.Parse(raw)
		if err != nil || p.IsPattern() || !allowedParent(o, p) {
			return Access{}, invalid("parents", "invalid")
		}
		add(p)
	}
	return a, nil
}

// allowedParent accepts the owner site and projects of the owner site.
func allowedParent(owner, p arn.ARN) bool {
	if owner.Site == arn.Wildcard || p.Site != owner.Site || len(p.Path) != 1 {
		return false
	}
	leaf := p.Leaf()
	return p.String() == arn.Site(owner.Site).String() ||
		p.Service == "projects" && leaf.Type == "project" && keySegmentRe.MatchString(leaf.ID)
}

// Permission derives the permission needed on the owner: <service>.<type>.read / .update,
// projects.file.read / .write for project resources. Unknown permissions are denied.
func Permission(owner arn.ARN, write bool) (string, error) {
	name := owner.Service + "." + owner.Leaf().Type
	switch {
	case owner.Service == "projects" && write:
		name = "projects.file.write"
	case owner.Service == "projects":
		name = "projects.file.read"
	case write:
		name += ".update"
	default:
		name += ".read"
	}
	if _, ok := catalog.Get(name); !ok {
		return "", problem.Forbidden("files cannot be attached to this resource")
	}
	return name, nil
}

// ownerDecides lists the owner types whose rule is stricter than the permission derived from the ARN: private
// events need their full view, production items their own permissions, borrowing sheets and the documents of finance
// depend on their state.
var ownerDecides = map[string]bool{"events.event": true, "projects.item": true, "borrowing.sheet": true,
	"finance.invoice": true, "finance.quote": true}

// ownerDeletes lists the owner types whose service decides each deletion, knowing the file. The delegates of the
// others only know reads and writes.
var ownerDeletes = map[string]bool{"borrowing.sheet": true, "borrowing.signature": true,
	"finance.invoice": true, "finance.quote": true, "finance.purchase": true, "finance.expense": true}

// ownerType returns "<service>.<type>" of the owner.
func (a Access) ownerType() string { return a.Owner.Service + "." + a.Owner.Leaf().Type }

// Strings returns the parents as strings.
func (a Access) Strings() []string {
	out := make([]string, len(a.Parents))
	for i, p := range a.Parents {
		out[i] = p.String()
	}
	return out
}

// keyPrefix returns "<service>/<site>/<type>/<owner id>/<file id>".
func (a Access) keyPrefix(fileID string) string {
	site := a.Owner.Site
	if site == arn.Wildcard {
		site = globalSite
	}
	leaf := a.Owner.Leaf()
	return a.Owner.Service + "/" + site + "/" + leaf.Type + "/" + leaf.ID + "/" + fileID
}

// accessOf rebuilds the access of a stored file.
func accessOf(f File) (Access, error) {
	o, err := arn.Parse(f.Owner)
	if err != nil {
		return Access{}, err
	}
	a := Access{Owner: o}
	for _, raw := range f.Parents {
		p, err := arn.Parse(raw)
		if err != nil {
			return Access{}, err
		}
		a.Parents = append(a.Parents, p)
	}
	return a, nil
}
