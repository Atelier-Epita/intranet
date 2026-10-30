package sources

import (
    "context"
    "testing"

    "github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
)

func TestBlameNotificationOnlyOnAddition(t *testing.T) {
    h, d, _, _ := newHandler()
    ctx := context.Background()
    if err := h.Handle(ctx, record(t, "members.member.blame_changed", u1, "", u2, map[string]int{
        "delta": 1, "from": 0, "to": 1,
    })); err != nil { t.Fatal(err) }
    if len(d.reqs) != 1 || d.reqs[0].Message.Type != catalog.MembersBlameReceived ||
        d.reqs[0].Message.Params["count"] != "1" || len(d.reqs[0].Users) != 1 || d.reqs[0].Users[0] != u1 {
        t.Fatalf("blame notification: %+v", d.reqs)
    }
    _ = h.Handle(ctx, record(t, "members.member.blame_changed", u1, "", u2, map[string]int{
        "delta": -1, "from": 1, "to": 0,
    }))
    if len(d.reqs) != 1 { t.Fatal("a correction must not send an email") }
}
