package testenv

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
)

// Envelope returns a copy of an envelope of the fake signatures service.
func (u *Upstream) Envelope(id string) (clients.Envelope, clients.NewEnvelope) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return *u.Envelopes[id], u.Requests[id]
}

// CloseEnvelope sets the status of an envelope; completing it registers the signed document and
// the certificate as files of its owner.
func (u *Upstream) CloseEnvelope(id, status string) clients.Envelope {
	u.mu.Lock()
	defer u.mu.Unlock()
	e := u.Envelopes[id]
	e.Status = status
	if status == clients.EnvelopeCompleted {
		at := time.Date(2026, 10, 6, 10, 5, 0, 0, time.UTC)
		e.SignedFileID, e.CertificateFileID, e.CompletedAt = ids.New(), ids.New(), &at
		u.Files[e.SignedFileID] = File{Owner: e.Owner, Data: []byte("%PDF-signed")}
		u.Files[e.CertificateFileID] = File{Owner: e.Owner, Data: []byte("%PDF-certificate")}
	}
	return *e
}

// signatures fakes the internal envelope API of the signatures service.
func (u *Upstream) signatures(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/internal/v1/envelopes"), "/")
	if rest == "" && r.Method == http.MethodPost {
		var in clients.NewEnvelope
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || len(in.Signers) == 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		id := ids.New()
		u.Requests[id] = in
		u.Envelopes[id] = &clients.Envelope{ID: id, Owner: in.Owner, Status: clients.EnvelopePending,
			Signers: []clients.EnvelopeSignerState{{Index: 0, Token: "tok-" + id, SigningURL: "https://sign.example.org/sign/tok-" + id}}}
		writeJSON(w, u.Envelopes[id])
		return
	}
	id, action, _ := strings.Cut(rest, "/")
	e, ok := u.Envelopes[id]
	switch {
	case !ok:
		w.WriteHeader(http.StatusNotFound)
	case action == "cancel" && e.Status != clients.EnvelopePending:
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(problem.Conflict("envelope_closed", "closed"))
	case action == "cancel":
		e.Status = clients.EnvelopeCancelled
		writeJSON(w, e)
	default:
		writeJSON(w, e)
	}
}
