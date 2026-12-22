package training_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func code(err error) string {
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func TestTrainings(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As("validator")
	ts := e.Trainings
	laser, err := ts.CreateType(ctx, training.TypeInput{Name: "Découpe laser", ToolIDs: []string{"laser-1"}, ValidityDays: 365, Site: "paris"})
	if err != nil || laser.ID == "" || len(laser.Parents()) != 1 || laser.CategoryIDs == nil {
		t.Fatalf("create: %v %+v", err, laser)
	}
	if _, err := ts.CreateType(ctx, training.TypeInput{Name: "x", Site: "Bad Site"}); code(err) != "validation_failed" {
		t.Fatalf("site: %v", err)
	}
	solder, _ := ts.CreateType(ctx, training.TypeInput{Name: "Soudure"})
	if solder.Parents() != nil || training.ARN("x").String() != "atl:members:*:training/x" {
		t.Fatal("parents/arn")
	}
	up, err := ts.UpdateType(ctx, laser.ID, training.TypeInput{Name: "Laser", ValidityDays: 30, Site: "paris"})
	if err != nil || up.Name != "Laser" || up.ValidityDays != 30 {
		t.Fatalf("update: %v", err)
	}
	if _, err := ts.UpdateType(ctx, laser.ID, training.TypeInput{Name: "x", Site: "!"}); code(err) != "validation_failed" {
		t.Fatalf("update site: %v", err)
	}
	v, err := ts.Validate(ctx, "m1", laser.ID, time.Time{})
	if err != nil || !v.Active || v.ExpiresAt == nil || v.ValidatedBy != "validator" || v.TrainingName != "Laser" {
		t.Fatalf("validate: %v %+v", err, v)
	}
	again, err := ts.Validate(ctx, "m1", laser.ID, e.Clock.Now().Add(-time.Hour))
	if err != nil || again.ID != v.ID {
		t.Fatalf("revalidate: %v", err)
	}
	if _, err := ts.Validate(ctx, "m1", laser.ID, e.Clock.Now().Add(time.Hour)); code(err) != "validation_failed" {
		t.Fatalf("future: %v", err)
	}
	if _, err := ts.Validate(ctx, "m1", "nope", time.Time{}); code(err) != "training_not_found" {
		t.Fatalf("unknown type: %v", err)
	}
	sv, _ := ts.Validate(ctx, "m1", solder.ID, time.Time{})
	if sv.ExpiresAt != nil {
		t.Fatal("no validity means no expiry")
	}
	list, err := ts.ListForMember(ctx, "m1", "", 10)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	exp, err := ts.Expiring(ctx, authzclient.Scope{All: true}, 31*24*time.Hour, "", 10)
	if err != nil || len(exp) != 1 || exp[0].ID != v.ID {
		t.Fatalf("expiring: %v %+v", err, exp)
	}
	if exp, _ := ts.Expiring(ctx, authzclient.Scope{All: true}, 24*time.Hour, "", 10); len(exp) != 0 {
		t.Fatal("expiring window")
	}
	if _, err := ts.GetValidation(ctx, "m2", v.ID); code(err) != "validation_not_found" {
		t.Fatalf("other member: %v", err)
	}
	if err := ts.Revoke(ctx, "m1", v.ID); err != nil {
		t.Fatal(err)
	}
	if err := ts.Revoke(ctx, "m1", v.ID); err != nil {
		t.Fatalf("revoke twice: %v", err)
	}
	got, _ := ts.GetValidation(ctx, "m1", v.ID)
	if got.RevokedAt == nil || got.RevokedBy != "validator" {
		t.Fatal("revoked")
	}
	hist, _ := e.History.History(ctx, "m1", nil, 10)
	if len(hist) != 3 {
		t.Fatalf("history: %+v", hist)
	}
	if err := ts.DeleteType(ctx, solder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.GetType(ctx, solder.ID); code(err) != "training_not_found" {
		t.Fatalf("deleted: %v", err)
	}
	if err := ts.DeleteType(ctx, solder.ID); code(err) != "training_not_found" {
		t.Fatalf("delete twice: %v", err)
	}
	if types, _ := ts.ListTypes(ctx, "", 10); len(types) != 1 {
		t.Fatal("list types")
	}
}
