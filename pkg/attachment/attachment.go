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
	// Write is set for uploads and deletions.
	Write bool
	// Delete is the file to delete, nil for the other actions.
	Delete *File
}

// File is a file about to be deleted.
type File struct {
	ID         string `json:"id"`
	Purpose    string `json:"purpose"`
	UploadedBy string `json:"uploaded_by"`
}

// Register mounts POST /internal/v1/attachments/authorize (never routed by the gateway), which
// answers 204 when authorize returns nil. Owners that are not a top-level resource of service are
// refused before authorize is called. The files service only asks about deletions for the owner types that
// decide them; an authorize ignoring Delete handles them as writes.
func Register(r gin.IRouter, service string, authorize func(ctx context.Context, req Request) error) {
	r.POST("/internal/v1/attachments/authorize", principal.RequireAuth(), func(c *gin.Context) {
		var in struct {
			Owner   string   `json:"owner" binding:"required,max=256"`
			Parents []string `json:"parents" binding:"max=8"`
			Action  string   `json:"action" binding:"required,oneof=read write delete"`
			File    *File    `json:"file" binding:"required_if=Action delete"`
		}
		if !httpx.BindJSON(c, &in) {
			return
		}
		owner, err := arn.Parse(in.Owner)
		if err != nil || owner.Service != service || len(owner.Path) != 1 {
			httpx.Fail(c, ErrUnknownOwner)
			return
		}
		req := Request{Owner: owner, Parents: in.Parents, Write: in.Action != "read"}
		if in.Action == "delete" {
			req.Delete = in.File
		}
		httpx.NoContent(c, authorize(c.Request.Context(), req))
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
