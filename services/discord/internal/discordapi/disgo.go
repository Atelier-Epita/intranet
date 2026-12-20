package discordapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Disgo implements API with github.com/disgoorg/disgo.
type Disgo struct {
	rest     rest.Rest
	baseURL  string
	clientID string
	secret   string
	http     *http.Client

	mu    sync.Mutex
	botID string
}

// Options configures a Disgo client.
type Options struct {
	BotToken      string
	ApplicationID string
	ClientSecret  string
	// BaseURL overrides the API base URL (tests); default https://discord.com/api/v10.
	BaseURL string
	HTTP    *http.Client
}

// NewDisgo returns a Discord REST client.
func NewDisgo(o Options) *Disgo {
	if o.HTTP == nil {
		o.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	opts := []rest.ClientConfigOpt{rest.WithHTTPClient(o.HTTP), rest.WithUserAgent("DiscordBot (intranet, 1.0)")}
	base := rest.API + "v10"
	if o.BaseURL != "" {
		base = o.BaseURL
		opts = append(opts, rest.WithURL(base))
	}
	return &Disgo{rest: rest.New(rest.NewClient(o.BotToken, opts...)), baseURL: base,
		clientID: o.ApplicationID, secret: o.ClientSecret, http: o.HTTP}
}

// Close releases the client.
func (d *Disgo) Close(ctx context.Context) { d.rest.Close(ctx) }

// mapErr converts a REST error: 404 to ErrNotFound, other failures to problems.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var re *rest.Error
	if errors.As(err, &re) && re.Response != nil {
		switch s := re.Response.StatusCode; {
		case s == http.StatusNotFound:
			return ErrNotFound
		case s == http.StatusTooManyRequests || s >= 500:
			return problem.Unavailable("Discord unavailable").Wrap(err)
		case s == http.StatusForbidden:
			return problem.BadGateway("the bot lacks a Discord permission").WithCode("discord_forbidden").Wrap(err)
		}
		return problem.BadGateway("Discord rejected the request").WithCode("discord_error").Wrap(err)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return problem.Unavailable("Discord unavailable").Wrap(err)
}

func id(s string) (snowflake.ID, error) {
	v, err := snowflake.Parse(s)
	if err != nil || v == 0 {
		return 0, ErrNotFound
	}
	return v, nil
}

func ids2(a, b string) (snowflake.ID, snowflake.ID, error) {
	x, err := id(a)
	if err != nil {
		return 0, 0, err
	}
	y, err := id(b)
	return x, y, err
}

func ctxOpts(ctx context.Context, reason string) []rest.RequestOpt {
	opts := []rest.RequestOpt{rest.WithCtx(ctx)}
	if reason != "" {
		opts = append(opts, rest.WithReason(reason))
	}
	return opts
}

// BotUserID implements API (cached after the first call).
func (d *Disgo) BotUserID(ctx context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.botID != "" {
		return d.botID, nil
	}
	u, err := d.rest.GetCurrentUser("", rest.WithCtx(ctx))
	if err != nil {
		return "", mapErr(err)
	}
	d.botID = u.ID.String()
	return d.botID, nil
}

// Guilds implements API.
func (d *Disgo) Guilds(ctx context.Context) ([]Guild, error) {
	var out []Guild
	var after snowflake.ID
	for {
		page, err := d.rest.GetCurrentUserGuilds("", 0, after, 200, 0, false, rest.WithCtx(ctx))
		if err != nil {
			return nil, mapErr(err)
		}
		for _, g := range page {
			out = append(out, Guild{ID: g.ID.String(), Name: g.Name, IconURL: deref(g.IconURL())})
			after = g.ID
		}
		if len(page) < 200 {
			return out, nil
		}
	}
}

// Guild implements API.
func (d *Disgo) Guild(ctx context.Context, guildID string) (Guild, error) {
	gid, err := id(guildID)
	if err != nil {
		return Guild{}, err
	}
	g, err := d.rest.GetGuild(gid, false, rest.WithCtx(ctx))
	if err != nil {
		return Guild{}, mapErr(err)
	}
	return Guild{ID: g.ID.String(), Name: g.Name, IconURL: deref(g.IconURL())}, nil
}

func channelType(t discord.ChannelType) string {
	switch t {
	case discord.ChannelTypeGuildText:
		return ChannelText
	case discord.ChannelTypeGuildVoice:
		return ChannelVoice
	case discord.ChannelTypeGuildCategory:
		return ChannelCategory
	case discord.ChannelTypeGuildNews:
		return ChannelAnnouncement
	case discord.ChannelTypeGuildStageVoice:
		return ChannelStage
	case discord.ChannelTypeGuildForum:
		return ChannelForum
	}
	return ChannelOther
}

// Channels implements API.
func (d *Disgo) Channels(ctx context.Context, guildID string) ([]Channel, error) {
	gid, err := id(guildID)
	if err != nil {
		return nil, err
	}
	cs, err := d.rest.GetGuildChannels(gid, rest.WithCtx(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Channel, 0, len(cs))
	for _, c := range cs {
		ch := Channel{ID: c.ID().String(), Name: c.Name(), Type: channelType(c.Type()), Position: c.Position()}
		if p := c.ParentID(); p != nil {
			ch.ParentID = p.String()
		}
		out = append(out, ch)
	}
	return out, nil
}

// Roles implements API.
func (d *Disgo) Roles(ctx context.Context, guildID string) ([]Role, error) {
	gid, err := id(guildID)
	if err != nil {
		return nil, err
	}
	rs, err := d.rest.GetRoles(gid, rest.WithCtx(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Role, len(rs))
	for i, r := range rs {
		out[i] = Role{ID: r.ID.String(), Name: r.Name, Color: r.Color, Position: r.Position, Managed: r.Managed,
			Permissions: int64(r.Permissions)}
	}
	return out, nil
}

func user(u discord.User) User {
	return User{ID: u.ID.String(), Username: u.Username, DisplayName: u.EffectiveName(), AvatarURL: u.EffectiveAvatarURL(), Bot: u.Bot}
}

func member(m discord.Member) Member {
	out := Member{User: user(m.User), RoleIDs: make([]string, len(m.RoleIDs))}
	if m.Nick != nil {
		out.Nick = *m.Nick
	}
	for i, r := range m.RoleIDs {
		out.RoleIDs[i] = r.String()
	}
	return out
}

func members(ms []discord.Member) []Member {
	out := make([]Member, len(ms))
	for i, m := range ms {
		out[i] = member(m)
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i].User.ID, out[j].User.ID) })
	return out
}

