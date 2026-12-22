package consumer_test

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/services/authz/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// TestErasureReportsFailures: a failed step fails the event, which is then retried.
func TestErasureReportsFailures(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	client, err := mongo.Connect()
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	down := client.Database("down").Collection("down")
	l := consumer.Lifecycle{Keys: e.Keys, Roles: e.Roles, Store: e.Store, MFA: e.MFA}
	for name, col := range map[string]**mongo.Collection{
		"keys": &e.Store.Keys, "roles": &e.Store.Assignments, "logins": &e.Store.Logins,
		"factors": &e.Store.Factors, "suspension": &e.Store.Settings,
	} {
		up := *col
		*col = down
		if err := l.Erase(ctx, "u1"); err == nil {
			t.Errorf("%s: failure lost", name)
		}
		*col = up
	}
	if err := l.Erase(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
}
