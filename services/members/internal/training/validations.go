package training

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Validation records that a member followed a training. One per (member, training type).
type Validation struct {
	ID          string     `bson:"_id" json:"id"`
	Version     int64      `bson:"version" json:"-"`
	MemberID    string     `bson:"member_id" json:"member_id"`
	TrainingID  string     `bson:"training_id" json:"training_id"`
	ValidatedBy string     `bson:"validated_by" json:"validated_by,omitempty"`
	ValidatedAt time.Time  `bson:"validated_at" json:"validated_at"`
	ExpiresAt   *time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	RevokedAt   *time.Time `bson:"revoked_at,omitempty" json:"revoked_at,omitempty"`
	RevokedBy   string     `bson:"revoked_by,omitempty" json:"revoked_by,omitempty"`
}

// ValidationView adds the training name and whether the validation currently holds.
type ValidationView struct {
	Validation
	TrainingName string `json:"training_name"`
	Active       bool   `json:"active"`
}

// ValidationData is the payload of validation events (identifiers and dates only).
type ValidationData struct {
	MemberID    string     `bson:"member_id" json:"member_id"`
	TrainingID  string     `bson:"training_id" json:"training_id"`
	ActorID     string     `bson:"actor_id" json:"actor_id"`
	ValidatedAt time.Time  `bson:"validated_at" json:"validated_at"`
	ExpiresAt   *time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}

func (v Validation) data(actorID string) ValidationData {
	return ValidationData{MemberID: v.MemberID, TrainingID: v.TrainingID, ActorID: actorID, ValidatedAt: v.ValidatedAt, ExpiresAt: v.ExpiresAt}
}

func validationARN(memberID, id string) string {
	return arn.New("members", arn.Wildcard, "member", memberID, "training", id).String()
}

// Validate grants a training to a member (or renews it). validatedAt defaults to now.
func (s *Service) Validate(ctx context.Context, memberID, trainingID string, validatedAt time.Time) (ValidationView, error) {
	t, err := s.GetType(ctx, trainingID)
	if err != nil {
		return ValidationView{}, err
	}
	now := s.Now.Now()
	if validatedAt.IsZero() {
		validatedAt = now
	}
	if validatedAt.After(now) {
		return ValidationView{}, problem.Validation(map[string]string{"validated_at": "past"})
	}
	v, found, err := mongox.Get[Validation](ctx, s.Store.Validations,
		bson.D{{Key: "member_id", Value: memberID}, {Key: "training_id", Value: trainingID}})
	if err != nil {
		return ValidationView{}, unavailable(err)
	}
	if !found {
		v = Validation{ID: ids.New(), MemberID: memberID, TrainingID: trainingID}
	}
	v.ValidatedBy, v.ValidatedAt, v.ExpiresAt, v.RevokedAt, v.RevokedBy = principal.FromContext(ctx).UserID(), validatedAt.UTC(), nil, nil, "" //nolint:forbidigo // attribution
	if t.ValidityDays > 0 {
		exp := v.ValidatedAt.AddDate(0, 0, t.ValidityDays)
		v.ExpiresAt = &exp
	}
	ver, err := s.commit(ctx, "training_validation", v.ID, "members.training.validate", validationARN(memberID, v.ID),
		v.Version, &v, s.Store.Validations, eventstore.Change{Type: EventValidated, Data: v.data(v.ValidatedBy)})
	if err != nil {
		return ValidationView{}, err
	}
	v.Version = ver
	return s.view(v, t.Name), nil
}

// Revoke withdraws a validation.
func (s *Service) Revoke(ctx context.Context, memberID, id string) error {
	v, err := s.GetValidation(ctx, memberID, id)
	if err != nil || v.RevokedAt != nil {
		return err
	}
	now := s.Now.Now()
	v.RevokedAt, v.RevokedBy = &now, principal.FromContext(ctx).UserID() //nolint:forbidigo // attribution
	_, err = s.commit(ctx, "training_validation", id, "members.training.revoke", validationARN(memberID, id), v.Version, &v,
		s.Store.Validations, eventstore.Change{Type: EventRevoked, Data: v.data(v.RevokedBy)})
	return err
}

func (s *Service) view(v Validation, name string) ValidationView {
	now := s.Now.Now()
	active := v.RevokedAt == nil && (v.ExpiresAt == nil || v.ExpiresAt.After(now))
	return ValidationView{Validation: v, TrainingName: name, Active: active}
}

func (s *Service) views(ctx context.Context, vs []Validation) ([]ValidationView, error) {
	idList := bson.A{}
	for _, v := range vs {
		idList = append(idList, v.TrainingID)
	}
	names := map[string]string{}
	if len(vs) > 0 {
		ts, err := mongox.Find[Type](ctx, s.Store.TrainingTypes, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: idList}}}})
		if err != nil {
			return nil, unavailable(err)
		}
		for _, t := range ts {
			names[t.ID] = t.Name
		}
	}
	out := make([]ValidationView, 0, len(vs))
	for _, v := range vs {
		out = append(out, s.view(v, names[v.TrainingID]))
	}
	return out, nil
}

// ListForMember returns the validations of a member by ID.
func (s *Service) ListForMember(ctx context.Context, memberID, after string, limit int) ([]ValidationView, error) {
	vs, err := mongox.Page[Validation](ctx, s.Store.Validations, bson.D{{Key: "member_id", Value: memberID}}, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return s.views(ctx, vs)
}

// Expiring returns active validations expiring within the given duration, by ID. Only the training
// types covered by scope are included.
func (s *Service) Expiring(ctx context.Context, scope authzclient.Scope, within time.Duration, after string, limit int) ([]ValidationView, error) {
	now := s.Now.Now()
	filter := bson.D{
		{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: now}, {Key: "$lte", Value: now.Add(within)}}},
		{Key: "revoked_at", Value: nil},
	}
	if !scope.All {
		// Deleted types are included: their validations are kept.
		types, err := mongox.Find[Type](ctx, s.Store.TrainingTypes, bson.D{{Key: "$or", Value: bson.A{
			bson.D{{Key: "site", Value: bson.D{{Key: "$in", Value: append([]string{}, scope.Sites...)}}}},
			bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: append([]string{}, scope.IDs...)}}}},
		}}})
		if err != nil {
			return nil, unavailable(err)
		}
		allowed := bson.A{}
		for _, t := range types {
			allowed = append(allowed, t.ID)
		}
		filter = append(filter, bson.E{Key: "training_id", Value: bson.D{{Key: "$in", Value: allowed}}})
	}
	vs, err := mongox.Page[Validation](ctx, s.Store.Validations, filter, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return s.views(ctx, vs)
}

// GetValidation returns a validation of a member.
func (s *Service) GetValidation(ctx context.Context, memberID, id string) (Validation, error) {
	v, found, err := mongox.Get[Validation](ctx, s.Store.Validations, mongox.ByID(id))
	switch {
	case err != nil:
		return v, unavailable(err)
	case !found || v.MemberID != memberID:
		return v, problem.NotFound("validation_not_found", "training validation not found")
	}
	return v, nil
}
