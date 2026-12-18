// Package api exposes the signatures internal API (owner services only) and the Documenso webhook.
// Nothing here is routed by the public gateway.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/envelope"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/files"
)

// WebhookPath receives the Documenso webhook calls.
const WebhookPath = "/hooks/documenso"

const (
	maxWebhookBody = 1 << 20
	syncTimeout    = 2 * time.Minute
	maxInflight    = 8
)

// Envelopes is the envelope service used by the handlers.
type Envelopes interface {
	Create(ctx context.Context, in envelope.CreateInput) (envelope.Envelope, error)
	Get(ctx context.Context, id string) (envelope.Envelope, error)
	Cancel(ctx context.Context, id string) (envelope.Envelope, error)
	Sync(ctx context.Context, id string) error
	SyncProvider(ctx context.Context, providerID string) error
}

// Handler serves the API.
type Handler struct {
	Envelopes Envelopes
	// WebhookSecret is compared with the X-Documenso-Secret header.
	WebhookSecret string
	// MaxBytes bounds a document to sign.
	MaxBytes int64
	Log      *slog.Logger
	inflight chan struct{}
}

// Register mounts the routes.
func (h *Handler) Register(r gin.IRouter) {
	h.inflight = make(chan struct{}, maxInflight)
	g := r.Group("/internal/v1/envelopes", requireService())
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.POST("/:id/cancel", h.cancel)
	g.POST("/:id/sync", h.sync)
	r.POST(WebhookPath, h.webhook)
}

// requireService only lets service principals through.
func requireService() gin.HandlerFunc {
	return func(c *gin.Context) {
		if p := principal.FromContext(c.Request.Context()); p.Kind != principal.KindService || p.ID == "" {
			httpx.Fail(c, problem.Forbidden("internal API reserved to services"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *Handler) create(c *gin.Context) {
	// The PDF travels base64 encoded in JSON: 4/3 of its size plus the other fields.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxBytes*4/3+64<<10)
	var in envelope.CreateInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	e, err := h.Envelopes.Create(c.Request.Context(), in)
	h.respond(c, http.StatusCreated, e, err)
}

func (h *Handler) get(c *gin.Context) {
	e, err := h.Envelopes.Get(c.Request.Context(), c.Param("id"))
	h.respond(c, http.StatusOK, e, err)
}

func (h *Handler) cancel(c *gin.Context) {
	e, err := h.Envelopes.Cancel(c.Request.Context(), c.Param("id"))
	h.respond(c, http.StatusOK, e, err)
}

// sync refreshes an envelope now (the signing page reported a completion).
func (h *Handler) sync(c *gin.Context) {
	ctx := c.Request.Context()
	if _, err := h.Envelopes.Get(ctx, c.Param("id")); err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Envelopes.Sync(ctx, c.Param("id")); err != nil {
		httpx.Fail(c, err)
		return
	}
	e, err := h.Envelopes.Get(ctx, c.Param("id"))
	h.respond(c, http.StatusOK, e, err)
}

func (h *Handler) respond(c *gin.Context, status int, e envelope.Envelope, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(status, e)
}

type webhookBody struct {
	Event   string `json:"event"`
	Payload struct {
		EnvelopeID string `json:"envelopeId"`
	} `json:"payload"`
}

// webhook authenticates a Documenso call and refreshes the envelope in the background: Documenso
// gives up after 10 s, archiving may take longer, and the reconciliation job catches any miss.
func (h *Handler) webhook(c *gin.Context) {
	got := c.GetHeader("X-Documenso-Secret")
	if h.WebhookSecret == "" || subtle.ConstantTimeCompare([]byte(got), []byte(h.WebhookSecret)) != 1 {
		httpx.Fail(c, problem.Unauthorized("invalid webhook secret"))
		return
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxWebhookBody+1))
	if err != nil || len(raw) > maxWebhookBody {
		httpx.Fail(c, problem.BadRequest("invalid_body", "webhook body unreadable or too large"))
		return
	}
	var body webhookBody
	if err := json.Unmarshal(raw, &body); err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_body", "webhook body is not JSON"))
		return
	}
	select {
	case h.inflight <- struct{}{}:
		ctx := principal.WithContext(context.WithoutCancel(c.Request.Context()),
			principal.Principal{ID: files.ServiceID, Kind: principal.KindService, RequestID: principal.FromContext(c.Request.Context()).RequestID})
		go h.syncProvider(ctx, body.Payload.EnvelopeID, body.Event)
	default:
		h.Log.WarnContext(c.Request.Context(), "webhook sync skipped, left to the reconciliation job", "event", body.Event)
	}
	c.Status(http.StatusAccepted)
}

func (h *Handler) syncProvider(ctx context.Context, providerID, event string) {
	defer func() { <-h.inflight }()
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	if err := h.Envelopes.SyncProvider(ctx, providerID); err != nil {
		h.Log.WarnContext(ctx, "webhook sync failed", "event", event, "err", err)
	}
}
