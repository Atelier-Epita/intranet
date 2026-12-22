// Package index stores the search documents in OpenSearch: index template, versioned upserts and
// deletes, erasure and the ACL-filtered query.
package index

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/opensearch-project/opensearch-go/v4"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// Index is the search index. Writes use external versioning (event time in milliseconds), so
// replayed or out-of-order events never overwrite a newer document.
type Index struct {
	client *opensearch.Client
	name   string
	Clock  clock.Func
}

// New connects to OpenSearch.
func New(addresses []string, name string) (*Index, error) {
	c, err := opensearch.NewClient(opensearch.Config{Addresses: addresses, RequestTimeout: 15 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("index: client: %w", err)
	}
	return &Index{client: c, name: name}, nil
}

// statusError is an unexpected OpenSearch answer.
type statusError struct {
	Status int
	Body   string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("opensearch: status %d: %s", e.Status, e.Body)
}

func statusOf(err error) int {
	if e, ok := errors.AsType[*statusError](err); ok {
		return e.Status
	}
	return 0
}

// do sends body as JSON (nil for none) and decodes a 2xx answer.
func (x *Index) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, path, r)
	if err != nil {
		return err
	}
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := x.client.Stream(req)
	if res != nil {
		// A response may come with an error (e.g. a cancelled retry).
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return &statusError{Status: res.StatusCode, Body: string(raw[:min(len(raw), 500)])}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func unavailable(err error) error {
	return problem.Unavailable("search index unavailable").Wrap(err)
}

// Ping checks that OpenSearch answers (readiness).
func (x *Index) Ping(ctx context.Context) error { return x.do(ctx, http.MethodGet, "/", nil, nil) }

// Ensure installs the index template and creates the index; created reports a new index (which
// needs a backfill).
func (x *Index) Ensure(ctx context.Context) (created bool, err error) {
	if err := x.do(ctx, http.MethodPut, "/_index_template/"+x.name, template(x.name), nil); err != nil {
		return false, fmt.Errorf("index: template: %w", err)
	}
	err = x.do(ctx, http.MethodPut, "/"+x.name, nil, nil)
	if statusOf(err) == http.StatusBadRequest && strings.Contains(err.Error(), "resource_already_exists_exception") {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("index: create: %w", err)
	}
	return true, nil
}

type stored struct {
	model.Document
	Key       string    `json:"key"`
	IndexedAt time.Time `json:"indexed_at"`
}

func (x *Index) docPath(key string, version int64) string {
	return "/" + x.name + "/_doc/" + url.PathEscape(key) + "?version_type=external_gte&version=" + fmt.Sprint(max(version, 1))
}

// Upsert stores d at version (milliseconds). A newer stored version wins silently.
func (x *Index) Upsert(ctx context.Context, d model.Document, version int64) error {
	err := x.do(ctx, http.MethodPut, x.docPath(d.Key(), version), stored{Document: d, Key: d.Key(), IndexedAt: x.Clock.Now()}, nil)
	if err != nil && statusOf(err) != http.StatusConflict {
		return unavailable(err)
	}
	return nil
}

// Delete removes a document at version (milliseconds). Missing documents and newer versions are ignored.
func (x *Index) Delete(ctx context.Context, typ, id string, version int64) error {
	err := x.do(ctx, http.MethodDelete, x.docPath(model.Key(typ, id), version), nil, nil)
	if s := statusOf(err); err != nil && s != http.StatusNotFound && s != http.StatusConflict {
		return unavailable(err)
	}
	return nil
}

// byQuery runs a _delete_by_query or _update_by_query request.
func (x *Index) byQuery(ctx context.Context, op string, body any) error {
	if err := x.do(ctx, http.MethodPost, "/"+x.name+"/"+op+"?conflicts=proceed&refresh=true", body, nil); err != nil {
		return unavailable(err)
	}
	return nil
}

// EraseMember deletes the member document and removes the member ID from every ACL field.
func (x *Index) EraseMember(ctx context.Context, id string) error {
	err := x.byQuery(ctx, "_delete_by_query", map[string]any{"query": map[string]any{"bool": map[string]any{"filter": []any{
		term("type", model.TypeMember), term("id", id)}}}})
	if err != nil {
		return err
	}
	var should []any
	for _, f := range []string{"acl.creator_id", "acl.borrower_id", "acl.invitee_ids", "acl.member_ids"} {
		should = append(should, term(f, id))
	}
	return x.byQuery(ctx, "_update_by_query", map[string]any{
		"query":  map[string]any{"bool": map[string]any{"should": should, "minimum_should_match": 1}},
		"script": map[string]any{"lang": "painless", "params": map[string]any{"id": id}, "source": eraseScript},
	})
}

const eraseScript = `def a = ctx._source.acl;
if (a == null) { return; }
if (a.creator_id == params.id) { a.remove('creator_id'); }
if (a.borrower_id == params.id) { a.remove('borrower_id'); }
for (f in ['invitee_ids', 'member_ids']) { if (a[f] != null) { a[f].removeIf(v -> v == params.id); } }`

// PurgeStale deletes the documents of typ not written since before (end of a backfill).
func (x *Index) PurgeStale(ctx context.Context, typ string, before time.Time) error {
	return x.byQuery(ctx, "_delete_by_query", map[string]any{"query": map[string]any{"bool": map[string]any{"filter": []any{
		term("type", typ),
		map[string]any{"range": map[string]any{"indexed_at": map[string]any{"lt": before.UTC().Format(time.RFC3339Nano)}}},
	}}}})
}

// Refresh makes recent writes searchable (tests and backfill end).
func (x *Index) Refresh(ctx context.Context) error {
	return x.do(ctx, http.MethodPost, "/"+x.name+"/_refresh", nil, nil)
}

func term(field string, v any) map[string]any {
	return map[string]any{"term": map[string]any{field: v}}
}
