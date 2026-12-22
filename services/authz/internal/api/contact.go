package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/contactimage"
)

const contactImagePath = "/v1/public/settings/contact-email.svg"

// contactImage renders only the configured address; callers cannot supply arbitrary text.
func (h *Handler) contactImage(c *gin.Context) {
	org, _, err := h.Store.Organization(c.Request.Context())
	if err != nil {
		httpx.Fail(c, unavailable(err))
		return
	}
	if org.ContactEmail == "" {
		httpx.Fail(c, problem.NotFound("contact_not_configured", "contact address is not configured"))
		return
	}
	image, err := contactimage.Render(org.ContactEmail)
	if err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "image/svg+xml", image)
}
