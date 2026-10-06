package api

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
)

// multipartSlack is the room left for form fields around an uploaded photo.
const multipartSlack = 64 << 10

var errNoFile = errors.New("api: no file")

// upload reads the multipart file field, bounded by MaxPhotoBytes; errNoFile when absent.
func (h *Handler) upload(c *gin.Context, field string) ([]byte, error) {
	fh, err := c.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		return nil, errNoFile
	}
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		return nil, problem.PayloadTooLarge("photo is too large")
	}
	if err != nil {
		return nil, problem.BadRequest("invalid_multipart", "a multipart form is expected")
	}
	if fh.Size > h.MaxPhotoBytes {
		return nil, problem.PayloadTooLarge("photo is too large")
	}
	f, err := fh.Open()
	if err != nil {
		return nil, problem.BadRequest("invalid_file", "file cannot be read")
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, h.MaxPhotoBytes+1))
	if err != nil || int64(len(data)) > h.MaxPhotoBytes {
		return nil, problem.PayloadTooLarge("photo is too large")
	}
	return data, nil
}

// limitBody bounds a multipart request.
func (h *Handler) limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxPhotoBytes+multipartSlack)
}

func isMultipart(c *gin.Context) bool {
	return strings.HasPrefix(c.ContentType(), "multipart/form-data")
}

// loadPerson loads :id and checks perm on it.
func (h *Handler) loadPerson(c *gin.Context, perm string) (person.Person, bool) {
	p, err := h.Persons.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, h.check(c, perm, person.ARN(p.ID), p.Parents()...)
}

func (h *Handler) listPersons(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.scope(ctx, PermPersonManage)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f := person.Filter{Scope: scope, Query: c.Query("q"), Status: c.Query("status"), Site: c.Query("site")}
	if f.Status != "" && !slices.Contains([]string{person.StatusActive, person.StatusArchived, person.StatusShredded}, f.Status) {
		httpx.Fail(c, problem.Validation(map[string]string{"status": "oneof"}))
		return
	}
	items, err := h.Persons.List(ctx, f, after, pg.Limit+1)
	respond(c, items, err, pg.Limit, func(v person.View) string { return v.ID })
}

func (h *Handler) createPerson(c *gin.Context) {
	var in person.Input
	var photo *person.Photo
	if isMultipart(c) {
		h.limitBody(c)
		data, err := h.upload(c, "photo")
		switch {
		case err == nil:
			photo = &person.Photo{Data: data}
		case !errors.Is(err, errNoFile):
			httpx.Fail(c, err)
			return
		}
		if err := c.ShouldBind(&in); err != nil {
			httpx.Fail(c, problem.BadRequest("invalid_form", "invalid form fields"))
			return
		}
	} else if !httpx.BindJSON(c, &in) {
		return
	}
	if !person.ValidSite(in.SiteID) {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "site"}))
		return
	}
	if !h.check(c, PermPersonManage, person.Collection, arn.New("settings", in.SiteID, "site", in.SiteID)) {
		return
	}
	ctx := c.Request.Context()
	p, err := h.Persons.Create(ctx, in, photo)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, h.Persons.View(ctx, p))
}

func (h *Handler) getPerson(c *gin.Context) {
	p, ok := h.loadPerson(c, PermPersonManage)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, h.Persons.View(c.Request.Context(), p))
}

func (h *Handler) updatePerson(c *gin.Context) {
	var patch person.Patch
	if !httpx.BindJSON(c, &patch) {
		return
	}
	p, ok := h.loadPerson(c, PermPersonManage)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	p, err := h.Persons.Update(ctx, p.ID, patch)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.Persons.View(ctx, p))
}

func (h *Handler) replacePhoto(c *gin.Context) {
	p, ok := h.loadPerson(c, PermPersonManage)
	if !ok {
		return
	}
	h.limitBody(c)
	data, err := h.upload(c, "photo")
	if errors.Is(err, errNoFile) {
		err = problem.Validation(map[string]string{"photo": "required"})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	if p, err = h.Persons.ReplacePhoto(ctx, p.ID, person.Photo{Data: data}); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.Persons.View(ctx, p))
}
