package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/contactimage"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func (h *Handler) registerSettings(g *gin.RouterGroup) {
	g.GET("/organization", h.organization)
	g.PUT("/organization", h.putOrganization)
	g.GET("/sites", h.sites)
	g.GET("/sites/:site", h.site)
	g.PUT("/sites/:site", h.putSite)
	g.DELETE("/sites/:site", h.deleteSite)
}

// publicSite is a site as shown on the public page.
type publicSite struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type publicSettings struct {
	model.Organization
	Sites             []publicSite      `json:"sites"`
	ContactEmailImage string            `json:"contact_email_image,omitempty"`
	ContactEmailAlt   map[string]string `json:"contact_email_alt,omitempty"`
}

// publicSettings serves the anonymous, cacheable organization settings.
func (h *Handler) publicSettings(c *gin.Context) {
	ctx := c.Request.Context()
	org, _, err := h.Store.Organization(ctx)
	if err != nil {
		httpx.Fail(c, unavailable(err))
		return
	}
	sites, err := h.Store.AllSites(ctx)
	if err != nil {
		httpx.Fail(c, unavailable(err))
		return
	}
	out := publicSettings{Organization: org, Sites: make([]publicSite, len(sites))}
	// Keep the legacy field empty even for authenticated callers: this response is publicly cached.
	out.ContactEmail = ""
	if org.ContactEmail != "" {
		out.ContactEmailImage = contactImagePath
		out.ContactEmailAlt = contactimage.Labels(org.ContactEmail)
	}
	for i, s := range sites {
		out.Sites[i] = publicSite(s)
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.JSON(http.StatusOK, out)
}

func (h *Handler) organization(c *gin.Context) {
	org, _, err := h.Store.Organization(c.Request.Context())
	httpx.Write(c, http.StatusOK, org, unavailable(err))
}

func (h *Handler) putOrganization(c *gin.Context) {
	var org model.Organization
	if !h.allow(c, "settings.organization.update", model.OrganizationARN) || !httpx.BindJSON(c, &org) {
		return
	}
	ctx := c.Request.Context()
	if err := h.Store.PutOrganization(ctx, org); err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.JSON(http.StatusOK, org)
}

func (h *Handler) sites(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ss, err := h.Store.ListSites(c.Request.Context(), after, limit+1)
	httpx.WritePage(c, ss, unavailable(err), limit, func(s model.Site) string { return s.ID })
}

func (h *Handler) site(c *gin.Context) {
	s, err := h.findSite(c, c.Param("site"))
	httpx.Write(c, http.StatusOK, s, err)
}

func (h *Handler) findSite(c *gin.Context, id string) (model.Site, error) {
	s, found, err := h.Store.Site(c.Request.Context(), id)
	if err == nil && !found {
		return s, problem.NotFound("site_not_found", "site not found")
	}
	return s, unavailable(err)
}

type siteBody struct {
	Name    string `json:"name" binding:"required,max=200"`
	Address string `json:"address" binding:"max=500"`
}

// siteParam validates the site slug and authorizes site management on it.
func (h *Handler) siteParam(c *gin.Context) (string, bool) {
	id := c.Param("site")
	if !arn.ValidSlug(id) {
		httpx.Fail(c, problem.Validation(map[string]string{"id": "slug"}))
		return "", false
	}
	return id, h.allow(c, "settings.site.manage", arn.Site(id))
}

func (h *Handler) putSite(c *gin.Context) {
	var b siteBody
	id, ok := h.siteParam(c)
	if !ok || !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	s := model.Site{ID: id, Name: strings.TrimSpace(b.Name), Address: strings.TrimSpace(b.Address)}
	if err := h.Store.PutSite(ctx, s); err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handler) deleteSite(c *gin.Context) {
	id, ok := h.siteParam(c)
	if !ok {
		return
	}
	if _, err := h.findSite(c, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c, h.Store.DeleteSite(c.Request.Context(), id))
}