// Member implements API.
func (d *Disgo) Member(ctx context.Context, guildID, userID string) (Member, error) {
	gid, uid, err := ids2(guildID, userID)
	if err != nil {
		return Member{}, err
	}
	m, err := d.rest.GetMember(gid, uid, rest.WithCtx(ctx))
	if err != nil {
		return Member{}, mapErr(err)
	}
	return member(*m), nil
}

// Members implements API.
func (d *Disgo) Members(ctx context.Context, guildID, after string, limit int) ([]Member, error) {
	gid, err := id(guildID)
	if err != nil {
		return nil, err
	}
	var aid snowflake.ID
	if after != "" {
		if aid, err = id(after); err != nil {
			return nil, err
		}
	}
	ms, err := d.rest.GetMembers(gid, limit, aid, rest.WithCtx(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return members(ms), nil
}

// SearchMembers implements API.
func (d *Disgo) SearchMembers(ctx context.Context, guildID, query string, limit int) ([]Member, error) {
	gid, err := id(guildID)
	if err != nil {
		return nil, err
	}
	ms, err := d.rest.SearchMembers(gid, query, limit, rest.WithCtx(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return members(ms), nil
}

// AddRole implements API.
func (d *Disgo) AddRole(ctx context.Context, guildID, userID, roleID, reason string) error {
	gid, uid, err := ids2(guildID, userID)
	if err != nil {
		return err
	}
	rid, err := id(roleID)
	if err != nil {
		return err
	}
	return mapErr(d.rest.AddMemberRole(gid, uid, rid, ctxOpts(ctx, reason)...))
}

// RemoveRole implements API; a missing member or role is not an error.
func (d *Disgo) RemoveRole(ctx context.Context, guildID, userID, roleID, reason string) error {
	gid, uid, err := ids2(guildID, userID)
	if err != nil {
		return nil
	}
	rid, err := id(roleID)
	if err != nil {
		return nil
	}
	if err := mapErr(d.rest.RemoveMemberRole(gid, uid, rid, ctxOpts(ctx, reason)...)); !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// LeaveGuild implements API; leaving a guild the bot is not in is not an error.
func (d *Disgo) LeaveGuild(ctx context.Context, guildID string) error {
	gid, err := id(guildID)
	if err != nil {
		return nil
	}
	if err := mapErr(d.rest.LeaveGuild(gid, rest.WithCtx(ctx))); !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// User implements API.
func (d *Disgo) User(ctx context.Context, userID string) (User, error) {
	uid, err := id(userID)
	if err != nil {
		return User{}, err
	}
	u, err := d.rest.GetUser(uid, rest.WithCtx(ctx))
	if err != nil {
		return User{}, mapErr(err)
	}
	return user(*u), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// less orders snowflakes numerically.
func less(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// InstallURL returns the "Add to Discord" URL of the application: scope bot, permissions VIEW_CHANNEL, MANAGE_ROLES, CREATE_EVENTS, MANAGE_EVENTS.
func InstallURL(applicationID string) string {
	perms := discord.PermissionViewChannel | discord.PermissionManageRoles | discord.PermissionCreateEvents |
		discord.PermissionManageEvents
	q := url.Values{"client_id": {applicationID}, "scope": {"bot"},
		"permissions": {strconv.FormatInt(int64(perms), 10)}}
	return "https://discord.com/oauth2/authorize?" + q.Encode()
}
