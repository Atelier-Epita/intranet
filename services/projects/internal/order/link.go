package order

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// TypeLink is the sub-resource type of client links.
const TypeLink = "order_link"

// Lifetime bounds of a client link.
const (
	DefaultLinkDays = 30
	MaxLinkDays     = 180
)

// SourceLink marks the items submitted by the client referent.
const SourceLink = "link"

// Link lets the client referent fill an order without an account. One per project; only the hash
// of its token is stored.
type Link struct {
	ProjectID string    `bson:"_id" json:"-"`
	Hash      string    `bson:"hash" json:"-"`
	ExpiresAt time.Time `bson:"expires_at" json:"expires_at"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// errLink hides whether a token is unknown, expired or points to a closed order.
func errLink() error { return problem.NotFound("order_link_invalid", "this link is no longer valid") }

// OpenLink creates the link of p, replacing any previous one, and returns the token once.
func (s *Service) OpenLink(ctx context.Context, p project.Project, days int) (Link, string, error) {
	if days == 0 {
		days = DefaultLinkDays
	}
	if days < 1 || days > MaxLinkDays {
		return Link{}, "", problem.Validation(map[string]string{"days": "range"})
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Link{}, "", unavailable(err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	l := Link{ProjectID: p.ID, Hash: hashToken(token), CreatedAt: now, ExpiresAt: now.AddDate(0, 0, days)}
	recs := []audit.Record{record(ctx, TypeLink, "create", p, p.ID)}
	return l, token, s.tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Store.OrderLinks.ReplaceOne(ctx, store.ByID(p.ID), l, options.Replace().SetUpsert(true))
		return err
	})
}

// Link returns the link of p; found is false when there is none.
func (s *Service) Link(ctx context.Context, p project.Project) (Link, bool, error) {
	l, found, err := store.Get[Link](ctx, s.Store.OrderLinks, store.ByID(p.ID))
	if err != nil {
		return l, false, unavailable(err)
	}
	return l, found, nil
}

// CloseLink removes the link of p.
func (s *Service) CloseLink(ctx context.Context, p project.Project) error {
	recs := []audit.Record{record(ctx, TypeLink, "delete", p, p.ID)}
	return s.tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Store.OrderLinks.DeleteOne(ctx, store.ByID(p.ID))
		return err
	})
}

// Resolve returns the ID of the project of an unexpired token.
func (s *Service) Resolve(ctx context.Context, token string) (string, error) {
	if token == "" || len(token) > 100 {
		return "", errLink()
	}
	l, found, err := store.Get[Link](ctx, s.Store.OrderLinks, bson.D{{Key: "hash", Value: hashToken(token)}})
	switch {
	case err != nil:
		return "", unavailable(err)
	case !found || !s.now().Before(l.ExpiresAt):
		return "", errLink()
	}
	return l.ProjectID, nil
}

// Accepting reports whether the client may still send garments for p.
func Accepting(p project.Project) error {
	switch p.Status {
	case project.StatusDraft, project.StatusQuote, project.StatusOngoing:
		return nil
	}
	return errLink()
}

// PublicOperation is what the client sees of an operation: no machine file nor internal note.
type PublicOperation struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Zone         string `json:"zone"`
	Personalised bool   `json:"personalised"`
}

// PublicArticle is what the client sees of an article.
type PublicArticle struct {
	ID         string            `json:"id"`
	Label      string            `json:"label"`
	Color      string            `json:"color,omitempty"`
	Sizes      []string          `json:"sizes"`
	Operations []PublicOperation `json:"operations"`
}

// PublicItem is a garment of the referent's list; locked ones are already in production.
type PublicItem struct {
	ArticleID string            `json:"article_id"`
	Recipient string            `json:"recipient"`
	Size      string            `json:"size"`
	Texts     map[string]string `json:"texts"`
	Locked    bool              `json:"locked"`
}

// PublicOrder is the client view of an order.
type PublicOrder struct {
	Name      string          `json:"name"`
	ExpiresAt time.Time       `json:"expires_at"`
	Articles  []PublicArticle `json:"articles"`
	Items     []PublicItem    `json:"items"`
}

func (s *Service) linkItems(ctx context.Context, p project.Project) ([]Item, error) {
	return store.Find[Item](ctx, s.Store.OrderItems,
		append(byProject(p), bson.E{Key: "source", Value: SourceLink}),
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
}

// ClientView returns the order as the referent sees it: only the garments sent through the link.
func (s *Service) ClientView(ctx context.Context, p project.Project) (PublicOrder, error) {
	out := PublicOrder{Name: p.Name, Articles: []PublicArticle{}, Items: []PublicItem{}}
	l, _, err := s.Link(ctx, p)
	if err != nil {
		return out, err
	}
	out.ExpiresAt = l.ExpiresAt
	articles, err := s.Articles(ctx, p)
	if err != nil {
		return out, err
	}
	for _, a := range articles {
		pa := PublicArticle{ID: a.ID, Label: a.Label, Color: a.Color, Sizes: a.Sizes}
		for _, o := range a.Operations {
			pa.Operations = append(pa.Operations,
				PublicOperation{ID: o.ID, Label: o.Label, Zone: o.Zone, Personalised: o.Personalised})
		}
		out.Articles = append(out.Articles, pa)
	}
	items, err := s.linkItems(ctx, p)
	if err != nil {
		return out, unavailable(err)
	}
	for _, it := range items {
		out.Items = append(out.Items, PublicItem{ArticleID: it.ArticleID, Recipient: it.Recipient,
			Size: it.Size, Texts: it.Texts, Locked: it.Status != ItemNotStarted})
	}
	return out, nil
}

// Submit replaces the referent's garments not yet in production with the given ones.
func (s *Service) Submit(ctx context.Context, p project.Project, in []ItemInput) error {
	var items []Item
	articles := map[string]Article{}
	if len(in) > 0 {
		var err error
		if items, articles, err = s.Prepare(ctx, p, in); err != nil {
			return err
		}
	}
	for i := range items {
		items[i].Source = SourceLink
	}
	recs := []audit.Record{record(ctx, TypeLink, "submit", p, p.ID)}
	return s.tx(ctx, recs, func(ctx context.Context) error {
		old, err := s.linkItems(ctx, p)
		if err != nil {
			return err
		}
		stale := slices.DeleteFunc(old, func(it Item) bool { return it.Status != ItemNotStarted })
		ids := make([]string, len(stale))
		for i, it := range stale {
			ids[i] = it.ID
		}
		among := func(key string) bson.D {
			return append(byProject(p), bson.E{Key: key, Value: bson.D{{Key: "$in", Value: ids}}})
		}
		prepared, err := s.preparedFiles(ctx, among("item_id"))
		if err != nil {
			return err
		}
		if _, err := s.Store.OrderTasks.DeleteMany(ctx, among("item_id")); err != nil {
			return err
		}
		if _, err := s.Store.OrderItems.DeleteMany(ctx, among("_id")); err != nil {
			return err
		}
		if err := s.insert(ctx, p, articles, items); err != nil {
			return err
		}
		return s.restoreFiles(ctx, p, prepared)
	})
}
