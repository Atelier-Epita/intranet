package event

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// MaxCandidates bounds the events expanded for one occurrence query.
const MaxCandidates = 5000

// Filter narrows a query.
type Filter struct {
	Site      string
	Project   string
	CreatedBy string
}

func (f Filter) apply(d bson.D) bson.D {
	eq := func(k, v string) {
		if v != "" {
			d = append(d, bson.E{Key: k, Value: v})
		}
	}
	eq("site_id", f.Site)
	eq("project_id", f.Project)
	eq("created_by", f.CreatedBy)
	return d
}

func (s *Service) base(a Access, f Filter) bson.D {
	d := f.apply(mongox.NotDeleted(bson.D{}))
	if af := a.filter(); af != nil {
		d = append(d, bson.E{Key: "$and", Value: bson.A{af}})
	}
	return d
}

// List returns a page of visible events ordered by ID, as the reader sees them (see Access.View).
func (s *Service) List(ctx context.Context, a Access, f Filter, after string, limit int) ([]Event, error) {
	found, err := store.Page[Event](ctx, s.Store.Calendar, s.base(a, f), after, limit)
	if err != nil {
		return nil, problem.Unavailable("event store unavailable").Wrap(err)
	}
	out := make([]Event, 0, len(found))
	for _, e := range found {
		if v, ok := a.View(e); ok {
			out = append(out, v)
		}
	}
	return out, nil
}

// Window returns the events visible (Busy or Full) to a having an occurrence overlapping [from, to).
func (s *Service) Window(ctx context.Context, from, to time.Time, a Access, f Filter) ([]Event, error) {
	d := append(s.base(a, f), bson.E{Key: "first_start", Value: bson.D{{Key: "$lt", Value: to}}},
		bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "last_end", Value: nil}},
			bson.D{{Key: "last_end", Value: bson.D{{Key: "$gt", Value: from}}}},
		}})
	out, err := store.Find[Event](ctx, s.Store.Calendar, d,
		options.Find().SetSort(bson.D{{Key: "first_start", Value: 1}}).SetLimit(MaxCandidates))
	if err != nil {
		return nil, problem.Unavailable("event store unavailable").Wrap(err)
	}
	return out, nil
}

// Occurrence is one instance of an event.
type Occurrence struct {
	// ID is the event ID, suffixed with ":<start unix seconds>" for recurring events.
	ID                    string    `json:"id"`
	EventID               string    `json:"event_id"`
	Title                 string    `json:"title"`
	Description           string    `json:"description"`
	StartsAt              time.Time `json:"starts_at"`
	EndsAt                time.Time `json:"ends_at"`
	AllDay                bool      `json:"all_day"`
	Timezone              string    `json:"timezone"`
	SiteID                string    `json:"site_id"`
	Location              string    `json:"location"`
	ExternalGuestsAllowed bool      `json:"external_guests_allowed"`
	Visibility            string    `json:"visibility"`
	ProjectID             string    `json:"project_id,omitempty"`
	ItemIDs               []string  `json:"item_ids"`
	Recurring             bool      `json:"recurring"`
	CreatedBy             string    `json:"created_by"`
	// Busy marks a private occurrence shown as reserved (redacted).
	Busy bool `json:"busy"`
}

func occurrenceOf(e Event, start, end time.Time) Occurrence {
	id := e.ID
	if e.Recurring() {
		id = e.ID + ":" + strconv.FormatInt(start.Unix(), 10)
	}
	loc := e.TZ()
	items := e.ItemIDs
	if items == nil {
		items = []string{}
	}
	return Occurrence{
		ID: id, EventID: e.ID, Title: e.Title, Description: e.Description, StartsAt: start.In(loc), EndsAt: end.In(loc),
		AllDay: e.AllDay, Timezone: e.Timezone, SiteID: e.SiteID, Location: e.Location, ExternalGuestsAllowed: e.ExternalGuestsAllowed,
		Visibility: e.Visibility, ProjectID: e.ProjectID, ItemIDs: items, Recurring: e.Recurring(), CreatedBy: e.CreatedBy,
		Busy: e.Busy,
	}
}

func compareOcc(a Occurrence, aStart int64, b Occurrence, bStart int64) int {
	return cmp.Or(cmp.Compare(aStart, bStart), cmp.Compare(a.ID, b.ID))
}

// Occurrences returns the visible occurrences overlapping [from, to), sorted by start then ID,
// paginated over occurrences (cursor key: start unix seconds).
func (s *Service) Occurrences(ctx context.Context, from, to time.Time, a Access, f Filter, p pagination.Params) (pagination.Page[Occurrence], error) {
	events, err := s.Window(ctx, from, to, a, f)
	if err != nil {
		return pagination.Page[Occurrence]{}, err
	}
	var after *Occurrence
	var afterStart int64
	if p.After != nil {
		if afterStart, err = strconv.ParseInt(p.After.Key, 10, 64); err != nil {
			return pagination.Page[Occurrence]{}, problem.BadRequest("invalid_cursor", "cursor is malformed")
		}
		after = &Occurrence{ID: p.After.ID}
	}
	var out []Occurrence
	for _, e := range events {
		switch a.Level(e) {
		case Hidden:
			continue
		case Busy:
			e = e.Redacted()
		}
		occ, err := e.Series().Between(from, to, 0)
		if err != nil {
			return pagination.Page[Occurrence]{}, problem.Internal(fmt.Errorf("expand %s: %w", e.ID, err))
		}
		for _, o := range occ {
			v := occurrenceOf(e, o.Start, o.End)
			if after == nil || compareOcc(v, o.Start.Unix(), *after, afterStart) > 0 {
				out = append(out, v)
			}
		}
	}
	slices.SortFunc(out, func(x, y Occurrence) int { return compareOcc(x, x.StartsAt.Unix(), y, y.StartsAt.Unix()) })
	if len(out) > p.Limit+1 {
		out = out[:p.Limit+1]
	}
	return pagination.NewPage(out, p.Limit, func(o Occurrence) pagination.Cursor {
		return pagination.Cursor{ID: o.ID, Key: strconv.FormatInt(o.StartsAt.Unix(), 10)}
	}), nil
}
