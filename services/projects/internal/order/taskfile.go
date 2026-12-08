package order

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// SetTaskFile attaches the machine file of a personalised task, or detaches it when fileID is empty.
// Whoever prepares the file need not be the one running the machine, so the assignee does not matter.
func (s *Service) SetTaskFile(ctx context.Context, p project.Project, id, fileID string) (Task, error) {
	t, err := get[Task](ctx, s.Store.OrderTasks, TypeTask, p, id)
	if err != nil {
		return t, err
	}
	switch {
	case fileID != "" && !ids.Valid(fileID):
		return t, problem.Validation(map[string]string{"file_id": "invalid"})
	case t.Text == "":
		return t, problem.Conflict("task_not_personalised", "this marking uses the file of its article")
	}
	t.FileID, t.UpdatedAt = fileID, s.now()
	recs := []audit.Record{record(ctx, TypeTask, "file", p, id)}
	return t, s.tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Store.OrderTasks.UpdateOne(ctx, scoped(p, id), bson.D{{Key: "$set", Value: bson.D{
			{Key: "file_id", Value: t.FileID}, {Key: "updated_at", Value: t.UpdatedAt},
		}}})
		return err
	})
}

// preparedText identifies the work a machine file was made for.
type preparedText struct{ operationID, text string }

// preparedFiles returns the files of the tasks matching filter, by operation and text.
func (s *Service) preparedFiles(ctx context.Context, filter bson.D) (map[preparedText]string, error) {
	tasks, err := store.Find[Task](ctx, s.Store.OrderTasks, filter)
	if err != nil {
		return nil, err
	}
	out := map[preparedText]string{}
	for _, t := range tasks {
		if t.FileID != "" {
			out[preparedText{t.OperationID, t.Text}] = t.FileID
		}
	}
	return out, nil
}

// restoreFiles gives the files back to the tasks recreated with the same text, so a client sending
// their list again does not lose the work already prepared. It must run inside a transaction.
func (s *Service) restoreFiles(ctx context.Context, p project.Project, files map[preparedText]string) error {
	for k, fileID := range files {
		filter := append(byProject(p), bson.E{Key: "operation_id", Value: k.operationID},
			bson.E{Key: "text", Value: k.text}, bson.E{Key: "status", Value: TaskTodo})
		update := bson.D{{Key: "$set", Value: bson.D{{Key: "file_id", Value: fileID}}}}
		if _, err := s.Store.OrderTasks.UpdateMany(ctx, filter, update); err != nil {
			return err
		}
	}
	return nil
}
