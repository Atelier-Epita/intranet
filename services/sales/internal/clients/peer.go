// Package clients calls files, finance, inventory and projects on behalf of the caller: its principal
// token is forwarded, so that each service applies the caller's own permissions.
package clients

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// maxBody bounds the answers read: a page of 200 items with their tasks takes a few MiB.
const maxBody = 8 << 20

var client = &http.Client{Timeout: 15 * time.Second}

// peer is a service whose refusals (unlike with svcclient) tell the caller why.
type peer struct {
	name, base string
	http       *http.Client
	// forbidden is the detail of the answer when the caller misses a permission of the peer.
	forbidden string
	// refused maps the other 4xx answers, given the problem sent by the peer.
	refused func(status int, answer problem.Problem) error
}

func newPeer(name, base, forbidden string, refused func(int, problem.Problem) error) peer {
	return peer{http: client, name: name, base: strings.TrimRight(base, "/"), forbidden: forbidden, refused: refused}
}

// call sends in as JSON (nil for no body) and decodes the answer into out (unless nil).
func (p peer) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return problem.Internal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.base+path, body)
	if err != nil {
		return problem.Internal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok := principal.TokenFromContext(ctx); tok != "" {
		req.Header.Set(principal.Header, tok)
	}
	if rid := principal.FromContext(ctx).RequestID; rid != "" {
		req.Header.Set(httpx.RequestIDHeader, rid)
	}
	res, err := p.http.Do(req)
	if err != nil {
		return problem.Unavailable(p.name + " unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	answer := json.NewDecoder(io.LimitReader(res.Body, maxBody))
	switch s := res.StatusCode; {
	case s == http.StatusForbidden || s == http.StatusUnauthorized:
		return problem.Forbidden(p.forbidden)
	case s == http.StatusTooManyRequests || s >= 500:
		return problem.Unavailable(p.name + " unavailable").Wrap(svcclient.StatusError(s))
	case s >= 300:
		var why problem.Problem
		_ = answer.Decode(&why)
		return p.refused(s, why)
	case out == nil:
		return nil
	}
	if err := answer.Decode(out); err != nil {
		return problem.BadGateway(p.name + " answered an invalid body").Wrap(err)
	}
	return nil
}

// refusal maps a 404 to the code and detail of missing, and the other refusals to a conflict with
// those of rejected, keeping the reason and the fields given by the peer.
func refusal(missing, rejected [2]string) func(int, problem.Problem) error {
	return func(status int, why problem.Problem) error {
		if status == http.StatusNotFound {
			return problem.NotFound(missing[0], missing[1])
		}
		p := problem.Conflict(rejected[0], cmp.Or(why.Code, rejected[1]))
		p.Fields = why.Fields
		return p
	}
}
