// Package indexer keeps the search index in sync with the domain events: on each event it fetches
// the current resource from its owning service and upserts or deletes the search document.
package indexer

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
)

// Group is the consumer group of the indexer.
const Group = "search-indexer"

// EventErased is the member erasure event.
const EventErased = "members.member.erased"

// Topics consumed by the indexer.
var Topics = []string{
	"members.member.v1", "inventory.item.v1", "inventory.location.v1", "events.event.v1", "projects.project.v1",
	"borrowing.sheet.v1", "finance.customer.v1", "finance.supplier.v1", "finance.quote.v1", "finance.invoice.v1",
	"finance.purchase.v1",
}

// prefixes maps event type prefixes to indexed types.
var prefixes = map[string]string{
	"members.member.":     model.TypeMember,
	"inventory.item.":     model.TypeItem,
	"inventory.location.": model.TypeLocation,
	"events.event.":       model.TypeEvent,
	"projects.project.":   model.TypeProject,
	"borrowing.sheet.":    model.TypeSheet,
	"finance.customer.":   model.TypeCustomer,
	"finance.supplier.":   model.TypeSupplier,
	"finance.quote.":      model.TypeQuote,
	"finance.invoice.":    model.TypeInvoice,
	"finance.purchase.":   model.TypePurchase,
}

// TypeOf returns the indexed type of an event type ("" when not indexed).
func TypeOf(eventType string) string {
	for p, t := range prefixes {
		if strings.HasPrefix(eventType, p) {
			return t
		}
	}
	return ""
}

// Fetcher reads the current document of a resource.
type Fetcher interface {
	Fetch(ctx context.Context, typ, id string) (model.Document, bool, error)
}

// Store writes the index.
type Store interface {
	Upsert(ctx context.Context, d model.Document, version int64) error
	Delete(ctx context.Context, typ, id string, version int64) error
	EraseMember(ctx context.Context, id string) error
}

// Handler indexes consumed events.
type Handler struct {
	Fetcher Fetcher
	Store   Store
	Log     *slog.Logger
	Now     func() time.Time
}

// subjectID returns the aggregate ID: the event subject, else data.id or data.<aggregate>_id.
func subjectID(ev cloudevent.Event, typ string) string {
	if model.ValidID(ev.Subject) {
		return ev.Subject
	}
	var data map[string]json.RawMessage
	if json.Unmarshal(ev.Data, &data) != nil {
		return ""
	}
	for _, k := range []string{"id", typ + "_id", "member_id"} {
		var s string
		if json.Unmarshal(data[k], &s) == nil && model.ValidID(s) {
			return s
		}
	}
	return ""
}

// Handle implements kafkax.Handler. Malformed and unrelated events are skipped; fetch and index
// errors are retried by the consumer.
func (h *Handler) Handle(ctx context.Context, rec *kgo.Record) error {
	var ev cloudevent.Event
	if err := json.Unmarshal(rec.Value, &ev); err != nil || ev.ID == "" {
		h.Log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
		return nil
	}
	typ := TypeOf(ev.Type)
	if typ == "" {
		return nil
	}
	id := subjectID(ev, typ)
	if id == "" {
		h.Log.WarnContext(ctx, "dropping event without subject", "event", ev.ID, "type", ev.Type)
		return nil
	}
	ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: model.Service, Kind: principal.KindService, RequestID: ev.ID})
	if ev.Type == EventErased {
		return h.Store.EraseMember(ctx, id)
	}
	return h.Sync(ctx, typ, id, h.version(ev.Time))
}

// version returns the document version of an event time (milliseconds).
func (h *Handler) version(t time.Time) int64 {
	if t.IsZero() {
		t = h.Now()
	}
	return t.UnixMilli()
}

// Sync fetches a resource and upserts its document, or deletes it when it is gone.
func (h *Handler) Sync(ctx context.Context, typ, id string, version int64) error {
	d, found, err := h.Fetcher.Fetch(ctx, typ, id)
	if err != nil {
		return err
	}
	if !found {
		return h.Store.Delete(ctx, typ, id, version)
	}
	return h.Store.Upsert(ctx, d, version)
}

// SourceFetcher adapts the sources client and registry.
type SourceFetcher struct {
	Client  *sources.Client
	Sources map[string]sources.Source
}

// Fetch implements Fetcher.
func (f SourceFetcher) Fetch(ctx context.Context, typ, id string) (model.Document, bool, error) {
	s, ok := f.Sources[typ]
	if !ok {
		return model.Document{}, false, nil
	}
	return f.Client.Fetch(ctx, s, id)
}
