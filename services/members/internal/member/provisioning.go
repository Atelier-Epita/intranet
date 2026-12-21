package member

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Provisioning states.
const (
	StatePending = "pending"
	StateFailed  = "provisioning_failed"
)

// Provisioning tracks an account creation until the member exists. PII is sealed with its own key.
type Provisioning struct {
	ID              string    `bson:"_id" json:"id"`
	State           string    `bson:"state" json:"state"`
	WorkspaceEmail  string    `bson:"workspace_email" json:"workspace_email"`
	WorkspaceUserID string    `bson:"workspace_user_id,omitempty" json:"workspace_user_id,omitempty"`
	MemberID        string    `bson:"member_id,omitempty" json:"member_id,omitempty"`
	PII             PII       `bson:"pii" json:"-"`
	Password        string    `bson:"password,omitempty" json:"-"`
	Locale          string    `bson:"locale" json:"locale"`
	Poles           []string  `bson:"poles" json:"poles"`
	SiteIDs         []string  `bson:"site_ids" json:"site_ids"`
	Status          string    `bson:"status" json:"status"`
	Error           string    `bson:"error,omitempty" json:"error,omitempty"`
	Attempts        int       `bson:"attempts" json:"attempts"`
	CreatedAt       time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time `bson:"updated_at" json:"updated_at"`
}

// ProvisioningView adds the decrypted names for administrators.
type ProvisioningView struct {
	Provisioning
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Result is the outcome of a creation: a member, or a provisioning to retry.
type Result struct {
	Member          *View             `json:"member,omitempty"`
	InitialPassword string            `json:"workspace_initial_password,omitempty"`
	Provisioning    *ProvisioningView `json:"provisioning,omitempty"`
}

// ProvisioningARN identifies a provisioning record.
func ProvisioningARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "provisioning", id) }

func provSubject(id string) string { return "provisioning:" + id }

// Create provisions the Workspace and Keycloak accounts, then creates the member.
func (s *Service) Create(ctx context.Context, in Input) (Result, error) {
	if err := in.Validate(); err != nil {
		return Result{}, err
	}
	if in.Status == "" {
		in.Status = s.DefaultStatus
	}
	if err := s.checkStatus(ctx, in.Status); err != nil {
		return Result{}, err
	}
	in.FirstName, in.LastName = strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName)
	if in.DisplayName == "" {
		in.DisplayName = in.FirstName + " " + in.LastName
	}
	if in.Locale == "" {
		in.Locale = "fr"
	}
	now := s.now()
	p := Provisioning{
		ID: ids.New(), State: StatePending, Locale: in.Locale, Poles: nonNil(in.Poles), SiteIDs: nonNil(in.SiteIDs),
		Status: in.Status, CreatedAt: now, UpdatedAt: now,
	}
	sealed, err := s.seal(ctx, provSubject(p.ID), PII{FirstName: in.FirstName, LastName: in.LastName,
		DisplayName: in.DisplayName, PersonalEmail: in.PersonalEmail, Phone: in.Phone, BirthDate: in.BirthDate,
		Pronouns: in.Pronouns})
	if err != nil {
		return Result{}, problem.Internal(err)
	}
	p.PII = sealed
	if p.Password, err = s.Keys.SealString(ctx, provSubject(p.ID), provision.NewPassword()); err != nil {
		return Result{}, problem.Internal(err)
	}
	for attempt := 0; ; attempt++ {
		if p.WorkspaceEmail, err = s.chooseEmail(ctx, in.FirstName, in.LastName); err != nil {
			return Result{}, err
		}
		rec := store.Record(ctx, "members.provisioning.create", ProvisioningARN(p.ID).String())
		err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			_, err := s.Store.Provisionings.InsertOne(ctx, p)
			return err
		})
		if err == nil {
			break
		}
		if !mongox.IsDuplicate(err) || attempt >= 3 {
			return Result{}, problem.Unavailable("member store unavailable").Wrap(err)
		}
	}
	return s.advance(ctx, p)
}

