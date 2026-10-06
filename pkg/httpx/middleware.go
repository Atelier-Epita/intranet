package httpx

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// RequestIDKey is the Gin context key and header holding the request ID.
const (
	RequestIDKey    = "request_id"
	RequestIDHeader = "X-Request-Id"
)

var requestIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

// RequestID reuses a well-formed incoming request ID or generates one.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !requestIDRe.MatchString(id) {
			id = ids.New()
			c.Request.Header.Set(RequestIDHeader, id)
		}
		c.Set(RequestIDKey, id)
		c.Header(RequestIDHeader, id)
		c.Next()
	}
}

// Problems renders the last error attached to the context as problem+json.
func Problems(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		p := problem.From(c.Errors.Last().Err)
		if p.Status >= http.StatusInternalServerError {
			log.ErrorContext(c.Request.Context(), "request failed", "code", p.Code, "err", errors.Unwrap(p))
		}
		out := *p
		out.Instance = c.GetString(RequestIDKey)
		if c.Writer.Size() > 0 {
			return
		}
		c.Header("Content-Type", "application/problem+json")
		c.JSON(p.Status, out)
	}
}

// Fail attaches err to the context, sets its status and aborts the request.
// The Problems middleware renders the body.
func Fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.AbortWithStatus(problem.From(err).Status)
}

// BindJSON decodes and validates the body into dst, failing the request on error.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		Fail(c, bindProblem(err))
		return false
	}
	return true
}

// BindQuery decodes and validates query parameters into dst.
func BindQuery(c *gin.Context, dst any) bool {
	if err := c.ShouldBindQuery(dst); err != nil {
		Fail(c, bindProblem(err))
		return false
	}
	return true
}

func bindProblem(err error) *problem.Problem {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return problem.BadRequest("invalid_body", "request body is malformed")
	}
	fields := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		fields[jsonName(fe.Namespace())] = fe.Tag()
	}
	return problem.Validation(fields)
}

// jsonName turns "Struct.Field.Sub" into "field.sub".
func jsonName(ns string) string {
	parts := strings.Split(ns, ".")
	if len(parts) > 1 {
		parts = parts[1:]
	}
	for i, p := range parts {
		parts[i] = toSnake(p)
	}
	return strings.Join(parts, ".")
}

func toSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 && s[i-1] >= 'a' && s[i-1] <= 'z' {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}
