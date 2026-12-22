package moonraker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func server(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

func fast() *Client {
	c := New(time.Second, true)
	c.Backoff = time.Millisecond
	return c
}

func TestStatusAndHistory(t *testing.T) {
	calls := 0
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.Header.Get("X-Api-Key") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/printer/objects/query":
			if r.URL.RawQuery != "print_stats=state,filename&display_status=progress&extruder=temperature,target&heater_bed=temperature,target" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"result":{"status":{"print_stats":{"state":"printing","filename":"a.gcode"},"display_status":{"progress":0.25},"extruder":{"temperature":200,"target":210},"heater_bed":{"temperature":55,"target":60}}}}`))
		case "/server/history/list":
			_, _ = w.Write([]byte(`{"result":{"count":1,"jobs":[{"job_id":"000001","filename":"a.gcode","status":"completed","start_time":1700000000.5,"end_time":1700003600,"print_duration":3500,"filament_used":1234.5}]}}`))
		case "/server/history/job":
			_, _ = w.Write([]byte(`{"result":{"job":{"job_id":"` + r.URL.Query().Get("uid") + `","status":"in_progress","end_time":null}}}`))
		}
	})
	c := fast()
	st, err := c.Status(context.Background(), url+"/", "k")
	if err != nil || st.State != "printing" || st.Progress != 0.25 || st.BedTarget != 60 || calls != 2 {
		t.Fatalf("status: %+v %v (calls %d)", st, err, calls)
	}
	jobs, err := c.History(context.Background(), url, "k", 50)
	if err != nil || len(jobs) != 1 || jobs[0].FilamentUsed != 1234.5 || *jobs[0].EndTime != 1700003600 {
		t.Fatalf("history: %+v %v", jobs, err)
	}
	j, err := c.Job(context.Background(), url, "k", "000002")
	if err != nil || j.JobID != "000002" || j.EndTime != nil {
		t.Fatalf("job: %+v %v", j, err)
	}
	if _, err := c.Status(context.Background(), url, "bad"); !errors.Is(err, ErrUnauthorized) || Code(err) != "unauthorized" {
		t.Fatalf("unauthorized: %v", err)
	}
	if tm := Time(1700000000.5); tm == nil || tm.UnixMilli() != 1700000000500 || Time(0) != nil {
		t.Fatalf("time %v", tm)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]struct {
		h    http.HandlerFunc
		want error
	}{
		"not found":   {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }, ErrNotFound},
		"bad request": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }, ErrInvalid},
		"down":        {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }, ErrUnreachable},
		"garbage":     {func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }, ErrInvalid},
		"no result":   {func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) }, ErrInvalid},
		"wrong shape": {func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"result":[1]}`)) }, ErrInvalid},
		"no stats":    {func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"result":{"status":{}}}`)) }, ErrInvalid},
	}
	for name, c := range cases {
		if _, err := fast().Status(context.Background(), server(t, c.h), ""); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := fast().History(context.Background(), "http://127.0.0.1:1", "", 1); Code(err) != "unreachable" {
		t.Fatalf("unreachable: %v", err)
	}
	if _, err := fast().History(context.Background(), "http://[::1", "", 1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad url: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	down := server(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	c := fast()
	c.Backoff = time.Hour
	if _, err := c.Job(ctx, down, "", "x"); err == nil {
		t.Fatal("cancelled retry")
	}
}

func TestRedirectsNeverReceiveTheKey(t *testing.T) {
	var got []string
	target := server(t, func(_ http.ResponseWriter, r *http.Request) { got = append(got, r.Header.Get("X-Api-Key")) })
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
	})
	if _, err := fast().Status(context.Background(), url, "secret"); !errors.Is(err, ErrInvalid) || len(got) != 0 {
		t.Fatalf("redirect followed: %v, keys %q", err, got)
	}
}

func TestLocalAddressesAreRefused(t *testing.T) {
	calls := 0
	url := server(t, func(http.ResponseWriter, *http.Request) { calls++ })
	c := New(time.Second, false)
	c.Backoff = time.Hour // a refused address is not retried
	_, port, _ := strings.Cut(strings.TrimPrefix(url, "http://"), ":")
	for _, u := range []string{url, "http://localhost:" + port, "http://0.0.0.0:" + port, "http://[::ffff:127.0.0.1]:" + port} {
		if _, err := c.Status(context.Background(), u, "k"); Code(err) != "unreachable" {
			t.Errorf("%s: %v", u, err)
		}
	}
	if calls != 0 {
		t.Fatalf("%d calls reached this host", calls)
	}
	for addr, want := range map[string]bool{
		"127.8.0.1": true, "::1": true, "::": true, "0.1.2.3": true, "169.254.169.254": true, "fe80::1%eth0": true, "224.0.0.1": true,
		"::ffff:169.254.169.254": true, "64:ff9b::a9fe:a9fe": true, "2002:7f00:1::": true,
		"192.168.1.20": false, "10.0.0.5": false, "172.17.0.1": false, "100.64.0.7": false, "fd12::7": false, "8.8.8.8": false,
	} {
		if got := local(netip.MustParseAddr(addr)); got != want {
			t.Errorf("local(%s) = %v", addr, got)
		}
	}
}
