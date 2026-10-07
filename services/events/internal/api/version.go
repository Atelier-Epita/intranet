package api

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// expectedVersion reads the optional expected event version from the If-Match header
// (`3`, `"3"` or `W/"3"`) or the version query parameter; nil when both are absent.
func expectedVersion(c *gin.Context) (*int64, bool) {
	raw := strings.TrimSpace(c.GetHeader("If-Match"))
	if raw == "" {
		raw = c.Query("version")
	}
	if raw == "" {
		return nil, true
	}
	raw = strings.Trim(strings.TrimPrefix(raw, "W/"), `"`)
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 1 {
		httpx.Fail(c, problem.BadRequest("invalid_version", "expected version must be a positive integer"))
		return nil, false
	}
	return &v, true
}
