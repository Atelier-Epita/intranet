package api

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestReconnectBackfillAndSyncErrors(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(treasurer, PermManage, paris)
	var token, redirect bank.Connection
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer,
		map[string]any{"site_id": "paris", "provider": "mock", "name": "Banque"}), http.StatusCreated, &token)
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, map[string]any{"site_id": "paris", "provider": testenv.FakeName,
		"name": "LCL", "institution": map[string]string{"name": "LCL", "country": "FR"}}), http.StatusCreated, &redirect)
	tokenPath, redirectPath := "/v1/bank/connections/"+token.ID, "/v1/bank/connections/"+redirect.ID

	x.Expect(x.Call(http.MethodPost, redirectPath+"/reconnect", stranger, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, tokenPath+"/reconnect", treasurer, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, redirectPath+"/reconnect", treasurer, nil), http.StatusOK, nil)

	body := func(from string) map[string]string { return map[string]string{"from": from} }
	x.Expect(x.Call(http.MethodPost, tokenPath+"/backfill", stranger, body("2026-10-01")), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, tokenPath+"/backfill", treasurer, map[string]string{}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, tokenPath+"/backfill", treasurer, body("yesterday")), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, tokenPath+"/backfill", treasurer, body("2000-01-01")), http.StatusUnprocessableEntity, nil)
	var res bank.SyncResult
	x.Expect(x.Call(http.MethodPost, tokenPath+"/backfill", treasurer, body("2026-10-01")), http.StatusOK, &res)
	if res.Accounts != 2 {
		t.Fatalf("backfill %+v", res)
	}

	if _, err := x.env.Bank.Callback(testkit.As(treasurer), x.env.Reload(t, redirect.ID), "ok", x.env.Fake.LastStart.State); err != nil {
		t.Fatal(err)
	}
	x.env.Fake.Err = errors.New("down")
	x.Expect(x.Call(http.MethodPost, redirectPath+"/sync", treasurer, nil), http.StatusBadGateway, nil)
}

func TestDeleteFailure(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(treasurer, PermManage, paris)
	c := x.env.Connect(t, "paris")
	x.env.Reject(t, x.env.Store.Connections.Name(), testenv.Never)
	x.Expect(x.Call(http.MethodDelete, "/v1/bank/connections/"+c.ID, treasurer, nil), http.StatusServiceUnavailable, nil)
}

func TestReadsFailWhenAuditRejected(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(reader, PermRead, all)
	first, second := x.env.Connect(t, "paris"), x.env.Connect(t, "paris")
	if _, err := x.env.Bank.Sync(testenv.Service(), first); err != nil {
		t.Fatal(err)
	}
	var list listPage[bank.Connection]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections?limit=1", reader, nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.NextCursor == "" {
		t.Fatalf("page %+v", list)
	}
	var accs listPage[bank.Account]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts", reader, nil), http.StatusOK, &accs)

	x.env.RejectTopic(t, audit.Topic)
	for _, path := range []string{
		"/v1/bank/connections", "/v1/bank/connections/" + second.ID,
		"/v1/bank/accounts", "/v1/bank/accounts/" + accs.Items[0].ID, "/v1/bank/transactions",
	} {
		x.Expect(x.Call(http.MethodGet, path, reader, nil), http.StatusServiceUnavailable, nil)
	}
}
