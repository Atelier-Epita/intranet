// Package membership manages statuses, yearly membership terms and mandates.
package membership

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Service handles membership data.
type Service struct {
	Store      *store.Store
	StartMonth time.Month
	Log        *slog.Logger
	Now        clock.Func
}

// errNoop aborts a transaction that had nothing to write.
var errNoop = errors.New("membership: nothing to write")

// unavailable maps a store failure to a 503.
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("membership store unavailable").Wrap(err)
}

// tx runs fn with an audit record; errNoop is swallowed and reported as false.
func (s *Service) tx(ctx context.Context, rec audit.Record, fn func(ctx context.Context) error) (bool, error) {
	err := s.Store.Tx(ctx, []audit.Record{rec}, fn)
	switch {
	case errors.Is(err, errNoop):
		return false, nil
	case err != nil:
		var p *problem.Problem
		if errors.As(err, &p) {
			return false, err
		}
		return false, unavailable(err)
	}
	return true, nil
}

// insertMissing inserts doc unless a document matches filter: it then returns errNoop.
func insertMissing(ctx context.Context, c *mongo.Collection, filter bson.D, doc any) error {
	res, err := c.UpdateOne(ctx, filter, bson.D{{Key: "$setOnInsert", Value: doc}}, options.UpdateOne().SetUpsert(true))
	if err == nil && res.UpsertedCount == 0 {
		return errNoop
	}
	return err
}

func memberARN(id string, sub ...string) arn.ARN {
	return arn.New("members", arn.Wildcard, append([]string{"member", id}, sub...)...)
}
