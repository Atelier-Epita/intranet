// Package membership manages statuses, yearly membership terms and mandates.
package membership

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Service handles membership data.
type Service struct {
	Store      *store.Store
	StartMonth time.Month
	Log        *slog.Logger
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// errNoop aborts a transaction that had nothing to write.
var errNoop = errors.New("membership: nothing to write")

func unavailable(err error) error {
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

func memberARN(id string, sub ...string) arn.ARN {
	return arn.New("members", arn.Wildcard, append([]string{"member", id}, sub...)...)
}
