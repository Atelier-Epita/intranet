package discordapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// CreateEvent implements API.
func (d *Disgo) CreateEvent(ctx context.Context, guildID string, e ScheduledEvent, reason string) (string, error) {
	gid, err := id(guildID)
	if err != nil {
		return "", err
	}
	end := e.End.UTC()
	ev, err := d.rest.CreateGuildScheduledEvent(gid, discord.GuildScheduledEventCreate{
		Name: e.Name, Description: e.Description, EntityType: discord.ScheduledEventEntityTypeExternal,
		PrivacyLevel:       discord.ScheduledEventPrivacyLevelGuildOnly,
		EntityMetaData:     &discord.EntityMetaData{Location: e.Location},
		ScheduledStartTime: e.Start.UTC(), ScheduledEndTime: &end,
	}, ctxOpts(ctx, reason)...)
	if err != nil {
		return "", mapErr(err)
	}
	return ev.ID.String(), nil
}

// UpdateEvent implements API.
func (d *Disgo) UpdateEvent(ctx context.Context, guildID, eventID string, e ScheduledEvent, withTimes bool, reason string) error {
	gid, eid, err := ids2(guildID, eventID)
	if err != nil {
		return err
	}
	desc := e.Description
	up := discord.GuildScheduledEventUpdate{Name: e.Name, Description: &desc,
		EntityMetaData: &discord.EntityMetaData{Location: e.Location}}
	if withTimes {
		start, end := e.Start.UTC(), e.End.UTC()
		up.ScheduledStartTime, up.ScheduledEndTime = &start, &end
	}
	_, err = d.rest.UpdateGuildScheduledEvent(gid, eid, up, ctxOpts(ctx, reason)...)
	return mapErr(err)
}

// DeleteEvent implements API.
func (d *Disgo) DeleteEvent(ctx context.Context, guildID, eventID, reason string) error {
	gid, eid, err := ids2(guildID, eventID)
	if err != nil {
		return nil
	}
	if err := mapErr(d.rest.DeleteGuildScheduledEvent(gid, eid, ctxOpts(ctx, reason)...)); !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// tokenResponse is the part of the OAuth2 token answer read here.
type tokenResponse struct {
	AccessToken string `json:"access_token"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
}

// ExchangeCode implements API: POST /oauth2/token with the PKCE verifier, then GET /users/@me with
// the user token. The token is used once and never stored.
func (d *Disgo) ExchangeCode(ctx context.Context, code, verifier, redirectURL string) (string, error) {
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirectURL},
		"code_verifier": {verifier}, "client_id": {d.clientID}, "client_secret": {d.secret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(d.baseURL, "/")+"/oauth2/token",
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", problem.Internal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := d.http.Do(req)
	if err != nil {
		return "", problem.Unavailable("Discord unavailable").Wrap(err)
	}
	defer func() { _ = res.Body.Close() }()
	var tok tokenResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&tok); err != nil && res.StatusCode < 300 {
		return "", problem.BadGateway("Discord answered an invalid token response").Wrap(err)
	}
	switch {
	case res.StatusCode == http.StatusBadRequest || res.StatusCode == http.StatusUnauthorized:
		return "", ErrInvalidGrant
	case res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests:
		return "", problem.Unavailable("Discord unavailable").Wrap(fmt.Errorf("token status %d", res.StatusCode))
	case res.StatusCode >= 300 || tok.AccessToken == "":
		return "", problem.BadGateway("Discord rejected the code exchange").Wrap(fmt.Errorf("token status %d", res.StatusCode))
	}
	u, err := d.rest.GetCurrentUser(tok.AccessToken, rest.WithCtx(ctx))
	if err != nil {
		return "", mapErr(err)
	}
	return u.ID.String(), nil
}
