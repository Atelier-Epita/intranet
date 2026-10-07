// Package location manages the per-site location tree (materialised paths) and its node types.
package location

import (
	"regexp"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Location is a node of a site tree. Path lists the IDs from the root to the node: "/<root>/.../<id>/".
type Location struct {
	ID          string    `bson:"_id" json:"id"`
	SiteID      string    `bson:"site_id" json:"site_id"`
	ParentID    string    `bson:"parent_id" json:"parent_id,omitempty"`
	Type        string    `bson:"type" json:"type"`
	Name        string    `bson:"name" json:"name"`
	NameKey     string    `bson:"name_key" json:"-"`
	Description string    `bson:"description,omitempty" json:"description,omitempty"`
	Path        string    `bson:"path" json:"path"`
	Depth       int       `bson:"depth" json:"depth"`
	SearchTerms []string  `bson:"search_terms" json:"-"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// Ref is a short reference to a location (breadcrumbs).
type Ref struct {
	ID   string `bson:"_id" json:"id"`
	Name string `bson:"name" json:"name"`
	Type string `bson:"type" json:"type"`
}

// View is a location with its ancestors (root first).
type View struct {
	Location
	Ancestors []Ref `json:"ancestors"`
}

// Input describes a location to create.
type Input struct {
	SiteID      string `json:"site_id"`
	ParentID    string `json:"parent_id"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Patch is a partial update; nil fields are unchanged.
type Patch struct {
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	Description *string `json:"description"`
}

// MaxDepth bounds the tree depth.
const MaxDepth = 12

// ARN returns the resource identifier of a location.
func ARN(site, id string) arn.ARN { return arn.New("inventory", site, "location", id) }

// SiteParent returns the site ARN passed as authz parent.
func SiteParent(site string) arn.ARN { return arn.New("settings", site, "site", site) }

var (
	// SiteRe validates site identifiers.
	SiteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	keyRe  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
)

// IDsOf returns the IDs of a materialised path, root first.
func IDsOf(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}

type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, tag string) {
	if !ok {
		f[field] = tag
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return problem.Validation(f)
}

// validName rejects "/" which separates names in CSV paths.
func validName(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && len([]rune(s)) <= 100 && !strings.Contains(s, "/")
}

// Validate checks an input (type and parent existence are checked by the service).
func (in Input) Validate() error {
	f := fieldErrors{}
	f.check(SiteRe.MatchString(in.SiteID), "site_id", "site")
	f.check(keyRe.MatchString(in.Type), "type", "required")
	f.check(validName(in.Name), "name", "required")
	f.check(len(in.ParentID) <= 64, "parent_id", "max")
	f.check(len([]rune(in.Description)) <= 1000, "description", "max")
	return f.err()
}

// Validate checks a patch.
func (p Patch) Validate() error {
	f := fieldErrors{}
	if p.Name != nil {
		f.check(validName(*p.Name), "name", "required")
	}
	if p.Type != nil {
		f.check(keyRe.MatchString(*p.Type), "type", "required")
	}
	if p.Description != nil {
		f.check(len([]rune(*p.Description)) <= 1000, "description", "max")
	}
	return f.err()
}

var (
	errNotFound       = problem.NotFound("location_not_found", "location not found")
	errParentNotFound = problem.Validation(map[string]string{"parent_id": "not_found"})
	errDuplicate      = problem.Conflict("location_exists", "a sibling location already has this name")
	errNotEmpty       = problem.Conflict("location_not_empty", "location still holds sub-locations or items")
	errCycle          = problem.Validation(map[string]string{"parent_id": "cycle"})
	errTooDeep        = problem.Validation(map[string]string{"parent_id": "too_deep"})
)

func unavailable(err error) error { return problem.Unavailable("location store unavailable").Wrap(err) }
