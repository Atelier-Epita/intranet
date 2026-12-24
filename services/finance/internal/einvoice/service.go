// Package einvoice connects finance to an approved e-invoicing platform (plateforme agréée) through
// the AFNOR XP Z12-013 API: it sends the issued invoices (e-invoicing between French businesses,
// e-reporting of the other sales) and the payments to declare, follows their lifecycle, and receives
// the supplier invoices.
//
// Writes only queue messages, in their own transaction; the job Run exchanges them with the platform.
package einvoice

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Client is the API of the platform.
type Client interface {
	Submit(ctx context.Context, f afnor.File) (string, error)
	Search(ctx context.Context, where afnor.Where, cursor string) ([]afnor.Flow, string, error)
	Download(ctx context.Context, flowID, docType string) ([]byte, error)
	Listed(ctx context.Context, address string) (bool, error)
}

// Service exchanges messages with the platform.
type Service struct {
	Store *store.Store
	// Client is nil when no platform is configured: nothing is sent nor received.
	Client    Client
	Invoices  *invoice.Service
	Suppliers *party.Service
	Purchases *purchase.Service
	Files     invoice.Files
	TZ        *time.Location
	Log       *slog.Logger
	Clock     clock.Func
}

// Enabled implements invoice.Platform.
func (s *Service) Enabled() bool { return s != nil && s.Client != nil }

// Listed implements invoice.Platform.
func (s *Service) Listed(ctx context.Context, address string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second) // someone is waiting for the answer
	defer cancel()
	return s.Client.Listed(ctx, address)
}

// state is the progress of the exchanges (single document).
type state struct {
	ID string `bson:"_id"`
	// UpdatedAfter is the date of the last flow read, Seen the flows already read around it.
	UpdatedAfter time.Time  `bson:"updated_after"`
	Seen         []string   `bson:"seen,omitempty"`
	LastRunAt    *time.Time `bson:"last_run_at,omitempty"`
	LastError    string     `bson:"last_error,omitempty"`
}

const stateID = "main"

func (s *Service) state(ctx context.Context) (state, error) {
	st, _, err := mongox.Get[state](ctx, s.Store.PlatformState, mongox.ByID(stateID))
	st.ID = stateID
	return st, err
}

// Run sends the queued messages and reads the news of the platform. It returns how many were handled.
func (s *Service) Run(ctx context.Context) (int, error) {
	if !s.Enabled() {
		return 0, nil
	}
	st, err := s.state(ctx)
	if err != nil {
		return 0, err
	}
	sent, sendErr := s.send(ctx)
	read, readErr := s.poll(ctx, &st)
	err = errors.Join(sendErr, readErr)
	now := s.Clock.Now()
	st.LastRunAt, st.LastError = &now, ""
	if err != nil {
		st.LastError = err.Error()
	}
	_, saveErr := s.Store.PlatformState.ReplaceOne(ctx, mongox.ByID(stateID), st, options.Replace().SetUpsert(true))
	return sent + read, errors.Join(err, saveErr)
}

// Status summarises the connection to the platform.
type Status struct {
	Configured bool       `json:"configured"`
	LastRunAt  *time.Time `json:"last_run_at,omitempty"`
	// Healthy is false when the last exchange failed.
	Healthy bool `json:"healthy"`
	// Pending and Rejected count the messages (invoices, payments, answers) waiting and refused.
	Pending  int64 `json:"pending"`
	Rejected int64 `json:"rejected"`
}

// Status returns the state of the connection.
func (s *Service) Status(ctx context.Context) (Status, error) {
	st, err := s.state(ctx)
	if err != nil {
		return Status{}, store.Problem(err, "")
	}
	out := Status{Configured: s.Enabled(), LastRunAt: st.LastRunAt, Healthy: st.LastRunAt != nil && st.LastError == ""}
	for value, n := range map[string]*int64{MessagePending: &out.Pending, MessageRejected: &out.Rejected} {
		if *n, err = s.Store.PlatformMessages.CountDocuments(ctx, bson.D{{Key: "state", Value: value}}); err != nil {
			return Status{}, store.Problem(err, "")
		}
	}
	return out, nil
}
