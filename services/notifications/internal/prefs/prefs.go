// Package prefs stores the notification preferences of users (channels per type).
package prefs

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// Service reads and writes preferences.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

// Entry is the effective setting of one type for a user.
type Entry struct {
	Type       string            `json:"type"`
	Category   string            `json:"category"`
	OptIn      bool              `json:"opt_in"`
	Org        bool              `json:"organization"`
	Defaults   []catalog.Channel `json:"default_channels"`
	Channels   []catalog.Channel `json:"channels"`
	Customised bool              `json:"customised"`
}

// Preferences is the preferences document of a user.
type Preferences struct {
	Types []Entry `json:"types"`
}

func (s *Service) stored(ctx context.Context, filter bson.D) ([]model.Preference, error) {
	return store.Find[model.Preference](ctx, s.Store.Preferences, filter)
}

// Get returns the effective preferences of a user for every type.
func (s *Service) Get(ctx context.Context, userID string) (Preferences, error) {
	ps, err := s.stored(ctx, bson.D{{Key: "user_id", Value: userID}})
	if err != nil {
		return Preferences{}, err
	}
	byType := map[string]model.Preference{}
	for _, p := range ps {
		byType[p.Type] = p
	}
	out := Preferences{Types: []Entry{}}
	for _, t := range catalog.All() {
		e := Entry{Type: t.ID, Category: t.Category, OptIn: t.OptIn, Org: t.Org, Defaults: nonNil(t.Defaults), Channels: nonNil(t.Defaults)}
		if p, ok := byType[t.ID]; ok {
			e.Channels, e.Customised = nonNil(p.Channels), true
		}
		out.Types = append(out.Types, e)
	}
	return out, nil
}

func nonNil(cs []catalog.Channel) []catalog.Channel {
	if cs == nil {
		return []catalog.Channel{}
	}
	return cs
}

// Set replaces the channels of the given types for a user; a nil channel list resets the type to
// its defaults. Unknown types or channels are rejected.
func (s *Service) Set(ctx context.Context, userID string, changes map[string][]catalog.Channel) error {
	fields := map[string]string{}
	for typ, cs := range changes {
		if _, ok := catalog.Get(typ); !ok {
			fields["types."+typ] = "unknown"
		} else if typ == catalog.MembersBlameReceived && cs != nil && !slices.Contains(cs, catalog.Email) {
			fields["types."+typ] = "email_required"
		} else if !catalog.ValidChannels(cs) || len(cs) > len(catalog.Channels) {
			fields["types."+typ] = "channels"
		}
	}
	if len(fields) > 0 {
		return problem.Validation(fields)
	}
	rec := store.Record(ctx, "notifications.preference.update", "atl:notifications:*:preference/"+userID)
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		for typ, cs := range changes {
			id := model.PreferenceID(userID, typ)
			if cs == nil {
				if _, err := s.Store.Preferences.DeleteOne(ctx, store.ByID(id)); err != nil {
					return err
				}
				continue
			}
			cs = dedupe(cs)
			p := model.Preference{ID: id, UserID: userID, Type: typ, Channels: cs, UpdatedAt: s.Now()}
			if _, err := s.Store.Preferences.ReplaceOne(ctx, store.ByID(id), p, options.Replace().SetUpsert(true)); err != nil {
				return err
			}
		}
		return nil
	})
}

func dedupe(cs []catalog.Channel) []catalog.Channel {
	out := []catalog.Channel{}
	for _, c := range catalog.Channels {
		if slices.Contains(cs, c) {
			out = append(out, c)
		}
	}
	return out
}

// Channels returns the enabled channels of typ for each user (defaults when not customised).
func (s *Service) Channels(ctx context.Context, users []string, typ string) (map[string][]catalog.Channel, error) {
	t, _ := catalog.Get(typ)
	out := make(map[string][]catalog.Channel, len(users))
	for _, u := range users {
		out[u] = t.Defaults
	}
	if len(users) == 0 {
		return out, nil
	}
	ps, err := s.stored(ctx, bson.D{{Key: "type", Value: typ}, {Key: "user_id", Value: bson.D{{Key: "$in", Value: users}}}})
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		out[p.UserID] = p.Channels
	}
	return out, nil
}

// OptedIn returns the users who enabled at least one channel for typ.
func (s *Service) OptedIn(ctx context.Context, typ string) ([]string, error) {
	ps, err := s.stored(ctx, bson.D{{Key: "type", Value: typ}, {Key: "channels.0", Value: bson.D{{Key: "$exists", Value: true}}}})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.UserID
	}
	return out, nil
}
