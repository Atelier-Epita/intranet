package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// planner collects the checks needed to compute capabilities, deduplicated, so that a whole page
// is decided with one CheckMany call.
type planner struct {
	uid string
	// session tells the signed-in user from their API keys.
	session bool
	items   []authzclient.Item
	index   map[string]int
}

// want registers a check and returns its result getter.
func (p *planner) want(perm string, target arn.ARN, parents ...arn.ARN) func([]bool) bool {
	k := decisionKey(perm, target, parents)
	i, ok := p.index[k]
	if !ok {
		i = len(p.items)
		p.index[k] = i
		p.items = append(p.items, authzclient.Item{Permission: perm, Target: target, Parents: parents})
	}
	return func(r []bool) bool { return r[i] }
}

// never is the getter of a check that is not needed.
func never([]bool) bool { return false }

// planFunc registers the checks of doc and returns the function setting its capabilities.
type planFunc[T any] func(p *planner, doc *T) func([]bool)

// withCaps computes the capabilities of docs for the caller; authz failures count as denied.
func withCaps[T any](h *Handler, ctx context.Context, docs []T, plan planFunc[T]) {
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // keys also need the submit scope, see planner.session
	p := &planner{uid: uid, session: session(ctx) != "", index: map[string]int{}}
	apply := make([]func([]bool), len(docs))
	for i := range docs {
		apply[i] = plan(p, &docs[i])
	}
	res := make([]bool, len(p.items))
	if len(p.items) > 0 {
		if errs, err := h.authz(ctx).CheckMany(ctx, p.items); err == nil {
			for i, e := range errs {
				res[i] = e == nil
			}
		}
	}
	for _, a := range apply {
		a(res)
	}
}

// sendDoc writes doc with the caller's capabilities, or fails with err.
func sendDoc[T any](h *Handler, c *gin.Context, status int, doc T, err error, plan planFunc[T]) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	docs := []T{doc}
	withCaps(h, c.Request.Context(), docs, plan)
	c.JSON(status, docs[0])
}

// sendPage writes a page (items fetched with limit+1) with the caller's capabilities.
func sendPage[T any](h *Handler, c *gin.Context, items []T, limit int, id func(T) string, plan planFunc[T]) {
	withCaps(h, c.Request.Context(), items[:min(len(items), limit)], plan)
	page(c, items, limit, id)
}
