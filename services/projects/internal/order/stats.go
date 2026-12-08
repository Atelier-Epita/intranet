package order

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// StatsDays bounds the daily activity returned with the statistics.
const StatsDays = 30

// Timing sums the log entries of one group.
type Timing struct {
	Done     int `bson:"done"`
	Failures int `bson:"failures"`
	// Samples counts the done tasks whose time is known; Minutes and Planned are their sums.
	Samples int `bson:"samples"`
	Minutes int `bson:"minutes"`
	Planned int `bson:"planned"`
	// Spent also counts the time lost on failures.
	Spent int `bson:"spent"`
}

func (t Timing) average() float64 {
	if t.Samples == 0 {
		return 0
	}
	return float64(t.Minutes) / float64(t.Samples)
}

// events groups the valid done and fail entries matching match by id.
func events[K any](ctx context.Context, s *Service, match bson.D, id any, extra ...bson.D) ([]struct {
	ID     K `bson:"_id"`
	Timing `bson:",inline"`
}, error) {
	is := func(typ string) bson.D { return bson.D{{Key: "$eq", Value: bson.A{"$type", typ}}} }
	sample := bson.D{{Key: "$and", Value: bson.A{is(ActionDone), "$timed"}}}
	match = append(match,
		bson.E{Key: "type", Value: bson.D{{Key: "$in", Value: bson.A{ActionDone, ActionFail}}}},
		bson.E{Key: "void", Value: bson.D{{Key: "$ne", Value: true}}})
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: id},
			{Key: "done", Value: sumIf(is(ActionDone), 1)},
			{Key: "failures", Value: sumIf(is(ActionFail), 1)},
			{Key: "samples", Value: sumIf(sample, 1)},
			{Key: "minutes", Value: sumIf(sample, "$minutes")},
			{Key: "planned", Value: sumIf(sample, "$planned")},
			{Key: "spent", Value: sumIf("$timed", "$minutes")},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "_id", Value: -1}}}},
	}
	cur, err := s.Store.OrderEvents.Aggregate(ctx, append(pipeline, extra...))
	if err != nil {
		return nil, unavailable(err)
	}
	var out []struct {
		ID     K `bson:"_id"`
		Timing `bson:",inline"`
	}
	if err := cur.All(ctx, &out); err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// OperationStats compares the estimate of an operation with the time really spent.
type OperationStats struct {
	OperationID string `json:"operation_id"`
	Article     string `json:"article"`
	Label       string `json:"label"`
	Technique   string `json:"technique"`
	// Planned is the estimate per garment, Average the measured time (0 without sample).
	Planned   int     `json:"planned"`
	Average   float64 `json:"average"`
	Samples   int     `json:"samples"`
	Done      int     `json:"done"`
	Remaining int     `json:"remaining"`
	Failures  int     `json:"failures"`
}

// DayStats is the activity of one day (UTC).
type DayStats struct {
	Day     string `json:"day"`
	Done    int    `json:"done"`
	Minutes int    `json:"minutes"`
}

// Stats helps managers follow an order and budget its remaining time.
type Stats struct {
	Done      int `json:"done"`
	Remaining int `json:"remaining"`
	Failures  int `json:"failures"`
	// SpentMinutes includes the time lost on failures.
	SpentMinutes int `json:"spent_minutes"`
	// PlannedMinutes is the estimate of the remaining tasks, ForecastMinutes the same using the
	// measured average of each operation when there is one.
	PlannedMinutes  int              `json:"planned_minutes"`
	ForecastMinutes int              `json:"forecast_minutes"`
	Operations      []OperationStats `json:"operations"`
	// Days lists the latest days with activity, newest first.
	Days []DayStats `json:"days"`
}

// Stats returns the statistics of p.
func (s *Service) Stats(ctx context.Context, p project.Project) (Stats, error) {
	out := Stats{Operations: []OperationStats{}, Days: []DayStats{}}
	articles, err := s.Articles(ctx, p)
	if err != nil {
		return out, err
	}
	progress, err := s.progress(ctx, byProject(p), "")
	if err != nil {
		return out, err
	}
	byOp, err := events[string](ctx, s, byProject(p), "$operation_id")
	if err != nil {
		return out, err
	}
	logged := map[string]Timing{}
	for _, r := range byOp {
		logged[r.ID] = r.Timing
		out.Failures += r.Failures
		out.SpentMinutes += r.Spent
	}
	counts := map[string]Counts{}
	for _, r := range progress {
		counts[r.OperationID] = r.Counts
	}
	for _, a := range articles {
		for _, o := range a.Operations {
			c, t := counts[o.ID], logged[o.ID]
			row := OperationStats{OperationID: o.ID, Article: a.Label, Label: o.Label, Technique: o.Technique,
				Planned: o.Minutes, Average: t.average(), Samples: t.Samples,
				Done: c.Done, Remaining: c.Todo + c.Claimed + c.Failed, Failures: t.Failures}
			out.Done += row.Done
			out.Remaining += row.Remaining
			out.PlannedMinutes += row.Remaining * row.Planned
			if row.Samples > 0 {
				out.ForecastMinutes += int(float64(row.Remaining)*row.Average + 0.5)
			} else {
				out.ForecastMinutes += row.Remaining * row.Planned
			}
			out.Operations = append(out.Operations, row)
		}
	}
	day := bson.D{{Key: "$dateToString", Value: bson.D{{Key: "format", Value: "%Y-%m-%d"}, {Key: "date", Value: "$at"}}}}
	days, err := events[string](ctx, s, byProject(p), day, bson.D{{Key: "$limit", Value: StatsDays}})
	if err != nil {
		return out, err
	}
	for _, d := range days {
		out.Days = append(out.Days, DayStats{Day: d.ID, Done: d.Done, Minutes: d.Spent})
	}
	return out, nil
}

// TechniqueStats is the time observed for a technique on a zone, across orders: what to plan for
// the next quote.
type TechniqueStats struct {
	Technique string  `json:"technique"`
	Zone      string  `json:"zone"`
	Samples   int     `json:"samples"`
	Average   float64 `json:"average"`
	Planned   float64 `json:"planned"`
	Done      int     `json:"done"`
	Failures  int     `json:"failures"`
}

// Techniques returns the observed times of the given projects, by technique and zone.
func (s *Service) Techniques(ctx context.Context, projectIDs []string) ([]TechniqueStats, error) {
	type key struct {
		Technique string `bson:"technique"`
		Zone      string `bson:"zone"`
	}
	match := bson.D{{Key: "project_id", Value: bson.D{{Key: "$in", Value: append([]string{}, projectIDs...)}}}}
	rows, err := events[key](ctx, s, match, bson.D{{Key: "technique", Value: "$technique"}, {Key: "zone", Value: "$zone"}})
	if err != nil {
		return nil, err
	}
	out := make([]TechniqueStats, len(rows))
	for i, r := range rows {
		out[i] = TechniqueStats{Technique: r.ID.Technique, Zone: r.ID.Zone, Samples: r.Samples,
			Average: r.average(), Done: r.Done, Failures: r.Failures}
		if r.Samples > 0 {
			out[i].Planned = float64(r.Planned) / float64(r.Samples)
		}
	}
	return out, nil
}
