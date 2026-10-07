// Package jobs declares the borrowing background jobs (run under a lease, one replica at a time).
package jobs

import (
	"context"
	"log/slog"

	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Job is a named periodic task returning the number of handled records.
type Job struct {
	Name string
	Run  func(ctx context.Context) (int, error)
}

// All returns the jobs in execution order: reminders, deferred erasures, retention.
func All(sheets *sheet.Service, persons *person.Service, offsets sheet.ReminderOffsets) []Job {
	return []Job{
		{Name: "borrowing-reminders", Run: func(ctx context.Context) (int, error) { return sheets.SendReminders(ctx, offsets) }},
		{Name: "borrowing-erasures", Run: sheets.ErasePending},
		{Name: "borrowing-settle", Run: persons.SettleHeld},
		{Name: "borrowing-archive", Run: persons.ArchiveDue},
		{Name: "borrowing-shred", Run: persons.ShredDue},
	}
}

// Func adapts a job to lease.RunEvery, logging the handled count, with the service principal.
func Func(j Job, log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		n, err := j.Run(person.ServiceContext(ctx))
		if n > 0 {
			log.InfoContext(ctx, "job done", "job", j.Name, "count", n)
		}
		return err
	}
}
