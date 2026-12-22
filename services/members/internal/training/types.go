// Package training manages training types and member validations (indicative only: no tool lock).
package training

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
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
	Now   clock.Func
}

// ARN identifies a training type.
func ARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "training", id) }

// Parents returns the site parent of a training type, if any.
func (t Type) Parents() []arn.ARN {
	if t.Site == "" {
		return nil
	}
	return []arn.ARN{arn.Site(t.Site)}
}

var errTypeNotFound = problem.NotFound("training_not_found", "training type not found")

// unavailable maps a store failure to a 503.
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("training store unavailable").Wrap(err)
}

func (s *Service) commit(ctx context.Context, aggType, id, action, resource string, expected int64, state any,
	coll *mongo.Collection, ch eventstore.Change) (int64, error) {
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: aggType, AggregateID: id, ExpectedVersion: expected, Changes: []eventstore.Change{ch},
		State: state, StateColl: coll, Audit: []audit.Record{s.Store.Record(ctx, action, resource)},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return 0, problem.Conflict("concurrent_modification", "modified concurrently, retry")
	}
	return v, unavailable(err)
}

// saveType commits a training type change; t.Version is updated.
func (s *Service) saveType(ctx context.Context, t *Type, event, action string) error {
	v, err := s.commit(ctx, "training_type", t.ID, "members.training."+action, ARN(t.ID).String(), t.Version, t,
		s.Store.TrainingTypes, eventstore.Change{Type: event, Data: t.data()})
	t.Version = v
	return err
}

// GetType returns a training type that is not deleted.
func (s *Service) GetType(ctx context.Context, id string) (Type, error) {
	t, found, err := mongox.Get[Type](ctx, s.Store.TrainingTypes, mongox.ByID(id))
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
	out, err := mongox.Page[Type](ctx, s.Store.TrainingTypes, mongox.NotDeleted(bson.D{}), after, limit)
	return out, unavailable(err)
}

func (t *Type) apply(in TypeInput) {
	t.Name, t.Description, t.ToolIDs, t.CategoryIDs = in.Name, in.Description, append([]string{}, in.ToolIDs...), append([]string{}, in.CategoryIDs...)
	t.ValidityDays, t.Site = in.ValidityDays, in.Site
}

func (t *Type) data() TypeData {
	return TypeData{Name: t.Name, ToolIDs: t.ToolIDs, CategoryIDs: t.CategoryIDs, ValidityDays: t.ValidityDays, Site: t.Site}
}

func (in TypeInput) validate() error {
	if in.Site != "" && !arn.ValidSlug(in.Site) {
		return problem.Validation(map[string]string{"site": "site"})
	}
	return nil
}

// CreateType adds a training type.
func (s *Service) CreateType(ctx context.Context, in TypeInput) (Type, error) {
	if err := in.validate(); err != nil {
		return Type{}, err
	}
	now := s.Now.Now()
	t := Type{ID: ids.New(), CreatedAt: now, UpdatedAt: now}
	t.apply(in)
	err := s.saveType(ctx, &t, EventTypeCreated, "create")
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
	t.apply(in)
	t.UpdatedAt = s.Now.Now()
	err = s.saveType(ctx, &t, EventTypeUpdated, "update")
	return t, err
}

// DeleteType soft deletes a training type; existing validations are kept.
func (s *Service) DeleteType(ctx context.Context, id string) error {
	t, err := s.GetType(ctx, id)
	if err != nil {
		return err
	}
	now := s.Now.Now()
	t.DeletedAt, t.UpdatedAt = &now, now
	return s.saveType(ctx, &t, EventTypeDeleted, "delete")
}
