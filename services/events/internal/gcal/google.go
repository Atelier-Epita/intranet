package gcal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2/google"
	calendar "google.golang.org/api/calendar/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

// Google implements Calendar with the Google Calendar API v3.
type Google struct {
	svc        *calendar.Service
	calendarID string
}

// NewGoogle builds a client from a service account key; the calendar must be shared with
// the service account ("make changes to events").
func NewGoogle(ctx context.Context, saJSONFile, calendarID string) (*Google, error) {
	key, err := os.ReadFile(filepath.Clean(saJSONFile)) // #nosec G304 -- operator-provided path
	if err != nil {
		return nil, fmt.Errorf("gcal: read service account: %w", err)
	}
	conf, err := google.JWTConfigFromJSON(key, calendar.CalendarEventsScope)
	if err != nil {
		return nil, fmt.Errorf("gcal: service account: %w", err)
	}
	return NewGoogleWithOptions(ctx, calendarID, option.WithHTTPClient(conf.Client(ctx)))
}

// NewGoogleWithOptions builds a client with explicit options (tests use a fake endpoint).
func NewGoogleWithOptions(ctx context.Context, calendarID string, opts ...option.ClientOption) (*Google, error) {
	svc, err := calendar.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("gcal: calendar service: %w", err)
	}
	return &Google{svc: svc, calendarID: calendarID}, nil
}

func status(err error) int {
	var gerr *googleapi.Error
	if errors.As(err, &gerr) {
		return gerr.Code
	}
	return 0
}

func when(t time.Time, allDay bool, tz string) *calendar.EventDateTime {
	if allDay {
		return &calendar.EventDateTime{Date: t.Format(time.DateOnly)}
	}
	return &calendar.EventDateTime{DateTime: t.Format(time.RFC3339), TimeZone: tz}
}

func toGoogle(id string, e Event) *calendar.Event {
	return &calendar.Event{
		Id: id, Summary: e.Summary, Description: e.Description, Location: e.Location,
		Start: when(e.Start, e.AllDay, e.TimeZone), End: when(e.End, e.AllDay, e.TimeZone),
		Recurrence: e.Recurrence, Status: "confirmed", Visibility: "public", Transparency: "opaque",
		ExtendedProperties: &calendar.EventExtendedProperties{Private: map[string]string{"atl_event_id": e.SourceID}},
		ForceSendFields:    []string{"Recurrence", "Description", "Location"},
	}
}

// Put implements Calendar: update first (also revives cancelled events), insert when missing.
func (g *Google) Put(ctx context.Context, googleID string, e Event) error {
	ge := toGoogle(googleID, e)
	_, err := g.svc.Events.Update(g.calendarID, googleID, ge).Context(ctx).Do()
	if status(err) == http.StatusNotFound {
		_, err = g.svc.Events.Insert(g.calendarID, ge).Context(ctx).Do()
	}
	if err != nil {
		return fmt.Errorf("gcal: put %s: %w", googleID, err)
	}
	return nil
}

// Delete implements Calendar.
func (g *Google) Delete(ctx context.Context, googleID string) error {
	err := g.svc.Events.Delete(g.calendarID, googleID).Context(ctx).Do()
	switch status(err) {
	case http.StatusNotFound, http.StatusGone:
		return nil
	}
	if err != nil {
		return fmt.Errorf("gcal: delete %s: %w", googleID, err)
	}
	return nil
}
