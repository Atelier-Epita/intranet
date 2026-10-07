package authzclient

import (
	"context"

	"connectrpc.com/connect"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxBatch is the number of checks sent per CheckMany call (the authz service limit).
const MaxBatch = 100

// Item is one check of a batch.
type Item struct {
	Permission string
	Target     arn.ARN
	Parents    []arn.ARN
}

// CheckMany evaluates several checks for the principal in ctx, in batches of MaxBatch. Each result
// is nil when allowed or the denial problem (as returned by Check); err reports a dependency failure.
// Anonymous principals are denied everything without a call.
func (c *Client) CheckMany(ctx context.Context, items []Item) ([]error, error) {
	out := make([]error, len(items))
	if !principal.FromContext(ctx).Authenticated() {
		for i := range out {
			out[i] = problem.Unauthorized("authentication required")
		}
		return out, nil
	}
	for start := 0; start < len(items); start += MaxBatch {
		batch := items[start:min(start+MaxBatch, len(items))]
		req := &authzv1.CheckManyRequest{PrincipalToken: principal.TokenFromContext(ctx)}
		for _, it := range batch {
			req.Items = append(req.Items, &authzv1.CheckItem{Permission: it.Permission, Resource: resource(it.Target, it.Parents)})
		}
		res, err := c.rpc.CheckMany(ctx, connect.NewRequest(req))
		if err != nil {
			return nil, problem.Unavailable("authorization service unavailable").Wrap(err)
		}
		results := res.Msg.GetResults()
		if len(results) != len(batch) {
			return nil, problem.Unavailable("authorization service returned an incomplete batch")
		}
		for i, r := range results {
			out[start+i] = denial(r)
		}
	}
	return out, nil
}
