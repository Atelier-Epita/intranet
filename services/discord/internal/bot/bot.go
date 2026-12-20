// Package bot runs the background side of the service: the gateway connection (one replica,
// under a lease) and the periodic reconcile.
package bot

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Guilds records the guilds joined and left.
type Guilds interface {
	Joined(ctx context.Context, id string) error
	Left(ctx context.Context, id string) error
	Discover(ctx context.Context) error
	FinishRevokes(ctx context.Context) error
}

// Roles reconciles member roles.
type Roles interface {
	ReconcileMember(ctx context.Context, guildID, discordUserID string) error
	ReconcileAll(ctx context.Context) error
}

// Events reconciles the Discord events.
type Events interface {
	SyncAll(ctx context.Context) error
}

// Bot handles the gateway events and the periodic reconcile.
type Bot struct {
	Guilds Guilds
	Roles  Roles
	Events Events
	Log    *slog.Logger
}

var _ discordapi.Handler = (*Bot)(nil)

func (b *Bot) warn(ctx context.Context, msg string, err error, args ...any) {
	if err != nil {
		b.Log.WarnContext(ctx, msg, append(args, "err", err)...)
	}
}

// GuildAvailable implements discordapi.Handler.
func (b *Bot) GuildAvailable(ctx context.Context, guildID string) {
	b.warn(ctx, "discord guild join failed", b.Guilds.Joined(store.ServiceContext(ctx), guildID), "guild", guildID)
}

// GuildRemoved implements discordapi.Handler.
func (b *Bot) GuildRemoved(ctx context.Context, guildID string) {
	b.warn(ctx, "discord guild removal failed", b.Guilds.Left(store.ServiceContext(ctx), guildID), "guild", guildID)
}

// MemberJoined implements discordapi.Handler.
func (b *Bot) MemberJoined(ctx context.Context, guildID, userID string) {
	b.warn(ctx, "discord member reconcile failed", b.Roles.ReconcileMember(store.ServiceContext(ctx), guildID, userID), "guild", guildID)
}

// Reconcile discovers the guilds, finishes the interrupted revocations, then reconciles every
// member role and every event.
func (b *Bot) Reconcile(ctx context.Context) error {
	ctx = store.ServiceContext(ctx)
	return errors.Join(b.Guilds.Discover(ctx), b.Guilds.FinishRevokes(ctx), b.Roles.ReconcileAll(ctx), b.Events.SyncAll(ctx))
}

// Lease is a renewable lock (pkg/lease).
type Lease interface {
	Acquire(ctx context.Context) (bool, error)
	Release(ctx context.Context) error
}

// RunLeased runs fn while this replica holds l, renewing it every renew; fn is cancelled when the
// lease is lost and restarted (after renew) when it returns early.
func RunLeased(ctx context.Context, l Lease, renew time.Duration, log *slog.Logger, fn func(context.Context) error) {
	t := time.NewTicker(renew)
	defer t.Stop()
	j := &job{fn: fn, log: log}
	defer func() {
		j.stop()
		_ = l.Release(context.WithoutCancel(ctx))
	}()
	for {
		ok, err := l.Acquire(ctx)
		if err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "lease acquire failed", "err", err)
		}
		if ok {
			j.ensure(ctx)
		} else {
			j.stop()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// job is a restartable background run of fn.
type job struct {
	fn     func(context.Context) error
	log    *slog.Logger
	cancel context.CancelFunc
	done   chan struct{}
}

// ensure starts fn unless it is running.
func (j *job) ensure(ctx context.Context) {
	if j.done != nil {
		select {
		case <-j.done:
			j.stop()
		default:
			return
		}
	}
	run, cancel := context.WithCancel(ctx)
	j.cancel, j.done = cancel, make(chan struct{})
	go func(done chan struct{}) {
		defer close(done)
		if err := j.fn(run); err != nil && run.Err() == nil {
			j.log.WarnContext(run, "leased job stopped", "err", err)
		}
	}(j.done)
}

// stop cancels fn and waits for it.
func (j *job) stop() {
	if j.done == nil {
		return
	}
	j.cancel()
	<-j.done
	j.cancel, j.done = nil, nil
}
