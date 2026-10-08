package api

import (
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// ExtractKinds lists the document kinds understood by vision.
var ExtractKinds = []string{"auto", "fr_id_card", "epita_card"}

// noStore marks a response carrying identity data as never cacheable.
func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.Header("X-Content-Type-Options", "nosniff")
}

// extract forwards an ID document photo to vision and returns the editable fields.
// Nothing is stored; the processing is audited (identifiers only).
func (h *Handler) extract(c *gin.Context) {
	if !h.check(c, PermPersonManage, person.Collection) {
		return
	}
	h.limitBody(c)
	data, err := h.upload(c, "image")
	if errors.Is(err, errNoFile) {
		err = problem.Validation(map[string]string{"image": "required"})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	kind := c.DefaultPostForm("kind", "auto")
	if !slices.Contains(ExtractKinds, kind) {
		httpx.Fail(c, problem.Validation(map[string]string{"kind": "oneof"}))
		return
	}
	if _, ok := person.SniffPhoto(data); !ok {
		httpx.Fail(c, problem.UnsupportedMediaType("photo must be jpeg, png, webp or heic"))
		return
	}
	ctx := c.Request.Context()
	if err := h.Persons.Store.Audit(ctx, store.Record(ctx, "borrowing.identity.extract", person.Collection.String())); err != nil {
		httpx.Fail(c, problem.Unavailable("audit unavailable").Wrap(err))
		return
	}
	out, err := h.Vision.ExtractIdentity(ctx, clients.Image{Name: "document", Data: data}, kind)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, out)
}

// loadIdentity authorizes an identity read of :id (sensitive permission and step-up).
func (h *Handler) loadIdentity(c *gin.Context) (person.Person, bool) {
	p, ok := h.loadPerson(c, PermIdentityRead)
	return p, ok && h.steppedUp(c)
}

// identity returns the decrypted identity; every access is audited.
func (h *Handler) identity(c *gin.Context) {
	p, ok := h.loadIdentity(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	id, err := h.Persons.Identity(ctx, p)
	if err == nil {
		err = h.Persons.AuditRead(ctx, PermIdentityRead, p, map[string]string{"field": "identity"})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, id)
}

// photo streams the decrypted ID photo (never a presigned URL); every access is audited.
func (h *Handler) photo(c *gin.Context) {
	p, ok := h.loadIdentity(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	data, ct, err := h.Persons.Photo(ctx, p)
	if err == nil {
		err = h.Persons.AuditRead(ctx, PermIdentityRead, p, map[string]string{"field": "photo"})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	noStore(c)
	c.Header("Content-Disposition", `inline; filename="identity"`)
	c.Data(http.StatusOK, ct, data)
}
