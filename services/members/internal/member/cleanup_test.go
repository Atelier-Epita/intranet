package member_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func count(t *testing.T, e *testenv.Env, coll string, filter bson.D) int64 {
	t.Helper()
	n, err := e.Store.DB.Collection(coll).CountDocuments(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func keyOf(p *member.ProvisioningView) bson.D {
	return bson.D{{Key: "_id", Value: "provisioning:" + p.ID}}
}

func TestAbandonedProvisioningsExpire(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	e.Workspace.FailCreate = errors.New("down")
	fail := func(name string) *member.ProvisioningView {
		t.Helper()
		res, err := e.Members.Create(ctx, member.Input{FirstName: name, LastName: "Martin"})
		if err != nil || res.Provisioning == nil {
			t.Fatalf("create: %v %+v", err, res)
		}
		return res.Provisioning
	}
	abandoned := fail("Paul")
	e.Clock.Advance(20 * 24 * time.Hour)
	recent := fail("Zoé")
	if n, err := e.Members.ExpireProvisionings(ctx); n != 0 || err != nil {
		t.Fatalf("expired too early: %d %v", n, err)
	}
	e.Clock.Advance(11 * 24 * time.Hour)
	if n, err := e.Members.ExpireProvisionings(ctx); n != 1 || err != nil {
		t.Fatalf("expire: %d %v", n, err)
	}
	if ps, err := e.Members.ListProvisionings(ctx, "", 10); err != nil || len(ps) != 1 || ps[0].ID != recent.ID {
		t.Fatalf("left: %+v %v", ps, err)
	}
	if count(t, e, "data_keys", keyOf(abandoned)) != 0 || count(t, e, "data_keys", keyOf(recent)) != 1 {
		t.Error("the key of the expired provisioning only must be shredded")
	}
	if n := len(e.Audits(t, "members.provisioning.expire")); n != 1 {
		t.Errorf("audited %d times", n)
	}
}

// TestErasureRemovesProvisioning: the member may have been created without its provisioning finishing.
func TestErasureRemovesProvisioning(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	e.Directory.FailLink = errors.New("down")
	res, err := e.Members.Create(ctx, member.Input{FirstName: "Paul", LastName: "Martin"})
	if err != nil || res.Provisioning == nil || res.Provisioning.MemberID == "" {
		t.Fatalf("create: %v %+v", err, res)
	}
	id := res.Provisioning.MemberID
	if _, err := e.Members.EnsureSelf(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Members.Erase(ctx, id, true); err != nil {
		t.Fatal(err)
	}
	if count(t, e, "provisionings", bson.D{}) != 0 || count(t, e, "data_keys", bson.D{}) != 0 {
		t.Error("the provisioning or its key survives the erasure")
	}
}

func TestGoogleIDDoesNotSurviveErasure(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Léa", LastName: "Petit"})
	googleID := e.Workspace.Users[v.WorkspaceEmail]
	if m, err := e.Members.Load(ctx, v.ID); err != nil || m.WorkspaceUserID != googleID {
		t.Fatalf("state: %q %v", m.WorkspaceUserID, err)
	}
	stored := func(coll string) string {
		t.Helper()
		cur, err := e.Store.DB.Collection(coll).Find(ctx, bson.D{})
		if err != nil {
			t.Fatal(err)
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, d := range docs {
			b.WriteString(bsonString(d))
			if msg, ok := d["value"].(bson.Binary); ok {
				b.Write(msg.Data)
			}
		}
		return b.String()
	}
	if strings.Contains(stored("events"), googleID) || strings.Contains(stored("outbox"), googleID) {
		t.Fatal("a new event holds the Google account ID in clear")
	}

	// An event stored before the ID was sealed.
	if _, err := e.Store.EventLog.UpdateOne(ctx, bson.D{{Key: "aggregate_id", Value: v.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "data.workspace_user_id", Value: googleID}}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Members.Erase(ctx, v.ID, true); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Members.ScrubEvents(ctx); n != 1 || err != nil {
		t.Fatalf("scrub: %d %v", n, err)
	}
	if strings.Contains(stored("events"), googleID) || strings.Contains(stored("members"), googleID) {
		t.Error("the Google account ID survives the erasure")
	}
	if es, err := e.Store.Events.Load(ctx, v.ID, 0); err != nil || len(es) != 2 {
		t.Errorf("events must be kept: %d %v", len(es), err)
	}
}

// TestSealedFieldsAreBound: a sealed value moved to another field does not open, one sealed before
// the binding does.
func TestSealedFieldsAreBound(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Ana", LastName: "Lopez", PersonalEmail: "ana@perso.fr", Phone: "0612345678"})
	set := func(field, value string) member.Member {
		t.Helper()
		if _, err := e.Store.Members.UpdateOne(ctx, bson.D{{Key: "_id", Value: v.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: field, Value: value}}}}); err != nil {
			t.Fatal(err)
		}
		m, err := e.Members.Load(ctx, v.ID)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	old, err := e.Keys.SealString(ctx, v.ID, "0700000000")
	if err != nil {
		t.Fatal(err)
	}
	m := set("phone", old)
	if p, err := e.Members.PrivateView(ctx, m); err != nil || p.Private.Phone != "0700000000" {
		t.Fatalf("old value: %v", err)
	}
	if _, err := e.Members.PrivateView(ctx, set("phone", m.PersonalEmail)); err == nil {
		t.Error("the e-mail opens as a phone")
	}
}
