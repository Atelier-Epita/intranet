package index

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// Query is a search request. Filters are per-type access clauses (see package access): a
// document matches when one of them matches.
type Query struct {
	Text    string
	Filters []any
	Limit   int
	After   *pagination.Cursor
}

// Page is a page of results.
type Page struct {
	Items []model.Result
	Next  *pagination.Cursor
}

// match returns the relevance clause: prefix on the last token (search-as-you-type), typo tolerant
// fuzzy match (French and folded fields), edge n-grams and exact keywords (codes, numbers).
func match(q string) map[string]any {
	return map[string]any{"bool": map[string]any{"minimum_should_match": 1, "should": []any{
		map[string]any{"multi_match": map[string]any{"query": q, "type": "bool_prefix", "boost": 3,
			"fields": []string{"title", "title._2gram", "title._3gram"}}},
		map[string]any{"multi_match": map[string]any{"query": q, "fuzziness": "AUTO", "prefix_length": 1, "operator": "and",
			"fields": []string{"title^3", "title.fr^2", "subtitle", "subtitle.fr", "keywords^2", "body^0.5"}}},
		map[string]any{"multi_match": map[string]any{"query": q, "operator": "and",
			"fields": []string{"title.edge^1.5", "keywords.edge"}}},
		map[string]any{"match": map[string]any{"keywords.exact": map[string]any{"query": q, "boost": 5}}},
	}}}
}

// body builds the OpenSearch request of q.
func (q Query) body() map[string]any {
	b := map[string]any{
		"size":             q.Limit + 1,
		"track_total_hits": false,
		"_source":          []string{"type", "id", "title", "subtitle", "url"},
		"query": map[string]any{"bool": map[string]any{
			"must":   []any{match(q.Text)},
			"filter": []any{map[string]any{"bool": map[string]any{"should": q.Filters, "minimum_should_match": 1}}},
		}},
		"sort": []any{map[string]any{"_score": "desc"}, map[string]any{"key": "asc"}},
	}
	if q.After != nil {
		score, _ := strconv.ParseFloat(q.After.Key, 64)
		b["search_after"] = []any{score, q.After.ID}
	}
	return b
}

type hits struct {
	Hits struct {
		Hits []struct {
			Source model.Result `json:"_source"`
			Sort   []any        `json:"sort"`
		} `json:"hits"`
	} `json:"hits"`
}

// Search runs q. No filter means no readable type: the page is empty.
func (x *Index) Search(ctx context.Context, q Query) (Page, error) {
	var p Page
	if len(q.Filters) == 0 || strings.TrimSpace(q.Text) == "" {
		return p, nil
	}
	var res hits
	if err := x.do(ctx, http.MethodPost, "/"+x.Name+"/_search", q.body(), &res); err != nil {
		if statusOf(err) == http.StatusBadRequest {
			return p, problem.BadRequest("invalid_query", "the query could not be run")
		}
		return p, unavailable(err)
	}
	hs := res.Hits.Hits
	for _, h := range hs[:min(len(hs), q.Limit)] {
		p.Items = append(p.Items, h.Source)
	}
	if len(hs) > q.Limit && q.Limit > 0 {
		p.Next = cursorOf(hs[q.Limit-1].Sort)
	}
	return p, nil
}

// cursorOf encodes a hit sort value ([score, key]) as a cursor.
func cursorOf(sort []any) *pagination.Cursor {
	if len(sort) != 2 {
		return nil
	}
	key, _ := sort[1].(string)
	score, ok := sort[0].(float64)
	if key == "" || !ok {
		return nil
	}
	return &pagination.Cursor{ID: key, Key: strconv.FormatFloat(score, 'g', -1, 64)}
}
