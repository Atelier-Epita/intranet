// Package training manages training types and member validations (indicative only: no tool lock).
package training

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Event types published on members.training.v1.
const (
	EventTypeCreated = "members.training.type_created"
	EventTypeUpdated = "members.training.type_updated"
	EventTypeDeleted = "members.training.type_deleted"
	EventValidated   = "members.training.validated"
	EventRevoked     = "members.training.revoked"
)

// Type is a configurable training. Tool and category IDs are free references to inventory.
type Type struct {
	ID           string     `bson:"_id" json:"id"`
	Version      int64      `bson:"version" json:"-"`
	Name         string     `bson:"name" json:"name"`
	Description  string     `bson:"description" json:"description"`
	ToolIDs      []string   `bson:"tool_ids" json:"tool_ids"`
	CategoryIDs  []string   `bson:"category_ids" json:"category_ids"`
	ValidityDays int        `bson:"validity_days" json:"validity_days,omitempty"`
	Site         string     `bson:"site,omitempty" json:"site,omitempty"`
	CreatedAt    time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// TypeInput creates or replaces a training type.
type TypeInput struct {
	Name         string   `json:"name" binding:"required,max=96"`
	Description  string   `json:"description" binding:"max=2000"`
	ToolIDs      []string `json:"tool_ids" binding:"max=100,dive,min=1,max=64"`
	CategoryIDs  []string `json:"category_ids" binding:"max=100,dive,min=1,max=64"`
	ValidityDays int      `json:"validity_days" binding:"min=0,max=3650"`
	Site         string   `json:"site"`
}

// TypeData is the payload of training type events.
type TypeData struct {
	Name         string   `bson:"name" json:"name"`
	ToolIDs      []string `bson:"tool_ids" json:"tool_ids"`
	CategoryIDs  []string `bson:"category_ids" json:"category_ids"`
	ValidityDays int      `bson:"validity_days" json:"validity_days"`
	Site         string   `bson:"site,omitempty" json:"site,omitempty"`
}

// Service handles trainings.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// ARN identifies a training type.
func ARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "training", id) }

// Parents returns the site parent of a training type, if any.
func (t Type) Parents() []arn.ARN {
	if t.Site == "" {
		return nil
	}
	return []arn.ARN{arn.New("settings", t.Site, "site", t.Site)}
}

var errTypeNotFound = problem.NotFound("training_not_found", "training type not found")

func unavailable(err error) error { return problem.Unavailable("training store unavailable").Wrap(err) }

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func (s *Service) commit(ctx context.Context, aggType, id, action, resource string, expected int64, state any,
	coll *mongo.Collection, ch eventstore.Change) (int64, error) {
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: aggType, AggregateID: id, ExpectedVersion: expected, Changes: []eventstore.Change{ch},
		State: state, StateColl: coll, Audit: []audit.Record{store.Record(ctx, action, resource)},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return 0, problem.Conflict("concurrent_modification", "modified concurrently, retry")
	}
	if err != nil {
		return 0, unavailable(err)
	}
	return v, nil
}

// GetType returns a training type that is not deleted.
func (s *Service) GetType(ctx context.Context, id string) (Type, error) {
	t, found, err := store.Get[Type](ctx, s.Store.TrainingTypes, id)
	switch {
	case err != nil:
		return t, unavailable(err)
	case !found || t.DeletedAt != nil:
		return t, errTypeNotFound
	}
	return t, nil
}

// ListTypes returns training types by ID.
func (s *Service) ListTypes(ctx context.Context, after string, limit int) ([]Type, error) {
	out, err := store.Page[Type](ctx, s.Store.TrainingTypes, mongox.NotDeleted(bson.D{}), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

func (t *Type) apply(in TypeInput) TypeData {
	t.Name, t.Description, t.ToolIDs, t.CategoryIDs = in.Name, in.Description, nonNil(in.ToolIDs), nonNil(in.CategoryIDs)
	t.ValidityDays, t.Site = in.ValidityDays, in.Site
	return TypeData{Name: t.Name, ToolIDs: t.ToolIDs, CategoryIDs: t.CategoryIDs, ValidityDays: t.ValidityDays, Site: t.Site}
}

var siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func (in TypeInput) validate() error {
	if in.Site != "" && !siteRe.MatchString(in.Site) {
		return problem.Validation(map[string]string{"site": "site"})
	}
	return nil
}

// CreateType adds a training type.
func (s *Service) CreateType(ctx context.Context, in TypeInput) (Type, error) {
	if err := in.validate(); err != nil {
		return Type{}, err
	}
	now := s.now()
	t := Type{ID: ids.New(), CreatedAt: now, UpdatedAt: now}
	d := t.apply(in)
	v, err := s.commit(ctx, "training_type", t.ID, "members.training.create", ARN(t.ID).String(), 0, &t,
		s.Store.TrainingTypes, eventstore.Change{Type: EventTypeCreated, Data: d})
	t.Version = v
	return t, err
}

// UpdateType replaces a training type.
func (s *Service) UpdateType(ctx context.Context, id string, in TypeInput) (Type, error) {
	if err := in.validate(); err != nil {
		return Type{}, err
	}
	t, err := s.GetType(ctx, id)
	if err != nil {
		return t, err
	}
	d := t.apply(in)
	t.UpdatedAt = s.now()
	v, err := s.commit(ctx, "training_type", id, "members.training.update", ARN(id).String(), t.Version, &t,
		s.Store.TrainingTypes, eventstore.Change{Type: EventTypeUpdated, Data: d})
	t.Version = v
	return t, err
}

// DeleteType soft deletes a training type; existing validations are kept.
func (s *Service) DeleteType(ctx context.Context, id string) error {
	t, err := s.GetType(ctx, id)
	if err != nil {
		return err
	}
	now := s.now()
	t.DeletedAt, t.UpdatedAt = &now, now
	_, err = s.commit(ctx, "training_type", id, "members.training.delete", ARN(id).String(), t.Version, &t,
		s.Store.TrainingTypes, eventstore.Change{Type: EventTypeDeleted, Data: TypeData{Name: t.Name, ToolIDs: t.ToolIDs,
			CategoryIDs: t.CategoryIDs, ValidityDays: t.ValidityDays, Site: t.Site}})
	return err
}
