// Package signingtest fakes the signatures service for the tests of owner services.
package signingtest

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
)

// Server is an in-memory signatures service.
type Server struct {
	URL       string
	mu        sync.Mutex
	down      bool
	envelopes map[string]*signing.Envelope
	requests  map[string]signing.NewEnvelope
	last      string
}

// Signer returns a principal signer with a fixed key.
func Signer(t testing.TB) *principal.Signer {
	t.Helper()
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// New starts a fake closed at the end of the test.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{envelopes: map[string]*signing.Envelope{}, requests: map[string]signing.NewEnvelope{}}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// SetDown makes every call fail with a 503.
func (s *Server) SetDown(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = down
}

// Last returns the last envelope created and its request.
func (s *Server) Last() (signing.Envelope, signing.NewEnvelope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == "" {
		return signing.Envelope{}, signing.NewEnvelope{}
	}
	return *s.envelopes[s.last], s.requests[s.last]
}

// Get returns an envelope.
func (s *Server) Get(id string) signing.Envelope {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.envelopes[id]
}

// Sign records the signature of one signer.
func (s *Server) Sign(id string, signer int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := time.Date(2026, 10, 7, 10, 5, 0, 0, time.UTC)
	s.envelopes[id].Signers[signer].SignedAt = &at
}

// Close sets the final status of an envelope; completing it gives it its archived files.
func (s *Server) Close(id, status string) signing.Envelope {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.envelopes[id]
	e.Status = status
	if status == signing.StatusCompleted {
		at := time.Date(2026, 10, 7, 10, 5, 0, 0, time.UTC)
		e.SignedFileID, e.CertificateFileID, e.CompletedAt = ids.New(), ids.New(), &at
	}
	return *e
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/internal/v1/envelopes"), "/")
	if rest == "" {
		var in signing.NewEnvelope
		_ = json.NewDecoder(r.Body).Decode(&in)
		id := ids.New()
		e := &signing.Envelope{ID: id, Owner: in.Owner, Status: signing.StatusPending}
		for i := range in.Signers {
			tok := "tok" + strconv.Itoa(i) + "-" + id
			e.Signers = append(e.Signers, signing.SignerState{Index: i, Token: tok, SigningURL: "https://sign.example.org/sign/" + tok})
		}
		s.envelopes[id], s.requests[id], s.last = e, in, id
		write(w, http.StatusCreated, e)
		return
	}
	id, action, _ := strings.Cut(rest, "/")
	e, ok := s.envelopes[id]
	switch {
	case !ok:
		w.WriteHeader(http.StatusNotFound)
	case action == "cancel" && e.Status != signing.StatusPending:
		write(w, http.StatusConflict, problem.Conflict("envelope_closed", "closed"))
	case action == "cancel":
		e.Status = signing.StatusCancelled
		write(w, http.StatusOK, e)
	default:
		write(w, http.StatusOK, e)
	}
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
