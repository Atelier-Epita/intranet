package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

type cacheKey struct{}

// decisionCache memoizes the authz decisions of one request (allowed or denied; dependency
// errors are not cached), so that guards and capabilities never ask twice.
type decisionCache struct {
	Authorizer // Lookup is not cached: called once per list
	m          map[string]error
}

func decisionKey(perm string, target arn.ARN, parents []arn.ARN) string {
	k := perm + "|" + target.String()
	for _, p := range parents {
		k += "|" + p.String()
	}
	return k
}

func (d *decisionCache) put(k string, err error) {
	if err == nil || authzclient.Denied(err) {
		d.m[k] = err
	}
}

// Check implements Authorizer.
func (d *decisionCache) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	k := decisionKey(perm, target, parents)
	if v, ok := d.m[k]; ok {
		return v
	}
	err := d.Authorizer.Check(ctx, perm, target, parents...)
	d.put(k, err)
	return err
}

// CheckMany implements Authorizer: only the decisions not yet known are asked, in one call.
func (d *decisionCache) CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error) {
	out := make([]error, len(items))
	var missing []authzclient.Item
	var at []int
	for i, it := range items {
		if v, ok := d.m[decisionKey(it.Permission, it.Target, it.Parents)]; ok {
			out[i] = v
			continue
		}
		missing, at = append(missing, it), append(at, i)
	}
	if len(missing) == 0 {
		return out, nil
	}
	res, err := d.Authorizer.CheckMany(ctx, missing)
	if err != nil {
		return nil, err
	}
	for j, i := range at {
		out[i] = res[j]
		d.put(decisionKey(missing[j].Permission, missing[j].Target, missing[j].Parents), res[j])
	}
	return out, nil
}

// cacheDecisions installs a per-request decision cache.
func (h *Handler) cacheDecisions(c *gin.Context) {
	d := &decisionCache{Authorizer: h.Authz, m: map[string]error{}}
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), cacheKey{}, d))
	c.Next()
}

// authz returns the decision cache of the request, or the plain authorizer.
func (h *Handler) authz(ctx context.Context) Authorizer {
	if d, ok := ctx.Value(cacheKey{}).(*decisionCache); ok {
		return d
	}
	return h.Authz
}
