package membership

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Mandate is a bureau position held by a member (dates are YYYY-MM-DD).
type Mandate struct {
	ID        string    `bson:"_id" json:"id"`
	MemberID  string    `bson:"member_id" json:"member_id"`
	Position  string    `bson:"position" json:"position"`
	StartsOn  string    `bson:"starts_on" json:"starts_on"`
	EndsOn    string    `bson:"ends_on,omitempty" json:"ends_on,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// MandateInput creates or replaces a mandate.
type MandateInput struct {
	Position string `json:"position" binding:"required,max=64"`
	StartsOn string `json:"starts_on" binding:"required,datetime=2006-01-02"`
	EndsOn   string `json:"ends_on" binding:"omitempty,datetime=2006-01-02"`
}

var errMandateNotFound = problem.NotFound("mandate_not_found", "mandate not found")

func (in MandateInput) validate() error {
	if in.EndsOn != "" && in.EndsOn < in.StartsOn {
		return problem.Validation(map[string]string{"ends_on": "gtefield"})
	}
	return nil
}

// CreateMandate adds a mandate to a member.
func (s *Service) CreateMandate(ctx context.Context, memberID string, in MandateInput) (Mandate, error) {
	if err := in.validate(); err != nil {
		return Mandate{}, err
	}
	now := s.now()
	m := Mandate{ID: ids.New(), MemberID: memberID, Position: in.Position, StartsOn: in.StartsOn, EndsOn: in.EndsOn,
		CreatedAt: now, UpdatedAt: now}
	_, err := s.tx(ctx, store.Record(ctx, "members.mandate.create", memberARN(memberID, "mandate", m.ID).String()),
		func(ctx context.Context) error {
			_, err := s.Store.Mandates.InsertOne(ctx, m)
			return err
		})
	return m, err
}

// UpdateMandate replaces the fields of a mandate.
func (s *Service) UpdateMandate(ctx context.Context, memberID, id string, in MandateInput) (Mandate, error) {
	if err := in.validate(); err != nil {
		return Mandate{}, err
	}
	var m Mandate
	_, err := s.tx(ctx, store.Record(ctx, "members.mandate.update", memberARN(memberID, "mandate", id).String()),
		func(ctx context.Context) error {
			set := bson.D{{Key: "position", Value: in.Position}, {Key: "starts_on", Value: in.StartsOn},
				{Key: "ends_on", Value: in.EndsOn}, {Key: "updated_at", Value: s.now()}}
			err := s.Store.Mandates.FindOneAndUpdate(ctx,
				bson.D{{Key: "_id", Value: id}, {Key: "member_id", Value: memberID}}, bson.D{{Key: "$set", Value: set}},
				options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&m)
			if mongox.IsNotFound(err) {
				return errMandateNotFound
			}
			return err
		})
	return m, err
}

// DeleteMandate removes a mandate.
func (s *Service) DeleteMandate(ctx context.Context, memberID, id string) error {
	_, err := s.tx(ctx, store.Record(ctx, "members.mandate.delete", memberARN(memberID, "mandate", id).String()),
		func(ctx context.Context) error {
			res, err := s.Store.Mandates.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "member_id", Value: memberID}})
			if err == nil && res.DeletedCount == 0 {
				return errMandateNotFound
			}
			return err
		})
	return err
}

// ListMandates returns the mandates of a member by ID.
func (s *Service) ListMandates(ctx context.Context, memberID, after string, limit int) ([]Mandate, error) {
	out, err := store.Page[Mandate](ctx, s.Store.Mandates, bson.D{{Key: "member_id", Value: memberID}}, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
