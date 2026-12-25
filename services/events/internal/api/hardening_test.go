package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// The path of a personal feed is its credential: no span may hold it.
func TestCalendarTokenIsNotTraced(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	x := newHarness(t)
	var tok struct {
		Token string `json:"token"`
		URL   string `json:"url"`
	}
	x.Expect(x.Call(http.MethodPost, "/v1/events/me/calendar-token", "u1", nil), http.StatusCreated, &tok)
	_, file, ok := strings.Cut(tok.URL, "/v1/public/calendar/")
	if !ok {
		t.Fatalf("feed URL %q", tok.URL)
	}
	secret := strings.TrimSuffix(file, ".ics")
	for path, want := range map[string]int{file: http.StatusOK, secret: http.StatusNotFound} {
		x.Expect(x.Call(http.MethodGet, "/v1/public/calendar/"+path, "", nil), want, nil)
	}
	paths := 0
	for _, s := range spans.Ended() {
		for _, a := range s.Attributes() {
			if strings.Contains(a.Value.String(), secret) {
				t.Errorf("span %s: %s holds the token", s.Name(), a.Key)
			}
			if a.Key == "url.path" && a.Value.AsString() == "/v1/public/calendar/:file" {
				paths++
			}
		}
	}
	if paths != 2 {
		t.Fatalf("%d feed spans", paths)
	}
}

// Dense series stored before the write limits must not slow the public feeds down.
func TestStoredDenseSeriesDoNotHangTheFeeds(t *testing.T) {
	x := newHarness(t)
	pub, _ := x.seed()
	list := func(n int) string {
		return strings.Repeat("0,", n) + "1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23"
	}
	e, err := x.env.Events.Load(t.Context(), pub.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.ID, e.FirstStart = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	e.StartsAt, e.EndsAt = e.FirstStart, e.FirstStart.Add(time.Hour)
	e.Recurrence = &event.Recurrence{RRule: "FREQ=DAILY;BYHOUR=" + list(200) + ";BYMINUTE=" + list(200) + ";BYSECOND=" + list(200)}
	if _, err := x.env.Store.Calendar.InsertOne(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/v1/public/events?" + q(at(6, 0), at(21, 0)), "/v1/public/events/" + e.ID, "/v1/public/calendar.ics"} {
		begin := time.Now()
		x.Expect(x.Call(http.MethodGet, path, "", nil), http.StatusOK, nil)
		if took := time.Since(begin); took > 2*time.Second {
			t.Errorf("%s took %v", path, took)
		}
	}
	x.Expect(x.Call(http.MethodPost, "/v1/events", "u1", event.Details{Title: "x", SiteID: "paris", StartsAt: at(6, 0), EndsAt: at(6, 1),
		Recurrence: &event.Recurrence{RRule: "FREQ=DAILY;BYHOUR=0,1,2"}}), http.StatusUnprocessableEntity, nil)
}
