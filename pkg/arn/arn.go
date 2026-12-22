// Package arn parses and matches resource identifiers.
//
// Format: atl:<service>:<site|*>:<type>/<id>[/<type>/<id>...][/*]
// A pattern may use "*" for the site, as the last id (every resource of that type)
// or as a trailing segment (the resource and all its sub-resources).
package arn

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const prefix = "atl"

// Wildcard matches any site or any resource ID.
const Wildcard = "*"

var segmentRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// ErrInvalid is returned for malformed identifiers.
var ErrInvalid = errors.New("arn: invalid identifier")

// Segment is one type/id pair of a resource path.
type Segment struct {
	Type string
	ID   string
}

// ARN identifies a resource or, with wildcards, a set of resources.
type ARN struct {
	Service string
	Site    string
	Path    []Segment
	// Descendants is set by a trailing "/*": the pattern covers sub-resources too.
	Descendants bool
}

// New builds an ARN from a service, site and alternating type/id values.
func New(service, site string, typeIDs ...string) ARN {
	a := ARN{Service: service, Site: site}
	for i := 0; i+1 < len(typeIDs); i += 2 {
		a.Path = append(a.Path, Segment{Type: typeIDs[i], ID: typeIDs[i+1]})
	}
	return a
}

// Site returns the ARN of a site, the authz parent of its resources.
func Site(site string) ARN { return New("settings", site, "site", site) }

// Project returns the ARN of a project.
func Project(site, id string) ARN { return New("projects", site, "project", id) }

// ValidSlug reports whether s is a valid site or service name.
func ValidSlug(s string) bool { return segmentRe.MatchString(s) }

// Parse parses s and validates its format.
func Parse(s string) (ARN, error) {
	parts := strings.SplitN(s, ":", 4)
	if len(parts) != 4 || parts[0] != prefix {
		return ARN{}, fmt.Errorf("%w: %q", ErrInvalid, s)
	}
	a := ARN{Service: parts[1], Site: parts[2]}
	if !segmentRe.MatchString(a.Service) || (a.Site != Wildcard && !segmentRe.MatchString(a.Site)) {
		return ARN{}, fmt.Errorf("%w: %q", ErrInvalid, s)
	}
	elems := strings.Split(parts[3], "/")
	if len(elems) > 2 && len(elems)%2 == 1 && elems[len(elems)-1] == Wildcard {
		a.Descendants = true
		elems = elems[:len(elems)-1]
	}
	if len(elems)%2 != 0 {
		return ARN{}, fmt.Errorf("%w: odd path %q", ErrInvalid, s)
	}
	for i := 0; i < len(elems); i += 2 {
		typ, id := elems[i], elems[i+1]
		last := i+2 == len(elems) && !a.Descendants
		if !segmentRe.MatchString(typ) || (id == Wildcard && !last) || (id != Wildcard && !validID(id)) {
			return ARN{}, fmt.Errorf("%w: segment %q/%q", ErrInvalid, typ, id)
		}
		a.Path = append(a.Path, Segment{Type: typ, ID: id})
	}
	return a, nil
}

func validID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	return !strings.ContainsAny(id, ":/* ")
}

// String formats the ARN.
func (a ARN) String() string {
	var b strings.Builder
	b.WriteString(prefix + ":" + a.Service + ":" + a.Site + ":")
	for i, s := range a.Path {
		if i > 0 {
			b.WriteByte('/')
		}
		b.WriteString(s.Type + "/" + s.ID)
	}
	if a.Descendants {
		b.WriteString("/" + Wildcard)
	}
	return b.String()
}

// IsPattern reports whether the ARN contains a wildcard.
func (a ARN) IsPattern() bool {
	if a.Site == Wildcard || a.Descendants {
		return true
	}
	return len(a.Path) > 0 && a.Path[len(a.Path)-1].ID == Wildcard
}

// Leaf returns the last segment.
func (a ARN) Leaf() Segment {
	if len(a.Path) == 0 {
		return Segment{}
	}
	return a.Path[len(a.Path)-1]
}

// Matches reports whether the pattern a covers the concrete resource r.
// A trailing "<type>/*" matches every resource of that type and their sub-resources.
func (a ARN) Matches(r ARN) bool {
	if a.Service != r.Service || (a.Site != Wildcard && a.Site != r.Site) {
		return false
	}
	if len(a.Path) > len(r.Path) {
		return false
	}
	for i, s := range a.Path {
		rs := r.Path[i]
		if s.Type != rs.Type {
			return false
		}
		if s.ID == Wildcard {
			return true
		}
		if s.ID != rs.ID {
			return false
		}
	}
	return a.Descendants || len(a.Path) == len(r.Path)
}
