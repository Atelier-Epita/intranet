package member_test

import (
    "testing"

    "github.com/Atelier-Epita/intranet/services/members/internal/member"
    "github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func TestAdjustBlames(t *testing.T) {
    env := testenv.New(t)
    ctx := testenv.As(admin)
    m := create(t, env, member.Input{FirstName: "Alex", LastName: "Staff"})
    if m.BlameCount != 0 {
        t.Fatalf("new counter: %d", m.BlameCount)
    }
    if _, err := env.Members.AdjustBlames(ctx, m.ID, 2); code(err) != "validation_failed" {
        t.Fatalf("arbitrary delta: %v", err)
    }
    if _, err := env.Members.AdjustBlames(ctx, m.ID, -1); code(err) != "validation_failed" {
        t.Fatalf("negative counter: %v", err)
    }
    after, err := env.Members.AdjustBlames(ctx, m.ID, 1)
    if err != nil || after.BlameCount != 1 { t.Fatalf("add: %+v %v", after, err) }
    after, err = env.Members.AdjustBlames(ctx, m.ID, -1)
    if err != nil || after.BlameCount != 0 { t.Fatalf("remove: %+v %v", after, err) }
    hist, err := env.History.History(ctx, m.ID, nil, 20)
    if err != nil { t.Fatal(err) }
    count := 0
    for _, event := range hist { if event.Kind == "blame_changed" { count++ } }
    if count != 2 { t.Fatalf("history: %d changes", count) }
    if _, err = env.Members.AdjustBlames(ctx, "missing", 1); code(err) != "member_not_found" {
        t.Fatalf("missing: %v", err)
    }
    if _, err = env.Members.Delete(ctx, m.ID); err != nil { t.Fatal(err) }
    if _, err = env.Members.AdjustBlames(ctx, m.ID, 1); code(err) != "member_deleted" {
        t.Fatalf("deleted: %v", err)
    }
}