// chooseEmail returns the first free "first.last[N]@domain" address.
func (s *Service) chooseEmail(ctx context.Context, first, last string) (string, error) {
	f, l := EmailLocal(first), EmailLocal(last)
	if f == "" {
		f = "membre"
	}
	base := f
	if l != "" {
		base += "." + l
	}
	for i := 1; i <= 20; i++ {
		email := base + "@" + s.Domain
		if i > 1 {
			email = base + strconv.Itoa(i) + "@" + s.Domain
		}
		free, err := s.emailFree(ctx, email)
		if err != nil {
			return "", err
		}
		if free {
			return email, nil
		}
	}
	return "", problem.Conflict("workspace_email_unavailable", "no free workspace address for this name")
}

func (s *Service) emailFree(ctx context.Context, email string) (bool, error) {
	filter := bson.D{{Key: "workspace_email", Value: email}}
	for _, c := range []*mongo.Collection{s.Store.Members, s.Store.Provisionings} {
		n, err := mongox.Primary(c).CountDocuments(ctx, filter)
		if err != nil {
			return false, problem.Unavailable("member store unavailable").Wrap(err)
		}
		if n > 0 {
			return false, nil
		}
	}
	taken, err := s.Workspace.Exists(ctx, email)
	if err != nil {
		return false, problem.Unavailable("workspace unavailable").Wrap(err)
	}
	return !taken, nil
}

// Retry resumes a failed provisioning; completed steps are skipped.
func (s *Service) Retry(ctx context.Context, id string) (Result, error) {
	p, found, err := store.Get[Provisioning](ctx, s.Store.Provisionings, id)
	if err != nil {
		return Result{}, problem.Unavailable("member store unavailable").Wrap(err)
	}
	if !found {
		return Result{}, problem.NotFound("provisioning_not_found", "provisioning not found")
	}
	rec := store.Record(ctx, "members.provisioning.retry", ProvisioningARN(id).String())
	if err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		return s.setProvisioning(ctx, id, bson.D{{Key: "state", Value: StatePending}})
	}); err != nil {
		return Result{}, problem.Unavailable("member store unavailable").Wrap(err)
	}
	return s.advance(ctx, p)
}

func (s *Service) setProvisioning(ctx context.Context, id string, set bson.D) error {
	set = append(set, bson.E{Key: "updated_at", Value: s.now()})
	_, err := s.Store.Provisionings.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}}, bson.D{{Key: "$set", Value: set}})
	return err
}

// advance runs the remaining provisioning steps.
func (s *Service) advance(ctx context.Context, p Provisioning) (Result, error) {
	pii, err := s.open(ctx, provSubject(p.ID), p.PII)
	if err != nil {
		return Result{}, problem.Internal(err)
	}
	password, err := s.Keys.OpenString(ctx, provSubject(p.ID), p.Password)
	if err != nil {
		return Result{}, problem.Internal(err)
	}
	nu := provision.NewUser{Email: p.WorkspaceEmail, FirstName: pii.FirstName, LastName: pii.LastName,
		RecoveryEmail: pii.PersonalEmail, Password: password}
	if p.WorkspaceUserID == "" {
		if p.WorkspaceUserID, err = s.Workspace.CreateUser(ctx, nu); err != nil {
			return s.fail(ctx, p, "workspace_failed", err)
		}
		if err := s.setProvisioning(ctx, p.ID, bson.D{{Key: "workspace_user_id", Value: p.WorkspaceUserID}}); err != nil {
			return s.fail(ctx, p, "store_failed", err)
		}
	}
	if p.MemberID == "" {
		nu.Password = ""
		if p.MemberID, err = s.Directory.CreateUser(ctx, nu); err != nil {
			return s.fail(ctx, p, "keycloak_failed", err)
		}
		if err := s.setProvisioning(ctx, p.ID, bson.D{{Key: "member_id", Value: p.MemberID}}); err != nil {
			return s.fail(ctx, p, "store_failed", err)
		}
	}
	if err := s.Directory.LinkGoogle(ctx, p.MemberID, p.WorkspaceUserID, p.WorkspaceEmail); err != nil {
		return s.fail(ctx, p, "keycloak_link_failed", err)
	}
	pii.WorkspaceEmail = p.WorkspaceEmail
	m, err := s.createMember(ctx, p.MemberID, pii, CreatedData{WorkspaceUserID: p.WorkspaceUserID, Locale: p.Locale,
		Poles: p.Poles, SiteIDs: p.SiteIDs, Status: p.Status, Source: "provisioning"})
	if err != nil {
		return s.fail(ctx, p, "store_failed", err)
	}
	if _, err := s.Store.Provisionings.DeleteOne(ctx, bson.D{{Key: "_id", Value: p.ID}}); err != nil {
		s.Log.WarnContext(ctx, "provisioning record not deleted", "provisioning", p.ID, "err", err)
	} else if err := s.Keys.Shred(ctx, provSubject(p.ID)); err != nil {
		s.Log.WarnContext(ctx, "provisioning key not shredded", "provisioning", p.ID, "err", err)
	}
	v, err := s.View(ctx, m, true)
	if err != nil {
		return Result{}, err
	}
	return Result{Member: &v, InitialPassword: password}, nil
}

