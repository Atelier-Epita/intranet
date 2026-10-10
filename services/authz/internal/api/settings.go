package api

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/contactimage"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

var siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func (h *Handler) registerSettings(g *gin.RouterGroup) {
	g.GET("/organization", h.organization)
	g.PUT("/organization", h.putOrganization)
	g.GET("/sites", h.sites)
	g.GET("/sites/:site", h.site)
	g.PUT("/sites/:site", h.putSite)
	g.DELETE("/sites/:site", h.deleteSite)
}

func storeDown(c *gin.Context, err error) {
	httpx.Fail(c, problem.Unavailable("store unavailable").Wrap(err))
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
		storeDown(c, err)
		return
	}
	sites, err := h.Store.AllSites(ctx)
	if err != nil {
		storeDown(c, err)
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
	if err != nil {
		storeDown(c, err)
		return
	}
	c.JSON(http.StatusOK, org)
}

func (h *Handler) putOrganization(c *gin.Context) {
	var org model.Organization
	if !h.allow(c, "settings.organization.update", model.OrganizationARN) || !httpx.BindJSON(c, &org) {
		return
	}
	ctx := c.Request.Context()
	rec := audit.New(ctx, model.Service, "settings.organization.update", model.OrganizationARN.String(), audit.Success)
	if err := h.Store.PutOrganization(ctx, org, rec); err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.JSON(http.StatusOK, org)
}

func (h *Handler) sites(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok {
		return
	}
	ss, err := h.Store.ListSites(c.Request.Context(), after(p), p.Limit+1)
	if err != nil {
		storeDown(c, err)
		return
	}
	respondPage(c, ss, p.Limit, func(s model.Site) string { return s.ID })
}

func (h *Handler) site(c *gin.Context) {
	s, found, err := h.Store.Site(c.Request.Context(), c.Param("site"))
	switch {
	case err != nil:
		storeDown(c, err)
	case !found:
		httpx.Fail(c, problem.NotFound("site_not_found", "site not found"))
	default:
		c.JSON(http.StatusOK, s)
	}
}

type siteBody struct {
	Name    string `json:"name" binding:"required,max=200"`
	Address string `json:"address" binding:"max=500"`
}

// siteParam validates the site slug and authorizes site management on it.
func (h *Handler) siteParam(c *gin.Context) (string, bool) {
	id := c.Param("site")
	if !siteRe.MatchString(id) {
		httpx.Fail(c, problem.Validation(map[string]string{"id": "slug"}))
		return "", false
	}
	return id, h.allow(c, "settings.site.manage", model.SiteARN(id))
}

func (h *Handler) putSite(c *gin.Context) {
	var b siteBody
	id, ok := h.siteParam(c)
	if !ok || !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	s := model.Site{ID: id, Name: strings.TrimSpace(b.Name), Address: strings.TrimSpace(b.Address)}
	rec := audit.New(ctx, model.Service, "settings.site.manage", model.SiteARN(id).String(), audit.Success)
	if err := h.Store.PutSite(ctx, s, rec); err != nil {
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
	ctx := c.Request.Context()
	if _, found, err := h.Store.Site(ctx, id); err != nil || !found {
		if err != nil {
			storeDown(c, err)
		} else {
			httpx.Fail(c, problem.NotFound("site_not_found", "site not found"))
		}
		return
	}
	rec := audit.New(ctx, model.Service, "settings.site.delete", model.SiteARN(id).String(), audit.Success)
	if _, err := h.Store.DeleteSite(ctx, id, rec); err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.Status(http.StatusNoContent)
}
