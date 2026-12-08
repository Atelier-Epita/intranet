package order

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// ArticleInput holds the editable fields of an article. Operations keeping their ID are updated,
// operations without one are added and missing ones are removed.
type ArticleInput struct {
	Label         string      `json:"label"`
	Color         string      `json:"color"`
	Sizes         []string    `json:"sizes"`
	Operations    []Operation `json:"operations"`
	MockupFileIDs []string    `json:"mockup_file_ids"`
	SheetFileID   string      `json:"sheet_file_id"`
}

// apply validates in and returns a with its fields replaced.
func (in ArticleInput) apply(a Article) (Article, error) {
	f := map[string]string{}
	check := func(ok bool, field, tag string) {
		if !ok {
			f[field] = tag
		}
	}
	short := func(v string, limit int) bool { return len([]rune(v)) <= limit }
	optionalID := func(v string) bool { return v == "" || ids.Valid(v) }

	a.Label, a.Color = strings.TrimSpace(in.Label), strings.TrimSpace(in.Color)
	check(a.Label != "" && short(a.Label, MaxLabel), "label", "required")
	check(short(a.Color, MaxLabel), "color", "max")
	a.Sizes = []string{}
	for _, v := range in.Sizes {
		v = strings.ToUpper(strings.TrimSpace(v))
		if v != "" && !slices.Contains(a.Sizes, v) {
			check(short(v, 16), "sizes", "max")
			a.Sizes = append(a.Sizes, v)
		}
	}
	check(len(a.Sizes) > 0 && len(a.Sizes) <= MaxSizes, "sizes", "required")
	check(len(in.Operations) > 0 && len(in.Operations) <= MaxOperations, "operations", "required")

	ops := make([]Operation, 0, len(in.Operations))
	seen := map[string]bool{}
	for i, o := range in.Operations {
		key := "operations[" + strconv.Itoa(i) + "]."
		o.Label, o.Notes = strings.TrimSpace(o.Label), strings.TrimSpace(o.Notes)
		check(o.Label != "" && short(o.Label, MaxLabel), key+"label", "required")
		check(slices.Contains(Zones, o.Zone), key+"zone", "oneof")
		check(slices.Contains(Techniques, o.Technique), key+"technique", "oneof")
		check(o.Minutes >= 0 && o.Minutes <= MaxMinutes, key+"minutes", "range")
		check(short(o.Notes, MaxNotes), key+"notes", "max")
		check(optionalID(o.FileID), key+"file_id", "invalid")
		if o.ID == "" {
			o.ID = ids.New()
		} else {
			_, known := a.Operation(o.ID)
			check(known && !seen[o.ID], key+"id", "invalid")
		}
		seen[o.ID] = true
		ops = append(ops, o)
	}
	a.Operations = ops

	a.MockupFileIDs = append([]string{}, in.MockupFileIDs...)
	check(len(a.MockupFileIDs) <= MaxMockups, "mockup_file_ids", "max")
	for _, id := range a.MockupFileIDs {
		check(ids.Valid(id), "mockup_file_ids", "invalid")
	}
	a.SheetFileID = in.SheetFileID
	check(optionalID(a.SheetFileID), "sheet_file_id", "invalid")
	if len(f) > 0 {
		return a, problem.Validation(f)
	}
	return a, nil
}

// Articles returns the articles of p (bounded by MaxArticles).
func (s *Service) Articles(ctx context.Context, p project.Project) ([]Article, error) {
	out, err := store.Page[Article](ctx, s.Store.OrderArticles, byProject(p), "", MaxArticles)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// CreateArticle adds an article to p.
func (s *Service) CreateArticle(ctx context.Context, p project.Project, in ArticleInput) (Article, error) {
	now := s.now()
	for i := range in.Operations {
		in.Operations[i].ID = ""
	}
	a, err := in.apply(Article{ID: ids.New(), ProjectID: p.ID, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		return a, err
	}
	count, err := s.Store.OrderArticles.CountDocuments(ctx, byProject(p))
	if err != nil {
		return a, unavailable(err)
	}
	if count >= MaxArticles {
		return a, problem.Conflict("too_many_articles", "article limit reached")
	}
	recs := []audit.Record{record(ctx, TypeArticle, "create", p, a.ID)}
	return a, s.tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Store.OrderArticles.InsertOne(ctx, a)
		return err
	})
}

// UpdateArticle replaces an article and aligns the tasks of its items. An operation that already
// has work on it cannot be removed.
func (s *Service) UpdateArticle(ctx context.Context, p project.Project, id string, in ArticleInput) (Article, error) {
	cur, err := get[Article](ctx, s.Store.OrderArticles, TypeArticle, p, id)
	if err != nil {
		return cur, err
	}
	a, err := in.apply(cur)
	if err != nil {
		return cur, err
	}
	a.UpdatedAt = s.now()
	recs := []audit.Record{record(ctx, TypeArticle, "update", p, id)}
	return a, s.tx(ctx, recs, func(ctx context.Context) error {
		for _, old := range cur.Operations {
			if _, kept := a.Operation(old.ID); kept {
				continue
			}
			ofOp := append(byProject(p), bson.E{Key: "operation_id", Value: old.ID})
			started, err := s.Store.OrderTasks.CountDocuments(ctx,
				append(ofOp, bson.E{Key: "status", Value: bson.D{{Key: "$ne", Value: TaskTodo}}}))
			if err != nil {
				return err
			}
			if started > 0 {
				return problem.Conflict("operation_started", "work already exists on a removed operation")
			}
			if _, err := s.Store.OrderTasks.DeleteMany(ctx, ofOp); err != nil {
				return err
			}
		}
		if _, err := s.Store.OrderArticles.ReplaceOne(ctx, scoped(p, id), a); err != nil {
			return err
		}
		return s.syncArticle(ctx, p, a)
	})
}

// DeleteArticle removes an article without items.
func (s *Service) DeleteArticle(ctx context.Context, p project.Project, id string) error {
	if _, err := get[Article](ctx, s.Store.OrderArticles, TypeArticle, p, id); err != nil {
		return err
	}
	recs := []audit.Record{record(ctx, TypeArticle, "delete", p, id)}
	return s.tx(ctx, recs, func(ctx context.Context) error {
		used, err := s.Store.OrderItems.CountDocuments(ctx, append(byProject(p), bson.E{Key: "article_id", Value: id}))
		if err != nil {
			return err
		}
		if used > 0 {
			return problem.Conflict("article_in_use", "the article still has items")
		}
		_, err = s.Store.OrderArticles.DeleteOne(ctx, scoped(p, id))
		return err
	})
}