// fail records the failed step (error code only, no PII) and returns the provisioning to retry.
func (s *Service) fail(ctx context.Context, p Provisioning, code string, cause error) (Result, error) {
	s.Log.ErrorContext(ctx, "member provisioning failed", "provisioning", p.ID, "step", code, "err", cause)
	p.State, p.Error, p.Attempts, p.UpdatedAt = StateFailed, code, p.Attempts+1, s.now()
	err := s.setProvisioning(ctx, p.ID, bson.D{{Key: "state", Value: p.State}, {Key: "error", Value: code},
		{Key: "attempts", Value: p.Attempts}})
	if err != nil {
		return Result{}, problem.Unavailable("member store unavailable").Wrap(err)
	}
	v, err := s.provisioningView(ctx, p)
	if err != nil {
		return Result{}, err
	}
	return Result{Provisioning: &v}, nil
}

func (s *Service) provisioningView(ctx context.Context, p Provisioning) (ProvisioningView, error) {
	pii, err := s.open(ctx, provSubject(p.ID), PII{FirstName: p.PII.FirstName, LastName: p.PII.LastName})
	if err != nil {
		return ProvisioningView{}, problem.Internal(err)
	}
	return ProvisioningView{Provisioning: p, FirstName: pii.FirstName, LastName: pii.LastName}, nil
}

// ListProvisionings returns pending and failed provisionings.
func (s *Service) ListProvisionings(ctx context.Context, after string, limit int) ([]ProvisioningView, error) {
	ps, err := store.Page[Provisioning](ctx, s.Store.Provisionings, bson.D{}, after, limit)
	if err != nil {
		return nil, problem.Unavailable("member store unavailable").Wrap(err)
	}
	out := make([]ProvisioningView, 0, len(ps))
	for _, p := range ps {
		v, err := s.provisioningView(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// createMember saves a new member aggregate; an existing member with that ID is returned as is.
func (s *Service) createMember(ctx context.Context, id string, pii PII, d CreatedData) (Member, error) {
	if m, found, err := store.Get[Member](ctx, s.Store.Members, id); err != nil || found {
		return m, err
	}
	now := s.now()
	m := Member{
		ID: id, FirstName: pii.FirstName, LastName: pii.LastName, DisplayName: pii.DisplayName,
		WorkspaceEmail: pii.WorkspaceEmail, WorkspaceUserID: d.WorkspaceUserID, Pronouns: pii.Pronouns,
		Locale: d.Locale, Poles: nonNil(d.Poles), SiteIDs: nonNil(d.SiteIDs), Status: d.Status, CreatedAt: now,
		OnboardingRequired: true,
	}
	sealed, err := s.seal(ctx, id, pii)
	if err != nil {
		return m, err
	}
	m.PersonalEmail, m.Phone, m.BirthDate = sealed.PersonalEmail, sealed.Phone, sealed.BirthDate
	d.PII = sealed
	if err := s.save(ctx, &m, 0, "create", eventstore.Change{Type: EventCreated, Data: d}); err != nil {
		return m, err
	}
	s.ensureTerm(ctx, m)
	return m, nil
}
