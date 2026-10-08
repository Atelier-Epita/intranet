// Package store keeps the reindex job state in MongoDB (the documents live in OpenSearch).
package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// Job statuses.
const (
	StatusIdle    = "idle"
	StatusPending = "pending"
	StatusRunning = "running"
	StatusDone    = "done"
	StatusFailed  = "failed"
)

const jobID = "reindex"

// Job is the state of the reindex job.
type Job struct {
	Status      string     `bson:"status" json:"status"`
	RequestedAt *time.Time `bson:"requested_at,omitempty" json:"requested_at,omitempty"`
	StartedAt   *time.Time `bson:"started_at,omitempty" json:"started_at,omitempty"`
	FinishedAt  *time.Time `bson:"finished_at,omitempty" json:"finished_at,omitempty"`
	// Indexed counts the documents written by the last run; FailedTypes lists the types it could not read.
	Indexed     int      `bson:"indexed" json:"indexed"`
	FailedTypes []string `bson:"failed_types,omitempty" json:"failed_types,omitempty"`
}

// Store persists the job state.
type Store struct {
	client *mongo.Client
	jobs   *mongo.Collection
	outbox *outbox.Outbox
	Now    func() time.Time
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{client: client, jobs: db.Collection("jobs"), outbox: outbox.New(db), Now: time.Now}
}

func unavailable(err error) error { return problem.Unavailable("job store unavailable").Wrap(err) }

// OrganizationARN is the resource of the reindex permission check and audit record.
var OrganizationARN = arn.New("settings", arn.Wildcard, "organization", "main")

// Request marks a reindex as pending (audited). A pending or running job is kept as is.
func (s *Store) Request(ctx context.Context) (Job, error) {
	now := s.Now().UTC()
	err := mongox.WithTransaction(ctx, s.client, func(ctx context.Context) error {
		_, err := s.jobs.UpdateOne(ctx, bson.D{{Key: "_id", Value: jobID}}, bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: StatusPending}, {Key: "requested_at", Value: now},
		}}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return err
		}
		msg, err := outbox.FromAudit(audit.New(ctx, model.Service, "search.index.reindex", OrganizationARN.String(), audit.Success))
		if err != nil {
			return err
		}
		return s.outbox.Add(ctx, msg)
	})
	if err != nil {
		return Job{}, unavailable(err)
	}
	return s.Get(ctx)
}

// Get returns the job state (idle when never requested).
func (s *Store) Get(ctx context.Context) (Job, error) {
	var j Job
	err := mongox.Primary(s.jobs).FindOne(ctx, bson.D{{Key: "_id", Value: jobID}}).Decode(&j)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Job{Status: StatusIdle}, nil
	}
	if err != nil {
		return j, unavailable(err)
	}
	return j, nil
}

// staleAfter is the age after which a running job is considered crashed and restarted.
const staleAfter = time.Hour

// Start moves a pending (or crashed running) job to running; ok is false when nothing is pending.
func (s *Store) Start(ctx context.Context) (bool, error) {
	now := s.Now().UTC()
	res, err := s.jobs.UpdateOne(ctx, bson.D{{Key: "_id", Value: jobID}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "status", Value: StatusPending}},
		bson.D{{Key: "status", Value: StatusRunning}, {Key: "started_at", Value: bson.D{{Key: "$lt", Value: now.Add(-staleAfter)}}}},
	}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: StatusRunning}, {Key: "started_at", Value: now}}}})
	if err != nil {
		return false, unavailable(err)
	}
	return res.ModifiedCount == 1, nil
}

// Finish records the end of a run, unless a new request arrived meanwhile (kept pending).
func (s *Store) Finish(ctx context.Context, indexed int, failed []string) error {
	status := StatusDone
	if len(failed) > 0 {
		status = StatusFailed
	}
	_, err := s.jobs.UpdateOne(ctx, bson.D{{Key: "_id", Value: jobID}, {Key: "status", Value: StatusRunning}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: status}, {Key: "finished_at", Value: s.Now().UTC()},
			{Key: "indexed", Value: indexed}, {Key: "failed_types", Value: failed}}}})
	if err != nil {
		return unavailable(err)
	}
	return nil
}
