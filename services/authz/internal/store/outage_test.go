package store

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// TestOutage checks that every query reports a database outage.
func TestOutage(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := context.Background()
	if err := client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for name, call := range map[string]func() error{
		"indexes":         func() error { return s.EnsureIndexes(ctx) },
		"add login":       func() error { return s.AddLogin(ctx, model.Login{ID: "l1"}) },
		"list logins":     func() error { _, err := s.ListLogins(ctx, "u1", "", 5); return err },
		"delete logins":   func() error { return s.DeleteLogins(ctx, "u1") },
		"watermark":       func() error { _, err := s.Watermark(ctx, "w"); return err },
		"set watermark":   func() error { return s.SetWatermark(ctx, "w", now) },
		"list factors":    func() error { _, err := s.ListFactors(ctx, "u1", "", 5); return err },
		"find factors":    func() error { _, err := s.FindFactors(ctx, "u1"); return err },
		"count factors":   func() error { _, err := s.CountFactors(ctx, "u1"); return err },
		"factor":          func() error { _, _, err := s.Factor(ctx, "u1", "f1"); return err },
		"insert factor":   func() error { return s.InsertFactor(ctx, model.Factor{ID: "f1"}) },
		"confirm factor":  func() error { return s.ConfirmFactor(ctx, "f1", 1, now) },
		"use totp":        func() error { _, err := s.UseTOTP(ctx, "f1", 1, now); return err },
		"use credential":  func() error { return s.UseCredential(ctx, "f1", "{}", now) },
		"delete factor":   func() error { _, err := s.DeleteFactor(ctx, "u1", "f1"); return err },
		"delete user mfa": func() error { return s.DeleteUserMFA(ctx, "u1") },
		"insert ceremony": func() error { return s.InsertCeremony(ctx, model.Ceremony{ID: "c1"}) },
		"take ceremony": func() error {
			_, _, err := s.TakeCeremony(ctx, "c1", "u1", model.CeremonyStepUp, now)
			return err
		},
		"add failure":    func() error { return s.AddMFAFailure(ctx, "u1", now) },
		"count failures": func() error { _, err := s.CountMFAFailures(ctx, "u1", now); return err },
		"clear failures": func() error { return s.ClearMFAFailures(ctx, "u1") },
	} {
		if err := call(); err == nil {
			t.Errorf("%s: no error during outage", name)
		}
	}
}
