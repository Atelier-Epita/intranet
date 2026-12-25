package schema

import (
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Subject is the subject of a tuple; Relation is set for usersets (role#member).
type Subject struct {
	Type     string
	ID       string
	Relation string
}

// Tuple is a Permify relationship.
type Tuple struct {
	Entity   Node
	Relation string
	Subject  Subject
}

// Key returns a canonical string form of t.
func (t Tuple) Key() string {
	s := t.Entity.Type + ":" + t.Entity.ID + "#" + t.Relation + "@" + t.Subject.Type + ":" + t.Subject.ID
	if t.Subject.Relation != "" {
		s += "#" + t.Subject.Relation
	}
	return s
}

// RoleSubject returns the userset of a role's members.
func RoleSubject(r model.Role) Subject {
	if r.Scope == model.ScopeProject {
		return Subject{Type: ProjectRole, ID: r.ID, Relation: Member}
	}
	return Subject{Type: Role, ID: r.ID, Relation: Member}
}

// SubjectOf returns the Permify subject of a user or API key.
func SubjectOf(kind model.SubjectKind, id string) Subject {
	if kind == model.SubjectAPIKey {
		return Subject{Type: APIKey, ID: id}
	}
	return Subject{Type: User, ID: id}
}

// GrantTuples returns the distinct tuples of grants held by subject, wildcards expanded. Invalid grants are skipped.
func GrantTuples(grants []model.Grant, subject Subject) []Tuple {
	var out []Tuple
	seen := map[string]bool{}
	for _, g := range ExpandAll(grants) {
		p, ok := catalog.Get(g.Permission)
		if !ok {
			continue
		}
		t, err := Resolve(p, g.Resource)
		if err != nil {
			continue
		}
		node, rel := t.Node(p)
		tuple := Tuple{Entity: node, Relation: rel, Subject: subject}
		if k := tuple.Key(); !seen[k] {
			seen[k] = true
			out = append(out, tuple)
		}
	}
	return out
}

// RoleTuples returns the grant tuples of a role.
func RoleTuples(r model.Role) []Tuple { return GrantTuples(r.Grants, RoleSubject(r)) }

// KeyTuples returns the direct grant tuples of an API key.
func KeyTuples(k model.APIKey) []Tuple {
	return GrantTuples(k.Grants, Subject{Type: APIKey, ID: k.ID})
}

// MembershipTuple returns the tuple making a subject member of a role.
func MembershipTuple(r model.Role, kind model.SubjectKind, id string) Tuple {
	s := RoleSubject(r)
	return Tuple{Entity: Node{Type: s.Type, ID: r.ID}, Relation: Member, Subject: SubjectOf(kind, id)}
}

// Diff returns the tuples of want missing from have, and of have missing from want.
func Diff(have, want []Tuple) (add, del []Tuple) {
	h, w := index(have), index(want)
	for k, t := range w {
		if _, ok := h[k]; !ok {
			add = append(add, t)
		}
	}
	for k, t := range h {
		if _, ok := w[k]; !ok {
			del = append(del, t)
		}
	}
	return add, del
}

func index(ts []Tuple) map[string]Tuple {
	m := make(map[string]Tuple, len(ts))
	for _, t := range ts {
		m[t.Key()] = t
	}
	return m
}
