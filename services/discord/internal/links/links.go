// Package links binds intranet users to their Discord account through OAuth2 (scope identify,
// authorization code + PKCE S256, state bound to the user). Only the Discord user ID is kept.
package links

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// AuthorizeURL is the Discord OAuth2 authorization endpoint.
const AuthorizeURL = "https://discord.com/oauth2/authorize"

// Service manages account links.
type Service struct {
	Store       *store.Store
	API         discordapi.API
	Roles       *rolesync.Syncer
	ClientID    string
	RedirectURL string
	Clock       clock.Func
}

// View is the link of a user as shown to them; username and avatar are looked up live.
type View struct {
	Linked        bool       `json:"linked"`
	DiscordUserID string     `json:"discord_user_id,omitempty"`
	Username      string     `json:"username,omitempty"`
	AvatarURL     string     `json:"avatar_url,omitempty"`
	LinkedAt      *time.Time `json:"linked_at,omitempty"`
}

func random() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Get returns the link of a user.
func (s *Service) Get(ctx context.Context, userID string) (View, error) {
	l, found, err := mongox.Get[model.Link](ctx, s.Store.Links, mongox.ByID(userID))
	if err != nil || !found {
		return View{}, err
	}
	v := View{Linked: true, DiscordUserID: l.DiscordUserID, LinkedAt: &l.LinkedAt}
	if u, err := s.API.User(ctx, l.DiscordUserID); err == nil {
		v.Username, v.AvatarURL = u.Username, u.AvatarURL
	} else if !errors.Is(err, discordapi.ErrNotFound) {
		return View{}, err
	}
	return v, nil
}

// Linked reports which Discord users are linked to an intranet user.
func (s *Service) Linked(ctx context.Context, discordIDs []string) (map[string]bool, error) {
	ls, err := mongox.Find[model.Link](ctx, s.Store.Links, store.Eq("discord_user_id", bson.D{{Key: "$in", Value: discordIDs}}))
	out := map[string]bool{}
	for _, l := range ls {
		out[l.DiscordUserID] = true
	}
	return out, err
}

// Start opens an account linking for userID and returns the Discord authorization URL.
func (s *Service) Start(ctx context.Context, userID string) (string, error) {
	state, verifier := random(), random()
	st := model.LinkState{ID: hash(state), UserID: userID, Verifier: verifier, CreatedAt: s.Clock.Now()}
	if _, err := s.Store.LinkStates.InsertOne(ctx, st); err != nil {
		return "", err
	}
	challenge := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {s.ClientID}, "scope": {"identify"},
		"redirect_uri": {s.RedirectURL}, "state": {state}, "prompt": {"consent"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}, "code_challenge_method": {"S256"},
	}
	return AuthorizeURL + "?" + q.Encode(), nil
}

// Callback completes an account linking started by userID: the state is consumed (single use),
// the code exchanged and only the Discord user ID kept. The caller reconciles the user's roles.
func (s *Service) Callback(ctx context.Context, userID, code, state string) (View, error) {
	var st model.LinkState
	err := s.Store.LinkStates.FindOneAndDelete(ctx, bson.D{{Key: "_id", Value: hash(state)}, {Key: "user_id", Value: userID}}).Decode(&st)
	if mongox.IsNotFound(err) || err == nil && s.Clock.Now().Sub(st.CreatedAt) > store.LinkStateTTL {
		return View{}, problem.BadRequest("invalid_state", "the linking request is unknown or expired")
	}
	if err != nil {
		return View{}, err
	}
	discordID, err := s.API.ExchangeCode(ctx, code, st.Verifier, s.RedirectURL)
	if errors.Is(err, discordapi.ErrInvalidGrant) {
		return View{}, problem.BadRequest("invalid_code", "the Discord authorization code is invalid or expired")
	}
	if err != nil {
		return View{}, err
	}
	if err := s.link(ctx, userID, discordID); err != nil {
		return View{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) link(ctx context.Context, userID, discordID string) error {
	prev, found, err := mongox.Get[model.Link](ctx, s.Store.Links, mongox.ByID(userID))
	if err != nil {
		return err
	}
	if found && prev.DiscordUserID != discordID {
		if err := s.Roles.RemoveUser(ctx, userID, prev.DiscordUserID); err != nil {
			return err
		}
	}
	l := model.Link{UserID: userID, DiscordUserID: discordID, LinkedAt: s.Clock.Now()}
	err = s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "discord.link.create", store.LinkARN(userID).String())}, func(ctx context.Context) error {
		_, err := s.Store.Links.ReplaceOne(ctx, mongox.ByID(userID), l, options.Replace().SetUpsert(true))
		return err
	})
	if mongox.IsDuplicate(err) {
		return problem.Conflict("discord_account_linked", "this Discord account is linked to another user")
	}
	return err
}

// Unlink removes the roles the bot added to the user's Discord account, then the link.
func (s *Service) Unlink(ctx context.Context, userID string) error {
	if _, err := s.Store.LinkStates.DeleteMany(ctx, store.Eq("user_id", userID)); err != nil {
		return err
	}
	l, found, err := mongox.Get[model.Link](ctx, s.Store.Links, mongox.ByID(userID))
	if err != nil || !found {
		return err
	}
	if err := s.Roles.RemoveUser(ctx, userID, l.DiscordUserID); err != nil {
		return err
	}
	return s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "discord.link.delete", store.LinkARN(userID).String())}, func(ctx context.Context) error {
		_, err := s.Store.Links.DeleteOne(ctx, mongox.ByID(userID))
		return err
	})
}
