// Package attachment serves the endpoint the files service calls to ask whether the caller may read
// or write the files attached to a resource.
package attachment

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ErrUnknownOwner is the answer for resources that do not exist or hold no files.
var ErrUnknownOwner = problem.NotFound("owner_not_found", "unknown attachment owner")

// Request asks for access to the files of Owner.
type Request struct {
	Owner arn.ARN
	// Parents are the parents given by the uploader, unverified.
	Parents []string
	Write   bool
}

// Register mounts POST /internal/v1/attachments/authorize (never routed by the gateway), which
// answers 204 when authorize returns nil. Owners that are not a top-level resource of service are
// refused before authorize is called.
func Register(r gin.IRouter, service string, authorize func(ctx context.Context, req Request) error) {
	r.POST("/internal/v1/attachments/authorize", principal.RequireAuth(), func(c *gin.Context) {
		var in struct {
			Owner   string   `json:"owner" binding:"required,max=256"`
			Parents []string `json:"parents" binding:"max=8"`
			Action  string   `json:"action" binding:"required,oneof=read write"`
		}
		if !httpx.BindJSON(c, &in) {
			return
		}
		o, err := arn.Parse(in.Owner)
		if err != nil || o.Service != service || len(o.Path) != 1 {
			httpx.Fail(c, ErrUnknownOwner)
			return
		}
		httpx.NoContent(c, authorize(c.Request.Context(), Request{Owner: o, Parents: in.Parents, Write: in.Action == "write"}))
	})
}

// Resource holds files, as loaded by its service.
type Resource interface {
	ARN() arn.ARN
	Parents() []arn.ARN
}

// Check requires "<service>.<type>.read", or ".update" to write, on the resource named by req.Owner with
// its real parents. err is the outcome of loading res; an owner naming another site is unknown.
func Check(ctx context.Context, authz authzclient.Authorizer, req Request, res Resource, err error) error {
	if err != nil {
		return err
	}
	a := res.ARN()
	if a.String() != req.Owner.String() {
		return ErrUnknownOwner
	}
	perm := a.Service + "." + a.Leaf().Type + ".read"
	if req.Write {
		perm = a.Service + "." + a.Leaf().Type + ".update"
	}
	return authz.Check(ctx, perm, a, res.Parents()...)
}
