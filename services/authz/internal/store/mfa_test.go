package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestMFA(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := context.Background()
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)

	for _, f := range []model.Factor{
		{ID: "f1", UserID: "u1", Kind: model.FactorTOTP, Name: "app", Pending: true},
		{ID: "f2", UserID: "u1", Kind: model.FactorWebAuthn, Name: "key", CredentialID: "c2", Credential: "{}"},
		{ID: "f3", UserID: "u2", Kind: model.FactorWebAuthn, Name: "other"},
	} {
		if err := s.InsertFactor(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.InsertFactor(ctx, model.Factor{ID: "f2", UserID: "u1"}); err == nil {
		t.Fatal("duplicate factor accepted")
	}

	if n, err := s.CountFactors(ctx, "u1"); err != nil || n != 1 {
		t.Fatalf("count (pending excluded): %d %v", n, err)
	}
	if f, found, err := s.Factor(ctx, "u1", "f1"); err != nil || !found || !f.Pending {
		t.Fatalf("factor: %+v %v %v", f, found, err)
	}
	if _, found, _ := s.Factor(ctx, "u2", "f1"); found {
		t.Fatal("factor of another user returned")
	}

	if err := s.ConfirmFactor(ctx, "f1", 10, now); err != nil {
		t.Fatal(err)
	}
	if fs, err := s.FindFactors(ctx, "u1"); err != nil || len(fs) != 2 {
		t.Fatalf("find: %+v %v", fs, err)
	}
	if fs, err := s.ListFactors(ctx, "u1", "f1", 10); err != nil || len(fs) != 1 || fs[0].ID != "f2" {
		t.Fatalf("list: %+v %v", fs, err)
	}

	for step, want := range map[int64]bool{10: false, 9: false, 11: true} {
		if ok, err := s.UseTOTP(ctx, "f1", step, now); err != nil || ok != want {
			t.Errorf("use totp step %d = %v %v, want %v", step, ok, err, want)
		}
	}
	if err := s.UseCredential(ctx, "f2", `{"n":1}`, now); err != nil {
		t.Fatal(err)
	}
	if f, _, _ := s.Factor(ctx, "u1", "f2"); f.Credential != `{"n":1}` || f.LastUsedAt == nil {
		t.Fatalf("credential not stored: %+v", f)
	}

	c := model.Ceremony{ID: "c1", UserID: "u1", Purpose: model.CeremonyStepUp, Session: "{}", ExpiresAt: now.Add(time.Minute)}
	if err := s.InsertCeremony(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := s.TakeCeremony(ctx, "c1", "u1", model.CeremonyRegister, now); found {
		t.Fatal("wrong purpose accepted")
	}
	if got, found, err := s.TakeCeremony(ctx, "c1", "u1", model.CeremonyStepUp, now); err != nil || !found || got.Session != "{}" {
		t.Fatalf("take: %+v %v %v", got, found, err)
	}
	if _, found, _ := s.TakeCeremony(ctx, "c1", "u1", model.CeremonyStepUp, now); found {
		t.Fatal("ceremony taken twice")
	}
	c.ExpiresAt = now.Add(-time.Minute)
	_ = s.InsertCeremony(ctx, c)
	if _, found, _ := s.TakeCeremony(ctx, "c1", "u1", model.CeremonyStepUp, now); found {
		t.Fatal("expired ceremony accepted")
	}

	for i, at := range []time.Time{now, now.Add(-time.Second), now.Add(-time.Hour)} {
		if err := s.FailMFAAttempt(ctx, fmt.Sprint("a", i), "u1", at); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.CountMFAFailures(ctx, "u1", now); err != nil || n != 2 {
		t.Fatalf("failures in window: %d %v", n, err)
	}
	if err := s.ClearMFAFailures(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.CountMFAFailures(ctx, "u1", now); n != 0 {
		t.Fatalf("failures after clear: %d", n)
	}

	for _, tc := range []struct {
		user string
		left int64
	}{{"u2", 2}, {"u1", 1}} {
		if err := s.DeleteFactor(ctx, tc.user, "f2"); err != nil {
			t.Fatal(err)
		}
		if n, _ := s.CountFactors(ctx, "u1"); n != tc.left {
			t.Fatalf("factors of u1 after a deletion by %s: %d", tc.user, n)
		}
	}
	_ = s.FailMFAAttempt(ctx, "a9", "u1", now)
	_ = s.InsertCeremony(ctx, c)
	if err := s.DeleteUserMFA(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.CountMFAFailures(ctx, "u1", now); n != 0 {
		t.Fatal("failures survived erasure")
	}
	if fs, _ := s.FindFactors(ctx, "u1"); len(fs) != 0 {
		t.Fatal("factors survived erasure")
	}
	if fs, _ := s.FindFactors(ctx, "u2"); len(fs) != 1 {
		t.Fatal("erasure leaked to another user")
	}
}
