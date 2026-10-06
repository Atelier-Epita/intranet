package membership

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Status is a customisable membership status. Members reference it by Key.
type Status struct {
	ID        string    `bson:"_id" json:"id"`
	Key       string    `bson:"key" json:"key"`
	Label     string    `bson:"label" json:"label"`
	LabelEn   string    `bson:"label_en" json:"label_en"`
	AutoRenew bool      `bson:"auto_renew" json:"auto_renew"`
	Position  int       `bson:"position" json:"position"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// StatusInput creates a status.
type StatusInput struct {
	Key       string `json:"key" binding:"required"`
	Label     string `json:"label" binding:"required,max=64"`
	LabelEn   string `json:"label_en" binding:"max=64"`
	AutoRenew bool   `json:"auto_renew"`
	Position  int    `json:"position" binding:"min=0,max=1000"`
}

// StatusPatch updates a status; the key is immutable.
type StatusPatch struct {
	Label     *string `json:"label" binding:"omitempty,min=1,max=64"`
	LabelEn   *string `json:"label_en" binding:"omitempty,max=64"`
	AutoRenew *bool   `json:"auto_renew"`
	Position  *int    `json:"position" binding:"omitempty,min=0,max=1000"`
}

var keyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

// StatusARN identifies a status.
func StatusARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "status", id) }

// Seeds are the default statuses (French labels).
var Seeds = []StatusInput{
	{Key: "actif", Label: "Actif", LabelEn: "Active", AutoRenew: true, Position: 0},
	{Key: "bureau", Label: "Bureau", LabelEn: "Board", AutoRenew: true, Position: 1},
	{Key: "honoraire", Label: "Membre honoraire", LabelEn: "Honorary member", AutoRenew: true, Position: 2},
	{Key: "alumni", Label: "Alumni", LabelEn: "Alumni", Position: 3},
	{Key: "inactif", Label: "Inactif", LabelEn: "Inactive", Position: 4},
}

// Seed inserts the default statuses that do not exist yet.
func (s *Service) Seed(ctx context.Context) error {
	ctx = principal.WithContext(ctx, principal.Principal{ID: "members", Kind: principal.KindService})
	for _, in := range Seeds {
		st := s.newStatus(in)
		_, err := s.tx(ctx, store.Record(ctx, "members.status.create", StatusARN(st.ID).String()), func(ctx context.Context) error {
			res, err := s.Store.Statuses.UpdateOne(ctx, bson.D{{Key: "key", Value: in.Key}},
				bson.D{{Key: "$setOnInsert", Value: st}}, options.UpdateOne().SetUpsert(true))
			if err != nil {
				return err
			}
			if res.UpsertedCount == 0 {
				return errNoop
			}
			return nil
		})
		if err != nil && !mongox.IsDuplicate(err) {
			return err
		}
	}
	return nil
}

func (s *Service) newStatus(in StatusInput) Status {
	now := s.now()
	return Status{ID: ids.New(), Key: in.Key, Label: in.Label, LabelEn: in.LabelEn, AutoRenew: in.AutoRenew,
		Position: in.Position, CreatedAt: now, UpdatedAt: now}
}

// StatusExists reports whether a status key is defined.
func (s *Service) StatusExists(ctx context.Context, key string) (bool, error) {
	n, err := s.Store.Statuses.CountDocuments(ctx, bson.D{{Key: "key", Value: key}})
	return n > 0, err
}

// ListStatuses returns statuses by ID.
func (s *Service) ListStatuses(ctx context.Context, after string, limit int) ([]Status, error) {
	out, err := store.Page[Status](ctx, s.Store.Statuses, bson.D{}, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// CreateStatus adds a status.
func (s *Service) CreateStatus(ctx context.Context, in StatusInput) (Status, error) {
	if !keyRe.MatchString(in.Key) {
		return Status{}, problem.Validation(map[string]string{"key": "format"})
	}
	st := s.newStatus(in)
	_, err := s.tx(ctx, store.Record(ctx, "members.status.create", StatusARN(st.ID).String()), func(ctx context.Context) error {
		_, err := s.Store.Statuses.InsertOne(ctx, st)
		if mongox.IsDuplicate(err) {
			return problem.Conflict("status_exists", "a status with this key exists")
		}
		return err
	})
	return st, err
}

// UpdateStatus changes labels, renewal flag or position.
func (s *Service) UpdateStatus(ctx context.Context, id string, p StatusPatch) (Status, error) {
	set := bson.D{{Key: "updated_at", Value: s.now()}}
	if p.Label != nil {
		set = append(set, bson.E{Key: "label", Value: *p.Label})
	}
	if p.LabelEn != nil {
		set = append(set, bson.E{Key: "label_en", Value: *p.LabelEn})
	}
	if p.AutoRenew != nil {
		set = append(set, bson.E{Key: "auto_renew", Value: *p.AutoRenew})
	}
	if p.Position != nil {
		set = append(set, bson.E{Key: "position", Value: *p.Position})
	}
	var st Status
	_, err := s.tx(ctx, store.Record(ctx, "members.status.update", StatusARN(id).String()), func(ctx context.Context) error {
		err := s.Store.Statuses.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: id}}, bson.D{{Key: "$set", Value: set}},
			options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&st)
		if mongox.IsNotFound(err) {
			return problem.NotFound("status_not_found", "status not found")
		}
		return err
	})
	return st, err
}

// DeleteStatus removes an unused status.
func (s *Service) DeleteStatus(ctx context.Context, id string) error {
	st, found, err := store.Get[Status](ctx, s.Store.Statuses, id)
	if err != nil {
		return unavailable(err)
	}
	if !found {
		return problem.NotFound("status_not_found", "status not found")
	}
	_, err = s.tx(ctx, store.Record(ctx, "members.status.delete", StatusARN(id).String()), func(ctx context.Context) error {
		n, err := s.Store.Members.CountDocuments(ctx, bson.D{{Key: "status", Value: st.Key}})
		if err != nil {
			return err
		}
		if n > 0 {
			return problem.Conflict("status_in_use", "status is assigned to members")
		}
		_, err = s.Store.Statuses.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
		return err
	})
	return err
}
