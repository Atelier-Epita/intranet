package discordapi

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/gateway"
)

// handlerTimeout bounds the handling of one gateway event.
const handlerTimeout = time.Minute

// DisgoGateway implements Gateway with intents GUILDS and GUILD_MEMBERS.
type DisgoGateway struct {
	Token string
	Log   *slog.Logger
	// URL overrides the gateway URL (tests).
	URL string
	// Options are extra gateway options (tests).
	Options []gateway.ConfigOpt
}

// Run implements Gateway: it connects, dispatches the guild and member events to h (each in its
// own goroutine, the gateway must not block) and returns when ctx is done or the connection is
// closed for good (e.g. disallowed intents).
func (g *DisgoGateway) Run(ctx context.Context, h Handler) error {
	fatal := make(chan error, 1)
	opts := []gateway.ConfigOpt{
		gateway.WithIntents(gateway.IntentGuilds, gateway.IntentGuildMembers),
		gateway.WithCloseHandler(func(_ gateway.Gateway, err error, reconnect bool) {
			if !reconnect {
				select {
				case fatal <- fmt.Errorf("discordapi: gateway closed: %w", err):
				default:
				}
			}
		}),
	}
	if g.URL != "" {
		opts = append(opts, gateway.WithURL(g.URL))
	}
	if g.Log != nil {
		opts = append(opts, gateway.WithLogger(g.Log))
	}
	opts = append(opts, g.Options...)
	gw := gateway.New(g.Token, func(_ gateway.Gateway, _ gateway.EventType, _ int, ev gateway.EventData) {
		Dispatch(ctx, h, ev)
	}, opts...)
	if err := gw.Open(ctx); err != nil {
		return fmt.Errorf("discordapi: gateway open: %w", err)
	}
	defer gw.Close(context.WithoutCancel(ctx))
	select {
	case <-ctx.Done():
		return nil
	case err := <-fatal:
		return err
	}
}

// Dispatch forwards one gateway event to h in the background.
func Dispatch(ctx context.Context, h Handler, ev gateway.EventData) {
	var fn func(context.Context)
	switch e := ev.(type) {
	case gateway.EventGuildCreate:
		fn = func(ctx context.Context) { h.GuildAvailable(ctx, e.ID.String()) }
	case gateway.EventGuildDelete:
		if e.Unavailable {
			return // outage, not a removal
		}
		fn = func(ctx context.Context) { h.GuildRemoved(ctx, e.ID.String()) }
	case gateway.EventGuildMemberAdd:
		if e.User.Bot {
			return
		}
		fn = func(ctx context.Context) { h.MemberJoined(ctx, e.GuildID.String(), e.User.ID.String()) }
	default:
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), handlerTimeout)
		defer cancel()
		fn(ctx)
	}()
}
